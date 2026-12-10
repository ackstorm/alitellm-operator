// SPDX-License-Identifier: MIT

package controller

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/go-logr/logr"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	apimeta "k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/tools/record"
	"k8s.io/client-go/util/workqueue"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/builder"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	"sigs.k8s.io/controller-runtime/pkg/event"
	"sigs.k8s.io/controller-runtime/pkg/handler"

	"github.com/ackstorm/alitellm-operator/internal/identity"
	"sigs.k8s.io/controller-runtime/pkg/log"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"
	"sigs.k8s.io/controller-runtime/pkg/source"

	litellmv1alpha1 "github.com/ackstorm/alitellm-operator/api/litellm/v1alpha1"
	"github.com/ackstorm/alitellm-operator/internal/connection"
	"github.com/ackstorm/alitellm-operator/internal/controller/deletionpolicy"
	"github.com/ackstorm/alitellm-operator/internal/litellm"
	"github.com/ackstorm/alitellm-operator/internal/metrics"
	"github.com/ackstorm/alitellm-operator/internal/substitution"
)

// modelFinalizer is the finalizer name managed by the LiteLLMModel reconciler
// per spec §7.5 and canonical-refs. Issuing POST /model/delete against LiteLLM
// removes the model entry from LiteLLM before the CR is fully removed from etcd.
const modelFinalizer = "models.litellm.ackstorm.ai/finalizer"

// modelKind is the metric label for LiteLLMModel CRs.
const modelKind = "LiteLLMModel"

// reasonRecreateThrottled is the Ready=False reason set when a CR exceeds the
// per-minute recreate ceiling (EnvRecreateLimitPerMin). It marks the
// created-but-not-listed reconcile-storm class — LiteLLM 200s the create but
// the entry never resolves on the existence probe — so the operator parks the
// CR instead of re-POSTing at reconcile speed.
const reasonRecreateThrottled = "RecreateThrottled"

// recreateThrottleBackoff is how long a throttled CR is parked before the
// next recreate attempt. Long enough that a still-broken model issues well
// under the per-minute ceiling, short enough to self-heal once LiteLLM
// behavior changes (e.g. an upgrade restores persistence).
const recreateThrottleBackoff = 5 * time.Minute

// isRouterModel reports whether the rendered litellm_params describe a LiteLLM
// router pseudo-model (semantic auto-router or complexity-router). LiteLLM
// stores these in its in-memory router, NOT the DB model table, so they are
// invisible to GET /v2/model/info — the operator's existence probe can never
// resolve them, and a naive probe would loop forever clearing the ModelID and
// re-POSTing (LiteLLM answers "already exists, ignoring" with a fresh id each
// time). Recognised by the `auto_router/` provider prefix on `model` (both
// variants use it, e.g. model: "auto_router/complexity_router"). Router models
// skip the existence probe and rely on hash-equal steady state instead.
func isRouterModel(params map[string]any) bool {
	m, _ := params["model"].(string)
	return strings.HasPrefix(m, "auto_router/")
}

// SecretRefIndexField is the field indexer path registered in cmd/main.go
// for reverse-mapping Secret names back to Models that reference them
// (D-06 — SEC-09 rotation propagation). Exported so cmd/main.go can use
// the same constant for both the IndexField registration and the MatchingFields
// selector in the secret-to-models mapper.
const SecretRefIndexField = ".spec.secrets[*].secretRef.name" // #nosec G101 -- field-selector JSONPath, not a credential

// IndexModelSecretRefs is the field indexer function for SecretRefIndexField.
// Returns the list of Secret names referenced by model.spec.secrets[*].secretRef.name.
// Exported so cmd/main.go can pass it to mgr.GetFieldIndexer.IndexField.
func IndexModelSecretRefs(o client.Object) []string {
	model, ok := o.(*litellmv1alpha1.LiteLLMModel)
	if !ok {
		return nil
	}
	return secretRefNames(model.Spec.Secrets)
}

// +kubebuilder:rbac:groups=litellm.ackstorm.ai,resources=litellmmodels,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=litellm.ackstorm.ai,resources=litellmmodels/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=litellm.ackstorm.ai,resources=litellmmodels/finalizers,verbs=update
// +kubebuilder:rbac:groups="",resources=secrets,verbs=get;list;watch

// ModelReconciler reconciles LiteLLMModel CRs against LiteLLM 1.82.6 per spec §7.2
// and CONTEXT.md D-01.D-08.
//
// State machine (per-reconcile):
// - Step 1: fetch the CR (NotFound → return nil).
// - Step 2a: DeletionTimestamp set → issue POST /model/delete (with
// name-resolve fallback via GetModelInfoByName if modelID is empty)
// → RemoveFinalizer → Update.
// - Step 2b: finalizer absent → AddFinalizer → Update → return.
// - Step 3: connection-gating: r.Cache.Snapshot. !snap.Ready →
// writeStatus(LiteLLMUnavailable) + return nil.
// - Step 4: resolve spec.secrets[] → secretMap.
// - Step 5: decode spec.params + spec.info → apply substitution.
// - Step 6: SEC-07 UnusedSecretRef detection → Event per unused as.
// - Step 7: compute currentRenderedHash (SHA-256 of canonical JSON body
// excluding model_info.id per D-01).
// - Step 8: hash-equal steady-state → return nil (AC-R1).
// - Step 9: branch CREATE vs UPDATE (or delete-and-recreate on shrinkage per D-02).
// - Step 10: classify error from LiteLLM mutation call.
// - Step 11: write status (LastRendered + Ready=Synced) on success.
//
// Anti-patterns avoided (confirmed via bbdsoftware review + CONTEXT.md):
// - NO comparison against LiteLLM response (D-01 — operator-side hash only).
// - NO typed UpdateLiteLLMParams struct (LiteLLMParams = map[string]any).
// - NO PATCH /model/{id}/update (spec §7.2 forbids; POST /model/update only).
// - NO global LIST-and-prune (OWN-01 — one name per reconcile).
// - NO RequeueAfter (REL-02 — Model is event-driven only).
// EnvDefaultAccessGroup names the access group injected into a model's
// model_info.access_groups when it declares none. Empty → "default".
const EnvDefaultAccessGroup = "DEFAULT_ACCESS_GROUP"

// defaultAccessGroupFallback is the access group injected when DEFAULT_ACCESS_GROUP is unset.
const defaultAccessGroupFallback = "default"

// ResolveDefaultAccessGroup returns the configured default access group name,
// falling back to "default" when unset/empty.
func ResolveDefaultAccessGroup(v string) string {
	if v == "" {
		return defaultAccessGroupFallback
	}
	return v
}

