package cmd_domain

import (
	"bytes"
	"errors"
	"strings"
	"testing"
	"time"

	api "github.com/cubbit/composer-cli/v2/src/api"
	"github.com/cubbit/composer-cli/v2/src/configuration/configuration_handler"
	"github.com/cubbit/composer-cli/v2/src/configuration/configuration_models"
	"github.com/cubbit/composer-cli/v2/src/service"
	"github.com/spf13/cobra"
)

// newTestDomainRootCmd builds the domain command tree over a mock API, without wiring
// the output writers.
func newTestDomainRootCmd(mockAPI *api.MockDomainAPI) *cobra.Command {
	mockCfg := configuration_handler.NewMockConfigurationHandler()
	mockCfg.GetActiveProfileFunc = func() (configuration_models.ProfileV2, error) {
		return configuration_models.ProfileV2{
			Output:         configuration_models.OutputHuman,
			APIKey:         "test-api-key",
			OrganizationID: "test-org-id",
		}, nil
	}
	svc := service.NewDomainService(mockCfg, mockAPI, &api.UserAPI{})

	rootCmd := &cobra.Command{Use: "ds3-composer"}
	rootCmd.PersistentFlags().String("profile", "", "Profile Configuration")
	rootCmd.PersistentFlags().String("output", "human", "Output format: human (default), json, yaml")
	rootCmd.PersistentFlags().Bool("no-headers", false, "Suppress table headers in human output")
	rootCmd.PersistentFlags().Bool("quiet", false, "Minimize stdout for CI/CD workflows")
	rootCmd.PersistentFlags().Bool("silent", false, "Redirect all output to /dev/null")

	rootCmd.AddCommand(NewDomainCmd(svc))

	return rootCmd
}

func createTestDomainCmd(mockAPI *api.MockDomainAPI) (*cobra.Command, *bytes.Buffer) {
	rootCmd := newTestDomainRootCmd(mockAPI)

	buf := new(bytes.Buffer)
	rootCmd.SetOut(buf)
	rootCmd.SetErr(buf)
	return rootCmd, buf
}

// createTestDomainCmdStreams wires distinct stdout and stderr buffers so the delete tests
// can assert which stream carries a message.
func createTestDomainCmdStreams(mockAPI *api.MockDomainAPI) (*cobra.Command, *bytes.Buffer, *bytes.Buffer) {
	rootCmd := newTestDomainRootCmd(mockAPI)

	outBuf := new(bytes.Buffer)
	errBuf := new(bytes.Buffer)
	rootCmd.SetOut(outBuf)
	rootCmd.SetErr(errBuf)
	return rootCmd, outBuf, errBuf
}

func TestDomainIntegration_Create_HumanOutput(t *testing.T) {
	createdAt := time.Date(2024, 1, 15, 10, 30, 0, 0, time.UTC)

	mockAPI := &api.MockDomainAPI{
		CreateFunc: func(endpoints configuration_models.EndpointsV2, apiKey string, organizationID string, request *api.CreateDomainRequestBody) (*api.DomainDTO, error) {
			return &api.DomainDTO{
				ID:             "domain-123",
				DomainName:     "example.com",
				CreatedAt:      createdAt,
				Challenge:      "challenge-token-abc",
				OrganizationID: "test-org-id",
				IsShared:       false,
			}, nil
		},
	}

	cmd, buf := createTestDomainCmd(mockAPI)
	cmd.SetArgs([]string{"domain", "create", "--domain-name", "example.com"})

	err := cmd.Execute()
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	expected := strings.TrimSpace(`
Domain: example.com
ID: domain-123
Organization: test-org-id
Challenge: challenge-token-abc
Verified: No
Verified At: N/A
Deleted: No
Shared: No
Created At: 2024-01-15 10:30:00
`)

	if strings.TrimSpace(buf.String()) != expected {
		t.Fatalf("Expected output:\n%s\n\nactual:\n%s", expected, strings.TrimSpace(buf.String()))
	}
}

func TestDomainIntegration_Create_JSONOutput(t *testing.T) {
	t.Skip("enable after printer migration")
	createdAt := time.Date(2024, 1, 15, 10, 30, 0, 0, time.UTC)

	mockAPI := &api.MockDomainAPI{
		CreateFunc: func(endpoints configuration_models.EndpointsV2, apiKey string, organizationID string, request *api.CreateDomainRequestBody) (*api.DomainDTO, error) {
			return &api.DomainDTO{
				ID:             "domain-456",
				DomainName:     "json-domain.com",
				CreatedAt:      createdAt,
				Challenge:      "challenge-json",
				OrganizationID: "test-org-id",
				IsShared:       false,
			}, nil
		},
	}

	cmd, buf := createTestDomainCmd(mockAPI)
	cmd.SetArgs([]string{"domain", "create", "--domain-name", "json-domain.com", "--output", "json"})

	err := cmd.Execute()
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, `"id": "domain-456"`) {
		t.Fatalf("Expected json output to contain domain id, got %q", output)
	}
	if !strings.Contains(output, `"domain_name": "json-domain.com"`) {
		t.Fatalf("Expected json output to contain domain name, got %q", output)
	}
}

