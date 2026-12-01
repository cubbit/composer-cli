package cmd_auth

import (
	"github.com/cubbit/composer-cli/v2/src/service"
	"github.com/cubbit/composer-cli/v2/utils"
	"github.com/spf13/cobra"
)

func NewAuthSubCmdSignUp(
	authServiceFn service.AuthServiceInterface,
) *cobra.Command {
	var authSignUpCmd = &cobra.Command{
		Use:   "signup",
		Short: "Sign up a new user and organization",
		PreRunE: func(cmd *cobra.Command, args []string) error {
			cmd.MarkFlagRequired("email")
			cmd.MarkFlagRequired("username")
			cmd.MarkFlagRequired("organization")

			_, err := utils.JSONMapFromCommand(cmd, "base-policy")
			if err != nil {
				return err
			}

			_, err = utils.JSONMapFromCommand(cmd, "settings")
			if err != nil {
				return err
			}

			return nil
		},
		Run: func(cmd *cobra.Command, args []string) {
			if err := authServiceFn.SignUp(cmd, args); err != nil {
				utils.PrintErrorWithWriter(cmd.ErrOrStderr(), err)
			}
		},
	}

	authSignUpCmd.Flags().String("endpoints", "", "Path to endpoints file (.toml)")
	authSignUpCmd.RegisterFlagCompletionFunc("endpoints", func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		return []string{"toml"}, cobra.ShellCompDirectiveFilterFileExt
	})
	authSignUpCmd.Flags().String("email", "", "Email address of the new user (required)")
	authSignUpCmd.Flags().String("username", "", "Username of the new user (required)")
	authSignUpCmd.Flags().String("first-name", "", "First name of the new user")
	authSignUpCmd.Flags().String("last-name", "", "Last name of the new user")
	authSignUpCmd.Flags().String("password", "", "Password of the new user")
	authSignUpCmd.Flags().String("organization", "", "Name of the new organization (required)")
	authSignUpCmd.Flags().String("base-policy", "", "Base policy for the new organization (as JSON string object)")
	authSignUpCmd.Flags().String("settings", "", "Settings for the new organization (as JSON string object)")

	return authSignUpCmd
}
