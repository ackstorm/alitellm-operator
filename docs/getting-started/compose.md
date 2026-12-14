# Docker Compose (lite)

`alitellm-operator-lite` runs the operator without Kubernetes, inside a Docker
Compose stack. You give it a LiteLLM proxy and a folder of the same CRs the
operator reconciles in a cluster; it keeps LiteLLM in line with them exactly
as the operator does: drift correction, retries while LiteLLM is down,
Discovery refreshes.

It reads the folder when it starts. To apply a change, restart the container.

## Quick start

The repository ships a runnable stack in `examples/compose/`: Postgres,
LiteLLM and lite, plus a config folder with a connection, a model and a team.

```bash
cd examples/compose
cp .env.example .env        # set the master key, Postgres password, provider key
docker compose up -d --wait
docker compose logs -f alitellm-lite
```

The lite service:

```yaml
alitellm-lite:
  image: ghcr.io/ackstorm/alitellm-operator-lite:vX.Y.Z
  environment:
    LITELLM_MASTER_KEY: ${LITELLM_MASTER_KEY}
    OPENAI_API_KEY: ${OPENAI_API_KEY}
  volumes:
    - ./config:/config:ro
    - lite-data:/data
  restart: unless-stopped
  healthcheck:
    test: ["CMD", "/alitellm-operator-lite", "healthcheck"]
    interval: 5s
    timeout: 3s
    retries: 3
    start_period: 90s
```

## Healthcheck

`/alitellm-operator-lite healthcheck` asks the running process for its
`/readyz` and exits 0 when it is healthy, 1 when it is not. It needs no shell,
so it works in the distroless image as an exec-form healthcheck (the block
above). Healthy means lite read its config folder, started, and LiteLLM
accepted the master key. Errors on single resources show in the logs and
do not make it unhealthy.

- Unreadable or invalid config folder: lite exits at start and restarts; it
  never turns healthy.
- Wrong master key or LiteLLM unreachable: lite keeps running and retrying,
  and stays unhealthy until LiteLLM answers. Compose does not restart an
  unhealthy container.

With `docker compose up -d --wait`, a deploy fails when lite does not turn
healthy instead of reporting a crash-looping container as running.

Measured with the example stack (cold start, LiteLLM v1.111.0): lite turns
healthy about 30 s after it starts, most of it waiting for LiteLLM to come up;
`up -d --wait` returns after about 40 s. With an unreadable config folder it
fails in about 8 s; with a wrong master key, after about 105 s (`start_period`
plus three failed checks). Raise `start_period` if your LiteLLM takes longer to
start. Do not rely on `--wait-timeout`: Compose
2.26 exits 0 when it expires.

## The config folder

- Every `*.yaml` / `*.yml` file under the folder, in any subfolder, is read.
  A file can hold several documents separated by `---`.
- Loaded kinds: `v1` `Secret` and every `litellm.ackstorm.ai/v1alpha1` kind
  except `LiteLLMKey`. Other documents (an `ExternalSecret`, a
  `kustomization.yaml`, a `LiteLLMKey`) are skipped and logged, so a copy of
  your GitOps folder works as is.
- `metadata.namespace` is ignored: everything lands in one namespace, so files
  written for a cluster work unchanged.
- The folder must hold the `LiteLLMConnection` (named `default`) that points
  at your LiteLLM; without it lite refuses to start.

```yaml
apiVersion: litellm.ackstorm.ai/v1alpha1
kind: LiteLLMConnection
metadata:
  name: default
spec:
  endpoint: http://litellm:4000
  masterKeySecretRef:
    name: litellm-master-key
    key: LITELLM_MASTER_KEY
```

## Secrets from environment variables

There are no Kubernetes Secrets to mount, so secrets come from the
container's environment. Write an ordinary `Secret` with `stringData` and
`${VAR}` placeholders; CRs reference it with `secretRef` as usual.

```yaml
apiVersion: v1
kind: Secret
metadata:
  name: litellm-master-key
stringData:
  LITELLM_MASTER_KEY: "${LITELLM_MASTER_KEY}"
```

- `${VAR}` works in any string of any loaded document, not only in Secrets.
  Skipped documents are not read, so their variables need not be set.
- An unset variable stops startup, naming the file and the variable. A
  variable set to an empty string is accepted.
- A bare `$` is left alone, so Discovery filter regexes such as `^gpt-.*$`
  keep working.
- Values inside base64 `data` are not substituted; use `stringData`.

## Changing the config

Edit the files, then `docker compose restart alitellm-lite`.

- A file you removed deletes its object. Whether the entry also leaves
  LiteLLM follows the object's `deletionPolicy`, as in a cluster:
  `LiteLLMModel` defaults to `Orphan`, so set `deletionPolicy: Delete` on
  models you want removed with their file.
- Keep the `/data` volume. It holds lite's state; without it lite cannot tell
  which files were removed.

## Not supported

- `LiteLLMKey`: skipped and logged.
- `kubectl`: there is no API to query; CR status shows in the logs.
- ToolHive discovery (`LiteLLMMCPServerDiscovery` `type: toolhive`): there is
  no ToolHive in Compose, so it finds nothing.
- Watching the folder: restart to apply changes.

## Environment variables

| Variable | Default | Meaning |
|---|---|---|
| `CONFIG_DIR` | `/config` | The config folder |
| `DATA_DIR` | `/data` | lite's state; mount a volume |
| `CRD_DIR` | `/crds` | CRDs shipped in the image |
| `WATCH_NAMESPACE` | `default` | Namespace every object is placed in |
| `METRICS_BIND_ADDRESS` | `:8080` | Prometheus metrics |
| `HEALTH_PROBE_BIND_ADDRESS` | `:8081` | `/healthz`, `/readyz` |

Every operator setting (`LITELLM_OPERATOR_*`, `DEFAULT_ACCESS_GROUP`, ...)
works as it does in a cluster.

## Resources

The lite image carries a private Kubernetes API server and etcd that only it
can reach. Measured with the example stack: a 222 MB image and about
220 MiB of memory for the whole container.
