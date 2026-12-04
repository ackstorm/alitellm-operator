// SPDX-License-Identifier: MIT

package v1alpha1

import (
	apiextensionsv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
)

// ModelDiscoverySpec defines the desired state of ModelDiscovery — the
// flat _FINALv3 shape (spec §6.3). One ModelDiscovery CR points the
// operator at a single upstream provider (a2a, anthropic, bedrock,
// elevenlabs, gemini, kubeai, openai, or vertex) and generates a fan-out of Kubernetes Model child
// CRs (Pipeline B per spec §3.3). Discovery NEVER calls LiteLLM directly;
// each generated child reconciles into LiteLLM via the Phase 3 Model
// controller (Pipeline A).
//
// Provider field matrix (CR-level CEL XValidation, see markers on the
// ModelDiscovery struct below) per spec §6.3 provider table:
//
//	a2a — no upstream: one candidate per REGISTERED LiteLLMA2AAgent in the
//	      namespace; forbids credentialsSecretRef, region, baseUrl. Child
//	      params.model = <A2A_MODEL_PROVIDER, default a2a1>/<agent name>;
//	      default prefix a2a.
//	anthropic — requires credentialsSecretRef; forbids region, baseUrl.
//	bedrock — requires regions; forbids region, baseUrl; credentialsSecretRef
//	      optional; inferenceProfiles optional.
//	chatgpt — no credential: lists the `chatgpt/<id>` entries of the model
//	      cost map of the LiteLLM at LiteLLMConnection/default's endpoint;
//	      forbids credentialsSecretRef, region, baseUrl.
//	elevenlabs — requires credentialsSecretRef; forbids region, baseUrl.
//	gemini — requires credentialsSecretRef; forbids region, baseUrl.
//	kubeai — requires baseUrl; forbids credentialsSecretRef, region.
//	openai — requires credentialsSecretRef; baseUrl optional; forbids region.
//	vertex — Gemini on Vertex AI (google publisher only); requires
//	      credentialsSecretRef + region (the Vertex location); forbids baseUrl.
//
// spec.regions and spec.inferenceProfiles are bedrock-only.
//
// spec.litellmProvider (optional; spec.type=openai only) overrides the LiteLLM
// pricing-prefix provider used for cost tracking (default: derived from
// spec.type) — e.g. `openrouter` to bill discovered models under OpenRouter's
// cost table without a new provider type. See the LitellmProvider field doc.
//
// MDISC-01 enforces spec.type ∈ {a2a, anthropic, bedrock, chatgpt, elevenlabs, gemini, kubeai, openai, vertex}
// at admission via the +kubebuilder:validation:Enum marker. MDISC-04
// (prefix), MDISC-05 (refresh.interval floor), MDISC-15 (credential
// surface), and MDISC-22/23 (propagation bags) are all schema-side.
type ModelDiscoverySpec struct {
	// Type discriminates the upstream provider. Enforced at admission via
	// the +kubebuilder:validation:Enum marker (MDISC-01). The reconciler
	// dispatches to internal/providers/<type>.go via the registry; per-type
	// branching outside the registry is prohibited (CONTEXT.md D-01).
	//
	// +kubebuilder:validation:Required
	// +kubebuilder:validation:Enum=a2a;anthropic;bedrock;chatgpt;elevenlabs;gemini;kubeai;openai;vertex
	Type string `json:"type"`

	// LitellmProvider overrides the LiteLLM custom_llm_provider used to build
	// each child's litellm_params.model prefix (`<provider>/<rawID>`), which
	// determines the pricing / cost-tracking key. When empty (default) the
	// provider is derived from spec.type (kubeai -> hosted_vllm; all others
	// verbatim). Set it to bill discovered models under an OpenAI-compatible
	// gateway's pricing -- e.g. litellmProvider=openrouter with type=openai and
	// baseUrl=https://openrouter.ai/api/v1 stamps `openrouter/<rawID>` so LiteLLM
	// applies OpenRouter's cost table. Only the pricing prefix changes; the child
	// CR NAME still derives from spec.type/spec.prefix, so switching this on an
	// existing Discovery updates children in place (POST /model/update) rather
	// than recreating them. Restricted by CEL to spec.type=openai (the only
	// OpenAI-compatible discovery wire shape).
	//
	// +optional
	// +kubebuilder:validation:Pattern=`^[a-z0-9_]+$`
	// +kubebuilder:validation:MaxLength=40
	LitellmProvider string `json:"litellmProvider,omitempty"`

	// Prefix is the lowercase DNS-1123 segment prepended to each
	// discovered ID when generating the child Model's metadata.name
	// (final shape: <prefix>.<normalized-id>). The prefix is OPTIONAL at
	// the CRD layer; the reconciler defaults it to lowercased(spec.type)
	// at reconcile time (MDISC-04). The default is NOT a CRD-layer default
	// — keeping the schema thin lets the reconciler own the substitution
	// (matches spec §6.3 prefix semantics line 689-878).
	//
	// Pattern is the DNS-1123 subdomain segment: lowercase alphanumerics
	// with internal hyphens and optional dotted sub-segments. MaxLength=63
	// matches the K8s DNS label budget; the generated child name's full
	// length is validated again at reconcile time against DNS-1123
	// subdomain (253 chars) — see normalization step.
	//
	// +optional
	// +kubebuilder:validation:MaxLength=63
	// +kubebuilder:validation:Pattern=`^[a-z0-9]([-a-z0-9]*[a-z0-9])?(\.[a-z0-9]([-a-z0-9]*[a-z0-9])?)*$`
	Prefix string `json:"prefix,omitempty"`

	// DisablePrefix opts the Discovery out of the per-provider name prefix
	// entirely. When false (the default), the reconciler prepends
	// <prefix>. to every generated child Model name, where prefix is
	// spec.prefix or — when that is empty — lowercased(spec.type)
	// (MDISC-04). When true, the generated child Model's metadata.name (and
	// therefore the LiteLLM public model_name) is the bare normalized
	// discovered ID with NO prefix segment — e.g. claude-fable-5 instead of
	// anthropic.claude-fable-5.
	//
	// SETTING THIS IS A NAME-COLLISION RISK: the prefix exists to namespace
	// children per-provider so two Discovery CRs cannot collide on a child
	// CR name (and a child cannot collide with a hand-written LiteLLMModel).
	// With DisablePrefix=true, the operator no longer guarantees that
	// separation — a collision surfaces as an SSA conflict /
	// ExplicitModelExists skip on the losing Discovery. Safe for a single
	// Discovery whose normalized IDs are known-unique; otherwise leave it
	// false. Mutually exclusive with a non-empty spec.prefix (CEL-enforced).
	//
	// +optional
	DisablePrefix bool `json:"disablePrefix,omitempty"`

	// Aliases are rules that make the Discovery emit
	// router_settings.model_group_alias entries for its generated children.
	// Each rule yields `<prefix><child><suffix> → <child>` for every child
	// matching its Include patterns — e.g. suffix "[1m]" so Claude Code's
	// 1M-context id `claude-opus-5-5[1m]` resolves to `claude-opus-5-5`.
	// Entries land in operator-owned LiteLLMModelAlias CRs named
	// `<discovery>-aliases-<n>` (128 entries each) and are removed when the
	// rules no longer produce them. When two rules produce the same alias
	// name, the later rule wins.
	//
	// +optional
	// +kubebuilder:validation:MaxItems=16
	Aliases []ModelDiscoveryAliasRule `json:"aliases,omitempty"`

	// CredentialsSecretRef points to the Kubernetes Secret carrying the
	// upstream provider's API credentials. Required for anthropic, gemini,
	// openai; required-or-default-chain for bedrock; FORBIDDEN for kubeai
	// (the kubeai provider runs in-cluster without auth — see CONTEXT.md
	// <specifics> line 278). The Secret MUST reside in the same namespace
	// as the ModelDiscovery CR (no cross-namespace resolution in v1alpha1).
	//
	// Required Secret keys per provider (spec §6.3 line 721-737 normative):
	// anthropic: ANTHROPIC_API_KEY
	// bedrock: AWS_ACCESS_KEY_ID, AWS_SECRET_ACCESS_KEY (AWS_SESSION_TOKEN optional)
	// elevenlabs: ELEVENLABS_API_KEY
	// gemini: GEMINI_API_KEY (or GOOGLE_API_KEY)
	// openai: OPENAI_API_KEY
	// kubeai: n/a (no credentialsSecretRef)
	//
	// MDISC-15 is non-negotiable: the credential material is operator-side
	// ONLY. The reconciler MUST NOT propagate any value from this Secret
	// into the generated child Model's spec.params / spec.info /
	// spec.secrets[]. Inference-time credentials flow via spec.secrets[]
	// (the propagation bag), NOT via this field.
	//
	// Discovery uses NEW SecretObjectRef (single Name field) — NOT the
	// SecretKeyRef{Name, Key} used by LiteLLMConnection and Model. The
	// Secret keys are fixed per provider per the normative table above,
	// so the user does not pick a per-key lookup; only the Secret's name
	// is parameterized.
	//
	// +optional
	CredentialsSecretRef *SecretObjectRef `json:"credentialsSecretRef,omitempty"`

	// Region is the Vertex AI location for spec.type=vertex (required
	// there, CEL-forbidden for every other type; Bedrock uses
	// spec.regions). Examples: eu, us (multi-region endpoints
	// aiplatform.<loc>.rep.googleapis.com), global, europe-west1. The
	// listing is location-aware, and each child gets vertex_location =
	// this value unless spec.params sets it.
	//
	// +optional
	// +kubebuilder:validation:Pattern=`^[a-z0-9-]+$`
	Region string `json:"region,omitempty"`

	// Regions is the ordered list of AWS regions for Bedrock discovery
	// (required for spec.type=bedrock, forbidden otherwise). Each
	// region is listed in order and candidates are de-duplicated by child
	// name: the first region that yields a name wins, later duplicates are
	// dropped. Each child gets aws_region_name = the region it was found in.
	// If any region fails to list, the whole refresh fails and no child is
	// created or deleted (children from the healthy regions are kept).
	//
	// +optional
	// +kubebuilder:validation:MinItems=1
	// +kubebuilder:validation:MaxItems=16
	// +kubebuilder:validation:items:Pattern=`^[a-z0-9-]+$`
	// +listType=set
	Regions []string `json:"regions,omitempty"`

	// InferenceProfiles opts Bedrock discovery into cross-region inference
	// profiles (spec.type=bedrock only). It is an ordered list of allowed
	// profile geography prefixes (eu, us, apac, global, …). For an ACTIVE,
	// non-embedding model without ON_DEMAND support in a listed region, the
	// first geography (list order) whose system-defined profile
	// "<geo>.<modelId>" exists is used: the child's params.model becomes
	// bedrock/<geo>.<modelId> while the child NAME stays the base model ID.
	// Within one region, ON_DEMAND always beats a profile; across regions
	// the first region yielding the child name wins (a profile in an
	// earlier region beats ON_DEMAND in a later one). Empty (default) = no
	// profiles. Requires bedrock:ListInferenceProfiles. NOTE: global.
	// profiles may process requests in any AWS region (no data residency).
	//
	// +optional
	// +kubebuilder:validation:MinItems=1
	// +kubebuilder:validation:MaxItems=8
	// +kubebuilder:validation:items:Pattern=`^[a-z-]+$`
	// +listType=set
	InferenceProfiles []string `json:"inferenceProfiles,omitempty"`

	// BaseURL is the upstream provider's base endpoint. Required for
	// kubeai (e.g. "http://kubeai.kubeai.svc/openai/v1"); optional for
	// openai (default OpenAI-platform endpoint applies on omit); forbidden
	// for a2a, anthropic, bedrock, elevenlabs, gemini, vertex.
	//
	// Discovery calls <BaseURL>/models (OpenAI-compatible wire shape) for
	// kubeai + openai variants. For OpenAI-compatible providers (vLLM,
	// Together, Groq, OpenRouter) the user sets spec.type=openai and
	// spec.baseUrl=<provider URL>; the per-request Bearer key comes from
	// spec.credentialsSecretRef. No URL pattern is enforced at the CRD
	// layer; CEL only gates presence/absence per provider type.
	//
	// kubeai-only typed-field overlay (D-07, FIX.txt H-2 2026-05-22):
	// when spec.type=kubeai, the reconciler also overlays
	// spec.baseUrl → spec.params.api_base on each generated child Model,
	// so the LiteLLM proxy can route hosted_vllm/<id> inference requests
	// at runtime. User-supplied params.api_base wins over the auto-overlay
	// (presence check), like every other routing overlay.
	//
	// +optional
	BaseURL string `json:"baseUrl,omitempty"`

	// Params is a pass-through bag of fields propagated VERBATIM into
	// every generated child Model's spec.params (MDISC-23). On top of this
	// bag, the Discovery reconciler overlays two typed fields per child:
	// - model: "<litellm-provider>/<raw-id>" (e.g. "anthropic/claude-3-5-sonnet-20241022";
	//   a Bedrock inference profile ID instead of the raw ID when one is used)
	// - provider routing, only where this bag does not set the key:
	//   aws_region_name (bedrock: the region the model was found in),
	//   vertex_location / vertex_project (vertex), api_base (custom baseUrl)
	// All other keys are forwarded unchanged. {{NAME}} substitution
	// happens on the child Model's own reconcile (§5.2 propagation rule
	// per AC-SEC4-PROPAGATE), NOT on Discovery's reconcile.
	//
	// Any JSON object is accepted (x-kubernetes-preserve-unknown-fields:
	// true). String-typed leaves may carry {{NAME}} placeholders matched
	// against spec.secrets[] on the child's reconcile.
	//
	// +optional
	// +kubebuilder:pruning:PreserveUnknownFields
	Params runtime.RawExtension `json:"params,omitempty"`

	// Info is a pass-through bag of fields propagated VERBATIM into every
	// generated child Model's spec.info (MDISC-23). Keys read per model
	// through spec.infoFrom are added under it: a key set here wins. The
	// child's own reconciler handles the model_info.id overlay (D-04 in
	// Phase 3).
	//
	// Any JSON object is accepted (x-kubernetes-preserve-unknown-fields:
	// true). Same {{NAME}} substitution semantics as Params apply on the
	// child's reconcile.
	//
	// +optional
	// +kubebuilder:pruning:PreserveUnknownFields
	Info runtime.RawExtension `json:"info,omitempty"`

	// InfoFrom fills each child's spec.info from that model's own entry in
	// the provider's GET /models (spec.type openai or kubeai). Each key is a
	// LiteLLM model_info key; each value is a path into the data[] entry:
	//   - `a.b.c` copies the value (e.g. max_input_tokens: context_length).
	//   - `a.b[v]` is true when the list a.b holds v, false when it does not
	//     (e.g. supports_vision: architecture.input_modalities[image]).
	// A missing or null field, or an empty list, writes nothing, so LiteLLM's
	// own cost-map value stands. A key also set in spec.info keeps the
	// spec.info value. Price keys (any key containing "cost" or "pricing")
	// are rejected: a price in model_info makes LiteLLM bill tokens at that
	// rate instead of the cost the provider reports per response. A path
	// that matches nothing writes nothing.
	//
	// +optional
	// +kubebuilder:validation:MaxProperties=32
	// +kubebuilder:validation:XValidation:rule="self.all(k, !k.contains('cost') && !k.contains('pricing'))",message="spec.infoFrom must not set a price key (cost or pricing): LiteLLM would bill at that rate instead of the provider-reported cost"
	InfoFrom map[string]string `json:"infoFrom,omitempty"`

	// InfoValues translates the text values spec.infoFrom reads, per key:
	// gateway value → the value written to spec.info, any JSON (e.g.
	// `mode: {language: completion}` or `supports_vision: {"yes": true}`,
	// a real boolean). A value with no entry is written as is; numbers and
	// the booleans of `[v]` are never translated. A key that is not in
	// spec.infoFrom does nothing (CEL cannot check it: the values are
	// untyped JSON).
	//
	// +optional
	// +kubebuilder:validation:MaxProperties=32
	InfoValues map[string]map[string]apiextensionsv1.JSON `json:"infoValues,omitempty"`

	// Secrets is the substitution map PROPAGATED verbatim into every
	// generated child Model's spec.secrets[] (MDISC-23). Discovery does
	// NOT perform substitution itself — the propagated entries ride along
	// and the Phase 3 Model reconciler substitutes them on the child's
	// own reconcile (AC-SEC4-PROPAGATE).
	//
	// MDISC-15 enforces a STRICT boundary with spec.credentialsSecretRef:
	// credentials used to call the upstream provider's discovery endpoint
	// are NEVER reused for inference. Users who need an inference-time
	// secret declare it here independently of credentialsSecretRef. A
	// post-render canary asserts no credentialsSecretRef material appears
	// in any generated child's rendered fields (CONTEXT.md anti-pattern
	// line 1021).
	//
	// SEC-03 uniqueness of spec.secrets[].as values is enforced as a
	// runtime check on the child Model's reconcile;
	// the CEL admission alternative is deferred per the same v1alpha1
	// limitation documented in model_types.go:87-93.
	//
	// +optional
	Secrets []SecretSubstitution `json:"secrets,omitempty"`

	// Filters narrows the post-provider-list candidate set via RE2
	// include/exclude patterns matched against the raw provider-returned
	// ID. Empty (absent) Filters means "no filtering" (all provider IDs
	// become candidates). Per spec §6.3: include FIRST (strict — empty
	// match-set surfaces as Ready=False, reason=UpstreamInvalid), then
	// exclude (lenient — empty match-set is fine).
	//
	// Filter-order divergence from autoconfig is intentional: autoconfig
	// applies exclude first then include (src/generator.py:324); the spec
	// mandates include first then exclude. **Spec wins** — see
	// CONTEXT.md D-11 line 118 and PATTERNS.md anti-pattern line 1031.
	// Codes this and ships a regression test exercising the
	// order with overlapping patterns.
	//
	// +optional
	Filters *ModelDiscoveryFilters `json:"filters,omitempty"`

	// Refresh controls the periodic provider-list cadence. The
	// reconciler returns ctrl.Result{RequeueAfter: spec.refresh.interval}
	// on success (D-08); transient errors short-circuit through the
	// controller-runtime workqueue exponential backoff (REL-02 pattern).
	// The CEL floor of 1 minute (MDISC-05) is enforced at the resource
	// root, see the +kubebuilder:validation:XValidation marker on
	// ModelDiscovery.
	//
	// +kubebuilder:validation:Required
	Refresh ModelDiscoveryRefresh `json:"refresh"`
}

