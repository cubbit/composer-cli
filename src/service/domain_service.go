package service

import (
	"errors"
	"fmt"
	"strings"

	"github.com/cubbit/composer-cli/v2/constants"
	api "github.com/cubbit/composer-cli/v2/src/api"
	"github.com/cubbit/composer-cli/v2/src/configuration/configuration_handler"
	"github.com/cubbit/composer-cli/v2/src/configuration/configuration_models"
	"github.com/cubbit/composer-cli/v2/utils/printer"
	"github.com/spf13/cobra"
)

type DomainServiceInterface interface {
	Create(cmd *cobra.Command, args []string) error
	Describe(cmd *cobra.Command, args []string) error
	List(cmd *cobra.Command, args []string) error
	Delete(cmd *cobra.Command, args []string) error
	Verify(cmd *cobra.Command, args []string) error
}

type DomainService struct {
	configuration configuration_handler.ConfigurationHandlerInterface
	domainAPI     api.DomainAPIInterface
	userAPI       api.UserAPIInterface
}

func NewDomainService(
	configuration configuration_handler.ConfigurationHandlerInterface,
	domainAPI api.DomainAPIInterface,
	userAPI api.UserAPIInterface,
) DomainService {
	return DomainService{
		configuration: configuration,
		domainAPI:     domainAPI,
		userAPI:       userAPI,
	}
}

func (s DomainService) Create(cmd *cobra.Command, args []string) error {
	profile, err := s.configuration.GetSelectedProfile()
	if err != nil {
		return fmt.Errorf("%s: %w", constants.ErrorLoadingConfig, err)
	}
	domainName, err := cmd.Flags().GetString("domain-name")
	if err != nil {
		return fmt.Errorf("%s domain-name: %w", constants.ErrorRetrievingField, err)
	}

	request := &api.CreateDomainRequestBody{
		DomainName: domainName,
	}

	response, err := s.domainAPI.Create(
		profile.Endpoints,
		profile.APIKey,
		profile.OrganizationID,
		request,
	)
	if err != nil {
		return fmt.Errorf("%s: %w", constants.ErrorCreatingDomainRequest, err)
	}

	return printer.ComposeStructured(cmd, s.configuration, response,
		func() error { return PrintDomainDetails(cmd, s.configuration, *response) },
	)
}

func (s DomainService) Describe(cmd *cobra.Command, args []string) error {
	profile, err := s.configuration.GetSelectedProfile()
	if err != nil {
		return fmt.Errorf("%s: %w", constants.ErrorLoadingConfig, err)
	}

	domainID, err := cmd.Flags().GetString("domain-id")
	if err != nil {
		return fmt.Errorf("%s domain-id: %w", constants.ErrorRetrievingField, err)
	}

	response, err := s.domainAPI.Get(
		profile.Endpoints, profile.APIKey, profile.OrganizationID, domainID)
	if err != nil {
		return fmt.Errorf("%s: %w", constants.ErrorDescribingDomainRequest, err)
	}

	return printer.ComposeStructured(cmd, s.configuration, response,
		func() error { return PrintDomainDetails(cmd, s.configuration, *response) },
	)
}

func (s DomainService) List(cmd *cobra.Command, args []string) error {
	profile, err := s.configuration.GetSelectedProfile()
	if err != nil {
		return fmt.Errorf("%s: %w", constants.ErrorLoadingConfig, err)
	}

	domains, err := s.fetchAllDomains(profile.Endpoints, profile.APIKey, profile.OrganizationID)
	if err != nil {
		return fmt.Errorf("%s: %w", constants.ErrorListingDomainsRequest, err)
	}

	return printer.ComposeStructured(cmd, s.configuration, domains,
		func() error { return PrintDomainList(cmd, s.configuration, domains) },
	)
}

