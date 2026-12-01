package service

import (
	"fmt"
	"reflect"
	"sort"
	"strings"

	"github.com/cubbit/composer-cli/v2/src/api"
	"github.com/cubbit/composer-cli/v2/src/configuration/configuration_handler"
	"github.com/cubbit/composer-cli/v2/utils/printer"
	"github.com/cubbit/composer-cli/v2/utils/printer/table"
	"github.com/cubbit/composer-cli/v2/utils/printer/tree"
	"github.com/cubbit/composer-cli/v2/utils/printer/utils"
	"github.com/spf13/cobra"
)

func PrintSwarmList(cmd *cobra.Command, handler configuration_handler.ConfigurationHandlerInterface, swarms []api.ListSwarmV5ItemPresentation) error {
	if len(swarms) == 0 {
		return printer.PrintText(cmd, handler, "No swarms found.\n")
	}

	noHeaders, err := cmd.Flags().GetBool("no-headers")
	if err != nil {
		return fmt.Errorf("failed to read no-headers flag: %w", err)
	}

	tableColumns := []table.Column[api.ListSwarmV5ItemPresentation]{
		{Title: "Name"},
		{Title: "Used Capacity"},
		{Title: "% Usage"},
		{Title: "Locations"},
		{Title: "Created On"},
		{Title: "Last Sync"},
		{Title: "Status"},
	}

	rowMapper := func(v api.ListSwarmV5ItemPresentation) []string {
		evaluatedStatus := "N/A"
		if v.EvaluatedStatus != nil {
			evaluatedStatus = formatListStatus(string(*v.EvaluatedStatus))
		}

		lastSync := "N/A"
		if v.EvaluatedStatusLastUpdatedAt != nil {
			lastSync = utils.FormatTime(*v.EvaluatedStatusLastUpdatedAt)
		}

		return []string{
			v.Name,
			formatUsedCapacity(v.UsedStorageBytes, v.TotalStorageBytes),
			formatUsagePercent(v.UsedStorageBytes, v.TotalStorageBytes),
			fmt.Sprintf("%d", v.NexusCount),
			utils.FormatTime(v.CreatedAt),
			lastSync,
			evaluatedStatus,
		}
	}

	return printer.PrintTable(
		cmd,
		handler,
		swarms,
		table.WithColumns(tableColumns),
		table.WithRowMapper(rowMapper),
		table.WithShowHeader[api.ListSwarmV5ItemPresentation](!noHeaders),
		table.WithSuffix[api.ListSwarmV5ItemPresentation]("\n"),
	)
}

func PrintSwarmDetails(cmd *cobra.Command, handler configuration_handler.ConfigurationHandlerInterface, swarm api.SwarmV5Presentation) error {
	return printer.PrintTree(cmd, handler, swarm, buildSwarmDetailNodes)
}

func buildSwarmDetailNodes(swarm api.SwarmV5Presentation) []tree.TreeNode {
	description := "N/A"
	if swarm.Description != nil && *swarm.Description != "" {
		description = *swarm.Description
	}

	creationStatus := swarm.CreationStatus
	if creationStatus == "" {
		creationStatus = "N/A"
	}

	evaluatedStatus := "N/A"
	if swarm.EvaluatedStatus != nil {
		evaluatedStatus = string(*swarm.EvaluatedStatus)
	}

	evaluatedStatusUpdatedAt := "N/A"
	if swarm.EvaluatedStatusLastUpdatedAt != nil {
		evaluatedStatusUpdatedAt = utils.FormatTime(*swarm.EvaluatedStatusLastUpdatedAt)
	}

	availableStorage := swarm.TotalStorageBytes - swarm.UsedStorageBytes
	if availableStorage < 0 {
		availableStorage = 0
	}

	return []tree.TreeNode{
		{
			Value: swarm.Name,
			Children: []tree.TreeNode{
				{Value: fmt.Sprintf("Status: %s", formatSwarmStatus(evaluatedStatus))},
				{Value: fmt.Sprintf("Last Update: %s", evaluatedStatusUpdatedAt)},
				{Value: fmt.Sprintf("Organization: %s", swarm.OrganizationID)},
				{Value: fmt.Sprintf("Owner: %s", swarm.OwnerID)},
				{
					Value: "Storage Usage",
					Children: []tree.TreeNode{
						{Value: fmt.Sprintf("Usage: %s %s", formatStorageBar(swarm.UsedStorageBytes, swarm.TotalStorageBytes, 10), formatStoragePercent(swarm.UsedStorageBytes, swarm.TotalStorageBytes))},
						{Value: fmt.Sprintf("Total Used: %s", utils.FormatBytes(swarm.UsedStorageBytes))},
						{Value: fmt.Sprintf("Total Assigned: %s", utils.FormatBytes(swarm.TotalStorageBytes))},
						{Value: fmt.Sprintf("Total Unused: %s", utils.FormatBytes(availableStorage))},
					},
				},
				{
					Value: "Metadata",
					Children: []tree.TreeNode{
						{Value: fmt.Sprintf("ID: %s", swarm.ID)},
						{Value: fmt.Sprintf("Description: %s", description)},
						{Value: fmt.Sprintf("Created At: %s", utils.FormatTime(swarm.CreatedAt))},
						{Value: fmt.Sprintf("Creation Status: %s", creationStatus)},
					},
				},
				{
					Value: "Composition",
					Children: []tree.TreeNode{
						{Value: fmt.Sprintf("Nexus Count: %d", swarm.NexusCount)},
						{Value: fmt.Sprintf("Redundancy Class Count: %d", swarm.RedundancyClassCount)},
					},
				},
				{
					Value: "Configuration",
					Children: swarmDetailConfigurationNodes(swarm.Configuration),
				},
			},
		},
	}
}

