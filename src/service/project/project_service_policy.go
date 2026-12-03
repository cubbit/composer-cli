package project

import (
	"fmt"
	"strings"

	"github.com/cubbit/composer-cli/v2/constants"
	api "github.com/cubbit/composer-cli/v2/src/api"
	"github.com/cubbit/composer-cli/v2/src/configuration/configuration_models"
	"github.com/cubbit/composer-cli/v2/utils/printer"
	"github.com/spf13/cobra"
)

func (s ProjectService) ListPolicies(cmd *cobra.Command, args []string) error {
	endpoints, err := s.configuration.GetEndpoints()
	if err != nil {
		return fmt.Errorf("%s: %w", constants.ErrorLoadingConfig, err)
	}

	apiKey, err := s.configuration.GetAPIKey()
	if err != nil {
		return fmt.Errorf("%s: %w", constants.ErrorLoadingConfig, err)
	}

	tenantID, err := cmd.Flags().GetString("tenant-id")
	if err != nil {
		return fmt.Errorf("%s tenant-id: %w", constants.ErrorRetrievingField, err)
	}

	if strings.TrimSpace(tenantID) == "" {
		return fmt.Errorf("%s: tenant-id", constants.ErrorEmptyRequiredField)
	}

	projectID, err := cmd.Flags().GetString("project")
	if err != nil {
		return fmt.Errorf("%s project: %w", constants.ErrorRetrievingField, err)
	}

	if strings.TrimSpace(projectID) == "" {
		return fmt.Errorf("%s: project", constants.ErrorEmptyRequiredField)
	}

	policies, err := s.listAllProjectPolicies(endpoints, apiKey, tenantID, projectID)
	if err != nil {
		return fmt.Errorf("%s: %w", constants.ErrorListingProjectPolicies, err)
	}

	return printer.ComposeStructured(cmd, s.configuration, policies,
		func() error { return PrintProjectPolicyList(cmd, s.configuration, policies) })
}

func (s ProjectService) listAllProjectPolicies(
	endpoints configuration_models.EndpointsV2,
	apiKey string,
	tenantID string,
	projectID string,
) ([]api.ProjectPolicyListItem, error) {
	const itemsPerPage = 1000

	allPolicies := []api.ProjectPolicyListItem{}
	page := 1

	for {
		response, err := s.projectAPI.ListPolicies(endpoints, apiKey, tenantID, projectID, page, itemsPerPage)
		if err != nil {
			return nil, err
		}

		allPolicies = append(allPolicies, response.Data...)

		if response.NextPage == nil {
			break
		}

		page = *response.NextPage
	}

	return allPolicies, nil
}
