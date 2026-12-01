// SPDX-License-Identifier: MIT

package providers

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestChatGPT_ListsChatGPTEntries(t *testing.T) {
	var gotPath, gotQuery, gotAuth string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotQuery = r.URL.RawQuery
		gotAuth = r.Header.Get("Authorization")
		_, _ = w.Write([]byte(`{
			"sample_spec": {"litellm_provider": "one of https://docs.litellm.ai/docs/providers"},
			"chatgpt/gpt-6.2-sol": {"litellm_provider": "chatgpt", "mode": "responses"},
			"chatgpt/gpt-6.2-astra": {"litellm_provider": "chatgpt"},
			"chatgpt/not-chatgpt": {"litellm_provider": "openai"},
			"gpt-6.2-sol": {"litellm_provider": "openai"},
			"chatgpt/": {"litellm_provider": "chatgpt"},
			"chatgpt/odd": "not an object"
		}`))
	}))
	defer srv.Close()

	p, err := newChatGPTImpl(context.Background(), ProviderConfig{Type: "chatgpt", BaseURL: srv.URL, HTTPClient: srv.Client()})
	if err != nil {
		t.Fatalf("newChatGPTImpl err: %v", err)
	}
	if got := p.Type(); got != "chatgpt" {
		t.Fatalf("Type() = %q; want chatgpt", got)
	}
	cands, err := p.List(context.Background())
	if err != nil {
		t.Fatalf("List err: %v", err)
	}
	if gotPath != "/public/litellm_model_cost_map" || gotQuery != "catalog_only=true" {
		t.Errorf("request = %s?%s; want /public/litellm_model_cost_map?catalog_only=true", gotPath, gotQuery)
	}
	if gotAuth != "" {
		t.Errorf("Authorization must be unset; got %q", gotAuth)
	}
	want := []string{"gpt-6.2-astra", "gpt-6.2-sol"}
	if len(cands) != len(want) {
		t.Fatalf("got %+v; want IDs %v", cands, want)
	}
	for i, id := range want {
		if cands[i].ID != id {
			t.Errorf("cands[%d].ID = %q; want %q", i, cands[i].ID, id)
		}
	}
}

func TestChatGPT_ErrorStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()

	p, _ := newChatGPTImpl(context.Background(), ProviderConfig{BaseURL: srv.URL, HTTPClient: srv.Client()})
	if _, err := p.List(context.Background()); err == nil {
		t.Fatal("List on 404: want error, got nil")
	}
}

func TestChatGPT_ConstructorNeedsEndpointAndClient(t *testing.T) {
	if _, err := newChatGPTImpl(context.Background(), ProviderConfig{HTTPClient: http.DefaultClient}); err == nil {
		t.Error("want error for empty BaseURL")
	}
	if _, err := newChatGPTImpl(context.Background(), ProviderConfig{BaseURL: "http://litellm:4000"}); err == nil {
		t.Error("want error for nil HTTPClient")
	}
}
