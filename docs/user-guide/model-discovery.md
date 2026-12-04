# LiteLLMModelDiscovery

Pipeline B CR. Points the operator at ONE upstream provider and
auto-generates `LiteLLMModel` child CRs for each model the provider
publishes. Discovery never writes to LiteLLM — each generated
child reconciles into LiteLLM via the `LiteLLMModel` controller
(Pipeline A). The one LiteLLM read is `type: chatgpt`'s, on a public
endpoint.

## Quick reference

| Field                       | Required        | Notes                                                                                  |
|-----------------------------|-----------------|----------------------------------------------------------------------------------------|
| `spec.type`                 | yes             | Enum: `a2a`, `anthropic`, `bedrock`, `chatgpt`, `elevenlabs`, `gemini`, `kubeai`, `openai`, `vertex`.    |
| `spec.prefix`               | no              | DNS-1123 segment prepended to each child's `metadata.name`. Default: lowercased `spec.type`. |
| `spec.credentialsSecretRef` | per-provider    | Secret holding upstream API key (operator-side ONLY — never propagated to children).   |
| `spec.region`               | vertex only     | Vertex location (`eu`, `us`, `global`, `europe-west1`, …). Pattern `^[a-z0-9-]+$`.     |
| `spec.regions`              | bedrock only    | Ordered AWS regions (min 1, unique); first region wins on a duplicate child name.      |
| `spec.inferenceProfiles`    | no (bedrock only) | Ordered inference-profile geographies (`eu`, `us`, `apac`, `global`, …) for models without in-region ON_DEMAND. Default empty = off. |
| `spec.baseUrl`              | kubeai (req), openai (opt) | Provider HTTP endpoint. Any non-empty value auto-overlays into each child's `api_base` (so LiteLLM routes inference to the same endpoint models were discovered from). |
| `spec.litellmProvider`      | no (openai only) | Overrides the LiteLLM pricing-prefix provider stamped on each child's `litellm_params.model` (default: derived from `spec.type`). E.g. `openrouter` to bill under OpenRouter's cost table. CEL-restricted to `type: openai`. |
| `spec.aliases[]`            | no              | Alias rules: `<prefix><child><suffix> → <child>`, optional `include` filter.      |
| `spec.params`               | no              | Pass-through bag propagated VERBATIM into every child's `spec.params`.                 |
| `spec.info`                 | no              | Pass-through bag propagated into every child's `spec.info`.                            |
| `spec.infoFrom`             | no (openai, kubeai) | Per-model `spec.info` keys read from each model's `GET /models` entry (`max_input_tokens: context_length`). `spec.info` wins; price keys rejected. |
| `spec.infoValues`           | no (openai, kubeai) | Translates a text value `infoFrom` read, per key (`mode: {language: completion}`, `"yes": true`). Unlisted values pass as is. |
| `spec.secrets[]`            | no              | Substitution map propagated into every child's `spec.secrets[]` (NOT resolved here).   |
| `spec.filters.include`      | no              | RE2 patterns — anchored, include-FIRST. Empty → admit all. Matched against the raw ID, the normalized ID, AND the child name. |
| `spec.filters.exclude`      | no              | RE2 patterns — applied AFTER include. Same three-form match surface as `include`.      |
| `spec.refresh.interval`     | yes             | Cadence between refreshes. CEL floor `1m` enforced at admission.                       |

## Provider field matrix

| Type        | Requires                    | Forbids                       | Secret keys read                                                          |
|-------------|-----------------------------|-------------------------------|---------------------------------------------------------------------------|
| `a2a`       | none                        | `credentialsSecretRef`, `region`, `baseUrl` | none — lists `LiteLLMA2AAgent` CRs                          |
| `anthropic` | `credentialsSecretRef`      | `region`, `baseUrl`           | `ANTHROPIC_API_KEY`                                                       |
| `bedrock`   | `regions`                   | `region`, `baseUrl`           | `AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY` (+ optional `AWS_SESSION_TOKEN`) |
| `chatgpt`   | none                        | `credentialsSecretRef`, `region`, `baseUrl` | none — reads the connected LiteLLM's public model cost map |
| `elevenlabs`| `credentialsSecretRef`      | `region`, `baseUrl`           | `ELEVENLABS_API_KEY`                                                      |
| `gemini`    | `credentialsSecretRef`      | `region`, `baseUrl`           | `GEMINI_API_KEY` (or `GOOGLE_API_KEY`)                                    |
| `kubeai`    | `baseUrl`                   | `credentialsSecretRef`, `region` | none                                                                   |
| `openai`    | `credentialsSecretRef`      | `region`                      | `OPENAI_API_KEY`                                                          |
| `vertex`    | `credentialsSecretRef`, `region` | `baseUrl`                | `VERTEX_CREDENTIALS` (service-account JSON key)                           |