// SecretObjectRef is the v1alpha1 ModelDiscovery-only shape for
// referencing a Kubernetes Secret by Name (NO Key field). The Secret
// MUST reside in the same namespace as the referring CR.
//
// Diverges intentionally from SecretKeyRef{Name, Key} (used by
// LiteLLMConnection.masterKeySecretRef and Model.spec.secrets[]
// SecretSubstitution.SecretRef): the keys are FIXED per provider per
// spec §6.3 (e.g. ANTHROPIC_API_KEY for anthropic, AWS_ACCESS_KEY_ID
// + AWS_SECRET_ACCESS_KEY for bedrock), so the user does not pick a
// per-key lookup; only the Secret's name is parameterized. See
// CONTEXT.md <canonical_refs> line 227 and PATTERNS.md line 104.
type SecretObjectRef struct {
	// Name of the Kubernetes Secret resource in the ModelDiscovery's
	// namespace. Required and non-empty.
	//
	// +kubebuilder:validation:Required
	// +kubebuilder:validation:MinLength=1
	Name string `json:"name"`
}

// ModelDiscoveryAliasRule renders one alias per matching generated child:
// `<prefix><child><suffix> → <child>`. At least one of Prefix/Suffix is
// required (CEL). The charset mirrors LiteLLMModelAlias entry names; Prefix
// must start alphanumeric because alias names do.
//
// +kubebuilder:validation:XValidation:rule="has(self.prefix) || has(self.suffix)",message="an alias rule needs prefix or suffix"
type ModelDiscoveryAliasRule struct {
	// Prefix prepended to the child name, e.g. "anthropic/".
	//
	// +optional
	// +kubebuilder:validation:MaxLength=64
	// +kubebuilder:validation:Pattern=`^[A-Za-z0-9][A-Za-z0-9._:/@+\[\]-]*$`
	Prefix string `json:"prefix,omitempty"`

	// Suffix appended to the child name, e.g. "[1m]".
	//
	// +optional
	// +kubebuilder:validation:MaxLength=64
	// +kubebuilder:validation:Pattern=`^[A-Za-z0-9._:/@+\[\]-]+$`
	Suffix string `json:"suffix,omitempty"`

	// Include is a list of RE2 patterns matched against the child name
	// (`metadata.name` of the generated LiteLLMModel), implicitly anchored
	// with "^" like spec.filters. Empty = every child. A pattern matching
	// nothing is NOT an error (the model may simply not exist yet).
	//
	// +optional
	// +kubebuilder:validation:MaxItems=32
	Include []string `json:"include,omitempty"`
}

