package list

import (
	"fmt"
	"strings"

	"github.com/cubbit/composer-cli/v2/constants"
	api "github.com/cubbit/composer-cli/v2/src/api"
	"github.com/cubbit/composer-cli/v2/src/configuration/configuration_handler"
	"github.com/cubbit/composer-cli/v2/src/configuration/configuration_models"
	"github.com/cubbit/composer-cli/v2/utils/printer"
	"github.com/spf13/cobra"
)

func ListInline(deps Dependencies, cmd *cobra.Command, handler configuration_handler.ConfigurationHandlerInterface, profile configuration_models.ProfileV2) error {
	filters, err := cmd.Flags().GetStringArray("query")
	if err != nil {
		return fmt.Errorf("%s filter: %w", constants.ErrorRetrievingField, err)
	}

	page, err := cmd.Flags().GetInt("page")
	if err != nil {
		return fmt.Errorf("%s page: %w", constants.ErrorRetrievingField, err)
	}

	items, err := cmd.Flags().GetInt("items")
	if err != nil {
		return fmt.Errorf("%s items: %w", constants.ErrorRetrievingField, err)
	}

	filter := strings.Join(filters, ",")

	var gateways []api.GatewayV5ListItemResponse

	if cmd.Flags().Changed("page") || cmd.Flags().Changed("items") {
		response, err := deps.GatewayAPI.ListGatewaysV5(
			profile.Endpoints,
			profile.APIKey,
			profile.OrganizationID,
			api.WithPage(page),
			api.WithItems(items),
			api.WithFilter(filter),
		)
		if err != nil {
			return fmt.Errorf("failed to list gateways: %w", err)
		}

		gateways = response.Data
	} else {
		gateways, err = fetchAllGateways(deps, profile.Endpoints, profile.APIKey, profile.OrganizationID, filter)
		if err != nil {
			return fmt.Errorf("failed to list gateways: %w", err)
		}
	}

	return printer.ComposeStructured(cmd, handler, gateways,
		func() error { return PrintGatewayList(cmd, handler, gateways) },
	)
}

func fetchAllGateways(deps Dependencies, endpoints configuration_models.EndpointsV2, apiKey string, organizationID string, filter string) ([]api.GatewayV5ListItemResponse, error) {
	page := 1
	itemsPerPage := 100
	var all []api.GatewayV5ListItemResponse

	for {
		response, err := deps.GatewayAPI.ListGatewaysV5(
			endpoints,
			apiKey,
			organizationID,
			api.WithPage(page),
			api.WithItems(itemsPerPage),
			api.WithFilter(filter),
		)
		if err != nil {
			return nil, err
		}

		all = append(all, response.Data...)

		if response.NextPage == nil {
			break
		}

		page = *response.NextPage
	}

	return all, nil
}
