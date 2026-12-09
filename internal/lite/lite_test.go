// SPDX-License-Identifier: MIT

package lite

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"k8s.io/apimachinery/pkg/util/wait"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/log/zap"

	"github.com/ackstorm/alitellm-operator/internal/app"
	"github.com/ackstorm/alitellm-operator/internal/litellm/mock"
)

const connectionYAML = `apiVersion: v1
kind: Secret
metadata:
  name: litellm-master-key
stringData:
  LITELLM_MASTER_KEY: "${LITE_TEST_MASTER_KEY}"
---
apiVersion: litellm.ackstorm.ai/v1alpha1
kind: LiteLLMConnection
metadata:
  name: default
spec:
  endpoint: "%s"
  masterKeySecretRef:
    name: litellm-master-key
    key: LITELLM_MASTER_KEY
`

const providerSecretYAML = `apiVersion: v1
kind: Secret
metadata:
  name: provider-keys
stringData:
  openai: "${LITE_TEST_OPENAI}"
`

const liteModelYAML = `apiVersion: litellm.ackstorm.ai/v1alpha1
kind: LiteLLMModel
metadata:
  name: gpt-mini
spec:
  deletionPolicy: Delete
  params:
    model: openai/gpt-4o-mini
    api_key: "{{OPENAI_API_KEY}}"
  secrets:
    - as: OPENAI_API_KEY
      secretRef:
        name: provider-keys
        key: openai
`

// Apply → LiteLLM create with the env value; restart on the same data dir
// with the model file gone → prune → finalizer → LiteLLM delete.
func TestRun_AppliesAndPrunesAcrossRestart(t *testing.T) {
	if os.Getenv("KUBEBUILDER_ASSETS") == "" {
		t.Fatal("KUBEBUILDER_ASSETS is unset: run via make test-envtest-pkg PKG=./internal/lite/...")
	}
	ctrl.SetLogger(zap.New(zap.UseDevMode(true)))
	m := mock.NewServer(t)
	defer m.Close()

	cfgDir, dataDir := t.TempDir(), t.TempDir()
	t.Setenv("LITE_TEST_MASTER_KEY", "sk-master-test")
	t.Setenv("LITE_TEST_OPENAI", "sk-from-env")
	writeFile(t, cfgDir, "connection/connection.yaml", fmt.Sprintf(connectionYAML, m.URL()))
	writeFile(t, cfgDir, "secrets/provider.yaml", providerSecretYAML)
	writeFile(t, cfgDir, "models/gpt-mini.yaml", liteModelYAML)

	cfg := Config{
		ConfigDir: cfgDir,
		DataDir:   dataDir,
		CRDDir:    filepath.Join("..", "..", "config", "crd", "bases"),
		App: app.Options{
			WatchNamespace:     "default",
			MetricsAddr:        "0",
			ProbeAddr:          "0",
			SkipNameValidation: true,
		},
	}

	stop := startLite(t, cfg)
	created := waitForCall(t, m, "POST", "/model/new")
	if !bytes.Contains(created.Body, []byte("sk-from-env")) {
		t.Fatalf("POST /model/new body lacks the env value: %s", created.Body)
	}
	stop()

	if err := os.Remove(filepath.Join(cfgDir, "models", "gpt-mini.yaml")); err != nil {
		t.Fatal(err)
	}
	stop = startLite(t, cfg)
	defer stop()
	waitForCall(t, m, "POST", "/model/delete")
}

func startLite(t *testing.T, cfg Config) func() {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- Run(ctx, cfg) }()
	return func() {
		cancel()
		select {
		case err := <-done:
			if err != nil {
				t.Fatalf("Run: %v", err)
			}
		case <-time.After(60 * time.Second):
			t.Fatal("Run did not return within 60s of cancel")
		}
	}
}

func waitForCall(t *testing.T, m *mock.MockServer, method, path string) mock.RecordedCall {
	t.Helper()
	var hit mock.RecordedCall
	err := wait.PollUntilContextTimeout(context.Background(), 200*time.Millisecond, 120*time.Second, true,
		func(context.Context) (bool, error) {
			for _, c := range m.Recorded() {
				if c.Method == method && c.Path == path {
					hit = c
					return true, nil
				}
			}
			return false, nil
		})
	if err != nil {
		t.Fatalf("%s %s not called within 120s", method, path)
	}
	return hit
}
