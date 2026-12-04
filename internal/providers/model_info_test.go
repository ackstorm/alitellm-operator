// SPDX-License-Identifier: MIT

package providers

import (
	"context"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	apiextensionsv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
)

// openrouterModels is a trimmed copy of OpenRouter's GET /models
// (2026-12-04): an image+video model with pricing, a text-only model whose
// max_completion_tokens is null, and an entry with no metadata at all.
const openrouterModels = `{"data":[
 {"id":"z-ai/glm-5.3-flash","context_length":1048576,
  "architecture":{"input_modalities":["text","image","video"],"output_modalities":["text"]},
  "pricing":{"prompt":"0.0000014","completion":"0.0000044","input_cache_read":"0.00000026"},
  "top_provider":{"context_length":1048576,"max_completion_tokens":943718},
  "supported_parameters":["max_tokens","reasoning","tools","tool_choice"]},
 {"id":"z-ai/glm-5.3","context_length":1048576,
  "architecture":{"input_modalities":["text"]},
  "pricing":{"prompt":"0.000001","completion":"0.000003"},
  "top_provider":{"context_length":1048576,"max_completion_tokens":null},
  "supported_parameters":["reasoning","tools"]},
 {"id":"plain-openai-shape","object":"model"}
]}`

// openrouterInfoFrom is the mapping the prod OpenRouter Discovery declares.
var openrouterInfoFrom = map[string]string{
	"max_input_tokens":          "context_length",
	"max_output_tokens":         "top_provider.max_completion_tokens",
	"supports_vision":           "architecture.input_modalities[image]",
	"supports_video_input":      "architecture.input_modalities[video]",
	"supports_audio_input":      "architecture.input_modalities[audio]",
	"supports_pdf_input":        "architecture.input_modalities[file]",
	"supports_reasoning":        "supported_parameters[reasoning]",
	"supports_function_calling": "supported_parameters[tools]",
}

func listOpenRouter(t *testing.T, infoFrom map[string]string) []Candidate {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(openrouterModels))
	}))
	t.Cleanup(srv.Close)
	p, err := newOpenAIImpl(context.Background(), ProviderConfig{
		Type: "openai", APIKey: canaryOpenAIKey, BaseURL: srv.URL, HTTPClient: srv.Client(), InfoFrom: infoFrom,
	})
	if err != nil {
		t.Fatalf("newOpenAIImpl: %v", err)
	}
	cands, err := p.List(context.Background())
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	return cands
}

func TestOpenAI_InfoFrom(t *testing.T) {
	cands := listOpenRouter(t, openrouterInfoFrom)
	vision := map[string]any{
		"max_input_tokens":          float64(1048576),
		"max_output_tokens":         float64(943718),
		"supports_vision":           true,
		"supports_video_input":      true,
		"supports_audio_input":      false,
		"supports_pdf_input":        false,
		"supports_reasoning":        true,
		"supports_function_calling": true,
	}
	// null max_completion_tokens → no max_output_tokens key
	text := map[string]any{
		"max_input_tokens":          float64(1048576),
		"supports_vision":           false,
		"supports_video_input":      false,
		"supports_audio_input":      false,
		"supports_pdf_input":        false,
		"supports_reasoning":        true,
		"supports_function_calling": true,
	}
	// no metadata → no Info, LiteLLM's cost map stands
	want := []map[string]any{vision, text, nil}
	if len(cands) != len(want) {
		t.Fatalf("got %d candidates; want %d", len(cands), len(want))
	}
	for i, c := range cands {
		if !reflect.DeepEqual(c.Info, want[i]) {
			t.Errorf("%s Info = %v; want %v", c.ID, c.Info, want[i])
		}
	}
}

// TestOpenAI_InfoFrom_Absent: no spec.infoFrom → no Info, as before.
func TestOpenAI_InfoFrom_Absent(t *testing.T) {
	for _, c := range listOpenRouter(t, nil) {
		if c.Info != nil {
			t.Errorf("%s Info = %v; want nil", c.ID, c.Info)
		}
	}
}

// TestOpenAI_InfoFrom_NoPriceKeys: a price in model_info makes LiteLLM bill
// tokens at that rate instead of the cost the gateway reports, so a price
// key never reaches Candidate.Info, even when spec.infoFrom asks for one
// (an installed CRD older than the CEL rule).
func TestOpenAI_InfoFrom_NoPriceKeys(t *testing.T) {
	cands := listOpenRouter(t, map[string]string{
		"input_cost_per_token":        "pricing.prompt",
		"output_cost_per_token":       "pricing.completion",
		"cache_read_input_token_cost": "pricing.input_cache_read",
		"tiered_pricing":              "pricing",
		"max_input_tokens":            "context_length",
	})
	for _, c := range cands {
		for k := range c.Info {
			if isPriceKey(k) {
				t.Errorf("%s: price key %q reached Info", c.ID, k)
			}
		}
	}
	if cands[0].Info["max_input_tokens"] != float64(1048576) {
		t.Errorf("non-price key dropped: %v", cands[0].Info)
	}
}

// TestInfoFromModel_InfoValues: spec.infoValues translates a text value per
// key, to text or to a real boolean. A value with no entry, and a value that
// is not text, are written as is.
func TestInfoFromModel_InfoValues(t *testing.T) {
	m := map[string]any{
		"kind":     "language",
		"features": map[string]any{"vision": "si", "reasoning": "no", "audio": "quizas"},
		"limits":   map[string]any{"context": float64(131072)},
	}
	infoFrom := map[string]string{
		"mode":                 "kind",
		"supports_vision":      "features.vision",
		"supports_reasoning":   "features.reasoning",
		"supports_audio_input": "features.audio",
		"max_input_tokens":     "limits.context",
	}
	yesNo := map[string]apiextensionsv1.JSON{
		"si": {Raw: []byte(`true`)},
		"no": {Raw: []byte(`false`)},
	}
	infoValues := map[string]map[string]apiextensionsv1.JSON{
		"mode":                 {"language": {Raw: []byte(`"completion"`)}},
		"supports_vision":      yesNo,
		"supports_reasoning":   yesNo,
		"supports_audio_input": yesNo,
		"max_input_tokens":     {"131072": {Raw: []byte(`1`)}},
	}
	want := map[string]any{
		"mode":                 "completion",
		"supports_vision":      true,
		"supports_reasoning":   false,
		"supports_audio_input": "quizas",
		"max_input_tokens":     float64(131072),
	}
	if got := infoFromModel(m, infoFrom, infoValues); !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}