// ModelDiscoveryFilters carries the RE2 include/exclude pattern lists
// applied to the raw provider-returned candidate IDs. Empty (absent)
// means "no filtering"; an empty slice on either side is identical to
// absent. Per spec §6.3, both lists use RE2 syntax and are
// anchored-from-start (the autoconfig matches_any semantics).
//
// RE2 compile validity is a RUNTIME concern (CEL has no regex-compile
// primitive). codes the compile + classification — invalid
// patterns surface as Ready=False, reason=InvalidConfig with a message
// naming the offending pattern.
type ModelDiscoveryFilters struct {
	// Include narrows the candidate set: a candidate ID is admitted only
	// if it matches at least one pattern in Include. Empty (or absent)
	// Include means "admit all" (no narrowing). If Include is non-empty
	// and matches ZERO provider IDs, the reconcile surfaces Ready=False,
	// reason=UpstreamInvalid (operator-intent vs upstream-reality drift).
	//
	// +optional
	// +listType=atomic
	Include []string `json:"include,omitempty"`

	// Exclude removes candidates from the post-Include set: a candidate
	// is filtered out if it matches any pattern in Exclude. Empty (or
	// absent) Exclude means "exclude nothing". Exclude is forward-looking
	// defense — zero matches is fine (lenient semantics per spec §6.3).
	//
	// +optional
	// +listType=atomic
	Exclude []string `json:"exclude,omitempty"`
}

