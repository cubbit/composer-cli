package cmd_project

import (
	"strings"
	"testing"

	"github.com/cubbit/composer-cli/v2/src/api"
	"github.com/cubbit/composer-cli/v2/src/configuration/configuration_models"
	serviceproject "github.com/cubbit/composer-cli/v2/src/service/project"
)

func projectUserListOutputAPI() *api.MockProjectAPI {
	return &api.MockProjectAPI{
		ListUsersFunc: func(
			_ configuration_models.EndpointsV2,
			_ string,
			_ string,
			_ string,
		) (*api.ProjectUsersList, error) {
			return projectUsersFixture(), nil
		},
	}
}

func TestProjectUserSubCmd_List_Output_Human(t *testing.T) {
	mockCfg := newTestProjectConfig()
	projectService := serviceproject.NewProjectService(mockCfg, projectUserListOutputAPI())
	commandOutput, execute := setupProjectCreateCommand(projectService)

	if err := execute([]string{
		"user", "list",
		"--tenant-id", "tenant-123",
		"--project", "project-123",
	}); err != nil {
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
		t.Fatalf("human output mismatch\nexpected:\n%s\nactual:\n%s", expected, commandOutput.String())
	}
}

func TestProjectUserSubCmd_List_Output_JSON(t *testing.T) {
	mockCfg := newTestProjectConfig()
	projectService := serviceproject.NewProjectService(mockCfg, projectUserListOutputAPI())
	commandOutput, execute := setupProjectCreateCommand(projectService)

	if err := execute([]string{
		"user", "list",
		"--tenant-id", "tenant-123",
		"--project", "project-123",
		"--output", "json",
	}); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	expected := `{
  "users": [
    {
      "id": "user-1",
      "name": "Alice",
      "project_id": "project-123",
      "account_id": "account-alice",
      "created_at": "2026-01-02T03:04:05Z",
      "deleted_at": null,
      "banned_at": null,
      "status": "active",
      "is_root": false,
      "tenant_id": "tenant-123"
    },
    {
      "id": "user-2",
      "name": "Bob",
      "project_id": "project-123",
      "account_id": null,
      "created_at": "2026-01-02T03:04:05Z",
      "deleted_at": null,
      "banned_at": null,
      "status": "active",
      "is_root": false,
      "tenant_id": "tenant-123"
    }
  ]
}
`

	if commandOutput.String() != expected {
		t.Fatalf("JSON snapshot mismatch\nexpected:\n%s\nactual:\n%s", expected, commandOutput.String())
	}
}

func TestProjectUserSubCmd_List_Output_YAML(t *testing.T) {
	mockCfg := newTestProjectConfig()
	projectService := serviceproject.NewProjectService(mockCfg, projectUserListOutputAPI())
	commandOutput, execute := setupProjectCreateCommand(projectService)

	if err := execute([]string{
		"user", "list",
		"--tenant-id", "tenant-123",
		"--project", "project-123",
		"--output", "yaml",
	}); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	expected := `users:
    - id: user-1
      name: Alice
      project_id: project-123
      account_id: account-alice
      created_at: 2026-01-02T03:04:05Z
      deleted_at: null
      banned_at: null
      status: active
      is_root: false
      tenant_id: tenant-123
    - id: user-2
      name: Bob
      project_id: project-123
      account_id: null
      created_at: 2026-01-02T03:04:05Z
      deleted_at: null
      banned_at: null
      status: active
      is_root: false
      tenant_id: tenant-123
`

	if commandOutput.String() != expected {
		t.Fatalf("YAML snapshot mismatch\nexpected:\n%s\nactual:\n%s", expected, commandOutput.String())
	}
}

func TestProjectUserSubCmd_List_Output_Quiet(t *testing.T) {
	mockCfg := newTestProjectConfig()
	projectService := serviceproject.NewProjectService(mockCfg, projectUserListOutputAPI())
	commandOutput, execute := setupProjectCreateCommand(projectService)

	if err := execute([]string{
		"user", "list",
		"--tenant-id", "tenant-123",
		"--project", "project-123",
		"--quiet",
	}); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	expected := "user-1\tAlice\tproject-123\taccount-alice\tactive\tfalse\nuser-2\tBob\tproject-123\t\tactive\tfalse\n"
	if commandOutput.String() != expected {
		t.Fatalf("quiet output mismatch\nexpected:\n%s\nactual:\n%s", expected, commandOutput.String())
	}
}

func TestProjectUserSubCmd_List_Output_EmptyHuman(t *testing.T) {
	mockCfg := newTestProjectConfig()

	mockAPI := &api.MockProjectAPI{
		ListUsersFunc: func(
			_ configuration_models.EndpointsV2,
			_ string,
			_ string,
			_ string,
		) (*api.ProjectUsersList, error) {
			return &api.ProjectUsersList{Users: []api.ProjectUser{}}, nil
		},
	}

	projectService := serviceproject.NewProjectService(mockCfg, mockAPI)
	commandOutput, execute := setupProjectCreateCommand(projectService)

	if err := execute([]string{
		"user", "list",
		"--tenant-id", "tenant-123",
		"--project", "project-123",
	}); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if commandOutput.String() != "No users found for this project.\n" {
		t.Fatalf("expected empty state message, got %q", commandOutput.String())
	}
}
