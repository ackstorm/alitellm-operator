// SPDX-License-Identifier: MIT

// Command alitellm-operator-lite runs the operator inside Docker Compose:
// CRs from CONFIG_DIR, secrets from env, a private apiserver on DATA_DIR.
package main

import (
	"flag"
	"os"

	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/log/zap"

	"github.com/ackstorm/alitellm-operator/internal/app"
	"github.com/ackstorm/alitellm-operator/internal/lite"
)

func main() {
	opts := zap.Options{Development: true}
	opts.BindFlags(flag.CommandLine)
	flag.Parse()
	ctrl.SetLogger(zap.New(zap.UseFlagOptions(&opts)))

	cfg := lite.Config{
		ConfigDir: app.EnvOr("CONFIG_DIR", "/config"),
		DataDir:   app.EnvOr("DATA_DIR", "/data"),
		CRDDir:    app.EnvOr("CRD_DIR", "/crds"),
		App: app.Options{
			MetricsAddr:    app.EnvOr("METRICS_BIND_ADDRESS", ":8080"),
			ProbeAddr:      app.EnvOr("HEALTH_PROBE_BIND_ADDRESS", ":8081"),
			WatchNamespace: app.EnvOr("WATCH_NAMESPACE", "default"),
		},
	}
	if err := lite.Run(ctrl.SetupSignalHandler(), cfg); err != nil {
		ctrl.Log.WithName("lite").Error(err, "lite stopped")
		os.Exit(1)
	}
}
