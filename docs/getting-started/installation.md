# Installation

Install `alitellm-operator` into a Kubernetes cluster. The operator
manages an EXISTING LiteLLM proxy — it does NOT deploy LiteLLM itself.

## Prerequisites

- **Kubernetes >= 1.27** with `kubectl` configured.
- **Helm 3.13+** (for the OCI install path).
- A running **LiteLLM 1.83.10** (or compatible) proxy reachable from
  the cluster at a known Service DNS address.
- A Kubernetes **Secret** in the watch namespace holding the LiteLLM
  master key (`sk-...`).

Source builds additionally need: Docker (for the devtools container),
Go 1.24.13, kubebuilder v4.4.0, controller-runtime v0.19.4. See
[Development](../developer-guide/development.md) — the host needs only
Docker; the devtools container ships the rest.

## Helm — OCI registry (recommended)

The command below installs the latest published chart. For
reproducible deploys, pin `--version <X.Y.Z>` to a release listed on
the [Releases page](https://github.com/ackstorm/alitellm-operator/releases).

```bash
helm install alitellm-operator \
  oci://ghcr.io/ackstorm/charts/alitellm-operator \
  --namespace litellm --create-namespace
```

`helm upgrade` is the standard upgrade path; the chart bundles the CRDs
under `templates/` (with `helm.sh/resource-policy: keep`) so upgrades
roll CRDs forward and `helm uninstall` preserves any CRs you authored.

## Install scope

The chart value `scope` decides where the chart may create objects. Choose
one per cluster and do not mix the two.

|                              | `scope: cluster` (default)                         | `scope: namespace`                                        |
|------------------------------|----------------------------------------------------|-----------------------------------------------------------|
| Releases per cluster         | one                                                | one per namespace, as many as you need                    |
| CRDs                         | installed by the chart (`installCRDs`)             | never installed; apply them once per cluster (below)      |
| Cluster-wide objects         | ToolHive reader ClusterRole, key-secrets ClusterRole | none: no ClusterRole, ClusterRoleBinding or CRD          |
| ToolHive discovery reads     | any namespace                                      | the release namespace only                                |
| `LiteLLMKey` Secrets         | the namespaces in `keySecretNamespaces`            | the release namespace only; `keySecretNamespaces` must stay empty |

```bash
helm install alitellm-operator \
  oci://ghcr.io/ackstorm/charts/alitellm-operator \
  --namespace customer-a --create-namespace --set scope=namespace
```

With `scope: namespace` nothing leaves the namespace. Leave
`LiteLLMMCPServerDiscovery.spec.toolhive.namespaces` and
`LiteLLMKey.spec.secretRef.namespace` empty: both mean the CR's own namespace.
A CR that names another namespace is refused by Kubernetes and says so in its
status (`SourceUnreachable` on the discovery, `SecretAccessDenied` on the key).

### CRDs for `scope: namespace`

A CRD is a cluster object, so these installs get the CRDs from the repository's
`config/crd`, applied once per cluster. Use v0.10.17 or later: earlier tags
leave `LiteLLMModelAlias` out of that bundle.

By hand:

```bash
kubectl apply -k "https://github.com/ackstorm/alitellm-operator/config/crd?ref=v<X.Y.Z>"
```

With Flux, following the release tags the same way the chart does:

```yaml
apiVersion: source.toolkit.fluxcd.io/v1
kind: GitRepository
metadata:
  name: alitellm-operator
  namespace: flux-system
spec:
  interval: 1h
  url: https://github.com/ackstorm/alitellm-operator
  ref:
    semver: ">=0.10.17 <0.11.0"
---
apiVersion: kustomize.toolkit.fluxcd.io/v1
kind: Kustomization
metadata:
  name: alitellm-operator-crds
  namespace: flux-system
spec:
  interval: 1h
  path: ./config/crd
  prune: false          # removing this object must never delete the CRDs and every CR
  sourceRef:
    kind: GitRepository
    name: alitellm-operator
```

The CRDs must be at least as new as the newest operator in the cluster:
upgrade them before the operators.

## Kustomize — local clone (alternative)

```bash
git clone https://github.com/ackstorm/alitellm-operator.git
cd alitellm-operator
kubectl --namespace litellm apply -k config/default
```

## Verify

```bash
kubectl -n litellm get pods
# alitellm-operator-... 1/1 Running
kubectl -n litellm get crd | grep litellm.ackstorm.ai
```

## Helm values

The chart exposes a deliberately small surface. Defaults are
production-suitable for a small dogfood cluster.

| Value                          | Default                                       | Notes                                                                                          |
|--------------------------------|-----------------------------------------------|------------------------------------------------------------------------------------------------|
| `scope`                        | `cluster`                                     | `cluster` or `namespace`: where the chart may create objects. See [Install scope](#install-scope). |
| `installCRDs`                  | `true`                                        | `scope: cluster` only. Set `false` when CRDs are managed out-of-band (Flux/ArgoCD CRD reconciler). `scope: namespace` never installs CRDs. |
| `image.repo`                   | `ghcr.io/ackstorm/alitellm-operator`          | Container image.                                                                               |
| `image.tag`                    | matches chart `appVersion`                    | Auto-bumped by release CI; see [Releases](https://github.com/ackstorm/alitellm-operator/releases). |
| `image.pullPolicy`             | `IfNotPresent`                                |                                                                                                |
| `watchNamespace`               | `""` → install namespace                      | Single namespace the operator reconciles; CRs elsewhere are ignored (SCOPE-04). Empty defaults to the install namespace (`.Release.Namespace`) so RBAC, the leader-election lease, and `LiteLLMConnection/default` stay co-located. Set explicitly only to watch a *different* namespace — you must then provision matching RBAC there (this chart binds RBAC in the install namespace). |
| `toolhive.enabled`             | `true`                                        | Grants read on ToolHive `MCPServer` / `VirtualMCPServer` / `MCPRemoteProxy`: a ClusterRole with `scope: cluster`, a Role in the release namespace with `scope: namespace`. |
| `metrics.serviceMonitor.enabled` | `false`                                     | Set `true` when prometheus-operator is installed; renders the ServiceMonitor stub.             |
| `safetyRelistInterval`         | `""` (operator default `10m`)                 | Per-reconciler vanish-probe cadence. Maps to `LITELLM_OPERATOR_SAFETY_RELIST_INTERVAL`. Floor 5s. |
| `keySecretNamespaces`          | `[]`                                          | `scope: cluster` only. Namespaces a `LiteLLMKey` may write its key Secret to. Each gets a RoleBinding granting the operator `get`/`create`/`delete` on Secrets there. With `scope: namespace` a non-empty list fails the render. See [LiteLLMKey](../user-guide/key.md). |
| `extraEnv`                     | `[]`                                          | Extra `{name, value}` env entries on the manager container.                                    |
| `resources`                    | unset → kustomize defaults                    | Manager container CPU / memory.                                                                |

Other knobs (replicas, nodeSelector, tolerations, leader-election, …)
are kustomize-locked. To expose more, edit
`scripts/kustomize-to-helm.sh` + `values.yaml` and run `make helm-sync`.

Example `values.yaml` (omit `image.tag` to use the chart's bundled
default, which matches `appVersion`):

```yaml
# watchNamespace omitted → operator watches its install namespace.
# Install into the namespace you want watched: `helm install -n litellm ...`.
toolhive:
  enabled: false           # cluster has no ToolHive CRDs
safetyRelistInterval: 30m  # large CR catalogue, prefer fewer LiteLLM probes
extraEnv:
  - name: LITELLM_OPERATOR_LOG_LEVEL
    value: debug
```

## Environment variables (manager container)

The operator reads runtime config from a small env-var surface:

| Variable                                    | Default     | Description                                                                                            |
|---------------------------------------------|-------------|--------------------------------------------------------------------------------------------------------|
| `WATCH_NAMESPACE`                           | `default` (raw manifest); Helm sets it from `watchNamespace`, which defaults to the install namespace | Single namespace the operator reconciles — exactly one, not a list. A comma/space-separated value is rejected at startup (the operator aborts). Also pins the leader-election lease and `LiteLLMConnection/default`. |
| `LITELLM_OPERATOR_SAFETY_RELIST_INTERVAL`   | unset → `10m` | Vanish-probe cadence per reconciler kind. Floor `5s`; sub-floor values are rejected at startup.       |
| `METRICS_BIND_ADDRESS`                      | `:8080`     | Prometheus metrics listener.                                                                           |
| `HEALTH_PROBE_BIND_ADDRESS`                 | `:8081`     | controller-runtime healthz / readyz.                                                                   |

The operator does NOT read `LITELLM_BASE_URL` / `LITELLM_API_KEY` —
LiteLLM connectivity is declared via the `LiteLLMConnection/default`
CR + its `masterKeySecretRef`.

## Upgrading

```bash
helm upgrade alitellm-operator \
  oci://ghcr.io/ackstorm/charts/alitellm-operator \
  --version <new-version> -n <namespace>
```

CRDs roll forward automatically (since v0.3.2). Verify a new schema
landed with e.g.:

```bash
kubectl get crd litellmmcpserverdiscoveries.litellm.ackstorm.ai \
  -o jsonpath='{.spec.versions[0].schema.openAPIV3Schema.properties.spec.required}'
# Expected: ["prefix","refresh","type"]  (v0.10.17+)
```

### Migrating from pre-v0.3.2 installs

Pre-v0.3.2 installs have CRDs that Helm does NOT own. The first
upgrade to v0.3.2+ errors with `apiextensions.k8s.io/v1, Kind=CustomResourceDefinition "..." exists and cannot be imported into the current release: invalid ownership metadata`.

One-time adoption:

```bash
for crd in $(kubectl get crd -o name | grep '.litellm.ackstorm.ai$'); do
  kubectl annotate $crd \
    meta.helm.sh/release-name=alitellm-operator \
    meta.helm.sh/release-namespace=<release-ns> --overwrite
  kubectl label $crd app.kubernetes.io/managed-by=Helm --overwrite
done

helm upgrade alitellm-operator \
  oci://ghcr.io/ackstorm/charts/alitellm-operator \
  --version <X.Y.Z> -n <release-ns>
```

For GitOps users (Flux, ArgoCD), reconcile
`deploy/helm/alitellm-operator/crds/` via a separate
Kustomization/Application that runs ahead of the chart release.

## Troubleshooting

**Pod CrashLoopBackOff at startup with `invalid safety-relist interval override`**

`safetyRelistInterval` is below the 5s floor. Raise it or unset to
use the 10m default.

**CRs stay `Ready=False, reason=LiteLLMUnavailable`**

`LiteLLMConnection/default` is not `Ready=True`. Check:

```bash
kubectl get litellmconnection default -o jsonpath='{.status.conditions[?(@.type=="Ready")]}{"\n"}'
```

Common causes: master-key Secret missing in watch namespace, wrong
`spec.endpoint`, network policy blocking the operator → LiteLLM path.

**MCPServerDiscovery `Ready=False, reason=SourceUnreachable`**

Nothing is serving `toolhive.stacklok.dev/v1beta1`. Two causes:

1. ToolHive is not installed. Install it, or remove the discovery CR — the
   lazy informer converges automatically when ToolHive lands.
2. ToolHive IS installed, but on a `toolhive-operator-crds` chart older than
   **0.41.0**, which serves `v1alpha1` only. The CRDs report Established, so
   `kubectl get crd` looks healthy. Check the served versions and upgrade the
   chart:

```bash
kubectl get crd mcpservers.toolhive.stacklok.dev \
  -o jsonpath='{.spec.versions[*].name}'   # must include v1beta1
```

**Logs / events**

```bash
kubectl -n litellm logs deploy/alitellm-operator -f
kubectl -n <watch-ns> get events --sort-by=.lastTimestamp | tail -20
```

For deeper investigation, see
[Architecture](../developer-guide/architecture.md).

## Next Steps

- [Quick Start](quickstart.md) — your first Connection + Team + Model.
- [User Guide](../user-guide/index.md) — per-CR reference.
- [API Reference](../api-reference/litellm.ackstorm.ai.md) — full schema.
