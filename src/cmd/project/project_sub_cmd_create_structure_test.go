package cmd_project

import (
	"bytes"
	"strings"
	"testing"

	serviceproject "github.com/cubbit/composer-cli/v2/src/service/project"
	"github.com/spf13/cobra"
)

func TestProjectCmd_Structure_Wiring(t *testing.T) {
	projectCmd := NewProjectCmd(serviceproject.NewProjectServiceMock())

	if projectCmd.Use != "project" {
		t.Fatalf("expected project command use %q, got %q", "project", projectCmd.Use)
	}

	createCmd, _, err := projectCmd.Find([]string{"create"})
	if err != nil {
		t.Fatalf("expected create subcommand to be registered, got %v", err)
	}

	if createCmd.Use != "create" {
		t.Fatalf("expected create subcommand use %q, got %q", "create", createCmd.Use)
	}
}

func TestProjectCmd_Structure_Aliases(t *testing.T) {
	projectCmd := NewProjectCmd(serviceproject.NewProjectServiceMock())

	if !contains(projectCmd.Aliases, "projects") {
		t.Fatalf("expected project command alias %q, got %v", "projects", projectCmd.Aliases)
	}

	createCmd, _, err := projectCmd.Find([]string{"create"})
	if err != nil {
		t.Fatalf("expected create subcommand to be registered, got %v", err)
	}

	if !contains(createCmd.Aliases, "new") {
		t.Fatalf("expected create command alias %q, got %v", "new", createCmd.Aliases)
	}
}

func TestProjectSubCmd_Structure_Create_Flags(t *testing.T) {
	projectCmd := NewProjectCmd(serviceproject.NewProjectServiceMock())

	createCmd, _, err := projectCmd.Find([]string{"create"})
	if err != nil {
		t.Fatalf("expected create subcommand to be registered, got %v", err)
	}

	for _, flagName := range []string{"tenant-id", "name", "description", "image-url"} {
		if createCmd.Flags().Lookup(flagName) == nil {
			t.Fatalf("expected --%s flag to be registered", flagName)
		}
	}
}

func TestProjectSubCmd_Structure_Create_WithAllFlags(t *testing.T) {
	mockService := serviceproject.NewProjectServiceMock()

	var capturedTenant string
	var capturedName string
	var capturedDescription string

	mockService.CreateFunc = func(cmd *cobra.Command, args []string) error {
		capturedTenant, _ = cmd.Flags().GetString("tenant-id")
		capturedName, _ = cmd.Flags().GetString("name")
		capturedDescription, _ = cmd.Flags().GetString("description")
		cmd.Println("Mock: project created")
		return nil
	}

	projectCmd := NewProjectCmd(mockService)

	commandOutput := new(bytes.Buffer)
	projectCmd.SetOut(commandOutput)
	projectCmd.SetErr(commandOutput)
	projectCmd.SetArgs([]string{
		"create",
		"--tenant-id", "tenant-123",
		"--name", "My Project",
		"--description", "A test project",
	})

	if err := projectCmd.Execute(); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if capturedTenant != "tenant-123" || capturedName != "My Project" || capturedDescription != "A test project" {
		t.Fatalf(
			"unexpected captured flags: tenant=%q name=%q description=%q",
			capturedTenant,
			capturedName,
			capturedDescription,
		)
	}

	if commandOutput.String() != "Mock: project created\n" {
		t.Fatalf("expected mock output, got %q", commandOutput.String())
	}
}

func TestProjectSubCmd_Structure_Create_ThroughAliases(t *testing.T) {
	mockService := serviceproject.NewProjectServiceMock()

	called := false
	mockService.CreateFunc = func(cmd *cobra.Command, args []string) error {
		called = true
		return nil
	}

	projectCmd := NewProjectCmd(mockService)
	projectCmd.SetOut(new(bytes.Buffer))
	projectCmd.SetErr(new(bytes.Buffer))
	projectCmd.SetArgs([]string{
		"new",
		"--tenant-id", "tenant-123",
		"--name", "My Project",
	})

	if err := projectCmd.Execute(); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if !called {
		t.Fatal("expected Create to be called through the create command alias")
	}
}

func TestProjectSubCmd_Structure_Create_MissingTenant(t *testing.T) {
	mockService := serviceproject.NewProjectServiceMock()
	mockService.CreateFunc = func(cmd *cobra.Command, args []string) error {
		t.Fatal("Create should not be called when --tenant-id is missing")
		return nil
	}

	projectCmd := NewProjectCmd(mockService)
	projectCmd.SetOut(new(bytes.Buffer))
	projectCmd.SetErr(new(bytes.Buffer))
	projectCmd.SetArgs([]string{
		"create",
		"--name", "My Project",
	})

	err := projectCmd.Execute()
	if err == nil {
		t.Fatal("expected error when --tenant-id is missing")
	}

	if !strings.Contains(err.Error(), "required flag(s)") || !strings.Contains(err.Error(), "\"tenant-id\"") {
		t.Fatalf("expected missing --tenant-id error, got %v", err)
	}
}

func TestProjectSubCmd_Structure_Create_MissingName(t *testing.T) {
	mockService := serviceproject.NewProjectServiceMock()
	mockService.CreateFunc = func(cmd *cobra.Command, args []string) error {
		t.Fatal("Create should not be called when --name is missing")
		return nil
	}

	projectCmd := NewProjectCmd(mockService)
	projectCmd.SetOut(new(bytes.Buffer))
	projectCmd.SetErr(new(bytes.Buffer))
	projectCmd.SetArgs([]string{
		"create",
		"--tenant-id", "tenant-123",
	})

	err := projectCmd.Execute()
	if err == nil {
		t.Fatal("expected error when --name is missing")
	}

	if !strings.Contains(err.Error(), "required flag(s)") || !strings.Contains(err.Error(), "\"name\"") {
		t.Fatalf("expected missing --name error, got %v", err)
	}
}

func contains(values []string, expected string) bool {
	for _, value := range values {
		if value == expected {
			return true
		}
	}

	return false
}