`spec.regions` and `spec.inferenceProfiles` are bedrock-only for every type.

The per-type XValidation rules on the CRD enforce this matrix at admission.

## Credential boundary (MDISC-15) — non-negotiable

`spec.credentialsSecretRef` is for the OPERATOR'S `GET /v1/models`
call ONLY. The reconciler MUST NOT propagate any value from it into
child Models. Inference-time credentials flow via `spec.secrets[]` —
the propagation bag — independently.

A post-render canary asserts no `credentialsSecretRef` plaintext
appears in any generated child's rendered fields.

## Minimal example — OpenAI

```yaml
apiVersion: litellm.ackstorm.ai/v1alpha1
kind: LiteLLMModelDiscovery
metadata:
  name: openai
  namespace: default
spec:
  type: openai
  credentialsSecretRef:
    name: openai-api-key
  filters:
    include: ["gpt-4o.*", "gpt-4\\.1.*"]
  refresh:
    interval: 10m
```

Generates child Models named `openai.gpt-4o`, `openai.gpt-4o-mini`,
`openai.gpt-4.1`, … each with `spec.params.model: "openai/<raw-id>"`.

## Anthropic — propagated inference creds + canonical-only filter

```yaml
spec:
  type: anthropic
  prefix: anthropic
  credentialsSecretRef:
    name: anthropic-api-key
  secrets:                                        # propagated to children
    - { as: ANTHROPIC_API_KEY, secretRef: { name: anthropic-api-key, key: ANTHROPIC_API_KEY } }
  params:                                         # propagated to children
    api_key: "{{ANTHROPIC_API_KEY}}"
    rpm: 25
    timeout: 300
  filters:
    exclude: [".*-[0-9]{8}$"]                     # drop dated snapshots; keep rolling aliases
  refresh:
    interval: 10m
```

Note `api_key: "{{ANTHROPIC_API_KEY}}"` lives in
`spec.params` (propagated) AND `as: ANTHROPIC_API_KEY` lives in
`spec.secrets[]` (propagated). The child Model's reconciler resolves
the placeholder at its own reconcile — Discovery itself never reads
the inference key.

## Bedrock — regions + AWS creds

```yaml
spec:
  type: bedrock
  prefix: bedrock
  regions: [eu-north-1]
  credentialsSecretRef:
    name: bedrock-credentials
  secrets:
    - { as: AWS_ACCESS_KEY_ID,     secretRef: { name: bedrock-credentials, key: AWS_ACCESS_KEY_ID } }
    - { as: AWS_SECRET_ACCESS_KEY, secretRef: { name: bedrock-credentials, key: AWS_SECRET_ACCESS_KEY } }
  params:
    aws_access_key_id:     "{{AWS_ACCESS_KEY_ID}}"
    aws_secret_access_key: "{{AWS_SECRET_ACCESS_KEY}}"
  filters:
    exclude: [".*embed.*", ".*titan.*"]
  refresh: { interval: 10m }
```

The reconciler also overlays `aws_region_name: eu-north-1` into each
child's `spec.params`, unless `spec.params` already sets `aws_region_name`
(user-supplied wins).

### Multiple regions — first wins

No single region carries every model. List several in order (`spec.region`
was removed for bedrock in v0.10.0 — use a one-element `regions` list):

```yaml
spec:
  type: bedrock
  regions: [eu-north-1, eu-west-1]
```

Each region is listed in order and candidates are de-duplicated by child
name: the first region that yields a name wins, later duplicates are
dropped (logged at V(1)). Each child gets `aws_region_name` = the region
it was found in (e.g. `openai.gpt-oss-120b-1:0` exists in both and is
pinned to `eu-north-1`; Gemma 3, only in `eu-west-1`, is pinned there).