type ModelReconciler struct {
	client.Client
	Scheme *runtime.Scheme
	// Cache is the interface — NEVER the concrete *connection.Cache type.
	// Tests substitute *FakeConnectionCache without code change (D-12).
	Cache connection.ConnectionCache
	// Recorder emits Kubernetes Events on the LiteLLMModel object — Normal/UnusedSecretRef
	// (SEC-07) and Warning/ProjectionOverride (spec §5.1 Identity tier). Must be
	// non-nil in production; tests pass mgr.GetEventRecorderFor("model-controller")
	// from the envtest manager.
	Recorder  record.EventRecorder
	Namespace string
	Log       logr.Logger
	// BootEvents (FIX2.txt H-2) — optional BootSweeper channel. nil-safe.
	BootEvents <-chan event.GenericEvent
	// ConnectionRebuilt — see GuardRailReconciler.ConnectionRebuilt
	// (issue #44 cache-population race close). nil-safe.
	ConnectionRebuilt <-chan event.GenericEvent
	// Churn tracks per-CR recreate frequency to trip the RecreateThrottled
	// circuit breaker. nil-safe (a nil guard disables throttling). Production
	// wires newChurnGuard() in SetupWithManager; tests may leave it nil.
	Churn *churnGuard
	// RecreateLimit is the per-CR recreates-per-minute ceiling. <= 0 →
	// DefaultRecreateLimitPerMin. Set from EnvRecreateLimitPerMin in cmd/main.go.
	RecreateLimit int
	// DefaultAccessGroup is injected into a model's model_info.access_groups
	// when it declares none (so every LiteLLM model belongs to at least one
	// access group). Empty disables injection. Set from EnvDefaultAccessGroup
	// in cmd/main.go (resolves "" → "default" there); left empty in tests that
	// do not exercise injection.
	DefaultAccessGroup string
}