func TestDomainIntegration_Describe_HumanOutput(t *testing.T) {
	createdAt := time.Date(2024, 1, 15, 10, 30, 0, 0, time.UTC)
	verifiedAt := time.Date(2024, 2, 20, 14, 0, 0, 0, time.UTC)

	mockAPI := &api.MockDomainAPI{
		GetFunc: func(endpoints configuration_models.EndpointsV2, apiKey string, organizationID string, domainID string) (*api.DomainDTO, error) {
			return &api.DomainDTO{
				ID:             "domain-123",
				DomainName:     "verified-example.com",
				CreatedAt:      createdAt,
				VerifiedAt:     &verifiedAt,
				Challenge:      "verify-token",
				OrganizationID: "test-org-id",
				IsShared:       true,
			}, nil
		},
	}

	cmd, buf := createTestDomainCmd(mockAPI)
	cmd.SetArgs([]string{"domain", "describe", "--domain-id", "domain-123"})

	err := cmd.Execute()
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	expected := strings.TrimSpace(`
Domain: verified-example.com
ID: domain-123
Organization: test-org-id
Challenge: verify-token
Verified: Yes
Verified At: 2024-02-20 14:00:00
Deleted: No
Shared: Yes
Created At: 2024-01-15 10:30:00
`)

	if strings.TrimSpace(buf.String()) != expected {
		t.Fatalf("Expected output:\n%s\n\nactual:\n%s", expected, strings.TrimSpace(buf.String()))
	}
}

func TestDomainIntegration_Describe_HumanOutput_NotVerified(t *testing.T) {
	createdAt := time.Date(2024, 3, 10, 8, 0, 0, 0, time.UTC)

	mockAPI := &api.MockDomainAPI{
		GetFunc: func(endpoints configuration_models.EndpointsV2, apiKey string, organizationID string, domainID string) (*api.DomainDTO, error) {
			return &api.DomainDTO{
				ID:             "domain-unver",
				DomainName:     "unverified-domain.com",
				CreatedAt:      createdAt,
				Challenge:      "unverified-challenge",
				OrganizationID: "test-org-id",
				IsShared:       false,
			}, nil
		},
	}

	cmd, buf := createTestDomainCmd(mockAPI)
	cmd.SetArgs([]string{"domain", "describe", "--domain-id", "domain-unver"})

	err := cmd.Execute()
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	expected := strings.TrimSpace(`
Domain: unverified-domain.com
ID: domain-unver
Organization: test-org-id
Challenge: unverified-challenge
Verified: No
Verified At: N/A
Deleted: No
Shared: No
Created At: 2024-03-10 08:00:00
`)

	if strings.TrimSpace(buf.String()) != expected {
		t.Fatalf("Expected output:\n%s\n\nactual:\n%s", expected, strings.TrimSpace(buf.String()))
	}
}

func TestDomainIntegration_Describe_JSONOutput(t *testing.T) {
	t.Skip("enable after printer refactor")
	mockAPI := &api.MockDomainAPI{
		GetFunc: func(endpoints configuration_models.EndpointsV2, apiKey string, organizationID string, domainID string) (*api.DomainDTO, error) {
			return &api.DomainDTO{
				ID:             "domain-789",
				DomainName:     "json-describe.com",
				Challenge:      "token-json",
				OrganizationID: "test-org-id",
			}, nil
		},
	}

	cmd, buf := createTestDomainCmd(mockAPI)
	cmd.SetArgs([]string{"domain", "describe", "--domain-id", "domain-789", "--output", "json"})

	err := cmd.Execute()
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, `"id": "domain-789"`) {
		t.Fatalf("Expected json output to contain domain id, got %q", output)
	}
	if !strings.Contains(output, `"domain_name": "json-describe.com"`) {
		t.Fatalf("Expected json output to contain domain name, got %q", output)
	}
}

