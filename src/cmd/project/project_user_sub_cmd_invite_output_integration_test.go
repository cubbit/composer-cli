package cmd_project

import (
	"strings"
	"testing"

	"github.com/cubbit/composer-cli/v2/src/api"
	"github.com/cubbit/composer-cli/v2/src/configuration/configuration_models"
	serviceproject "github.com/cubbit/composer-cli/v2/src/service/project"
)

func projectInviteOutputAPI() *api.MockProjectAPI {
	mockAPI := projectInvitePoliciesAPI()
	mockAPI.InviteUserFunc = func(
		_ configuration_models.EndpointsV2,
		_ string,
		_ string,
		_ string,
		_ *api.InviteProjectUserRequestBody,
	) (*api.GenericIDResponseModel, error) {
		return &api.GenericIDResponseModel{ID: "user-1"}, nil
	}
	mockAPI.ListUsersFunc = func(
		_ configuration_models.EndpointsV2,
		_ string,
		_ string,
		_ string,
	) (*api.ProjectUsersList, error) {
		account := "account-1"
		return &api.ProjectUsersList{
			Users: []api.ProjectUser{
				{ID: "user-1", Name: "alice", Status: "active", AccountID: &account},
			},
		}, nil
	}
	return mockAPI
}

func TestProjectUserSubCmd_Invite_Output_Human(t *testing.T) {
	mockCfg := newTestProjectConfig()
	projectService := serviceproject.NewProjectService(mockCfg, projectInviteOutputAPI())
	commandOutput, execute := setupProjectCreateCommand(projectService)

	if err := execute([]string{
		"user", "invite",
		"--tenant-id", "tenant-123",
		"--project", "project-123",
		"--email", "alice@example.com",
		"--username", "alice",
		"--policy-id", "policy-member",
	}); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	expected := "User invited: user-1"

	if strings.TrimSpace(commandOutput.String()) != expected {
		t.Fatalf("human output mismatch\nexpected:\n%s\nactual:\n%s", expected, commandOutput.String())
	}
}

func TestProjectUserSubCmd_Invite_Output_JSON(t *testing.T) {
	mockCfg := newTestProjectConfig()
	projectService := serviceproject.NewProjectService(mockCfg, projectInviteOutputAPI())
	commandOutput, execute := setupProjectCreateCommand(projectService)

	if err := execute([]string{
		"user", "invite",
		"--tenant-id", "tenant-123",
		"--project", "project-123",
		"--email", "alice@example.com",
		"--username", "alice",
		"--policy-id", "policy-member",
		"--output", "json",
	}); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	expected := `{
  "id": "user-1"
}
`

	if commandOutput.String() != expected {
		t.Fatalf("JSON snapshot mismatch\nexpected:\n%s\nactual:\n%s", expected, commandOutput.String())
	}
}

func TestProjectUserSubCmd_Invite_Output_YAML(t *testing.T) {
	mockCfg := newTestProjectConfig()
	projectService := serviceproject.NewProjectService(mockCfg, projectInviteOutputAPI())
	commandOutput, execute := setupProjectCreateCommand(projectService)

	if err := execute([]string{
		"user", "invite",
		"--tenant-id", "tenant-123",
		"--project", "project-123",
		"--email", "alice@example.com",
		"--username", "alice",
		"--policy-id", "policy-member",
		"--output", "yaml",
	}); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	expected := "id: user-1\n"

	if commandOutput.String() != expected {
		t.Fatalf("YAML snapshot mismatch\nexpected:\n%s\nactual:\n%s", expected, commandOutput.String())
	}
}
