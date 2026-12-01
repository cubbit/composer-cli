package cmd_auth

import (
	"github.com/cubbit/composer-cli/v2/src/service"
	"github.com/cubbit/composer-cli/v2/utils"
	"github.com/spf13/cobra"
)

func NewAuthSubCmdLogout(
	authServiceFn service.AuthServiceInterface,
) *cobra.Command {
	var authLogoutCmd = &cobra.Command{
		Use:   "logout",
		Short: "Log out the user",
		Run: func(cmd *cobra.Command, args []string) {
			if err := authServiceFn.Logout(cmd, args); err != nil {
				utils.PrintError(err)
			}
		},
	}

	authLogoutCmd.Flags().String("profile", "", "Profile to use for logout (default: use active profile)")
	authLogoutCmd.Flags().Bool("all", false, "Logout from all profiles")

	return authLogoutCmd
}