func TestDomainIntegration_List_HumanOutput(t *testing.T) {
	createdAt := time.Date(2024, 1, 15, 10, 30, 0, 0, time.UTC)

	mockAPI := &api.MockDomainAPI{
		ListFunc: func(endpoints configuration_models.EndpointsV2, apiKey string, organizationID string, page int, itemsPerPage int) (*api.GenericPaginatedResponse[api.DomainDTO], error) {
			return &api.GenericPaginatedResponse[api.DomainDTO]{
				Data: []api.DomainDTO{
					{
						ID:         "domain-001",
						DomainName: "first-domain.com",
						CreatedAt:  createdAt,
						Challenge:  "challenge-001",
					},
					{
						ID:         "domain-002",
						DomainName: "second-domain.com",
						CreatedAt:  createdAt,
						Challenge:  "challenge-002",
						VerifiedAt: &createdAt,
					},
				},
				NextPage: nil,
				Count:    2,
			}, nil
		},
	}

	cmd, buf := createTestDomainCmd(mockAPI)
	cmd.SetArgs([]string{"domain", "list"})

	err := cmd.Execute()
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	expected := strings.TrimSpace(`
╭───────────────────┬────────────┬──────────┬─────────────────────┬───────────────╮
│ Domain Name       │ ID         │ Verified │ Created On          │ Challenge     │
├───────────────────┼────────────┼──────────┼─────────────────────┼───────────────┤
│ first-domain.com  │ domain-001 │ No       │ 2024-01-15 10:30:00 │ challenge-001 │
│ second-domain.com │ domain-002 │ Yes      │ 2024-01-15 10:30:00 │ challenge-002 │
╰───────────────────┴────────────┴──────────┴─────────────────────┴───────────────╯
`)

	if strings.TrimSpace(buf.String()) != expected {
		t.Fatalf("Expected output:\n%s\n\nactual:\n%s", expected, strings.TrimSpace(buf.String()))
	}
}

func TestDomainIntegration_List_HumanOutput_Empty(t *testing.T) {
	mockAPI := &api.MockDomainAPI{
		ListFunc: func(endpoints configuration_models.EndpointsV2, apiKey string, organizationID string, page int, itemsPerPage int) (*api.GenericPaginatedResponse[api.DomainDTO], error) {
			return &api.GenericPaginatedResponse[api.DomainDTO]{
				Data:     []api.DomainDTO{},
				NextPage: nil,
				Count:    0,
			}, nil
		},
	}

	cmd, buf := createTestDomainCmd(mockAPI)
	cmd.SetArgs([]string{"domain", "list"})

	err := cmd.Execute()
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "No domains found") {
		t.Fatalf("Expected empty state message, got %q", output)
	}
}

func TestDomainIntegration_List_JSONOutput(t *testing.T) {
	t.Skip("enable after printer migration")
	createdAt := time.Date(2024, 1, 15, 10, 30, 0, 0, time.UTC)

	mockAPI := &api.MockDomainAPI{
		ListFunc: func(endpoints configuration_models.EndpointsV2, apiKey string, organizationID string, page int, itemsPerPage int) (*api.GenericPaginatedResponse[api.DomainDTO], error) {
			return &api.GenericPaginatedResponse[api.DomainDTO]{
				Data: []api.DomainDTO{
					{
						ID:         "domain-001",
						DomainName: "json-list.com",
						CreatedAt:  createdAt,
						Challenge:  "challenge-json-list",
					},
				},
				NextPage: nil,
				Count:    1,
			}, nil
		},
	}

	cmd, buf := createTestDomainCmd(mockAPI)
	cmd.SetArgs([]string{"domain", "list", "--output", "json"})

	err := cmd.Execute()
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, `"id": "domain-001"`) {
		t.Fatalf("Expected json output to contain domain id, got %q", output)
	}
	if !strings.Contains(output, `"domain_name": "json-list.com"`) {
		t.Fatalf("Expected json output to contain domain name, got %q", output)
	}
}

func TestDomainIntegration_List_Paginated(t *testing.T) {
	mockAPI := &api.MockDomainAPI{
		ListFunc: func(endpoints configuration_models.EndpointsV2, apiKey string, organizationID string, page int, itemsPerPage int) (*api.GenericPaginatedResponse[api.DomainDTO], error) {
			switch page {
			case 1:
				return &api.GenericPaginatedResponse[api.DomainDTO]{
					Data: []api.DomainDTO{
						{ID: "domain-page1", DomainName: "first-page.com"},
					},
					NextPage: func() *int { next := 2; return &next }(),
					Count:    3,
				}, nil
			case 2:
				return &api.GenericPaginatedResponse[api.DomainDTO]{
					Data: []api.DomainDTO{
						{ID: "domain-page2", DomainName: "second-page.com"},
						{ID: "domain-page3", DomainName: "third-domain.com"},
					},
					NextPage: nil,
					Count:    2,
				}, nil
			default:
				t.Fatalf("Unexpected page requested: %d", page)
				return nil, nil
			}
		},
	}

	cmd, buf := createTestDomainCmd(mockAPI)
	cmd.SetArgs([]string{"domain", "list", "--output", "json"})

	err := cmd.Execute()
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "domain-page1") ||
		!strings.Contains(output, "domain-page2") ||
		!strings.Contains(output, "domain-page3") {
		t.Fatalf("Expected all paginated results in output, got %q", output)
	}
}