// Reconcile implements the LiteLLMModel state machine.
//
//nolint:gocyclo // Linear state machine — splitting into helpers obscures the §7.2 mapping.
func (r *ModelReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	logger := log.FromContext(ctx).WithValues("model", req.NamespacedName)
	// Stable churn-guard key. Captured before the CREATE branch shadows `req`
	// with a *litellm.Deployment of the same name.
	key := req.NamespacedName

	// ─── Step 1: Fetch the CR ──────────────────────────────────────────────
	var model litellmv1alpha1.LiteLLMModel
	if err := r.Get(ctx, req.NamespacedName, &model); err != nil {
		if apierrors.IsNotFound(err) {
			// CR deleted — finalizer cleanup will have already run.
			return ctrl.Result{}, nil
		}
		return ctrl.Result{}, err
	}

	// ─── Step 2a: Deletion path ────────────────────────────────────────────
	if !model.DeletionTimestamp.IsZero() {
		if controllerutil.ContainsFinalizer(&model, modelFinalizer) {
			// Issue #23: resolve effective deletion policy once. Discovery-
			// owned children always resolve to Orphan (resolver-enforced) so
			// vanish-detection cannot be deadlocked by a stuck child.
			policy := deletionpolicy.Resolve(&model, model.Spec.DeletionPolicy)
			// onAckMissing returns nil on Orphan + permanent cause (caller falls
			// through to RemoveFinalizer) and a non-nil error on the Delete
			// branch (caller returns the error for controller-runtime
			// backoff). The error message is the user-visible reason.
			onAckMissing := newAckMissingFn(r.Recorder, &model, modelKind, model.Namespace, model.Name, policy)

			// onConfirmedAbsent handles the case where LiteLLM POSITIVELY
			// confirms the entry is gone — name-resolve returned 404/empty,
			// or POST /model/delete returned 404. The Delete goal (entry
			// absent in LiteLLM) is already satisfied, so the finalizer is
			// removed regardless of deletionPolicy. This is distinct from
			// onAckMissing, which gates on policy precisely because it CANNOT
			// confirm absence (LiteLLM unavailable / 401). Routing a confirmed
			// 404/empty through onAckMissing stranded deletionPolicy=Delete CRs
			// in Terminating with controller-runtime backoff. The caller falls
			// through to RemoveFinalizer; no return value needed.
			onConfirmedAbsent := func(reason, id string) {
				metrics.DeletionBlocked.Forget(modelKind, model.Namespace, model.Name)
				logger.Info("finalizer removed; LiteLLM model already absent",
					"reason", reason, "id", id)
			}

			snap := r.Cache.Snapshot()
			if snap.Usable() {
				modelID := model.Status.LastRendered.ModelID
				if modelID != "" {
					// D-04: use persisted LiteLLM UUID.
					if err := snap.Client.DeleteModel(ctx, modelID); err != nil {
						var auth401 *litellm.Auth401Error
						switch {
						case errors.As(err, &auth401):
							logger.Info("deletion: 401; delete deferred (no cache invalidation: the probe owns key health)", "path", auth401.Path)
							if err := onAckMissing("401 on DeleteModel", false); err != nil {
								return ctrl.Result{}, err
							}
						case litellm.IsNotFound(err):
							// 404 on POST /model/delete — entry confirmed absent
							// in LiteLLM (deleted out-of-band, or never existed).
							// Delete goal already satisfied; drain the finalizer
							// regardless of policy (confirmed-absent, NOT ack-missing).
							onConfirmedAbsent("404 on DeleteModel", modelID)
						case is4xxStatus(err):
							// Deterministic non-404 4xx (404 already handled above): the
							// delete will never succeed by retrying. Cannot confirm absence,
							// so route through onAckMissing — policy-aware (Delete: block +
							// Event + metric; Orphan: drain). Mirrors the 401 fast-path.
							logger.Info("deletion: deterministic 4xx on DeleteModel; ack-missing", "error", err.Error())
							if aerr := onAckMissing("4xx on DeleteModel: "+err.Error(), true); aerr != nil {
								return ctrl.Result{}, aerr
							}
						default:
							// Transient error — return for backoff. Finalizer stays until delete succeeds.
							return ctrl.Result{}, err
						}
					} else {
						// OWN-03: increment delete_vanished on every successful finalizer-time DELETE.
						// Phase 4 LiteLLMModelDiscovery vanish detection enriches this counter via the same
						// code path (Discovery deletes the child CR → child finalizer runs this path).
						// NO first-reconcile suppression — every successful delete is a real drift correction.
						metrics.DriftCorrectedTotal.WithLabelValues("model", "delete_vanished").Inc()
						metrics.DeletionBlocked.Forget(modelKind, model.Namespace, model.Name)
						logger.Info("finalizer removed; LiteLLM model deleted", "modelID", modelID)
					}
				} else {
					// D-04 stale-status fallback: resolve by name.
					resolved, err := snap.Client.GetModelInfoByName(ctx, model.Name)
					switch {
					case err == nil && resolved == nil:
						// Post-2026-05-26 review F4: name-resolve returned 404
						// (or empty Data[]) — entry CONFIRMED absent in LiteLLM.
						// The Delete goal is already satisfied, so remove the
						// finalizer regardless of deletionPolicy, mirroring the
						// sibling controllers (a2aagent/mcpserver name-resolve-
						// empty path, which drain unconditionally when the cache
						// is Ready). onAckMissing is reserved for *cannot-confirm*
						// conditions (LiteLLM unavailable, 401); routing a
						// confirmed 404/empty through it stranded deletionPolicy=
						// Delete CRs in Terminating with controller-runtime backoff
						// (e.g. a model rejected on create that never reached
						// LiteLLM, so status.lastRendered.modelID stayed empty).
						onConfirmedAbsent("name-resolve returned not-found", model.Name)
					case err != nil:
						var auth401 *litellm.Auth401Error
						if errors.As(err, &auth401) {
							logger.Info("deletion name-resolve: 401; delete deferred (no cache invalidation: the probe owns key health)", "path", auth401.Path)
							if err := onAckMissing("401 on GetModelInfoByName", false); err != nil {
								return ctrl.Result{}, err
							}
							break
						}
						return ctrl.Result{}, err
					default:
						// resolved != nil — issue the DELETE on the resolved modelID.
						if err := snap.Client.DeleteModel(ctx, resolved.ModelInfo.ID); err != nil {
							var auth401 *litellm.Auth401Error
							switch {
							case errors.As(err, &auth401):
								logger.Info("deletion: 401 after name-resolve; delete deferred (no cache invalidation: the probe owns key health)", "path", auth401.Path)
								if err := onAckMissing("401 on DeleteModel post-name-resolve", false); err != nil {
									return ctrl.Result{}, err
								}
							case litellm.IsNotFound(err):
								// 404 between name-resolve and delete — entry
								// raced to absent. Confirmed-absent; drain finalizer.
								onConfirmedAbsent("404 on DeleteModel post-name-resolve", resolved.ModelInfo.ID)
							case is4xxStatus(err):
								logger.Info("deletion: deterministic 4xx on DeleteModel post-name-resolve; ack-missing", "error", err.Error())
								if aerr := onAckMissing("4xx on DeleteModel post-name-resolve: "+err.Error(), true); aerr != nil {
									return ctrl.Result{}, aerr
								}
							default:
								return ctrl.Result{}, err
							}
						} else {
							// OWN-03: increment delete_vanished (same site as the direct-ID path above).
							metrics.DriftCorrectedTotal.WithLabelValues("model", "delete_vanished").Inc()
							metrics.DeletionBlocked.Forget(modelKind, model.Namespace, model.Name)
							logger.Info("finalizer removed; LiteLLM model deleted (via name-resolve)", "modelID", resolved.ModelInfo.ID)
						}
					}
				}
			} else {
				// LiteLLM unavailable on deletion — gate on policy (Issue #23).
				if err := onAckMissing(ackUnavailable(snap)); err != nil {
					return ctrl.Result{}, err
				}
			}

			// OBS-03: drop the alitellm_operator_cr_status_age_seconds label before the CR is gone
			// so /metrics cardinality never grows monotonically (T-07-01-01).
			metrics.CRStatusAgeTracker.Forget(modelKind, model.Name)
			// Drop recreate-churn history for the departing CR.
			r.Churn.Forget(key)
			// Issue #23: idempotent Forget so the gauge clears whenever the
			// finalizer is actually removed (covers any path that reached
			// here without already calling Forget).
			metrics.DeletionBlocked.Forget(modelKind, model.Namespace, model.Name)
			controllerutil.RemoveFinalizer(&model, modelFinalizer)
			if err := r.Update(ctx, &model); err != nil {
				return ctrl.Result{}, err
			}
		}
		return ctrl.Result{}, nil
	}

	// ─── Step 2b: Finalizer add path ───────────────────────────────────────
	if !controllerutil.ContainsFinalizer(&model, modelFinalizer) {
		controllerutil.AddFinalizer(&model, modelFinalizer)
		if err := r.Update(ctx, &model); err != nil {
			return ctrl.Result{}, err
		}
		return ctrl.Result{}, nil
	}

	// ─── Step 3: Connection-gating (D-08) ──────────────────────────────────
	snap := r.Cache.Snapshot()
	if !snap.Usable() {
		reason := snap.Reason
		if reason == "" {
			// Zero-value snapshot — no probe has completed yet.
			// Per Phase 2 D-07 entry-state convention, use "Connecting"
			// as the D-08 default so the message is not misleadingly empty.
			reason = reasonConnecting
		}
		msg := fmt.Sprintf("LiteLLMConnection/default not Ready (reason: %s)", reason)
		if err := r.writeStatus(ctx, &model, metav1.ConditionFalse, reasonLiteLLMUnavailable, msg); err != nil {
			logStatusUpdateErr(logger, err, "reason", reasonLiteLLMUnavailable)
		}
		metrics.ReconcileTotal.WithLabelValues(modelKind, "success").Inc()
		// No RequeueAfter: the per-kind SafetyRelistRunnable owns the periodic
		// vanish-probe tick (cmd/main.go). A requeue here would only fire on
		// the paths that happen to carry one — the Runnable fires regardless
		// of which branch the reconcile took, which is the point of a safety
		// net (issue #102).
		return ctrl.Result{}, nil
	}

	// ─── Step 3.5: SEC-03 uniqueness of spec.secrets[].as values ──────────
	// Detect duplicate spec.secrets[].as values before secret resolution.
	// Two entries sharing the same .as value would silently overwrite each
	// other in secretMap (a Go map), masking the first Secret — a silent data
	// error. Reject early with Ready=False, reason=InvalidConfig so the user
	// sees a clear diagnostic message naming the duplicated identifier.
	//
	// Reason reuse: InvalidConfig is already the established reason for "spec
	// is semantically wrong" (see lines below for spec.params/spec.info JSON
	// parse errors using the same reason). Consistent with OWN-09 — duplicate
	// .as is a deterministic spec error, NOT a transient failure, so we
	// return nil (not err) after writeStatus.
	//
	// Note: no r.Recorder.Eventf on this path — status condition Ready=False
	// is the user-facing surface; an Event would be redundant.
	if msg := checkDuplicateSecretAs(model.Spec.Secrets, "SEC-03: must be unique within a LiteLLMModel"); msg != "" {
		if werr := r.writeStatus(ctx, &model, metav1.ConditionFalse, "InvalidConfig", msg); werr != nil {
			logStatusUpdateErr(logger, werr, "reason", "InvalidConfig")
		}
		metrics.ReconcileTotal.WithLabelValues(modelKind, "success").Inc()
		return ctrl.Result{}, nil
	}

	// ─── Step 4: Resolve Secrets referenced by spec.secrets[] ─────────────
	// Per-reconcile cache in a local variable (CONTEXT.md Claude's Discretion item 2).
	secretMap, missMsg, err := resolveSecretMap(ctx, r.Client, model.Namespace, model.Spec.Secrets)
	if err != nil {
		return ctrl.Result{}, err
	}
	if missMsg != "" {
		if werr := r.writeStatus(ctx, &model, metav1.ConditionFalse, reasonSecretNotFound, missMsg); werr != nil {
			logStatusUpdateErr(logger, werr, "reason", reasonSecretNotFound)
		}
		metrics.ReconcileTotal.WithLabelValues(modelKind, "success").Inc()
		return ctrl.Result{RequeueAfter: snap.NormalizedRequeueOnRejectedAfter()}, nil
	}

	// ─── Step 5: Decode spec.params + spec.info into map[string]any ────────
	paramsMap := make(map[string]any)
	if len(model.Spec.Params.Raw) > 0 {
		if err := json.Unmarshal(model.Spec.Params.Raw, &paramsMap); err != nil {
			msg := "spec.params: invalid JSON: " + err.Error()
			if werr := r.writeStatus(ctx, &model, metav1.ConditionFalse, "InvalidConfig", msg); werr != nil {
				logStatusUpdateErr(logger, werr, "reason", "InvalidConfig")
			}
			return ctrl.Result{}, nil
		}
	}
	infoMap := make(map[string]any)
	if len(model.Spec.Info.Raw) > 0 {
		if err := json.Unmarshal(model.Spec.Info.Raw, &infoMap); err != nil {
			msg := "spec.info: invalid JSON: " + err.Error()
			if werr := r.writeStatus(ctx, &model, metav1.ConditionFalse, "InvalidConfig", msg); werr != nil {
				logStatusUpdateErr(logger, werr, "reason", "InvalidConfig")
			}
			return ctrl.Result{}, nil
		}
	}

	// Apply substitution to params.
	referencedParams, missingParams, _ := substitution.Substitute(paramsMap, secretMap)
	// Apply substitution to info.
	referencedInfo, missingInfo, _ := substitution.Substitute(infoMap, secretMap)

	// Collect all missing placeholders.
	allMissing := append(missingParams, missingInfo...)
	if len(allMissing) > 0 {
		msg := fmt.Sprintf("placeholder {{%s}} has no matching spec.secrets[].as", allMissing[0])
		if werr := r.writeStatus(ctx, &model, metav1.ConditionFalse, reasonSecretNotFound, msg); werr != nil {
			logStatusUpdateErr(logger, werr, "reason", reasonSecretNotFound)
		}
		metrics.ReconcileTotal.WithLabelValues(modelKind, "success").Inc()
		return ctrl.Result{RequeueAfter: snap.NormalizedRequeueOnRejectedAfter()}, nil
	}

	// ─── Step 6: SEC-07 UnusedSecretRef detection ──────────────────────────
	// Compute the union of referenced as-names across both bags.
	referencedSet := make(map[string]struct{})
	for _, n := range referencedParams {
		referencedSet[n] = struct{}{}
	}
	for _, n := range referencedInfo {
		referencedSet[n] = struct{}{}
	}
	for _, entry := range model.Spec.Secrets {
		if _, ok := referencedSet[entry.As]; !ok {
			// §9.1: Event message contains only the as NAME (CEL-validated uppercase); never the secret value or secretRef coordinates.
			r.Recorder.Eventf(&model, corev1.EventTypeNormal, "UnusedSecretRef",
				"spec.secrets[].as %q is declared but unreferenced by any {{NAME}} placeholder in spec.params or spec.info",
				entry.As)
		}
	}

	// ─── Step 7: Compute currentRenderedHash (D-01) ────────────────────────
	// REMOVE model_info.id from infoMap before hashing (D-01: exclude the
	// operator-set overlay so create-vs-update reconciles don't oscillate).
	// If user-supplied spec.info.id is present, emit ProjectionOverride Warning.
	if _, hasUserID := infoMap["id"]; hasUserID {
		// spec.info.id collides with the operator overlay — emit Warning Event
		// (per spec §5.1 Identity tier — operator-set field). The operator's
		// overlay always wins (null on create, resolved UUID on update).
		r.Recorder.Eventf(&model, corev1.EventTypeWarning, "ProjectionOverride",
			"user-supplied spec.info.id overridden by operator-managed model_info.id (spec §5.1 Identity tier — operator overlay always wins)")
	}
	delete(infoMap, "id") // always remove before hashing and body construction

	// Inject the default access group when the model declares none, BEFORE the
	// hashes below — so the injected group is part of currentInfoHash /
	// currentRenderedHash and is persisted on the create/update body (and thus
	// survives in the steady-state hash compare). No-op when DefaultAccessGroup
	// is empty or the model already declares a non-empty access_groups list.
	// Running before the hashes means the injected group is folded into the
	// backfilled InfoHash and does NOT compound with the empty-InfoHash
	// migration guard (the guard backfills a hash of the post-injection blob).
	ensureDefaultAccessGroup(infoMap, r.DefaultAccessGroup)

	// currentInfoHash hashes the model_info blob alone (excluding the `id`
	// overlay). currentRenderedHash below covers BOTH litellm_params and
	// model_info, so a params-only edit perturbs it without changing
	// currentInfoHash — letting the UPDATE path distinguish a recreate-forcing
	// model_info change (LiteLLM /model/update never persists the blob) from a
	// plain /model/update params change. Computed here so the same infoMap that
	// feeds the create/update body is the one that is hashed and persisted.
	currentInfoHash := infoHash(infoMap)

	// Build merged canonical body.
	merged := map[string]any{
		"litellm_params": paramsMap,
		"model_info":     infoMap,
	}
	canonicalBytes, err := canonicalJSON(merged)
	if err != nil {
		return ctrl.Result{}, fmt.Errorf("model controller: canonical JSON: %w", err)
	}
	sum := sha256.Sum256(canonicalBytes)
	currentRenderedHash := fmt.Sprintf("%x", sum)

	// Router pseudo-models (auto_router/complexity_router) live in LiteLLM's
	// in-memory router, not the DB model table, so GET /v2/model/info never
	// returns them. The existence probe (Step 7b) and the safety re-list
	// would loop forever clearing the ModelID and re-POSTing. Detect them
	// once and skip the probe; they reconcile by hash-equal steady state.
	routerModel := isRouterModel(paramsMap)

	// ─── Step 7b: Existence probe (D-03 / AC-M3 conformance) ────────────────
	// Verifies the entry still exists in LiteLLM. On not-found OR id-drift,
	// clears ModelID so Step 9 CREATE branch fires and the create_missing
	// metric increments. Without this probe the operator only detects
	// spec-side drift (user CR edits) and silently misses out-of-band
	// deletes — defeating the safety re-list.
	//
	// v0.4.6: migrated to the shared probeVanishedResourceID helper used
	// by MCPServer / Team / A2AAgent. LiteLLM 1.83.10 rejects
	// GET /model/info?litellm_model_id=<id> with HTTP 400, so the probe
	// resolves by name via GetModelIDsByName, which filters the unfiltered
	// GET /v2/model/info served from the Client's read cache.
	//
	// 401 behavior changed by the migration: previously this path returned
	// the 401 verbatim for controller-runtime backoff. Now the helper
	// matches the anti-storm REL-06 fast-path used by the sibling
	// controllers — InvalidateOn401 + leave ModelID intact. Equivalent
	// recovery (Connection re-probe wakes the cache + transitionReady
	// re-enqueues dependent models) without the per-CR backoff spike.
	//
	// Cost: one shared GET /v2/model/info per read-cache window, not one per
	// CR — a relist tick over every Model costs a handful of list reads.
	// The id set fetched here (probedModelIDs) is reused by the Step 7c
	// duplicate-prune block below, so both the vanish probe and the prune
	// share that single GET — no second /v2/model/info call per reconcile.
	//
	// Skipped on first reconcile (lastRendered.hash empty) — bootstrap
	// CREATE runs via ModelID empty already. Skipped for router models
	// (routerModel) — they are structurally invisible to GET /v2/model/info.
	var probedModelIDs []string
	if !routerModel && model.Status.LastRendered.ModelID != "" && model.Status.LastRendered.Hash != "" {
		clear, probeErr := probeVanishedResourceID(ctx,
			model.Status.LastRendered.ModelID,
			func(c context.Context) (string, error) {
				// Fix A: resolve by PRESENCE of the tracked id in the full set
				// of rows LiteLLM lists under this name — NOT the first row.
				// LiteLLM allows multiple deployment rows per model_name; the
				// old first-row read treated any duplicate whose id != the
				// tracked id as "id drift", clearing the tracked id → CREATE →
				// another duplicate → self-amplifying churn (prod: 1718 rows
				// for one model over 9 days). Set-membership is order-
				// independent and duplicate-safe.
				ids, err := snap.Client.GetModelIDsByName(c, model.Name)
				if err != nil {
					return "", err
				}
				// Capture for reuse by the Step 7c duplicate-prune block —
				// avoids a second GET /v2/model/info on the same reconcile.
				probedModelIDs = ids
				last := model.Status.LastRendered.ModelID
				for _, id := range ids {
					if id == last {
						return last, nil // tracked id still present → no drift
					}
				}
				if len(ids) > 0 {
					// Tracked id gone but a row exists → genuine drift; adopt
					// the existing row (UPDATE re-target, no new POST /model/new).
					return ids[0], nil
				}
				return "", nil // vanished
			},
			r.Cache.InvalidateOn401, logger, "model")
		if probeErr != nil {
			return ctrl.Result{}, probeErr
		}
		if clear {
			model.Status.LastRendered.ModelID = ""
		}
		// Hash left populated so firstReconcile=false → create_missing metric increments.
	}

	// ─── Step 7c: Fix B — converge duplicate deployment rows ────────────────
	// LiteLLM allows multiple deployment rows per model_name (POST /model/new
	// is NOT idempotent); historical id-drift churn (pre-Fix-A) left thousands
	// of stray rows. When the relist sees >1 row for a name, delete the extras
	// and keep the tracked id. Best-effort: a failed delete is retried on the
	// next relist and never blocks the reconcile. Skipped for router models
	// (structurally invisible to GET /v2/model/info) and when no tracked id is
	// pinned (nothing to keep — the create/adopt path handles that case).
	if !routerModel && model.Status.LastRendered.ModelID != "" && len(probedModelIDs) > 1 {
		keep := model.Status.LastRendered.ModelID
		for _, id := range probedModelIDs {
			if id == keep {
				continue
			}
			if delErr := snap.Client.DeleteModel(ctx, id); delErr != nil {
				logger.V(1).Info("duplicate prune: delete failed (will retry next relist)",
					"model", model.Name, "dupID", id, "err", delErr.Error())
			} else {
				logger.Info("duplicate prune: deleted extra deployment row",
					"model", model.Name, "keptID", keep, "deletedID", id)
				metrics.DriftCorrectedTotal.WithLabelValues("model", "duplicate_pruned").Inc()
			}
		}
	}

	// ─── Step 8: Hash-equal steady state (AC-R1) ───────────────────────────
	if model.Status.LastRendered.Hash == currentRenderedHash &&
		model.Status.LastRendered.ModelID != "" &&
		model.Status.ObservedGeneration == model.Generation {
		// Steady state — no LiteLLM mutation needed.
		//
		// Stale-status heal: if a prior reconcile left Ready=False (e.g.,
		// reason=LiteLLMUnavailable during a transient connection flap),
		// the steady-state early return would let that False linger
		// indefinitely because the safety-relist path leaves Hash + ModelID
		// untouched on a successful upstream probe and never re-enters the
		// CREATE/UPDATE branch where Step 11 writes Ready=True. Heal here
		// when the current condition is missing or not True/Synced.
		if ready := apimeta.FindStatusCondition(model.Status.Conditions, conditionTypeReady); ready == nil ||
			ready.Status != metav1.ConditionTrue || ready.Reason != reasonSynced {
			if err := r.writeStatus(ctx, &model, metav1.ConditionTrue, reasonSynced, "model registered"); err != nil {
				if apierrors.IsConflict(err) {
					return ctrl.Result{}, nil
				}
				return ctrl.Result{}, err
			}
		}
		metrics.CRStatusAgeTracker.RecordSuccess(modelKind, model.Name)
		// Reached steady state — drop any recreate-churn history so a model
		// that recovered is not throttled by stale counts.
		r.Churn.Forget(key)
		// No RequeueAfter: the per-kind SafetyRelistRunnable owns the periodic
		// vanish-probe tick (cmd/main.go). A requeue here would only fire on
		// the paths that happen to carry one — the Runnable fires regardless
		// of which branch the reconcile took, which is the point of a safety
		// net (issue #102).
		return ctrl.Result{}, nil
	}

	// ─── Step 9: Branch CREATE vs UPDATE (or delete-and-recreate per D-02) ──
	//
	// OWN-04 first-reconcile sentinel: when observedGeneration == 0 OR
	// lastRendered.hash == "", this is the first reconcile for the CR. Per
	// OWN-04, first-reconcile name-collision with a pre-existing LiteLLM entry
	// is silently overwritten — NO alitellm_operator_drift_corrected_total increment, NO Event,
	// NO Warning. The sentinel suppresses both create_missing and update_drifted
	// increments on this path.
	firstReconcile := model.Status.ObservedGeneration == 0 || model.Status.LastRendered.Hash == ""

	var newModelID string
	if model.Status.LastRendered.ModelID == "" {
		// CREATE path — first reconcile or stale status (out-of-band DELETE after
		// lastRendered was populated triggers this branch when ModelID is empty).
		//
		// Idempotency probe (OWN-04 / D-03 robustness): if a prior reconcile
		// POSTed successfully but the status write lost the optimistic-lock
		// race ("object has been modified"), controller-runtime retries
		// Reconcile with stale status — ModelID empty, firstReconcile
		// true. Without this probe we would POST a duplicate entry on every
		// retry. Resolve by name first; if LiteLLM already has a deployment
		// for this LiteLLMModel name, adopt its id and skip the POST. OWN-04 silent-
		// overwrite semantics already permit name collisions on first
		// reconcile, so adoption is consistent and does NOT increment
		// alitellm_operator_drift_corrected_total.
		//
		// Recreate circuit breaker: a recreate (not first reconcile) means the
		// existence probe cleared a populated ModelID. If this repeats faster
		// than RecreateLimit/min the entry is created-but-not-listed — LiteLLM
		// 200s POST /model/new but the row never resolves — and re-POSTing at
		// reconcile speed storms LiteLLM. Park the CR in Ready=False/
		// RecreateThrottled and back off instead of issuing the create.
		if !firstReconcile {
			limit := r.RecreateLimit
			if limit <= 0 {
				limit = DefaultRecreateLimitPerMin
			}
			if n := r.Churn.Count(key); n >= limit {
				msg := fmt.Sprintf("recreate throttled: %d recreates within %s (limit %d). "+
					"LiteLLM accepts POST /model/new but the entry never appears on the existence probe "+
					"(created-but-not-listed); parked to avoid a reconcile storm. Retrying after %s.",
					n, churnWindow, limit, recreateThrottleBackoff)
				if werr := r.writeStatus(ctx, &model, metav1.ConditionFalse, reasonRecreateThrottled, msg); werr != nil {
					logStatusUpdateErr(logger, werr, "reason", reasonRecreateThrottled)
				}
				metrics.ReconcileTotal.WithLabelValues(modelKind, "success").Inc()
				return ctrl.Result{RequeueAfter: recreateThrottleBackoff}, nil
			}
		}
		existing, probeErr := snap.Client.GetModelInfoByName(ctx, model.Name)
		if probeErr != nil {
			return ctrl.Result{}, probeErr
		}
		if existing != nil && existing.ModelInfo.ID != "" && !modelInfoApplied(existing.ModelInfo, infoMap) {
			// POST /model/update never writes the model_info blob: a row
			// that lacks the rendered values is replaced, not adopted.
			if derr := snap.Client.DeleteModel(ctx, existing.ModelInfo.ID); derr != nil {
				return r.classifyMutationError(ctx, &model, logger, derr, "POST /model/delete (adoption)")
			}
			existing = nil
		}
		if existing != nil && existing.ModelInfo.ID != "" {
			newModelID = existing.ModelInfo.ID
			logger.V(1).Info("model already exists in LiteLLM; adopting id (idempotency probe)", "modelID", newModelID)
			// FIX4.txt H-1 (2026-05-22): the adoption branch skips POST
			// /model/new, so pre-v0.2.0 entries (or any out-of-band entries
			// created without a model_info.created_by) never received an
			// identity stamp — that's exactly what the prod smoke-test
			// observed under v0.2.0 (UI "Created By: Unknown" on every
			// operator-managed row). Re-issue POST /model/update with
			// model_info.updated_by so the next UI refresh shows
			// alitellm-operator/<version> on adopted rows. CreatedBy is
			// intentionally NOT stamped — LiteLLM 1.83.x keeps the original
			// creator across updates and the operator is by definition not
			// the original creator on the adoption path.
			// FIX7 H-1 (2026-05-23): LiteLLM 1.85.1 requires the model id
			// inside model_info — not at the top level. Sending root-level
			// id triggers a 400 "Authentication Error, model not found"
			// from LiteLLM's body parser.
			if _, uerr := snap.Client.UpdateModel(ctx, &litellm.UpdateDeployment{
				ModelName:     model.Name,
				LiteLLMParams: litellm.LiteLLMParams(paramsMap),
				ModelInfo: litellm.ModelInfo{
					ID:        newModelID,
					UpdatedBy: identity.Operator(),
					Extra:     infoMap, // D-05: forward spec.info verbatim
				},
			}); uerr != nil {
				return r.classifyMutationError(ctx, &model, logger, uerr, "POST /model/update (FIX4 H-1 adoption stamp)")
			}
		} else {
			// CR-16 / D-7.1-16 (2026-05-19): leave ModelInfo zero-valued so the
			// JSON body omits both `model_info` (empty struct → still emitted but
			// with no id field since ModelInfo.ID is omitempty per types.go fix)
			// and prevents LiteLLM 1.83.10 from storing model_id="" in the DB.
			nowStamp := time.Now().UTC().Format(time.RFC3339)
			req := &litellm.Deployment{
				ModelName:     model.Name,
				LiteLLMParams: litellm.LiteLLMParams(paramsMap),
				// FIX2.txt M-8 (2026-05-22): stamp operator identity so
				// the LiteLLM UI "Created By" column shows
				// alitellm-operator/<version> instead of "Unknown".
				// 2026-06-08: stamp created_at/updated_at too. In OSS
				// (non-premium) LiteLLM the Models UI reads these from the
				// model_info JSON blob — proxy_server.get_model_info_with_id
				// only copies the DB created_at/updated_at columns into
				// model_info when premium_user is True. POST /model/new is
				// the ONLY endpoint that persists the model_info blob
				// (POST /model/update rewrites litellm_params + the
				// updated_by DB column only, never the blob), so the
				// timestamp must be stamped here on CREATE. Without it the
				// UI shows "Unknown date".
				ModelInfo: litellm.ModelInfo{
					CreatedBy: identity.Operator(),
					UpdatedBy: identity.Operator(),
					CreatedAt: nowStamp,
					UpdatedAt: nowStamp,
					Extra:     infoMap, // D-05: forward spec.info verbatim
				},
			}
			result, err := snap.Client.CreateModel(ctx, req)
			if err != nil {
				return r.classifyMutationError(ctx, &model, logger, err, "POST /model/new")
			}
			newModelID = result.ModelInfo.ID
			// OBS-02 / D-03: increment create_missing when the safety re-list detects
			// an out-of-band DELETE (i.e. lastRendered was populated on a prior reconcile
			// but ModelID is now empty because status was cleared after an
			// out-of-band delete was discovered). Suppressed on first reconcile (OWN-04).
			if !firstReconcile {
				metrics.DriftCorrectedTotal.WithLabelValues("model", "create_missing").Inc()
				// Record this recreate so the circuit breaker trips if they
				// keep recurring (created-but-not-listed storm).
				r.Churn.Record(key)
			}
			logger.V(1).Info("model created in LiteLLM", "modelID", newModelID)
		}
	} else {
		// UPDATE path (or delete-and-recreate on key shrinkage per D-02).
		currentParamsKeys := sortedKeys(paramsMap)
		currentInfoKeys := sortedKeys(infoMap)

		// Detect key shrinkage per D-02 (delete-and-recreate semantics).
		removedParamsKeys := setDiff(model.Status.LastRendered.ParamsKeys, currentParamsKeys)
		removedInfoKeys := setDiff(model.Status.LastRendered.InfoKeys, currentInfoKeys)
		shrinkage := len(removedParamsKeys) > 0 || len(removedInfoKeys) > 0

		// LiteLLM /model/update never rewrites the model_info blob (only
		// /model/new persists it). So ANY model_info change — not just key
		// shrinkage, but value edits and key ADDITIONS too — must delete+recreate,
		// otherwise the changed blob is silently dropped on the LiteLLM side.
		// Backfill guard: an empty stored InfoHash is a pre-upgrade status — treat
		// as unchanged (it is backfilled on the status write below) to avoid a
		// mass recreate of every existing model on operator upgrade.
		infoChanged := model.Status.LastRendered.InfoHash != "" &&
			model.Status.LastRendered.InfoHash != currentInfoHash

		if shrinkage || infoChanged {
			// Delete-and-recreate: D-02 key shrinkage (Probe 9 ✗ + Probe 9b ✗)
			// OR a model_info blob change (/model/update would drop the blob).
			oldID := model.Status.LastRendered.ModelID
			logger.V(1).Info("delete-and-recreate triggered",
				"oldModelID", oldID,
				"shrinkage", shrinkage,
				"infoChanged", infoChanged,
				"removedParamsKeys", removedParamsKeys,
				"removedInfoKeys", removedInfoKeys)

			if err := snap.Client.DeleteModel(ctx, oldID); err != nil {
				return r.classifyMutationError(ctx, &model, logger, err, "POST /model/delete (D-02 shrinkage)")
			}

			nowStamp := time.Now().UTC().Format(time.RFC3339)
			createReq := &litellm.Deployment{
				ModelName:     model.Name,
				LiteLLMParams: litellm.LiteLLMParams(paramsMap),
				// FIX2.txt M-8: stamp identity on D-02 recreate too.
				// 2026-06-08: also stamp created_at/updated_at — the D-02
				// path is a true delete+recreate, so a fresh model_info
				// blob is written and the timestamp resets (unavoidable).
				ModelInfo: litellm.ModelInfo{
					ID:        "",
					CreatedBy: identity.Operator(),
					UpdatedBy: identity.Operator(),
					CreatedAt: nowStamp,
					UpdatedAt: nowStamp,
					Extra:     infoMap, // D-05: forward spec.info verbatim
				},
			}
			result, err := snap.Client.CreateModel(ctx, createReq)
			if err != nil {
				return r.classifyMutationError(ctx, &model, logger, err, "POST /model/new (D-02 recreate)")
			}
			newModelID = result.ModelInfo.ID
			// D-02 shrinkage delete+recreate is treated as an update_drifted correction
			// (operator-detected spec change, not safety-re-list-detected missing entry).
			// Suppressed on first reconcile (OWN-04).
			if !firstReconcile {
				metrics.DriftCorrectedTotal.WithLabelValues("model", "update_drifted").Inc()
			}
			logger.V(1).Info("D-02 model re-created in LiteLLM", "newModelID", newModelID)
		} else {
			// No shrinkage — normal POST /model/update (no nulls per D-02 Probe 9b positive path).
			// FIX7 H-1 (2026-05-23): LiteLLM 1.85.1 schema requires the model
			// id inside model_info, NOT at the top level. The prior D-7.1-13
			// claim (1.83.10 top-level id) was retired — sending a root-level
			// id triggers a 400 "Authentication Error, model not found".
			updateReq := &litellm.UpdateDeployment{
				ModelName:     model.Name,
				LiteLLMParams: litellm.LiteLLMParams(paramsMap),
				// FIX2.txt M-8: stamp updated_by on every UPDATE. We do
				// NOT touch CreatedBy here — LiteLLM keeps the original
				// creator across updates.
				ModelInfo: litellm.ModelInfo{
					ID:        model.Status.LastRendered.ModelID,
					UpdatedBy: identity.Operator(),
					Extra:     infoMap, // D-05: forward spec.info verbatim
				},
			}
			if _, err := snap.Client.UpdateModel(ctx, updateReq); err != nil {
				return r.classifyMutationError(ctx, &model, logger, err, "POST /model/update")
			}
			// OBS-02 / D-01: increment update_drifted when currentRenderedHash !=
			// status.lastRendered.hash AND the entry exists in LiteLLM (UPDATE path
			// is reached precisely when hash differs AND ModelID is set).
			// Suppressed on first reconcile (OWN-04).
			if !firstReconcile {
				metrics.DriftCorrectedTotal.WithLabelValues("model", "update_drifted").Inc()
			}
			// UPDATE keeps the same LiteLLM UUID.
			newModelID = model.Status.LastRendered.ModelID
			logger.V(1).Info("model updated in LiteLLM", "modelID", newModelID)
		}
	}

	// ─── Step 11: Update status on success ─────────────────────────────────
	now := metav1.NewTime(time.Now())
	model.Status.LastRendered = litellmv1alpha1.LastRenderedStatus{
		Hash:       currentRenderedHash,
		ParamsKeys: sortedKeys(paramsMap),
		InfoKeys:   sortedKeys(infoMap),
		InfoHash:   currentInfoHash,
		ModelID:    newModelID,
		At:         &now,
	}

	if err := r.writeStatus(ctx, &model, metav1.ConditionTrue, reasonSynced, "model registered"); err != nil {
		logStatusUpdateErr(logger, err, "reason", reasonSynced)
		if apierrors.IsConflict(err) {
			// Conflict (RV bump, CR deleted, UID precondition) — informer
			// re-enqueues with fresh state. The retry.RetryOnConflict
			// loop inside writeStatus already exhausted client-go's
			// default backoff before bubbling this up, so further
			// controller-runtime retries would only emit ERROR log noise.
			return ctrl.Result{}, nil
		}
		return ctrl.Result{}, err
	}
	metrics.CRStatusAgeTracker.RecordSuccess(modelKind, model.Name)
	metrics.ReconcileTotal.WithLabelValues(modelKind, "success").Inc()
	logger.V(1).Info("model reconciled", "modelID", newModelID, "hash", currentRenderedHash)

	// No RequeueAfter: the per-kind SafetyRelistRunnable owns the periodic
	// vanish-probe tick (cmd/main.go). A requeue here would only fire on
	// the paths that happen to carry one — the Runnable fires regardless
	// of which branch the reconcile took, which is the point of a safety
	// net (issue #102).
	return ctrl.Result{}, nil
}

