package cmd_project

import (
	serviceproject "github.com/cubbit/composer-cli/v2/src/service/project"
	"github.com/cubbit/composer-cli/v2/utils"
	"github.com/spf13/cobra"
)

func NewProjectUserSubCmdList(
	projectService serviceproject.ProjectServiceInterface,
) *cobra.Command {
	var projectUserListCmd = &cobra.Command{
		Use:     "list",
		Aliases: []string{"ls"},
		Short:   "List users of a project",
		Long: `List the non-root users of a project on behalf of the authenticated operator.

Examples:
   # List the users of a project
   cubbit project user list --tenant-id <tenant-id> --project <project-id>`,
		PreRunE: func(cmd *cobra.Command, args []string) error {
			if err := cmd.MarkFlagRequired("tenant-id"); err != nil {
				return err
			}

			return cmd.MarkFlagRequired("project")
		},
		Run: func(cmd *cobra.Command, args []string) {
			if err := projectService.ListUsers(cmd, args); err != nil {
				utils.PrintErrorWithWriter(cmd.ErrOrStderr(), err)
			}
		},
	}

	projectUserListCmd.Flags().String("tenant-id", "", "ID of the tenant the project belongs to (required)")
	projectUserListCmd.Flags().String("project", "", "ID of the project (required)")

	return projectUserListCmd
}
