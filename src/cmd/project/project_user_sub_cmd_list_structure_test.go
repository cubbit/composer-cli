package cmd_project

import (
	"bytes"
	"strings"
	"testing"

	serviceproject "github.com/cubbit/composer-cli/v2/src/service/project"
	"github.com/spf13/cobra"
)

func TestProjectUserCmd_Structure_Wiring(t *testing.T) {
	projectCmd := NewProjectCmd(serviceproject.NewProjectServiceMock())

	userCmd, _, err := projectCmd.Find([]string{"user"})
	if err != nil {
		t.Fatalf("expected user subcommand to be registered, got %v", err)
	}

	if userCmd.Use != "user" {
		t.Fatalf("expected user command use %q, got %q", "user", userCmd.Use)
	}

	listCmd, _, err := projectCmd.Find([]string{"user", "list"})
	if err != nil {
		t.Fatalf("expected user list subcommand to be registered, got %v", err)
	}

	if listCmd.Use != "list" {
		t.Fatalf("expected list subcommand use %q, got %q", "list", listCmd.Use)
	}
}

func TestProjectUserCmd_Structure_Aliases(t *testing.T) {
	projectCmd := NewProjectCmd(serviceproject.NewProjectServiceMock())

	userCmd, _, err := projectCmd.Find([]string{"user"})
	if err != nil {
		t.Fatalf("expected user subcommand to be registered, got %v", err)
	}

	if !contains(userCmd.Aliases, "users") {
		t.Fatalf("expected user command alias %q, got %v", "users", userCmd.Aliases)
	}

	listCmd, _, err := projectCmd.Find([]string{"user", "list"})
	if err != nil {
		t.Fatalf("expected user list subcommand to be registered, got %v", err)
	}

	if !contains(listCmd.Aliases, "ls") {
		t.Fatalf("expected list command alias %q, got %v", "ls", listCmd.Aliases)
	}
}

func TestProjectUserSubCmd_Structure_List_Flags(t *testing.T) {
	projectCmd := NewProjectCmd(serviceproject.NewProjectServiceMock())

	listCmd, _, err := projectCmd.Find([]string{"user", "list"})
	if err != nil {
		t.Fatalf("expected user list subcommand to be registered, got %v", err)
	}

	for _, flagName := range []string{"tenant-id", "project"} {
		if listCmd.Flags().Lookup(flagName) == nil {
			t.Fatalf("expected --%s flag to be registered", flagName)
		}
	}
}

func TestProjectUserSubCmd_Structure_List_WithAllFlags(t *testing.T) {
	mockService := serviceproject.NewProjectServiceMock()

	var capturedTenant string
	var capturedProject string

	mockService.ListUsersFunc = func(cmd *cobra.Command, args []string) error {
		capturedTenant, _ = cmd.Flags().GetString("tenant-id")
		capturedProject, _ = cmd.Flags().GetString("project")
		cmd.Println("Mock: users listed")
		return nil
	}

	projectCmd := NewProjectCmd(mockService)

	commandOutput := new(bytes.Buffer)
	projectCmd.SetOut(commandOutput)
	projectCmd.SetErr(commandOutput)
	projectCmd.SetArgs([]string{
		"user", "list",
		"--tenant-id", "tenant-123",
		"--project", "project-123",
	})

	if err := projectCmd.Execute(); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if capturedTenant != "tenant-123" || capturedProject != "project-123" {
		t.Fatalf("unexpected captured flags: tenant=%q project=%q", capturedTenant, capturedProject)
	}

	if commandOutput.String() != "Mock: users listed\n" {
		t.Fatalf("expected mock output, got %q", commandOutput.String())
	}
}

func TestProjectUserSubCmd_Structure_List_MissingTenant(t *testing.T) {
	mockService := serviceproject.NewProjectServiceMock()
	mockService.ListUsersFunc = func(cmd *cobra.Command, args []string) error {
		t.Fatal("ListUsers should not be called when --tenant-id is missing")
		return nil
	}

	projectCmd := NewProjectCmd(mockService)
	projectCmd.SetOut(new(bytes.Buffer))
	projectCmd.SetErr(new(bytes.Buffer))
	projectCmd.SetArgs([]string{
		"user", "list",
		"--project", "project-123",
	})

	err := projectCmd.Execute()
	if err == nil {
		t.Fatal("expected error when --tenant-id is missing")
	}

	if !strings.Contains(err.Error(), "required flag(s)") || !strings.Contains(err.Error(), "\"tenant-id\"") {
		t.Fatalf("expected missing --tenant-id error, got %v", err)
	}
}

func TestProjectUserSubCmd_Structure_List_MissingProject(t *testing.T) {
	mockService := serviceproject.NewProjectServiceMock()
	mockService.ListUsersFunc = func(cmd *cobra.Command, args []string) error {
		t.Fatal("ListUsers should not be called when --project is missing")
		return nil
	}

	projectCmd := NewProjectCmd(mockService)
	projectCmd.SetOut(new(bytes.Buffer))
	projectCmd.SetErr(new(bytes.Buffer))
	projectCmd.SetArgs([]string{
		"user", "list",
		"--tenant-id", "tenant-123",
	})

	err := projectCmd.Execute()
	if err == nil {
		t.Fatal("expected error when --project is missing")
	}

	if !strings.Contains(err.Error(), "required flag(s)") || !strings.Contains(err.Error(), "\"project\"") {
		t.Fatalf("expected missing --project error, got %v", err)
	}
}
