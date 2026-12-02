package cmd_project

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"github.com/cubbit/composer-cli/v2/src/api"
	"github.com/cubbit/composer-cli/v2/src/configuration/configuration_handler"
	"github.com/cubbit/composer-cli/v2/src/configuration/configuration_models"
	serviceproject "github.com/cubbit/composer-cli/v2/src/service/project"
)

func newTestProjectConfig() *configuration_handler.MockConfigurationHandler {
	mockCfg := configuration_handler.NewMockConfigurationHandler()
	mockCfg.GetActiveProfileFunc = func() (configuration_models.ProfileV2, error) {
		return configuration_models.ProfileV2{
			Output:         configuration_models.OutputHuman,
			APIKey:         "test-api-key",
			OrganizationID: "test-org-id",
			Endpoints: configuration_models.EndpointsV2{
				CH:  "https://ch.example.com",
				IAM: "https://iam.example.com",
			},
		}, nil
	}
	mockCfg.GetEndpointsFunc = func() (configuration_models.EndpointsV2, error) {
		return configuration_models.EndpointsV2{
			CH:  "https://ch.example.com",
			IAM: "https://iam.example.com",
		}, nil
	}
	mockCfg.GetAPIKeyFunc = func() (string, error) {
		return "test-api-key", nil
	}
	mockCfg.GetOrganizationIDFunc = func() (string, error) {
		return "test-org-id", nil
	}
	return mockCfg
}

func setupProjectCreateCommand(projectService serviceproject.ProjectServiceInterface) (*bytes.Buffer, func([]string) error) {
	commandOutput := new(bytes.Buffer)

	projectCmd := NewProjectCmd(projectService)
	projectCmd.PersistentFlags().String("output", "human", "Output format")
	projectCmd.PersistentFlags().Bool("quiet", false, "Quiet mode")
	projectCmd.PersistentFlags().Bool("no-headers", false, "Suppress table headers")
	projectCmd.SetOut(commandOutput)
	projectCmd.SetErr(commandOutput)

	return commandOutput, func(args []string) error {
		projectCmd.SetArgs(args)
		return projectCmd.Execute()
	}
}

