package project

import (
	"strings"
	"testing"
)

func TestParseAuthSource(t *testing.T) {
	tests := []struct {
		name    string
		value   string
		want    string
		wantErr string
	}{
		{name: "cubbit", value: "cubbit", want: "cubbit"},
		{name: "cubbit case insensitive", value: "  Cubbit ", want: "cubbit"},
		{name: "oidc", value: "oidc", want: "oidc"},
		{name: "saml", value: "saml", want: "saml"},
		{name: "empty is rejected", value: "", wantErr: "invalid --source"},
		{name: "blank is rejected", value: "   ", wantErr: "invalid --source"},
		{name: "sso is rejected with hint", value: "sso", wantErr: "SSO must be specified as oidc or saml"},
		{name: "unknown is rejected", value: "ldap", wantErr: "allowed values are cubbit, oidc and saml"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseAuthSource(tt.value)

			if tt.wantErr != "" {
				if err == nil {
					t.Fatalf("expected an error for %q, got %q", tt.value, got)
				}
				if !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("error %q does not contain %q", err.Error(), tt.wantErr)
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error for %q: %v", tt.value, err)
			}
			if got != tt.want {
				t.Fatalf("parseAuthSource(%q) = %q, want %q", tt.value, got, tt.want)
			}
		})
	}
}
