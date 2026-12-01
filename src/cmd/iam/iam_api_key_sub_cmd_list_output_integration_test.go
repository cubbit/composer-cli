package cmd_iam

import (
	"testing"
	"time"

	"github.com/cubbit/composer-cli/v2/src/api"
	"github.com/cubbit/composer-cli/v2/src/configuration/configuration_models"

	"bytes"

	"github.com/cubbit/composer-cli/v2/src/configuration/configuration_handler"

	"github.com/cubbit/composer-cli/v2/src/service/user"

	apikey "github.com/cubbit/composer-cli/v2/src/service/api_key"
)

func TestIAMAPIKeySubCmd_List_Output_JSON(t *testing.T) {
	frozen := time.Date(2026, 6, 24, 20, 24, 13, 0, time.UTC)
	organizationName := "test-org"
	mockUserAPI := &api.MockUserAPI{
		GetIAMUserSelfFunc: func(_ configuration_models.EndpointsV2, _ string, apiKey string) (*api.IAMUser, error) {
			if apiKey != "test-api-key" {
				t.Fatalf("Expected api key to be propagated, got %q", apiKey)
			}
			return &api.IAMUser{
				ID:               "operator-001",
				Username:         "admin",
				OrganizationName: &organizationName,
			}, nil
		},
		ListIAMAPIKeysFunc: func(
			_ configuration_models.EndpointsV2,
			apiKey string,
			organizationID string,
			operatorID string,
			_ int,
			_ int,
			_ string,
			_ string,
		) (*api.GenericPaginatedResponse[api.OperatorAPIKey], error) {
			if apiKey != "test-api-key" {
				t.Fatalf("Expected api key to be propagated, got %q", apiKey)
			}
			if organizationID != "test-org-id" {
				t.Fatalf("Expected organization ID to be propagated, got %q", organizationID)
			}
			if operatorID != "operator-001" {
				t.Fatalf("Expected operator ID to be propagated, got %q", operatorID)
			}

			return &api.GenericPaginatedResponse[api.OperatorAPIKey]{
				Data: []api.OperatorAPIKey{
					{
						ID:          "key-001",
						Name:        "automation",
						RedactedKey: "4f2a1b3c****************************",
						OperatorID:  "operator-001",
						CreatedAt:   frozen,
						ExpiresAt:   nil,
						Enabled:     true,
					},
					{
						ID:          "key-002",
						Name:        "ci-cd-key",
						RedactedKey: "9a8b7c6d****************************",
						OperatorID:  "operator-001",
						CreatedAt:   frozen,
						ExpiresAt:   nil,
						Enabled:     false,
					},
				},
				NextPage: nil,
				Count:    2,
			}, nil
		},
	}

	iamCmd, commandOutput := setupIAMAPIKeyIntegrationCommand(nil, mockUserAPI)
	iamCmd.SetArgs([]string{
		"api-key", "list",
		"--output", "json",
	})

	err := iamCmd.Execute()
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	expected := `[
  {
    "id": "key-001",
    "name": "automation",
    "api_key": "4f2a1b3c****************************",
    "operator_id": "operator-001",
    "created_at": "2026-06-24T20:24:13Z",
    "expires_at": null,
    "deleted_at": null,
    "banned_at": null,
    "enabled": true
  },
  {
    "id": "key-002",
    "name": "ci-cd-key",
    "api_key": "9a8b7c6d****************************",
    "operator_id": "operator-001",
    "created_at": "2026-06-24T20:24:13Z",
    "expires_at": null,
    "deleted_at": null,
    "banned_at": null,
    "enabled": false
  }
]
`
	if commandOutput.String() != expected {
		t.Errorf("JSON snapshot mismatch\nexpected:\n%s\nactual:\n%s", expected, commandOutput.String())
	}
}

