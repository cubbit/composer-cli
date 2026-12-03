package cmd_project

import (
	serviceproject "github.com/cubbit/composer-cli/v2/src/service/project"
	"github.com/spf13/cobra"
)

func NewProjectPolicyCmd(
	projectService serviceproject.ProjectServiceInterface,
) *cobra.Command {
	var projectPolicyCmd = &cobra.Command{
		Use:     "policy",
		Aliases: []string{"policies"},
		Short:   "Manage policies in a project",
	}

	projectPolicyCmd.AddCommand(NewProjectPolicySubCmdList(projectService))

	return projectPolicyCmd
}