// ModelDiscoveryRefresh controls the periodic refresh cadence. The
// reconciler returns ctrl.Result{RequeueAfter: Interval} on every
// successful refresh (D-08). The 1-minute floor is enforced at the
// resource root via a +kubebuilder:validation:XValidation CEL rule
// (MDISC-05): duration(self.spec.refresh.interval) >= duration('1m').
type ModelDiscoveryRefresh struct {
	// Interval is the cadence between two successive provider-list
	// reconciles. metav1.Duration accepts kubectl-friendly strings like
	// "5m", "1h", "30m". CEL floor of 1m is enforced at admission.
	//
	// +kubebuilder:validation:Required
	Interval metav1.Duration `json:"interval"`
}

// ModelDiscoveryStatus defines the observed state of ModelDiscovery —
// the _FINALv3 status surface (MDISC-26, renamed from _FINALv2's
// "registeredNames[]" vocabulary to "generatedChildren[]" to reflect
// the Pipeline B K8s-child-CR-emission model).
//
// Spec §6.3 invariant:
//
//	discoveredCount == generatedCount
//	 + len(skippedCandidates)
//	 + len(failedCandidates)
//
// (Filtered-out names are NOT counted in discoveredCount.)
//
// Two condition types are written on every reconcile (each idempotent
// via apimeta.SetStatusCondition):
//
//	Ready — top-level readiness with reasons:
//	 {Synced, SourceUnreachable, AuthFailed,
//	 SecretNotFound, InvalidConfig, UpstreamInvalid}
//	 NOTE: LiteLLMUnavailable and LiteLLMRejected are
//	 NOT Discovery-level reasons (MDISC-27 — Discovery
//	 never calls LiteLLM). Those reasons surface on the
//	 child Model's status.
//
//	SourceReachable — provider-list reachability with reasons:
//	 {Ok, Unreachable, AuthFailed}
//	 Used as the gate for vanish-detection (D-09): the
//	 diff-and-delete step is skipped when this is False.
type ModelDiscoveryStatus struct {
	// ObservedGeneration is the metadata.generation of the ModelDiscovery
	// the reconciler most recently processed successfully (OWN-08).
	//
	// +optional
	ObservedGeneration int64 `json:"observedGeneration,omitempty"`

	// Conditions carries the metav1.Condition list. Two condition types
	// are populated on every reconcile:
	//
	// Ready — reasons: Synced, SourceUnreachable, AuthFailed,
	// SecretNotFound, InvalidConfig, UpstreamInvalid.
	// LiteLLMUnavailable and LiteLLMRejected are
	// NOT valid here (MDISC-27 + spec §6.0).
	//
	// SourceReachable — reasons: Ok, Unreachable, AuthFailed.
	// The atomic-refresh-snapshot vanish guard
	// (D-09) gates diff-and-delete on
	// SourceReachable=True.
	//
	// +optional
	// +patchMergeKey=type
	// +patchStrategy=merge
	Conditions []metav1.Condition `json:"conditions,omitempty" patchStrategy:"merge" patchMergeKey:"type"`

	// DiscoveredCount is the size of the post-filter candidate set on
	// the most recent successful refresh (filtered-out IDs are NOT
	// counted). Maintains the invariant noted on ModelDiscoveryStatus's
	// godoc above.
	//
	// Always serialized (value type, defaults to 0). The +optional marker
	// only relaxes CRD required-field validation; it is never absent.
	// +optional
	// +kubebuilder:default=0
	DiscoveredCount int32 `json:"discoveredCount"`

	// GeneratedCount is len(GeneratedChildren) — the number of child
	// Model CRs the Discovery currently owns (SSA-applied with
	// ownerReferences[controller=true, blockOwnerDeletion=true] +
	// labels[litellm.ackstorm.ai/generated-by=<this>]).
	//
	// Always serialized (value type, defaults to 0). The +optional marker
	// only relaxes CRD required-field validation; it is never absent.
	// +optional
	// +kubebuilder:default=0
	GeneratedCount int32 `json:"generatedCount"`

	// GeneratedChildren lists the metadata.name of every owned child
	// Model CR (sorted for deterministic kubectl get -o yaml output).
	// On the next reconcile, the reconciler uses a label-selector
	// (litellm.ackstorm.ai/generated-by=<this>) for ACTUAL ownership
	// enumeration; this list is a status echo for human inspection, not
	// the source of truth.
	//
	// +optional
	GeneratedChildren []string `json:"generatedChildren,omitempty"`

	// SkippedCandidates records candidates that were NOT generated as
	// child Models because of K8s-native conflict resolution. Each entry
	// names the candidate and the reason.
	//
	// Reason enum (spec §6.3 line 870 normative — exhaustive):
	// ExplicitModelExists — a child with the same name already exists
	// and its controller ownerRef does NOT point
	// at this Discovery (MDISC-14).
	// Conflict — a child with the same name exists and is
	// owned by a DIFFERENT ModelDiscovery
	// (MDISC-13). OwnedBy names the winner.
	// Renamed from `DuplicateDiscovery` for
	// cross-kind consistency (ADR-0001).
	// InvalidDiscoveredName — the candidate's normalized name failed
	// DNS-1123 subdomain validation (MDISC-11).
	//
	// +optional
	SkippedCandidates []SkippedCandidate `json:"skippedCandidates,omitempty"`

	// FailedCandidates records candidates whose SSA write to the K8s
	// apiserver failed for a reason other than name collision. Each
	// entry names the candidate and the reason.
	//
	// Reason enum (spec §6.3 + MDISC-26 _FINALv3 narrowing):
	// ChildCRWriteFailed — the K8s apiserver rejected the SSA patch
	// (server timeout, rate-limit, service
	// unavailable, SSA field conflict, etc.).
	//
	// _FINALv3 narrowed this enum to a SINGLE value (MDISC-26 / D-10):
	// LiteLLMRejected and LiteLLMUnavailable are NOT valid here because
	// Discovery never calls LiteLLM (MDISC-27). Those reasons surface on
	// the child Model's status instead.
	//
	// +optional
	FailedCandidates []FailedCandidate `json:"failedCandidates,omitempty"`

	// LastRefreshAt is the timestamp of the most recent SUCCESSFUL
	// provider-list reconcile (NOT every reconcile attempt — transient
	// failures do not update this field). Mirrors Phase 3's
	// LastRendered.At pattern (model_types.go:237-243).
	//
	// +optional
	LastRefreshAt *metav1.Time `json:"lastRefreshAt,omitempty"`
}