func TestIAMAPIKeySubCmd_List_Output_YAML(t *testing.T) {
	frozen := time.Date(2026, 6, 24, 20, 24, 13, 0, time.UTC)
	organizationName := "test-org"
	mockUserAPI := &api.MockUserAPI{
		GetIAMUserSelfFunc: func(_ configuration_models.EndpointsV2, _ string, apiKey string) (*api.IAMUser, error) {
			if apiKey != "test-api-key" {
				t.Fatalf("Expected api key to be propagated, got %q", apiKey)
			}
			return &api.IAMUser{
				ID:               "operator-001",
				Username:         "admin",
				OrganizationName: &organizationName,
			}, nil
		},
		ListIAMAPIKeysFunc: func(
			_ configuration_models.EndpointsV2,
			apiKey string,
			organizationID string,
			operatorID string,
			_ int,
			_ int,
			_ string,
			_ string,
		) (*api.GenericPaginatedResponse[api.OperatorAPIKey], error) {
			if apiKey != "test-api-key" {
				t.Fatalf("Expected api key to be propagated, got %q", apiKey)
			}
			if organizationID != "test-org-id" {
				t.Fatalf("Expected organization ID to be propagated, got %q", organizationID)
			}
			if operatorID != "operator-001" {
				t.Fatalf("Expected operator ID to be propagated, got %q", operatorID)
			}

			return &api.GenericPaginatedResponse[api.OperatorAPIKey]{
				Data: []api.OperatorAPIKey{
					{
						ID:          "key-001",
						Name:        "automation",
						RedactedKey: "4f2a1b3c****************************",
						OperatorID:  "operator-001",
						CreatedAt:   frozen,
						ExpiresAt:   nil,
						Enabled:     true,
					},
					{
						ID:          "key-002",
						Name:        "ci-cd-key",
						RedactedKey: "9a8b7c6d****************************",
						OperatorID:  "operator-001",
						CreatedAt:   frozen,
						ExpiresAt:   nil,
						Enabled:     false,
					},
				},
				NextPage: nil,
				Count:    2,
			}, nil
		},
	}

	iamCmd, commandOutput := setupIAMAPIKeyIntegrationCommand(nil, mockUserAPI)
	iamCmd.SetArgs([]string{
		"api-key", "list",
		"--output", "yaml",
	})

	err := iamCmd.Execute()
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	expected := `- id: key-001
  name: automation
  api_key: 4f2a1b3c****************************
  operator_id: operator-001
  created_at: 2026-06-24T20:24:13Z
  expires_at: null
  deleted_at: null
  banned_at: null
  enabled: true
- id: key-002
  name: ci-cd-key
  api_key: 9a8b7c6d****************************
  operator_id: operator-001
  created_at: 2026-06-24T20:24:13Z
  expires_at: null
  deleted_at: null
  banned_at: null
  enabled: false

`
	if commandOutput.String() != expected {
		t.Errorf("YAML snapshot mismatch\nexpected:\n%s\nactual:\n%s", expected, commandOutput.String())
	}
}

func TestIAMAPIKeySubCmd_List_Output_JSON_FromProfile(t *testing.T) {
	frozen := time.Date(2026, 6, 24, 20, 24, 13, 0, time.UTC)
	organizationName := "test-org"
	mockUserAPI := &api.MockUserAPI{
		GetIAMUserSelfFunc: func(_ configuration_models.EndpointsV2, _ string, apiKey string) (*api.IAMUser, error) {
			if apiKey != "test-api-key" {
				t.Fatalf("Expected api key to be propagated, got %q", apiKey)
			}
			return &api.IAMUser{
				ID:               "operator-001",
				Username:         "admin",
				OrganizationName: &organizationName,
			}, nil
		},
		ListIAMAPIKeysFunc: func(
			_ configuration_models.EndpointsV2,
			apiKey string,
			organizationID string,
			operatorID string,
			_ int,
			_ int,
			_ string,
			_ string,
		) (*api.GenericPaginatedResponse[api.OperatorAPIKey], error) {
			if apiKey != "test-api-key" {
				t.Fatalf("Expected api key to be propagated, got %q", apiKey)
			}
			if organizationID != "test-org-id" {
				t.Fatalf("Expected organization ID to be propagated, got %q", organizationID)
			}
			if operatorID != "operator-001" {
				t.Fatalf("Expected operator ID to be propagated, got %q", operatorID)
			}

			return &api.GenericPaginatedResponse[api.OperatorAPIKey]{
				Data: []api.OperatorAPIKey{
					{
						ID:          "key-001",
						Name:        "automation",
						RedactedKey: "4f2a1b3c****************************",
						OperatorID:  "operator-001",
						CreatedAt:   frozen,
						ExpiresAt:   nil,
						Enabled:     true,
					},
					{
						ID:          "key-002",
						Name:        "ci-cd-key",
						RedactedKey: "9a8b7c6d****************************",
						OperatorID:  "operator-001",
						CreatedAt:   frozen,
						ExpiresAt:   nil,
						Enabled:     false,
					},
				},
				NextPage: nil,
				Count:    2,
			}, nil
		},
	}
	mockCfg := configuration_handler.NewMockConfigurationHandler()
	mockCfg.GetActiveProfileFunc = func() (configuration_models.ProfileV2, error) {
		return configuration_models.ProfileV2{
			APIKey:         "test-api-key",
			OrganizationID: "test-org-id",
			Output:         "json",
			Endpoints: configuration_models.EndpointsV2{
				IAM: "https://iam.example.com",
			},
		}, nil
	}

	userService := user.NewUserService(mockCfg, nil, mockUserAPI)
	apiKeyService := apikey.NewAPIKeyService(mockCfg, mockUserAPI)
	iamCmd := NewIAMCmd(userService, apiKeyService)
	iamCmd.PersistentFlags().String("profile", "", "Profile")
	iamCmd.PersistentFlags().String("output", "human", "Output format")
	iamCmd.PersistentFlags().Bool("no-headers", false, "No headers")
	iamCmd.PersistentFlags().Bool("quiet", false, "Quiet mode")

	commandOutput := new(bytes.Buffer)
	iamCmd.SetOut(commandOutput)
	iamCmd.SetErr(commandOutput)
	iamCmd.SetArgs([]string{
		"api-key", "list",
	})

	err := iamCmd.Execute()
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	expected := `[
  {
    "id": "key-001",
    "name": "automation",
    "api_key": "4f2a1b3c****************************",
    "operator_id": "operator-001",
    "created_at": "2026-06-24T20:24:13Z",
    "expires_at": null,
    "deleted_at": null,
    "banned_at": null,
    "enabled": true
  },
  {
    "id": "key-002",
    "name": "ci-cd-key",
    "api_key": "9a8b7c6d****************************",
    "operator_id": "operator-001",
    "created_at": "2026-06-24T20:24:13Z",
    "expires_at": null,
    "deleted_at": null,
    "banned_at": null,
    "enabled": false
  }
]
`
	if commandOutput.String() != expected {
		t.Errorf("JSON snapshot mismatch\nexpected:\n%s\nactual:\n%s", expected, commandOutput.String())
	}
}

