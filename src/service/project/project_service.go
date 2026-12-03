package project

import (
	"fmt"
	"strings"

	"github.com/cubbit/composer-cli/v2/constants"
	api "github.com/cubbit/composer-cli/v2/src/api"
	"github.com/cubbit/composer-cli/v2/src/configuration/configuration_handler"
	"github.com/cubbit/composer-cli/v2/utils/printer"
	"github.com/spf13/cobra"
)

type ProjectServiceInterface interface {
	Create(cmd *cobra.Command, args []string) error
	ListUsers(cmd *cobra.Command, args []string) error
	InviteUser(cmd *cobra.Command, args []string) error
	ListPolicies(cmd *cobra.Command, args []string) error
}

type ProjectService struct {
	configuration configuration_handler.ConfigurationHandlerInterface
	projectAPI    api.ProjectAPIInterface
}

func NewProjectService(
	configuration configuration_handler.ConfigurationHandlerInterface,
	projectAPI api.ProjectAPIInterface,
) ProjectService {
	return ProjectService{
		configuration: configuration,
		projectAPI:    projectAPI,
	}
}

func (s ProjectService) Create(cmd *cobra.Command, args []string) error {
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

	name, err := cmd.Flags().GetString("name")
	if err != nil {
		return fmt.Errorf("%s name: %w", constants.ErrorRetrievingField, err)
	}

	if strings.TrimSpace(name) == "" {
		return fmt.Errorf("%s: name", constants.ErrorEmptyRequiredField)
	}

	description, err := cmd.Flags().GetString("description")
	if err != nil {
		return fmt.Errorf("%s description: %w", constants.ErrorRetrievingField, err)
	}

	imageURL, err := cmd.Flags().GetString("image-url")
	if err != nil {
		return fmt.Errorf("%s image-url: %w", constants.ErrorRetrievingField, err)
	}

	request := &api.CreateProjectRequestBody{
		Name:        name,
		Description: description,
		ImageURL:    imageURL,
	}

	response, err := s.projectAPI.Create(
		endpoints,
		apiKey,
		tenantID,
		request,
	)
	if err != nil {
		return fmt.Errorf("%s: %w", constants.ErrorCreatingProjectRequest, err)
	}

	return printer.ComposeStructured(cmd, s.configuration, response,
		func() error { return PrintProjectCreated(cmd, *response) },
	)
}

func (s ProjectService) ListUsers(cmd *cobra.Command, args []string) error {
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

	users, err := s.projectAPI.ListUsers(endpoints, apiKey, tenantID, projectID)
	if err != nil {
		return fmt.Errorf("%s: %w", constants.ErrorListingProjectUsers, err)
	}

	return PrintProjectUserList(cmd, s.configuration, *users)
}
