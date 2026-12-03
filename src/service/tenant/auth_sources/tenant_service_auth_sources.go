package auth_sources

import (
	"fmt"

	"github.com/cubbit/composer-cli/v2/constants"
	api "github.com/cubbit/composer-cli/v2/src/api"
	"github.com/cubbit/composer-cli/v2/src/configuration/configuration_handler"
	"github.com/cubbit/composer-cli/v2/src/configuration/configuration_models"
	"github.com/cubbit/composer-cli/v2/utils/printer"
	"github.com/cubbit/composer-cli/v2/utils/printer/table"
	"github.com/spf13/cobra"
)

type Dependencies struct {
	TenantAPI api.TenantAPIInterface
}

type AuthSourceOption struct {
	Name string `json:"name" yaml:"name"`
	Type string `json:"type" yaml:"type"`
}

type AuthSources struct {
	Cubbit bool               `json:"cubbit" yaml:"cubbit"`
	SSO    []AuthSourceOption `json:"sso" yaml:"sso"`
}

func AuthSourcesFor(
	deps Dependencies,
	cmd *cobra.Command,
	handler configuration_handler.ConfigurationHandlerInterface,
	endpoints configuration_models.EndpointsV2,
	apiKey string,
	organizationID string,
	args []string,
) error {
	if len(args) != 1 || args[0] == "" {
		return fmt.Errorf("tenant ID is required")
	}

	tenant, err := deps.TenantAPI.GetTenantV5(endpoints, apiKey, organizationID, args[0])
	if err != nil {
		return fmt.Errorf("%s: %w", constants.ErrorLoadingTenant, err)
	}

	sources := BuildAuthSources(tenant)

	return printer.ComposeStructured(cmd, handler, sources,
		func() error { return PrintAuthSources(cmd, handler, sources) })
}

func BuildAuthSources(tenant *api.TenantV5DTO) AuthSources {
	result := AuthSources{Cubbit: true, SSO: []AuthSourceOption{}}

	if tenant == nil || tenant.Settings == nil || tenant.Settings.Account == nil {
		return result
	}

	account := tenant.Settings.Account

	if account.EnabledAuthProviders != nil {
		result.Cubbit = false
		for _, provider := range *account.EnabledAuthProviders {
			if string(provider) == "cubbit" {
				result.Cubbit = true
			}
		}
	}

	if account.OAuthProviders != nil {
		for _, provider := range *account.OAuthProviders {
			result.SSO = append(result.SSO, AuthSourceOption{Name: provider.Name, Type: "oidc"})
		}
	}

	if account.SamlProviders != nil {
		for _, provider := range *account.SamlProviders {
			result.SSO = append(result.SSO, AuthSourceOption{Name: provider.Name, Type: "saml"})
		}
	}

	return result
}

type authSourceRow struct {
	Source   string
	Provider string
	Type     string
}

func authSourceRows(sources AuthSources) []authSourceRow {
	rows := []authSourceRow{}

	if sources.Cubbit {
		rows = append(rows, authSourceRow{Source: "Cubbit", Provider: "-", Type: "-"})
	}

	for _, provider := range sources.SSO {
		rows = append(rows, authSourceRow{Source: "SSO", Provider: provider.Name, Type: provider.Type})
	}

	return rows
}

func PrintAuthSources(
	cmd *cobra.Command,
	handler configuration_handler.ConfigurationHandlerInterface,
	sources AuthSources,
) error {
	rows := authSourceRows(sources)
	if len(rows) == 0 {
		return printer.PrintText(cmd, handler, "No authentication sources configured.\n")
	}

	noHeaders, err := cmd.Flags().GetBool("no-headers")
	if err != nil {
		return fmt.Errorf("failed to read no-headers flag: %w", err)
	}

	tableColumns := []table.Column[authSourceRow]{
		{Title: "Source"},
		{Title: "Provider"},
		{Title: "Type"},
	}

	rowMapper := func(row authSourceRow) []string {
		return []string{row.Source, row.Provider, row.Type}
	}

	return printer.PrintTable(
		cmd,
		handler,
		rows,
		table.WithColumns(tableColumns),
		table.WithRowMapper(rowMapper),
		table.WithShowHeader[authSourceRow](!noHeaders),
		table.WithSuffix[authSourceRow]("\n"),
	)
}