// classifyMutationError handles the §7.7 error classification for LiteLLM
// mutation calls (CreateModel / UpdateModel / DeleteModel). Thin shim over the
// shared classifyMutationError (see shared_helpers.go) bound to this CR:
// - Auth401Error → cache invalidation + LiteLLMUnavailable + nil return (anti-storm REL-06).
// - 4xx (non-401) → LiteLLMRejected + nil return (deterministic).
// - 5xx / network → return err for controller-runtime exponential backoff (REL-02).
func (r *ModelReconciler) classifyMutationError(ctx context.Context, model *litellmv1alpha1.LiteLLMModel, logger logr.Logger, err error, opDesc string) (ctrl.Result, error) {
	snap := r.Cache.Snapshot()
	return classifyMutationError(ctx, logger, err, opDesc, modelKind,
		func(c context.Context, s metav1.ConditionStatus, reason, msg string) error {
			return r.writeStatus(c, model, s, reason, msg)
		},
		r.Cache.InvalidateOn401, snap.NormalizedRequeueOnRejectedAfter)
}

// writeStatus sets the Ready condition and updates the status subresource.
// §9.1: the message parameter is the caller's responsibility — this helper
// does not redact. Callers MUST ensure no secret material reaches `message`.
func (r *ModelReconciler) writeStatus(
	ctx context.Context,
	model *litellmv1alpha1.LiteLLMModel,
	status metav1.ConditionStatus,
	reason, message string,
) error {
	// Optimistic-locked status write via the shared writeStatusWithRetry core.
	// Re-Getting fresh on each attempt avoids a 409 leaking to controller-
	// runtime (which would re-enter Reconcile with stale status and fire a
	// duplicate POST /model/new before the Step 9 idempotency probe absorbs
	// it). The captured intent — Conditions delta, ObservedGeneration,
	// LastRendered — is re-applied onto the latest resourceVersion. Stay on
	// Update, NOT Patch+MergeFrom: callers mutate model.Status.LastRendered
	// before this call, so a MergeFrom orig would omit LastRendered and the
	// next reconcile would see Hash=="" and re-POST.
	cond := buildReadyCondition(model.Generation, status, reason, message)
	desiredLastRendered := model.Status.LastRendered
	desiredObservedGen := model.Generation

	var fresh litellmv1alpha1.LiteLLMModel
	err := writeStatusWithRetry(ctx, r.Client, model, &fresh, func(f *litellmv1alpha1.LiteLLMModel) {
		apimeta.SetStatusCondition(&f.Status.Conditions, cond)
		f.Status.ObservedGeneration = desiredObservedGen
		// A vanish-probe clear (Step 7b/8b) lives in memory only — never let it
		// blank an ID already persisted. Any error path between the probe and
		// the create would otherwise write the cleared ID through, stranding the
		// CR with no way back to the UPDATE arm (#131).
		desiredLastRendered.ModelID = keepPersistedID(desiredLastRendered.ModelID, f.Status.LastRendered.ModelID)
		f.Status.LastRendered = desiredLastRendered
	})
	if err == nil {
		// Propagate persisted state back so subsequent reads (logger, metrics) see it.
		model.Status = fresh.Status
		model.ResourceVersion = fresh.ResourceVersion
	}
	recordReconcileMetric(modelKind, model.Namespace, reason)
	return err
}

