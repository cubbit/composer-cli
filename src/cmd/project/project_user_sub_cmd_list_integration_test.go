package cmd_project

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/cubbit/composer-cli/v2/src/api"
	"github.com/cubbit/composer-cli/v2/src/configuration/configuration_handler"
	"github.com/cubbit/composer-cli/v2/src/configuration/configuration_models"
	serviceproject "github.com/cubbit/composer-cli/v2/src/service/project"
)

func projectUsersFixture() *api.ProjectUsersList {
	aliceAccount := "account-alice"
	createdAt := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)

	return &api.ProjectUsersList{
		Users: []api.ProjectUser{
			{
				ID:        "user-1",
				Name:      "Alice",
				ProjectID: "project-123",
				AccountID: &aliceAccount,
				CreatedAt: createdAt,
				Status:    "active",
				IsRoot:    false,
				TenantID:  "tenant-123",
			},
			{
				ID:        "user-2",
				Name:      "Bob",
				ProjectID: "project-123",
				CreatedAt: createdAt,
				Status:    "active",
				IsRoot:    false,
				TenantID:  "tenant-123",
			},
		},
	}
}

func TestProjectUserSubCmd_List_Integration_Success(t *testing.T) {
	mockCfg := newTestProjectConfig()

	mockProjectAPI := &api.MockProjectAPI{
		ListUsersFunc: func(
			endpoints configuration_models.EndpointsV2,
			apiKey string,
			tenantID string,
			projectID string,
		) (*api.ProjectUsersList, error) {
			if endpoints.IAM != "https://iam.example.com" {
				t.Fatalf("expected IAM endpoint to be propagated, got %q", endpoints.IAM)
			}
			if apiKey != "test-api-key" {
				t.Fatalf("expected api key to be propagated, got %q", apiKey)
			}
			if tenantID != "tenant-123" {
				t.Fatalf("expected tenant ID %q, got %q", "tenant-123", tenantID)
			}
			if projectID != "project-123" {
				t.Fatalf("expected project ID %q, got %q", "project-123", projectID)
			}

			return projectUsersFixture(), nil
		},
	}

	projectService := serviceproject.NewProjectService(mockCfg, mockProjectAPI)
	commandOutput, execute := setupProjectCreateCommand(projectService)

	err := execute([]string{
		"user", "list",
		"--tenant-id", "tenant-123",
		"--project", "project-123",
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	expected := strings.TrimSpace(`
╭────────┬──────────┬─────────────┬───────────────┬────────┬─────────┬─────────────────────╮
│ ID     │ Username │ Project ID  │ Account ID    │ Status │ Is Root │ Created At          │
├────────┼──────────┼─────────────┼───────────────┼────────┼─────────┼─────────────────────┤
│ user-1 │ Alice    │ project-123 │ account-alice │ active │ false   │ 2026-01-02 03:04:05 │
│ user-2 │ Bob      │ project-123 │               │ active │ false   │ 2026-01-02 03:04:05 │
╰────────┴──────────┴─────────────┴───────────────┴────────┴─────────┴─────────────────────╯
`)

	if strings.TrimSpace(commandOutput.String()) != expected {
		t.Fatalf("expected output %q, got %q", expected, commandOutput.String())
	}
}

func TestProjectUserSubCmd_List_Integration_Empty(t *testing.T) {
	mockCfg := newTestProjectConfig()

	mockProjectAPI := &api.MockProjectAPI{
		ListUsersFunc: func(
			_ configuration_models.EndpointsV2,
			_ string,
			_ string,
			_ string,
		) (*api.ProjectUsersList, error) {
			return &api.ProjectUsersList{Users: []api.ProjectUser{}}, nil
		},
	}

	projectService := serviceproject.NewProjectService(mockCfg, mockProjectAPI)
	commandOutput, execute := setupProjectCreateCommand(projectService)

	err := execute([]string{
		"user", "list",
		"--tenant-id", "tenant-123",
		"--project", "project-123",
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	expected := "No users found for this project."
	if strings.TrimSpace(commandOutput.String()) != expected {
		t.Fatalf("expected output %q, got %q", expected, commandOutput.String())
	}
}

func TestProjectUserSubCmd_List_Integration_APIError(t *testing.T) {
	mockCfg := newTestProjectConfig()

	mockProjectAPI := &api.MockProjectAPI{
		ListUsersFunc: func(
			_ configuration_models.EndpointsV2,
			_ string,
			_ string,
			_ string,
		) (*api.ProjectUsersList, error) {
			return nil, fmt.Errorf("internal server error")
		},
	}

	projectService := serviceproject.NewProjectService(mockCfg, mockProjectAPI)
	commandOutput, execute := setupProjectCreateCommand(projectService)

	err := execute([]string{
		"user", "list",
		"--tenant-id", "tenant-123",
		"--project", "project-123",
	})
	if err != nil {
		t.Fatalf("expected no error from Execute (Run prints errors), got %v", err)
	}

	expected := "ERR failed request to list project users: internal server error"
	if strings.TrimSpace(commandOutput.String()) != expected {
		t.Fatalf("expected output %q, got %q", expected, commandOutput.String())
	}
}

func TestProjectUserSubCmd_List_Integration_ConfigError(t *testing.T) {
	mockCfg := configuration_handler.NewMockConfigurationHandler()
	mockCfg.GetEndpointsFunc = func() (configuration_models.EndpointsV2, error) {
		return configuration_models.EndpointsV2{}, fmt.Errorf("error while loading file path configuration")
	}

	projectService := serviceproject.NewProjectService(mockCfg, &api.MockProjectAPI{})
	commandOutput, execute := setupProjectCreateCommand(projectService)

	err := execute([]string{
		"user", "list",
		"--tenant-id", "tenant-123",
		"--project", "project-123",
	})
	if err != nil {
		t.Fatalf("expected no error from Execute (Run prints errors), got %v", err)
	}

	expected := "ERR error while loading file path configuration: error while loading file path configuration"
	if strings.TrimSpace(commandOutput.String()) != expected {
		t.Fatalf("expected output %q, got %q", expected, commandOutput.String())
	}
}

func TestProjectUserSubCmd_List_Integration_EmptyRequiredFlags(t *testing.T) {
	tests := []struct {
		name     string
		args     []string
		expected string
	}{
		{
			name:     "empty tenant",
			args:     []string{"user", "list", "--tenant-id", "", "--project", "project-123"},
			expected: "ERR required field cannot be empty: tenant-id",
		},
		{
			name:     "empty project",
			args:     []string{"user", "list", "--tenant-id", "tenant-123", "--project", ""},
			expected: "ERR required field cannot be empty: project",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockCfg := newTestProjectConfig()

			mockProjectAPI := &api.MockProjectAPI{
				ListUsersFunc: func(
					_ configuration_models.EndpointsV2,
					_ string,
					_ string,
					_ string,
				) (*api.ProjectUsersList, error) {
					t.Fatal("ListUsers should not be called when a required flag is empty")
					return nil, nil
				},
			}

			projectService := serviceproject.NewProjectService(mockCfg, mockProjectAPI)
			commandOutput, execute := setupProjectCreateCommand(projectService)

			if err := execute(tt.args); err != nil {
				t.Fatalf("expected no error from Execute (Run prints errors), got %v", err)
			}

			if strings.TrimSpace(commandOutput.String()) != tt.expected {
				t.Fatalf("expected output %q, got %q", tt.expected, commandOutput.String())
			}
		})
	}
}