func TestDomainIntegration_List_AliasLS(t *testing.T) {
	mockAPI := &api.MockDomainAPI{
		ListFunc: func(endpoints configuration_models.EndpointsV2, apiKey string, organizationID string, page int, itemsPerPage int) (*api.GenericPaginatedResponse[api.DomainDTO], error) {
			return &api.GenericPaginatedResponse[api.DomainDTO]{
				Data:     []api.DomainDTO{},
				NextPage: nil,
				Count:    0,
			}, nil
		},
	}

	cmd, buf := createTestDomainCmd(mockAPI)
	cmd.SetArgs([]string{"domain", "ls"})

	err := cmd.Execute()
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "No domains found") {
		t.Fatalf("Expected output via ls alias, got %q", output)
	}
}

func TestDomainIntegration_Delete_HumanOutput(t *testing.T) {
	mockAPI := &api.MockDomainAPI{
		DeleteFunc: func(endpoints configuration_models.EndpointsV2, apiKey string, organizationID string, domainID string) error {
			return nil
		},
	}

	cmd, buf := createTestDomainCmd(mockAPI)
	cmd.SetArgs([]string{"domain", "delete", "--domain-id", "domain-to-delete"})

	err := cmd.Execute()
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	expected := "Domain domain-to-delete deleted successfully\n"
	if buf.String() != expected {
		t.Fatalf("Expected output %q, got %q", expected, buf.String())
	}
}

func TestDomainIntegration_Delete_AliasRM(t *testing.T) {
	mockAPI := &api.MockDomainAPI{
		DeleteFunc: func(endpoints configuration_models.EndpointsV2, apiKey string, organizationID string, domainID string) error {
			return nil
		},
	}

	cmd, buf := createTestDomainCmd(mockAPI)
	cmd.SetArgs([]string{"domain", "rm", "--domain-id", "domain-to-rm"})

	err := cmd.Execute()
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	expected := "Domain domain-to-rm deleted successfully\n"
	if buf.String() != expected {
		t.Fatalf("Expected output via rm alias, got %q", buf.String())
	}
}

func TestDomainIntegration_Delete_DryRun_CanBeDeleted_HumanOutput(t *testing.T) {
	mockAPI := &api.MockDomainAPI{
		DeleteDryRunFunc: func(endpoints configuration_models.EndpointsV2, apiKey string, organizationID string, domainID string) (*api.DomainDeletionCheck, error) {
			return &api.DomainDeletionCheck{CanDelete: true}, nil
		},
	}

	cmd, outBuf, errBuf := createTestDomainCmdStreams(mockAPI)
	cmd.SetArgs([]string{"domain", "delete", "--domain-id", "domain-deletable", "--dry-run"})

	err := cmd.Execute()
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	expected := "Domain domain-deletable can be deleted\n"
	if outBuf.String() != expected {
		t.Fatalf("Expected output %q, got %q", expected, outBuf.String())
	}
	if errBuf.Len() != 0 {
		t.Fatalf("Expected an empty error stream, got %q", errBuf.String())
	}
}

func TestDomainIntegration_Delete_DryRun_Blocked_HumanOutput(t *testing.T) {
	mockAPI := &api.MockDomainAPI{
		DeleteDryRunFunc: func(endpoints configuration_models.EndpointsV2, apiKey string, organizationID string, domainID string) (*api.DomainDeletionCheck, error) {
			return nil, &api.DomainDeletionConflictError{
				Reason: api.DomainConflictReasonInUse,
				Connections: []api.DomainConnectionUsage{
					{
						ConnectionID: "conn-1",
						Tenant:       api.DomainConnectionTenant{ID: "tenant-1", Name: "Acme Corp"},
						Gateways:     []api.DomainConnectionGateway{{ID: "gw-1", Name: "gateway-1"}},
					},
				},
			}
		},
	}

	cmd, outBuf, errBuf := createTestDomainCmdStreams(mockAPI)
	cmd.SetArgs([]string{"domain", "delete", "--domain-id", "domain-blocked", "--dry-run"})

	// A blocked dry run reports the connections as data: the check itself succeeded.
	err := cmd.Execute()
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	expected := strings.TrimSpace(`
Domain domain-blocked cannot be deleted: it is referenced by 1 tenant connection
- connection conn-1 (tenant Acme Corp, gateways: gateway-1)
Delete the tenant connection(s) using this domain, then retry
`)

	if strings.TrimSpace(outBuf.String()) != expected {
		t.Fatalf("Expected output:\n%s\n\nactual:\n%s", expected, strings.TrimSpace(outBuf.String()))
	}
	if errBuf.Len() != 0 {
		t.Fatalf("Expected an empty error stream, got %q", errBuf.String())
	}
}