// SkippedCandidate records a candidate that was NOT generated as a
// child Model due to K8s-native conflict resolution (MDISC-13 / 14 / 11).
// The Reason enum is exhaustive per spec §6.3 line 870.
type SkippedCandidate struct {
	// Name is the normalized candidate name (post-prefix +
	// normalization, the value that would have become the child Model's
	// metadata.name).
	//
	// +kubebuilder:validation:Required
	// +kubebuilder:validation:MinLength=1
	Name string `json:"name"`

	// Reason classifies the skip. Exhaustive enum per spec §6.3:
	// ExplicitModelExists — name collides with a user-authored Model
	// (no controller ownerRef back at this
	// Discovery) — MDISC-14.
	// Conflict — name collides with a child owned by a
	// different ModelDiscovery — MDISC-13.
	// OwnedBy names the winner
	// (<Kind>/<Name>/<UID>). Renamed from
	// `DuplicateDiscovery` for cross-kind
	// consistency (ADR-0001).
	// InvalidDiscoveredName — normalized name failed DNS-1123 subdomain
	// validation — MDISC-11.
	//
	// +kubebuilder:validation:Required
	// +kubebuilder:validation:Enum=ExplicitModelExists;Conflict;InvalidDiscoveredName
	Reason string `json:"reason"`

	// OwnedBy is the <namespace>/<name> of the ModelDiscovery winning a
	// Conflict collision. Empty for ExplicitModelExists (no Discovery
	// owns the conflicting child) and InvalidDiscoveredName (no
	// collision — the candidate's own name was rejected).
	//
	// +optional
	OwnedBy string `json:"ownedBy,omitempty"`

	// Message is a free-form diagnostic. Per §9.1, MUST NOT contain
	// secret material (no leaked AWS keys, no Anthropic API keys, no
	// Bearer tokens — the post-render canary asserts this).
	//
	// +optional
	Message string `json:"message,omitempty"`
}