If any region fails to list, the whole refresh fails
(`SourceReachable=False`, the message names the region) and NO child is
created or deleted, so children discovered from the healthy regions stay
in place until the region recovers. Changing the region order can move a
child to another region on the next refresh (an in-place update, same
name).

### Inference profiles — opt-in

Some models are offered in a region ONLY through cross-region inference
profiles (e.g. `eu.amazon.nova-pro-v1:0`, `global.openai.gpt-6-sol`). They
never appear with the default ON_DEMAND listing. Opt in with an ordered list
of allowed profile geographies:

```yaml
spec:
  type: bedrock
  regions: [eu-north-1, eu-west-1]
  inferenceProfiles: [eu]
```

Per region the operator also lists the SYSTEM_DEFINED inference profiles.
For an ACTIVE, non-embedding model WITHOUT ON_DEMAND support in that region,
it uses the first geography in list order whose ACTIVE profile
`<geo>.<modelId>` exists; otherwise the model is skipped. Within one
region, ON_DEMAND always beats a profile. Across regions the first region
that yields the child name wins, so a profile in an earlier region beats
ON_DEMAND in a later one.

The child's `params.model` is `bedrock/<geo>.<modelId>`, but the child
NAME stays the base model ID (`bedrock.amazon.nova-pro-v1-0`), so names
and aliases do not change if the model later becomes ON_DEMAND. LiteLLM
prices profile IDs by stripping the geography prefix, so cost tracking
works without `model_info.base_model`.

- Needs IAM `bedrock:ListInferenceProfiles` (in addition to
  `bedrock:ListFoundationModels`).
- `global.` profiles may process requests in ANY AWS region — no EU data
  residency. List `global` only if that is acceptable; order expresses
  preference (`[eu, global]` = EU when available, else global).

## Vertex AI — Gemini with a location (EU residency)

Gemini through Vertex AI instead of the Gemini Developer API (`gemini`
type). Only the `google` publisher (Gemini) is discovered; Claude, partner
and open-weight MaaS models are out of scope.

```yaml
spec:
  type: vertex
  region: eu                     # Vertex location
  prefix: vertex
  credentialsSecretRef: { name: vertex-credentials }
  filters:
    exclude: [".*-live.*", ".*-image.*", ".*-transcribe.*", ".*-tts.*"]
  params:
    vertex_credentials: "{{VERTEX_CREDENTIALS}}"
  secrets:
    - { as: VERTEX_CREDENTIALS, secretRef: { name: vertex-credentials, key: VERTEX_CREDENTIALS } }
  info: { access_groups: ["vertex"] }
  refresh: { interval: 15m }
```

- **Credentials.** The Secret key `VERTEX_CREDENTIALS` holds a
  service-account JSON key. The operator signs a JWT with it
  (`client_email`, `private_key`, scope `cloud-platform`) and exchanges it at
  `https://oauth2.googleapis.com/token`. The key's `token_uri` is ignored on
  purpose, so a crafted key cannot redirect the signed assertion.
- **Listing.** `GET {endpoint}/v1beta1/publishers/google/models` with
  `x-goog-user-project: <project_id>`. The listing is location-aware: `eu`
  returns only models served in the EU. The endpoint depends on the location.
  `global` uses `aiplatform.googleapis.com`. `eu` and `us` use
  `aiplatform.<loc>.rep.googleapis.com`. A single region uses
  `<loc>-aiplatform.googleapis.com`.
- **Gemini only.** IDs not starting with `gemini-` (Imagen, Veo, Chirp,
  `text-embedding-*`) and `*embedding*` models are dropped.
- **LiteLLM side.** For `eu`/`us`, LiteLLM must map `vertex_location` to the
  multi-region host `aiplatform.<loc>.rep.googleapis.com` (verified on the
  ackstorm deployment, 2026-10-05). Older LiteLLM builds may call
  `<loc>-aiplatform.googleapis.com` instead, which does not exist for `eu`.
  Check the LiteLLM image before relying on `eu`/`us`.
- **Children.** `params.model = vertex_ai/<id>`, plus `vertex_location =
  spec.region` and `vertex_project = <project_id of the key>` unless
  `spec.params` sets them. Default prefix `vertex`; pricing provider
  `vertex_ai`.