func TestIAMAPIKeySubCmd_List_Output_YAML_FromProfile(t *testing.T) {
	frozen := time.Date(2026, 6, 24, 20, 24, 13, 0, time.UTC)
	organizationName := "test-org"
	mockUserAPI := &api.MockUserAPI{
		GetIAMUserSelfFunc: func(_ configuration_models.EndpointsV2, _ string, apiKey string) (*api.IAMUser, error) {
			if apiKey != "test-api-key" {
				t.Fatalf("Expected api key to be propagated, got %q", apiKey)
			}
			return &api.IAMUser{
				ID:               "operator-001",
				Username:         "admin",
				OrganizationName: &organizationName,
			}, nil
		},
		ListIAMAPIKeysFunc: func(
			_ configuration_models.EndpointsV2,
			apiKey string,
			organizationID string,
			operatorID string,
			_ int,
			_ int,
			_ string,
			_ string,
		) (*api.GenericPaginatedResponse[api.OperatorAPIKey], error) {
			if apiKey != "test-api-key" {
				t.Fatalf("Expected api key to be propagated, got %q", apiKey)
			}
			if organizationID != "test-org-id" {
				t.Fatalf("Expected organization ID to be propagated, got %q", organizationID)
			}
			if operatorID != "operator-001" {
				t.Fatalf("Expected operator ID to be propagated, got %q", operatorID)
			}

			return &api.GenericPaginatedResponse[api.OperatorAPIKey]{
				Data: []api.OperatorAPIKey{
					{
						ID:          "key-001",
						Name:        "automation",
						RedactedKey: "4f2a1b3c****************************",
						OperatorID:  "operator-001",
						CreatedAt:   frozen,
						ExpiresAt:   nil,
						Enabled:     true,
					},
					{
						ID:          "key-002",
						Name:        "ci-cd-key",
						RedactedKey: "9a8b7c6d****************************",
						OperatorID:  "operator-001",
						CreatedAt:   frozen,
						ExpiresAt:   nil,
						Enabled:     false,
					},
				},
				NextPage: nil,
				Count:    2,
			}, nil
		},
	}
	mockCfg := configuration_handler.NewMockConfigurationHandler()
	mockCfg.GetActiveProfileFunc = func() (configuration_models.ProfileV2, error) {
		return configuration_models.ProfileV2{
			APIKey:         "test-api-key",
			OrganizationID: "test-org-id",
			Output:         "yaml",
			Endpoints: configuration_models.EndpointsV2{
				IAM: "https://iam.example.com",
			},
		}, nil
	}

	userService := user.NewUserService(mockCfg, nil, mockUserAPI)
	apiKeyService := apikey.NewAPIKeyService(mockCfg, mockUserAPI)
	iamCmd := NewIAMCmd(userService, apiKeyService)
	iamCmd.PersistentFlags().String("profile", "", "Profile")
	iamCmd.PersistentFlags().String("output", "human", "Output format")
	iamCmd.PersistentFlags().Bool("no-headers", false, "No headers")
	iamCmd.PersistentFlags().Bool("quiet", false, "Quiet mode")

	commandOutput := new(bytes.Buffer)
	iamCmd.SetOut(commandOutput)
	iamCmd.SetErr(commandOutput)
	iamCmd.SetArgs([]string{
		"api-key", "list",
	})

	err := iamCmd.Execute()
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	expected := `- id: key-001
  name: automation
  api_key: 4f2a1b3c****************************
  operator_id: operator-001
  created_at: 2026-06-24T20:24:13Z
  expires_at: null
  deleted_at: null
  banned_at: null
  enabled: true
- id: key-002
  name: ci-cd-key
  api_key: 9a8b7c6d****************************
  operator_id: operator-001
  created_at: 2026-06-24T20:24:13Z
  expires_at: null
  deleted_at: null
  banned_at: null
  enabled: false

`
	if commandOutput.String() != expected {
		t.Errorf("YAML snapshot mismatch\nexpected:\n%s\nactual:\n%s", expected, commandOutput.String())
	}
}