// secretToModels maps a Secret update event to the set of LiteLLMModel CRs that
// reference it via spec.secrets[].secretRef.name (D-06 — SEC-09 rotation
// propagation). Uses the field indexer registered in cmd/main.go.
func (r *ModelReconciler) secretToModels(ctx context.Context, obj client.Object) []reconcile.Request {
	return secretToRequests(ctx, r.Client, r.Log, &litellmv1alpha1.LiteLLMModelList{}, obj.GetNamespace(), obj.GetName(), SecretRefIndexField, "secretToModels")
}

// SetupWithManager registers the ModelReconciler with controller-runtime.
//
// Watches:
// - For(&LiteLLMModel{}) — primary watch.
// - Watches(&Secret{}, secretToModels) — SEC-09 rotation propagation via D-06 indexer.
// - WatchesRawSource(TypedFunc) — optional §7.6 safety re-list channel enqueues.
//
// Named("model") — controller registry name.
func (r *ModelReconciler) SetupWithManager(mgr ctrl.Manager, safetyRelistCh ...chan reconcile.Request) error {
	// Initialize the recreate circuit breaker. nil-safe receivers mean tests
	// that leave Churn nil simply get the no-throttle path.
	if r.Churn == nil {
		r.Churn = newChurnGuard()
	}
	if r.RecreateLimit <= 0 {
		r.RecreateLimit = DefaultRecreateLimitPerMin
	}

	b := ctrl.NewControllerManagedBy(mgr).
		For(&litellmv1alpha1.LiteLLMModel{}, builder.WithPredicates()).
		Watches(
			&corev1.Secret{},
			handler.EnqueueRequestsFromMapFunc(r.secretToModels),
			builder.WithPredicates(secretDataChanged()),
		).
		Watches(
			&litellmv1alpha1.LiteLLMConnection{},
			handler.EnqueueRequestsFromMapFunc(r.connectionToModels),
			builder.WithPredicates(connectionReadyTransition()),
		).
		WithOptions(transientBackoffOptions()).
		Named("model")

	if src := BootEventsSource(r.BootEvents); src != nil {
		b = b.WatchesRawSource(src)
	}

	if src := ConnectionRebuiltSource(r.ConnectionRebuilt, r.connectionToModels); src != nil {
		b = b.WatchesRawSource(src)
	}

	// Wire optional safety re-list channel as a typed-func source so the
	// Runnable can enqueue Models without adding a RequeueAfter path
	// (REL-02 compliance). The source.TypedFunc must return promptly
	// after spawning the drain loop as a goroutine, because controller-runtime
	// calls TypedFunc.Start synchronously and a blocking implementation
	// prevents the controller from completing its Start phase.
	if len(safetyRelistCh) > 0 && safetyRelistCh[0] != nil {
		ch := safetyRelistCh[0]
		b = b.WatchesRawSource(source.TypedFunc[reconcile.Request](
			func(ctx context.Context, q workqueue.TypedRateLimitingInterface[reconcile.Request]) error {
				go func() {
					for {
						select {
						case <-ctx.Done():
							return
						case req, ok := <-ch:
							if !ok {
								return
							}
							q.Add(req)
						}
					}
				}()
				return nil
			},
		))
	}

	return b.Complete(r)
}