func TestDomainIntegration_Delete_Blocked_ReportsOnStderrExitsZero(t *testing.T) {
	mockAPI := &api.MockDomainAPI{
		DeleteFunc: func(endpoints configuration_models.EndpointsV2, apiKey string, organizationID string, domainID string) error {
			return &api.DomainDeletionConflictError{
				Reason: api.DomainConflictReasonInUse,
				Connections: []api.DomainConnectionUsage{
					{
						ConnectionID: "conn-1",
						Tenant:       api.DomainConnectionTenant{ID: "tenant-1", Name: "Acme Corp"},
						Gateways:     []api.DomainConnectionGateway{{ID: "gw-1", Name: "gateway-1"}},
					},
				},
			}
		},
	}

	cmd, outBuf, errBuf := createTestDomainCmdStreams(mockAPI)
	cmd.SetArgs([]string{"domain", "delete", "--domain-id", "domain-blocked"})

	// Follows the CLI convention (Run + PrintErrorWithWriter): a failed delete reports
	// the rendered message on stderr and exits 0, like the sibling domain subcommands.
	err := cmd.Execute()
	if err != nil {
		t.Fatalf("Expected no error from Execute (Run doesn't return errors), got %v", err)
	}

	if outBuf.Len() != 0 {
		t.Fatalf("Expected an empty stdout on a failed deletion, got %q", outBuf.String())
	}

	errorOutput := errBuf.String()
	if !strings.Contains(errorOutput, "Domain domain-blocked cannot be deleted") {
		t.Fatalf("Expected the blocked message on the error stream, got %q", errorOutput)
	}
	for _, expected := range []string{"conn-1", "Acme Corp", "gateway-1", "Delete the tenant connection(s)"} {
		if !strings.Contains(errorOutput, expected) {
			t.Fatalf("Expected the blocking details %q on the error stream, got %q", expected, errorOutput)
		}
	}
	// The actionable message must be rendered, not a raw status-code mismatch, and the
	// error is printed by the command itself, without cobra's usage dump.
	if strings.Contains(errorOutput, "expected status") || strings.Contains(errorOutput, "expected 204") {
		t.Fatalf("Expected an actionable message instead of a raw status mismatch, got %q", errorOutput)
	}
	if strings.Contains(errorOutput, "Usage:") {
		t.Fatalf("Expected no usage dump on a failed deletion, got %q", errorOutput)
	}
}

// TestDomainIntegration_Delete_UnrelatedConflictKeepsServerMessage pins that a 409 which
// is not a domain usage conflict is rendered as a plain error: no blocked-deletion advice
// is invented for it.
func TestDomainIntegration_Delete_UnrelatedConflictKeepsServerMessage(t *testing.T) {
	mockAPI := &api.MockDomainAPI{
		DeleteFunc: func(endpoints configuration_models.EndpointsV2, apiKey string, organizationID string, domainID string) error {
			return errors.New("unexpected status 409: another operation is in progress")
		},
	}

	cmd, outBuf, errBuf := createTestDomainCmdStreams(mockAPI)
	cmd.SetArgs([]string{"domain", "delete", "--domain-id", "domain-busy"})

	err := cmd.Execute()
	if err != nil {
		t.Fatalf("Expected no error from Execute (Run doesn't return errors), got %v", err)
	}

	if outBuf.Len() != 0 {
		t.Fatalf("Expected an empty stdout, got %q", outBuf.String())
	}

	errorOutput := errBuf.String()
	if !strings.Contains(errorOutput, "unexpected status 409: another operation is in progress") {
		t.Fatalf("Expected the server message on the error stream, got %q", errorOutput)
	}
	if strings.Contains(errorOutput, "Delete the tenant connection(s)") ||
		strings.Contains(errorOutput, "cannot be deleted: it is referenced by") {
		t.Fatalf("Expected no blocked-deletion advice for an unrelated conflict, got %q", errorOutput)
	}
}

func TestDomainIntegration_Delete_DryRun_JSONOutput(t *testing.T) {
	mockAPI := &api.MockDomainAPI{
		DeleteDryRunFunc: func(endpoints configuration_models.EndpointsV2, apiKey string, organizationID string, domainID string) (*api.DomainDeletionCheck, error) {
			return &api.DomainDeletionCheck{CanDelete: true}, nil
		},
	}

	cmd, outBuf, _ := createTestDomainCmdStreams(mockAPI)
	cmd.SetArgs([]string{"domain", "delete", "--domain-id", "domain-json", "--dry-run", "--output", "json"})

	err := cmd.Execute()
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	output := outBuf.String()
	if !strings.Contains(output, `"can_delete": true`) {
		t.Fatalf("Expected json output to contain can_delete, got %q", output)
	}
}

