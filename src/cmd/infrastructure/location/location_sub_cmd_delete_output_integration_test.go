package cmd_location

import (
	"bytes"
	"errors"
	"testing"

	"github.com/cubbit/composer-cli/v2/src/api"
	"github.com/cubbit/composer-cli/v2/src/configuration/configuration_models"
	"github.com/cubbit/composer-cli/v2/src/service"
	"github.com/spf13/cobra"
)

func newDeleteIntegrationCommand(mockAPI *api.MockLocationAPI, mockProcessAPI *api.MockProcessAPI) (*cobra.Command, *bytes.Buffer, *bytes.Buffer) {
	locationService := service.NewLocationService(setupDescribeMockConfig(), mockAPI, nil, mockProcessAPI)

	locationCmd := NewLocationCmd(&locationService)
	locationCmd.PersistentFlags().String("output", "human", "Output format")
	locationCmd.PersistentFlags().Bool("no-headers", false, "No headers")
	locationCmd.PersistentFlags().Bool("quiet", false, "Quiet mode")

	stdout := new(bytes.Buffer)
	stderr := new(bytes.Buffer)
	locationCmd.SetOut(stdout)
	locationCmd.SetErr(stderr)

	return locationCmd, stdout, stderr
}

func dryRunAPI(preflight func() (*api.InfraClusterDeletePreflightResponse, error)) *api.MockLocationAPI {
	return &api.MockLocationAPI{
		PreflightDeleteFunc: func(configuration_models.EndpointsV2, string, string, string) (*api.InfraClusterDeletePreflightResponse, error) {
			return preflight()
		},
		DeleteFunc: func(configuration_models.EndpointsV2, string, string, string) (*api.InfraClusterDeleteResponse, error) {
			return nil, errors.New("unexpected delete call")
		},
	}
}

