// SPDX-License-Identifier: MIT

package main

import (
	"flag"
	"os"

	// Import all Kubernetes client auth plugins (e.g. Azure, GCP, OIDC, etc.)
	// to ensure that exec-entrypoint and run can make use of them.
	_ "k8s.io/client-go/plugin/pkg/client/auth"

	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/log/zap"

	"github.com/ackstorm/alitellm-operator/internal/app"
)

func main() {
	var o app.Options
	// Env-var-first configuration with CLI flag overrides. Env vars are
	// the primary surface (Deployment env: blocks); flags are kept for
	// local `go run` / `make run` ergonomics.
	flag.StringVar(&o.MetricsAddr, "metrics-bind-address",
		app.EnvOr("METRICS_BIND_ADDRESS", ":8080"),
		"The address the metrics endpoint binds to (plain HTTP per spec §10).")
	flag.StringVar(&o.ProbeAddr, "health-probe-bind-address",
		app.EnvOr("HEALTH_PROBE_BIND_ADDRESS", ":8081"),
		"The address the probe endpoint binds to.")
	flag.BoolVar(&o.LeaderElect, "leader-elect",
		app.EnvBool("ENABLE_LEADER_ELECTION", false),
		"Enable leader election for controller manager. "+
			"Enabling this will ensure there is only one active controller manager.")
	opts := zap.Options{Development: true}
	opts.BindFlags(flag.CommandLine)
	flag.Parse()
	ctrl.SetLogger(zap.New(zap.UseFlagOptions(&opts)))

	o.WatchNamespace = app.EnvOr("WATCH_NAMESPACE", "default")
	if err := app.Run(ctrl.SetupSignalHandler(), ctrl.GetConfigOrDie(), o); err != nil {
		ctrl.Log.WithName("setup").Error(err, "operator stopped")
		os.Exit(1)
	}
}
