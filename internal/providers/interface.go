// SPDX-License-Identifier: MIT

package providers

import (
	"context"
	"fmt"
	"net/http"

	awsv2 "github.com/aws/aws-sdk-go-v2/aws"
	apiextensionsv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

// Candidate is the provider-returned model identity. ID is the raw,
// unnormalized provider string — Discovery uses ID to build
// spec.params.model = "<litellm-provider>/<ID>" verbatim per MDISC-10.
// DisplayName is informational (provider-side human label, e.g.
// "Claude 3.5 Sonnet").
//
// ModelID and Params carry per-candidate routing the reconciler cannot
// derive from spec alone. ModelID, when set, replaces ID in
// spec.params.model (a Bedrock inference profile ID) while ID keeps
// naming the child, so the child name is stable if the routing changes.
// Params are overlaid onto the child's spec.params unless the user set the
// same key (e.g. Bedrock aws_region_name = the region the model was found
// in). Neither field may carry credential material (MDISC-15).
//
// Info is per-model metadata the provider read upstream through
// spec.infoFrom, as LiteLLM model_info keys. The reconciler merges it under
// the Discovery's spec.info: a key the user set there wins. Never a price key
// (see infoFromModel).
type Candidate struct {
	ID          string
	DisplayName string
	ModelID     string
	Params      map[string]string
	Info        map[string]any
}

// Provider is the uniform contract for one upstream model source.
// Implementations live in this package (one file each); the reconciler
// constructs them via the registry keyed on spec.type and never
// type-switches on the concrete provider.
type Provider interface {
	// Type returns the spec.type enum literal:
	// "a2a"|"anthropic"|"bedrock"|"chatgpt"|"elevenlabs"|"gemini"|"kubeai"|"openai"|"vertex".
	// The reconciler uses this only for metrics labels — branching on
	// it is the D-01 anti-pattern this package exists to prevent.
	Type() string

	// List performs one upstream call and returns the model inventory
	// as a slice of Candidate values. Implementations MUST:
	// - drain+close any *http.Response body (REL-04).
	// - cap response reads with io.LimitReader (4MB, PATTERNS.md L277).
	// - return *ProviderAuthError for 401/403 / AWS auth failures.
	// - return plain wrapped error for 5xx / network / decode errors.
	// - NEVER include request headers, response body, or credential
	// material in returned error strings (§9.1 / MDISC-15).
	List(ctx context.Context) ([]Candidate, error)
}

// ProviderConfig is the resolved input to a constructor. The Discovery
// reconciler builds this from the ModelDiscovery CR
// (BaseURL, Region) + the credentials Secret (APIKey, AWSCreds) + the
// manager-owned HTTPClient (D-02).
//
// Constructor responsibilities (per provider):
// - anthropic: requires APIKey, HTTPClient. BaseURL CEL-forbidden in
// production (test-only override via SetTestBaseURL).
// - gemini: requires APIKey, HTTPClient. BaseURL CEL-forbidden.
// - elevenlabs: requires APIKey, HTTPClient. BaseURL CEL-forbidden in
// production (test-only override via SetTestBaseURL / cfg.BaseURL).
// - openai: requires APIKey, HTTPClient. BaseURL optional (used by
// OpenAI-compatible providers — Together, vLLM, Groq, OpenRouter).
// - kubeai: requires HTTPClient + BaseURL (CEL-required). APIKey
// optional. (Filled by.)
// - vertex: requires Region (location), VertexCredentials, HTTPClient.
// Token exchange + listing both use HTTPClient.
// - bedrock: requires Regions. AWSCreds optional — nil falls through
// to default credential chain. HTTPClient is unused (aws-sdk-go-v2
// constructs its own internal transport). (Filled by.)
type ProviderConfig struct {
	// Type is the spec.type enum value. The Registry uses this to
	// dispatch; constructors read it only for metrics / error context.
	Type string

	// BaseURL is the user-supplied upstream URL. Empty for
	// anthropic/gemini/bedrock (CEL-forbidden); optional for openai;
	// required for kubeai.
	BaseURL string

	// Region is spec.region: the Vertex location (eu, us, global,
	// europe-west1, …) for vertex; unused by the other types.
	Region string

	// Regions is spec.regions: the ordered AWS regions bedrock lists.
	// Earlier regions win on a duplicate child name (resolved by the
	// reconciler).
	Regions []string

	// InferenceProfiles is spec.inferenceProfiles: ordered geography
	// prefixes (eu, us, apac, global, …) bedrock may route through when a
	// model has no in-region ON_DEMAND support. Empty disables profiles.
	InferenceProfiles []string

	// APIKey is the resolved string from spec.credentialsSecretRef.
	// Required for anthropic/gemini/openai; optional for kubeai;
	// unused by bedrock.
	APIKey string

	// AWSCreds is the resolved static AWS credentials for bedrock
	// (nil → fall through to default chain — IRSA / env / EC2
	// instance profile / EKS Pod Identity). Per D-05.
	AWSCreds *awsv2.Credentials

	// VertexCredentials is the service-account JSON key (Secret key
	// VERTEX_CREDENTIALS) for vertex. The provider reads client_email,
	// private_key and project_id; project_id (not secret) reaches the child
	// as vertex_project, the rest never leaves the provider (MDISC-15).
	VertexCredentials []byte

	// InfoFrom is spec.infoFrom: LiteLLM model_info key → path into one
	// data[] entry of GET /models. Read by the OpenAI-compatible providers
	// (openai, kubeai); CEL forbids it elsewhere.
	InfoFrom map[string]string

	// InfoValues is spec.infoValues: per model_info key, a text value read
	// through InfoFrom → the value to write instead.
	InfoValues map[string]map[string]apiextensionsv1.JSON

	// HTTPClient is the manager-owned shared *http.Client (per D-02:
	// 10s total-request Timeout, 30s Transport.IdleConnTimeout — see
	// cmd/main.go). Used by all HTTP providers (anthropic, gemini,
	// openai, kubeai). NOT used by bedrock.
	HTTPClient *http.Client

	// Reader and Namespace are used only by the a2a provider, which lists
	// LiteLLMA2AAgent CRs instead of calling an upstream. The reconciler sets
	// them for spec.type=a2a; every HTTP provider ignores them.
	Reader    client.Reader
	Namespace string
}

// ProviderAuthError is returned when the upstream rejects credentials
// (HTTP 401/403, or AWS AccessDenied/InvalidSignature/ExpiredToken).
// The reconciler maps this to: SourceReachable=False, reason=AuthFailed
// (MDISC-19 / spec §6.3 lines 830-835). Distinct from a generic error
// (which maps to reason=Unreachable).
//
// Implementations MUST sanitize the underlying error of credential
// material before wrapping (§9.1 — AWS error strings can carry
// signature fragments; HTTP 401/403 response bodies can echo the key
// in their error.message field). The Cause is rendered via fmt.Errorf
// "%v" verbatim, so the provider's sanitation is load-bearing.
type ProviderAuthError struct {
	// Provider is the spec.type value of the failing provider. The
	// reconciler labels this onto AuthFailed-classified metrics.
	Provider string

	// Cause is the sanitized underlying error. errors.Unwrap returns
	// this verbatim so callers can chain errors.As / errors.Is.
	Cause error
}

// Error returns the templated format
//
//	"providers: <provider> auth failed: <cause>"
//
// The reconciler surfaces this into status.conditions[].message; the
// format MUST NOT include credential material (the provider sanitizes
// Cause before wrapping per §9.1).
func (e *ProviderAuthError) Error() string {
	return fmt.Sprintf("providers: %s auth failed: %v", e.Provider, e.Cause)
}

// Unwrap returns the sanitized Cause so callers can chain errors.Is /
// errors.As against sentinel error values.
func (e *ProviderAuthError) Unwrap() error { return e.Cause }
