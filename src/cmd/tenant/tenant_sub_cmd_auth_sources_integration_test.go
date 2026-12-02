package cmd_tenant

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"github.com/cubbit/composer-cli/v2/src/api"
	"github.com/cubbit/composer-cli/v2/src/configuration/configuration_handler"
	"github.com/cubbit/composer-cli/v2/src/configuration/configuration_models"
	servicetenant "github.com/cubbit/composer-cli/v2/src/service/tenant"
)

func newTestAuthSourcesConfig() *configuration_handler.MockConfigurationHandler {
	mockCfg := configuration_handler.NewMockConfigurationHandler()
	mockCfg.GetEndpointsFunc = func() (configuration_models.EndpointsV2, error) {
		return configuration_models.EndpointsV2{CH: "https://ch.example.com"}, nil
	}
	mockCfg.GetAPIKeyFunc = func() (string, error) {
		return "test-api-key", nil
	}
	mockCfg.GetOrganizationIDFunc = func() (string, error) {
		return "test-org-id", nil
	}
	return mockCfg
}

func authSourcesTenantFixture() *api.TenantV5DTO {
	cubbitProvider := []api.AccountAuthProvider{"cubbit"}
	oauthProviders := []api.OAuthProvider{{Name: "azure"}}
	samlProviders := []api.SamlProvider{{Name: "okta"}}

	return &api.TenantV5DTO{
		ID:   "tenant-123",
		Name: "Tenant",
		Settings: &api.TenantSettings{
			Account: &api.TenantSettingsAccount{
				EnabledAuthProviders: &cubbitProvider,
				OAuthProviders:       &oauthProviders,
				SamlProviders:        &samlProviders,
			},
		},
	}
}

func setupTenantAuthSourcesCommand(tenantService servicetenant.TenantServiceInterface) (*bytes.Buffer, func([]string) error) {
	commandOutput := new(bytes.Buffer)

	tenantCmd := NewTenantCmd(tenantService)
	tenantCmd.PersistentFlags().String("output", "human", "Output format")
	tenantCmd.PersistentFlags().Bool("quiet", false, "Quiet mode")
	tenantCmd.PersistentFlags().Bool("no-headers", false, "Suppress table headers")
	tenantCmd.SetOut(commandOutput)
	tenantCmd.SetErr(commandOutput)

	return commandOutput, func(args []string) error {
		tenantCmd.SetArgs(args)
		return tenantCmd.Execute()
	}
}

func TestTenantSubCmd_AuthSources_Integration_Success(t *testing.T) {
	mockCfg := newTestAuthSourcesConfig()

	mockTenantAPI := &api.MockTenantAPI{
		GetTenantV5Func: func(
			endpoints configuration_models.EndpointsV2,
			apiKey string,
			organizationID string,
			tenantID string,
		) (*api.TenantV5DTO, error) {
			if endpoints.CH != "https://ch.example.com" {
				t.Fatalf("expected CH endpoint, got %q", endpoints.CH)
			}
			if apiKey != "test-api-key" {
				t.Fatalf("expected api key, got %q", apiKey)
			}
			if organizationID != "test-org-id" || tenantID != "tenant-123" {
				t.Fatalf("unexpected tenant lookup: org=%q tenant=%q", organizationID, tenantID)
			}

			return authSourcesTenantFixture(), nil
		},
	}

	tenantService := servicetenant.NewTenantService(
		mockCfg,
		mockTenantAPI,
		&api.MockDomainAPI{},
		&api.MockGatewayAPI{},
		&api.MockProcessAPI{},
		&api.MockConnectionAPI{},
	)

	commandOutput, execute := setupTenantAuthSourcesCommand(tenantService)

	if err := execute([]string{"auth-sources", "tenant-123"}); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	expected := strings.TrimSpace(`
╭────────┬──────────┬──────╮
│ Source │ Provider │ Type │
├────────┼──────────┼──────┤
│ Cubbit │ -        │ -    │
│ SSO    │ azure    │ oidc │
│ SSO    │ okta     │ saml │
╰────────┴──────────┴──────╯
`)

	if strings.TrimSpace(commandOutput.String()) != expected {
		t.Fatalf("human output mismatch\nexpected:\n%s\nactual:\n%s", expected, commandOutput.String())
	}
}

