package cmd_tenant

import (
	"fmt"

	servicetenant "github.com/cubbit/composer-cli/v2/src/service/tenant"
	"github.com/cubbit/composer-cli/v2/utils"
	"github.com/spf13/cobra"
)

func NewTenantSubCmdAuthSources(
	tenantService servicetenant.TenantServiceInterface,
) *cobra.Command {
	var tenantAuthSourcesCmd = &cobra.Command{
		Use:   "auth-sources <TENANT_ID>",
		Short: "Show the authentication sources configured for a tenant",
		Long: `Show the authentication sources available for a tenant's project users.

Use this before "project user invite" to know whether SSO can be used and
which provider names are valid.

Examples:
  cubbit tenant auth-sources <tenant-id>`,
		Args: func(cmd *cobra.Command, args []string) error {
			if len(args) != 1 {
				return fmt.Errorf("accepts 1 arg(s), received %d", len(args))
			}
			return nil
		},
		Run: func(cmd *cobra.Command, args []string) {
			if err := tenantService.AuthSources(cmd, args); err != nil {
				utils.PrintErrorWithWriter(cmd.ErrOrStderr(), err)
			}
		},
	}

	return tenantAuthSourcesCmd
}
