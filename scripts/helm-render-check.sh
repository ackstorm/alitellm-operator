#!/usr/bin/env bash
# SPDX-License-Identifier: MIT
#
# Render checks for the chart's `scope` switch and for the standalone CRD
# bundle that scope "namespace" installs depend on. Run by
# `make helm-render-check` (CI Lint job). Needs helm and kubectl, no cluster.

set -euo pipefail

CHART=deploy/helm/alitellm-operator
NS=customer-a
CLUSTER_KINDS='^kind: (ClusterRole|ClusterRoleBinding|CustomResourceDefinition)$'

fail() { echo "helm-render-check: FAIL: $*" >&2; exit 1; }

# 1. scope "namespace", every optional object on: nothing cluster-scoped and
#    nothing in another namespace.
out=$(helm template rel "${CHART}" -n "${NS}" --set scope=namespace \
  --set metrics.serviceMonitor.enabled=true \
  --set metrics.prometheusRule.enabled=true \
  --set metrics.dashboards.enabled=true)
if grep -E "${CLUSTER_KINDS}" <<<"${out}"; then
  fail 'scope "namespace" rendered a cluster-scoped object'
fi
if grep -E '^  namespace: ' <<<"${out}" | grep -v "^  namespace: ${NS}\$"; then
  fail 'scope "namespace" rendered an object outside the release namespace'
fi
for role in alitellm-operator-key-secrets alitellm-operator-toolhive-reader; do
  grep -q "^  name: ${role}\$" <<<"${out}" || fail "scope \"namespace\" did not render Role ${role}"
done

# 2. scope "cluster" (the default) still ships every CRD.
want=$(find "${CHART}/crd-sources" -name '*.yaml' | wc -l)
got=$(helm template rel "${CHART}" -n "${NS}" | grep -c '^kind: CustomResourceDefinition$' || true)
[ "${got}" -eq "${want}" ] || fail "scope \"cluster\" rendered ${got} CRDs, want ${want}"

# 3. Values the chart must refuse.
if helm template rel "${CHART}" -n "${NS}" --set scope=bogus >/dev/null 2>&1; then
  fail 'an unknown scope rendered'
fi
if helm template rel "${CHART}" -n "${NS}" --set scope=namespace \
  --set 'keySecretNamespaces={other}' >/dev/null 2>&1; then
  fail 'scope "namespace" accepted keySecretNamespaces'
fi

# 4. config/crd is how scope "namespace" clusters get their CRDs
#    (`kubectl apply -k`, Flux Kustomization): it must list every CRD.
want=$(find config/crd/bases -name '*.yaml' | wc -l)
got=$(kubectl kustomize config/crd | grep -c '^kind: CustomResourceDefinition$' || true)
[ "${got}" -eq "${want}" ] || fail "config/crd builds ${got} CRDs, config/crd/bases holds ${want}: list the missing one in config/crd/kustomization.yaml"

echo "helm-render-check: PASS"