func (s DomainService) fetchAllDomains(endpoints configuration_models.EndpointsV2, apiKey string, organizationID string) ([]api.DomainDTO, error) {
	page := 1
	itemsPerPage := 100
	var all []api.DomainDTO

	for {
		response, err := s.domainAPI.List(endpoints, apiKey, organizationID, page, itemsPerPage)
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

func (s DomainService) Delete(cmd *cobra.Command, args []string) error {
	profile, err := s.configuration.GetSelectedProfile()
	if err != nil {
		return fmt.Errorf("%s: %w", constants.ErrorLoadingConfig, err)
	}

	domainID, err := cmd.Flags().GetString("domain-id")
	if err != nil {
		return fmt.Errorf("%s domain-id: %w", constants.ErrorRetrievingField, err)
	}

	dryRun, err := cmd.Flags().GetBool("dry-run")
	if err != nil {
		return fmt.Errorf("%s dry-run: %w", constants.ErrorRetrievingField, err)
	}

	// A dry run only evaluates the deletion: the blocking connections are reported as data,
	// not as a failure, so the command can be used to inspect a blocked domain.
	if dryRun {
		check, err := s.domainAPI.DeleteDryRun(profile.Endpoints, profile.APIKey, profile.OrganizationID, domainID)
		if err != nil {
			var conflict *api.DomainDeletionConflictError
			if errors.As(err, &conflict) {
				return printDomainDeletionBlocked(cmd, s.configuration, domainID, conflict)
			}

			return fmt.Errorf("%s: %w", constants.ErrorCheckingDomainDeletionRequest, err)
		}

		// Both dry-run answers share the presentation view: a deletable domain reports
		// can_delete only, a blocked one carries the reason and the connections.
		output := domainDeletionCheckOutput{CanDelete: check != nil && check.CanDelete}

		return printer.ComposeStructured(cmd, s.configuration, output,
			func() error {
				return printer.PrintText(cmd, s.configuration, fmt.Sprintf("Domain %s can be deleted\n", domainID))
			},
		)
	}

	err = s.domainAPI.Delete(profile.Endpoints, profile.APIKey, profile.OrganizationID, domainID)
	if err != nil {
		var conflict *api.DomainDeletionConflictError
		if errors.As(err, &conflict) {
			// The rendered message keeps the blocked state actionable instead of a raw
			// status-code mismatch, while the typed conflict stays reachable via errors.As.
			return &domainDeletionBlockedError{
				conflict: conflict,
				message:  strings.TrimSuffix(buildDomainDeletionBlockedOutput(domainID, conflict.Connections), "\n"),
			}
		}

		return fmt.Errorf("%s: %w", constants.ErrorDeletingDomainRequest, err)
	}

	return printer.PrintText(cmd, s.configuration, fmt.Sprintf("Domain %s deleted successfully\n", domainID))
}

// domainDeletionCheckOutput is the CLI-side view of a domain deletion dry run for
// json/yaml output. The wire protocol has no such payload: this is presentation only,
// keeping one machine-readable shape for both the deletable and the blocked answer.
type domainDeletionCheckOutput struct {
	CanDelete   bool                        `json:"can_delete" yaml:"can_delete"`
	Reason      string                      `json:"reason,omitempty" yaml:"reason,omitempty"`
	Connections []api.DomainConnectionUsage `json:"connections,omitempty" yaml:"connections,omitempty"`
}

// printDomainDeletionBlocked renders the blocking connections of a dry run: the unified
// check output in json/yaml, the human-readable summary otherwise.
func printDomainDeletionBlocked(
	cmd *cobra.Command,
	handler configuration_handler.ConfigurationHandlerInterface,
	domainID string,
	conflict *api.DomainDeletionConflictError,
) error {
	output := domainDeletionCheckOutput{
		CanDelete:   false,
		Reason:      conflict.Reason,
		Connections: conflict.Connections,
	}

	return printer.ComposeStructured(cmd, handler, output,
		func() error {
			return printer.PrintText(cmd, handler, buildDomainDeletionBlockedOutput(domainID, conflict.Connections))
		},
	)
}

// domainDeletionBlockedError reports a blocked deletion with a rendered, actionable
// message while keeping the typed conflict reachable for errors.As.
type domainDeletionBlockedError struct {
	conflict *api.DomainDeletionConflictError
	message  string
}

func (e *domainDeletionBlockedError) Error() string {
	return e.message
}

func (e *domainDeletionBlockedError) Unwrap() error {
	return e.conflict
}

// buildDomainDeletionBlockedOutput renders the tenant connections blocking a domain
// deletion, one line per connection.
func buildDomainDeletionBlockedOutput(domainID string, connections []api.DomainConnectionUsage) string {
	if len(connections) == 0 {
		// A 409 without decodable connection details must not contradict itself with a
		// zero-connection count: the blocked state is reported neutrally.
		return fmt.Sprintf("Domain %s cannot be deleted: the deletion is blocked\n"+
			"Delete the tenant connection(s) using this domain, then retry\n", domainID)
	}

	connectionWord := "connections"
	if len(connections) == 1 {
		connectionWord = "connection"
	}

	lines := []string{
		fmt.Sprintf("Domain %s cannot be deleted: it is referenced by %d tenant %s", domainID, len(connections), connectionWord),
	}

	for _, connection := range connections {
		lines = append(lines, blockedConnectionLine(connection))
	}

	lines = append(lines, "Delete the tenant connection(s) using this domain, then retry")

	return strings.Join(lines, "\n") + "\n"
}

// blockedConnectionLine renders one blocking connection. The gateways segment is omitted
// when the connection carries no gateway, instead of rendering an empty label.
func blockedConnectionLine(connection api.DomainConnectionUsage) string {
	tenant := connectionTenantLabel(connection.Tenant)

	if gateways := joinConnectionGatewayLabels(connection.Gateways); gateways != "" {
		return fmt.Sprintf("- connection %s (tenant %s, gateways: %s)", connection.ConnectionID, tenant, gateways)
	}

	return fmt.Sprintf("- connection %s (tenant %s)", connection.ConnectionID, tenant)
}

// connectionTenantLabel renders a blocking tenant by name, then by id, and falls back to a
// neutral placeholder when the payload carried neither — the connection id would read as
// if it were the tenant.
func connectionTenantLabel(tenant api.DomainConnectionTenant) string {
	if tenant.Name != "" {
		return tenant.Name
	}

	if tenant.ID != "" {
		return tenant.ID
	}

	return "unknown tenant"
}

// joinConnectionGatewayLabels renders the blocking gateways by name, falling back
// to their id, comma-separated.
func joinConnectionGatewayLabels(gateways []api.DomainConnectionGateway) string {
	labels := make([]string, 0, len(gateways))
	for _, gateway := range gateways {
		if gateway.Name != "" {
			labels = append(labels, gateway.Name)
			continue
		}
		labels = append(labels, gateway.ID)
	}

	return strings.Join(labels, ", ")
}

func (s DomainService) Verify(cmd *cobra.Command, args []string) error {
	profile, err := s.configuration.GetSelectedProfile()
	if err != nil {
		return fmt.Errorf("%s: %w", constants.ErrorLoadingConfig, err)
	}

	domainID, err := cmd.Flags().GetString("domain-id")
	if err != nil {
		return fmt.Errorf("%s domain-id: %w", constants.ErrorRetrievingField, err)
	}

	result, err := s.domainAPI.Verify(profile.Endpoints, profile.APIKey, profile.OrganizationID, domainID)
	if err != nil {
		return fmt.Errorf("%s: %w", constants.ErrorVerifyingDomainRequest, err)
	}

	verified := "is not verified"
	if result.Verified {
		verified = "is verified"
	}
	sentence := fmt.Sprintf("Domain %s %s\n", domainID, verified)

	return printer.ComposeStructured(cmd, s.configuration, result,
		func() error {
			_, err := fmt.Fprint(cmd.OutOrStdout(), sentence)
			return err
		},
	)
}