// canonicalJSON produces RFC 8785-approximated canonical JSON for hashing.
// Sorted keys + standard json.Marshal. For the operator's use case (no float
// precision concerns, integer/string values from LiteLLM params), this is
// sufficient for the AC-R1 steady-state hash (D-01 Claude's Discretion).
func canonicalJSON(v any) ([]byte, error) {
	return canonicalMarshal(v)
}

// modelInfoApplied reports whether a LiteLLM row already carries every
// rendered model_info value. LiteLLM adds keys of its own, so keys the render
// does not set are ignored.
func modelInfoApplied(row litellm.ModelInfo, infoMap map[string]any) bool {
	raw, err := json.Marshal(row)
	if err != nil {
		return false
	}
	var have map[string]any
	if err := json.Unmarshal(raw, &have); err != nil {
		return false
	}
	for k, want := range infoMap {
		if k == "id" {
			continue
		}
		a, _ := canonicalJSON(want)
		b, _ := canonicalJSON(have[k])
		if string(a) != string(b) {
			return false
		}
	}
	return true
}

// infoHash returns the SHA-256 (hex) of the canonical-JSON model_info map,
// excluding the operator-managed `id` overlay. Used to detect model_info
// changes that require a delete+recreate: LiteLLM POST /model/update rewrites
// litellm_params + updated_by only and NEVER persists the model_info blob, so
// the operator must recreate (POST /model/new) on any model_info change. The
// `id` overlay oscillates (null on create, resolved UUID on update) and is
// excluded so the hash is stable across create/update reconciles (mirrors the
// D-01 currentRenderedHash exclusion).
func infoHash(infoMap map[string]any) string {
	m := make(map[string]any, len(infoMap))
	for k, v := range infoMap {
		if k == "id" {
			continue
		}
		m[k] = v
	}
	// infoMap originates from json.Unmarshal, so it holds only JSON-marshalable
	// types; canonicalJSON cannot fail here (the sibling currentRenderedHash
	// path propagates the error only because it shares the helper generically).
	b, _ := canonicalJSON(m)
	sum := sha256.Sum256(b)
	return fmt.Sprintf("%x", sum)
}

