package cmd_project

import (
	serviceproject "github.com/cubbit/composer-cli/v2/src/service/project"
	"github.com/cubbit/composer-cli/v2/utils"
	"github.com/spf13/cobra"
)

func NewProjectSubCmdCreate(
	projectService serviceproject.ProjectServiceInterface,
) *cobra.Command {
	var projectCreateCmd = &cobra.Command{
		Use:     "create",
		Aliases: []string{"new"},
		Short:   "Create a new project for a tenant",
		Long: `Create a new project for a tenant on behalf of the authenticated operator.
Examples:
   # Create a project
   cubbit project create --tenant-id <tenant-id> --name "My Project"

   # Create a project with a description
   cubbit project create --tenant-id <tenant-id> --name "My Project" --description "Production project"`,
		PreRunE: func(cmd *cobra.Command, args []string) error {
			if err := cmd.MarkFlagRequired("tenant-id"); err != nil {
				return err
			}

			return cmd.MarkFlagRequired("name")
		},
		Run: func(cmd *cobra.Command, args []string) {
			if err := projectService.Create(cmd, args); err != nil {
				utils.PrintErrorWithWriter(cmd.ErrOrStderr(), err)
			}
		},
	}

	projectCreateCmd.Flags().String("tenant-id", "", "ID of the tenant the project belongs to (required)")
	projectCreateCmd.Flags().String("name", "", "Name of the project (required)")
	projectCreateCmd.Flags().String("description", "", "Optional description of the project")
	projectCreateCmd.Flags().String("image-url", "", "Optional URL of the project image")

	return projectCreateCmd
}
