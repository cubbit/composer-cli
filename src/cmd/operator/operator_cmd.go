package cmd_operator

import (
	"github.com/cubbit/composer-cli/v2/src/service"
	"github.com/spf13/cobra"
)

func NewOperatorCmd(
	operatorServiceFn service.OperatorServiceInterface,
) *cobra.Command {
	var authCmd = &cobra.Command{
		Use:   "operator",
		Short: "Execute commands in k8s operator sections",
	}

	operatorConnectSubCmd := NewOperatorSubCmdConnect(operatorServiceFn)
	authCmd.AddCommand(operatorConnectSubCmd)

	return authCmd
}
