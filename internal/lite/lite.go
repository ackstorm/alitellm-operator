// SPDX-License-Identifier: MIT

package lite

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"os"
	"time"

	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/envtest"

	"github.com/ackstorm/alitellm-operator/internal/app"
)

// Config is everything lite needs; cmd/lite fills it from env.
type Config struct {
	ConfigDir string                      // CRs + Secrets, read recursively
	DataDir   string                      // etcd data; survives restarts so prune sees removed files
	CRDDir    string                      // config/crd/bases, installed (or upgraded) on every start
	App       app.Options                 // App.WatchNamespace is also where the loader writes
	Getenv    func(string) (string, bool) // nil = os.LookupEnv
}

// Run loads the folder, starts a private kube-apiserver + etcd, applies and
// prunes, then runs the operator until ctx is done. The plane is stopped on
// return; DataDir is kept.
func Run(ctx context.Context, cfg Config) error {
	getenv := cfg.Getenv
	if getenv == nil {
		getenv = os.LookupEnv
	}
	scheme := app.NewScheme()
	// Load first: a bad file fails in milliseconds, before the plane starts.
	objs, err := Load(cfg.ConfigDir, cfg.App.WatchNamespace, scheme, getenv)
	if err != nil {
		return err
	}
	// An empty or mistyped mount would otherwise prune every object.
	if !hasConnection(objs) {
		return fmt.Errorf("%s holds no LiteLLMConnection: refusing to start (it would prune everything)", cfg.ConfigDir)
	}

	// ponytail: envtest's control plane is a test harness used as a runtime
	// here. Binds 127.0.0.1 only; an explicit etcd DataDir is never deleted
	// by envtest (DirNeedsCleaning is set only for temp dirs it creates).
	env := &envtest.Environment{
		CRDDirectoryPaths:     []string{cfg.CRDDir},
		ErrorIfCRDPathMissing: true,
	}
	env.ControlPlane.Etcd = &envtest.Etcd{DataDir: cfg.DataDir}
	// envtest turns fsync off; prune depends on this data surviving a crash.
	env.ControlPlane.Etcd.Configure().Set("unsafe-no-fsync", "false")
	restCfg, err := env.Start()
	if err != nil {
		return fmt.Errorf("start control plane: %w", err)
	}
	defer func() {
		if err := env.Stop(); err != nil {
			ctrl.Log.WithName("lite").Error(err, "stop control plane") // logged, not returned: the data dir is what matters
		}
	}()

	c, err := client.New(restCfg, client.Options{Scheme: scheme})
	if err != nil {
		return fmt.Errorf("build client: %w", err)
	}
	if err := Apply(ctx, c, scheme, cfg.App.WatchNamespace, objs); err != nil {
		return err
	}
	return app.Run(ctx, restCfg, cfg.App)
}

func hasConnection(objs []Object) bool {
	for _, o := range objs {
		if o.Obj.GetKind() == "LiteLLMConnection" {
			return true
		}
	}
	return false
}

// Healthcheck asks a running lite on probeAddr (HEALTH_PROBE_BIND_ADDRESS)
// for /readyz: nil once LiteLLM accepts the master key. It runs as the
// Compose healthcheck, which has no shell or curl in a distroless image.
func Healthcheck(probeAddr string) error {
	_, port, err := net.SplitHostPort(probeAddr)
	if err != nil {
		return fmt.Errorf("probe address %q: %w", probeAddr, err)
	}
	resp, err := (&http.Client{Timeout: 2 * time.Second}).Get("http://" + net.JoinHostPort("127.0.0.1", port) + "/readyz")
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("/readyz answered %s", resp.Status)
	}
	return nil
}