func swarmDetailConfigurationNodes(configuration map[string]interface{}) []tree.TreeNode {
	configLines := formatSwarmConfiguration(configuration)
	nodes := make([]tree.TreeNode, len(configLines))
	for i, line := range configLines {
		nodes[i] = tree.TreeNode{Value: line}
	}
	return nodes
}

func formatSwarmStatus(status string) string {
	if status == "" || status == "N/A" {
		return "N/A"
	}

	return "● " + strings.ToUpper(status[:1]) + status[1:]
}

func formatListStatus(status string) string {
	if status == "" {
		return "N/A"
	}

	if len(status) == 1 {
		return strings.ToUpper(status)
	}

	return strings.ToUpper(status[:1]) + status[1:]
}

func formatUsedCapacity(usedBytes, totalBytes int64) string {
	return fmt.Sprintf("%s/%s", utils.FormatBytes(usedBytes), utils.FormatBytes(totalBytes))
}

func formatUsagePercent(usedBytes, totalBytes int64) string {
	if totalBytes <= 0 {
		return "0%"
	}

	percent := int((float64(usedBytes) / float64(totalBytes)) * 100)
	if percent < 0 {
		percent = 0
	}
	if percent > 100 {
		percent = 100
	}

	return fmt.Sprintf("%d%%", percent)
}

func formatStorageBar(usedBytes, totalBytes int64, width int) string {
	if width <= 0 {
		width = 10
	}

	if totalBytes <= 0 {
		return "[" + strings.Repeat("░", width) + "]"
	}

	usedRatio := float64(usedBytes) / float64(totalBytes)
	if usedRatio < 0 {
		usedRatio = 0
	}
	if usedRatio > 1 {
		usedRatio = 1
	}

	filled := int(usedRatio * float64(width))
	if filled > width {
		filled = width
	}

	return "[" + strings.Repeat("█", filled) + strings.Repeat("░", width-filled) + "]"
}

func formatStoragePercent(usedBytes, totalBytes int64) string {
	if totalBytes <= 0 {
		return "0%"
	}

	percent := int((float64(usedBytes) / float64(totalBytes)) * 100)
	if percent < 0 {
		percent = 0
	}
	if percent > 100 {
		percent = 100
	}

	return fmt.Sprintf("%d%%", percent)
}

func formatSwarmConfiguration(configuration map[string]interface{}) []string {
	if len(configuration) == 0 {
		return []string{"N/A"}
	}

	keys := make([]string, 0, len(configuration))
	for key := range configuration {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	lines := make([]string, 0, len(keys))
	for _, key := range keys {
		lines = append(lines, fmt.Sprintf("%s: %s", key, formatConfigValue(configuration[key])))
	}

	return lines
}

func formatConfigValue(value interface{}) string {
	if value == nil {
		return "null"
	}

	rv := reflect.ValueOf(value)
	switch rv.Kind() {
	case reflect.Map:
		keys := rv.MapKeys()
		keyStrings := make([]string, 0, len(keys))
		keyMap := make(map[string]reflect.Value, len(keys))
		for _, key := range keys {
			keyStr := fmt.Sprintf("%v", key.Interface())
			keyStrings = append(keyStrings, keyStr)
			keyMap[keyStr] = rv.MapIndex(key)
		}
		sort.Strings(keyStrings)

		parts := make([]string, 0, len(keyStrings))
		for _, key := range keyStrings {
			parts = append(parts, fmt.Sprintf("%s: %s", key, formatConfigValue(keyMap[key].Interface())))
		}
		return "{" + strings.Join(parts, ", ") + "}"
	case reflect.Slice, reflect.Array:
		parts := make([]string, 0, rv.Len())
		for i := 0; i < rv.Len(); i++ {
			parts = append(parts, formatConfigValue(rv.Index(i).Interface()))
		}
		return "[" + strings.Join(parts, ", ") + "]"
	default:
		return fmt.Sprintf("%v", value)
	}
}
