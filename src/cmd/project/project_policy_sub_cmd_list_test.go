package cmd_project

import (
	"strings"
	"testing"
	"time"

	"github.com/cubbit/composer-cli/v2/src/api"
	"github.com/cubbit/composer-cli/v2/src/configuration/configuration_models"
	serviceproject "github.com/cubbit/composer-cli/v2/src/service/project"
)

func projectPolicyOutputAPI() *api.MockProjectAPI {
	return &api.MockProjectAPI{
		ListPoliciesFunc: func(
			_ configuration_models.EndpointsV2,
			_ string,
			_ string,
			_ string,
			_ int,
			_ int,
		) (*api.GenericPaginatedResponse[api.ProjectPolicyListItem], error) {
			return &api.GenericPaginatedResponse[api.ProjectPolicyListItem]{
				Data: []api.ProjectPolicyListItem{
					{
						ID:          "policy-member",
						Name:        "Member",
						Description: "Member role",
						Version:     "3",
						CreatedAt:   time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC),
					},
				},
			}, nil
		},
	}
}

func TestProjectPolicySubCmd_List_Structure_Wiring(t *testing.T) {
	projectCmd := NewProjectCmd(serviceproject.NewProjectServiceMock())

	listCmd, _, err := projectCmd.Find([]string{"policy", "list"})
	if err != nil {
		t.Fatalf("expected policy list subcommand to be registered, got %v", err)
	}

	if listCmd.Use != "list" {
		t.Fatalf("expected list use %q, got %q", "list", listCmd.Use)
	}

	for _, flagName := range []string{"tenant-id", "project"} {
		if listCmd.Flags().Lookup(flagName) == nil {
			t.Fatalf("expected --%s flag", flagName)
		}
	}
}

func TestProjectPolicySubCmd_List_Output_Human(t *testing.T) {
	mockCfg := newTestProjectConfig()
	projectService := serviceproject.NewProjectService(mockCfg, projectPolicyOutputAPI())
	commandOutput, execute := setupProjectCreateCommand(projectService)

	if err := execute([]string{
		"policy", "list",
		"--tenant-id", "tenant-123",
		"--project", "project-123",
	}); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	expected := strings.TrimSpace(`
╭───────────────┬────────┬─────────────┬─────────┬─────────────────────╮
│ ID            │ Name   │ Description │ Version │ Created At          │
├───────────────┼────────┼─────────────┼─────────┼─────────────────────┤
│ policy-member │ Member │ Member role │ 3       │ 2026-01-02 03:04:05 │
╰───────────────┴────────┴─────────────┴─────────┴─────────────────────╯
`)

	if strings.TrimSpace(commandOutput.String()) != expected {
		t.Fatalf("human output mismatch\nexpected:\n%s\nactual:\n%s", expected, commandOutput.String())
	}
}

func TestProjectPolicySubCmd_List_Output_JSON(t *testing.T) {
	mockCfg := newTestProjectConfig()
	projectService := serviceproject.NewProjectService(mockCfg, projectPolicyOutputAPI())
	commandOutput, execute := setupProjectCreateCommand(projectService)

	if err := execute([]string{
		"policy", "list",
		"--tenant-id", "tenant-123",
		"--project", "project-123",
		"--output", "json",
	}); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	expected := `[
  {
    "id": "policy-member",
    "name": "Member",
    "description": "Member role",
    "created_at": "2026-01-02T03:04:05Z",
    "updated_at": "0001-01-01T00:00:00Z",
    "version": "3",
    "author_id": null
  }
]
`

	if commandOutput.String() != expected {
		t.Fatalf("JSON snapshot mismatch\nexpected:\n%s\nactual:\n%s", expected, commandOutput.String())
	}
}
