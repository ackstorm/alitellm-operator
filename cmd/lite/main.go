// SPDX-License-Identifier: MIT

// Command alitellm-operator-lite runs the operator inside Docker Compose:
// CRs from CONFIG_DIR, secrets from env, a private apiserver on DATA_DIR.
// "alitellm-operator-lite healthcheck" probes a running instance instead.
package main

import (
	"flag"
	"fmt"
	"os"

	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/log/zap"

	"github.com/ackstorm/alitellm-operator/internal/app"
	"github.com/ackstorm/alitellm-operator/internal/lite"
)

func main() {
	probeAddr := app.EnvOr("HEALTH_PROBE_BIND_ADDRESS", ":8081")
	if len(os.Args) == 2 && os.Args[1] == "healthcheck" {
		if err := lite.Healthcheck(probeAddr); err != nil {
			fmt.Fprintln(os.Stderr, "unhealthy:", err)
			os.Exit(1)
		}
		return
	}

	opts := zap.Options{Development: true}
	opts.BindFlags(flag.CommandLine)
	flag.Parse()
	ctrl.SetLogger(zap.New(zap.UseFlagOptions(&opts)))

	cfg := lite.Config{
		ConfigDir: app.EnvOr("CONFIG_DIR", "/config"),
		DataDir:   app.EnvOr("DATA_DIR", "/data"),
		CRDDir:    app.EnvOr("CRD_DIR", "/crds"),
		App: app.Options{
			MetricsAddr:       app.EnvOr("METRICS_BIND_ADDRESS", ":8080"),
			ProbeAddr:         probeAddr,
			WatchNamespace:    app.EnvOr("WATCH_NAMESPACE", "default"),
			ReadyOnConnection: true,
		},
	}
	if err := lite.Run(ctrl.SetupSignalHandler(), cfg); err != nil {
		ctrl.Log.WithName("lite").Error(err, "lite stopped")
		os.Exit(1)
	}
}