- **Inference credentials stay user-side**, like gemini's `api_key`: the
  `secrets` bag + `params.vertex_credentials: "{{VERTEX_CREDENTIALS}}"`.
  Discovery never copies the key to children; the multi-line JSON survives
  substitution intact.

## KubeAI — in-cluster OpenAI-compatible

```yaml
spec:
  type: kubeai
  prefix: kubeai
  baseUrl: http://kubeai.kubeai.svc/openai/v1
  credentialsSecretRef: { name: kubeai-credentials }   # may be empty
  params:
    rpm: 25
    timeout: 300
  refresh: { interval: 10m }
```

The reconciler overlays `api_base: <spec.baseUrl>` into each child's
`spec.params` (user-supplied `api_base` wins on collision). No `model:`
prefix translation — children land as `hosted_vllm/<raw-id>` or
`openai/<raw-id>` per provider semantics.

## OpenAI-compatible third-parties

Set `type: openai` + `baseUrl: <provider's /v1>`:

```yaml
spec:
  type: openai
  baseUrl: https://api.together.xyz/v1
  credentialsSecretRef: { name: together-api-key }
  refresh: { interval: 10m }
```

Works for vLLM, Together, Groq, OpenRouter, Anyscale — anything that
implements OpenAI's `GET /v1/models` + chat-completions. The Secret key is
always `OPENAI_API_KEY`, holding **the gateway's** key: do not point the
Discovery at a Secret whose `OPENAI_API_KEY` is a real OpenAI key, or that key
is sent to the gateway on every refresh (OpenRouter's `/models` answers 200
whatever key it gets, so nothing fails). The reconciler
overlays `api_base: <spec.baseUrl>` into each child's `spec.params`
(user-supplied `api_base` wins on collision), so LiteLLM routes inference
to the third-party endpoint instead of `api.openai.com`.

### Correct cost tracking — `spec.litellmProvider`

By default a `type: openai` Discovery stamps `openai/<id>` on every child's
`litellm_params.model`, so LiteLLM bills them under OpenAI's price table even
when they actually run on a third-party gateway. Set `spec.litellmProvider`
to the gateway's LiteLLM provider name so the pricing prefix (and thus the
cost table) matches:

```yaml
spec:
  type: openai
  baseUrl: https://openrouter.ai/api/v1
  litellmProvider: openrouter        # children stamp `openrouter/<id>`
  credentialsSecretRef: { name: openrouter-api-key }
  refresh: { interval: 10m }
```

Only the pricing prefix on `litellm_params.model` changes — the child CR
NAME still derives from `spec.type`/`spec.prefix`, so enabling this on an
existing Discovery updates the children **in place** (`POST /model/update`),
never recreates them, and LiteLLM applies the new cost table on the next
request (cost is computed per-request from the live `litellm_params.model`).
Valid provider names follow `^[a-z0-9_]+$` (e.g. `openrouter`, `together_ai`,
`groq`, `hosted_vllm`). The field is CEL-restricted to `type: openai`.

### Per-model limits and capabilities — `spec.infoFrom`

`spec.info` is the same for every child. Gateways such as OpenRouter describe
each model in their `GET /models` (context length, input modalities,
reasoning, tools); `spec.infoFrom` copies those fields into each child's
`spec.info`, so LiteLLM and its clients see them even when LiteLLM's cost map
does not know the model. Each key is a LiteLLM `model_info` key; each value
is a path into that model's `data[]` entry:

- `a.b.c` copies the value.
- `a.b[v]` is `true` when the list `a.b` holds `v`, `false` when it does not.

```yaml
spec:
  type: openai
  baseUrl: https://openrouter.ai/api/v1
  litellmProvider: openrouter
  infoFrom:
    max_input_tokens: context_length
    max_output_tokens: top_provider.max_completion_tokens
    supports_vision: architecture.input_modalities[image]
    supports_video_input: architecture.input_modalities[video]
    supports_audio_input: architecture.input_modalities[audio]
    supports_pdf_input: architecture.input_modalities[file]
    supports_reasoning: supported_parameters[reasoning]
    supports_function_calling: supported_parameters[tools]
```

- A field that is missing or `null`, an empty list, or a path that matches
  nothing writes no key, so LiteLLM's own value stands.