func TestDomainIntegration_Delete_DryRun_Blocked_JSONOutput(t *testing.T) {
	mockAPI := &api.MockDomainAPI{
		DeleteDryRunFunc: func(endpoints configuration_models.EndpointsV2, apiKey string, organizationID string, domainID string) (*api.DomainDeletionCheck, error) {
			return nil, &api.DomainDeletionConflictError{
				Reason: api.DomainConflictReasonInUse,
				Connections: []api.DomainConnectionUsage{
					{
						ConnectionID: "conn-1",
						Tenant:       api.DomainConnectionTenant{ID: "tenant-1", Name: "Acme Corp"},
						Gateways:     []api.DomainConnectionGateway{{ID: "gw-1", Name: "gateway-1"}},
					},
				},
			}
		},
	}

	cmd, outBuf, _ := createTestDomainCmdStreams(mockAPI)
	cmd.SetArgs([]string{"domain", "delete", "--domain-id", "domain-blocked-json", "--dry-run", "--output", "json"})

	err := cmd.Execute()
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	// Both dry-run answers share one machine-readable shape.
	output := outBuf.String()
	for _, expected := range []string{`"can_delete": false`, `"reason": "domain_in_use"`, `"connections": [`, `"connection_id": "conn-1"`, `"name": "Acme Corp"`} {
		if !strings.Contains(output, expected) {
			t.Fatalf("Expected json output to contain %q, got %q", expected, output)
		}
	}
}

func TestDomainIntegration_Delete_DryRun_Blocked_MultipleConnections_HumanOutput(t *testing.T) {
	mockAPI := &api.MockDomainAPI{
		DeleteDryRunFunc: func(endpoints configuration_models.EndpointsV2, apiKey string, organizationID string, domainID string) (*api.DomainDeletionCheck, error) {
			return nil, &api.DomainDeletionConflictError{
				Reason: api.DomainConflictReasonInUse,
				Connections: []api.DomainConnectionUsage{
					{
						ConnectionID: "conn-1",
						Tenant:       api.DomainConnectionTenant{ID: "tenant-1", Name: "Acme Corp"},
						Gateways:     []api.DomainConnectionGateway{{ID: "gw-1", Name: "gateway-1"}},
					},
					{
						ConnectionID: "conn-2",
						Tenant:       api.DomainConnectionTenant{ID: "tenant-2", Name: "Globex"},
						Gateways:     []api.DomainConnectionGateway{{ID: "gw-2", Name: "north-gw"}, {ID: "gw-3", Name: "south-gw"}},
					},
				},
			}
		},
	}

	cmd, outBuf, _ := createTestDomainCmdStreams(mockAPI)
	cmd.SetArgs([]string{"domain", "delete", "--domain-id", "domain-blocked", "--dry-run"})

	err := cmd.Execute()
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	expected := strings.TrimSpace(`
Domain domain-blocked cannot be deleted: it is referenced by 2 tenant connections
- connection conn-1 (tenant Acme Corp, gateways: gateway-1)
- connection conn-2 (tenant Globex, gateways: north-gw, south-gw)
Delete the tenant connection(s) using this domain, then retry
`)

	if strings.TrimSpace(outBuf.String()) != expected {
		t.Fatalf("Expected output:\n%s\n\nactual:\n%s", expected, strings.TrimSpace(outBuf.String()))
	}
}

// TestDomainIntegration_Delete_DryRun_BlockedWithoutConnections pins the neutral rendering
// of a blocked dry run whose conflict carries the domain_in_use reason but no connections:
// no contradictory "0 tenant connection" line.
func TestDomainIntegration_Delete_DryRun_BlockedWithoutConnections_HumanOutput(t *testing.T) {
	mockAPI := &api.MockDomainAPI{
		DeleteDryRunFunc: func(endpoints configuration_models.EndpointsV2, apiKey string, organizationID string, domainID string) (*api.DomainDeletionCheck, error) {
			return nil, &api.DomainDeletionConflictError{Reason: api.DomainConflictReasonInUse}
		},
	}

	cmd, outBuf, errBuf := createTestDomainCmdStreams(mockAPI)
	cmd.SetArgs([]string{"domain", "delete", "--domain-id", "domain-blocked-empty", "--dry-run"})

	err := cmd.Execute()
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	expected := strings.TrimSpace(`
Domain domain-blocked-empty cannot be deleted: the deletion is blocked
Delete the tenant connection(s) using this domain, then retry
`)

	if strings.TrimSpace(outBuf.String()) != expected {
		t.Fatalf("Expected output:\n%s\n\nactual:\n%s", expected, strings.TrimSpace(outBuf.String()))
	}
	if strings.Contains(outBuf.String(), "0 tenant connection") {
		t.Fatalf("Expected no contradictory zero-connection line, got %q", outBuf.String())
	}
	if errBuf.Len() != 0 {
		t.Fatalf("Expected an empty error stream, got %q", errBuf.String())
	}
}

