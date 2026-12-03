package cmd_project

import (
	"testing"

	"github.com/cubbit/composer-cli/v2/src/api"
	"github.com/cubbit/composer-cli/v2/src/configuration/configuration_models"
	serviceproject "github.com/cubbit/composer-cli/v2/src/service/project"
)

func projectCreateOutputAPI() *api.MockProjectAPI {
	return &api.MockProjectAPI{
		CreateFunc: func(
			_ configuration_models.EndpointsV2,
			_ string,
			_ string,
			_ *api.CreateProjectRequestBody,
		) (*api.ProjectIDResponseModel, error) {
			return &api.ProjectIDResponseModel{
				ID:     "project-123",
				UserID: "user-123",
			}, nil
		},
	}
}

func TestProjectSubCmd_Create_Output_Human(t *testing.T) {
	mockCfg := newTestProjectConfig()
	projectService := serviceproject.NewProjectService(mockCfg, projectCreateOutputAPI())
	commandOutput, execute := setupProjectCreateCommand(projectService)

	if err := execute([]string{
		"create",
		"--tenant-id", "tenant-123",
		"--name", "My Project",
	}); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	expected := "Project ID: project-123\n"
	if commandOutput.String() != expected {
		t.Fatalf("human output mismatch\nexpected:\n%s\nactual:\n%s", expected, commandOutput.String())
	}
}

func TestProjectSubCmd_Create_Output_JSON(t *testing.T) {
	mockCfg := newTestProjectConfig()
	projectService := serviceproject.NewProjectService(mockCfg, projectCreateOutputAPI())
	commandOutput, execute := setupProjectCreateCommand(projectService)

	if err := execute([]string{
		"create",
		"--tenant-id", "tenant-123",
		"--name", "My Project",
		"--output", "json",
	}); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	expected := `{
  "id": "project-123",
  "user_id": "user-123"
}
`
	if commandOutput.String() != expected {
		t.Fatalf("JSON snapshot mismatch\nexpected:\n%s\nactual:\n%s", expected, commandOutput.String())
	}
}

func TestProjectSubCmd_Create_Output_YAML(t *testing.T) {
	mockCfg := newTestProjectConfig()
	projectService := serviceproject.NewProjectService(mockCfg, projectCreateOutputAPI())
	commandOutput, execute := setupProjectCreateCommand(projectService)

	if err := execute([]string{
		"create",
		"--tenant-id", "tenant-123",
		"--name", "My Project",
		"--output", "yaml",
	}); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	expected := `id: project-123
user_id: user-123
`
	if commandOutput.String() != expected {
		t.Fatalf("YAML snapshot mismatch\nexpected:\n%s\nactual:\n%s", expected, commandOutput.String())
	}
}

func TestProjectSubCmd_Create_Output_Quiet(t *testing.T) {
	mockCfg := newTestProjectConfig()
	projectService := serviceproject.NewProjectService(mockCfg, projectCreateOutputAPI())
	commandOutput, execute := setupProjectCreateCommand(projectService)

	if err := execute([]string{
		"create",
		"--tenant-id", "tenant-123",
		"--name", "My Project",
		"--quiet",
	}); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if commandOutput.String() != "" {
		t.Fatalf("expected no output in quiet mode, got %q", commandOutput.String())
	}
}