func TestProjectSubCmd_Create_Integration_Success(t *testing.T) {
	mockCfg := newTestProjectConfig()

	mockProjectAPI := &api.MockProjectAPI{
		CreateFunc: func(
			endpoints configuration_models.EndpointsV2,
			apiKey string,
			tenantID string,
			request *api.CreateProjectRequestBody,
		) (*api.ProjectIDResponseModel, error) {
			if endpoints.CH != "https://ch.example.com" {
				t.Fatalf("expected CH endpoint to be propagated, got %q", endpoints.CH)
			}
			if apiKey != "test-api-key" {
				t.Fatalf("expected api key to be propagated, got %q", apiKey)
			}
			if tenantID != "tenant-123" {
				t.Fatalf("expected tenant ID %q, got %q", "tenant-123", tenantID)
			}
			if request.Name != "My Project" {
				t.Fatalf("expected project name %q, got %q", "My Project", request.Name)
			}
			if request.Description != "A test project" {
				t.Fatalf("expected project description %q, got %q", "A test project", request.Description)
			}
			if request.ImageURL != "https://example.com/project.png" {
				t.Fatalf("expected project image URL %q, got %q", "https://example.com/project.png", request.ImageURL)
			}

			return &api.ProjectIDResponseModel{
				ID:     "project-123",
				UserID: "user-123",
			}, nil
		},
	}

	projectService := serviceproject.NewProjectService(mockCfg, mockProjectAPI)
	commandOutput, execute := setupProjectCreateCommand(projectService)

	err := execute([]string{
		"create",
		"--tenant-id", "tenant-123",
		"--name", "My Project",
		"--description", "A test project",
		"--image-url", "https://example.com/project.png",
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	expected := "Project ID: project-123\n"
	if commandOutput.String() != expected {
		t.Fatalf("expected output %q, got %q", expected, commandOutput.String())
	}
}

func TestProjectSubCmd_Create_Integration_WithoutDescription(t *testing.T) {
	mockCfg := newTestProjectConfig()

	mockProjectAPI := &api.MockProjectAPI{
		CreateFunc: func(
			_ configuration_models.EndpointsV2,
			_ string,
			_ string,
			request *api.CreateProjectRequestBody,
		) (*api.ProjectIDResponseModel, error) {
			if request.Description != "" {
				t.Fatalf("expected empty description, got %q", request.Description)
			}

			return &api.ProjectIDResponseModel{ID: "project-123", UserID: "user-123"}, nil
		},
	}

	projectService := serviceproject.NewProjectService(mockCfg, mockProjectAPI)
	_, execute := setupProjectCreateCommand(projectService)

	err := execute([]string{
		"create",
		"--tenant-id", "tenant-123",
		"--name", "My Project",
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
}

func TestProjectSubCmd_Create_Integration_APIError(t *testing.T) {
	mockCfg := newTestProjectConfig()

	mockProjectAPI := &api.MockProjectAPI{
		CreateFunc: func(
			_ configuration_models.EndpointsV2,
			_ string,
			_ string,
			_ *api.CreateProjectRequestBody,
		) (*api.ProjectIDResponseModel, error) {
			return nil, fmt.Errorf("internal server error")
		},
	}

	projectService := serviceproject.NewProjectService(mockCfg, mockProjectAPI)
	commandOutput, execute := setupProjectCreateCommand(projectService)

	err := execute([]string{
		"create",
		"--tenant-id", "tenant-123",
		"--name", "My Project",
	})
	if err != nil {
		t.Fatalf("expected no error from Execute (Run prints errors, doesn't return them), got %v", err)
	}

	output := commandOutput.String()
	if !strings.Contains(output, "failed request to create the project") {
		t.Fatalf("expected output to contain %q, got %q", "failed request to create the project", output)
	}
	if !strings.Contains(output, "internal server error") {
		t.Fatalf("expected output to contain %q, got %q", "internal server error", output)
	}
}

func TestProjectSubCmd_Create_Integration_ConfigError(t *testing.T) {
	mockCfg := configuration_handler.NewMockConfigurationHandler()
	mockCfg.GetEndpointsFunc = func() (configuration_models.EndpointsV2, error) {
		return configuration_models.EndpointsV2{}, fmt.Errorf("error while loading file path configuration")
	}

	projectService := serviceproject.NewProjectService(mockCfg, &api.MockProjectAPI{})
	commandOutput, execute := setupProjectCreateCommand(projectService)

	err := execute([]string{
		"create",
		"--tenant-id", "tenant-123",
		"--name", "My Project",
	})
	if err != nil {
		t.Fatalf("expected no error from Execute (Run prints errors), got %v", err)
	}

	if !strings.Contains(commandOutput.String(), "error while loading file path configuration") {
		t.Fatalf("expected config error in output, got %q", commandOutput.String())
	}
}

func TestProjectSubCmd_Create_Integration_EmptyRequiredFlags(t *testing.T) {
	tests := []struct {
		name string
		args []string
	}{
		{
			name: "empty tenant-id",
			args: []string{"create", "--tenant-id", "", "--name", "My Project"},
		},
		{
			name: "empty name",
			args: []string{"create", "--tenant-id", "tenant-123", "--name", ""},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockCfg := newTestProjectConfig()

			mockProjectAPI := &api.MockProjectAPI{
				CreateFunc: func(
					_ configuration_models.EndpointsV2,
					_ string,
					_ string,
					_ *api.CreateProjectRequestBody,
				) (*api.ProjectIDResponseModel, error) {
					t.Fatal("Create should not be called when a required flag is empty")
					return nil, nil
				},
			}

			projectService := serviceproject.NewProjectService(mockCfg, mockProjectAPI)
			commandOutput, execute := setupProjectCreateCommand(projectService)

			if err := execute(tt.args); err != nil {
				t.Fatalf("expected no error from Execute (Run prints errors), got %v", err)
			}

			if !strings.Contains(commandOutput.String(), "required field cannot be empty") {
				t.Fatalf("expected empty field error in output, got %q", commandOutput.String())
			}
		})
	}
}
