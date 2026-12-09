// SPDX-License-Identifier: MIT

package app

import "testing"

func TestValidateWatchNamespace(t *testing.T) {
	tests := []struct {
		name    string
		ns      string
		wantErr bool
	}{
		{"single valid", "litellm-system", false},
		{"default", "default", false},
		{"comma list rejected", "ns1,ns2", true},
		{"space list rejected", "ns1 ns2", true},
		{"empty rejected", "", true},
		{"uppercase rejected", "NS", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateWatchNamespace(tt.ns)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateWatchNamespace(%q) err=%v, wantErr=%v", tt.ns, err, tt.wantErr)
			}
		})
	}
}
