package cmd_tenant

import (
	servicetenant "github.com/cubbit/composer-cli/v2/src/service/tenant"
	"testing"
)

func TestTenantSubCmd_AuthSources_Structure_Wiring(t *testing.T) {
	tenantCmd := NewTenantCmd(servicetenant.NewTenantServiceMock())

	authSourcesCmd, _, err := tenantCmd.Find([]string{"auth-sources"})
	if err != nil {
		t.Fatalf("expected auth-sources subcommand to be registered, got %v", err)
	}

	if authSourcesCmd.Use != "auth-sources <TENANT_ID>" {
		t.Fatalf("unexpected use %q", authSourcesCmd.Use)
	}

	if err := authSourcesCmd.Args(authSourcesCmd, nil); err == nil {
		t.Fatal("expected error when tenant ID is missing")
	}
}
