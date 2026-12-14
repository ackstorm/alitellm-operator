// SPDX-License-Identifier: MIT

package lite

import (
	"bytes"
	"context"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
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

// Healthy only once LiteLLM accepts the master key; a bad key, LiteLLM down
// or an unreadable folder never pass.
func TestHealthcheck(t *testing.T) {
	if os.Getenv("KUBEBUILDER_ASSETS") == "" {
		t.Fatal("KUBEBUILDER_ASSETS is unset: run via make test-envtest-pkg PKG=./internal/lite/...")
	}
	ctrl.SetLogger(zap.New(zap.UseDevMode(true)))
	t.Setenv("LITE_TEST_MASTER_KEY", "sk-master-test")

	run := func(t *testing.T, endpoint string) string {
		cfgDir := t.TempDir()
		writeFile(t, cfgDir, "connection.yaml", fmt.Sprintf(connectionYAML, endpoint))
		probe := freeAddr(t)
		stop := startLite(t, Config{
			ConfigDir: cfgDir,
			DataDir:   t.TempDir(),
			CRDDir:    filepath.Join("..", "..", "config", "crd", "bases"),
			App: app.Options{
				WatchNamespace:     "default",
				MetricsAddr:        "0",
				ProbeAddr:          probe,
				SkipNameValidation: true,
				ReadyOnConnection:  true,
			},
		})
		t.Cleanup(stop)
		return probe
	}
	// Up but not ready: /readyz answers (500), never 200.
	staysUnhealthy := func(t *testing.T, probe string) {
		pollHealth(t, probe, 120*time.Second, func(err error) bool {
			return err != nil && strings.Contains(err.Error(), "answered")
		})
		time.Sleep(5 * time.Second) // the connection probe has had its first answers
		if err := Healthcheck(probe); err == nil {
			t.Fatal("healthcheck passed")
		}
	}

	t.Run("healthy", func(t *testing.T) {
		m := mock.NewServer(t)
		defer m.Close()
		pollHealth(t, run(t, m.URL()), 120*time.Second, func(err error) bool { return err == nil })
	})

	t.Run("wrong master key", func(t *testing.T) {
		m := mock.NewServer(t)
		defer m.Close()
		m.SetMode(mock.Mode401)
		probe := run(t, m.URL())
		waitForCall(t, m, "POST", "/key/health")
		staysUnhealthy(t, probe)
	})

	t.Run("LiteLLM down", func(t *testing.T) {
		staysUnhealthy(t, run(t, "http://"+freeAddr(t)))
	})

	t.Run("unreadable folder", func(t *testing.T) {
		cfgDir := t.TempDir()
		writeFile(t, cfgDir, "connection.yaml", fmt.Sprintf(connectionYAML, "http://127.0.0.1:1"))
		if err := os.Chmod(cfgDir, 0); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Chmod(cfgDir, 0o700) })
		probe := freeAddr(t)
		err := Run(context.Background(), Config{
			ConfigDir: cfgDir,
			DataDir:   t.TempDir(),
			App:       app.Options{WatchNamespace: "default", ProbeAddr: probe, ReadyOnConnection: true},
		})
		if err == nil {
			t.Fatal("Run started on an unreadable folder")
		}
		if err := Healthcheck(probe); err == nil {
			t.Fatal("healthcheck passed after Run failed")
		}
	})
}

func freeAddr(t *testing.T) string {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = l.Close() }()
	return l.Addr().String()
}

func pollHealth(t *testing.T, probe string, timeout time.Duration, done func(error) bool) {
	t.Helper()
	var last error
	err := wait.PollUntilContextTimeout(context.Background(), 200*time.Millisecond, timeout, true,
		func(context.Context) (bool, error) {
			last = Healthcheck(probe)
			return done(last), nil
		})
	if err != nil {
		t.Fatalf("healthcheck state not reached within %s; last: %v", timeout, last)
	}
}
