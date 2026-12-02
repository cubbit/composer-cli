package cmd_project

import (
	"bytes"
	"strings"
	"testing"

	serviceproject "github.com/cubbit/composer-cli/v2/src/service/project"
	"github.com/spf13/cobra"
)

func TestProjectPolicyCmd_Structure_Wiring(t *testing.T) {
	projectCmd := NewProjectCmd(serviceproject.NewProjectServiceMock())

	policyCmd, _, err := projectCmd.Find([]string{"policy"})
	if err != nil {
		t.Fatalf("expected policy subcommand to be registered, got %v", err)
	}

	if policyCmd.Use != "policy" {
		t.Fatalf("expected policy command use %q, got %q", "policy", policyCmd.Use)
	}

	if !contains(policyCmd.Aliases, "policies") {
		t.Fatalf("expected policy command alias %q, got %v", "policies", policyCmd.Aliases)
	}

	listCmd, _, err := projectCmd.Find([]string{"policy", "list"})
	if err != nil {
		t.Fatalf("expected policy list subcommand to be registered, got %v", err)
	}

	if !contains(listCmd.Aliases, "ls") {
		t.Fatalf("expected list command alias %q, got %v", "ls", listCmd.Aliases)
	}
}

func TestProjectPolicySubCmd_Structure_List_WithAllFlags(t *testing.T) {
	mockService := serviceproject.NewProjectServiceMock()

	var capturedTenant, capturedProject string

	mockService.ListPoliciesFunc = func(cmd *cobra.Command, args []string) error {
		capturedTenant, _ = cmd.Flags().GetString("tenant-id")
		capturedProject, _ = cmd.Flags().GetString("project")
		cmd.Println("Mock: policies listed")
		return nil
	}

	projectCmd := NewProjectCmd(mockService)

	commandOutput := new(bytes.Buffer)
	projectCmd.SetOut(commandOutput)
	projectCmd.SetErr(commandOutput)
	projectCmd.SetArgs([]string{
		"policy", "list",
		"--tenant-id", "tenant-123",
		"--project", "project-123",
	})

	if err := projectCmd.Execute(); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if capturedTenant != "tenant-123" || capturedProject != "project-123" {
		t.Fatalf("unexpected captured flags: tenant=%q project=%q", capturedTenant, capturedProject)
	}

	if commandOutput.String() != "Mock: policies listed\n" {
		t.Fatalf("expected mock output, got %q", commandOutput.String())
	}
}

func TestProjectPolicySubCmd_Structure_List_MissingTenant(t *testing.T) {
	mockService := serviceproject.NewProjectServiceMock()
	mockService.ListPoliciesFunc = func(cmd *cobra.Command, args []string) error {
		t.Fatal("ListPolicies should not be called when --tenant-id is missing")
		return nil
	}

	projectCmd := NewProjectCmd(mockService)
	projectCmd.SetOut(new(bytes.Buffer))
	projectCmd.SetErr(new(bytes.Buffer))
	projectCmd.SetArgs([]string{
		"policy", "list",
		"--project", "project-123",
	})

	err := projectCmd.Execute()
	if err == nil {
		t.Fatal("expected error when --tenant-id is missing")
	}

	if !strings.Contains(err.Error(), "required flag(s)") || !strings.Contains(err.Error(), `"tenant-id"`) {
		t.Fatalf("expected missing --tenant-id error, got %v", err)
	}
}

func TestProjectPolicySubCmd_Structure_List_MissingProject(t *testing.T) {
	mockService := serviceproject.NewProjectServiceMock()
	mockService.ListPoliciesFunc = func(cmd *cobra.Command, args []string) error {
		t.Fatal("ListPolicies should not be called when --project is missing")
		return nil
	}

	projectCmd := NewProjectCmd(mockService)
	projectCmd.SetOut(new(bytes.Buffer))
	projectCmd.SetErr(new(bytes.Buffer))
	projectCmd.SetArgs([]string{
		"policy", "list",
		"--tenant-id", "tenant-123",
	})

	err := projectCmd.Execute()
	if err == nil {
		t.Fatal("expected error when --project is missing")
	}

	if !strings.Contains(err.Error(), "required flag(s)") || !strings.Contains(err.Error(), `"project"`) {
		t.Fatalf("expected missing --project error, got %v", err)
	}
}