// ensureDefaultAccessGroup injects access_groups:[group] into the rendered
// model_info when the model declares none (absent OR empty list). Existing
// non-empty groups are left untouched, and a present-but-wrong-typed value
// (e.g. a string/object) is preserved as the user's data rather than
// overridden. No-op when group == "". This guarantees every reconciled model
// belongs to at least one access group, and runs at a single point that covers
// both standalone LiteLLMModel CRs and Discovery-generated children (children
// are LiteLLMModels reconciled here too).
func ensureDefaultAccessGroup(infoMap map[string]any, group string) {
	if group == "" {
		return
	}
	// Inject ONLY when access_groups is absent or an explicitly empty list.
	// A present-but-wrong-typed value (e.g. a string/object) is the user's
	// data — leave it untouched rather than silently clobbering it; the
	// downstream LiteLLM call will surface any real schema problem.
	if v, present := infoMap["access_groups"]; present {
		if ag, ok := v.([]any); !ok || len(ag) > 0 {
			return
		}
	}
	infoMap["access_groups"] = []any{group}
}

func canonicalMarshal(v any) ([]byte, error) {
	switch typed := v.(type) {
	case map[string]any:
		keys := make([]string, 0, len(typed))
		for k := range typed {
			keys = append(keys, k)
		}
		sort.Strings(keys)

		result := []byte{'{'}
		for i, k := range keys {
			keyBytes, err := json.Marshal(k)
			if err != nil {
				return nil, err
			}
			valBytes, err := canonicalMarshal(typed[k])
			if err != nil {
				return nil, err
			}
			if i > 0 {
				result = append(result, ',')
			}
			result = append(result, keyBytes...)
			result = append(result, ':')
			result = append(result, valBytes...)
		}
		result = append(result, '}')
		return result, nil

	case []any:
		result := []byte{'['}
		for i, elem := range typed {
			b, err := canonicalMarshal(elem)
			if err != nil {
				return nil, err
			}
			if i > 0 {
				result = append(result, ',')
			}
			result = append(result, b...)
		}
		result = append(result, ']')
		return result, nil

	default:
		return json.Marshal(v)
	}
}

