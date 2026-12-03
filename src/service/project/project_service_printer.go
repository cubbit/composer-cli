package project

import (
	"fmt"
	"strconv"

	api "github.com/cubbit/composer-cli/v2/src/api"
	"github.com/cubbit/composer-cli/v2/src/configuration/configuration_handler"
	"github.com/cubbit/composer-cli/v2/utils"
	"github.com/cubbit/composer-cli/v2/utils/printer"
	"github.com/cubbit/composer-cli/v2/utils/printer/table"
	printerutils "github.com/cubbit/composer-cli/v2/utils/printer/utils"
	"github.com/spf13/cobra"
)

func PrintProjectCreated(cmd *cobra.Command, response api.ProjectIDResponseModel) error {
	_, err := fmt.Fprintf(cmd.OutOrStdout(), "Project ID: %s\n", response.ID)
	return err
}

func PrintProjectUserList(
	cmd *cobra.Command,
	handler configuration_handler.ConfigurationHandlerInterface,
	list api.ProjectUsersList,
) error {
	quiet, err := cmd.Flags().GetBool("quiet")
	if err != nil {
		return fmt.Errorf("failed to read quiet flag: %w", err)
	}

	if quiet {
		for _, user := range list.Users {
			accountID := ""
			if user.AccountID != nil {
				accountID = *user.AccountID
			}

			utils.PrintQuiet(
				cmd.OutOrStdout(),
				user.ID,
				user.Name,
				user.ProjectID,
				accountID,
				user.Status,
				strconv.FormatBool(user.IsRoot),
			)
		}

		return nil
	}

	return printer.ComposeStructured(cmd, handler, list,
		func() error { return printProjectUserListHuman(cmd, handler, list) },
	)
}

func printProjectUserListHuman(
	cmd *cobra.Command,
	handler configuration_handler.ConfigurationHandlerInterface,
	list api.ProjectUsersList,
) error {
	if len(list.Users) == 0 {
		return printer.PrintText(cmd, handler, "No users found for this project.\n")
	}

	noHeaders, err := cmd.Flags().GetBool("no-headers")
	if err != nil {
		return fmt.Errorf("failed to read no-headers flag: %w", err)
	}

	tableColumns := []table.Column[api.ProjectUser]{
		{Title: "ID"},
		{Title: "Username"},
		{Title: "Project ID"},
		{Title: "Account ID"},
		{Title: "Status"},
		{Title: "Is Root"},
		{Title: "Created At"},
	}

	rowMapper := func(user api.ProjectUser) []string {
		accountID := ""
		if user.AccountID != nil {
			accountID = *user.AccountID
		}

		return []string{
			user.ID,
			user.Name,
			user.ProjectID,
			accountID,
			user.Status,
			strconv.FormatBool(user.IsRoot),
			printerutils.FormatTime(user.CreatedAt),
		}
	}

	return printer.PrintTable(
		cmd,
		handler,
		list.Users,
		table.WithColumns(tableColumns),
		table.WithRowMapper(rowMapper),
		table.WithShowHeader[api.ProjectUser](!noHeaders),
		table.WithSuffix[api.ProjectUser]("\n"),
	)
}

func PrintProjectPolicyList(
	cmd *cobra.Command,
	handler configuration_handler.ConfigurationHandlerInterface,
	policies []api.ProjectPolicyListItem,
) error {
	if len(policies) == 0 {
		return printer.PrintText(cmd, handler, "No policies found for this project.\n")
	}

	noHeaders, err := cmd.Flags().GetBool("no-headers")
	if err != nil {
		return fmt.Errorf("failed to read no-headers flag: %w", err)
	}

	tableColumns := []table.Column[api.ProjectPolicyListItem]{
		{Title: "ID"},
		{Title: "Name"},
		{Title: "Description"},
		{Title: "Version"},
		{Title: "Created At"},
	}

	rowMapper := func(policy api.ProjectPolicyListItem) []string {
		return []string{
			policy.ID,
			policy.Name,
			policy.Description,
			policy.Version,
			printerutils.FormatTime(policy.CreatedAt),
		}
	}

	return printer.PrintTable(
		cmd,
		handler,
		policies,
		table.WithColumns(tableColumns),
		table.WithRowMapper(rowMapper),
		table.WithShowHeader[api.ProjectPolicyListItem](!noHeaders),
		table.WithSuffix[api.ProjectPolicyListItem]("\n"),
	)
}