- A key also set in `spec.info` keeps the `spec.info` value.
- **Price keys are rejected** at admission (any key containing `cost` or
  `pricing`): a price in `model_info` makes LiteLLM bill tokens at that rate
  instead of the cost the gateway reports per response.
- A changed value upstream re-renders the child on the next refresh. A
  `model_info` change recreates the LiteLLM row (`POST /model/delete` +
  `POST /model/new`), so adding `infoFrom` to a Discovery recreates its
  models once.
- Allowed with `type: openai` and `kubeai` (CEL); at most 32 keys.

#### Translating values — `spec.infoValues`

When a gateway names a value differently from LiteLLM, `spec.infoValues`
translates it, per `infoFrom` key: gateway value → value to write. The
target is any JSON, so text such as `"yes"` can become a real boolean (a
string `"no"` would read as true in LiteLLM's Python).

```yaml
spec:
  infoFrom:
    mode: type
    supports_vision: features.vision
  infoValues:
    mode:
      language: completion
      image: image_generation
    supports_vision:
      "yes": true
      "no": false
```

- Only text values are translated; numbers and the booleans of `[v]` are not.
- A value with no entry is written as is, so list only the ones that differ.
- A key that is not in `spec.infoFrom` does nothing. At most 32 keys.

## ElevenLabs — audio (TTS / STT)

ElevenLabs is a hosted SaaS audio provider. Like `anthropic`/`gemini` it
requires `credentialsSecretRef` and forbids `region`/`baseUrl` (single
public endpoint). The reconciler calls `GET https://api.elevenlabs.io/v1/models`
with the `xi-api-key` header and generates children with
`spec.params.model: "elevenlabs/<raw-id>"`.

```yaml
apiVersion: litellm.ackstorm.ai/v1alpha1
kind: LiteLLMModelDiscovery
metadata:
  name: elevenlabs
spec:
  type: elevenlabs
  prefix: elevenlabs
  credentialsSecretRef: { name: elevenlabs-credentials }   # key: ELEVENLABS_API_KEY
  secrets:
    - { as: ELEVENLABS_API_KEY, secretRef: { name: elevenlabs-credentials, key: ELEVENLABS_API_KEY } }
  params:
    api_key: "{{ELEVENLABS_API_KEY}}"
  filters:
    include: [ "^eleven_.*_v2$", "^eleven_v3$", "^scribe_v1$" ]
  refresh:
    interval: 10m
```

`/v1/models` returns TTS, STT, and voice-conversion models mixed together;
use `filters.include` to narrow. The discovery-time `credentialsSecretRef`
key is operator-side only — the inference-time key for each child flows via
`secrets[]` + `params.api_key` (MDISC-15 separation). The LiteLLM proxy must
run with `STORE_MODEL_IN_DB=True` or each child's `POST /model/new` 500s.

## ChatGPT — each caller's own subscription

`type: chatgpt` needs no credential and forbids `credentialsSecretRef`,
`region` and `baseUrl`. ChatGPT has no model list reachable without a user's
login, so the reconciler reads the model cost map of the LiteLLM it manages,
`GET <LiteLLMConnection/default endpoint>/public/litellm_model_cost_map?catalog_only=true`
(public, no key), and generates one child per `chatgpt/<id>` entry with
`spec.params.model: "chatgpt/<id>"`. Every child is a model that LiteLLM
already knows, with the capabilities (context window, vision, reasoning) and
zero cost it will apply. With no `LiteLLMConnection/default` in the
namespace the Discovery reports `ConnectionNotFound`.

```yaml
apiVersion: litellm.ackstorm.ai/v1alpha1
kind: LiteLLMModelDiscovery
metadata:
  name: chatgpt
spec:
  type: chatgpt
  disablePrefix: true          # gpt-6.2-sol, the name ChatGPT clients use
  params:
    timeout: 300
  info:
    access_groups: ["chatgpt"]
  filters:
    exclude: [ "gpt-5\\.[1-5].*", ".*-law", ".*rosalind.*" ]
  refresh:
    interval: 1h
```

The children carry no `api_key`: each request must bring the caller's ChatGPT
login, which LiteLLM's `chatgpt` provider reads from the request. The map
also lists retired and specialised models; `filters.exclude` keeps the ones
a ChatGPT client offers. LiteLLM loads the map at startup; a model added
upstream becomes a child after LiteLLM reloads it (restart,
`POST /reload/model_cost_map`, or a schedule with
`POST /schedule/model_cost_map_reload?hours=N`) and the next refresh.

## A2A — registered agents as models

`type: a2a` has no upstream: it publishes every `LiteLLMA2AAgent` in the
namespace that is registered in LiteLLM (`status.lastRendered.agentID` set)
and not being deleted. Each becomes `<prefix>.<agent name>` with
`params.model: <A2A_MODEL_PROVIDER, default a2a1>/<agent name>`. A new or
removed agent re-drives the Discovery immediately (watch), so
`refresh.interval` is only a safety net.

```yaml
apiVersion: litellm.ackstorm.ai/v1alpha1
kind: LiteLLMModelDiscovery
metadata:
  name: a2a-agents
spec:
  type: a2a
  prefix: agent                 # default would be a2a
  filters:
    exclude: ["internal-.*"]
  info:
    description: "A2A agents"
    access_groups: ["a2a"]
  refresh:
    interval: 15m
```

If a candidate's name is held by a model that is being deleted, the Discovery
retries every 5s until the name is free, then takes it over.

## Filter order — include first, then exclude

Per spec §6.3:

1. **Include** (strict) — admit only IDs matching at least one
   pattern. Empty list = admit all. Non-empty + zero matches →
   `Ready=False`, `reason=UpstreamInvalid`.
2. **Exclude** (lenient) — drop IDs matching any pattern. Empty list =
   exclude nothing. Zero matches is fine.

RE2 syntax, anchored from start. Invalid pattern → `Ready=False`,
`reason=InvalidConfig` with offending pattern in `message`.

RE2 is NOT glob: in `openai-*` the `*` means "zero or more `-`", so the
pattern is equivalent to `^openai`. Glob-style patterns usually still do
what you meant by accident — `.*` is the literal wildcard.

### What a pattern is matched against

Each candidate is matched against **three** forms — a pattern hitting any
one of them keeps (include) or drops (exclude) that candidate:

| Form | Example | Where you see it |
|---|---|---|
| raw upstream ID | `~anthropic/claude-sonnet-latest` | `GET <baseUrl>/models` → `data[].id`; child `spec.params.model` |
| normalized ID | `anthropic-claude-sonnet-latest` | — |
| child name | `openrouter.anthropic-claude-sonnet-latest` | `status.generatedChildren`; LiteLLM's model name |

So a pattern copied out of `status.generatedChildren` works, and so does one
written against the provider's raw ID. The kept set is always rendered from
the raw ID — matching on a name form changes nothing downstream.

Why three forms: normalization is lossy (it lowercases, maps every
non-`[a-z0-9.-]` char to `-`, collapses runs, and trims leading/trailing
non-alphanumerics), so a character that distinguishes two raw IDs can vanish
from the visible name. OpenRouter is the sharp case — it publishes rolling
aliases under a `~` prefix:

```text
anthropic/claude-sonnet-5        → openrouter.anthropic-claude-sonnet-5
~anthropic/claude-sonnet-latest  → openrouter.anthropic-claude-sonnet-latest
```

`exclude: ["anthropic-.*"]` drops **both**: it misses the second candidate's
raw ID (which starts with `~`) but matches its normalized name. Matching the
raw form only — the behavior up to v0.8.1 — kept it, with nothing in the status
to explain why.

To list the raw IDs a provider publishes:

```bash
curl -s -H "Authorization: Bearer $KEY" https://openrouter.ai/api/v1/models \
  | jq -r '.data[].id' | sort
```

or, for models already generated, read each child's `spec.params.model` (the
raw ID verbatim, behind the `<litellmProvider>/` pricing prefix):