// sortedKeys returns the sorted list of keys in a map[string]any.
// Used to populate status.lastRendered.paramsKeys / infoKeys (D-02).
func sortedKeys(m map[string]any) []string {
	if len(m) == 0 {
		return nil
	}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// setDiff returns elements in `a` that are NOT in `b`.
// Used for D-02 shrinkage detection: removedKeys = persistedKeys \ desiredKeys.
func setDiff(a, b []string) []string {
	bSet := make(map[string]struct{}, len(b))
	for _, k := range b {
		bSet[k] = struct{}{}
	}
	var diff []string
	for _, k := range a {
		if _, ok := bSet[k]; !ok {
			diff = append(diff, k)
		}
	}
	return diff
}

// ListModelRequests lists all LiteLLMModel CRs in namespace and returns their
// reconcile.Requests, for the shared SafetyRelistRunnable. Enqueuing them
// drives the §7.6 safety re-list: the Model reconciler re-runs the full
// hash-compare + LiteLLM existence check (D-03 existence-only scope),
// recovering from out-of-band DELETEs the event-driven watch would miss
// (alitellm_operator_drift_corrected_total{action=create_missing}).
func ListModelRequests(ctx context.Context, c client.Client, namespace string) ([]reconcile.Request, error) {
	var modelList litellmv1alpha1.LiteLLMModelList
	if err := c.List(ctx, &modelList, client.InNamespace(namespace)); err != nil {
		return nil, err
	}
	reqs := make([]reconcile.Request, 0, len(modelList.Items))
	for i := range modelList.Items {
		reqs = append(reqs, reconcile.Request{
			NamespacedName: client.ObjectKeyFromObject(&modelList.Items[i]),
		})
	}
	return reqs, nil
}
