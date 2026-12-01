package cmd_domain

import (
	"github.com/cubbit/composer-cli/v2/src/service"
	"github.com/cubbit/composer-cli/v2/utils"
	"github.com/spf13/cobra"
)

func NewDomainSubCmdDelete(
	domainService service.DomainServiceInterface,
) *cobra.Command {
	domainDeleteCmd := &cobra.Command{
		Use:     "delete --domain-id DOMAIN_ID [--dry-run]",
		Aliases: []string{"rm"},
		Short:   "Delete a domain",
		Long: `Delete a domain of the active organization.

A domain referenced by at least one tenant connection cannot be deleted; the command
reports the blocking connections. Use the list command to find the domain ID.

With --dry-run the deletion is evaluated without being performed: the command reports
whether the domain can be deleted and, when it cannot, the tenant connections
referencing it.

Examples:
  ds3-composer domain delete --domain-id <domain-id>
  ds3-composer domain delete --domain-id <domain-id> --dry-run`,
		Args: cobra.NoArgs,
		Run: func(cmd *cobra.Command, args []string) {
			if err := domainService.Delete(cmd, args); err != nil {
				utils.PrintErrorWithWriter(cmd.ErrOrStderr(), err)
			}
		},
	}

	domainDeleteCmd.Flags().String("domain-id", "", "ID of the domain to delete (required)")
	_ = domainDeleteCmd.MarkFlagRequired("domain-id")
	domainDeleteCmd.Flags().Bool("dry-run", false, "Check whether the domain can be deleted without performing the deletion")

	return domainDeleteCmd
}
