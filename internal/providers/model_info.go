// SPDX-License-Identifier: MIT

package providers

import (
	"encoding/json"
	"slices"
	"strings"

	apiextensionsv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
)

// infoFromModel maps one data[] entry of GET /models onto LiteLLM model_info
// keys through spec.infoFrom (key → path). A path is dotted field names
// (`top_provider.max_completion_tokens`: the value, copied as is) and may end
// in `[v]` (`architecture.input_modalities[image]`: true when that list holds
// v). A missing or null field, or an empty list, writes nothing, so LiteLLM's
// own cost-map value stands.
//
// It never writes a price key: a price in model_info makes LiteLLM bill
// tokens at that rate instead of the cost the gateway reports per response
// (owner decision, 2026-12-04). CEL rejects such keys at admission;
// isPriceKey drops them here too, in case the installed CRD predates the rule.
//
// infoValues (spec.infoValues) then translates a text value per key, e.g.
// "language" → "completion" or "yes" → true. A value with no entry is kept.
func infoFromModel(m map[string]any, infoFrom map[string]string, infoValues map[string]map[string]apiextensionsv1.JSON) map[string]any {
	info := map[string]any{}
	for key, path := range infoFrom {
		if isPriceKey(key) {
			continue
		}
		v, ok := lookupPath(m, path)
		if !ok {
			continue
		}
		if s, isText := v.(string); isText {
			if to, found := infoValues[key][s]; found {
				if err := json.Unmarshal(to.Raw, &v); err != nil || v == nil {
					continue
				}
			}
		}
		info[key] = v
	}
	if len(info) == 0 {
		return nil
	}
	return info
}

// isPriceKey reports whether a model_info key carries a price. Every key in
// LiteLLM's _MODEL_INFO_CUSTOM_PRICING_KEYS names a cost, except
// tiered_pricing.
func isPriceKey(key string) bool {
	return strings.Contains(key, "cost") || strings.Contains(key, "pricing")
}

func lookupPath(m map[string]any, path string) (any, bool) {
	path, want, contains := strings.Cut(path, "[")
	var v any = m
	for _, field := range strings.Split(path, ".") {
		obj, ok := v.(map[string]any)
		if !ok {
			return nil, false
		}
		v = obj[field]
	}
	if v == nil {
		return nil, false
	}
	if !contains {
		return v, true
	}
	list, ok := v.([]any)
	if !ok || len(list) == 0 {
		return nil, false
	}
	return slices.Contains(list, any(strings.TrimSuffix(want, "]"))), true
}
