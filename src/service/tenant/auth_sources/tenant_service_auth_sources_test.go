package auth_sources

import (
	"bytes"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	api "github.com/cubbit/composer-cli/v2/src/api"
	"github.com/cubbit/composer-cli/v2/src/configuration/configuration_handler"
)

func TestBuildAuthSources(t *testing.T) {
	oauthProviders := []api.OAuthProvider{{Name: "azure"}}
	samlProviders := []api.SamlProvider{{Name: "okta"}}
	cubbitProvider := []api.AccountAuthProvider{"cubbit"}

	tenant := &api.TenantV5DTO{
		ID: "tenant-1",
		Settings: &api.TenantSettings{
			Account: &api.TenantSettingsAccount{
				EnabledAuthProviders: &cubbitProvider,
				OAuthProviders:       &oauthProviders,
				SamlProviders:        &samlProviders,
			},
		},
	}

	sources := BuildAuthSources(tenant)

	if !sources.Cubbit {
		t.Fatal("expected cubbit to be enabled")
	}

	if len(sources.SSO) != 2 {
		t.Fatalf("expected 2 SSO providers, got %d", len(sources.SSO))
	}

	if sources.SSO[0].Name != "azure" || sources.SSO[0].Type != "oidc" {
		t.Fatalf("unexpected oidc provider: %+v", sources.SSO[0])
	}

	if sources.SSO[1].Name != "okta" || sources.SSO[1].Type != "saml" {
		t.Fatalf("unexpected saml provider: %+v", sources.SSO[1])
	}
}

func TestPrintAuthSources(t *testing.T) {
	cmd := &cobra.Command{}
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)

	sources := AuthSources{
		Cubbit: true,
		SSO:    []AuthSourceOption{{Name: "azure", Type: "oidc"}},
	}

	handler := configuration_handler.NewMockConfigurationHandler()

	cmd.Flags().Bool("no-headers", false, "Suppress table headers")

	if err := PrintAuthSources(cmd, handler, sources); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	expected := `╭────────┬──────────┬──────╮
│ Source │ Provider │ Type │
├────────┼──────────┼──────┤
│ Cubbit │ -        │ -    │
│ SSO    │ azure    │ oidc │
╰────────┴──────────┴──────╯
`
	if buf.String() != expected {
		t.Fatalf("expected %q, got %q", expected, buf.String())
	}

	if !strings.Contains(buf.String(), "Source") {
		t.Fatal("expected the table header to be shown by default")
	}
}

func TestPrintAuthSourcesNoHeaders(t *testing.T) {
	cmd := &cobra.Command{}
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.Flags().Bool("no-headers", true, "Suppress table headers")

	sources := AuthSources{
		Cubbit: true,
		SSO:    []AuthSourceOption{{Name: "azure", Type: "oidc"}},
	}

	handler := configuration_handler.NewMockConfigurationHandler()

	if err := PrintAuthSources(cmd, handler, sources); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if strings.Contains(buf.String(), "Source") {
		t.Fatalf("expected the --no-headers flag to suppress the header, got %q", buf.String())
	}
}
