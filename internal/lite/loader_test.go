// SPDX-License-Identifier: MIT

package lite

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"

	"github.com/ackstorm/alitellm-operator/internal/app"
)

func envMap(m map[string]string) func(string) (string, bool) {
	return func(k string) (string, bool) { v, ok := m[k]; return v, ok }
}

func writeFile(t *testing.T, dir, rel, body string) {
	t.Helper()
	p := filepath.Join(dir, rel)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

const secretDoc = `apiVersion: v1
kind: Secret
metadata:
  name: provider-keys
  namespace: somewhere-else
stringData:
  openai: "${OPENAI_KEY}"
  regex: "^gpt-.*$"
  dollar: "$NOT_A_PLACEHOLDER"
`

const modelDoc = `apiVersion: litellm.ackstorm.ai/v1alpha1
kind: LiteLLMModel
metadata:
  name: gpt-mini
spec:
  params:
    model: openai/gpt-4o-mini
    api_base: "https://${HOST}/v1"
    extra: ["${ENV_NAME}", "fixed"]
    rpm: 100
`

var fullEnv = envMap(map[string]string{"OPENAI_KEY": "sk-1", "HOST": "h", "ENV_NAME": "prod"})

func TestLoad_WalksSubfoldersAndSubstitutes(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "a/secret.yaml", secretDoc)
	writeFile(t, dir, "b/c/model.yml", modelDoc)
	writeFile(t, dir, "README.md", "not yaml: [")

	objs, err := Load(dir, "lite-ns", app.NewScheme(), fullEnv)
	if err != nil {
		t.Fatal(err)
	}
	if len(objs) != 2 || objs[0].File != "a/secret.yaml" || objs[1].File != filepath.Join("b", "c", "model.yml") {
		t.Fatalf("got %+v", objs)
	}
	sec, model := objs[0].Obj, objs[1].Obj
	for field, want := range map[string]string{"openai": "sk-1", "regex": "^gpt-.*$", "dollar": "$NOT_A_PLACEHOLDER"} {
		if got, _, _ := unstructured.NestedString(sec.Object, "stringData", field); got != want {
			t.Errorf("stringData.%s = %q, want %q", field, got, want)
		}
	}
	if got, _, _ := unstructured.NestedString(model.Object, "spec", "params", "api_base"); got != "https://h/v1" {
		t.Errorf("api_base = %q", got)
	}
	if got, _, _ := unstructured.NestedSlice(model.Object, "spec", "params", "extra"); got[0] != "prod" || got[1] != "fixed" {
		t.Errorf("extra = %v", got)
	}
	if got, ok, _ := unstructured.NestedInt64(model.Object, "spec", "params", "rpm"); !ok || got != 100 {
		t.Errorf("rpm = %v (int64 expected)", got)
	}
	for _, o := range objs {
		if o.Obj.GetNamespace() != "lite-ns" || o.Obj.GetLabels()[ManagedLabel] != "true" {
			t.Errorf("%s: namespace=%q labels=%v", o.File, o.Obj.GetNamespace(), o.Obj.GetLabels())
		}
	}
}

func TestLoad_UnsetVariableFails(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "secret.yaml", secretDoc)
	_, err := Load(dir, "default", app.NewScheme(), envMap(nil))
	if err == nil || !strings.Contains(err.Error(), "secret.yaml") || !strings.Contains(err.Error(), "OPENAI_KEY") {
		t.Fatalf("err = %v", err)
	}
}

func TestLoad_EmptyVariableAccepted(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "secret.yaml", secretDoc)
	objs, err := Load(dir, "default", app.NewScheme(), envMap(map[string]string{"OPENAI_KEY": ""}))
	if err != nil {
		t.Fatal(err)
	}
	if got, _, _ := unstructured.NestedString(objs[0].Obj.Object, "stringData", "openai"); got != "" {
		t.Errorf("openai = %q", got)
	}
}

func TestLoad_MultiDocumentFile(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "all.yaml", "---\n"+secretDoc+"---\n# only a comment\n---\n"+modelDoc+"---\n")
	objs, err := Load(dir, "default", app.NewScheme(), fullEnv)
	if err != nil {
		t.Fatal(err)
	}
	if len(objs) != 2 {
		t.Fatalf("got %d objects", len(objs))
	}
}

func TestLoad_SkipsOtherKindsAndLiteLLMKey(t *testing.T) {
	dir := t.TempDir()
	// Unset placeholders in skipped documents are not an error: their
	// variables belong to another consumer of the same folder.
	writeFile(t, dir, "gitops.yaml", "apiVersion: litellm.ackstorm.ai/v1alpha1\nkind: LiteLLMKey\nmetadata:\n  name: k\n"+
		"---\napiVersion: external-secrets.io/v1\nkind: ExternalSecret\nmetadata:\n  name: es\nspec:\n  target:\n    name: ${UNSET_VAR}\n"+
		"---\napiVersion: kustomize.config.k8s.io/v1beta1\nkind: Kustomization\nresources: [model.yaml]\n"+
		"---\n"+modelDoc)
	objs, err := Load(dir, "default", app.NewScheme(), fullEnv)
	if err != nil {
		t.Fatal(err)
	}
	if len(objs) != 1 || objs[0].Obj.GetKind() != "LiteLLMModel" {
		t.Fatalf("got %v", objs)
	}
}

func TestLoad_RejectsDuplicateName(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "one.yaml", modelDoc)
	writeFile(t, dir, "two.yaml", modelDoc)
	_, err := Load(dir, "default", app.NewScheme(), fullEnv)
	if err == nil || !strings.Contains(err.Error(), "one.yaml") || !strings.Contains(err.Error(), "two.yaml") {
		t.Fatalf("err = %v", err)
	}
}

func TestAllowedKinds(t *testing.T) {
	kinds := AllowedKinds(app.NewScheme())
	names := map[string]bool{}
	for gvk := range kinds {
		names[gvk.Kind] = true
	}
	// 13 CRDs - LiteLLMKey + Secret.
	if len(kinds) != 13 || !names["Secret"] || !names["LiteLLMModel"] || !names["LiteLLMConnection"] || names["LiteLLMKey"] {
		t.Fatalf("kinds = %v", names)
	}
}
