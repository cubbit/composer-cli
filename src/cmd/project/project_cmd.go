package cmd_project

import (
	serviceproject "github.com/cubbit/composer-cli/v2/src/service/project"
	"github.com/spf13/cobra"
)

func NewProjectCmd(
	projectService serviceproject.ProjectServiceInterface,
) *cobra.Command {
	var projectCmd = &cobra.Command{
		Use:     "project",
		Aliases: []string{"projects"},
		Short:   "Execute commands in project sections",
	}

	projectCreateCmd := NewProjectSubCmdCreate(projectService)
	projectCmd.AddCommand(projectCreateCmd)

	projectUserCmd := NewProjectUserCmd(projectService)
	projectCmd.AddCommand(projectUserCmd)

	projectPolicyCmd := NewProjectPolicyCmd(projectService)
	projectCmd.AddCommand(projectPolicyCmd)

	return projectCmd
}
