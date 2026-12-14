#!/usr/bin/env bash
# Lite smoke: build the lite image and run examples/compose against a stock
# LiteLLM started with NO config file, then wait until the example model and
# team exist in LiteLLM. A config-less LiteLLM is the fresh install the Helm
# chart can never produce (it always mounts a config), so e2e cannot cover it:
# v1 /model/info answered 500 there and the first model was never created.
#
# Usage: scripts/lite-smoke.sh [timeout-seconds, default 300]
# Needs host docker and a free port 4000 (the example publishes LiteLLM there).

set -euo pipefail

timeout_s="${1:-300}"
cd "$(dirname "$0")/../examples/compose"

env_file="$(mktemp)"
printf 'POSTGRES_PASSWORD=lite-smoke\nLITELLM_MASTER_KEY=sk-lite-smoke-0123456789\nOPENAI_API_KEY=sk-lite-smoke-fake\n' >"${env_file}"
dc=(docker compose -p lite-smoke --env-file "${env_file}")
trap '"${dc[@]}" down -v >/dev/null 2>&1; rm -f "${env_file}"' EXIT

"${dc[@]}" build
# --wait fails once lite turns unhealthy (bad config, key, LiteLLM down).
# Not --wait-timeout: Compose 2.26 exits 0 when it expires.
start=${SECONDS}
if ! timeout "${timeout_s}" "${dc[@]}" up -d --wait; then
  echo "FAIL: stack not healthy within ${timeout_s}s" >&2
  "${dc[@]}" logs --tail 80 alitellm-lite >&2
  exit 1
fi
echo "lite-smoke: stack healthy after $((SECONDS - start))s"

# Exactly one gpt-4o-mini row (a second one means recreate churn) and the
# platform team, read inside the LiteLLM container with its own master key.
check='
import json, os, urllib.request
def get(p):
    r = urllib.request.Request("http://localhost:4000" + p,
        headers={"Authorization": "Bearer " + os.environ["LITELLM_MASTER_KEY"]})
    return json.load(urllib.request.urlopen(r, timeout=5))
models = get("/v2/model/info?model=gpt-4o-mini")["total_count"]
teams = [t.get("team_alias") for t in get("/team/list")]
print("gpt-4o-mini rows:", models, "| teams:", teams)
raise SystemExit(0 if models == 1 and "platform" in teams else 1)
'

attempts=$((timeout_s / 5))
for i in $(seq 1 "${attempts}"); do
  if "${dc[@]}" exec -T litellm python3 -c "${check}" 2>/dev/null; then
    echo "lite-smoke: PASS"
    exit 0
  fi
  sleep 5
done
echo "FAIL: example model and team not in LiteLLM within ${timeout_s}s (${i} attempts)" >&2
"${dc[@]}" logs --tail 80 alitellm-lite >&2
exit 1
