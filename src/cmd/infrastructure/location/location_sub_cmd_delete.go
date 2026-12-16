package cmd_location

import (
	"fmt"

	"github.com/cubbit/composer-cli/v2/src/service"
	"github.com/cubbit/composer-cli/v2/utils"
	"github.com/spf13/cobra"
)

func NewLocationSubCmdDelete(
	locationServiceFn service.LocationServiceInterface,
) *cobra.Command {
	var locationDeleteCmd = &cobra.Command{
		Use:     "delete",
		Aliases: []string{"rm"},
		Short:   "Delete a location",
		Long: `Delete an infrastructure location.

The deletion is asynchronous: the command starts it and waits for the process to complete.
A location can only be deleted when no gateway or swarm is deployed on it.

Examples:
  ds3-composer infrastructure location delete --cluster-id <id>
  ds3-composer infrastructure location delete --cluster-id <id> --dry-run`,
		Args: cobra.NoArgs,
		// Rendered here so cobra does not print the error again or dump the usage.
		SilenceUsage:  true,
		SilenceErrors: true,
		PreRunE: func(cmd *cobra.Command, args []string) error {
			clusterID, err := cmd.Flags().GetString("cluster-id")
			if err != nil {
				return renderDeleteError(cmd, err)
			}

			if clusterID == "" {
				return renderDeleteError(cmd, fmt.Errorf("--cluster-id is required"))
			}

			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			return renderDeleteError(cmd, locationServiceFn.Delete(cmd, args))
		},
	}

	locationDeleteCmd.Flags().String("cluster-id", "", "ID of the location to delete (required)")
	locationDeleteCmd.Flags().Bool("dry-run", false, "Check whether the location can be deleted without starting the deletion")

	return locationDeleteCmd
}

func renderDeleteError(cmd *cobra.Command, err error) error {
	if err != nil {
		utils.PrintErrorWithWriter(cmd.ErrOrStderr(), err)
	}

	return err
}
