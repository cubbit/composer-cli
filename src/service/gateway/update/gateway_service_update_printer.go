package update

import (
	"fmt"

	api "github.com/cubbit/composer-cli/v2/src/api"
	"github.com/cubbit/composer-cli/v2/src/configuration/configuration_handler"
	"github.com/cubbit/composer-cli/v2/src/service/gateway/describe"
	"github.com/cubbit/composer-cli/v2/utils/printer"
	"github.com/spf13/cobra"
)

func PrintGatewayUpdate(cmd *cobra.Command, handler configuration_handler.ConfigurationHandlerInterface, gateway api.GatewayV5GetResponse) error {
	if err := printer.PrintText(cmd, handler, fmt.Sprintf("Gateway %s updated successfully.\n\n", gateway.Name)); err != nil {
		return err
	}

	return describe.PrintGatewayDetails(cmd, handler, gateway)
}