func TestTenantSubCmd_AuthSources_Integration_NoSSO(t *testing.T) {
	mockCfg := newTestAuthSourcesConfig()

	mockTenantAPI := &api.MockTenantAPI{
		GetTenantV5Func: func(
			_ configuration_models.EndpointsV2,
			_ string,
			_ string,
			_ string,
		) (*api.TenantV5DTO, error) {
			return &api.TenantV5DTO{ID: "tenant-123"}, nil
		},
	}

	tenantService := servicetenant.NewTenantService(
		mockCfg,
		mockTenantAPI,
		&api.MockDomainAPI{},
		&api.MockGatewayAPI{},
		&api.MockProcessAPI{},
		&api.MockConnectionAPI{},
	)

	commandOutput, execute := setupTenantAuthSourcesCommand(tenantService)

	if err := execute([]string{"auth-sources", "tenant-123"}); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	expected := strings.TrimSpace(`
╭────────┬──────────┬──────╮
│ Source │ Provider │ Type │
├────────┼──────────┼──────┤
│ Cubbit │ -        │ -    │
╰────────┴──────────┴──────╯
`)
	if strings.TrimSpace(commandOutput.String()) != expected {
		t.Fatalf("expected %q, got %q", expected, commandOutput.String())
	}
}

func TestTenantSubCmd_AuthSources_Integration_JSON(t *testing.T) {
	mockCfg := newTestAuthSourcesConfig()

	mockTenantAPI := &api.MockTenantAPI{
		GetTenantV5Func: func(
			_ configuration_models.EndpointsV2,
			_ string,
			_ string,
			_ string,
		) (*api.TenantV5DTO, error) {
			return authSourcesTenantFixture(), nil
		},
	}

	tenantService := servicetenant.NewTenantService(
		mockCfg,
		mockTenantAPI,
		&api.MockDomainAPI{},
		&api.MockGatewayAPI{},
		&api.MockProcessAPI{},
		&api.MockConnectionAPI{},
	)

	commandOutput, execute := setupTenantAuthSourcesCommand(tenantService)

	if err := execute([]string{"auth-sources", "tenant-123", "--output", "json"}); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	expected := `{
  "cubbit": true,
  "sso": [
    {
      "name": "azure",
      "type": "oidc"
    },
    {
      "name": "okta",
      "type": "saml"
    }
  ]
}
`

	if commandOutput.String() != expected {
		t.Fatalf("JSON snapshot mismatch\nexpected:\n%s\nactual:\n%s", expected, commandOutput.String())
	}
}

func TestTenantSubCmd_AuthSources_Integration_Error(t *testing.T) {
	mockCfg := newTestAuthSourcesConfig()

	mockTenantAPI := &api.MockTenantAPI{
		GetTenantV5Func: func(
			_ configuration_models.EndpointsV2,
			_ string,
			_ string,
			_ string,
		) (*api.TenantV5DTO, error) {
			return nil, fmt.Errorf("tenant not found")
		},
	}

	tenantService := servicetenant.NewTenantService(
		mockCfg,
		mockTenantAPI,
		&api.MockDomainAPI{},
		&api.MockGatewayAPI{},
		&api.MockProcessAPI{},
		&api.MockConnectionAPI{},
	)

	commandOutput, execute := setupTenantAuthSourcesCommand(tenantService)

	if err := execute([]string{"auth-sources", "tenant-123"}); err != nil {
		t.Fatalf("expected no error from Execute (Run prints errors), got %v", err)
	}

	expected := "ERR failed to load tenant: tenant not found"
	if strings.TrimSpace(commandOutput.String()) != expected {
		t.Fatalf("expected %q, got %q", expected, commandOutput.String())
	}
}
