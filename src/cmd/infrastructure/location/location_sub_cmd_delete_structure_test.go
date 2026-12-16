package cmd_location

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/cubbit/composer-cli/v2/src/service"
	"github.com/spf13/cobra"
)

func TestLocationSubCmd_Structure_Delete(t *testing.T) {
	mockService := service.NewLocationServiceMock()

	mockService.DeleteFunc = func(cmd *cobra.Command, args []string) error {
		cmd.Println("Mock: Location deleted successfully")
		return nil
	}

	locationCmd := NewLocationCmd(mockService)

	commandOutput := new(bytes.Buffer)
	locationCmd.SetOut(commandOutput)
	locationCmd.SetErr(commandOutput)
	locationCmd.SetArgs([]string{
		"delete",
		"--cluster-id", "cluster-1",
	})

	if err := locationCmd.Execute(); err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if commandOutput.String() != "Mock: Location deleted successfully\n" {
		t.Fatalf("Unexpected output %q", commandOutput.String())
	}
}

func TestLocationSubCmd_Structure_DeleteRequiresClusterID(t *testing.T) {
	mockService := service.NewLocationServiceMock()

	locationCmd := NewLocationCmd(mockService)

	commandOutput := new(bytes.Buffer)
	locationCmd.SetOut(commandOutput)
	locationCmd.SetErr(commandOutput)
	locationCmd.SetArgs([]string{
		"delete",
	})

	err := locationCmd.Execute()
	if err == nil {
		t.Fatal("Expected an error when --cluster-id is missing")
	}
	if !strings.Contains(err.Error(), "cluster-id") {
		t.Fatalf("Expected an error about the required cluster-id flag, got %v", err)
	}

	if !strings.Contains(commandOutput.String(), "ERR --cluster-id is required") {
		t.Fatalf("Expected the missing flag to be rendered on stderr, got %q", commandOutput.String())
	}
}

func TestLocationSubCmd_Structure_DeleteHasDryRunFlag(t *testing.T) {
	deleteCmd := NewLocationSubCmdDelete(service.NewLocationServiceMock())

	flag := deleteCmd.Flags().Lookup("dry-run")
	if flag == nil {
		t.Fatal("Expected a --dry-run flag")
	}
	if flag.DefValue != "false" {
		t.Fatalf("Expected --dry-run to default to false, got %q", flag.DefValue)
	}
}

func TestLocationSubCmd_Structure_DeleteReturnsAndRendersError(t *testing.T) {
	const failure = "location cluster-1 cannot be deleted: the profiles ProfileGateway, ProfileOffloader are still installed"

	mockService := service.NewLocationServiceMock()
	mockService.DeleteFunc = func(cmd *cobra.Command, args []string) error {
		return errors.New(failure)
	}

	locationCmd := NewLocationCmd(mockService)

	commandOutput := new(bytes.Buffer)
	commandErr := new(bytes.Buffer)
	locationCmd.SetOut(commandOutput)
	locationCmd.SetErr(commandErr)
	locationCmd.SetArgs([]string{
		"delete",
		"--cluster-id", "cluster-1",
	})

	err := locationCmd.Execute()
	if err == nil {
		t.Fatal("Expected the service error to be returned")
	}
	if err.Error() != failure {
		t.Fatalf("Expected the service error to be returned as-is, got %v", err)
	}

	stderr := commandErr.String()
	if !strings.Contains(stderr, "ERR") || !strings.Contains(stderr, failure) {
		t.Fatalf("Expected the error in the ERR format, got %q", stderr)
	}
	if strings.Count(stderr, failure) != 1 {
		t.Fatalf("Expected the error to be printed exactly once, got %q", stderr)
	}
	if strings.Contains(stderr, "Error:") || strings.Contains(stderr, "Usage:") {
		t.Fatalf("Expected no cobra error prefix or usage block, got %q", stderr)
	}
	if commandOutput.String() != "" {
		t.Fatalf("Expected nothing on stdout, got %q", commandOutput.String())
	}
}