// FailedCandidate records a candidate whose K8s apiserver write
// (Server-Side Apply patch) failed for a non-collision reason. The
// Reason enum is intentionally single-valued in _FINALv3: Discovery
// never calls LiteLLM, so LiteLLMRejected / LiteLLMUnavailable are NOT
// Discovery-level reasons (MDISC-26 / D-10). See CONTEXT.md
// <specifics> line 284 and PATTERNS.md line 1037.
type FailedCandidate struct {
	// Name is the normalized candidate name (post-prefix +
	// normalization, the value that would have become the child Model's
	// metadata.name).
	//
	// +kubebuilder:validation:Required
	// +kubebuilder:validation:MinLength=1
	Name string `json:"name"`

	// Reason classifies the failure. Single-valued enum per _FINALv3
	// (MDISC-26): only ChildCRWriteFailed is valid; LiteLLMRejected and
	// LiteLLMUnavailable have been retired from Discovery-level reasons
	// (MDISC-27 — Discovery never calls LiteLLM; those reasons surface
	// on the child Model's status instead).
	//
	// +kubebuilder:validation:Required
	// +kubebuilder:validation:Enum=ChildCRWriteFailed
	Reason string `json:"reason"`

	// Message is a free-form diagnostic. Per §9.1, MUST NOT contain
	// secret material — AWS error strings are sanitized via the
	// reconciler's sanitizeAWSError helper before surfacing here.
	//
	// +optional
	Message string `json:"message,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:scope=Namespaced,shortName=mdisc,categories=litellm
// +kubebuilder:printcolumn:name="Type",type=string,JSONPath=".spec.type"
// +kubebuilder:printcolumn:name="Ready",type=string,JSONPath=".status.conditions[?(@.type=='Ready')].status"
// +kubebuilder:printcolumn:name="Reason",type=string,JSONPath=".status.conditions[?(@.type=='Ready')].reason"
// +kubebuilder:printcolumn:name="Discovered",type=integer,JSONPath=".status.discoveredCount"
// +kubebuilder:printcolumn:name="Generated",type=integer,JSONPath=".status.generatedCount"
// +kubebuilder:printcolumn:name="Age",type=date,JSONPath=".metadata.creationTimestamp"
// +kubebuilder:validation:XValidation:rule="self.spec.type != 'a2a' || (!has(self.spec.credentialsSecretRef) && !has(self.spec.region) && !has(self.spec.baseUrl))",message="a2a forbids spec.credentialsSecretRef/spec.region/spec.baseUrl"
// +kubebuilder:validation:XValidation:rule="self.spec.type != 'anthropic' || (has(self.spec.credentialsSecretRef) && !has(self.spec.region) && !has(self.spec.baseUrl))",message="anthropic requires spec.credentialsSecretRef and forbids spec.region/spec.baseUrl"
// +kubebuilder:validation:XValidation:rule="self.spec.type != 'bedrock' || (has(self.spec.regions) && !has(self.spec.region) && !has(self.spec.baseUrl))",message="bedrock requires spec.regions and forbids spec.region/spec.baseUrl"
// +kubebuilder:validation:XValidation:rule="self.spec.type != 'chatgpt' || (!has(self.spec.credentialsSecretRef) && !has(self.spec.region) && !has(self.spec.baseUrl))",message="chatgpt forbids spec.credentialsSecretRef/spec.region/spec.baseUrl"
// +kubebuilder:validation:XValidation:rule="!has(self.spec.regions) || self.spec.type == 'bedrock'",message="spec.regions is only allowed with spec.type=bedrock"
// +kubebuilder:validation:XValidation:rule="!has(self.spec.inferenceProfiles) || self.spec.type == 'bedrock'",message="spec.inferenceProfiles is only allowed with spec.type=bedrock"
// +kubebuilder:validation:XValidation:rule="self.spec.type != 'elevenlabs' || (has(self.spec.credentialsSecretRef) && !has(self.spec.region) && !has(self.spec.baseUrl))",message="elevenlabs requires spec.credentialsSecretRef and forbids spec.region/spec.baseUrl"
// +kubebuilder:validation:XValidation:rule="self.spec.type != 'gemini' || (has(self.spec.credentialsSecretRef) && !has(self.spec.region) && !has(self.spec.baseUrl))",message="gemini requires spec.credentialsSecretRef and forbids spec.region/spec.baseUrl"
// +kubebuilder:validation:XValidation:rule="self.spec.type != 'kubeai' || (has(self.spec.baseUrl) && !has(self.spec.credentialsSecretRef) && !has(self.spec.region))",message="kubeai requires spec.baseUrl and forbids spec.credentialsSecretRef/spec.region"
// +kubebuilder:validation:XValidation:rule="self.spec.type != 'openai' || (has(self.spec.credentialsSecretRef) && !has(self.spec.region))",message="openai requires spec.credentialsSecretRef and forbids spec.region"
// +kubebuilder:validation:XValidation:rule="self.spec.type != 'vertex' || (has(self.spec.credentialsSecretRef) && has(self.spec.region) && !has(self.spec.baseUrl))",message="vertex requires spec.credentialsSecretRef and spec.region and forbids spec.baseUrl"
// +kubebuilder:validation:XValidation:rule="!has(self.spec.litellmProvider) || self.spec.type == 'openai'",message="spec.litellmProvider override is only allowed with spec.type=openai"
// +kubebuilder:validation:XValidation:rule="!has(self.spec.infoFrom) || self.spec.type in ['openai', 'kubeai']",message="spec.infoFrom is only allowed with spec.type=openai or kubeai"
// +kubebuilder:validation:XValidation:rule="duration(self.spec.refresh.interval) >= duration('1m')",message="spec.refresh.interval must be >= 1m"
// +kubebuilder:validation:XValidation:rule="!(has(self.spec.disablePrefix) && self.spec.disablePrefix) || !has(self.spec.prefix)",message="spec.prefix and spec.disablePrefix are mutually exclusive"

// LiteLLMModelDiscovery is the Schema for the litellmmodeldiscoveries API — the
// first Pipeline B CRD (spec §3.3 / §7.1, _FINALv3 two-pipeline model).
// A LiteLLMModelDiscovery CR points the operator at one upstream provider
// (a2a, anthropic, bedrock, elevenlabs, gemini, kubeai, openai, or vertex) and reconciles
// discovered IDs into a fan-out of Kubernetes LiteLLMModel child CRs in
// WATCH_NAMESPACE. Discovery NEVER calls LiteLLM directly; each child
// reconciles into LiteLLM via the Phase 3 LiteLLMModel controller.
//
// The CR-level XValidation rules above enforce the per-type
// required/forbidden field matrix from spec §6.3 (provider table) plus
// the MDISC-05 refresh-interval 1-minute floor. SEC-03 list-uniqueness
// for spec.secrets[].as is deferred to the child LiteLLMModel's runtime check
// (same Kubernetes 1.31 CEL-library limitation documented in
// model_types.go:87-93 — reuse the same runtime check from).
//
// MDISC-22 — required Secret keys per provider are FIXED per spec §6.3:
//
//	anthropic: ANTHROPIC_API_KEY
//	bedrock: AWS_ACCESS_KEY_ID, AWS_SECRET_ACCESS_KEY (AWS_SESSION_TOKEN optional)
//	elevenlabs: ELEVENLABS_API_KEY
//	gemini: GEMINI_API_KEY (or GOOGLE_API_KEY per provider docs)
//	openai: OPENAI_API_KEY
//	vertex: VERTEX_CREDENTIALS (service-account JSON key)
//	kubeai: n/a (no credentialsSecretRef)
//
// The reconciler validates required keys at credential-resolution time
// and surfaces SecretNotFound if any required key is missing.
//
// The Discovery finalizer is "modeldiscoveries.litellm.ackstorm.ai/
// finalizer" (mirrors Phase 3's models.litellm.ackstorm.ai/finalizer).
// It issues NO LiteLLM call — its only work is waiting for owned
// children to drain via blockOwnerDeletion=true cascade, then removing
// itself. Each child LiteLLMModel's own finalizer issues POST /model/delete on
// the LiteLLM side (Phase 3 model_controller.go).
type LiteLLMModelDiscovery struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   ModelDiscoverySpec   `json:"spec,omitempty"`
	Status ModelDiscoveryStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// LiteLLMModelDiscoveryList contains a list of LiteLLMModelDiscovery.
type LiteLLMModelDiscoveryList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []LiteLLMModelDiscovery `json:"items"`
}

func init() {
	SchemeBuilder.Register(&LiteLLMModelDiscovery{}, &LiteLLMModelDiscoveryList{})
}