```bash
kubectl get litellmmodel -l litellm.ackstorm.ai/generated-by=openrouter-discovery \
  -o custom-columns=CHILD:.metadata.name,UPSTREAM:.spec.params.model
```

## Child name generation

```
<prefix>.<normalized-raw-id>
```

- `prefix` defaults to lowercased(`spec.type`).
- `normalized-raw-id` is the provider-returned ID with all non-DNS-
  1123 characters mapped to `-`; collapsed; truncated to fit 253 chars
  total with prefix.

DNS-1123 validation failure → entry in `status.skippedCandidates` with
`reason=InvalidDiscoveredName`. Name collision with a user-authored
Model whose ownerRef does NOT point at this Discovery → `skippedCandidates`
entry `reason=ExplicitModelExists`. Collision with another
Discovery's child → `reason=Conflict` (renamed from `DuplicateDiscovery`
per ADR-0001 for cross-kind consistency; first-create-wins until a
follow-up PR adds alpha-last-wins ownership transfer).

## Default aliases — `spec.aliases`

Some clients request a decorated model id: Claude Code selects
`claude-opus-5-5[1m]` for the 1M-context variant. Alias rules give generated
children extra names without hand-writing a `LiteLLMModelAlias`. Each rule
emits `<prefix><child><suffix> → <child>` for every child it matches:

