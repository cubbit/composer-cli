package cmd_project

import (
	"strings"
	"testing"

	"github.com/cubbit/composer-cli/v2/src/api"
	"github.com/cubbit/composer-cli/v2/src/configuration/configuration_models"
	serviceproject "github.com/cubbit/composer-cli/v2/src/service/project"
)

func projectPoliciesFixture() []api.ProjectPolicyListItem {
	return []api.ProjectPolicyListItem{
		{ID: "policy-admin", Name: "Admin"},
		{ID: "policy-member", Name: "Member"},
		{ID: "policy-read-only", Name: "Read Only"},
		{ID: "policy-owner", Name: "Owner"},
		{ID: "policy-disallow", Name: "Disallow Disruptive Operations"},
	}
}

func projectInvitePoliciesAPI() *api.MockProjectAPI {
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
				Data: projectPoliciesFixture(),
			}, nil
		},
		ListUsersFunc: func(
			_ configuration_models.EndpointsV2,
			_ string,
			_ string,
			_ string,
		) (*api.ProjectUsersList, error) {
			return &api.ProjectUsersList{
				Users: []api.ProjectUser{
					{ID: "user-1", Name: "alice", Status: "pending"},
				},
			}, nil
		},
	}
}

func TestProjectUserSubCmd_Invite_Integration_DefaultMemberCubbit(t *testing.T) {
	mockCfg := newTestProjectConfig()
	mockAPI := projectInvitePoliciesAPI()

	var capturedRequest *api.InviteProjectUserRequestBody

	mockAPI.InviteUserFunc = func(
		endpoints configuration_models.EndpointsV2,
		apiKey string,
		tenantID string,
		projectID string,
		request *api.InviteProjectUserRequestBody,
	) (*api.GenericIDResponseModel, error) {
		if endpoints.IAM != "https://iam.example.com" {
			t.Fatalf("expected IAM endpoint, got %q", endpoints.IAM)
		}
		if apiKey != "test-api-key" {
			t.Fatalf("expected api key, got %q", apiKey)
		}
		if tenantID != "tenant-123" || projectID != "project-123" {
			t.Fatalf("unexpected tenant/project: %q/%q", tenantID, projectID)
		}

		capturedRequest = request
		return &api.GenericIDResponseModel{ID: "user-1"}, nil
	}

	projectService := serviceproject.NewProjectService(mockCfg, mockAPI)
	commandOutput, execute := setupProjectCreateCommand(projectService)

	err := execute([]string{
		"user", "invite",
		"--tenant-id", "tenant-123",
		"--project", "project-123",
		"--email", "alice@example.com",
		"--username", "alice",
		"--policy-id", "policy-member",
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if capturedRequest == nil {
		t.Fatal("expected InviteUser to be called")
	}
	if capturedRequest.Email != "alice@example.com" || capturedRequest.Username != "alice" {
		t.Fatalf("unexpected request identity: %+v", capturedRequest)
	}
	if capturedRequest.Type != "cubbit" {
		t.Fatalf("expected cubbit auth type, got %q", capturedRequest.Type)
	}
	if !capturedRequest.UseInvitation {
		t.Fatal("expected use_invitation to be true")
	}
	if len(capturedRequest.PolicyIDs) != 1 || capturedRequest.PolicyIDs[0] != "policy-member" {
		t.Fatalf("expected Member policy id, got %v", capturedRequest.PolicyIDs)
	}

	expected := "User invited: user-1"
	if strings.TrimSpace(commandOutput.String()) != expected {
		t.Fatalf("expected output %q, got %q", expected, commandOutput.String())
	}
}

func TestProjectUserSubCmd_Invite_Integration_SSO(t *testing.T) {
	mockCfg := newTestProjectConfig()
	mockAPI := projectInvitePoliciesAPI()

	var capturedRequest *api.InviteProjectUserRequestBody

	mockAPI.InviteUserFunc = func(
		_ configuration_models.EndpointsV2,
		_ string,
		_ string,
		_ string,
		request *api.InviteProjectUserRequestBody,
	) (*api.GenericIDResponseModel, error) {
		capturedRequest = request
		return &api.GenericIDResponseModel{ID: "user-1"}, nil
	}

	projectService := serviceproject.NewProjectService(mockCfg, mockAPI)
	commandOutput, execute := setupProjectCreateCommand(projectService)

	err := execute([]string{
		"user", "invite",
		"--tenant-id", "tenant-123",
		"--project", "project-123",
		"--email", "alice@example.com",
		"--username", "alice",
		"--source", "oidc",
		"--sso-provider", "azure",
		"--policy-id", "policy-admin",
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if capturedRequest == nil {
		t.Fatal("expected InviteUser to be called")
	}
	if capturedRequest.Type != "oidc" {
		t.Fatalf("expected pass-through oidc auth type, got %q", capturedRequest.Type)
	}
	if capturedRequest.SSOProviderName == nil || *capturedRequest.SSOProviderName != "azure" {
		t.Fatalf("expected azure SSO provider, got %v", capturedRequest.SSOProviderName)
	}
	if len(capturedRequest.PolicyIDs) != 1 || capturedRequest.PolicyIDs[0] != "policy-admin" {
		t.Fatalf("expected Admin policy id, got %v", capturedRequest.PolicyIDs)
	}

	if !strings.Contains(commandOutput.String(), "User invited: user-1") {
		t.Fatalf("expected invite success output, got %q", commandOutput.String())
	}
}

func TestProjectUserSubCmd_Invite_Integration_EmptyRequiredFlags(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want string
	}{
		{
			name: "empty email",
			args: []string{"user", "invite", "--tenant-id", "tenant-123", "--project", "project-123", "--email", "", "--username", "alice", "--policy-id", "policy-member"},
			want: "required field cannot be empty: email",
		},
		{
			name: "empty username",
			args: []string{"user", "invite", "--tenant-id", "tenant-123", "--project", "project-123", "--email", "alice@example.com", "--username", "", "--policy-id", "policy-member"},
			want: "required field cannot be empty: username",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockCfg := newTestProjectConfig()
			mockAPI := projectInvitePoliciesAPI()

			mockAPI.ListPoliciesFunc = func(
				_ configuration_models.EndpointsV2,
				_ string,
				_ string,
				_ string,
				_ int,
				_ int,
			) (*api.GenericPaginatedResponse[api.ProjectPolicyListItem], error) {
				t.Fatal("ListPolicies should not be called when a required flag is empty")
				return nil, nil
			}

			projectService := serviceproject.NewProjectService(mockCfg, mockAPI)
			commandOutput, execute := setupProjectCreateCommand(projectService)

			if err := execute(tt.args); err != nil {
				t.Fatalf("expected no error from Execute (Run prints errors), got %v", err)
			}

			if !strings.Contains(commandOutput.String(), tt.want) {
				t.Fatalf("expected output to contain %q, got %q", tt.want, commandOutput.String())
			}
		})
	}
}

func TestProjectUserSubCmd_Invite_Integration_SSORequiresConcreteType(t *testing.T) {
	mockCfg := newTestProjectConfig()
	mockAPI := projectInvitePoliciesAPI()

	mockAPI.InviteUserFunc = func(
		_ configuration_models.EndpointsV2,
		_ string,
		_ string,
		_ string,
		_ *api.InviteProjectUserRequestBody,
	) (*api.GenericIDResponseModel, error) {
		t.Fatal("InviteUser should not be called with --source SSO")
		return nil, nil
	}

	projectService := serviceproject.NewProjectService(mockCfg, mockAPI)
	commandOutput, execute := setupProjectCreateCommand(projectService)

	err := execute([]string{
		"user", "invite",
		"--tenant-id", "tenant-123",
		"--project", "project-123",
		"--email", "alice@example.com",
		"--username", "alice",
		"--source", "SSO",
		"--sso-provider", "azure",
		"--policy-id", "policy-member",
	})
	if err != nil {
		t.Fatalf("expected no error from Execute (Run prints errors), got %v", err)
	}

	if !strings.Contains(commandOutput.String(), "SSO must be specified as oidc or saml") {
		t.Fatalf("expected clear --source SSO error, got %q", commandOutput.String())
	}
}

func TestProjectUserSubCmd_Invite_Integration_SSOProviderRequired(t *testing.T) {
	mockCfg := newTestProjectConfig()
	mockAPI := projectInvitePoliciesAPI()

	mockAPI.InviteUserFunc = func(
		_ configuration_models.EndpointsV2,
		_ string,
		_ string,
		_ string,
		_ *api.InviteProjectUserRequestBody,
	) (*api.GenericIDResponseModel, error) {
		t.Fatal("InviteUser should not be called without --sso-provider for oidc/saml")
		return nil, nil
	}

	projectService := serviceproject.NewProjectService(mockCfg, mockAPI)
	commandOutput, execute := setupProjectCreateCommand(projectService)

	err := execute([]string{
		"user", "invite",
		"--tenant-id", "tenant-123",
		"--project", "project-123",
		"--email", "alice@example.com",
		"--username", "alice",
		"--source", "oidc",
		"--policy-id", "policy-member",
	})
	if err != nil {
		t.Fatalf("expected no error from Execute (Run prints errors), got %v", err)
	}

	if !strings.Contains(commandOutput.String(), "--sso-provider is required") {
		t.Fatalf("expected missing --sso-provider error, got %q", commandOutput.String())
	}
}

func TestProjectUserSubCmd_Invite_Integration_ActiveProvisioning(t *testing.T) {
	mockCfg := newTestProjectConfig()
	mockAPI := projectInvitePoliciesAPI()

	var capturedRequest *api.InviteProjectUserRequestBody

	mockAPI.InviteUserFunc = func(
		_ configuration_models.EndpointsV2,
		_ string,
		_ string,
		_ string,
		request *api.InviteProjectUserRequestBody,
	) (*api.GenericIDResponseModel, error) {
		capturedRequest = request
		return &api.GenericIDResponseModel{ID: "user-1"}, nil
	}

	projectService := serviceproject.NewProjectService(mockCfg, mockAPI)
	commandOutput, execute := setupProjectCreateCommand(projectService)

	err := execute([]string{
		"user", "invite",
		"--tenant-id", "tenant-123",
		"--project", "project-123",
		"--email", "alice@example.com",
		"--username", "alice",
		"--policy-id", "policy-member",
		"--use-invitation=false",
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if capturedRequest == nil {
		t.Fatal("expected InviteUser to be called")
	}
	if capturedRequest.UseInvitation {
		t.Fatal("expected use_invitation to be false when --use-invitation=false is passed")
	}

	if strings.TrimSpace(commandOutput.String()) != "User invited: user-1" {
		t.Fatalf("expected output %q, got %q", "User invited: user-1", commandOutput.String())
	}
}

func TestProjectUserSubCmd_Invite_Integration_BlankPolicyIDRejected(t *testing.T) {
	mockCfg := newTestProjectConfig()
	mockAPI := projectInvitePoliciesAPI()

	mockAPI.InviteUserFunc = func(
		_ configuration_models.EndpointsV2,
		_ string,
		_ string,
		_ string,
		_ *api.InviteProjectUserRequestBody,
	) (*api.GenericIDResponseModel, error) {
		t.Fatal("InviteUser should not be called with a blank policy id")
		return nil, nil
	}

	projectService := serviceproject.NewProjectService(mockCfg, mockAPI)
	commandOutput, execute := setupProjectCreateCommand(projectService)

	err := execute([]string{
		"user", "invite",
		"--tenant-id", "tenant-123",
		"--project", "project-123",
		"--email", "alice@example.com",
		"--username", "alice",
		"--policy-id", "",
	})
	if err != nil {
		t.Fatalf("expected no error from Execute (Run prints errors), got %v", err)
	}

	if !strings.Contains(commandOutput.String(), "required field cannot be empty: policy-id") {
		t.Fatalf("expected empty policy-id error, got %q", commandOutput.String())
	}
}
