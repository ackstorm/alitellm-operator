# API Reference

## Packages
- [litellm.ackstorm.ai/v1alpha1](#litellmackstormaiv1alpha1)


## litellm.ackstorm.ai/v1alpha1

Package v1alpha1 contains API Schema definitions for the litellm v1alpha1 API group.

### Resource Types
- [LiteLLMA2AAgent](#litellma2aagent)
- [LiteLLMA2AAgentList](#litellma2aagentlist)
- [LiteLLMAccessGroup](#litellmaccessgroup)
- [LiteLLMAccessGroupList](#litellmaccessgrouplist)
- [LiteLLMConnection](#litellmconnection)
- [LiteLLMConnectionList](#litellmconnectionlist)
- [LiteLLMGuardRail](#litellmguardrail)
- [LiteLLMGuardRailList](#litellmguardraillist)
- [LiteLLMKey](#litellmkey)
- [LiteLLMKeyList](#litellmkeylist)
- [LiteLLMMCPServer](#litellmmcpserver)
- [LiteLLMMCPServerDiscovery](#litellmmcpserverdiscovery)
- [LiteLLMMCPServerDiscoveryList](#litellmmcpserverdiscoverylist)
- [LiteLLMMCPServerList](#litellmmcpserverlist)
- [LiteLLMMCPToolset](#litellmmcptoolset)
- [LiteLLMMCPToolsetList](#litellmmcptoolsetlist)
- [LiteLLMModel](#litellmmodel)
- [LiteLLMModelAlias](#litellmmodelalias)
- [LiteLLMModelAliasList](#litellmmodelaliaslist)
- [LiteLLMModelDiscovery](#litellmmodeldiscovery)
- [LiteLLMModelDiscoveryList](#litellmmodeldiscoverylist)
- [LiteLLMModelGroupBudget](#litellmmodelgroupbudget)
- [LiteLLMModelGroupBudgetList](#litellmmodelgroupbudgetlist)
- [LiteLLMModelList](#litellmmodellist)
- [LiteLLMTeam](#litellmteam)
- [LiteLLMTeamList](#litellmteamlist)



#### A2AAgentSpec



A2AAgentSpec defines the desired state of A2AAgent per spec §6.6
(`_FINALv3` flat shape).

A2A-01.06 collectively: a user can declare an A2AAgent CR registering
one A2A agent entry against the LiteLLM instance referenced by
LiteLLMConnection/default. The shape is flat per `_FINALv3`: NO
`spec.type` discriminator and NO nested `spec.litellm.*` sub-object.
`spec.endpoint` is the modeled typed field (overlays
`agent_card_params.url` per spec §6.6); `spec.agentCard` is a REQUIRED
JSON pass-through bag carrying the agent's published A2A protocol card;
`spec.params` is an OPTIONAL JSON pass-through bag forwarded verbatim
to `AgentConfig` top-level (NOT inside `agent_card_params`, per spec
§6.6 — diverges from MCP and is the source of the `agent_card_params`
collision in the ProjectionOverride taxonomy).

Two-pass substitution (Phase 5 D-04): on each reconcile, `spec.params`
is walked first, then `spec.agentCard`, sharing a single resolved
Secret map. Placeholders `{{NAME}}` in EITHER bag are resolved from
`spec.secrets[]` before the body reaches LiteLLM. The shared map
ensures a Secret referenced in both bags is fetched from the
Kubernetes API exactly once per reconcile.

Four-collision ProjectionOverride taxonomy (Phase 5 D-05) — fired as
Kubernetes Events with `reason=ProjectionOverride`, `type=Warning`,
each at most once per reconcile pass:
- agent_name — `spec.params.agent_name` overlaid by metadata.name.
- agent_card_params — `spec.params.agent_card_params` overlaid by spec.agentCard.
- agent_card_params.url — `spec.agentCard.url` overlaid by spec.endpoint.
- model_info — `spec.params.model_info` reserved by LiteLLM §6.6.



_Appears in:_
- [LiteLLMA2AAgent](#litellma2aagent)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `endpoint` _string_ | Endpoint is the A2A agent URL forwarded verbatim as the `url`<br />field inside `agent_card_params` of LiteLLM's `AgentConfig`.<br />Required + non-empty per spec §6.6. The reconciler does NOT<br />validate scheme/host structure beyond MinLength=1; users are<br />responsible for supplying a well-formed URL their A2A agent<br />runtime accepts. Collides with `spec.agentCard.url` if present<br />— the operator overlay always wins and emits a<br />`ProjectionOverride` Event keyed `agent_card_params.url`<br />(Phase 5 D-05). |  | MinLength: 1 <br />Required: \{\} <br /> |
| `agentCard` _[RawExtension](https://kubernetes.io/docs/reference/generated/kubernetes-api/v/#rawextension-runtime-pkg)_ | AgentCard is a REQUIRED JSON pass-through bag carrying the<br />agent's A2A protocol "agent card" structure (name, description,<br />capabilities, defaultInputModes, defaultOutputModes, skills,<br />etc.). Any JSON object is accepted<br />(x-kubernetes-preserve-unknown-fields: true) — the operator<br />validates only well-formedness; A2A protocol semantics are<br />enforced by LiteLLM and downstream agent runtimes.<br />String-typed leaves at ANY depth (including nested arrays like<br />`skills[].description`, `defaultInputModes[]`, `capabilities.*`<br />string leaves) may contain `\{\{NAME\}\}` placeholders resolved<br />from `spec.secrets[]` (§5.2; Phase 3 D-05; Phase 5 D-04<br />second-pass scope). Non-string leaves pass through unchanged.<br />If `spec.agentCard.url` is set, the operator overlays it with<br />`spec.endpoint` and emits a `ProjectionOverride` Event keyed<br />`agent_card_params.url` (Phase 5 D-05). |  | Required: \{\} <br /> |
| `params` _[RawExtension](https://kubernetes.io/docs/reference/generated/kubernetes-api/v/#rawextension-runtime-pkg)_ | Params is an OPTIONAL JSON pass-through bag forwarded verbatim<br />to LiteLLM's `AgentConfig` body at the TOP level (NOT inside<br />`agent_card_params` — diverges from MCP and is the source of<br />the `agent_card_params` collision in the ProjectionOverride<br />taxonomy). Any JSON object is accepted<br />(x-kubernetes-preserve-unknown-fields: true). String-typed leaf<br />values may contain `\{\{NAME\}\}` placeholders resolved from<br />`spec.secrets[]` (§5.2; Phase 5 D-04 first-pass scope).<br />The operator NEVER adds or removes keys inside this bag — the<br />user's declared keyset IS the desired state. Per Phase 5 D-05,<br />the operator applies structural overlays after substitution:<br />- `mergedBody.agent_name` is overlaid by metadata.name.<br />- `mergedBody.agent_card_params` is overlaid by spec.agentCard.<br />Collisions surface as `ProjectionOverride` Events keyed by the<br />offending top-level key. `model_info` triggers a warning Event<br />(LiteLLM-reserved per spec §6.6) but is NOT overlaid by the<br />operator (the user's value is preserved on its way to LiteLLM;<br />LiteLLM may itself reject the body). |  |  |
| `secrets` _[SecretSubstitution](#secretsubstitution) array_ | Secrets is the substitution map for resolving `\{\{NAME\}\}`<br />placeholders in `spec.params` AND `spec.agentCard` string-typed<br />leaves (Phase 5 D-04 — two-pass with shared resolvedSecrets<br />map). Each entry maps an uppercase NAME (the `as` field) to a<br />Kubernetes Secret key (`secretRef`). Placeholders in either bag<br />are replaced with the resolved plaintext value before the body<br />is forwarded to LiteLLM. Secret material NEVER appears in logs,<br />Events, or `status.conditions[].message` (§9.1, AC-S1).<br />SEC-03 uniqueness of `spec.secrets[].as` values is enforced as a<br />runtime check in the A2AAgent reconciler (same pattern as Model<br />And MCPServer — CEL list-uniqueness was<br />deferred to v1beta1).<br />SEC-07: if a declared `as` is unreferenced by ANY placeholder<br />across both bags (union of refs from the two-pass), the<br />reconciler emits a `UnusedSecretRef` Event (type=Normal). |  |  |
| `deletionPolicy` _string_ | DeletionPolicy controls finalizer behavior when the LiteLLM-side<br />DELETE cannot be confirmed (LiteLLM unavailable, 401, transient<br />error already retried). Defaults to "Orphan" to preserve REL-06<br />anti-storm: the CR is freed even if the LiteLLM entry may linger.<br />"Delete" blocks finalizer removal until the LiteLLM-side ack<br />succeeds, suitable for GitOps users who must not see "synced"<br />while a backend resource still exists.<br />Annotation override (`litellm.ackstorm.ai/deletion-policy-override`)<br />takes precedence over this field for runtime break-glass without a<br />spec mutation. | Orphan | Enum: [Orphan Delete] <br /> |


#### A2AAgentStatus



A2AAgentStatus defines the observed state of A2AAgent per spec §6.6 +
Phase 5 D-03 (nested `lastRendered` substruct).



_Appears in:_
- [LiteLLMA2AAgent](#litellma2aagent)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `observedGeneration` _integer_ | ObservedGeneration is the metadata.generation of the A2AAgent CR<br />the reconciler most recently processed successfully (OWN-08<br />carry-forward). |  |  |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v/#condition-v1-meta) array_ | Conditions carries the standard metav1.Condition list. The single<br />type defined for A2AAgent is `Ready`, with reason values from §6.0:<br />- Synced — rendered body matches LiteLLM; no drift.<br />- LiteLLMUnavailable — LiteLLMConnection/default not Ready<br />(D-08 echo-reason from connection cache).<br />- LiteLLMRejected — LiteLLM returned a 4xx (non-401) on mutation.<br />- SecretNotFound — a spec.secrets[].secretRef is missing OR<br />a `\{\{NAME\}\}` placeholder has no matching<br />spec.secrets[].as entry.<br />- InvalidConfig — spec.params or spec.agentCard not valid<br />JSON, or duplicate spec.secrets[].as<br />values. |  |  |
| `lastRendered` _[A2ALastRenderedStatus](#a2alastrenderedstatus)_ | LastRendered is the operator-side drift source of truth per Phase 3<br />D-01 / D-07 (extended for A2AAgent per Phase 5 D-03). It records<br />the post-substitution rendered state that was last successfully<br />applied to LiteLLM. The reconciler compares the current desired<br />state hash against `lastRendered.hash` to detect drift without<br />querying the LiteLLM API on every reconcile. |  |  |


#### A2ALastRenderedStatus



A2ALastRenderedStatus records the post-substitution rendered A2AAgent
state last successfully applied to LiteLLM (Phase 5 D-03).

Per Phase 5 D-02, `AgentID` is pinned across reconciles — the
reconciler resolves the LiteLLM-assigned agent_id once (via POST
/v1/agents response or, on the stale-status fallback path, via
`GET /v1/agents?health_check=false` + in-memory name filter) then
reads from status thereafter. Diverges from spec §6.6 (silent on
persistence); documented in spec/DEFECTS-1.82.6.md row
`DEF-§6.4/§6.6-ID-PERSIST`.

`PUT /v1/agents/{agent_id}` IS wholesale-replace per Phase 1 Probe 7
(verified on 1.82.6; not impacted by the Prisma defect that gated
MCP's PUT semantics) — no shrinkage delete-and-recreate path is
committed for A2AAgent.



_Appears in:_
- [A2AAgentStatus](#a2aagentstatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `hash` _string_ | Hash is the SHA-256 hex of the RFC 8785–canonicalized merged<br />post-substitution body (spec.params merged with spec.agentCard<br />and structural overlays \{agent_name, agent_card_params,<br />agent_card_params.url\}). An empty hash indicates the A2AAgent<br />has not yet been successfully reconciled. |  |  |
| `agentID` _string_ | AgentID is the LiteLLM-assigned UUID (agent_id) for this A2A<br />agent entry. Pinned per Phase 5 D-02 so the reconciler can call<br />`DELETE /v1/agents/<agent_id>` directly on the finalizer path<br />without re-resolving by name. On first reconcile, resolved from<br />the POST /v1/agents response body's `agent_id` field.<br />Diverges from spec §6.6: documented in<br />spec/DEFECTS-1.82.6.md row `DEF-§6.4/§6.6-ID-PERSIST`. |  |  |
| `at` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v/#time-v1-meta)_ | At is the timestamp of the last SUCCESSFUL render (NOT every<br />reconcile attempt — transient failures do not update this field). |  |  |


#### AccessGroupLastRenderedStatus



AccessGroupLastRenderedStatus records the rendered state last applied.

AccessGroupID is server-minted: LiteLLM 1.93.0 IGNORES a caller-supplied
access_group_id and mints a UUID (verified). Same posture as MCP toolset_id
and A2A agent_id, unlike team_id / MCP server_id which the operator pins to
metadata.name. Adoption of a pre-existing group therefore goes through the
unique `access_group_name`, which is metadata.name.



_Appears in:_
- [AccessGroupStatus](#accessgroupstatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `hash` _string_ | Hash is the SHA-256 hex of the RFC 8785–approximated canonical JSON of<br />the rendered body (shared canonicalJSON helper; spec.description is<br />excluded — it is not part of the authorization surface). |  |  |
| `accessGroupID` _string_ | AccessGroupID is the LiteLLM-assigned UUID, read from the POST response<br />or re-resolved by name via GET /v1/access_group. |  |  |
| `at` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v/#time-v1-meta)_ | At is the timestamp of the last SUCCESSFUL render. |  |  |


#### AccessGroupSpec



AccessGroupSpec defines the desired state of a LiteLLM access group — a
reusable bundle of models, MCP servers, and A2A agents that a team reaches
through LiteLLMTeam.spec.accessGroups. A team grants nothing by itself, so
access groups are the only way a team reaches anything.

SCOPE: this CRD owns the three RESOURCE dimensions only. It never writes
assigned_team_ids or assigned_key_ids. Team attachment is written from the
team side (team.access_group_ids), which is the face LiteLLM enforces on;
keeping a single writer per surface is what lets the operator skip
delta-repair machinery entirely.

SECURITY: access groups only ADD. A group grant OVERRIDES a team's
deny-by-default sentinel (models: ["no-default-models"]) — verified
2026-08-06 on LiteLLM 1.93.0. Granting a model here makes it reachable by
every team that attaches this group.

A group named `default` always exists: with no CR the operator keeps it
EMPTY, and deleting its CR empties the row instead of deleting it.



_Appears in:_
- [LiteLLMAccessGroup](#litellmaccessgroup)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `description` _string_ | Description is free text forwarded to LiteLLM's `description` field. |  |  |
| `models` _string array_ | Models lists concrete LiteLLM model names, forwarded to<br />access_model_names without resolution. Put model access-group TAGS in<br />ModelGroups instead (both land in the same LiteLLM field; the split is a<br />convention, not validated — the operator cannot tell a tag from a name).<br />The list is sorted before projection, so declaration order is not preserved. |  |  |
| `modelGroups` _string array_ | ModelGroups lists model access-group TAGS (model_info.access_groups,<br />e.g. `openai`, `a2a`). Unioned with Models into access_model_names;<br />LiteLLM expands tags itself (verified for inference on v1.99.1). |  |  |
| `mcpServers` _string array_ | MCPServers is the list of MCP server NAMES this group grants. Each name<br />is resolved to a server_id via GET /v1/mcp/server before projection,<br />because access_mcp_server_ids matches on ids and silently ignores names.<br />An unresolved name parks the CR Ready=False reason=MCPServerNotFound;<br />it is re-driven by the periodic SafetyRelistRunnable, not requeued<br />(ordering dependency with LiteLLMMCPServer CRs — it self-heals once<br />the server exists). |  |  |
| `mcpServerGroups` _string array_ | MCPServerGroups is a list of MCP server access-group TAGS. Every<br />LiteLLMMCPServer in this namespace whose spec.params.mcp_access_groups<br />(or the access_groups alias) contains one of these tags, and which is<br />registered (status.lastRendered.serverID set), is added to this group's<br />access_mcp_server_ids alongside spec.mcpServers. Re-resolved whenever any<br />LiteLLMMCPServer changes. A tag matching no server is not an error.<br />SECURITY: this widens automatically — tagging a new server grants it to<br />every team that attaches this group. |  |  |
| `agents` _string array_ | Agents is the list of A2A agent NAMES this group grants. Each name is<br />resolved to an agent_id via GET /v1/agents, same reason and same<br />parking behaviour as MCPServers (reason=AgentNotFound). |  |  |
| `agentGroups` _string array_ | AgentGroups is a list of A2A agent access-group TAGS. Every<br />LiteLLMA2AAgent in this namespace whose spec.params.agent_access_groups<br />(or the access_groups alias) contains one of these tags, and which is<br />registered (status.lastRendered.agentID set), is added to this group's<br />access_agent_ids alongside spec.agents. Re-resolved whenever any<br />LiteLLMA2AAgent changes. A tag matching no agent is not an error.<br />SECURITY: this widens automatically — tagging a new agent grants it to<br />every team that attaches this group. |  |  |
| `deletionPolicy` _string_ | DeletionPolicy controls finalizer behavior when the LiteLLM-side DELETE<br />cannot be confirmed. Defaults to "Orphan" per REL-06 anti-storm. | Orphan | Enum: [Orphan Delete] <br /> |


#### AccessGroupStatus



AccessGroupStatus defines the observed state of a LiteLLMAccessGroup.



_Appears in:_
- [LiteLLMAccessGroup](#litellmaccessgroup)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `observedGeneration` _integer_ | ObservedGeneration is the metadata.generation most recently processed. |  |  |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v/#condition-v1-meta) array_ | Conditions carries the standard metav1.Condition list. The single type<br />is `Ready`, with reasons:<br />  - Synced             — rendered group matches LiteLLM.<br />  - LiteLLMUnavailable — LiteLLMConnection/default not usable.<br />  - LiteLLMRejected    — LiteLLM returned a 4xx (non-401) on mutation.<br />  - MCPServerNotFound  — a spec.mcpServers name does not resolve yet.<br />  - AgentNotFound      — a spec.agents name does not resolve yet.<br />  - RecreateThrottled  — created-but-not-listed storm breaker tripped. |  |  |
| `lastRendered` _[AccessGroupLastRenderedStatus](#accessgrouplastrenderedstatus)_ | LastRendered is the operator-side drift source of truth. |  |  |


#### AliasEntryStatus



AliasEntryStatus is the observed state of one ModelAliasEntry.

  - Applied        — true iff this entry currently holds the slot for its
    Name in LiteLLM router_settings.model_group_alias (i.e. won the
    alphabetical-last-wins tie-break across all CRs).
  - ConflictsWith  — when Applied=false, "<namespace>/<name>#<index>" of
    the CR+entry that won the slot.
  - AppliedValue   — when Applied=true, the Value last successfully
    written for this Name.



_Appears in:_
- [LiteLLMModelAliasStatus](#litellmmodelaliasstatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Name mirrors spec.aliases[].name for the entry this status row<br />describes. |  |  |
| `applied` _boolean_ | Applied is true iff this entry is the current winner for Name in<br />LiteLLM router_settings.model_group_alias. |  |  |
| `appliedValue` _string_ | AppliedValue is the Value the operator last successfully wrote into<br />router_settings.model_group_alias[Name] for this entry. Empty until<br />the first successful POST /config/update on which this entry won. |  |  |
| `conflictsWith` _string_ | ConflictsWith is "<namespace>/<name>#<index>" identifying the winning<br />CR+entry when Applied=false; empty when Applied=true. |  |  |


#### BudgetSpec



BudgetSpec is the optional sub-block on TeamSpec that carries the LiteLLM
team budget (per spec §6.7). It MUST be modeled as a pointer at the
TeamSpec level (`Budget *BudgetSpec`) so that whole-block absence is
distinguishable from `Budget{}` — when the user omits `spec.budget`
entirely, the reconciler emits `max_budget: null` AND
`budget_duration: null` on the `POST /team/update` body (§6.7 "Clearing
budget" — relies on the wholesale-replace semantic of POST /team/update
per §5.1, Q10). Both LiteLLM fields are `anyOf: [<type>, null]` in the
1.82.6 OpenAPI, so the null form is the canonical "no budget set"
signal.

Float64 precision is adopted for v1alpha1 per spec §6.7; a string-encoded
resource.Quantity-style form is deferred unless penny-precision-at-scale
becomes a concern.



_Appears in:_
- [KeySpec](#keyspec)
- [TeamSpec](#teamspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `limit` _float_ | Limit is the USD budget cap for the LiteLLM team, projected<br />verbatim onto `max_budget` (number). Modeled as `*float64` so the<br />reconciler can distinguish "user set 0.0" from "user omitted the<br />field" — the former projects to `max_budget: 0.0`, the latter to<br />`max_budget: null` (per spec §6.7 "Clearing budget"). |  |  |
| `period` _string_ | Period is the budget reset interval as a duration string, projected<br />verbatim onto `budget_duration` (string). CEL admission rejects any<br />value that does not match `^[0-9]+[smhd]$` (seconds \| minutes \|<br />hours \| days — per spec §6.7). MinLength=1 is NOT applied<br />independently: the regex pattern + `omitempty` together cover<br />absence (no pattern check fires when the field is absent), and a<br />present-but-empty value (`""`) is rejected by the regex itself. |  | Pattern: `^[0-9]+[smhd]$` <br /> |


#### FailedCandidate



FailedCandidate records a candidate whose K8s apiserver write
(Server-Side Apply patch) failed for a non-collision reason. The
Reason enum is intentionally single-valued in _FINALv3: Discovery
never calls LiteLLM, so LiteLLMRejected / LiteLLMUnavailable are NOT
Discovery-level reasons (MDISC-26 / D-10). See CONTEXT.md
<specifics> line 284 and PATTERNS.md line 1037.



_Appears in:_
- [ModelDiscoveryStatus](#modeldiscoverystatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Name is the normalized candidate name (post-prefix +<br />normalization, the value that would have become the child Model's<br />metadata.name). |  | MinLength: 1 <br />Required: \{\} <br /> |
| `reason` _string_ | Reason classifies the failure. Single-valued enum per _FINALv3<br />(MDISC-26): only ChildCRWriteFailed is valid; LiteLLMRejected and<br />LiteLLMUnavailable have been retired from Discovery-level reasons<br />(MDISC-27 — Discovery never calls LiteLLM; those reasons surface<br />on the child Model's status instead). |  | Enum: [ChildCRWriteFailed] <br />Required: \{\} <br /> |
| `message` _string_ | Message is a free-form diagnostic. Per §9.1, MUST NOT contain<br />secret material — AWS error strings are sanitized via the<br />reconciler's sanitizeAWSError helper before surfacing here. |  |  |


#### GuardRailLastRenderedStatus



GuardRailLastRenderedStatus records the post-substitution rendered
state that was last successfully applied to LiteLLM via POST
/guardrails or PUT /guardrails/{guardrail_id}. Operator-side drift
source of truth — the reconciler compares the current desired hash
against Hash to decide whether a mutation is needed (D-01).



_Appears in:_
- [GuardRailStatus](#guardrailstatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `hash` _string_ | Hash is the SHA-256 hex of the RFC 8785-canonicalized<br />post-substitution Guardrail body (top-level guardrail_name,<br />guardrail_info, policy_template, plus litellm_params) — minus<br />server-assigned fields (guardrail_id, created_at, updated_at).<br />An empty hash means the CR has not yet been successfully<br />reconciled. |  |  |
| `guardrailID` _string_ | GuardrailID is the server-assigned UUID returned by POST<br />/guardrails. The reconciler persists it here so subsequent PUT<br />and DELETE calls can address the row directly without an extra<br />GET /v2/guardrails/list lookup. Empty until the first<br />successful create. |  |  |
| `definitionLocation` _string_ | DefinitionLocation mirrors LiteLLM's<br />guardrail_definition_location enum: "db" for rows created via<br />POST /guardrails (operator-addressable), or "config" for rows<br />loaded from the LiteLLM config file (NOT addressable via the<br />CRUD API). When "config" the reconciler MUST NOT attempt<br />mutation; instead it sets Ready=False,<br />reason=ConflictsWithConfigGuardrail. |  |  |
| `poolSize` _integer_ | PoolSize is the number of LiteLLMGuardRail CRs sharing<br />spec.guardrailName on the owning connection at the time of the<br />last successful render (load-balancing pool member count, for<br />observability). |  |  |
| `at` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v/#time-v1-meta)_ | At is the timestamp of the last SUCCESSFUL render (not every<br />reconcile attempt — transient failures do not update this<br />field). |  |  |


#### GuardRailMode

_Underlying type:_ _string_

GuardRailMode is one execution lifecycle slot recognized by LiteLLM's
GuardrailEventHooks enum (litellm/types/guardrails.py). The operator
emits the mode as a scalar string when the user supplies exactly one
element, and as a JSON array when more than one is given —
LiteLLM accepts both shapes on POST /guardrails.

pre_call / post_call / during_call / logging_only are the standard
slots. pre_mcp_call / during_mcp_call / post_mcp_call are
MCP-specific; post_mcp_call runs on the tool result before it reaches
the model. The realtime slot is mutually exclusive with the others
(validation in the reconciler).

_Validation:_
- Enum: [pre_call post_call during_call logging_only pre_mcp_call during_mcp_call post_mcp_call realtime_input_transcription]

_Appears in:_
- [GuardRailSpec](#guardrailspec)



#### GuardRailSpec



GuardRailSpec defines the desired state of LiteLLMGuardRail.

A LiteLLMGuardRail CR registers one LiteLLM guardrail entry against
the LiteLLMConnection/default instance (POST /guardrails). Two CRs
sharing spec.guardrailName form a load-balancing pool: LiteLLM
dispatches across all entries with identical guardrail_name.

Per-key / per-team opt-in (a LiteLLM Enterprise runtime feature) is
not modeled: LiteLLMKey and LiteLLMTeam have no guardrails field.

Shape mirrors LiteLLMModel: pass-through spec.params (litellm_params)
and spec.info (guardrail_info), with {{NAME}} placeholders resolved
from spec.secrets[] at reconcile time. String values matching
"os.environ/<VAR>" are forwarded verbatim — the LiteLLM Deployment
admin owns the corresponding env var (this operator is an HTTP-API
client and never touches the LiteLLM Deployment).



_Appears in:_
- [LiteLLMGuardRail](#litellmguardrail)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `guardrailName` _string_ | GuardrailName is the litellm_params.guardrail_name callers use<br />to reference this guardrail. Two LiteLLMGuardRail CRs sharing<br />this name form a load-balancing pool (operator POSTs both;<br />LiteLLM dispatches across the pool). |  | MaxLength: 253 <br />MinLength: 1 <br />Required: \{\} <br /> |
| `provider` _string_ | Provider is forwarded verbatim as litellm_params.guardrail.<br />Open-string — any value LiteLLM accepts is allowed so the<br />operator does not require a release when upstream adds a new<br />provider. Common values (2026): litellm_content_filter, aporia,<br />lakera_v2, bedrock/guardrail, presidio, azure/text_moderations,<br />openai_moderation, model_armor, generic_guardrail_api,<br />prompt_guard, hide_secrets, custom_guardrail, custom_code.<br />See https://docs.litellm.ai/docs/guardrail_providers. |  | MinLength: 1 <br />Required: \{\} <br /> |
| `mode` _[GuardRailMode](#guardrailmode) array_ | Mode is one or more execution slots from GuardrailEventHooks.<br />The operator emits a scalar string on the wire when len == 1<br />and an array otherwise. realtime_input_transcription must be<br />the only element (enforced in the reconciler — invalid combos<br />surface as Ready=False, reason=InvalidMode).<br />MaxItems=7 admits all seven non-realtime hook slots (pre_call,<br />post_call, during_call, logging_only, pre_mcp_call, during_mcp_call,<br />post_mcp_call) in a single guardrail. realtime_input_transcription<br />is the mutually-exclusive 8th enum value, rejected here by count<br />and enforced as single-element in the reconciler. |  | Enum: [pre_call post_call during_call logging_only pre_mcp_call during_mcp_call post_mcp_call realtime_input_transcription] <br />MaxItems: 7 <br />MinItems: 1 <br />Required: \{\} <br /> |
| `defaultOn` _boolean_ | DefaultOn renders as litellm_params.default_on. When true the<br />guardrail evaluates on every request even when keys/teams have<br />not explicitly opted in. Server-side default is false; omit to<br />inherit. A *bool is used so a nil value omits the field from the<br />rendered body (rather than sending the Go zero value). |  |  |
| `policyTemplate` _string_ | PolicyTemplate names a reusable rule bundle stored server-side<br />(Guardrail.policy_template — top-level field, NOT inside<br />litellm_params). When set, the named template is merged with<br />litellm_params at evaluation time. |  |  |
| `params` _[RawExtension](https://kubernetes.io/docs/reference/generated/kubernetes-api/v/#rawextension-runtime-pkg)_ | Params is the litellm_params pass-through bag (any JSON object<br />accepted via x-kubernetes-preserve-unknown-fields). Forwarded<br />verbatim to LiteLLM on POST /guardrails and PUT<br />/guardrails/\{guardrail_id\}, after \{\{NAME\}\} substitution from<br />spec.secrets[] is applied to string-typed leaves.<br />String leaves matching "os.environ/<VAR>" pass through unchanged<br />— LiteLLM resolves them at runtime against its own process env.<br />The LiteLLM Deployment admin owns provisioning of these env<br />vars; the operator does not touch the LiteLLM Deployment.<br />Reserved keys are stripped from this bag before send and<br />surfaced via a Warning Event (reason=ReservedKeyStripped) — the<br />canonical home for each is the typed spec field shown:<br />  - guardrail        → spec.provider<br />  - mode             → spec.mode<br />  - default_on       → spec.defaultOn<br />  - policy_template  → spec.policyTemplate<br />  - guardrail_name   → spec.guardrailName<br />All other keys flow through untouched, including but not limited<br />to: api_base, api_key, weight (load-balancing), category_thresholds<br />(Lakera), patterns, blocked_words, categories, image_model<br />(litellm_content_filter), unreachable_fallback<br />(Literal["fail_closed","fail_open"]), extra_headers,<br />skip_system_message_in_guardrail, skip_tool_message_in_guardrail,<br />mask_request_content, mask_response_content,<br />violation_message_template, end_session_after_n_fails,<br />on_violation, realtime_violation_message,<br />experimental_use_latest_role_message_only,<br />additional_provider_specific_params, custom_code,<br />pangea_input_recipe, pangea_output_recipe, template_id / location<br />/ credentials / api_endpoint / fail_on_error (Model Armor),<br />guardrailIdentifier / guardrailVersion / aws_region_name /<br />aws_access_key_id / aws_secret_access_key (Bedrock),<br />presidio_analyzer_api_base / presidio_anonymizer_api_base /<br />pii_entities / output_parse_response (Presidio), ...<br />LiteLLM's litellm_params Pydantic model is extra="allow" so any<br />future field flows through without a CRD schema change. |  |  |
| `info` _[RawExtension](https://kubernetes.io/docs/reference/generated/kubernetes-api/v/#rawextension-runtime-pkg)_ | Info is the guardrail_info pass-through bag (top-level on the<br />Guardrail body, alongside litellm_params). Surfaced through<br />GET /v2/guardrails/list; typically carries a free-form<br />description and an optional dynamic-request parameter schema<br />consumed by clients. Same \{\{NAME\}\} substitution rules as<br />spec.params apply. |  |  |
| `secrets` _[SecretSubstitution](#secretsubstitution) array_ | Secrets is the substitution map for \{\{NAME\}\} placeholders<br />embedded in spec.params and spec.info string-typed leaves.<br />Each entry maps an uppercase NAME (the as field) to a<br />Kubernetes Secret key (secretRef). Placeholders are replaced<br />with the resolved plaintext value before the body is forwarded<br />to LiteLLM. Secret material never appears in logs, Events, or<br />status conditions.<br />Secrets MUST reside in the same namespace as the<br />LiteLLMGuardRail CR (no cross-namespace resolution in v1alpha1).<br />A missing Secret or key surfaces as Ready=False,<br />reason=SecretNotFound; a \{\{NAME\}\} with no matching<br />spec.secrets[] entry surfaces as Ready=False,<br />reason=UnresolvedPlaceholder.<br />String leaves of the form "os.environ/<VAR>" are NOT<br />substituted — they pass through unchanged. |  |  |
| `deletionPolicy` _string_ | DeletionPolicy controls finalizer behavior when the LiteLLM-side<br />DELETE cannot be confirmed (LiteLLM unavailable, 401, transient<br />error already retried). Defaults to "Orphan" to preserve REL-06<br />anti-storm: the CR is freed even if the LiteLLM entry may linger.<br />"Delete" blocks finalizer removal until the LiteLLM-side ack<br />succeeds, suitable for GitOps users who must not see "synced"<br />while a backend resource still exists.<br />Annotation override (`litellm.ackstorm.ai/deletion-policy-override`)<br />takes precedence over this field for runtime break-glass without a<br />spec mutation. | Orphan | Enum: [Orphan Delete] <br /> |


#### GuardRailStatus



GuardRailStatus defines the observed state of LiteLLMGuardRail.



_Appears in:_
- [LiteLLMGuardRail](#litellmguardrail)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `observedGeneration` _integer_ | ObservedGeneration is the metadata.generation of the<br />LiteLLMGuardRail CR the reconciler most recently processed<br />successfully (OWN-08). |  |  |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v/#condition-v1-meta) array_ | Conditions carries the standard metav1.Condition list. The<br />single type defined for LiteLLMGuardRail is Ready, with reason<br />values:<br />  - Synced — rendered body matches LiteLLM; no drift.<br />  - LiteLLMUnavailable — LiteLLMConnection/default not Ready.<br />  - LiteLLMRejected — LiteLLM returned a 4xx/5xx on mutation.<br />  - SecretNotFound — a spec.secrets[].secretRef is missing.<br />  - UnresolvedPlaceholder — a \{\{NAME\}\} in spec.params/info has<br />    no matching spec.secrets[] entry.<br />  - InvalidMode — spec.mode combination is rejected<br />    (e.g. realtime_input_transcription not alone).<br />  - ConflictsWithConfigGuardrail — a guardrail of the same name<br />    is already loaded from the LiteLLM config file<br />    (guardrail_definition_location=config); such rows are not<br />    addressable via POST/PUT/DELETE /guardrails.<br />  - PoolProviderMismatch — two CRs share guardrailName but<br />    declare different providers. |  |  |
| `lastRendered` _[GuardRailLastRenderedStatus](#guardraillastrenderedstatus)_ | LastRendered is the operator-side drift source of truth (D-01,<br />D-07 — same pattern as LiteLLMModel). On each reconcile the<br />rendered post-substitution body is hashed and compared against<br />LastRendered.Hash; a mismatch triggers a PUT /guardrails/\{id\}<br />(drift correction) and increments<br />alitellm_operator_drift_corrected_total\{domain=guardrail,action=update_drifted\}. |  |  |


#### KeyLastRenderedStatus



KeyLastRenderedStatus records what was last applied to LiteLLM. It never
holds the key value.



_Appears in:_
- [KeyStatus](#keystatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `hash` _string_ | Hash is the SHA-256 of the rendered models, routes, budget and limits. |  |  |
| `keyAlias` _string_ | KeyAlias is the key's alias in LiteLLM (metadata.name). |  |  |
| `at` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v/#time-v1-meta)_ |  |  |  |


#### KeySecretRef



KeySecretRef names the Secret entry the operator writes the key value to.
Unlike SecretKeyRef it carries a namespace: the LiteLLMKey lives in the
operator's namespace and the Secret in the consuming service's.



_Appears in:_
- [KeySpec](#keyspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `namespace` _string_ | Namespace of the Secret. The operator needs get/create/delete on<br />Secrets there (Helm value keySecretNamespaces). |  | MinLength: 1 <br /> |
| `name` _string_ | Name of the Secret. The operator creates it and refuses one it did<br />not create. |  | MinLength: 1 <br /> |
| `key` _string_ | Key is the entry inside the Secret's data that holds the key value. |  | MinLength: 1 <br /> |


#### KeySpec



KeySpec declares a LiteLLM virtual key with no user and no team.



_Appears in:_
- [LiteLLMKey](#litellmkey)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `models` _string array_ | Models the key may call, projected onto `models`. LiteLLM model names<br />or LiteLLMModelAlias names; not validated against LiteLLM. A key with<br />none can call no model. |  | items:MinLength: 1 <br /> |
| `allowedRoutes` _string array_ | AllowedRoutes confines the key to these proxy routes, projected<br />verbatim onto `allowed_routes`: a path (matches itself and anything<br />under it), a `*` wildcard or a LiteLLM route group name. It also opens<br />admin-only routes such as /metrics to the key. Empty leaves the key on<br />LiteLLM's default routes. Not validated against LiteLLM. |  | items:MinLength: 1 <br /> |
| `budget` _[BudgetSpec](#budgetspec)_ | Budget caps the key's spend (max_budget, budget_duration). |  |  |
| `rateLimits` _[RateLimitsSpec](#ratelimitsspec)_ | RateLimits caps the key's request and token rate (rpm_limit, tpm_limit). |  |  |
| `secretRef` _[KeySecretRef](#keysecretref)_ | SecretRef is where the key value is written. Immutable: to move the<br />Secret, delete and recreate the LiteLLMKey. |  |  |
| `deletionPolicy` _string_ | DeletionPolicy controls finalizer behavior when the LiteLLM-side DELETE<br />cannot be confirmed. Defaults to "Orphan" per REL-06 anti-storm. | Orphan | Enum: [Orphan Delete] <br /> |


#### KeyStatus







_Appears in:_
- [LiteLLMKey](#litellmkey)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `observedGeneration` _integer_ |  |  |  |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v/#condition-v1-meta) array_ | Conditions: single type `Ready`, reasons Synced, LiteLLMUnavailable,<br />LiteLLMRejected, SecretAccessDenied, SecretNotOwned, Conflict. |  |  |
| `lastRendered` _[KeyLastRenderedStatus](#keylastrenderedstatus)_ |  |  |  |


#### LastRenderedStatus



LastRenderedStatus records the post-substitution rendered state that was
last successfully applied to LiteLLM. This is the operator-side drift
source of truth (D-01): the reconciler compares the current desired hash
against Hash to decide whether a LiteLLM mutation is needed.

D-02 (delete-and-recreate pivot): ParamsKeys and InfoKeys are required for
per-bag shrinkage detection. If any key is removed from either bag
(persistedKeys \ desiredKeys is non-empty), the reconciler deletes the
existing LiteLLM entry and re-creates it, then re-pins ModelID to
the freshly-assigned UUID. See spec/DEFECTS-1.82.6.md row 2.

D-04: ModelID diverges from spec §6.2 ("operator does not persist
the assigned model_info.id"). Persistence is a pragmatic win for a low-rate
operator — saves a GET /model/info per reconcile. Documented deviation.



_Appears in:_
- [ModelStatus](#modelstatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `hash` _string_ | Hash is the SHA-256 hex of the RFC 8785–canonicalized merged<br />post-substitution body (spec.params merged with spec.info, after<br />\{\{NAME\}\} substitution, before the model_info.id overlay). The hash<br />deliberately excludes model_info.id so that CREATE vs UPDATE reconciles<br />do not oscillate (D-01). An empty hash indicates the Model has not yet<br />been successfully reconciled. |  |  |
| `paramsKeys` _string array_ | ParamsKeys is the sorted list of dotted-path keys present in spec.params<br />at the time of the last successful render (D-02). The reconciler diffs<br />this against the current spec.params keyset: if any key is absent in the<br />desired state (a shrinkage), the full delete-and-recreate path is taken<br />instead of POST /model/update (D-02, see spec/DEFECTS-1.82.6.md row 2). |  |  |
| `infoKeys` _string array_ | InfoKeys is the sorted list of dotted-path keys present in spec.info at<br />the time of the last successful render (D-02). Same shrinkage-detection<br />semantics as ParamsKeys — any key removal in EITHER bag triggers<br />delete-and-recreate. |  |  |
| `infoHash` _string_ | InfoHash is the SHA-256 (hex) of the canonical-JSON rendered<br />model_info blob (excluding the operator-managed `id` overlay). It<br />detects model_info value/key changes that REQUIRE a delete+recreate,<br />because LiteLLM POST /model/update never persists the model_info blob<br />(only POST /model/new does). Empty on a pre-upgrade status → backfilled<br />silently on the next reconcile (no recreate) to avoid a mass recreate<br />on operator upgrade. |  |  |
| `modelID` _string_ | ModelID is the LiteLLM-assigned UUID (model_info.id) for this<br />Model entry. Persisted here so the reconciler can reference it directly<br />on subsequent reconciles without an extra GET /model/info call (D-04).<br />IMPORTANT (D-02 consequence): on every delete-and-recreate cycle, LiteLLM<br />assigns a fresh UUID. The reconciler MUST re-pin this field to the new<br />UUID inside the same reconcile that performed the delete+recreate, before<br />returning success, to avoid a stale-ID 404 on the next reconcile.<br />Diverges from spec §6.2: documented in spec/DEFECTS-1.82.6.md row 7 (D-04). |  |  |
| `at` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v/#time-v1-meta)_ | At is the timestamp of the last SUCCESSFUL render (NOT every reconcile<br />attempt — transient failures do not update this field). Reconcile<br />attempt frequency is observable via controller-runtime workqueue metrics<br />and alitellm_operator_cr_status_age_seconds (§10 / OBS-03). |  |  |


#### LiteLLMA2AAgent



LiteLLMA2AAgent is the Schema for the litellma2aagents API per spec §6.6 (`_FINALv3`).

A2A-01.06: a LiteLLMA2AAgent CR registers one A2A agent entry against
LiteLLM via the admin-immediate path (`POST /v1/agents`).

Finalizer (spec §7.5): `a2aagents.litellm.ackstorm.ai/finalizer` —
issues `DELETE /v1/agents/<agent_id>` before the CR is removed from
etcd. The finalizer constant lives in
internal/controller/a2aagent_controller.go.



_Appears in:_
- [LiteLLMA2AAgentList](#litellma2aagentlist)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `litellm.ackstorm.ai/v1alpha1` | | |
| `kind` _string_ | `LiteLLMA2AAgent` | | |
| `kind` _string_ | Kind is a string value representing the REST resource this object represents.<br />Servers may infer this from the endpoint the client submits requests to.<br />Cannot be updated.<br />In CamelCase.<br />More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds |  |  |
| `apiVersion` _string_ | APIVersion defines the versioned schema of this representation of an object.<br />Servers should convert recognized schemas to the latest internal value, and<br />may reject unrecognized values.<br />More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#resources |  |  |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[A2AAgentSpec](#a2aagentspec)_ |  |  |  |
| `status` _[A2AAgentStatus](#a2aagentstatus)_ |  |  |  |


#### LiteLLMA2AAgentList



LiteLLMA2AAgentList contains a list of LiteLLMA2AAgent.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `litellm.ackstorm.ai/v1alpha1` | | |
| `kind` _string_ | `LiteLLMA2AAgentList` | | |
| `kind` _string_ | Kind is a string value representing the REST resource this object represents.<br />Servers may infer this from the endpoint the client submits requests to.<br />Cannot be updated.<br />In CamelCase.<br />More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds |  |  |
| `apiVersion` _string_ | APIVersion defines the versioned schema of this representation of an object.<br />Servers should convert recognized schemas to the latest internal value, and<br />may reject unrecognized values.<br />More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#resources |  |  |
| `metadata` _[ListMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v/#listmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `items` _[LiteLLMA2AAgent](#litellma2aagent) array_ |  |  |  |


#### LiteLLMAccessGroup



LiteLLMAccessGroup is the Schema for the litellmaccessgroups API.

metadata.name IS the LiteLLM `access_group_name` (unique server-side — a
duplicate create returns 409), which is how the operator adopts a
pre-existing group after a restart.

Finalizer: `accessgroups.litellm.ackstorm.ai/finalizer`



_Appears in:_
- [LiteLLMAccessGroupList](#litellmaccessgrouplist)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `litellm.ackstorm.ai/v1alpha1` | | |
| `kind` _string_ | `LiteLLMAccessGroup` | | |
| `kind` _string_ | Kind is a string value representing the REST resource this object represents.<br />Servers may infer this from the endpoint the client submits requests to.<br />Cannot be updated.<br />In CamelCase.<br />More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds |  |  |
| `apiVersion` _string_ | APIVersion defines the versioned schema of this representation of an object.<br />Servers should convert recognized schemas to the latest internal value, and<br />may reject unrecognized values.<br />More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#resources |  |  |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[AccessGroupSpec](#accessgroupspec)_ |  |  |  |
| `status` _[AccessGroupStatus](#accessgroupstatus)_ |  |  |  |


#### LiteLLMAccessGroupList



LiteLLMAccessGroupList contains a list of LiteLLMAccessGroup.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `litellm.ackstorm.ai/v1alpha1` | | |
| `kind` _string_ | `LiteLLMAccessGroupList` | | |
| `kind` _string_ | Kind is a string value representing the REST resource this object represents.<br />Servers may infer this from the endpoint the client submits requests to.<br />Cannot be updated.<br />In CamelCase.<br />More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds |  |  |
| `apiVersion` _string_ | APIVersion defines the versioned schema of this representation of an object.<br />Servers should convert recognized schemas to the latest internal value, and<br />may reject unrecognized values.<br />More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#resources |  |  |
| `metadata` _[ListMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v/#listmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `items` _[LiteLLMAccessGroup](#litellmaccessgroup) array_ |  |  |  |


#### LiteLLMConnection



LiteLLMConnection is the Schema for the litellmconnections API.

CONN-02: the CEL XValidation rule above (placed on the resource root,
not on Spec) rejects any LiteLLMConnection with metadata.name != "default"
at admission time — the operator never sees the CR. This is the v1alpha1
singleton-by-name enforcement strategy (no admission webhook needed).



_Appears in:_
- [LiteLLMConnectionList](#litellmconnectionlist)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `litellm.ackstorm.ai/v1alpha1` | | |
| `kind` _string_ | `LiteLLMConnection` | | |
| `kind` _string_ | Kind is a string value representing the REST resource this object represents.<br />Servers may infer this from the endpoint the client submits requests to.<br />Cannot be updated.<br />In CamelCase.<br />More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds |  |  |
| `apiVersion` _string_ | APIVersion defines the versioned schema of this representation of an object.<br />Servers should convert recognized schemas to the latest internal value, and<br />may reject unrecognized values.<br />More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#resources |  |  |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[LiteLLMConnectionSpec](#litellmconnectionspec)_ |  |  |  |
| `status` _[LiteLLMConnectionStatus](#litellmconnectionstatus)_ |  |  |  |


#### LiteLLMConnectionList



LiteLLMConnectionList contains a list of LiteLLMConnection.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `litellm.ackstorm.ai/v1alpha1` | | |
| `kind` _string_ | `LiteLLMConnectionList` | | |
| `kind` _string_ | Kind is a string value representing the REST resource this object represents.<br />Servers may infer this from the endpoint the client submits requests to.<br />Cannot be updated.<br />In CamelCase.<br />More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds |  |  |
| `apiVersion` _string_ | APIVersion defines the versioned schema of this representation of an object.<br />Servers should convert recognized schemas to the latest internal value, and<br />may reject unrecognized values.<br />More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#resources |  |  |
| `metadata` _[ListMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v/#listmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `items` _[LiteLLMConnection](#litellmconnection) array_ |  |  |  |


#### LiteLLMConnectionSpec



LiteLLMConnectionSpec defines the desired state of LiteLLMConnection.

CONN-01: a user can declare a LiteLLMConnection with spec.endpoint and
spec.masterKeySecretRef{name, key}, where both `name` and `key` are
required and non-empty. Field-level CEL constraints are enforced by
the +kubebuilder:validation:Required + MinLength=1 markers below.



_Appears in:_
- [LiteLLMConnection](#litellmconnection)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `endpoint` _string_ | Endpoint is the base URL of the LiteLLM instance the operator<br />will probe and mutate against. Example:<br />"http://litellm.default.svc.cluster.local:4000".<br />The endpoint is used for both the periodic POST /key/health probe<br />(CONN-03, see internal/litellm/keyinfo.go for the §6.1 deviation<br />note) and every Phase 3+ domain mutation call. The value is<br />trimmed of any trailing slash by litellm.NewClient at the wire<br />layer; users may include or omit the trailing slash without<br />observable effect. |  | MaxLength: 2048 <br />MinLength: 1 <br />Pattern: `^https?://[^@\s?#]+(:[0-9]\{1,5\})?(/[^\s?#]*)?$` <br />Required: \{\} <br /> |
| `masterKeySecretRef` _[SecretKeyRef](#secretkeyref)_ | MasterKeySecretRef points to the Kubernetes Secret that carries<br />the LiteLLM master key (sk-.). Both `name` and `key` are<br />required per CONN-01; the SecretKeyRef type enforces non-empty<br />values via its own MinLength=1 markers. The Secret MUST live in<br />the same namespace as the LiteLLMConnection CR (no cross-namespace<br />resolution in v1alpha1).<br />The reconciler reads the Secret with the operator's ServiceAccount<br />at probe time; missing Secret or missing key surfaces as<br />Ready=False, reason=SecretNotFound (§6.0 reason set). |  | Required: \{\} <br /> |
| `mcpToolPrefixSeparator` _string_ | MCPToolPrefixSeparator names the character that the target LiteLLM<br />instance REJECTS inside `server_name` at `POST /v1/mcp/server` time<br />(HTTP 400 "Server name cannot contain '<sep>'."). The opposite<br />member of the \{".", "-"\} pair is allowed inside `server_name`.<br />Empirically (FIX2.txt HIGH-1, 2026-05-22, against LiteLLM v1.85.1<br />upstream image), the rejection character is "." regardless of the<br />LiteLLM-side MCP_TOOL_PREFIX_SEPARATOR env var. The "." default<br />matches stock LiteLLM out-of-the-box; users running a non-stock<br />LiteLLM that forbids "-" must set this field explicitly to "-".<br />The operator reads this field to sanitize the LiteLLM-side<br />`server_name` and `alias` for every MCPServer routed through this<br />Connection. The K8s `metadata.name` is left untouched —<br />sanitization is wire-boundary only.<br />Valid values:<br />  - "." (default; matches LiteLLM v1.85.1 stock validator). Forbids<br />    '.' in server_name; the operator rewrites '.' → '-' in the wire<br />    payload when (and only when) the input contains '.'.<br />  - "-" Legacy / non-stock LiteLLM that forbids '-' in server_name;<br />    the operator rewrites '-' → '.' in the wire payload when (and<br />    only when) the input contains '-'.<br />FIX.txt HIGH-1 (2026-05-22): added the field after dotted Discovery<br />  children failed at the LiteLLM-side validator on default deploys.<br />FIX2.txt HIGH-1 (2026-05-22): default flipped from "-" to "." to<br />  match the empirically-observed LiteLLM v1.85.1 behavior.<br />FIX2.txt HIGH-9 (2026-05-22): sanitizer paired with this field<br />  became a no-op on safe inputs, preventing upgrade-orphan of<br />  pre-v0.1.2 hyphenated MCPServers. | . | Enum: [- .] <br /> |
| `requeueOnRejectedAfter` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v/#duration-v1-meta)_ | RequeueOnRejectedAfter is the retry cadence used by every dependent<br />reconciler (Team, Model, A2AAgent, MCPServer, ModelDiscovery,<br />MCPServerDiscovery) when a reconcile lands on a deterministic<br />upstream error (LiteLLMRejected, SecretNotFound). Without this,<br />controller-runtime's rate-limited queue drops the item after its<br />initial backoff exhausts; only an external mutation or operator<br />restart retries. After an upstream fix lands but operator state is<br />not externally poked, CRs stay Ready=False indefinitely (FIX2.txt<br />HIGH-2, 2026-05-22, observed on v0.1.2 EKS deploy).<br />Reconcilers read this from the Connection snapshot and apply via:<br />  return ctrl.Result\{RequeueAfter: snap.RequeueOnRejectedAfter\}, nil<br />Default 5m. Range [1m, 1h] enforced operator-side by<br />connection.NormalizedRequeueOnRejectedAfter (envtest revealed CEL<br />validation on metav1.Duration interacts poorly with the apiserver<br />default-then-validate ordering — values outside the range are<br />clamped at read time instead). | 5m |  |
| `maxRequestsPerSecond` _integer_ | MaxRequestsPerSecond caps the sustained rate of outbound HTTP<br />requests from the operator's LiteLLM client. Default 5. Set to 0<br />to disable rate limiting (NOT recommended — boot-time thundering<br />herd can push a modestly-stressed LiteLLM proxy into 5xx territory<br />and trigger the operator's own backoff loop). FIX2.txt MEDIUM-10<br />(2026-05-22). | 5 | Maximum: 1000 <br />Minimum: 0 <br /> |
| `maxBurst` _integer_ | MaxBurst is the token-bucket burst paired with MaxRequestsPerSecond.<br />Default 10. Set to 0 to fall back to a burst of MaxRequestsPerSecond<br />(i.e. one bucket-fill at a time). | 10 | Maximum: 1000 <br />Minimum: 0 <br /> |


#### LiteLLMConnectionStatus



LiteLLMConnectionStatus defines the observed state of LiteLLMConnection.

The status surface is intentionally minimal per Claude's Discretion
default in 02-CONTEXT.md: only `observedGeneration` and `conditions`
are surfaced. Diagnostic fields (lastProbeAt, probeCount, echoed
endpoint) are deferred — envtests cover probe outcomes
via the Ready condition itself, no extra fields needed.



_Appears in:_
- [LiteLLMConnection](#litellmconnection)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `observedGeneration` _integer_ | ObservedGeneration is the metadata.generation of the CR the<br />reconciler most recently processed. Surfaced here even though<br />OWN-08 itself lands in Phase 3 — the reconciler<br />populates this so Phase 3's contract is in place from day one. |  |  |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v/#condition-v1-meta) array_ | Conditions carries the standard metav1.Condition list. Two<br />condition types are defined for LiteLLMConnection:<br />Ready (primary connect / auth signal) — reason drawn from the<br />§6.0 reason set:<br />- Synced — probe succeeded; cache is fresh.<br />- Connecting — entry state, no probe outcome yet.<br />- Unreachable — transient probe failure (5xx, network).<br />- BadMasterKey — 401 from the LiteLLM master-key probe.<br />- SecretNotFound — masterKeySecretRef Secret or key missing.<br />LoggingHealthy (secondary — sourced from POST /key/health response<br />body's logging_callbacks.status field):<br />- Healthy — proxy reports logging callbacks healthy.<br />- Unhealthy — proxy reports at least one logging callback unhealthy.<br />- Unknown — probe succeeded but proxy did not report a status.<br />- ProbeError — probe failed before logging health could be read.<br />Phase 3+ dependents read the Ready condition via the cache snapshot<br />(internal/connection.Cache), never via direct CR Get. LoggingHealthy<br />is informational only; not consumed by other reconcilers. |  |  |


#### LiteLLMGuardRail



LiteLLMGuardRail is the Schema for the litellmguardrails API.

One LiteLLMGuardRail CR maps to one LiteLLM guardrail entry created
via POST /guardrails against LiteLLMConnection/default. Two CRs
sharing spec.guardrailName form a load-balancing pool.

Finalizer name: "guardrails.litellm.ackstorm.ai/finalizer".



_Appears in:_
- [LiteLLMGuardRailList](#litellmguardraillist)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `litellm.ackstorm.ai/v1alpha1` | | |
| `kind` _string_ | `LiteLLMGuardRail` | | |
| `kind` _string_ | Kind is a string value representing the REST resource this object represents.<br />Servers may infer this from the endpoint the client submits requests to.<br />Cannot be updated.<br />In CamelCase.<br />More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds |  |  |
| `apiVersion` _string_ | APIVersion defines the versioned schema of this representation of an object.<br />Servers should convert recognized schemas to the latest internal value, and<br />may reject unrecognized values.<br />More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#resources |  |  |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[GuardRailSpec](#guardrailspec)_ |  |  |  |
| `status` _[GuardRailStatus](#guardrailstatus)_ |  |  |  |


#### LiteLLMGuardRailList



LiteLLMGuardRailList contains a list of LiteLLMGuardRail.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `litellm.ackstorm.ai/v1alpha1` | | |
| `kind` _string_ | `LiteLLMGuardRailList` | | |
| `kind` _string_ | Kind is a string value representing the REST resource this object represents.<br />Servers may infer this from the endpoint the client submits requests to.<br />Cannot be updated.<br />In CamelCase.<br />More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds |  |  |
| `apiVersion` _string_ | APIVersion defines the versioned schema of this representation of an object.<br />Servers should convert recognized schemas to the latest internal value, and<br />may reject unrecognized values.<br />More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#resources |  |  |
| `metadata` _[ListMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v/#listmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `items` _[LiteLLMGuardRail](#litellmguardrail) array_ |  |  |  |


#### LiteLLMKey



LiteLLMKey is the Schema for the litellmkeys API.



_Appears in:_
- [LiteLLMKeyList](#litellmkeylist)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `litellm.ackstorm.ai/v1alpha1` | | |
| `kind` _string_ | `LiteLLMKey` | | |
| `kind` _string_ | Kind is a string value representing the REST resource this object represents.<br />Servers may infer this from the endpoint the client submits requests to.<br />Cannot be updated.<br />In CamelCase.<br />More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds |  |  |
| `apiVersion` _string_ | APIVersion defines the versioned schema of this representation of an object.<br />Servers should convert recognized schemas to the latest internal value, and<br />may reject unrecognized values.<br />More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#resources |  |  |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[KeySpec](#keyspec)_ |  |  |  |
| `status` _[KeyStatus](#keystatus)_ |  |  |  |


#### LiteLLMKeyList



LiteLLMKeyList contains a list of LiteLLMKey.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `litellm.ackstorm.ai/v1alpha1` | | |
| `kind` _string_ | `LiteLLMKeyList` | | |
| `kind` _string_ | Kind is a string value representing the REST resource this object represents.<br />Servers may infer this from the endpoint the client submits requests to.<br />Cannot be updated.<br />In CamelCase.<br />More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds |  |  |
| `apiVersion` _string_ | APIVersion defines the versioned schema of this representation of an object.<br />Servers should convert recognized schemas to the latest internal value, and<br />may reject unrecognized values.<br />More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#resources |  |  |
| `metadata` _[ListMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v/#listmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `items` _[LiteLLMKey](#litellmkey) array_ |  |  |  |


#### LiteLLMMCPServer



LiteLLMMCPServer is the Schema for the litellmmcpservers API per spec §6.4 (`_FINALv3`).

MCP-01: a LiteLLMMCPServer CR registers one MCP server entry against LiteLLM
via the admin-immediate path (`POST /v1/mcp/server`). User-authored and
LiteLLMMCPServerDiscovery-generated CRs are reconciled identically — the
reconciler does NOT branch on ownerRef state (AC-MS1).

Finalizer (spec §7.5): `mcpservers.litellm.ackstorm.ai/finalizer` —
issues `DELETE /v1/mcp/server/<server_id>` before the CR is removed
from etcd. The finalizer constant lives in
internal/controller/mcpserver_controller.go (Phase 5 PATTERNS.md L129).



_Appears in:_
- [LiteLLMMCPServerList](#litellmmcpserverlist)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `litellm.ackstorm.ai/v1alpha1` | | |
| `kind` _string_ | `LiteLLMMCPServer` | | |
| `kind` _string_ | Kind is a string value representing the REST resource this object represents.<br />Servers may infer this from the endpoint the client submits requests to.<br />Cannot be updated.<br />In CamelCase.<br />More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds |  |  |
| `apiVersion` _string_ | APIVersion defines the versioned schema of this representation of an object.<br />Servers should convert recognized schemas to the latest internal value, and<br />may reject unrecognized values.<br />More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#resources |  |  |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[MCPServerSpec](#mcpserverspec)_ |  |  |  |
| `status` _[MCPServerStatus](#mcpserverstatus)_ |  |  |  |


#### LiteLLMMCPServerDiscovery



LiteLLMMCPServerDiscovery is the Schema for the litellmmcpserverdiscoveries API — the
second Pipeline B CRD in the operator (after LiteLLMModelDiscovery). It points
the operator at the cluster's ToolHive deployment and reconciles
discovered ToolHive `MCPServer` / `VirtualMCPServer` objects into a
fan-out of Kubernetes LiteLLMMCPServer child CRs in WATCH_NAMESPACE.

Discovery NEVER calls LiteLLM directly; each child reconciles into
LiteLLM via the Phase 5 LiteLLMMCPServer controller (Pipeline A).

The two CR-level XValidation rules above enforce:
- Defensive Type == 'toolhive' (Enum already enforces this; the CEL
rule documents intent and survives any future Enum expansion).
- MSDISC-05: refresh.interval >= 1m floor.

Per Phase 5 D-04 (and MSDISC-04 specifically): MCPServerDiscovery has
NO upstream-credential reference field. ToolHive reads are authorized
via the operator's cluster-scoped ServiceAccount RBAC (Phase 5 D-07,
config/rbac/toolhive_clusterrole.yaml). This is a SCHEMA-LEVEL
prohibition — the field is structurally absent.

The Discovery finalizer is `mcpserverdiscoveries.litellm.ackstorm.ai/
finalizer`. It issues NO LiteLLM call — its only work is waiting for
owned children to drain via blockOwnerDeletion=true cascade, then
removing itself. Each child MCPServer's own finalizer issues
`DELETE /v1/mcp/server/<server_id>` on the LiteLLM side (Phase 5 plan
05-01 mcpserver_controller.go).



_Appears in:_
- [LiteLLMMCPServerDiscoveryList](#litellmmcpserverdiscoverylist)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `litellm.ackstorm.ai/v1alpha1` | | |
| `kind` _string_ | `LiteLLMMCPServerDiscovery` | | |
| `kind` _string_ | Kind is a string value representing the REST resource this object represents.<br />Servers may infer this from the endpoint the client submits requests to.<br />Cannot be updated.<br />In CamelCase.<br />More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds |  |  |
| `apiVersion` _string_ | APIVersion defines the versioned schema of this representation of an object.<br />Servers should convert recognized schemas to the latest internal value, and<br />may reject unrecognized values.<br />More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#resources |  |  |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[MCPServerDiscoverySpec](#mcpserverdiscoveryspec)_ |  |  |  |
| `status` _[MCPServerDiscoveryStatus](#mcpserverdiscoverystatus)_ |  |  |  |


#### LiteLLMMCPServerDiscoveryList



LiteLLMMCPServerDiscoveryList contains a list of LiteLLMMCPServerDiscovery.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `litellm.ackstorm.ai/v1alpha1` | | |
| `kind` _string_ | `LiteLLMMCPServerDiscoveryList` | | |
| `kind` _string_ | Kind is a string value representing the REST resource this object represents.<br />Servers may infer this from the endpoint the client submits requests to.<br />Cannot be updated.<br />In CamelCase.<br />More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds |  |  |
| `apiVersion` _string_ | APIVersion defines the versioned schema of this representation of an object.<br />Servers should convert recognized schemas to the latest internal value, and<br />may reject unrecognized values.<br />More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#resources |  |  |
| `metadata` _[ListMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v/#listmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `items` _[LiteLLMMCPServerDiscovery](#litellmmcpserverdiscovery) array_ |  |  |  |


#### LiteLLMMCPServerList



LiteLLMMCPServerList contains a list of LiteLLMMCPServer.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `litellm.ackstorm.ai/v1alpha1` | | |
| `kind` _string_ | `LiteLLMMCPServerList` | | |
| `kind` _string_ | Kind is a string value representing the REST resource this object represents.<br />Servers may infer this from the endpoint the client submits requests to.<br />Cannot be updated.<br />In CamelCase.<br />More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds |  |  |
| `apiVersion` _string_ | APIVersion defines the versioned schema of this representation of an object.<br />Servers should convert recognized schemas to the latest internal value, and<br />may reject unrecognized values.<br />More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#resources |  |  |
| `metadata` _[ListMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v/#listmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `items` _[LiteLLMMCPServer](#litellmmcpserver) array_ |  |  |  |


#### LiteLLMMCPToolset



LiteLLMMCPToolset is the Schema for the litellmmcptoolsets API.

metadata.name IS the LiteLLM `toolset_name` (unique server-side — a
duplicate create returns 409), which is how the operator adopts a
pre-existing toolset after a restart.

Finalizer: `mcptoolsets.litellm.ackstorm.ai/finalizer` — issues
DELETE /v1/mcp/toolset/<toolset_id> before the CR leaves etcd.



_Appears in:_
- [LiteLLMMCPToolsetList](#litellmmcptoolsetlist)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `litellm.ackstorm.ai/v1alpha1` | | |
| `kind` _string_ | `LiteLLMMCPToolset` | | |
| `kind` _string_ | Kind is a string value representing the REST resource this object represents.<br />Servers may infer this from the endpoint the client submits requests to.<br />Cannot be updated.<br />In CamelCase.<br />More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds |  |  |
| `apiVersion` _string_ | APIVersion defines the versioned schema of this representation of an object.<br />Servers should convert recognized schemas to the latest internal value, and<br />may reject unrecognized values.<br />More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#resources |  |  |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[MCPToolsetSpec](#mcptoolsetspec)_ |  |  |  |
| `status` _[MCPToolsetStatus](#mcptoolsetstatus)_ |  |  |  |


#### LiteLLMMCPToolsetList



LiteLLMMCPToolsetList contains a list of LiteLLMMCPToolset.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `litellm.ackstorm.ai/v1alpha1` | | |
| `kind` _string_ | `LiteLLMMCPToolsetList` | | |
| `kind` _string_ | Kind is a string value representing the REST resource this object represents.<br />Servers may infer this from the endpoint the client submits requests to.<br />Cannot be updated.<br />In CamelCase.<br />More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds |  |  |
| `apiVersion` _string_ | APIVersion defines the versioned schema of this representation of an object.<br />Servers should convert recognized schemas to the latest internal value, and<br />may reject unrecognized values.<br />More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#resources |  |  |
| `metadata` _[ListMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v/#listmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `items` _[LiteLLMMCPToolset](#litellmmcptoolset) array_ |  |  |  |


#### LiteLLMModel



LiteLLMModel is the Schema for the litellmmodels API.

MODEL-01: a LiteLLMModel CR registers one LiteLLM model entry (a litellm_params +
model_info pair) against the LiteLLM instance referenced by
LiteLLMConnection/default. User-authored and Discovery-generated CRs are
treated identically by the reconciler (OWN-04 silent-overwrite on
first-reconcile name collision).

Shape: flat _FINALv3 — no spec.type discriminator, no nested litellm
sub-object. spec.params and spec.info are pass-through bags. spec.secrets[]
provides {{NAME}} substitution (§5.2). See ModelSpec for field details.

LiteLLMModel names are chosen freely by the user (MODEL-01 — not a singleton).
There is NO CEL singleton-by-name rule on this resource. The spec §7.5
finalizer name is "models.litellm.ackstorm.ai/finalizer".



_Appears in:_
- [LiteLLMModelList](#litellmmodellist)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `litellm.ackstorm.ai/v1alpha1` | | |
| `kind` _string_ | `LiteLLMModel` | | |
| `kind` _string_ | Kind is a string value representing the REST resource this object represents.<br />Servers may infer this from the endpoint the client submits requests to.<br />Cannot be updated.<br />In CamelCase.<br />More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds |  |  |
| `apiVersion` _string_ | APIVersion defines the versioned schema of this representation of an object.<br />Servers should convert recognized schemas to the latest internal value, and<br />may reject unrecognized values.<br />More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#resources |  |  |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[ModelSpec](#modelspec)_ |  |  |  |
| `status` _[ModelStatus](#modelstatus)_ |  |  |  |


#### LiteLLMModelAlias



LiteLLMModelAlias is the Schema for the litellmmodelaliases API.

Intra-CR uniqueness of spec.aliases[].name is enforced by Kubernetes via
the +listType=map +listMapKey=name markers on the Aliases field — no CEL
rule needed.

One CR contributes ONE OR MORE entries to LiteLLM
router_settings.model_group_alias via spec.aliases. The operator
aggregates ALL LiteLLMModelAlias CRs cluster-wide:

 1. Sort CRs by (namespace, name) ASC.
 2. For each CR, iterate spec.aliases in declared array order.
 3. Last (CR, entry) per alias name wins.
 4. GET /get/config/callbacks → splice the merged map into the existing
    router_settings.model_group_alias → POST /config/update.

Per-entry winner/loser state is surfaced in status.aliasStatuses[].



_Appears in:_
- [LiteLLMModelAliasList](#litellmmodelaliaslist)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `litellm.ackstorm.ai/v1alpha1` | | |
| `kind` _string_ | `LiteLLMModelAlias` | | |
| `kind` _string_ | Kind is a string value representing the REST resource this object represents.<br />Servers may infer this from the endpoint the client submits requests to.<br />Cannot be updated.<br />In CamelCase.<br />More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds |  |  |
| `apiVersion` _string_ | APIVersion defines the versioned schema of this representation of an object.<br />Servers should convert recognized schemas to the latest internal value, and<br />may reject unrecognized values.<br />More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#resources |  |  |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[LiteLLMModelAliasSpec](#litellmmodelaliasspec)_ |  |  |  |
| `status` _[LiteLLMModelAliasStatus](#litellmmodelaliasstatus)_ |  |  |  |


#### LiteLLMModelAliasList



LiteLLMModelAliasList contains a list of LiteLLMModelAlias.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `litellm.ackstorm.ai/v1alpha1` | | |
| `kind` _string_ | `LiteLLMModelAliasList` | | |
| `kind` _string_ | Kind is a string value representing the REST resource this object represents.<br />Servers may infer this from the endpoint the client submits requests to.<br />Cannot be updated.<br />In CamelCase.<br />More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds |  |  |
| `apiVersion` _string_ | APIVersion defines the versioned schema of this representation of an object.<br />Servers should convert recognized schemas to the latest internal value, and<br />may reject unrecognized values.<br />More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#resources |  |  |
| `metadata` _[ListMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v/#listmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `items` _[LiteLLMModelAlias](#litellmmodelalias) array_ |  |  |  |


#### LiteLLMModelAliasSpec



LiteLLMModelAliasSpec is a collection of model_group_alias entries
contributed by a single CR. The operator aggregates ALL LiteLLMModelAlias
CRs cluster-wide into one merged map and writes it via
POST /config/update, preserving unrelated router_settings keys via
read-merge-write against GET /get/config/callbacks.

MALIAS-01 — declarative declaration of router_settings.model_group_alias.
MALIAS-02 — conflict resolution: sort by (CR namespace, CR name) ASC,

	then iterate spec.aliases in declared array order; last write per
	alias name wins. Losers across CRs surface in
	status.aliasStatuses[].conflictsWith on the loser CR.

MALIAS-03 — deletion of any LiteLLMModelAlias triggers a full

	rebuild-and-rewrite via the finalizer
	`modelaliases.litellm.ackstorm.ai/finalizer`, so no orphan entries
	survive in LiteLLM.



_Appears in:_
- [LiteLLMModelAlias](#litellmmodelalias)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `aliases` _[ModelAliasEntry](#modelaliasentry) array_ | Aliases is the list of (name, value) entries this CR contributes to<br />router_settings.model_group_alias. Intra-CR duplicate names are<br />rejected at admission via CEL (see kubebuilder:validation:XValidation<br />on the parent type) — within one CR, every entry's name must be<br />unique. Cross-CR duplicates are resolved at reconcile time. |  | MaxItems: 128 <br />MinItems: 1 <br />Required: \{\} <br /> |


#### LiteLLMModelAliasStatus



LiteLLMModelAliasStatus is the observed state of a multi-entry alias CR.



_Appears in:_
- [LiteLLMModelAlias](#litellmmodelalias)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `observedGeneration` _integer_ | ObservedGeneration is the metadata.generation last reconciled. |  |  |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v/#condition-v1-meta) array_ | Conditions carries the standard metav1.Condition list. The single<br />type defined for LiteLLMModelAlias is `Ready`, with reasons:<br />  - Synced               — every spec.aliases entry won its slot;<br />                           all AliasStatuses[].Applied == true.<br />  - PartialAliasConflict — at least one spec.aliases entry lost the<br />                           slot to another CR; see AliasStatuses[]<br />                           for per-entry detail.<br />  - LiteLLMUnavailable   — LiteLLMConnection/default not Ready.<br />  - LiteLLMRejected      — LiteLLM returned a non-2xx response on<br />                           GET /get/config/callbacks or<br />                           POST /config/update. |  |  |
| `aliasStatuses` _[AliasEntryStatus](#aliasentrystatus) array_ | AliasStatuses carries one entry per spec.aliases item, in the same<br />order as spec.aliases. Surfaces per-entry winner/loser state so<br />users can diagnose conflicts when one CR contributes many aliases. |  |  |


#### LiteLLMModelDiscovery



LiteLLMModelDiscovery is the Schema for the litellmmodeldiscoveries API — the
first Pipeline B CRD (spec §3.3 / §7.1, _FINALv3 two-pipeline model).
A LiteLLMModelDiscovery CR points the operator at one upstream provider
(a2a, anthropic, bedrock, elevenlabs, gemini, kubeai, openai, or vertex) and reconciles
discovered IDs into a fan-out of Kubernetes LiteLLMModel child CRs in
WATCH_NAMESPACE. Discovery NEVER calls LiteLLM directly; each child
reconciles into LiteLLM via the Phase 3 LiteLLMModel controller.

The CR-level XValidation rules above enforce the per-type
required/forbidden field matrix from spec §6.3 (provider table) plus
the MDISC-05 refresh-interval 1-minute floor. SEC-03 list-uniqueness
for spec.secrets[].as is deferred to the child LiteLLMModel's runtime check
(same Kubernetes 1.31 CEL-library limitation documented in
model_types.go:87-93 — reuse the same runtime check from).

MDISC-22 — required Secret keys per provider are FIXED per spec §6.3:

	anthropic: ANTHROPIC_API_KEY
	bedrock: AWS_ACCESS_KEY_ID, AWS_SECRET_ACCESS_KEY (AWS_SESSION_TOKEN optional)
	elevenlabs: ELEVENLABS_API_KEY
	gemini: GEMINI_API_KEY (or GOOGLE_API_KEY per provider docs)
	openai: OPENAI_API_KEY
	vertex: VERTEX_CREDENTIALS (service-account JSON key)
	kubeai: n/a (no credentialsSecretRef)

The reconciler validates required keys at credential-resolution time
and surfaces SecretNotFound if any required key is missing.

The Discovery finalizer is "modeldiscoveries.litellm.ackstorm.ai/
finalizer" (mirrors Phase 3's models.litellm.ackstorm.ai/finalizer).
It issues NO LiteLLM call — its only work is waiting for owned
children to drain via blockOwnerDeletion=true cascade, then removing
itself. Each child LiteLLMModel's own finalizer issues POST /model/delete on
the LiteLLM side (Phase 3 model_controller.go).



_Appears in:_
- [LiteLLMModelDiscoveryList](#litellmmodeldiscoverylist)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `litellm.ackstorm.ai/v1alpha1` | | |
| `kind` _string_ | `LiteLLMModelDiscovery` | | |
| `kind` _string_ | Kind is a string value representing the REST resource this object represents.<br />Servers may infer this from the endpoint the client submits requests to.<br />Cannot be updated.<br />In CamelCase.<br />More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds |  |  |
| `apiVersion` _string_ | APIVersion defines the versioned schema of this representation of an object.<br />Servers should convert recognized schemas to the latest internal value, and<br />may reject unrecognized values.<br />More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#resources |  |  |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[ModelDiscoverySpec](#modeldiscoveryspec)_ |  |  |  |
| `status` _[ModelDiscoveryStatus](#modeldiscoverystatus)_ |  |  |  |


#### LiteLLMModelDiscoveryList



LiteLLMModelDiscoveryList contains a list of LiteLLMModelDiscovery.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `litellm.ackstorm.ai/v1alpha1` | | |
| `kind` _string_ | `LiteLLMModelDiscoveryList` | | |
| `kind` _string_ | Kind is a string value representing the REST resource this object represents.<br />Servers may infer this from the endpoint the client submits requests to.<br />Cannot be updated.<br />In CamelCase.<br />More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds |  |  |
| `apiVersion` _string_ | APIVersion defines the versioned schema of this representation of an object.<br />Servers should convert recognized schemas to the latest internal value, and<br />may reject unrecognized values.<br />More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#resources |  |  |
| `metadata` _[ListMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v/#listmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `items` _[LiteLLMModelDiscovery](#litellmmodeldiscovery) array_ |  |  |  |


#### LiteLLMModelGroupBudget



LiteLLMModelGroupBudget is the Schema for the litellmmodelgroupbudgets API.



_Appears in:_
- [LiteLLMModelGroupBudgetList](#litellmmodelgroupbudgetlist)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `litellm.ackstorm.ai/v1alpha1` | | |
| `kind` _string_ | `LiteLLMModelGroupBudget` | | |
| `kind` _string_ | Kind is a string value representing the REST resource this object represents.<br />Servers may infer this from the endpoint the client submits requests to.<br />Cannot be updated.<br />In CamelCase.<br />More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds |  |  |
| `apiVersion` _string_ | APIVersion defines the versioned schema of this representation of an object.<br />Servers should convert recognized schemas to the latest internal value, and<br />may reject unrecognized values.<br />More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#resources |  |  |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[ModelGroupBudgetSpec](#modelgroupbudgetspec)_ |  |  |  |
| `status` _[ModelGroupBudgetStatus](#modelgroupbudgetstatus)_ |  |  |  |


#### LiteLLMModelGroupBudgetList



LiteLLMModelGroupBudgetList contains a list of LiteLLMModelGroupBudget.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `litellm.ackstorm.ai/v1alpha1` | | |
| `kind` _string_ | `LiteLLMModelGroupBudgetList` | | |
| `kind` _string_ | Kind is a string value representing the REST resource this object represents.<br />Servers may infer this from the endpoint the client submits requests to.<br />Cannot be updated.<br />In CamelCase.<br />More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds |  |  |
| `apiVersion` _string_ | APIVersion defines the versioned schema of this representation of an object.<br />Servers should convert recognized schemas to the latest internal value, and<br />may reject unrecognized values.<br />More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#resources |  |  |
| `metadata` _[ListMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v/#listmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `items` _[LiteLLMModelGroupBudget](#litellmmodelgroupbudget) array_ |  |  |  |


#### LiteLLMModelList



LiteLLMModelList contains a list of LiteLLMModel.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `litellm.ackstorm.ai/v1alpha1` | | |
| `kind` _string_ | `LiteLLMModelList` | | |
| `kind` _string_ | Kind is a string value representing the REST resource this object represents.<br />Servers may infer this from the endpoint the client submits requests to.<br />Cannot be updated.<br />In CamelCase.<br />More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds |  |  |
| `apiVersion` _string_ | APIVersion defines the versioned schema of this representation of an object.<br />Servers should convert recognized schemas to the latest internal value, and<br />may reject unrecognized values.<br />More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#resources |  |  |
| `metadata` _[ListMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v/#listmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `items` _[LiteLLMModel](#litellmmodel) array_ |  |  |  |


#### LiteLLMTeam



LiteLLMTeam is the Schema for the litellmteams API per spec §6.7 (`_FINALv3`).

TEAM-01.04 acceptance criteria + AC-T1 (projection assertions) + AC-T6
(`Team/default` carve-out behavior — implemented in reconciler,
NOT in this type).

The operator uses the bare `metadata.name` as the LiteLLM `team_alias`
for every Team, including the reserved `default`. There is no
team-name prefix and no overlay metadata. Spec §6.7 explicitly allows
a user-authored `Team/default` override (ownership transition handled by
the reconciler); a CEL singleton-by-name rule would block AC-T2 and is
NOT applied to this resource.

Default-team carve-out:
- If no `Team/default` CR exists, the operator bootstraps the LiteLLM
`team_alias=default` with no budget via a synthetic reconcile on
manager start (after the cached `LiteLLMConnection/default` first
reaches `Ready=True`) and on each 30-min safety re-list (§7.4, §7.6).
- If a `Team/default` CR exists, the operator reconciles it normally
(ownership transition: re-uses the LiteLLM team, does NOT recreate).
- Deletion of `Team/default` is suppressed: the operator re-applies
the implicit empty spec to the LiteLLM team `default`, then removes
the finalizer. `POST /team/delete` is NEVER called for the alias
`default`.

Finalizer (spec §7.5): `teams.litellm.ackstorm.ai/finalizer` — issues
`POST /team/delete` with body `{"team_ids": [<lastRendered.teamID>]}`
before the CR is removed from etcd. The default-team
carve-out short-circuits the LiteLLM call.



_Appears in:_
- [LiteLLMTeamList](#litellmteamlist)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `litellm.ackstorm.ai/v1alpha1` | | |
| `kind` _string_ | `LiteLLMTeam` | | |
| `kind` _string_ | Kind is a string value representing the REST resource this object represents.<br />Servers may infer this from the endpoint the client submits requests to.<br />Cannot be updated.<br />In CamelCase.<br />More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds |  |  |
| `apiVersion` _string_ | APIVersion defines the versioned schema of this representation of an object.<br />Servers should convert recognized schemas to the latest internal value, and<br />may reject unrecognized values.<br />More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#resources |  |  |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[TeamSpec](#teamspec)_ |  |  |  |
| `status` _[TeamStatus](#teamstatus)_ |  |  |  |


#### LiteLLMTeamList



LiteLLMTeamList contains a list of LiteLLMTeam.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `litellm.ackstorm.ai/v1alpha1` | | |
| `kind` _string_ | `LiteLLMTeamList` | | |
| `kind` _string_ | Kind is a string value representing the REST resource this object represents.<br />Servers may infer this from the endpoint the client submits requests to.<br />Cannot be updated.<br />In CamelCase.<br />More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds |  |  |
| `apiVersion` _string_ | APIVersion defines the versioned schema of this representation of an object.<br />Servers should convert recognized schemas to the latest internal value, and<br />may reject unrecognized values.<br />More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#resources |  |  |
| `metadata` _[ListMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v/#listmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `items` _[LiteLLMTeam](#litellmteam) array_ |  |  |  |


#### MCPServerDiscoveryFilters



MCPServerDiscoveryFilters carries the RE2 include/exclude pattern lists
applied to the generated child name `<spec.prefix>-<source-name>`
(v0.3.0 breaking change; pre-v0.3.0 used a dotted three-part name).
The filter target is the prefixed child name, NOT the bare ToolHive
object name — the most common source of user confusion at runtime.

RE2 compile validity is a RUNTIME concern (CEL has no regex-compile
primitive). codes the compile + classification — invalid
patterns surface as Ready=False, reason=InvalidConfig with a message
naming the offending pattern.



_Appears in:_
- [MCPServerDiscoverySpec](#mcpserverdiscoveryspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `include` _string array_ | Include narrows the candidate set: a candidate `<spec.prefix>-<source-name>`<br />is admitted only if it matches at least one pattern in Include. Empty<br />(or absent) Include means "admit all". If Include is non-empty<br />and matches ZERO candidates, the reconcile surfaces Ready=False,<br />reason=UpstreamInvalid (operator-intent vs upstream-reality drift). |  |  |
| `exclude` _string array_ | Exclude removes candidates from the post-Include set: a candidate<br />is filtered out if it matches any pattern in Exclude. Empty (or<br />absent) Exclude means "exclude nothing". Exclude is forward-looking<br />defense — zero matches is fine (lenient semantics per spec §6.5). |  |  |


#### MCPServerDiscoveryRefresh



MCPServerDiscoveryRefresh controls the periodic refresh cadence. The
reconciler returns ctrl.Result{RequeueAfter: Interval} on every
successful refresh. The 1-minute floor is enforced at the resource
root via a +kubebuilder:validation:XValidation CEL rule (MSDISC-05):
duration(self.spec.refresh.interval) >= duration('1m').



_Appears in:_
- [MCPServerDiscoverySpec](#mcpserverdiscoveryspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `interval` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v/#duration-v1-meta)_ | Interval is the cadence between two successive ToolHive-list<br />reconciles. metav1.Duration accepts kubectl-friendly strings like<br />"5m", "1h", "30m". CEL floor of 1m is enforced at admission. |  | Required: \{\} <br /> |


#### MCPServerDiscoverySpec



MCPServerDiscoverySpec defines the desired state of MCPServerDiscovery —
the flat `_FINALv3` shape (spec §6.5). One MCPServerDiscovery CR points
the operator at the cluster's ToolHive deployment (the only allowed
`spec.type` value in v1alpha1) and generates a fan-out of Kubernetes
MCPServer child CRs (Pipeline B per spec §3.3).

Discovery NEVER calls LiteLLM directly; each generated child reconciles
into LiteLLM via the Phase 5 MCPServer controller (Pipeline A). This
mirrors the Phase 4 ModelDiscovery → Model relationship.

MSDISC-01 narrows spec.type to {toolhive} via the Enum marker. MSDISC-04
(no upstream-credential reference field — schema-level prohibition) is
structurally enforced by the *absence* of any such field. MSDISC-05
(refresh.interval 1m floor) is enforced via CEL XValidation on the
resource root. MSDISC-14 (toolhive sub-block presence + minItems=1 on
namespaces) is enforced at the schema level.



_Appears in:_
- [LiteLLMMCPServerDiscovery](#litellmmcpserverdiscovery)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `prefix` _string_ | Prefix is the lowercase DNS-1123 label prepended to every<br />generated child MCPServer's metadata.name (final K8s shape:<br />`<prefix>-<source-name>`; final LiteLLM wire shape:<br />`<prefix>.<source-name>` — see internal/litellm/sanitize.go).<br />Mirrors LiteLLMModelDiscovery.spec.prefix exactly for<br />cross-discovery-kind symmetry.<br />FIX4.txt H-2 (v0.3.0 breaking change): pre-v0.3.0 children were<br />named `<discovery-name>.<source-namespace>.<source-name>` (three<br />dotted components). v0.3.0 drops the source-namespace component<br />entirely; cross-discovery name disambiguation is the user's job<br />via this `prefix` field. The operator no longer auto-disambiguates<br />— name collisions inside a single discovery surface as a<br />`NameCollision=True` status condition and the second occurrence<br />is dropped (loud-fail, not silent-merge).<br />MaxLength=30 caps the prefix, but the final child name is<br />`<prefix>-<source-name>` and the source name can itself be up to 63<br />chars, so the combined name can still exceed the 63-char DNS-1123 label<br />budget. The reconciler enforces the 63-char limit at child-name<br />construction (M-B7): over-budget candidates are skipped with<br />reason=InvalidDiscoveredName rather than failing K8s admission. |  | MaxLength: 30 <br />MinLength: 1 <br />Pattern: `^[a-z0-9]([-a-z0-9]*[a-z0-9])?$` <br />Required: \{\} <br /> |
| `type` _string_ | Type discriminates the upstream Discovery source. In v1alpha1 the<br />ONLY allowed value is `toolhive`. The Enum marker below admits<br />nothing else; future Discovery sources (e.g. an A2A-side directory,<br />a Kubernetes-API-server-side scan) would expand this Enum without<br />breaking the existing schema (additive Enum values are non-breaking).<br />MSDISC-01 enforces this at admission. |  | Enum: [toolhive] <br />Required: \{\} <br /> |
| `toolhive` _[MCPServerDiscoveryToolhive](#mcpserverdiscoverytoolhive)_ | Toolhive carries the toolhive-specific configuration sub-block.<br />Required because in v1alpha1 `spec.type` is always `toolhive`; a<br />future discriminator-aware schema (when other Discovery sources<br />land) will gate this with a CEL XValidation rule similar to<br />ModelDiscovery's per-provider matrix. |  | Required: \{\} <br /> |
| `params` _[RawExtension](https://kubernetes.io/docs/reference/generated/kubernetes-api/v/#rawextension-runtime-pkg)_ | Params is a pass-through bag of fields PROPAGATED VERBATIM into<br />every generated child MCPServer's spec.params (AC-SEC4-PROPAGATE).<br />Discovery does NOT perform substitution itself; the Phase 5 MCPServer<br />reconciler substitutes them on the child's own reconcile (§5.2).<br />Any JSON object is accepted (x-kubernetes-preserve-unknown-fields:<br />true). String-typed leaves may carry \{\{NAME\}\} placeholders matched<br />against spec.secrets[] on the child's reconcile. |  |  |
| `secrets` _[SecretSubstitution](#secretsubstitution) array_ | Secrets is the substitution map PROPAGATED verbatim into every<br />generated child MCPServer's spec.secrets[] (AC-SEC4-PROPAGATE).<br />Discovery does NOT perform substitution itself — the propagated<br />entries ride along and the Phase 5 MCPServer reconciler substitutes<br />them on the child's own reconcile.<br />MSDisc has NO field for upstream-source credentials — ToolHive<br />reads are authorized via the operator's cluster-scoped<br />ServiceAccount RBAC (config/rbac/toolhive_clusterrole.yaml) per<br />Phase 5 D-07. MSDISC-04 makes the schema-level prohibition<br />load-bearing — credentials for the upstream source and credentials<br />for inference MUST be expressed via DIFFERENT mechanisms (cluster<br />RBAC vs spec.secrets[]). |  |  |
| `filters` _[MCPServerDiscoveryFilters](#mcpserverdiscoveryfilters)_ | Filters narrows the post-derivation candidate set via RE2<br />include/exclude patterns matched against the generated child name<br />`<spec.prefix>-<source-name>` (v0.3.0 breaking change; pre-v0.3.0<br />used a dotted three-part name). Empty (absent) Filters means<br />"no filtering" (every discovered ToolHive object becomes a<br />candidate).<br />Per spec §6.5: include FIRST (strict — empty match-set surfaces<br />as Ready=False, reason=UpstreamInvalid), then exclude (lenient —<br />empty match-set is fine). The reconciler in enforces<br />the order; this CRD type only carries the patterns. |  |  |
| `refresh` _[MCPServerDiscoveryRefresh](#mcpserverdiscoveryrefresh)_ | Refresh controls the periodic ToolHive-list cadence. The<br />reconciler returns ctrl.Result\{RequeueAfter: spec.refresh.interval\}<br />on success (Phase 4 D-08 inherited). The CEL floor of 1 minute<br />(MSDISC-05) is enforced at the resource root via the |  | Required: \{\} <br /> |


#### MCPServerDiscoveryStatus



MCPServerDiscoveryStatus defines the observed state of MCPServerDiscovery —
the `_FINALv3` Pipeline B status surface. Mirrors ModelDiscoveryStatus
with MCP-side renames (MCPServerSkippedCandidate / MCPServerFailedCandidate)
to avoid Go name collision with the Phase 4 ModelDiscovery types in the
same package.

Spec §6.5 invariant:

	discoveredCount == generatedCount

(Filtered-out names are NOT counted in discoveredCount.)

Two condition types are written on every reconcile (each idempotent
via apimeta.SetStatusCondition):

	Ready — top-level readiness with reasons:
	 {Synced, SourceUnreachable, SecretNotFound,
	 InvalidConfig, UpstreamInvalid}
	 NOTE: LiteLLMUnavailable / LiteLLMRejected are
	 NOT Discovery-level reasons (Discovery never
	 calls LiteLLM — MSDISC-16). Those reasons surface
	 on the child MCPServer's status.

	SourceReachable — ToolHive-list reachability with reasons:
	 {Ok, Unreachable}
	 Used as the gate for vanish-detection (Phase 4
	 D-09 inherited): diff-and-delete is skipped when
	 this is False.



_Appears in:_
- [LiteLLMMCPServerDiscovery](#litellmmcpserverdiscovery)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `observedGeneration` _integer_ | ObservedGeneration is the metadata.generation of the<br />MCPServerDiscovery the reconciler most recently processed<br />successfully (OWN-08 carry-forward). |  |  |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v/#condition-v1-meta) array_ | Conditions carries the metav1.Condition list. Two condition types<br />are populated on every reconcile:<br />Ready — reasons: Synced, SourceUnreachable,<br />SecretNotFound, InvalidConfig, UpstreamInvalid.<br />LiteLLMUnavailable / LiteLLMRejected are NOT<br />valid here (MSDISC-16).<br />SourceReachable — reasons: Ok, Unreachable.<br />The atomic-refresh-snapshot vanish guard<br />(Phase 4 D-09 inherited) gates diff-and-delete<br />on SourceReachable=True. |  |  |
| `discoveredCount` _integer_ | DiscoveredCount is the size of the post-filter candidate set on<br />the most recent successful refresh (filtered-out IDs are NOT<br />counted). Maintains the invariant noted on<br />MCPServerDiscoveryStatus's godoc above.<br />Always serialized (value type, defaults to 0). The +optional marker<br />only relaxes CRD required-field validation; it is never absent. | 0 |  |
| `generatedCount` _integer_ | GeneratedCount is len(GeneratedChildren) — the number of child<br />MCPServer CRs the Discovery currently owns (SSA-applied with<br />ownerReferences[controller=true, blockOwnerDeletion=true] +<br />labels[litellm.ackstorm.ai/generated-by=<this>]).<br />Always serialized (value type, defaults to 0). The +optional marker<br />only relaxes CRD required-field validation; it is never absent. | 0 |  |
| `generatedChildren` _string array_ | GeneratedChildren lists the metadata.name of every owned child<br />MCPServer CR (sorted for deterministic kubectl get -o yaml<br />output). On the next reconcile, the reconciler uses a label-<br />selector (litellm.ackstorm.ai/generated-by=<this>) for ACTUAL<br />ownership enumeration; this list is a status echo for human<br />inspection, not the source of truth. |  |  |
| `skippedCandidates` _[MCPServerSkippedCandidate](#mcpserverskippedcandidate) array_ | SkippedCandidates records candidates that were NOT generated as<br />child MCPServers because of K8s-native conflict resolution OR<br />because of a Discovery-side validation skip. Each entry names<br />the candidate and the reason.<br />Reason enum per spec §6.5 + Phase 5 D-10 (exhaustive):<br />ExplicitMCPServerExists — a child with the same name already<br />exists and its controller ownerRef<br />does NOT point at this Discovery.<br />Conflict — a child with the same name exists and<br />is owned by a DIFFERENT Discovery.<br />OwnedBy names the winner. Renamed from<br />`DuplicateDiscovery` for cross-kind<br />consistency (ADR-0001).<br />EndpointUnknown — the ToolHive object has empty/absent<br />status.url (MSDISC-12).<br />InvalidTransport — the ToolHive object's status.transport<br />value is not in the normalization map<br />(`streamable-http → http`, `sse → sse`,<br />absent → `http`). Anything else<br />(e.g. `stdio`, `unknown`, custom) is<br />skipped. Added per Phase 5 D-10. |  |  |
| `failedCandidates` _[MCPServerFailedCandidate](#mcpserverfailedcandidate) array_ | FailedCandidates records candidates whose SSA write to the K8s<br />apiserver failed for a reason other than name collision. Each<br />entry names the candidate and the reason.<br />Reason enum (single-valued under `_FINALv3`):<br />ChildCRWriteFailed — the K8s apiserver rejected the SSA patch<br />(server timeout, rate-limit, service<br />unavailable, SSA field conflict, etc.). |  |  |
| `lastRefreshAt` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v/#time-v1-meta)_ | LastRefreshAt is the timestamp of the most recent SUCCESSFUL<br />ToolHive-list reconcile (NOT every reconcile attempt — transient<br />failures do not update this field). Mirrors Phase 4<br />ModelDiscoveryStatus.LastRefreshAt semantics. |  |  |


#### MCPServerDiscoveryToolhive



MCPServerDiscoveryToolhive carries the toolhive-source-specific
configuration. Per Phase 5 D-06: the ToolHive API group is
`toolhive.stacklok.dev/v1beta1` (NOT the autoconfig-divergent
v1alpha1); the informer is cluster-scoped per kind (D-07);
`Namespaces[]` is an in-memory filter on event handlers — no
informer reconfig on live namespace-list change.



_Appears in:_
- [MCPServerDiscoverySpec](#mcpserverdiscoveryspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `namespaces` _string array_ | Namespaces enumerates the Kubernetes namespaces from which<br />ToolHive `MCPServer` / `VirtualMCPServer` / `MCPRemoteProxy`<br />objects should be considered for discovery. ToolHive objects in<br />OTHER namespaces are silently ignored.<br />MUST contain at least one entry (MinItems=1). Each entry MUST be<br />a non-empty DNS-1123-friendly string (MinLength=1); CRD-layer<br />validation does NOT enforce DNS-1123 format because the cluster's<br />own namespace creation already enforces that contract. |  | MinItems: 1 <br />Required: \{\} <br /> |
| `kinds` _string array_ | Kinds enumerates the ToolHive resource kinds to watch. Defaults<br />to all three of `MCPServer`, `VirtualMCPServer` and<br />`MCPRemoteProxy` (spec §6.5, extended with MCPRemoteProxy). A user<br />who wants Discovery limited to one kind (e.g. only `MCPServer`)<br />specifies a singleton list.<br />Empty list is REJECTED at admission via the Enum constraint on<br />each item — but the default ensures the omitted-field case is<br />"watch all", not "watch nothing". | [MCPServer VirtualMCPServer MCPRemoteProxy] | items:Enum: [MCPServer VirtualMCPServer MCPRemoteProxy] <br /> |


#### MCPServerFailedCandidate



MCPServerFailedCandidate records a candidate whose K8s apiserver write
(SSA patch) failed for a non-collision reason. Single-valued enum per
`_FINALv3`: Discovery never calls LiteLLM, so LiteLLM-side reasons are
NOT valid here.

The MCPServer- prefix on the Go type avoids a name collision with the
Phase 4 ModelDiscovery `FailedCandidate` type in the same package.



_Appears in:_
- [MCPServerDiscoveryStatus](#mcpserverdiscoverystatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Name is the candidate child name `<spec.prefix>-<source-name>`<br />that would have become the child MCPServer's metadata.name<br />(v0.3.0 breaking change; pre-v0.3.0 used a dotted three-part name). |  | MinLength: 1 <br />Required: \{\} <br /> |
| `reason` _string_ | Reason classifies the failure. Single-valued enum: only<br />ChildCRWriteFailed is valid; LiteLLM-side reasons surface on<br />the child MCPServer's status instead. |  | Enum: [ChildCRWriteFailed] <br />Required: \{\} <br /> |
| `message` _string_ | Message is a free-form diagnostic. |  |  |


#### MCPServerLastRenderedStatus



MCPServerLastRenderedStatus records the post-substitution rendered MCPServer
state last successfully applied to LiteLLM (Phase 5 D-03).

Per Phase 5 D-02, `ServerID` is pinned across reconciles — the reconciler
resolves the LiteLLM-assigned server_id once (via `GET /v1/mcp/server` +
in-memory name filter on first reconcile) then reads from status
thereafter. Diverges from spec §6.4 (silent on persistence); documented
in spec/DEFECTS-1.82.6.md row `DEF-§6.4/§6.6-ID-PERSIST`.

Per Phase 5 D-01, the Probe 10c verdict on LiteLLM 1.83.10-stable is ✓
(PUT /v1/mcp/server IS wholesale-replace) — no delete-and-recreate path
is committed in the MCPServer reconciler (see 05-CONTEXT.md D-01 "If
positive" branch).



_Appears in:_
- [MCPServerStatus](#mcpserverstatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `hash` _string_ | Hash is the SHA-256 hex of the RFC 8785–canonicalized merged<br />post-substitution body (spec.params merged with structural<br />overlays \{server_name, url, transport\}). `server_name` in this<br />overlay is the LiteLLM-side sanitized name per MCP-05 (the<br />`litellm.SanitizeMCPServerName` rewrite of metadata.name driven by<br />the parent Connection's spec.mcpToolPrefixSeparator). An empty<br />hash indicates the MCPServer has not yet been successfully<br />reconciled. |  |  |
| `serverID` _string_ | ServerID is the LiteLLM-assigned UUID (server_id) for this MCP<br />server entry. Pinned per Phase 5 D-02 so the reconciler can call<br />`DELETE /v1/mcp/server/<server_id>` directly on the finalizer<br />path without re-resolving by name. On first reconcile, resolved<br />via `GET /v1/mcp/server` + in-memory filter on the LiteLLM-side<br />sanitized name (MCP-05; the rewrite of metadata.name driven by<br />the parent Connection's spec.mcpToolPrefixSeparator).<br />Diverges from spec §6.4: documented in<br />spec/DEFECTS-1.82.6.md row `DEF-§6.4/§6.6-ID-PERSIST`. |  |  |
| `at` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v/#time-v1-meta)_ | At is the timestamp of the last SUCCESSFUL render (NOT every<br />reconcile attempt — transient failures do not update this field). |  |  |


#### MCPServerSkippedCandidate



MCPServerSkippedCandidate records a candidate that was NOT generated
as a child MCPServer due to K8s-native conflict resolution or a
Discovery-side validation skip. The Reason enum is exhaustive per spec
§6.5 + Phase 5 D-10 (which added the `InvalidTransport` value).

The MCPServer- prefix on the Go type avoids a name collision with the
Phase 4 ModelDiscovery `SkippedCandidate` type in the same package.



_Appears in:_
- [MCPServerDiscoveryStatus](#mcpserverdiscoverystatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Name is the candidate child name `<spec.prefix>-<source-name>`<br />that would have become the child MCPServer's metadata.name<br />(v0.3.0 breaking change; pre-v0.3.0 used a dotted three-part name). |  | MinLength: 1 <br />Required: \{\} <br /> |
| `reason` _string_ | Reason classifies the skip. Exhaustive enum per spec §6.5 +<br />Phase 5 D-10:<br />ExplicitMCPServerExists — name collides with a user-authored<br />MCPServer (no controller ownerRef<br />back at this Discovery).<br />Conflict — name collides with a child owned by<br />a different MCPServerDiscovery.<br />OwnedBy names the winning Discovery<br />(<Kind>/<Name>/<UID>). Renamed from<br />`DuplicateDiscovery` for cross-kind<br />consistency (ADR-0001).<br />EndpointUnknown — ToolHive object's status.url is empty<br />or absent (MSDISC-12).<br />InvalidTransport — ToolHive object's status.transport<br />value is not in the normalization<br />map; the candidate is dropped to<br />avoid emitting an MCPServer with a<br />transport that fails CEL admission<br />on the child CR (CRD enum is<br />\{http, sse\}; ToolHive may emit<br />`streamable-http`, `sse`, `stdio`,<br />custom strings).<br />NameCollision — two upstream ToolHive objects from<br />different namespaces produced the same<br />`<spec.prefix>-<source-name>` child name<br />within a single discovery. Alpha-last-wins<br />(ADR-0001) — the entry with the alpha-LAST<br />`(sourceNamespace, sourceName)` ASC key<br />survives; earlier occurrences are skipped.<br />Rename one upstream or split the discovery<br />into prefix-distinct ones to resolve. |  | Enum: [ExplicitMCPServerExists Conflict EndpointUnknown InvalidTransport NameCollision] <br />Required: \{\} <br /> |
| `ownedBy` _string_ | OwnedBy is the <namespace>/<name> of the MCPServerDiscovery<br />winning a Conflict collision — or the explicit MCPServer owner<br />for ExplicitMCPServerExists. Empty for EndpointUnknown and<br />InvalidTransport (no collision — the candidate's own data was<br />rejected). |  |  |
| `message` _string_ | Message is a free-form diagnostic. Per §9.1, MUST NOT contain<br />secret material (the operator only handles ToolHive metadata<br />fields, not secret payloads, so this is structurally easy to<br />satisfy). |  |  |


#### MCPServerSpec



MCPServerSpec defines the desired state of MCPServer per spec §6.4
(`_FINALv3` flat shape).

MCP-01: a user can declare an MCPServer CR registering one MCP server
entry against the LiteLLM instance referenced by LiteLLMConnection/default.
`spec.endpoint` (required) and `spec.transport ∈ {http, sse}` (CEL enum)
are the modeled typed fields; `spec.params` is a JSON pass-through bag
forwarded verbatim to LiteLLM's `NewMCPServerRequest`/`UpdateMCPServerRequest`
body. The operator NEVER adds operator-side defaults to the bag and never
branches its LiteLLM-write path on `metadata.ownerReferences[].kind ==
MCPServerDiscovery` — user-authored and Discovery-generated MCPServers
reconcile identically (MCP-01 / AC-MS1).

MCP-02: `spec.params` accepts arbitrary nested JSON
(x-kubernetes-preserve-unknown-fields: true). String-typed leaves may
contain `{{NAME}}` placeholders resolved from `spec.secrets[]` (§5.2,
Phase 3 D-05); non-string leaves pass through unchanged.

MCP-03: `spec.transport` is admission-validated against the enum
`{http, sse}` (spec §6.4). `stdio` and any other value are rejected at
admission — the MCPServer reconciler ships the value verbatim to LiteLLM
and does NOT translate (translation belongs to MCPServerDiscovery per
Phase 5 D-10 — `streamable-http → http`).

MCP-04: the operator updates via `PUT /v1/mcp/server` (wholesale-replace,
empirically validated by Probe 10c on 1.83.10-stable per Phase 5 plan
05-00) and deletes via `DELETE /v1/mcp/server/<id>`.

MCP-05: LiteLLM rejects its `MCP_TOOL_PREFIX_SEPARATOR` env value inside
`server_name` at `POST /v1/mcp/server` time (HTTP 400 "Server name
cannot contain '<sep>'."). The MCPServer reconciler sanitizes the
LiteLLM-side `server_name` and `alias` per the parent
LiteLLMConnection's `spec.mcpToolPrefixSeparator` (default `.`), swapping
the configured separator for the opposite valid character (`-` ↔ `.`)
via `litellm.SanitizeMCPServerName`. The K8s-side `metadata.name` is
left untouched — the MCPServerDiscovery child name
(`<spec.prefix>-<source-name>`, post-v0.3.0) survives unchanged, and the
divergence between K8s identity and LiteLLM identity is confined to
the wire boundary (FIX.txt HIGH-1, 2026-05-22). The canonical hash
input and the finalizer name-resolve fallback both use the sanitized
form so drift detection stays consistent with what LiteLLM stores.



_Appears in:_
- [LiteLLMMCPServer](#litellmmcpserver)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `endpoint` _string_ | Endpoint is the MCP server URL forwarded verbatim as the `url`<br />field of LiteLLM's `NewMCPServerRequest`/`UpdateMCPServerRequest`.<br />Required + non-empty per spec §6.4. The reconciler does NOT<br />validate scheme/host structure beyond MinLength=1; users are<br />responsible for supplying a well-formed URL their MCP runtime<br />accepts. |  | MinLength: 1 <br />Required: \{\} <br /> |
| `transport` _string_ | Transport is the wire transport vocabulary the MCP server speaks.<br />Admitted values: `http` and `sse` (spec §6.4). `stdio` and any<br />other value are rejected at admission by the CEL enum below.<br />The MCPServer reconciler ships this value verbatim to LiteLLM —<br />no operator-side translation. Discovery-side normalization<br />(`streamable-http → http`) is implemented in the MCPServerDiscovery<br />controller per Phase 5 D-10; explicit MCPServer CRs already arrive<br />post-normalization (the user types `http` or `sse` directly). |  | Enum: [http sse] <br />Required: \{\} <br /> |
| `params` _[RawExtension](https://kubernetes.io/docs/reference/generated/kubernetes-api/v/#rawextension-runtime-pkg)_ | Params is a pass-through bag of fields forwarded verbatim to<br />LiteLLM's `NewMCPServerRequest` / `UpdateMCPServerRequest` body.<br />Any JSON object is accepted (x-kubernetes-preserve-unknown-fields:<br />true). String-typed leaf values may contain `\{\{NAME\}\}` placeholders<br />resolved from `spec.secrets[]` before the body reaches LiteLLM<br />(§5.2, Phase 3 D-05). Non-string leaves are forwarded unchanged<br />(Phase 3 SEC-02 contract carry-forward).<br />The operator NEVER adds, defaults, or removes keys inside this<br />bag — the user's declared keyset IS the desired state. Per spec<br />§6.4, "anything outside the modeled set belongs inside `mcp_info`"<br />is the USER's contract, not the operator's: the operator does NOT<br />auto-route unknown top-level keys into `mcp_info`.<br />On each reconcile, the rendered post-substitution body is hashed<br />(SHA-256) and compared against `status.lastRendered.hash` to<br />detect drift (Phase 3 D-01).<br />Reserved structural keys (`server_id`, `server_name`, `alias`,<br />`url`, `transport`, `spec_path`) are silently ignored at extraction<br />time — the operator stamps them from the CR's own fields. The key<br />`access_groups` is accepted as an alias for `mcp_access_groups`<br />(when both are present, `mcp_access_groups` wins). The alias eases<br />migration from the LiteLLM `config.yaml` format. |  |  |
| `secrets` _[SecretSubstitution](#secretsubstitution) array_ | Secrets is the substitution map for resolving `\{\{NAME\}\}`<br />placeholders in `spec.params` string-typed leaves (§5.2, Phase 3<br />D-05). Each entry maps an uppercase NAME (the `as` field) to a<br />Kubernetes Secret key (`secretRef`). Placeholders in the bag are<br />replaced with the resolved plaintext value before the body is<br />forwarded to LiteLLM. Secret material NEVER appears in logs,<br />Events, or `status.conditions[].message` (§9.1, AC-S1).<br />SEC-03 uniqueness of `spec.secrets[].as` values is enforced as a<br />runtime check in the MCPServer reconciler (same pattern as Model<br />— CEL list-uniqueness was deferred to v1beta1). |  |  |
| `deletionPolicy` _string_ | DeletionPolicy controls finalizer behavior when the LiteLLM-side<br />DELETE cannot be confirmed (LiteLLM unavailable, 401, transient<br />error already retried). Defaults to "Orphan" to preserve REL-06<br />anti-storm: the CR is freed even if the LiteLLM entry may linger.<br />"Delete" blocks finalizer removal until the LiteLLM-side ack<br />succeeds, suitable for GitOps users who must not see "synced"<br />while a backend resource still exists.<br />Annotation override (`litellm.ackstorm.ai/deletion-policy-override`)<br />takes precedence over this field for runtime break-glass without a<br />spec mutation. | Orphan | Enum: [Orphan Delete] <br /> |


#### MCPServerStatus



MCPServerStatus defines the observed state of MCPServer per spec §6.4 +
Phase 5 D-03 (nested `lastRendered` substruct).



_Appears in:_
- [LiteLLMMCPServer](#litellmmcpserver)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `observedGeneration` _integer_ | ObservedGeneration is the metadata.generation of the MCPServer CR<br />the reconciler most recently processed successfully. Consumers can<br />compare this against metadata.generation to detect whether the<br />current spec has been reconciled yet (Phase 3 OWN-08 carry-forward). |  |  |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v/#condition-v1-meta) array_ | Conditions carries the standard metav1.Condition list. The single<br />type defined for MCPServer is `Ready`, with reason values from §6.0:<br />- Synced — rendered body matches LiteLLM; no drift.<br />- LiteLLMUnavailable — LiteLLMConnection/default not Ready<br />(D-08 echo-reason from connection cache).<br />- LiteLLMRejected — LiteLLM returned a 4xx (non-401) on mutation.<br />- SecretNotFound — a spec.secrets[].secretRef is missing OR<br />a `\{\{NAME\}\}` placeholder has no matching<br />spec.secrets[].as entry.<br />- InvalidConfig — spec.params not valid JSON, or duplicate<br />spec.secrets[].as values. |  |  |
| `lastRendered` _[MCPServerLastRenderedStatus](#mcpserverlastrenderedstatus)_ | LastRendered is the operator-side drift source of truth per Phase 3<br />D-01 / D-07 (extended for MCPServer per Phase 5 D-03). It records<br />the post-substitution rendered state that was last successfully<br />applied to LiteLLM. The reconciler compares the current desired<br />state hash against `lastRendered.hash` to detect drift without<br />querying the LiteLLM API on every reconcile. |  |  |


#### MCPToolsetLastRenderedStatus



MCPToolsetLastRenderedStatus records the rendered state last applied.

ToolsetID is server-minted: LiteLLM 1.93.0 IGNORES a caller-supplied
toolset_id and mints a UUID (verified). Same posture as A2A agent_id, and
unlike team_id / MCP server_id which the operator pins to metadata.name.
Adoption of a pre-existing toolset therefore goes through the unique
`toolset_name`, which is metadata.name.



_Appears in:_
- [MCPToolsetStatus](#mcptoolsetstatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `hash` _string_ | Hash is the SHA-256 hex of the RFC 8785–canonicalized rendered body. |  |  |
| `toolsetID` _string_ | ToolsetID is the LiteLLM-assigned UUID, read from the POST response or<br />re-resolved by name via GET /v1/mcp/toolset. |  |  |
| `at` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v/#time-v1-meta)_ | At is the timestamp of the last SUCCESSFUL render. |  |  |


#### MCPToolsetServerTools



MCPToolsetServerTools is one server's contribution to a toolset: the MCP
server it draws from, and the explicit tool names taken from it.

NO GLOBS, BY DESIGN. Expanding a pattern would require the operator to
enumerate the server's tools via GET /v1/mcp/tools, which needs the MCP
server to be live, reachable, and readable by the operator's key — often
false in the target deployments. Tool names are declared explicitly.



_Appears in:_
- [MCPToolsetSpec](#mcptoolsetspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `server` _string_ | Server is the MCP server this toolset draws tools from. Give the NAME<br />of a LiteLLMMCPServer CR in this namespace; the operator reads that<br />CR's status.lastRendered.serverID and sends the resolved id to LiteLLM.<br />BEST-EFFORT, NEVER-FAILING resolution: if no such CR exists (an<br />adopted/out-of-band server, or a plain typo) the string is forwarded to<br />LiteLLM VERBATIM — which is exactly right when the user supplies a raw<br />server_id UUID. The operator performs NO validation and NEVER parks the<br />CR on an unresolvable server. LiteLLM itself accepts a nonexistent<br />server_id with 201 and simply grants nothing (verified on 1.93.0), so<br />the failure mode is an inert toolset, not an error.<br />The value is forwarded WITHOUT sanitization. Do NOT apply<br />SanitizeMCPServerName here: with MCP_TOOL_PREFIX_SEPARATOR="-" it maps<br />`-` to `.` and would mangle a UUID. |  | MinLength: 1 <br />Required: \{\} <br /> |
| `tools` _string array_ | Tools is the explicit list of tool names taken from Server. Each entry<br />becomes one \{server_id, tool_name\} pair in the LiteLLM body.<br />LiteLLM does not validate that a tool exists — a bogus name is accepted<br />and contributes nothing. An empty list contributes no pairs.<br />Tool names may be bare or server-prefixed<br />(`<server><MCP_TOOL_PREFIX_SEPARATOR><tool>`); LiteLLM strips a KNOWN<br />server prefix on resolution. Note the strip only happens when the<br />server_id resolves, so a prefixed name plus an unresolvable server is<br />doubly inert. |  |  |


#### MCPToolsetSpec



MCPToolsetSpec defines the desired state of a LiteLLM MCP toolset — a
named, curated collection of specific tools drawn from one or more MCP
servers. The operator does NOT grant toolsets: LiteLLM access groups have no
toolset field (1.102.0) and teams always send mcp_toolsets: []. Grant one on
a key's object_permission.mcp_toolsets outside the operator.

The reconciler is a near-pure data transform. There is deliberately no
validation, no tool enumeration, and no glob expansion (see
MCPToolsetServerTools.Server / .Tools).



_Appears in:_
- [LiteLLMMCPToolset](#litellmmcptoolset)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `description` _string_ | Description is free text forwarded to LiteLLM's `description` field. |  |  |
| `from` _[MCPToolsetServerTools](#mcptoolsetservertools) array_ | From is the list of per-server tool selections composing this toolset.<br />Flattened in declaration order into LiteLLM's `tools` array of<br />\{server_id, tool_name\} pairs. Duplicate pairs are de-duplicated (first<br />occurrence wins) so the rendered hash is stable.<br />An empty/absent From renders `tools: []`, which LiteLLM accepts. The<br />resulting toolset grants NOTHING (its resolved mcp_servers set is<br />empty, and LiteLLM's server-access check is fail-CLOSED on an empty<br />list). Silent by design — LiteLLM emits no error. |  |  |
| `deletionPolicy` _string_ | DeletionPolicy controls finalizer behavior when the LiteLLM-side DELETE<br />cannot be confirmed. Defaults to "Orphan" per REL-06 anti-storm. | Orphan | Enum: [Orphan Delete] <br /> |


#### MCPToolsetStatus



MCPToolsetStatus defines the observed state of a LiteLLMMCPToolset.



_Appears in:_
- [LiteLLMMCPToolset](#litellmmcptoolset)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `observedGeneration` _integer_ | ObservedGeneration is the metadata.generation most recently processed. |  |  |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v/#condition-v1-meta) array_ | Conditions carries the standard metav1.Condition list. The single type<br />is `Ready`, with reasons:<br />  - Synced             — rendered toolset matches LiteLLM.<br />  - LiteLLMUnavailable — LiteLLMConnection/default not usable.<br />  - LiteLLMRejected    — LiteLLM returned a 4xx (non-401) on mutation.<br />  - RecreateThrottled  — created-but-not-listed storm breaker tripped. |  |  |
| `lastRendered` _[MCPToolsetLastRenderedStatus](#mcptoolsetlastrenderedstatus)_ | LastRendered is the operator-side drift source of truth. |  |  |


#### ModelAliasEntry



ModelAliasEntry is one (name, value) pair contributing to LiteLLM's
router_settings.model_group_alias map.

  - Name  — the map KEY (what clients send as "model", e.g. "ackstorm.smart").
  - Value — the map VALUE (an existing LiteLLM model_name or model_group,
    e.g. "GEMINI.gemini-3-pro-preview").

The operator does NOT validate that Value resolves to a live LiteLLM
model — LiteLLM resolves at inference time.



_Appears in:_
- [LiteLLMModelAliasSpec](#litellmmodelaliasspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Name is the model_group_alias map KEY — the model name clients send to<br />LiteLLM. Must match `^[A-Za-z0-9][A-Za-z0-9._:/@+\[\]-]\{0,252\}$`: starts<br />with an alphanumeric, then any of letters/digits/`. _ : / @ + [ ] -`.<br />The charset mirrors real LiteLLM model identifiers — square brackets<br />(`claude-opus-4-8[1m]` context-window variants), colons<br />(`ollama/llama3:8b` tags), and at-signs (`gpt-4@2024-08-06` version<br />pins) — since Name is only ever used as a JSON key in<br />router_settings.model_group_alias, never as a k8s label/index/URL path.<br />Whitespace and control characters stay rejected. Cluster-wide<br />uniqueness across all LiteLLMModelAlias CRs is enforced at reconcile<br />time (alphabetical-last-wins on (CR namespace, CR name, array index));<br />losers report Ready=False reason=AliasConflict in<br />status.aliasStatuses[]. |  | MaxLength: 253 <br />MinLength: 1 <br />Pattern: `^[A-Za-z0-9][A-Za-z0-9._:/@+\[\]-]\{0,252\}$` <br />Required: \{\} <br /> |
| `value` _string_ | Value is the resolved LiteLLM model_name or model_group the alias<br />points to. The operator forwards it verbatim into the merged<br />router_settings.model_group_alias map. |  | MaxLength: 253 <br />MinLength: 1 <br />Required: \{\} <br /> |
| `fallbacks` _string array_ | Fallbacks are the LiteLLM model names (or aliases) tried in order<br />when a call made through this alias still fails after LiteLLM's<br />retries. Written as the entry keyed by Name in<br />router_settings.fallbacks, forwarded verbatim. A direct call to Value<br />does not use them: LiteLLM matches the name the client sent. |  | MaxItems: 16 <br />items:MaxLength: 253 <br />items:MinLength: 1 <br /> |


#### ModelDiscoveryAliasRule



ModelDiscoveryAliasRule renders one alias per matching generated child:
`<prefix><child><suffix> → <child>`. At least one of Prefix/Suffix is
required (CEL). The charset mirrors LiteLLMModelAlias entry names; Prefix
must start alphanumeric because alias names do.



_Appears in:_
- [ModelDiscoverySpec](#modeldiscoveryspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `prefix` _string_ | Prefix prepended to the child name, e.g. "anthropic/". |  | MaxLength: 64 <br />Pattern: `^[A-Za-z0-9][A-Za-z0-9._:/@+\[\]-]*$` <br /> |
| `suffix` _string_ | Suffix appended to the child name, e.g. "[1m]". |  | MaxLength: 64 <br />Pattern: `^[A-Za-z0-9._:/@+\[\]-]+$` <br /> |
| `include` _string array_ | Include is a list of RE2 patterns matched against the child name<br />(`metadata.name` of the generated LiteLLMModel), implicitly anchored<br />with "^" like spec.filters. Empty = every child. A pattern matching<br />nothing is NOT an error (the model may simply not exist yet). |  | MaxItems: 32 <br /> |


#### ModelDiscoveryFilters



ModelDiscoveryFilters carries the RE2 include/exclude pattern lists
applied to the raw provider-returned candidate IDs. Empty (absent)
means "no filtering"; an empty slice on either side is identical to
absent. Per spec §6.3, both lists use RE2 syntax and are
anchored-from-start (the autoconfig matches_any semantics).

RE2 compile validity is a RUNTIME concern (CEL has no regex-compile
primitive). codes the compile + classification — invalid
patterns surface as Ready=False, reason=InvalidConfig with a message
naming the offending pattern.



_Appears in:_
- [ModelDiscoverySpec](#modeldiscoveryspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `include` _string array_ | Include narrows the candidate set: a candidate ID is admitted only<br />if it matches at least one pattern in Include. Empty (or absent)<br />Include means "admit all" (no narrowing). If Include is non-empty<br />and matches ZERO provider IDs, the reconcile surfaces Ready=False,<br />reason=UpstreamInvalid (operator-intent vs upstream-reality drift). |  |  |
| `exclude` _string array_ | Exclude removes candidates from the post-Include set: a candidate<br />is filtered out if it matches any pattern in Exclude. Empty (or<br />absent) Exclude means "exclude nothing". Exclude is forward-looking<br />defense — zero matches is fine (lenient semantics per spec §6.3). |  |  |


#### ModelDiscoveryRefresh



ModelDiscoveryRefresh controls the periodic refresh cadence. The
reconciler returns ctrl.Result{RequeueAfter: Interval} on every
successful refresh (D-08). The 1-minute floor is enforced at the
resource root via a +kubebuilder:validation:XValidation CEL rule
(MDISC-05): duration(self.spec.refresh.interval) >= duration('1m').



_Appears in:_
- [ModelDiscoverySpec](#modeldiscoveryspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `interval` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v/#duration-v1-meta)_ | Interval is the cadence between two successive provider-list<br />reconciles. metav1.Duration accepts kubectl-friendly strings like<br />"5m", "1h", "30m". CEL floor of 1m is enforced at admission. |  | Required: \{\} <br /> |


#### ModelDiscoverySpec



ModelDiscoverySpec defines the desired state of ModelDiscovery — the
flat _FINALv3 shape (spec §6.3). One ModelDiscovery CR points the
operator at a single upstream provider (a2a, anthropic, bedrock,
elevenlabs, gemini, kubeai, openai, or vertex) and generates a fan-out of Kubernetes Model child
CRs (Pipeline B per spec §3.3). Discovery NEVER calls LiteLLM directly;
each generated child reconciles into LiteLLM via the Phase 3 Model
controller (Pipeline A).

Provider field matrix (CR-level CEL XValidation, see markers on the
ModelDiscovery struct below) per spec §6.3 provider table:

	a2a — no upstream: one candidate per REGISTERED LiteLLMA2AAgent in the
	      namespace; forbids credentialsSecretRef, region, baseUrl. Child
	      params.model = <A2A_MODEL_PROVIDER, default a2a1>/<agent name>;
	      default prefix a2a.
	anthropic — requires credentialsSecretRef; forbids region, baseUrl.
	bedrock — requires regions; forbids region, baseUrl; credentialsSecretRef
	      optional; inferenceProfiles optional.
	chatgpt — no credential: lists the `chatgpt/<id>` entries of the model
	      cost map of the LiteLLM at LiteLLMConnection/default's endpoint;
	      forbids credentialsSecretRef, region, baseUrl.
	elevenlabs — requires credentialsSecretRef; forbids region, baseUrl.
	gemini — requires credentialsSecretRef; forbids region, baseUrl.
	kubeai — requires baseUrl; forbids credentialsSecretRef, region.
	openai — requires credentialsSecretRef; baseUrl optional; forbids region.
	vertex — Gemini on Vertex AI (google publisher only); requires
	      credentialsSecretRef + region (the Vertex location); forbids baseUrl.

spec.regions and spec.inferenceProfiles are bedrock-only.

spec.litellmProvider (optional; spec.type=openai only) overrides the LiteLLM
pricing-prefix provider used for cost tracking (default: derived from
spec.type) — e.g. `openrouter` to bill discovered models under OpenRouter's
cost table without a new provider type. See the LitellmProvider field doc.

MDISC-01 enforces spec.type ∈ {a2a, anthropic, bedrock, chatgpt, elevenlabs, gemini, kubeai, openai, vertex}
at admission via the +kubebuilder:validation:Enum marker. MDISC-04
(prefix), MDISC-05 (refresh.interval floor), MDISC-15 (credential
surface), and MDISC-22/23 (propagation bags) are all schema-side.



_Appears in:_
- [LiteLLMModelDiscovery](#litellmmodeldiscovery)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `type` _string_ | Type discriminates the upstream provider. Enforced at admission via<br />the +kubebuilder:validation:Enum marker (MDISC-01). The reconciler<br />dispatches to internal/providers/<type>.go via the registry; per-type<br />branching outside the registry is prohibited (CONTEXT.md D-01). |  | Enum: [a2a anthropic bedrock chatgpt elevenlabs gemini kubeai openai vertex] <br />Required: \{\} <br /> |
| `litellmProvider` _string_ | LitellmProvider overrides the LiteLLM custom_llm_provider used to build<br />each child's litellm_params.model prefix (`<provider>/<rawID>`), which<br />determines the pricing / cost-tracking key. When empty (default) the<br />provider is derived from spec.type (kubeai -> hosted_vllm; all others<br />verbatim). Set it to bill discovered models under an OpenAI-compatible<br />gateway's pricing -- e.g. litellmProvider=openrouter with type=openai and<br />baseUrl=https://openrouter.ai/api/v1 stamps `openrouter/<rawID>` so LiteLLM<br />applies OpenRouter's cost table. Only the pricing prefix changes; the child<br />CR NAME still derives from spec.type/spec.prefix, so switching this on an<br />existing Discovery updates children in place (POST /model/update) rather<br />than recreating them. Restricted by CEL to spec.type=openai (the only<br />OpenAI-compatible discovery wire shape). |  | MaxLength: 40 <br />Pattern: `^[a-z0-9_]+$` <br /> |
| `prefix` _string_ | Prefix is the lowercase DNS-1123 segment prepended to each<br />discovered ID when generating the child Model's metadata.name<br />(final shape: <prefix>.<normalized-id>). The prefix is OPTIONAL at<br />the CRD layer; the reconciler defaults it to lowercased(spec.type)<br />at reconcile time (MDISC-04). The default is NOT a CRD-layer default<br />— keeping the schema thin lets the reconciler own the substitution<br />(matches spec §6.3 prefix semantics line 689-878).<br />Pattern is the DNS-1123 subdomain segment: lowercase alphanumerics<br />with internal hyphens and optional dotted sub-segments. MaxLength=63<br />matches the K8s DNS label budget; the generated child name's full<br />length is validated again at reconcile time against DNS-1123<br />subdomain (253 chars) — see normalization step. |  | MaxLength: 63 <br />Pattern: `^[a-z0-9]([-a-z0-9]*[a-z0-9])?(\.[a-z0-9]([-a-z0-9]*[a-z0-9])?)*$` <br /> |
| `disablePrefix` _boolean_ | DisablePrefix opts the Discovery out of the per-provider name prefix<br />entirely. When false (the default), the reconciler prepends<br /><prefix>. to every generated child Model name, where prefix is<br />spec.prefix or — when that is empty — lowercased(spec.type)<br />(MDISC-04). When true, the generated child Model's metadata.name (and<br />therefore the LiteLLM public model_name) is the bare normalized<br />discovered ID with NO prefix segment — e.g. claude-fable-5 instead of<br />anthropic.claude-fable-5.<br />SETTING THIS IS A NAME-COLLISION RISK: the prefix exists to namespace<br />children per-provider so two Discovery CRs cannot collide on a child<br />CR name (and a child cannot collide with a hand-written LiteLLMModel).<br />With DisablePrefix=true, the operator no longer guarantees that<br />separation — a collision surfaces as an SSA conflict /<br />ExplicitModelExists skip on the losing Discovery. Safe for a single<br />Discovery whose normalized IDs are known-unique; otherwise leave it<br />false. Mutually exclusive with a non-empty spec.prefix (CEL-enforced). |  |  |
| `aliases` _[ModelDiscoveryAliasRule](#modeldiscoveryaliasrule) array_ | Aliases are rules that make the Discovery emit<br />router_settings.model_group_alias entries for its generated children.<br />Each rule yields `<prefix><child><suffix> → <child>` for every child<br />matching its Include patterns — e.g. suffix "[1m]" so Claude Code's<br />1M-context id `claude-opus-5-5[1m]` resolves to `claude-opus-5-5`.<br />Entries land in operator-owned LiteLLMModelAlias CRs named<br />`<discovery>-aliases-<n>` (128 entries each) and are removed when the<br />rules no longer produce them. When two rules produce the same alias<br />name, the later rule wins. |  | MaxItems: 16 <br /> |
| `credentialsSecretRef` _[SecretObjectRef](#secretobjectref)_ | CredentialsSecretRef points to the Kubernetes Secret carrying the<br />upstream provider's API credentials. Required for anthropic, gemini,<br />openai; required-or-default-chain for bedrock; FORBIDDEN for kubeai<br />(the kubeai provider runs in-cluster without auth — see CONTEXT.md<br /><specifics> line 278). The Secret MUST reside in the same namespace<br />as the ModelDiscovery CR (no cross-namespace resolution in v1alpha1).<br />Required Secret keys per provider (spec §6.3 line 721-737 normative):<br />anthropic: ANTHROPIC_API_KEY<br />bedrock: AWS_ACCESS_KEY_ID, AWS_SECRET_ACCESS_KEY (AWS_SESSION_TOKEN optional)<br />elevenlabs: ELEVENLABS_API_KEY<br />gemini: GEMINI_API_KEY (or GOOGLE_API_KEY)<br />openai: OPENAI_API_KEY<br />kubeai: n/a (no credentialsSecretRef)<br />MDISC-15 is non-negotiable: the credential material is operator-side<br />ONLY. The reconciler MUST NOT propagate any value from this Secret<br />into the generated child Model's spec.params / spec.info /<br />spec.secrets[]. Inference-time credentials flow via spec.secrets[]<br />(the propagation bag), NOT via this field.<br />Discovery uses NEW SecretObjectRef (single Name field) — NOT the<br />SecretKeyRef\{Name, Key\} used by LiteLLMConnection and Model. The<br />Secret keys are fixed per provider per the normative table above,<br />so the user does not pick a per-key lookup; only the Secret's name<br />is parameterized. |  |  |
| `region` _string_ | Region is the Vertex AI location for spec.type=vertex (required<br />there, CEL-forbidden for every other type; Bedrock uses<br />spec.regions). Examples: eu, us (multi-region endpoints<br />aiplatform.<loc>.rep.googleapis.com), global, europe-west1. The<br />listing is location-aware, and each child gets vertex_location =<br />this value unless spec.params sets it. |  | Pattern: `^[a-z0-9-]+$` <br /> |
| `regions` _string array_ | Regions is the ordered list of AWS regions for Bedrock discovery<br />(required for spec.type=bedrock, forbidden otherwise). Each<br />region is listed in order and candidates are de-duplicated by child<br />name: the first region that yields a name wins, later duplicates are<br />dropped. Each child gets aws_region_name = the region it was found in.<br />If any region fails to list, the whole refresh fails and no child is<br />created or deleted (children from the healthy regions are kept). |  | MaxItems: 16 <br />MinItems: 1 <br />items:Pattern: ^[a-z0-9-]+$ <br /> |
| `inferenceProfiles` _string array_ | InferenceProfiles opts Bedrock discovery into cross-region inference<br />profiles (spec.type=bedrock only). It is an ordered list of allowed<br />profile geography prefixes (eu, us, apac, global, …). For an ACTIVE,<br />non-embedding model without ON_DEMAND support in a listed region, the<br />first geography (list order) whose system-defined profile<br />"<geo>.<modelId>" exists is used: the child's params.model becomes<br />bedrock/<geo>.<modelId> while the child NAME stays the base model ID.<br />Within one region, ON_DEMAND always beats a profile; across regions<br />the first region yielding the child name wins (a profile in an<br />earlier region beats ON_DEMAND in a later one). Empty (default) = no<br />profiles. Requires bedrock:ListInferenceProfiles. NOTE: global.<br />profiles may process requests in any AWS region (no data residency). |  | MaxItems: 8 <br />MinItems: 1 <br />items:Pattern: ^[a-z-]+$ <br /> |
| `baseUrl` _string_ | BaseURL is the upstream provider's base endpoint. Required for<br />kubeai (e.g. "http://kubeai.kubeai.svc/openai/v1"); optional for<br />openai (default OpenAI-platform endpoint applies on omit); forbidden<br />for a2a, anthropic, bedrock, elevenlabs, gemini, vertex.<br />Discovery calls <BaseURL>/models (OpenAI-compatible wire shape) for<br />kubeai + openai variants. For OpenAI-compatible providers (vLLM,<br />Together, Groq, OpenRouter) the user sets spec.type=openai and<br />spec.baseUrl=<provider URL>; the per-request Bearer key comes from<br />spec.credentialsSecretRef. No URL pattern is enforced at the CRD<br />layer; CEL only gates presence/absence per provider type.<br />kubeai-only typed-field overlay (D-07, FIX.txt H-2 2026-05-22):<br />when spec.type=kubeai, the reconciler also overlays<br />spec.baseUrl → spec.params.api_base on each generated child Model,<br />so the LiteLLM proxy can route hosted_vllm/<id> inference requests<br />at runtime. User-supplied params.api_base wins over the auto-overlay<br />(presence check), like every other routing overlay. |  |  |
| `params` _[RawExtension](https://kubernetes.io/docs/reference/generated/kubernetes-api/v/#rawextension-runtime-pkg)_ | Params is a pass-through bag of fields propagated VERBATIM into<br />every generated child Model's spec.params (MDISC-23). On top of this<br />bag, the Discovery reconciler overlays two typed fields per child:<br />- model: "<litellm-provider>/<raw-id>" (e.g. "anthropic/claude-3-5-sonnet-20241022";<br />  a Bedrock inference profile ID instead of the raw ID when one is used)<br />- provider routing, only where this bag does not set the key:<br />  aws_region_name (bedrock: the region the model was found in),<br />  vertex_location / vertex_project (vertex), api_base (custom baseUrl)<br />All other keys are forwarded unchanged. \{\{NAME\}\} substitution<br />happens on the child Model's own reconcile (§5.2 propagation rule<br />per AC-SEC4-PROPAGATE), NOT on Discovery's reconcile.<br />Any JSON object is accepted (x-kubernetes-preserve-unknown-fields:<br />true). String-typed leaves may carry \{\{NAME\}\} placeholders matched<br />against spec.secrets[] on the child's reconcile. |  |  |
| `info` _[RawExtension](https://kubernetes.io/docs/reference/generated/kubernetes-api/v/#rawextension-runtime-pkg)_ | Info is a pass-through bag of fields propagated VERBATIM into every<br />generated child Model's spec.info (MDISC-23). Keys read per model<br />through spec.infoFrom are added under it: a key set here wins. The<br />child's own reconciler handles the model_info.id overlay (D-04 in<br />Phase 3).<br />Any JSON object is accepted (x-kubernetes-preserve-unknown-fields:<br />true). Same \{\{NAME\}\} substitution semantics as Params apply on the<br />child's reconcile. |  |  |
| `infoFrom` _object (keys:string, values:string)_ | InfoFrom fills each child's spec.info from that model's own entry in<br />the provider's GET /models (spec.type openai or kubeai). Each key is a<br />LiteLLM model_info key; each value is a path into the data[] entry:<br />  - `a.b.c` copies the value (e.g. max_input_tokens: context_length).<br />  - `a.b[v]` is true when the list a.b holds v, false when it does not<br />    (e.g. supports_vision: architecture.input_modalities[image]).<br />A missing or null field, or an empty list, writes nothing, so LiteLLM's<br />own cost-map value stands. A key also set in spec.info keeps the<br />spec.info value. Price keys (any key containing "cost" or "pricing")<br />are rejected: a price in model_info makes LiteLLM bill tokens at that<br />rate instead of the cost the provider reports per response. A path<br />that matches nothing writes nothing. |  | MaxProperties: 32 <br /> |
| `infoValues` _object (keys:string, values:[JSON](https://kubernetes.io/docs/reference/generated/kubernetes-api/v/#json-v1-apiextensions-k8s-io))_ | InfoValues translates the text values spec.infoFrom reads, per key:<br />gateway value → the value written to spec.info, any JSON (e.g.<br />`mode: \{language: completion\}` or `supports_vision: \{"yes": true\}`,<br />a real boolean). A value with no entry is written as is; numbers and<br />the booleans of `[v]` are never translated. A key that is not in<br />spec.infoFrom does nothing (CEL cannot check it: the values are<br />untyped JSON). |  | MaxProperties: 32 <br /> |
| `secrets` _[SecretSubstitution](#secretsubstitution) array_ | Secrets is the substitution map PROPAGATED verbatim into every<br />generated child Model's spec.secrets[] (MDISC-23). Discovery does<br />NOT perform substitution itself — the propagated entries ride along<br />and the Phase 3 Model reconciler substitutes them on the child's<br />own reconcile (AC-SEC4-PROPAGATE).<br />MDISC-15 enforces a STRICT boundary with spec.credentialsSecretRef:<br />credentials used to call the upstream provider's discovery endpoint<br />are NEVER reused for inference. Users who need an inference-time<br />secret declare it here independently of credentialsSecretRef. A<br />post-render canary asserts no credentialsSecretRef material appears<br />in any generated child's rendered fields (CONTEXT.md anti-pattern<br />line 1021).<br />SEC-03 uniqueness of spec.secrets[].as values is enforced as a<br />runtime check on the child Model's reconcile;<br />the CEL admission alternative is deferred per the same v1alpha1<br />limitation documented in model_types.go:87-93. |  |  |
| `filters` _[ModelDiscoveryFilters](#modeldiscoveryfilters)_ | Filters narrows the post-provider-list candidate set via RE2<br />include/exclude patterns matched against the raw provider-returned<br />ID. Empty (absent) Filters means "no filtering" (all provider IDs<br />become candidates). Per spec §6.3: include FIRST (strict — empty<br />match-set surfaces as Ready=False, reason=UpstreamInvalid), then<br />exclude (lenient — empty match-set is fine).<br />Filter-order divergence from autoconfig is intentional: autoconfig<br />applies exclude first then include (src/generator.py:324); the spec<br />mandates include first then exclude. **Spec wins** — see<br />CONTEXT.md D-11 line 118 and PATTERNS.md anti-pattern line 1031.<br />Codes this and ships a regression test exercising the<br />order with overlapping patterns. |  |  |
| `refresh` _[ModelDiscoveryRefresh](#modeldiscoveryrefresh)_ | Refresh controls the periodic provider-list cadence. The<br />reconciler returns ctrl.Result\{RequeueAfter: spec.refresh.interval\}<br />on success (D-08); transient errors short-circuit through the<br />controller-runtime workqueue exponential backoff (REL-02 pattern).<br />The CEL floor of 1 minute (MDISC-05) is enforced at the resource<br />root, see the +kubebuilder:validation:XValidation marker on<br />ModelDiscovery. |  | Required: \{\} <br /> |


#### ModelDiscoveryStatus



ModelDiscoveryStatus defines the observed state of ModelDiscovery —
the _FINALv3 status surface (MDISC-26, renamed from _FINALv2's
"registeredNames[]" vocabulary to "generatedChildren[]" to reflect
the Pipeline B K8s-child-CR-emission model).

Spec §6.3 invariant:

	discoveredCount == generatedCount

(Filtered-out names are NOT counted in discoveredCount.)

Two condition types are written on every reconcile (each idempotent
via apimeta.SetStatusCondition):

	Ready — top-level readiness with reasons:
	 {Synced, SourceUnreachable, AuthFailed,
	 SecretNotFound, InvalidConfig, UpstreamInvalid}
	 NOTE: LiteLLMUnavailable and LiteLLMRejected are
	 NOT Discovery-level reasons (MDISC-27 — Discovery
	 never calls LiteLLM). Those reasons surface on the
	 child Model's status.

	SourceReachable — provider-list reachability with reasons:
	 {Ok, Unreachable, AuthFailed}
	 Used as the gate for vanish-detection (D-09): the
	 diff-and-delete step is skipped when this is False.



_Appears in:_
- [LiteLLMModelDiscovery](#litellmmodeldiscovery)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `observedGeneration` _integer_ | ObservedGeneration is the metadata.generation of the ModelDiscovery<br />the reconciler most recently processed successfully (OWN-08). |  |  |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v/#condition-v1-meta) array_ | Conditions carries the metav1.Condition list. Two condition types<br />are populated on every reconcile:<br />Ready — reasons: Synced, SourceUnreachable, AuthFailed,<br />SecretNotFound, InvalidConfig, UpstreamInvalid.<br />LiteLLMUnavailable and LiteLLMRejected are<br />NOT valid here (MDISC-27 + spec §6.0).<br />SourceReachable — reasons: Ok, Unreachable, AuthFailed.<br />The atomic-refresh-snapshot vanish guard<br />(D-09) gates diff-and-delete on<br />SourceReachable=True. |  |  |
| `discoveredCount` _integer_ | DiscoveredCount is the size of the post-filter candidate set on<br />the most recent successful refresh (filtered-out IDs are NOT<br />counted). Maintains the invariant noted on ModelDiscoveryStatus's<br />godoc above.<br />Always serialized (value type, defaults to 0). The +optional marker<br />only relaxes CRD required-field validation; it is never absent. | 0 |  |
| `generatedCount` _integer_ | GeneratedCount is len(GeneratedChildren) — the number of child<br />Model CRs the Discovery currently owns (SSA-applied with<br />ownerReferences[controller=true, blockOwnerDeletion=true] +<br />labels[litellm.ackstorm.ai/generated-by=<this>]).<br />Always serialized (value type, defaults to 0). The +optional marker<br />only relaxes CRD required-field validation; it is never absent. | 0 |  |
| `generatedChildren` _string array_ | GeneratedChildren lists the metadata.name of every owned child<br />Model CR (sorted for deterministic kubectl get -o yaml output).<br />On the next reconcile, the reconciler uses a label-selector<br />(litellm.ackstorm.ai/generated-by=<this>) for ACTUAL ownership<br />enumeration; this list is a status echo for human inspection, not<br />the source of truth. |  |  |
| `skippedCandidates` _[SkippedCandidate](#skippedcandidate) array_ | SkippedCandidates records candidates that were NOT generated as<br />child Models because of K8s-native conflict resolution. Each entry<br />names the candidate and the reason.<br />Reason enum (spec §6.3 line 870 normative — exhaustive):<br />ExplicitModelExists — a child with the same name already exists<br />and its controller ownerRef does NOT point<br />at this Discovery (MDISC-14).<br />Conflict — a child with the same name exists and is<br />owned by a DIFFERENT ModelDiscovery<br />(MDISC-13). OwnedBy names the winner.<br />Renamed from `DuplicateDiscovery` for<br />cross-kind consistency (ADR-0001).<br />InvalidDiscoveredName — the candidate's normalized name failed<br />DNS-1123 subdomain validation (MDISC-11). |  |  |
| `failedCandidates` _[FailedCandidate](#failedcandidate) array_ | FailedCandidates records candidates whose SSA write to the K8s<br />apiserver failed for a reason other than name collision. Each<br />entry names the candidate and the reason.<br />Reason enum (spec §6.3 + MDISC-26 _FINALv3 narrowing):<br />ChildCRWriteFailed — the K8s apiserver rejected the SSA patch<br />(server timeout, rate-limit, service<br />unavailable, SSA field conflict, etc.).<br />_FINALv3 narrowed this enum to a SINGLE value (MDISC-26 / D-10):<br />LiteLLMRejected and LiteLLMUnavailable are NOT valid here because<br />Discovery never calls LiteLLM (MDISC-27). Those reasons surface on<br />the child Model's status instead. |  |  |
| `lastRefreshAt` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v/#time-v1-meta)_ | LastRefreshAt is the timestamp of the most recent SUCCESSFUL<br />provider-list reconcile (NOT every reconcile attempt — transient<br />failures do not update this field). Mirrors Phase 3's<br />LastRendered.At pattern (model_types.go:237-243). |  |  |


#### ModelGroupBudgetSpec



ModelGroupBudgetSpec declares a LiteLLM budget on a model access-group TAG
(model_info.access_groups — NOT a LiteLLMAccessGroup). Requires LiteLLM
1.100.0+. LiteLLM charges a request against it only when the tag appears
by name in the caller's key/team models; operator teams get it there via
LiteLLMAccessGroup.spec.modelGroups (mirrored into team.models).



_Appears in:_
- [LiteLLMModelGroupBudget](#litellmmodelgroupbudget)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `modelGroup` _string_ | ModelGroup is the model access-group tag the budget applies to.<br />Immutable: a rename would orphan the old tag's budget. |  | MinLength: 1 <br /> |
| `limit` _float_ | Limit is the USD hard cap shared by every caller granted the tag,<br />projected onto max_budget. 0 means NO cap in LiteLLM (check skipped). |  | Minimum: 0 <br /> |
| `softLimit` _float_ | SoftLimit is the USD alert threshold (soft_budget). Requests still succeed. |  | Minimum: 0 <br /> |
| `period` _string_ | Period is the reset interval (budget_duration), e.g. `30d`. |  | Pattern: `^[0-9]+[smhd]$` <br /> |
| `deletionPolicy` _string_ | DeletionPolicy controls finalizer behavior when the LiteLLM-side DELETE<br />cannot be confirmed. Defaults to "Orphan" per REL-06 anti-storm. | Orphan | Enum: [Orphan Delete] <br /> |


#### ModelGroupBudgetStatus



ModelGroupBudgetStatus is deliberately minimal: the operator declares the
budget; spend and reset time are LiteLLM's to report.



_Appears in:_
- [LiteLLMModelGroupBudget](#litellmmodelgroupbudget)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `observedGeneration` _integer_ |  |  |  |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v/#condition-v1-meta) array_ | Conditions: single type `Ready`, reasons Synced, LiteLLMUnavailable,<br />LiteLLMRejected, ModelGroupNotFound, DuplicateModelGroup. |  |  |


#### ModelSpec



ModelSpec defines the desired state of Model.

MODEL-01: a user can declare a Model CR with spec.params (pass-through bag
forwarded to LiteLLM litellm_params) and spec.info (pass-through bag
forwarded to LiteLLM model_info). Both bags are x-kubernetes-preserve-unknown-
fields: true (any JSON is accepted). spec.secrets[] maps Kubernetes Secrets
into {{NAME}} placeholders inside the bags (§5.2 substitution).

The shape is flat per _FINALv3: no spec.type discriminator and no
nested litellm sub-object. The operator's only typed-field overlay is
model_info.id (null on create, resolved remote ID on update — D-04).

MODEL-02: spec.secrets[].as values are validated at admission via the CEL
XValidation rule on this struct; uniqueness within a Model is also
enforced (SEC-03).

MODEL-05: spec.params and spec.info pass-through bags carry
x-kubernetes-preserve-unknown-fields: true so any future litellm_params /
model_info fields are accepted without a CRD schema change.



_Appears in:_
- [LiteLLMModel](#litellmmodel)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `params` _[RawExtension](https://kubernetes.io/docs/reference/generated/kubernetes-api/v/#rawextension-runtime-pkg)_ | Params is a pass-through bag of fields forwarded verbatim to<br />LiteLLM's litellm_params on POST /model/new and POST /model/update.<br />Any JSON object is accepted (x-kubernetes-preserve-unknown-fields: true).<br />String-typed leaf values may contain \{\{NAME\}\} placeholders that are<br />resolved from spec.secrets[] before the body reaches LiteLLM (§5.2,<br />D-05). Non-string leaves are forwarded unchanged (SEC-02).<br />The operator NEVER adds or removes keys inside this bag; the user's<br />declared keyset is the desired state. On each reconcile, the rendered<br />post-substitution body is hashed (SHA-256) and compared against<br />status.lastRendered.hash to detect drift (D-01). |  |  |
| `info` _[RawExtension](https://kubernetes.io/docs/reference/generated/kubernetes-api/v/#rawextension-runtime-pkg)_ | Info is a pass-through bag of fields forwarded verbatim to<br />LiteLLM's model_info on POST /model/new and POST /model/update,<br />except that the operator overlays model_info.id (null on CREATE,<br />resolved LiteLLM UUID on UPDATE — D-04). Any JSON object is accepted<br />(x-kubernetes-preserve-unknown-fields: true). Same \{\{NAME\}\} substitution<br />rules as spec.params apply (§5.2, D-05).<br />If the user supplies spec.info.id, the operator's overlay always wins<br />and a type=Warning, reason=ProjectionOverride Event is emitted per<br />spec §5.1 (Identity tier — operator-set field). |  |  |
| `secrets` _[SecretSubstitution](#secretsubstitution) array_ | Secrets is the substitution map for resolving \{\{NAME\}\} placeholders in<br />spec.params and spec.info string-typed leaves (§5.2, D-05, SEC-03).<br />Each entry maps an uppercase NAME (the as field) to a Kubernetes Secret<br />key (secretRef). Placeholders in the bags are replaced with the resolved<br />plaintext value before the body is forwarded to LiteLLM. Secret material<br />NEVER appears in logs, Events, or status conditions (§9.1, AC-S1).<br />CEL constraints: each as value must match ^[A-Z_][A-Z0-9_]*$ and all as<br />values within a Model must be unique (SEC-03). Violations are rejected<br />at admission — no reconcile is triggered.<br />NOTE: SEC-03 uniqueness of spec.secrets[].as values is enforced as a<br />runtime check in the Model reconciler (see<br />internal/controller/model_controller.go Step 3.5). The CEL XValidation<br />list-uniqueness expression was not expressible in the Kubernetes 1.31<br />CRD CEL environment (toSet and map-then-unique patterns require a<br />newer CEL library version). The admission-time CEL alternative is<br />deferred to v1beta1 when a higher Kubernetes floor can be assumed. |  |  |
| `deletionPolicy` _string_ | DeletionPolicy controls finalizer behavior when the LiteLLM-side<br />DELETE cannot be confirmed (LiteLLM unavailable, 401, transient<br />error already retried). Defaults to "Orphan" to preserve REL-06<br />anti-storm: the CR is freed even if the LiteLLM entry may linger.<br />"Delete" blocks finalizer removal until the LiteLLM-side ack<br />succeeds, suitable for GitOps users who must not see "synced"<br />while a backend resource still exists.<br />Annotation override (`litellm.ackstorm.ai/deletion-policy-override`)<br />takes precedence over this field for runtime break-glass without a<br />spec mutation. | Orphan | Enum: [Orphan Delete] <br /> |


#### ModelStatus



ModelStatus defines the observed state of Model.

The status surface per D-07 (CONTEXT.md): a nested lastRendered struct
carries the operator-side drift source of truth (D-01) alongside the
standard observedGeneration + conditions fields. The flat D-07 structure
is the rejected alternative (Q3.1 Option B); nested is preferred for
kubectl get -o yaml readability.

OWN-08: observedGeneration is populated on every successful reconcile so
that consumers can detect whether the reconciler has processed the latest
spec version.



_Appears in:_
- [LiteLLMModel](#litellmmodel)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `observedGeneration` _integer_ | ObservedGeneration is the metadata.generation of the Model CR the<br />reconciler most recently processed successfully. Consumers can compare<br />this against metadata.generation to detect whether the current spec<br />has been reconciled yet (OWN-08). |  |  |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v/#condition-v1-meta) array_ | Conditions carries the standard metav1.Condition list. The single type<br />defined for Model is `Ready`, with reason values from §6.0:<br />- Synced — rendered body matches LiteLLM; no drift.<br />- LiteLLMUnavailable — LiteLLMConnection/default not Ready (CONN-06).<br />- LiteLLMRejected — LiteLLM returned a 4xx/5xx on mutation.<br />- SecretNotFound — a spec.secrets[].secretRef is missing (SEC-06).<br />- UnresolvedPlaceholder — a \{\{NAME\}\} in spec.params/info has no matching<br />spec.secrets[] entry (SEC-05).<br />Phase 3+ dependents read this via kubectl or by listing Model CRs; the<br />Model reconciler does not expose a cache equivalent to the connection cache. |  |  |
| `lastRendered` _[LastRenderedStatus](#lastrenderedstatus)_ | LastRendered is the operator-side drift source of truth (D-01, D-07).<br />It records the post-substitution rendered state that was last<br />successfully applied to LiteLLM. The reconciler compares the current<br />desired state hash against lastRendered.hash to detect drift without<br />querying the LiteLLM API (bypassing Probe 4a/4b encrypted-response<br />issues — see spec/DEFECTS-1.82.6.md). |  |  |


#### RateLimitsSpec



RateLimitsSpec is the optional sub-block on TeamSpec that carries the LiteLLM
team RPM/TPM rate limits (per Feature 01 §1). It MUST be modeled as a
pointer at the TeamSpec level (`RateLimits *RateLimitsSpec`) so that
whole-block absence is distinguishable from `RateLimitsSpec{}` — when the
user omits `spec.rateLimits` entirely OR sets `spec.rateLimits: {}` with no
leaves, the reconciler emits `rpm_limit: null` AND `tpm_limit: null` on the
`POST /team/update` body AND OMITS both `rpm_limit_type` and
`tpm_limit_type` keys (Feature 01 §2.1). The empty-block-equals-absent
semantic mirrors `BudgetSpec` precedent (spec §6.7) so the two parallel
sub-blocks behave identically.

The `*_type` keys are NEVER exposed as CR fields — they are hardcoded to
`best_effort_throughput` by the operator whenever the corresponding
`*_limit` is non-null (Feature 01 §1.2, §1.3, §2.1). Promoting them to
typed CR fields is deferred until LiteLLM models them on
`UpdateTeamRequest` (currently only `NewTeamRequest` carries them).

Per-leaf admission uses an OpenAPI `minimum: 0` schema constraint
(kubebuilder Minimum annotation, NOT CEL XValidation) — equivalent to
Feature 01 §1.1's `self.rpm >= 0` / `self.tpm >= 0` constraint but rendered
as a built-in OpenAPI schema constraint. The K8s API server still rejects
negative values at admission.



_Appears in:_
- [KeySpec](#keyspec)
- [TeamSpec](#teamspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `rpm` _integer_ | RPM is the requests-per-minute cap, projected verbatim onto<br />`rpm_limit` (integer) on the POST /team/\{new,update\} body. Modeled<br />as `*int32` so the reconciler can distinguish `0` (explicit zero —<br />projects to `rpm_limit: 0` + `rpm_limit_type: "best_effort_throughput"`)<br />from omitted (user did not set the field — projection emits<br />`rpm_limit: null` and OMITS `rpm_limit_type` per Feature 01 §2.1). |  | Minimum: 0 <br /> |
| `tpm` _integer_ | TPM is the tokens-per-minute cap, projected verbatim onto<br />`tpm_limit` (integer) on the POST /team/\{new,update\} body. Modeled<br />as `*int32` so the reconciler can distinguish `0` (explicit zero —<br />projects to `tpm_limit: 0` + `tpm_limit_type: "best_effort_throughput"`)<br />from omitted (user did not set the field — projection emits<br />`tpm_limit: null` and OMITS `tpm_limit_type` per Feature 01 §2.1). |  | Minimum: 0 <br /> |


#### SecretKeyRef



SecretKeyRef identifies a key inside a Kubernetes Secret living in
the same namespace as the referring CR. The shape is intentionally
minimal — no namespace field, no optional fallback — because v1alpha1
requires both fields to be present and same-namespace per CONN-01.
Phase 3 may promote this type to a shared package if other kinds reuse
it; today it is internal to the connection types.



_Appears in:_
- [LiteLLMConnectionSpec](#litellmconnectionspec)
- [SecretSubstitution](#secretsubstitution)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Name of the Kubernetes Secret resource in the LiteLLMConnection's<br />namespace. |  | MinLength: 1 <br />Required: \{\} <br /> |
| `key` _string_ | Key inside the referenced Secret's `data` map whose value is the<br />LiteLLM master key. |  | MinLength: 1 <br />Required: \{\} <br /> |


#### SecretObjectRef



SecretObjectRef is the v1alpha1 ModelDiscovery-only shape for
referencing a Kubernetes Secret by Name (NO Key field). The Secret
MUST reside in the same namespace as the referring CR.

Diverges intentionally from SecretKeyRef{Name, Key} (used by
LiteLLMConnection.masterKeySecretRef and Model.spec.secrets[]
SecretSubstitution.SecretRef): the keys are FIXED per provider per
spec §6.3 (e.g. ANTHROPIC_API_KEY for anthropic, AWS_ACCESS_KEY_ID
per-key lookup; only the Secret's name is parameterized. See
CONTEXT.md <canonical_refs> line 227 and PATTERNS.md line 104.



_Appears in:_
- [ModelDiscoverySpec](#modeldiscoveryspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Name of the Kubernetes Secret resource in the ModelDiscovery's<br />namespace. Required and non-empty. |  | MinLength: 1 <br />Required: \{\} <br /> |


#### SecretSubstitution



SecretSubstitution maps a Kubernetes Secret key to an uppercase NAME that
can be referenced as {{NAME}} in spec.params and spec.info string-typed
leaves (§5.2). The as value is the NAME; the secretRef points to the
Kubernetes Secret and key that carry the plaintext value (SEC-01.SEC-03).

SEC-03: the as value is validated at admission by the CEL pattern
^[A-Z_][A-Z0-9_]*$; lowercase letters, digits-first names, and whitespace
are rejected. Uniqueness of as values within a Model is enforced by a CEL
XValidation on ModelSpec.Secrets (see above).



_Appears in:_
- [A2AAgentSpec](#a2aagentspec)
- [GuardRailSpec](#guardrailspec)
- [MCPServerDiscoverySpec](#mcpserverdiscoveryspec)
- [MCPServerSpec](#mcpserverspec)
- [ModelDiscoverySpec](#modeldiscoveryspec)
- [ModelSpec](#modelspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `as` _string_ | As is the placeholder NAME used in \{\{NAME\}\} substitution expressions<br />within spec.params and spec.info string-typed leaves. Must match the<br />pattern ^[A-Z_][A-Z0-9_]*$ (§5.2, SEC-03). Unique within the enclosing<br />Model CR (SEC-03 uniqueness — enforced via CEL on spec.secrets).<br />Example: as=ANTHROPIC_API_KEY matches the placeholder<br />"\{\{ANTHROPIC_API_KEY\}\}" anywhere in spec.params or spec.info strings. |  | MinLength: 1 <br />Pattern: `^[A-Z_][A-Z0-9_]*$` <br />Required: \{\} <br /> |
| `secretRef` _[SecretKeyRef](#secretkeyref)_ | SecretRef identifies the Kubernetes Secret and key whose plaintext<br />value replaces the \{\{As\}\} placeholder at reconcile time. The Secret<br />MUST reside in the same namespace as the Model CR (no cross-namespace<br />resolution in v1alpha1). A missing Secret or key surfaces as<br />Ready=False, reason=SecretNotFound (§6.0).<br />Reuses SecretKeyRef from litellmconnection_types.go (same package —<br />no additional type definition needed). SEC-01, SEC-06. |  | Required: \{\} <br /> |


#### SkippedCandidate



SkippedCandidate records a candidate that was NOT generated as a
child Model due to K8s-native conflict resolution (MDISC-13 / 14 / 11).
The Reason enum is exhaustive per spec §6.3 line 870.



_Appears in:_
- [ModelDiscoveryStatus](#modeldiscoverystatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Name is the normalized candidate name (post-prefix +<br />normalization, the value that would have become the child Model's<br />metadata.name). |  | MinLength: 1 <br />Required: \{\} <br /> |
| `reason` _string_ | Reason classifies the skip. Exhaustive enum per spec §6.3:<br />ExplicitModelExists — name collides with a user-authored Model<br />(no controller ownerRef back at this<br />Discovery) — MDISC-14.<br />Conflict — name collides with a child owned by a<br />different ModelDiscovery — MDISC-13.<br />OwnedBy names the winner<br />(<Kind>/<Name>/<UID>). Renamed from<br />`DuplicateDiscovery` for cross-kind<br />consistency (ADR-0001).<br />InvalidDiscoveredName — normalized name failed DNS-1123 subdomain<br />validation — MDISC-11. |  | Enum: [ExplicitModelExists Conflict InvalidDiscoveredName] <br />Required: \{\} <br /> |
| `ownedBy` _string_ | OwnedBy is the <namespace>/<name> of the ModelDiscovery winning a<br />Conflict collision. Empty for ExplicitModelExists (no Discovery<br />owns the conflicting child) and InvalidDiscoveredName (no<br />collision — the candidate's own name was rejected). |  |  |
| `message` _string_ | Message is a free-form diagnostic. Per §9.1, MUST NOT contain<br />secret material (no leaked AWS keys, no Anthropic API keys, no<br />Bearer tokens — the post-render canary asserts this). |  |  |


#### TeamLastRenderedStatus



TeamLastRenderedStatus records the post-substitution rendered Team state
last successfully applied to LiteLLM. Structural analog of
`MCPServerLastRenderedStatus` (Phase 5 D-03) with `ServerID` → `TeamID`.

Per Phase 5 D-02 (extended to Team as the third member of the ID-pin
family alongside MCPServer and A2AAgent — see `spec/DEFECTS-1.82.6.md`
row `DEF-§6.4/§6.6-ID-PERSIST`), `TeamID` is pinned across reconciles:
the reconciler resolves the LiteLLM-assigned `team_id` UUID once (via
`ListTeamsByAlias` + smallest-`team_id` duplicate rule from spec §7.1)
then reads from status thereafter. The finalizer DELETE path (plan
06-04) issues `POST /team/delete` against the pinned `TeamID` directly,
without re-resolving by alias.

`Hash` is informational on this path — `POST /team/update` IS
wholesale-replace per spec §5.1 (Q10), so no delete-and-recreate path
is committed in the Team reconciler. The field is retained for
observability and forward-compat (mirrors the Phase 5 D-01 rationale).



_Appears in:_
- [TeamStatus](#teamstatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `hash` _string_ | Hash is the SHA-256 hex of the RFC 8785-canonicalized rendered body<br />(team_alias, budget + rate-limit keys, the closed baseline and the<br />resolved access_group_ids).<br />An empty hash indicates the Team has not yet been successfully<br />reconciled (Phase 3 D-01, Phase 5 D-03). |  |  |
| `teamID` _string_ | TeamID is the LiteLLM-assigned UUID (`team_id`) for this team<br />entry. Pinned per Phase 3 D-04 + Phase 5 D-02 so the reconciler<br />can call `POST /team/delete` (with body `\{"team_ids": [.]\}`)<br />directly on the finalizer path without re-resolving by alias. On<br />first reconcile, resolved via `ListTeamsByAlias` + smallest-<br />`team_id` duplicate rule from spec §7.1.<br />Diverges from spec §6.7 (silent on persistence — the spec says<br />"the operator resolves the LiteLLM team ID by alias" on deletion;<br />pinning saves the list call). Documented in<br />`spec/DEFECTS-1.82.6.md` row `DEF-§6.4/§6.6-ID-PERSIST` (Team is<br />the third member of the ID-pin family). |  |  |
| `at` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v/#time-v1-meta)_ | At is the timestamp of the last SUCCESSFUL render (NOT every<br />reconcile attempt — transient failures do not update this field). |  |  |


#### TeamSpec



TeamSpec defines the desired state of a LiteLLM team.

A LiteLLMTeam is a CONTAINER, not a grant: it holds budget / rate limits and
attaches unified access groups. The operator always projects a fully closed
team (models ["no-default-models"], null-UUID agents, [] for every MCP
field) and access is opened ONLY by the attached groups, so what a team can
reach is defined entirely by its LiteLLMAccessGroup CRs.

`metadata.name` IS the LiteLLM `team_alias` (and the `team_id` on CREATE).

With no `LiteLLMTeam/default` CR the operator keeps an implicit `default`
team — closed, no access groups. Deleting the CR falls back to that state.



_Appears in:_
- [LiteLLMTeam](#litellmteam)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `accessGroups` _string array_ | AccessGroups is the list of LiteLLMAccessGroup NAMES this team is<br />attached to, resolved to ids via GET /v1/access_group and projected<br />onto the team's `access_group_ids`. Empty → the team reaches nothing.<br />An unresolved name parks the Team Ready=False reason=AccessGroupNotFound<br />and requeues (ordering dependency with LiteLLMAccessGroup CRs).<br />SECURITY: groups only ADD. Every attached group widens the team. |  |  |
| `budget` _[BudgetSpec](#budgetspec)_ | Budget is the optional budget sub-block. Modeled as `*BudgetSpec`<br />(pointer) so the reconciler can distinguish whole-block absence<br />from an empty `BudgetSpec\{\}`. When absent, the reconciler emits<br />`max_budget: null` AND `budget_duration: null` on the<br />`POST /team/update` body (spec §6.7 "Clearing budget"). |  |  |
| `rateLimits` _[RateLimitsSpec](#ratelimitsspec)_ | RateLimits is the optional rate-limits sub-block (per Feature 01 §1,<br />parallel to `spec.budget`). Modeled as `*RateLimitsSpec` (pointer)<br />so the reconciler can distinguish whole-block absence from an empty<br />`RateLimitsSpec\{\}`. When absent (whole-block or empty-struct —<br />mirrors Budget §6.7 precedent), the reconciler emits `rpm_limit:<br />null` AND `tpm_limit: null` on the `POST /team/update` body AND<br />OMITS both `rpm_limit_type` and `tpm_limit_type` keys (Feature 01<br />§2.1). The `*_type` keys are hardcoded to `best_effort_throughput`<br />by the operator whenever the corresponding `*_limit` is non-null —<br />they are never exposed as CR fields (Feature 01 §1.2, §1.3). |  |  |
| `deletionPolicy` _string_ | DeletionPolicy controls finalizer behavior when the LiteLLM-side<br />DELETE cannot be confirmed (LiteLLM unavailable, 401, transient<br />error already retried). Defaults to "Orphan" to preserve REL-06<br />anti-storm: the CR is freed even if the LiteLLM entry may linger.<br />"Delete" blocks finalizer removal until the LiteLLM-side ack<br />succeeds, suitable for GitOps users who must not see "synced"<br />while a backend resource still exists.<br />Annotation override (`litellm.ackstorm.ai/deletion-policy-override`)<br />takes precedence over this field for runtime break-glass without a<br />spec mutation. | Orphan | Enum: [Orphan Delete] <br /> |


#### TeamStatus



TeamStatus defines the observed state of Team per spec §6.7 +
Phase 5 D-03 (nested `lastRendered` substruct).



_Appears in:_
- [LiteLLMTeam](#litellmteam)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `observedGeneration` _integer_ | ObservedGeneration is the metadata.generation of the Team CR the<br />reconciler most recently processed successfully. Consumers compare<br />this against `metadata.generation` to detect whether the current<br />spec has been reconciled yet (Phase 3 OWN-08 carry-forward). |  |  |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v/#condition-v1-meta) array_ | Conditions carries the standard metav1.Condition list. The single<br />type defined for Team is `Ready`, with reason values drawn from<br />§6.0 (spec line 521):<br />- Synced — rendered body matches LiteLLM; no drift.<br />- LiteLLMUnavailable — LiteLLMConnection/default not Ready<br />(Phase 3 D-08 echo-reason from the<br />connection cache snapshot).<br />- LiteLLMRejected — LiteLLM returned a 4xx (non-401) on<br />mutation.<br />- SecretNotFound — a `spec.secrets[].secretRef` is missing<br />OR a `\{\{NAME\}\}` placeholder has no<br />matching `spec.secrets[].as` entry. |  |  |
| `lastRendered` _[TeamLastRenderedStatus](#teamlastrenderedstatus)_ | LastRendered is the operator-side drift source of truth (Phase 3<br />D-01 / Phase 5 D-03). It records the post-substitution rendered<br />state that was last successfully applied to LiteLLM. The reconciler<br />compares the current desired-state hash against `lastRendered.hash`<br />to detect drift without querying the LiteLLM API on every reconcile. |  |  |