// TestDomainIntegration_Delete_DryRun_BlockedWithoutConnections_JSONOutput pins the json
// shape of a conflict with the domain_in_use reason but no connections: can_delete false
// and the reason, nothing else.
func TestDomainIntegration_Delete_DryRun_BlockedWithoutConnections_JSONOutput(t *testing.T) {
	mockAPI := &api.MockDomainAPI{
		DeleteDryRunFunc: func(endpoints configuration_models.EndpointsV2, apiKey string, organizationID string, domainID string) (*api.DomainDeletionCheck, error) {
			return nil, &api.DomainDeletionConflictError{Reason: api.DomainConflictReasonInUse}
		},
	}

	cmd, outBuf, _ := createTestDomainCmdStreams(mockAPI)
	cmd.SetArgs([]string{"domain", "delete", "--domain-id", "domain-blocked-empty", "--dry-run", "--output", "json"})

	err := cmd.Execute()
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	output := outBuf.String()
	if !strings.Contains(output, `"can_delete": false`) {
		t.Fatalf("Expected can_delete false, got %q", output)
	}
	if !strings.Contains(output, `"reason": "domain_in_use"`) {
		t.Fatalf("Expected the server-provided reason, got %q", output)
	}
	if strings.Contains(output, "connections") {
		t.Fatalf("Expected no fabricated connections, got %q", output)
	}
}

func TestDomainIntegration_Delete_DryRun_YAMLOutput(t *testing.T) {
	mockAPI := &api.MockDomainAPI{
		DeleteDryRunFunc: func(endpoints configuration_models.EndpointsV2, apiKey string, organizationID string, domainID string) (*api.DomainDeletionCheck, error) {
			return &api.DomainDeletionCheck{CanDelete: true}, nil
		},
	}

	cmd, outBuf, _ := createTestDomainCmdStreams(mockAPI)
	cmd.SetArgs([]string{"domain", "delete", "--domain-id", "domain-yaml", "--dry-run", "--output", "yaml"})

	err := cmd.Execute()
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	output := outBuf.String()
	if !strings.Contains(output, "can_delete: true") {
		t.Fatalf("Expected yaml output to contain can_delete, got %q", output)
	}
	if strings.Contains(output, "reason") || strings.Contains(output, "connections") {
		t.Fatalf("Expected the deletable yaml answer with no reason/connections, got %q", output)
	}
}

// TestDomainIntegration_Delete_DryRun_Blocked_MissingLabels_HumanOutput pins the human
// rendering when a blocking connection carries neither tenant fields nor gateways.
func TestDomainIntegration_Delete_DryRun_Blocked_MissingLabels_HumanOutput(t *testing.T) {
	mockAPI := &api.MockDomainAPI{
		DeleteDryRunFunc: func(endpoints configuration_models.EndpointsV2, apiKey string, organizationID string, domainID string) (*api.DomainDeletionCheck, error) {
			return nil, &api.DomainDeletionConflictError{
				Reason: api.DomainConflictReasonInUse,
				Connections: []api.DomainConnectionUsage{
					{ConnectionID: "conn-1"},
				},
			}
		},
	}

	cmd, outBuf, errBuf := createTestDomainCmdStreams(mockAPI)
	cmd.SetArgs([]string{"domain", "delete", "--domain-id", "domain-blocked", "--dry-run"})

	err := cmd.Execute()
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	expected := strings.TrimSpace(`
Domain domain-blocked cannot be deleted: it is referenced by 1 tenant connection
- connection conn-1 (tenant unknown tenant)
Delete the tenant connection(s) using this domain, then retry
`)

	if strings.TrimSpace(outBuf.String()) != expected {
		t.Fatalf("Expected output:\n%s\n\nactual:\n%s", expected, strings.TrimSpace(outBuf.String()))
	}
	if strings.Contains(outBuf.String(), "(tenant ,") || strings.Contains(outBuf.String(), "gateways: )") {
		t.Fatalf("Expected no empty label fragments, got %q", outBuf.String())
	}
	if errBuf.Len() != 0 {
		t.Fatalf("Expected an empty error stream, got %q", errBuf.String())
	}
}

