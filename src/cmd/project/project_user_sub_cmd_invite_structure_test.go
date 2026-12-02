package cmd_project

import (
	"bytes"
	"strings"
	"testing"

	serviceproject "github.com/cubbit/composer-cli/v2/src/service/project"
	"github.com/spf13/cobra"
)

func TestProjectUserSubCmd_Invite_Structure_Wiring(t *testing.T) {
	projectCmd := NewProjectCmd(serviceproject.NewProjectServiceMock())

	inviteCmd, _, err := projectCmd.Find([]string{"user", "invite"})
	if err != nil {
		t.Fatalf("expected user invite subcommand to be registered, got %v", err)
	}

	if inviteCmd.Use != "invite" {
		t.Fatalf("expected invite subcommand use %q, got %q", "invite", inviteCmd.Use)
	}

	if !contains(inviteCmd.Aliases, "add") {
		t.Fatalf("expected invite command alias %q, got %v", "add", inviteCmd.Aliases)
	}
}

func TestProjectUserSubCmd_Invite_Structure_Flags(t *testing.T) {
	projectCmd := NewProjectCmd(serviceproject.NewProjectServiceMock())

	inviteCmd, _, err := projectCmd.Find([]string{"user", "invite"})
	if err != nil {
		t.Fatalf("expected user invite subcommand to be registered, got %v", err)
	}

	for _, flagName := range []string{"tenant-id", "project", "email", "username", "source", "policy-id", "sso-provider", "use-invitation"} {
		if inviteCmd.Flags().Lookup(flagName) == nil {
			t.Fatalf("expected --%s flag to be registered", flagName)
		}
	}

	if source, _ := inviteCmd.Flags().GetString("source"); source != "cubbit" {
		t.Fatalf("expected default source cubbit, got %q", source)
	}

	if useInvitation, _ := inviteCmd.Flags().GetBool("use-invitation"); !useInvitation {
		t.Fatal("expected invitation acceptance to be required by default")
	}

	if policyIDs, _ := inviteCmd.Flags().GetStringArray("policy-id"); len(policyIDs) != 0 {
		t.Fatalf("expected no default policy ids, got %v", policyIDs)
	}
}

func TestProjectUserSubCmd_Invite_Structure_WithAllFlags(t *testing.T) {
	mockService := serviceproject.NewProjectServiceMock()

	var capturedTenant, capturedProject, capturedEmail, capturedUsername, capturedSource, capturedSSO string
	var capturedPolicyIDs []string

	mockService.InviteUserFunc = func(cmd *cobra.Command, args []string) error {
		capturedTenant, _ = cmd.Flags().GetString("tenant-id")
		capturedProject, _ = cmd.Flags().GetString("project")
		capturedEmail, _ = cmd.Flags().GetString("email")
		capturedUsername, _ = cmd.Flags().GetString("username")
		capturedSource, _ = cmd.Flags().GetString("source")
		capturedPolicyIDs, _ = cmd.Flags().GetStringArray("policy-id")
		capturedSSO, _ = cmd.Flags().GetString("sso-provider")
		cmd.Println("Mock: user invited")
		return nil
	}

	projectCmd := NewProjectCmd(mockService)

	commandOutput := new(bytes.Buffer)
	projectCmd.SetOut(commandOutput)
	projectCmd.SetErr(commandOutput)
	projectCmd.SetArgs([]string{
		"user", "invite",
		"--tenant-id", "tenant-123",
		"--project", "project-123",
		"--email", "alice@example.com",
		"--username", "alice",
		"--source", "oidc",
		"--policy-id", "policy-admin",
		"--sso-provider", "azure",
	})

	if err := projectCmd.Execute(); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if capturedTenant != "tenant-123" ||
		capturedProject != "project-123" ||
		capturedEmail != "alice@example.com" ||
		capturedUsername != "alice" ||
		capturedSource != "oidc" ||
		len(capturedPolicyIDs) != 1 ||
		capturedPolicyIDs[0] != "policy-admin" ||
		capturedSSO != "azure" {
		t.Fatalf(
			"unexpected captured flags: tenant=%q project=%q email=%q username=%q source=%q policies=%v sso=%q",
			capturedTenant,
			capturedProject,
			capturedEmail,
			capturedUsername,
			capturedSource,
			capturedPolicyIDs,
			capturedSSO,
		)
	}

	if commandOutput.String() != "Mock: user invited\n" {
		t.Fatalf("expected mock output, got %q", commandOutput.String())
	}
}

func TestProjectUserSubCmd_Invite_Structure_MissingRequiredFlags(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		missing string
	}{
		{
			name:    "missing email",
			args:    []string{"user", "invite", "--tenant-id", "tenant-123", "--project", "project-123", "--username", "alice"},
			missing: "email",
		},
		{
			name:    "missing username",
			args:    []string{"user", "invite", "--tenant-id", "tenant-123", "--project", "project-123", "--email", "alice@example.com"},
			missing: "username",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService := serviceproject.NewProjectServiceMock()
			mockService.InviteUserFunc = func(cmd *cobra.Command, args []string) error {
				t.Fatal("InviteUser should not be called when a required flag is missing")
				return nil
			}

			projectCmd := NewProjectCmd(mockService)
			projectCmd.SetOut(new(bytes.Buffer))
			projectCmd.SetErr(new(bytes.Buffer))
			projectCmd.SetArgs(tt.args)

			err := projectCmd.Execute()
			if err == nil {
				t.Fatalf("expected error when --%s is missing", tt.missing)
			}

			if !strings.Contains(err.Error(), "required flag(s)") || !strings.Contains(err.Error(), `"`+tt.missing+`"`) {
				t.Fatalf("expected missing --%s error, got %v", tt.missing, err)
			}
		})
	}
}