func TestLocationSubCmd_Delete_DryRun_Output_Human(t *testing.T) {
	cmd, stdout, stderr := newDeleteIntegrationCommand(dryRunAPI(func() (*api.InfraClusterDeletePreflightResponse, error) {
		return &api.InfraClusterDeletePreflightResponse{CanDelete: true}, nil
	}), &api.MockProcessAPI{})
	cmd.SetArgs([]string{"delete", "--cluster-id", "cluster-1", "--dry-run"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if stdout.String() != "Location cluster-1 can be deleted\n" {
		t.Errorf("Unexpected stdout %q", stdout.String())
	}

	if stderr.String() != "" {
		t.Errorf("Unexpected stderr %q", stderr.String())
	}
}

func TestLocationSubCmd_Delete_DryRun_Output_JSON(t *testing.T) {
	cmd, stdout, stderr := newDeleteIntegrationCommand(dryRunAPI(func() (*api.InfraClusterDeletePreflightResponse, error) {
		return &api.InfraClusterDeletePreflightResponse{CanDelete: true}, nil
	}), &api.MockProcessAPI{})
	cmd.SetArgs([]string{"delete", "--cluster-id", "cluster-1", "--dry-run", "--output", "json"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	expected := "{\n  \"can_delete\": true\n}\n"
	if stdout.String() != expected {
		t.Errorf("JSON snapshot mismatch\nexpected:\n%s\nactual:\n%s", expected, stdout.String())
	}

	if stderr.String() != "" {
		t.Errorf("Unexpected stderr %q", stderr.String())
	}
}

func TestLocationSubCmd_Delete_DryRun_Output_YAML(t *testing.T) {
	cmd, stdout, stderr := newDeleteIntegrationCommand(dryRunAPI(func() (*api.InfraClusterDeletePreflightResponse, error) {
		return &api.InfraClusterDeletePreflightResponse{CanDelete: true}, nil
	}), &api.MockProcessAPI{})
	cmd.SetArgs([]string{"delete", "--cluster-id", "cluster-1", "--dry-run", "--output", "yaml"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if stdout.String() != "can_delete: true\n" {
		t.Errorf("YAML snapshot mismatch, got %q", stdout.String())
	}

	if stderr.String() != "" {
		t.Errorf("Unexpected stderr %q", stderr.String())
	}
}

func TestLocationSubCmd_Delete_BlockedByProfiles_Output(t *testing.T) {
	cmd, stdout, stderr := newDeleteIntegrationCommand(dryRunAPI(func() (*api.InfraClusterDeletePreflightResponse, error) {
		return nil, &api.InfraClusterConflictError{
			Reason:        api.InfraClusterConflictReasonProfileInstalled,
			ConflictsWith: "ProfileGateway,ProfileOffloader",
		}
	}), &api.MockProcessAPI{})
	cmd.SetArgs([]string{"delete", "--cluster-id", "cluster-1"})

	err := cmd.Execute()
	if err == nil {
		t.Fatal("Expected a non-nil error so the process exits non-zero")
	}

	if stdout.String() != "" {
		t.Errorf("Unexpected stdout %q", stdout.String())
	}

	expected := "ERR location cluster-1 cannot be deleted: the profiles ProfileGateway, ProfileOffloader are still installed; delete the gateway or swarm using it first\n"
	if stderr.String() != expected {
		t.Errorf("Stderr mismatch\nexpected:\n%s\nactual:\n%s", expected, stderr.String())
	}
}

func TestLocationSubCmd_Delete_ClusterUnreachable_Output(t *testing.T) {
	cmd, stdout, stderr := newDeleteIntegrationCommand(dryRunAPI(func() (*api.InfraClusterDeletePreflightResponse, error) {
		return nil, &api.InfraClusterDeletionUnavailableError{
			Reason:    api.InfraClusterDeletionUnavailableReasonClusterUnreachable,
			ClusterID: "cluster-1",
		}
	}), &api.MockProcessAPI{})
	cmd.SetArgs([]string{"delete", "--cluster-id", "cluster-1", "--dry-run"})

	err := cmd.Execute()
	if err == nil {
		t.Fatal("Expected a non-nil error so the process exits non-zero")
	}

	if stdout.String() != "" {
		t.Errorf("Unexpected stdout %q", stdout.String())
	}

	expected := "ERR location cluster-1 cannot be reached: the connection to the location is not healthy\n"
	if stderr.String() != expected {
		t.Errorf("Stderr mismatch\nexpected:\n%s\nactual:\n%s", expected, stderr.String())
	}
}

func TestLocationSubCmd_Delete_Output_Success(t *testing.T) {
	mockAPI := &api.MockLocationAPI{
		PreflightDeleteFunc: func(configuration_models.EndpointsV2, string, string, string) (*api.InfraClusterDeletePreflightResponse, error) {
			return &api.InfraClusterDeletePreflightResponse{CanDelete: true}, nil
		},
		DeleteFunc: func(configuration_models.EndpointsV2, string, string, string) (*api.InfraClusterDeleteResponse, error) {
			return &api.InfraClusterDeleteResponse{ID: "process-1"}, nil
		},
	}
	mockProcessAPI := &api.MockProcessAPI{
		GetProcessFunc: func(configuration_models.EndpointsV2, string, string, string) (*api.Process, error) {
			return &api.Process{Type: api.ProcessTypeClusterDeletion, Status: api.ProcessStatusSuccess}, nil
		},
	}

	cmd, stdout, stderr := newDeleteIntegrationCommand(mockAPI, mockProcessAPI)
	cmd.SetArgs([]string{"delete", "--cluster-id", "cluster-1"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	expected := "Location cluster-1 deletion started (process process-1)\nLocation cluster-1 deleted successfully\n"
	if stdout.String() != expected {
		t.Errorf("Stdout mismatch\nexpected:\n%s\nactual:\n%s", expected, stdout.String())
	}

	if stderr.String() != "" {
		t.Errorf("Unexpected stderr %q", stderr.String())
	}
}
