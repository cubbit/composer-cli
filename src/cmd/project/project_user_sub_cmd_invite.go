package cmd_project

import (
	serviceproject "github.com/cubbit/composer-cli/v2/src/service/project"
	"github.com/cubbit/composer-cli/v2/utils"
	"github.com/spf13/cobra"
)

func NewProjectUserSubCmdInvite(
	projectService serviceproject.ProjectServiceInterface,
) *cobra.Command {
	var projectUserInviteCmd = &cobra.Command{
		Use:     "invite",
		Aliases: []string{"add"},
		Short:   "Invite a user to a project",
		Long: `Invite a user to a project on behalf of the authenticated operator.

The invited user must accept the invitation email before the project user becomes
active, unless --use-invitation=false is passed, which provisions the user as
active immediately.

The assignable project policies are referenced by id. List them first with
"cubbit project policy list". Use --source oidc or --source saml together with
--sso-provider for SSO accounts (see "cubbit tenant auth-sources").

Examples:
   # Invite a Cubbit user with a project policy
   cubbit project user invite --tenant-id <tenant-id> --project <project-id> \
     --email user@example.com --username jdoe --policy-id <policy-id>

   # Invite an OIDC user with multiple project policies
   cubbit project user invite --tenant-id <tenant-id> --project <project-id> \
     --email user@example.com --username jdoe \
     --source oidc --sso-provider azure \
     --policy-id <policy-id> --policy-id <policy-id>

   # Provision an active project user without an invitation email
   cubbit project user invite --tenant-id <tenant-id> --project <project-id> \
     --email user@example.com --username jdoe \
     --policy-id <policy-id> --use-invitation=false`,
		PreRunE: func(cmd *cobra.Command, args []string) error {
			for _, flag := range []string{"tenant-id", "project", "email", "username", "policy-id"} {
				if err := cmd.MarkFlagRequired(flag); err != nil {
					return err
				}
			}

			return nil
		},
		Run: func(cmd *cobra.Command, args []string) {
			if err := projectService.InviteUser(cmd, args); err != nil {
				utils.PrintErrorWithWriter(cmd.ErrOrStderr(), err)
			}
		},
	}

	projectUserInviteCmd.Flags().String("tenant-id", "", "ID of the tenant the project belongs to (required)")
	projectUserInviteCmd.Flags().String("project", "", "ID of the project (required)")
	projectUserInviteCmd.Flags().String("email", "", "Email address of the invitee (required)")
	projectUserInviteCmd.Flags().String("username", "", "Username for the project user (required)")
	projectUserInviteCmd.Flags().String("source", "cubbit", "Authentication source: cubbit, oidc or saml")
	projectUserInviteCmd.Flags().StringArray("policy-id", []string{}, "ID of a project policy to apply (repeatable, required)")
	projectUserInviteCmd.Flags().String("sso-provider", "", "SSO provider name (required when --source is oidc or saml)")
	projectUserInviteCmd.Flags().Bool("use-invitation", true, "Require the invited user to accept the invitation email before activation")

	return projectUserInviteCmd
}
