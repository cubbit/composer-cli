package cmd_project

import (
	serviceproject "github.com/cubbit/composer-cli/v2/src/service/project"
	"github.com/spf13/cobra"
)

func NewProjectUserCmd(
	projectService serviceproject.ProjectServiceInterface,
) *cobra.Command {
	var projectUserCmd = &cobra.Command{
		Use:     "user",
		Aliases: []string{"users"},
		Short:   "Manage users in a project",
	}

	projectUserCmd.AddCommand(NewProjectUserSubCmdList(projectService))
	projectUserCmd.AddCommand(NewProjectUserSubCmdInvite(projectService))

	return projectUserCmd
}
