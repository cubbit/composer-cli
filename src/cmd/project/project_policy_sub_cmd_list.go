package cmd_project

import (
	serviceproject "github.com/cubbit/composer-cli/v2/src/service/project"
	"github.com/cubbit/composer-cli/v2/utils"
	"github.com/spf13/cobra"
)

func NewProjectPolicySubCmdList(
	projectService serviceproject.ProjectServiceInterface,
) *cobra.Command {
	var projectPolicyListCmd = &cobra.Command{
		Use:     "list",
		Aliases: []string{"ls"},
		Short:   "List policies of a project",
		Long: `List the policies available in a project on behalf of the authenticated operator.

Examples:
   cubbit project policy list --tenant-id <tenant-id> --project <project-id>`,
		PreRunE: func(cmd *cobra.Command, args []string) error {
			if err := cmd.MarkFlagRequired("tenant-id"); err != nil {
				return err
			}

			return cmd.MarkFlagRequired("project")
		},
		Run: func(cmd *cobra.Command, args []string) {
			if err := projectService.ListPolicies(cmd, args); err != nil {
				utils.PrintErrorWithWriter(cmd.ErrOrStderr(), err)
			}
		},
	}

	projectPolicyListCmd.Flags().String("tenant-id", "", "ID of the tenant the project belongs to (required)")
	projectPolicyListCmd.Flags().String("project", "", "ID of the project (required)")

	return projectPolicyListCmd
}
