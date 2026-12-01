package shared

import (
	"fmt"
	"strings"
	"time"

	"github.com/cubbit/composer-cli/v2/src/api"
	"github.com/cubbit/composer-cli/v2/src/configuration/configuration_handler"
	"github.com/cubbit/composer-cli/v2/utils/printer"
	"github.com/cubbit/composer-cli/v2/utils/printer/table"
	printerutils "github.com/cubbit/composer-cli/v2/utils/printer/utils"
	"github.com/spf13/cobra"
)

func PrintAPIKeyCreated(cmd *cobra.Command, handler configuration_handler.ConfigurationHandlerInterface, apiKey api.OperatorAPIKeyCreated) error {
	return printer.PrintText(cmd, handler, buildAPIKeyDetailsOutput(apiKey.Presentation(), apiKey.Key, true))
}

func PrintAPIKeyDetails(cmd *cobra.Command, handler configuration_handler.ConfigurationHandlerInterface, apiKey api.OperatorAPIKey) error {
	return printer.PrintText(cmd, handler, buildAPIKeyDetailsOutput(apiKey, "", false))
}

func PrintAPIKeyList(cmd *cobra.Command, handler configuration_handler.ConfigurationHandlerInterface, apiKeys []api.OperatorAPIKey) error {
	if len(apiKeys) == 0 {
		return printer.PrintText(cmd, handler, "No IAM API keys found.\n")
	}

	noHeaders, err := cmd.Flags().GetBool("no-headers")
	if err != nil {
		return fmt.Errorf("failed to read no-headers flag: %w", err)
	}

	tableColumns := []table.Column[api.OperatorAPIKey]{
		{Title: "Name"},
		{Title: "ID"},
		{Title: "Enabled"},
		{Title: "Created At"},
		{Title: "Expires At"},
	}

	rowMapper := func(item api.OperatorAPIKey) []string {
		return []string{
			item.Name,
			item.ID,
			fmt.Sprintf("%t", item.Enabled),
			printerutils.FormatTime(item.CreatedAt),
			formatOptionalTime(item.ExpiresAt),
		}
	}

	return printer.PrintTable(
		cmd,
		handler,
		apiKeys,
		table.WithColumns(tableColumns),
		table.WithRowMapper(rowMapper),
		table.WithShowHeader[api.OperatorAPIKey](!noHeaders),
		table.WithSuffix[api.OperatorAPIKey]("\n"),
	)
}

func buildAPIKeyDetailsOutput(apiKey api.OperatorAPIKey, key string, includeSecret bool) string {
	lines := []string{
		fmt.Sprintf("API Key: %s", apiKey.Name),
		fmt.Sprintf("Enabled: %t", apiKey.Enabled),
		"",
		"Metadata:",
		fmt.Sprintf("  ID: %s", apiKey.ID),
		formatRedactedAPIKey(apiKey.RedactedKey),
		fmt.Sprintf("  Operator ID: %s", apiKey.OperatorID),
		fmt.Sprintf("  Created At: %s", printerutils.FormatTime(apiKey.CreatedAt)),
		fmt.Sprintf("  Expires At: %s", formatOptionalTime(apiKey.ExpiresAt)),
		fmt.Sprintf("  Deleted At: %s", formatOptionalTime(apiKey.DeletedAt)),
		fmt.Sprintf("  Banned At: %s", formatOptionalTime(apiKey.BannedAt)),
	}

	if includeSecret {
		lines = append(lines, "", "Secret:", fmt.Sprintf("  Key: %s", key))
	}

	return strings.Join(lines, "\n") + "\n"
}

func formatRedactedAPIKey(apiKey string) string {
	if apiKey == "" {
		return "  Redacted API Key:"
	}

	return fmt.Sprintf("  Redacted API Key: %s", apiKey)
}

func formatOptionalTime(value *time.Time) string {
	if value == nil {
		return "N/A"
	}
	return printerutils.FormatTime(*value)
}