// TestDomainIntegration_Delete_DryRun_Blocked_YAMLOutput pins the yaml shape of a blocked
// dry run: a connection without a subdomain must not emit a null subdomain key.
func TestDomainIntegration_Delete_DryRun_Blocked_YAMLOutput(t *testing.T) {
	mockAPI := &api.MockDomainAPI{
		DeleteDryRunFunc: func(endpoints configuration_models.EndpointsV2, apiKey string, organizationID string, domainID string) (*api.DomainDeletionCheck, error) {
			return nil, &api.DomainDeletionConflictError{
				Reason: api.DomainConflictReasonInUse,
				Connections: []api.DomainConnectionUsage{
					{
						ConnectionID: "conn-1",
						Tenant:       api.DomainConnectionTenant{ID: "tenant-1", Name: "Acme Corp"},
						Domain:       api.DomainConnectionDomain{ID: "domain-blocked", Name: "app.mycompany.com"},
						Gateways:     []api.DomainConnectionGateway{{ID: "gw-1", Name: "gateway-1"}},
					},
				},
			}
		},
	}

	cmd, outBuf, _ := createTestDomainCmdStreams(mockAPI)
	cmd.SetArgs([]string{"domain", "delete", "--domain-id", "domain-blocked", "--dry-run", "--output", "yaml"})

	err := cmd.Execute()
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	output := outBuf.String()
	for _, expected := range []string{"can_delete: false", "reason: domain_in_use", "connection_id: conn-1"} {
		if !strings.Contains(output, expected) {
			t.Fatalf("Expected yaml output to contain %q, got %q", expected, output)
		}
	}
	if strings.Contains(output, "subdomain") {
		t.Fatalf("Expected no subdomain key for a connection without a subdomain, got %q", output)
	}
}

func TestDomainIntegration_Verify_HumanOutput_Verified(t *testing.T) {
	mockAPI := &api.MockDomainAPI{
		VerifyFunc: func(endpoints configuration_models.EndpointsV2, apiKey string, organizationID string, domainID string) (*api.DomainVerifyResult, error) {
			return &api.DomainVerifyResult{Verified: true}, nil
		},
	}

	cmd, buf := createTestDomainCmd(mockAPI)
	cmd.SetArgs([]string{"domain", "verify", "--domain-id", "domain-verified"})

	err := cmd.Execute()
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	expected := "Domain domain-verified is verified\n"
	if buf.String() != expected {
		t.Fatalf("Expected output %q, got %q", expected, buf.String())
	}
}

func TestDomainIntegration_Verify_HumanOutput_NotVerified(t *testing.T) {
	mockAPI := &api.MockDomainAPI{
		VerifyFunc: func(endpoints configuration_models.EndpointsV2, apiKey string, organizationID string, domainID string) (*api.DomainVerifyResult, error) {
			return &api.DomainVerifyResult{Verified: false}, nil
		},
	}

	cmd, buf := createTestDomainCmd(mockAPI)
	cmd.SetArgs([]string{"domain", "verify", "--domain-id", "domain-not-verified"})

	err := cmd.Execute()
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	expected := "Domain domain-not-verified is not verified\n"
	if buf.String() != expected {
		t.Fatalf("Expected output %q, got %q", expected, buf.String())
	}
}

func TestDomainIntegration_Verify_JSONOutput(t *testing.T) {
	t.Skip("enable after printer migration")
	mockAPI := &api.MockDomainAPI{
		VerifyFunc: func(endpoints configuration_models.EndpointsV2, apiKey string, organizationID string, domainID string) (*api.DomainVerifyResult, error) {
			return &api.DomainVerifyResult{Verified: true}, nil
		},
	}

	cmd, buf := createTestDomainCmd(mockAPI)
	cmd.SetArgs([]string{"domain", "verify", "--domain-id", "domain-verify-json", "--output", "json"})

	err := cmd.Execute()
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, `"verified": true`) {
		t.Fatalf("Expected json output to contain verified result, got %q", output)
	}
}

func TestDomainIntegration_Describe_AliasInfo(t *testing.T) {
	mockAPI := &api.MockDomainAPI{
		GetFunc: func(endpoints configuration_models.EndpointsV2, apiKey string, organizationID string, domainID string) (*api.DomainDTO, error) {
			return &api.DomainDTO{
				ID:             "domain-alias",
				DomainName:     "alias-domain.com",
				OrganizationID: "test-org-id",
			}, nil
		},
	}

	cmd, buf := createTestDomainCmd(mockAPI)
	cmd.SetArgs([]string{"domain", "info", "--domain-id", "domain-alias"})

	err := cmd.Execute()
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if !strings.Contains(buf.String(), "alias-domain.com") {
		t.Fatalf("Expected output containing domain name via info alias, got %q", buf.String())
	}
}