```yaml
spec:
  type: anthropic
  disablePrefix: true
  aliases:
    - suffix: "[1m]"                              # claude-opus-5-5[1m] → claude-opus-5-5
      include: ["claude-(opus|sonnet|fable)"]     # only these children
    - prefix: "anthropic/"                        # anthropic/<child> → <child>, every child
```

| Field       | Notes                                                                                   |
|-------------|-----------------------------------------------------------------------------------------|
| `prefix`    | Prepended to the child name. Must start alphanumeric.                                   |
| `suffix`    | Appended to the child name. A rule needs `prefix`, `suffix`, or both (both → one combined alias). |
| `include[]` | RE2 patterns on the child name, anchored at the start like `spec.filters`. Empty = every child. A pattern matching nothing is fine. |

The operator writes the entries into `LiteLLMModelAlias` CRs it owns,
`<discovery>-aliases-0`, `-1`, … (128 entries each), labelled
`litellm.ackstorm.ai/generated-by=<discovery>`. They follow the discovery:
new models gain aliases on the next refresh, vanished ones lose them, removing
the rules deletes the CRs, deleting the discovery garbage-collects them.

- Two rules producing the same alias name: the later rule wins.
- Aliases share the cluster-wide map with hand-written `LiteLLMModelAlias` CRs;
  a name clash resolves alphabetically-last as usual (see
  [LiteLLMModelAlias](model-alias.md)). Delete hand-written duplicates.
- An invalid `include` pattern, or an existing `<discovery>-aliases-<n>` not
  owned by the discovery, sets `Ready=False, reason=AliasWriteFailed`; existing
  generated aliases are left in place.
- `spec.aliasSuffix` (v0.8.9 only) was replaced by `spec.aliases`:
  `aliasSuffix: "[1m]"` → `aliases: [{suffix: "[1m]"}]`.

## Status — what to read

```bash
kubectl get mdisc openai -o jsonpath='{.status}{"\n"}'
# {"discoveredCount":7,"generatedCount":7,"generatedChildren":["openai.gpt-4.1",...],"lastRefreshAt":"...","conditions":[...]}

kubectl get mdisc                       # printer columns: Type Ready Reason Discovered Generated Age
```

Conditions written every reconcile:

- `Ready` reasons: `Synced`, `SourceUnreachable`, `AuthFailed`,
  `SecretNotFound`, `InvalidConfig`, `UpstreamInvalid`.
- `SourceReachable` reasons: `Ok`, `Unreachable`, `AuthFailed`. Used
  as the gate for vanish-detection — when `SourceReachable=False`, the
  diff-and-delete step is SKIPPED to prevent flapping deletes during
  provider outages.

Invariant:
`discoveredCount == generatedCount + len(skippedCandidates) + len(failedCandidates)`
(filtered-out IDs do NOT count in `discoveredCount`).

## Deletion

The Discovery's finalizer waits for owned children to drain via
`ownerReferences.blockOwnerDeletion=true` cascade — each child Model's
own finalizer issues `POST /model/delete` against LiteLLM. Discovery
itself issues NO LiteLLM call.

## See also

- [Example on GitHub](https://github.com/ackstorm/alitellm-operator/tree/main/examples/example-deploy/03-modeldiscovery.yaml)
- [LiteLLMModel](model.md) — what the children look like after generation.
- [API Reference: LiteLLMModelDiscovery](../api-reference/litellm.ackstorm.ai.md#litellmmodeldiscovery)
