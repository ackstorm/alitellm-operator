// SPDX-License-Identifier: MIT

package providers

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
)

const providerTypeChatGPT = "chatgpt"

// chatgptCostMapPath is the connected LiteLLM's model cost map as it loaded
// it (catalog_only drops runtime entries). Public, no key. ChatGPT has no
// model-list API reachable without a user's subscription login, so the models
// that LiteLLM knows under its chatgpt provider are the inventory, and each
// one comes with the capabilities LiteLLM will apply.
const chatgptCostMapPath = "/public/litellm_model_cost_map?catalog_only=true"

// chatgptMaxBody caps the cost map read. It measured 5.2 MB in 2026-12; the
// 4 MB cap of the other providers is too small.
const chatgptMaxBody = 32 << 20

// chatgptProvider lists the cost map's `chatgpt/<id>` entries. baseURL is the
// LiteLLMConnection endpoint, set by the reconciler. No credential: the
// endpoint is public, and each child runs on the caller's own ChatGPT login.
type chatgptProvider struct {
	httpClient *http.Client
	baseURL    string
}

func newChatGPTImpl(ctx context.Context, cfg ProviderConfig) (Provider, error) {
	_ = ctx
	if cfg.BaseURL == "" {
		return nil, fmt.Errorf("chatgpt: no LiteLLM endpoint (LiteLLMConnection/default)")
	}
	if cfg.HTTPClient == nil {
		return nil, errNilHTTPClient
	}
	return &chatgptProvider{httpClient: cfg.HTTPClient, baseURL: cfg.BaseURL}, nil
}

func (p *chatgptProvider) Type() string { return providerTypeChatGPT }

// List returns one candidate per cost-map entry whose litellm_provider is
// "chatgpt", with ID = the key minus its "chatgpt/" prefix, sorted.
func (p *chatgptProvider) List(ctx context.Context) ([]Candidate, error) {
	endpoint := baseURLFor(providerTypeChatGPT, p.baseURL) + chatgptCostMapPath
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("chatgpt: build request: %w", err)
	}
	req.Header.Set("Accept", "application/json")

	resp, err := p.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("chatgpt: transport error: %w", err)
	}
	defer drainAndClose(resp.Body) // REL-04

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("chatgpt: fetch model cost map: status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, chatgptMaxBody))
	if err != nil {
		return nil, fmt.Errorf("chatgpt: read response: %w", err)
	}

	var decoded map[string]json.RawMessage
	if err := json.Unmarshal(body, &decoded); err != nil {
		return nil, fmt.Errorf("chatgpt: decode response: %w", err)
	}

	candidates := []Candidate{}
	for key, raw := range decoded {
		id, ok := strings.CutPrefix(key, providerTypeChatGPT+"/")
		if !ok || id == "" {
			continue
		}
		var entry struct {
			LitellmProvider string `json:"litellm_provider"`
		}
		if json.Unmarshal(raw, &entry) != nil || entry.LitellmProvider != providerTypeChatGPT {
			continue
		}
		candidates = append(candidates, Candidate{ID: id})
	}
	sort.Slice(candidates, func(i, j int) bool { return candidates[i].ID < candidates[j].ID })
	return candidates, nil
}
