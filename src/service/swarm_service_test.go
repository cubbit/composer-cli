package service

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
	"time"

	api "github.com/cubbit/composer-cli/v2/src/api"
	"github.com/cubbit/composer-cli/v2/src/configuration/configuration_handler"
	"github.com/cubbit/composer-cli/v2/src/configuration/configuration_models"
)

func TestSwarmService_Describe_WithPositionalID_Human(t *testing.T) {
	mockCfg := configuration_handler.NewMockConfigurationHandler()
	mockCfg.GetActiveProfileFunc = func() (configuration_models.ProfileV2, error) {
		return configuration_models.ProfileV2{
			APIKey:         "test-api-key",
			OrganizationID: "test-org-id",
			Output:         configuration_models.OutputHuman,
			Endpoints: configuration_models.EndpointsV2{
				IAM:  "https://iam.example.com",
				Dash: "https://dash.example.com",
				CH:   "https://ch.example.com",
			},
		}, nil
	}

	createdAt := time.Date(2024, 1, 15, 10, 30, 0, 0, time.UTC)
	description := "Test swarm"
	mockSwarmAPI := &api.MockSwarmAPI{
		GetSwarmV5Func: func(endpoints configuration_models.EndpointsV2, apiKey string, organizationID string, swarmID string) (*api.SwarmV5Presentation, error) {
			if apiKey != "test-api-key" {
				t.Fatalf("Expected api key to be propagated, got %q", apiKey)
			}
			if organizationID != "test-org-id" {
				t.Fatalf("Expected organization ID to be propagated, got %q", organizationID)
			}
			if swarmID != "swarm-123" {
				t.Fatalf("Expected swarm ID swarm-123, got %q", swarmID)
			}

			return &api.SwarmV5Presentation{
				SwarmV5: api.SwarmV5{
					ListSwarmV5Item: api.ListSwarmV5Item{
						ID:                   "swarm-123",
						Name:                 "test-swarm",
						TotalStorageBytes:    1024,
						UsedStorageBytes:     512,
						CreatedAt:            createdAt,
						NexusCount:           2,
						RedundancyClassCount: 1,
					},
					OrganizationID: "test-org-id",
					OwnerID:        "owner-123",
					Description:    &description,
					Configuration: map[string]interface{}{
						"tier": "hot",
					},
					CreationStatus: "created",
				},
			}, nil
		},
	}

	service := NewSwarmService(mockCfg, mockSwarmAPI, &api.MockLocationAPI{}, &api.ProcessAPI{}, NewRedundancyClassValidator())
	cmd := setupTestCommand()
	cmd.SetOut(new(bytes.Buffer))
	cmd.Flags().String("swarm-id", "", "Swarm ID")
	cmd.Flags().String("swarm-name", "", "Swarm name")

	err := service.Describe(cmd, []string{"swarm-123"})
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	output := cmd.OutOrStdout().(*bytes.Buffer).String()
	if !strings.Contains(output, "test-swarm") || !strings.Contains(output, "Metadata") || !strings.Contains(output, "ID: swarm-123") {
		t.Fatalf("Expected human output to contain swarm details, got %q", output)
	}
}

func TestSwarmService_Describe_WithSwarmName_JSON(t *testing.T) {
	mockCfg := configuration_handler.NewMockConfigurationHandler()
	mockCfg.GetActiveProfileFunc = func() (configuration_models.ProfileV2, error) {
		return configuration_models.ProfileV2{
			APIKey:         "test-api-key",
			OrganizationID: "test-org-id",
			Output:         configuration_models.OutputHuman,
			Endpoints: configuration_models.EndpointsV2{
				IAM:  "https://iam.example.com",
				Dash: "https://dash.example.com",
				CH:   "https://ch.example.com",
			},
		}, nil
	}

	createdAt := time.Date(2024, 1, 15, 10, 30, 0, 0, time.UTC)
	mockSwarmAPI := &api.MockSwarmAPI{
		ListSwarmsV5Func: func(endpoints configuration_models.EndpointsV2, apiKey string, organizationID string, page int, items int) (*api.GenericPaginatedResponse[api.ListSwarmV5ItemPresentation], error) {
			if page != 1 || items != 1000 {
				t.Fatalf("Expected default pagination to resolve swarm by name, got page=%d items=%d", page, items)
			}

			return &api.GenericPaginatedResponse[api.ListSwarmV5ItemPresentation]{
				Data: []api.ListSwarmV5ItemPresentation{
					{
						ListSwarmV5Item: api.ListSwarmV5Item{
							ID:   "swarm-456",
							Name: "named-swarm",
						},
					},
				},
			}, nil
		},
		GetSwarmV5Func: func(endpoints configuration_models.EndpointsV2, apiKey string, organizationID string, swarmID string) (*api.SwarmV5Presentation, error) {
			if swarmID != "swarm-456" {
				t.Fatalf("Expected resolved swarm ID swarm-456, got %q", swarmID)
			}

			return &api.SwarmV5Presentation{
				SwarmV5: api.SwarmV5{
					ListSwarmV5Item: api.ListSwarmV5Item{
						ID:                   "swarm-456",
						Name:                 "named-swarm",
						TotalStorageBytes:    2048,
						UsedStorageBytes:     1024,
						CreatedAt:            createdAt,
						NexusCount:           1,
						RedundancyClassCount: 1,
					},
					OrganizationID: "test-org-id",
					OwnerID:        "owner-456",
					Configuration:  map[string]interface{}{},
				},
			}, nil
		},
	}

	service := NewSwarmService(mockCfg, mockSwarmAPI, &api.MockLocationAPI{}, &api.ProcessAPI{}, NewRedundancyClassValidator())
	cmd := setupTestCommand()
	cmd.SetOut(new(bytes.Buffer))
	cmd.Flags().String("swarm-id", "", "Swarm ID")
	cmd.Flags().String("swarm-name", "", "Swarm name")
	cmd.Flags().Set("swarm-name", "named-swarm")
	cmd.Flags().Set("output", "json")

	err := service.Describe(cmd, nil)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	output := cmd.OutOrStdout().(*bytes.Buffer).String()
	if !strings.Contains(output, `"id": "swarm-456"`) {
		t.Fatalf("Expected json output to contain 'id: swarm-456', got %q", output)
	}
}

func TestSwarmService_Describe_WithSwarmName_PaginatesUntilFound(t *testing.T) {
	mockCfg := configuration_handler.NewMockConfigurationHandler()
	mockCfg.GetActiveProfileFunc = func() (configuration_models.ProfileV2, error) {
		return configuration_models.ProfileV2{
			APIKey:         "test-api-key",
			OrganizationID: "test-org-id",
			Output:         configuration_models.OutputHuman,
			Endpoints: configuration_models.EndpointsV2{
				IAM:  "https://iam.example.com",
				Dash: "https://dash.example.com",
				CH:   "https://ch.example.com",
			},
		}, nil
	}

	callCount := 0
	mockSwarmAPI := &api.MockSwarmAPI{
		ListSwarmsV5Func: func(endpoints configuration_models.EndpointsV2, apiKey string, organizationID string, page int, items int) (*api.GenericPaginatedResponse[api.ListSwarmV5ItemPresentation], error) {
			callCount++
			if items != 1000 {
				t.Fatalf("Expected items per page 1000, got %d", items)
			}

			switch page {
			case 1:
				return &api.GenericPaginatedResponse[api.ListSwarmV5ItemPresentation]{
					Data: []api.ListSwarmV5ItemPresentation{
						{
							ListSwarmV5Item: api.ListSwarmV5Item{
								ID:   "swarm-001",
								Name: "first-page-swarm",
							},
						},
					},
					NextPage: func() *int { next := 2; return &next }(),
				}, nil
			case 2:
				return &api.GenericPaginatedResponse[api.ListSwarmV5ItemPresentation]{
					Data: []api.ListSwarmV5ItemPresentation{
						{
							ListSwarmV5Item: api.ListSwarmV5Item{
								ID:   "swarm-789",
								Name: "paged-swarm",
							},
						},
					},
				}, nil
			default:
				t.Fatalf("Unexpected page requested: %d", page)
				return nil, nil
			}
		},
		GetSwarmV5Func: func(endpoints configuration_models.EndpointsV2, apiKey string, organizationID string, swarmID string) (*api.SwarmV5Presentation, error) {
			if swarmID != "swarm-789" {
				t.Fatalf("Expected resolved swarm ID swarm-789, got %q", swarmID)
			}

			return &api.SwarmV5Presentation{
				SwarmV5: api.SwarmV5{
					ListSwarmV5Item: api.ListSwarmV5Item{
						ID:   "swarm-789",
						Name: "paged-swarm",
					},
					OrganizationID: "test-org-id",
					OwnerID:        "owner-789",
					Configuration:  map[string]interface{}{},
				},
			}, nil
		},
	}

	service := NewSwarmService(mockCfg, mockSwarmAPI, &api.MockLocationAPI{}, &api.ProcessAPI{}, NewRedundancyClassValidator())
	cmd := setupTestCommand()
	cmd.SetOut(new(bytes.Buffer))
	cmd.Flags().String("swarm-id", "", "Swarm ID")
	cmd.Flags().String("swarm-name", "", "Swarm name")
	cmd.Flags().Set("swarm-name", "paged-swarm")
	cmd.Flags().Set("output", "json")

	err := service.Describe(cmd, nil)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if callCount != 2 {
		t.Fatalf("Expected two list calls to page through results, got %d", callCount)
	}
}

func TestSwarmService_Describe_WithUnknownSwarmName(t *testing.T) {
	mockCfg := configuration_handler.NewMockConfigurationHandler()
	mockCfg.GetActiveProfileFunc = func() (configuration_models.ProfileV2, error) {
		return configuration_models.ProfileV2{
			APIKey:         "test-api-key",
			OrganizationID: "test-org-id",
			Output:         configuration_models.OutputHuman,
			Endpoints: configuration_models.EndpointsV2{
				IAM:  "https://iam.example.com",
				Dash: "https://dash.example.com",
				CH:   "https://ch.example.com",
			},
		}, nil
	}

	mockSwarmAPI := &api.MockSwarmAPI{
		ListSwarmsV5Func: func(endpoints configuration_models.EndpointsV2, apiKey string, organizationID string, page int, items int) (*api.GenericPaginatedResponse[api.ListSwarmV5ItemPresentation], error) {
			return &api.GenericPaginatedResponse[api.ListSwarmV5ItemPresentation]{
				Data: []api.ListSwarmV5ItemPresentation{},
			}, nil
		},
	}

	service := NewSwarmService(mockCfg, mockSwarmAPI, &api.MockLocationAPI{}, &api.ProcessAPI{}, NewRedundancyClassValidator())
	cmd := setupTestCommand()
	cmd.Flags().String("swarm-id", "", "Swarm ID")
	cmd.Flags().String("swarm-name", "", "Swarm name")
	cmd.Flags().Set("swarm-name", "missing-swarm")

	err := service.Describe(cmd, nil)
	if err == nil {
		t.Fatal("Expected error, got nil")
	}

	if !strings.Contains(err.Error(), "swarm with name 'missing-swarm' not found") {
		t.Fatalf("Expected not found error, got %v", err)
	}
}

func TestSwarmService_List_Human(t *testing.T) {
	mockCfg := configuration_handler.NewMockConfigurationHandler()
	mockCfg.GetActiveProfileFunc = func() (configuration_models.ProfileV2, error) {
		return configuration_models.ProfileV2{
			APIKey:         "test-api-key",
			OrganizationID: "test-org-id",
			Output:         configuration_models.OutputHuman,
			Endpoints: configuration_models.EndpointsV2{
				IAM:  "https://iam.example.com",
				Dash: "https://dash.example.com",
				CH:   "https://ch.example.com",
			},
		}, nil
	}

	createdAt := time.Date(2024, 1, 15, 10, 30, 0, 0, time.UTC)
	status := api.EvaluatedStatusType("online")

	mockSwarmAPI := &api.MockSwarmAPI{
		ListSwarmsV5Func: func(endpoints configuration_models.EndpointsV2, apiKey string, organizationID string, page int, items int) (*api.GenericPaginatedResponse[api.ListSwarmV5ItemPresentation], error) {
			if apiKey != "test-api-key" {
				t.Fatalf("Expected api key to be propagated, got %q", apiKey)
			}
			if organizationID != "test-org-id" {
				t.Fatalf("Expected organization ID to be propagated, got %q", organizationID)
			}
			if page != 1 || items != 100 {
				t.Fatalf("Expected page=1 items=100, got page=%d items=%d", page, items)
			}

			return &api.GenericPaginatedResponse[api.ListSwarmV5ItemPresentation]{
				Data: []api.ListSwarmV5ItemPresentation{
					{
						ListSwarmV5Item: api.ListSwarmV5Item{
							ID:                   "swarm-001",
							Name:                 "prod-swarm",
							TotalStorageBytes:    1099511627776,
							UsedStorageBytes:     549755813888,
							CreatedAt:            createdAt,
							NexusCount:           3,
							RedundancyClassCount: 2,
						},
						SummaryStatusNullable: api.SummaryStatusNullable{
							EvaluatedStatus: &status,
						},
					},
				},
				NextPage: nil,
				Count:    1,
			}, nil
		},
	}

	service := NewSwarmService(mockCfg, mockSwarmAPI, &api.MockLocationAPI{}, &api.ProcessAPI{}, NewRedundancyClassValidator())
	cmd := setupTestCommand()
	cmd.Flags().Set("output", "human")

	err := service.List(cmd, nil)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	output := cmd.OutOrStdout().(*bytes.Buffer).String()
	if !strings.Contains(output, "prod-swarm") || !strings.Contains(output, "Used Capacity") || !strings.Contains(output, "Last Sync") {
		t.Fatalf("Expected output to contain formatted swarm list, got %q", output)
	}
}

func TestSwarmService_List_JSON(t *testing.T) {
	mockCfg := configuration_handler.NewMockConfigurationHandler()
	mockCfg.GetActiveProfileFunc = func() (configuration_models.ProfileV2, error) {
		return configuration_models.ProfileV2{
			APIKey:         "test-api-key",
			OrganizationID: "test-org-id",
			Output:         configuration_models.OutputHuman,
			Endpoints: configuration_models.EndpointsV2{
				IAM:  "https://iam.example.com",
				Dash: "https://dash.example.com",
				CH:   "https://ch.example.com",
			},
		}, nil
	}

	createdAt := time.Date(2024, 1, 15, 10, 30, 0, 0, time.UTC)

	mockSwarmAPI := &api.MockSwarmAPI{
		ListSwarmsV5Func: func(endpoints configuration_models.EndpointsV2, apiKey string, organizationID string, page int, items int) (*api.GenericPaginatedResponse[api.ListSwarmV5ItemPresentation], error) {
			return &api.GenericPaginatedResponse[api.ListSwarmV5ItemPresentation]{
				Data: []api.ListSwarmV5ItemPresentation{
					{
						ListSwarmV5Item: api.ListSwarmV5Item{
							ID:                   "swarm-001",
							Name:                 "prod-swarm",
							TotalStorageBytes:    1024,
							UsedStorageBytes:     512,
							CreatedAt:            createdAt,
							NexusCount:           3,
							RedundancyClassCount: 2,
						},
					},
				},
				NextPage: nil,
				Count:    1,
			}, nil
		},
	}

	service := NewSwarmService(mockCfg, mockSwarmAPI, &api.MockLocationAPI{}, &api.ProcessAPI{}, NewRedundancyClassValidator())
	cmd := setupTestCommand()
	cmd.Flags().Set("output", "json")

	err := service.List(cmd, nil)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	output := cmd.OutOrStdout().(*bytes.Buffer).String()
	if !strings.Contains(output, `"id": "swarm-001"`) {
		t.Fatalf("Expected json output to contain swarm data, got %q", output)
	}
}

func TestSwarmService_List_Pagination(t *testing.T) {
	mockCfg := configuration_handler.NewMockConfigurationHandler()
	mockCfg.GetActiveProfileFunc = func() (configuration_models.ProfileV2, error) {
		return configuration_models.ProfileV2{
			APIKey:         "test-api-key",
			OrganizationID: "test-org-id",
			Output:         configuration_models.OutputHuman,
			Endpoints: configuration_models.EndpointsV2{
				IAM:  "https://iam.example.com",
				Dash: "https://dash.example.com",
				CH:   "https://ch.example.com",
			},
		}, nil
	}

	callCount := 0
	mockSwarmAPI := &api.MockSwarmAPI{
		ListSwarmsV5Func: func(endpoints configuration_models.EndpointsV2, apiKey string, organizationID string, page int, items int) (*api.GenericPaginatedResponse[api.ListSwarmV5ItemPresentation], error) {
			callCount++
			if callCount == 1 {
				return &api.GenericPaginatedResponse[api.ListSwarmV5ItemPresentation]{
					Data: []api.ListSwarmV5ItemPresentation{
						{ListSwarmV5Item: api.ListSwarmV5Item{ID: "swarm-page1", Name: "page1"}},
					},
					NextPage: func() *int { p := 2; return &p }(),
					Count:    3,
				}, nil
			}
			return &api.GenericPaginatedResponse[api.ListSwarmV5ItemPresentation]{
				Data: []api.ListSwarmV5ItemPresentation{
					{ListSwarmV5Item: api.ListSwarmV5Item{ID: "swarm-page2", Name: "page2"}},
					{ListSwarmV5Item: api.ListSwarmV5Item{ID: "swarm-page3", Name: "page3"}},
				},
				NextPage: nil,
				Count:    2,
			}, nil
		},
	}

	service := NewSwarmService(mockCfg, mockSwarmAPI, &api.MockLocationAPI{}, &api.ProcessAPI{}, NewRedundancyClassValidator())
	cmd := setupTestCommand()
	cmd.Flags().Set("output", "json")

	err := service.List(cmd, nil)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if callCount != 2 {
		t.Fatalf("Expected 2 API calls for 2 pages, got %d", callCount)
	}

	output := cmd.OutOrStdout().(*bytes.Buffer).String()
	if !strings.Contains(output, "swarm-page1") || !strings.Contains(output, "swarm-page2") || !strings.Contains(output, "swarm-page3") {
		t.Fatalf("Expected all paginated results in output, got %q", output)
	}
}

func TestSwarmService_InterfaceCompliance(t *testing.T) {
	var _ SwarmServiceInterface = SwarmService{}
}

func TestNodesNeededForDisks(t *testing.T) {
	tests := []struct {
		name     string
		disks    int
		perNode  int
		expected int
	}{
		{name: "exact division", disks: 6, perNode: 3, expected: 2},
		{name: "rounds up", disks: 5, perNode: 3, expected: 2},
		{name: "one disk", disks: 1, perNode: 5, expected: 1},
		{name: "uses all nodes", disks: 15, perNode: 3, expected: 5},
		{name: "no disks", disks: 0, perNode: 3, expected: 0},
		{name: "no per node capacity", disks: 5, perNode: 0, expected: 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := nodesNeededForDisks(tt.disks, tt.perNode); got != tt.expected {
				t.Errorf("nodesNeededForDisks(%d, %d) = %d, want %d", tt.disks, tt.perNode, got, tt.expected)
			}
		})
	}
}

func TestRedundancyOverhead(t *testing.T) {
	tests := []struct {
		name           string
		outerN, outerK int
		innerN, innerK int
		expected       float64
	}{
		{name: "single location 3+2", outerN: 1, outerK: 0, innerN: 3, innerK: 2, expected: 5.0 / 3.0},
		{name: "single location 5+1", outerN: 1, outerK: 0, innerN: 5, innerK: 1, expected: 6.0 / 5.0},
		{name: "geo and local", outerN: 3, outerK: 2, innerN: 4, innerK: 2, expected: (5.0 / 3.0) * (6.0 / 4.0)},
		{name: "no geo redundancy", outerN: 0, outerK: 0, innerN: 3, innerK: 2, expected: 0},
		{name: "no local redundancy", outerN: 1, outerK: 0, innerN: 0, innerK: 0, expected: 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := redundancyOverhead(tt.outerN, tt.outerK, tt.innerN, tt.innerK)
			if diff := got - tt.expected; diff < -1e-9 || diff > 1e-9 {
				t.Errorf("redundancyOverhead(%d, %d, %d, %d) = %f, want %f", tt.outerN, tt.outerK, tt.innerN, tt.innerK, got, tt.expected)
			}
		})
	}
}

func TestFormatRCPreview(t *testing.T) {
	rc := api.RedundancyClassRequest{
		Name:              "rc-strong",
		OuterN:            1,
		OuterK:            0,
		InnerN:            3,
		InnerK:            2,
		AntiAffinityGroup: 3,
	}

	want := "Name: rc-strong\n" +
		"Geo N+K: 1+0   Local N+K: 3+2   AAG: 3\n" +
		"Overhead: 1.67x\n" +
		"Tolerates: 0 locations, 2 disks per location\n" +
		"Locations: 1"

	if got := formatRCPreview(rc, 1); got != want {
		t.Errorf("formatRCPreview() =\n%s\nwant\n%s", got, want)
	}
}

func TestFormatRCPreview_Pluralization(t *testing.T) {
	rc := api.RedundancyClassRequest{
		Name:              "rc-geo",
		OuterN:            3,
		OuterK:            1,
		InnerN:            4,
		InnerK:            2,
		AntiAffinityGroup: 2,
	}

	want := "Name: rc-geo\n" +
		"Geo N+K: 3+1   Local N+K: 4+2   AAG: 2\n" +
		"Overhead: 2.00x\n" +
		"Tolerates: 1 location, 2 disks per location\n" +
		"Locations: 4"

	if got := formatRCPreview(rc, 4); got != want {
		t.Errorf("formatRCPreview() =\n%s\nwant\n%s", got, want)
	}
}

func TestRedundancyClassCopy(t *testing.T) {
	tests := []struct {
		name string
		got  string
		want string
	}{
		{
			name: "step 6.1 title",
			got:  rcAAGTitle,
			want: "Phase 2 - Redundancy Class Definition\nStep 6.1 of 9: Anti-affinity (AAG): max disks per node",
		},
		{
			name: "step 6.1 question",
			got:  fmt.Sprintf(rcAAGQuestionFmt, 5),
			want: "Max disks per node?\n(Min: 1, Max: 5)",
		},
		{
			name: "step 6.1 explanation",
			got:  rcAAGExplanation,
			want: "A cap, not a target: a node may provide fewer.",
		},
		{
			name: "step 6.2 title",
			got:  rcGeoKTitle,
			want: "Phase 2 - Redundancy Class Definition\nStep 6.2 of 9: Geographical K",
		},
		{
			name: "step 6.2 question",
			got:  fmt.Sprintf(rcGeoKQuestionFmt, 0),
			want: "Locations you can afford to lose?\n(Min: 0, Max: 0)",
		},
		{
			name: "step 6.2 explanation",
			got:  rcGeoKExplanation,
			want: "Data survives losing this many locations.",
		},
		{
			name: "step 6.2 hint singular",
			got:  geoLocationsHint(1),
			want: "Geographical N: 1 location must stay online.",
		},
		{
			name: "step 6.2 hint plural",
			got:  geoLocationsHint(3),
			want: "Geographical N: 3 locations must stay online.",
		},
		{
			name: "step 6.3 title",
			got:  rcLocalNKTitle,
			want: "Phase 2 - Redundancy Class Definition\nStep 6.3 of 9: Local N+K (disks per location)",
		},
		{
			name: "step 6.3 question",
			got:  fmt.Sprintf(rcLocalNKQuestionFmt, 15),
			want: "Disks per location?\n(Min: 1, Max: 15)",
		},
		{
			name: "step 6.3 explanation",
			got:  rcLocalNKExplanation,
			want: "Data + parity disks in each location.",
		},
		{
			name: "step 6.3 hint rounds up",
			got:  localNKHint(5, 3),
			want: "2 nodes needed: 5 disks / max 3 per node",
		},
		{
			name: "step 6.3 hint singular",
			got:  localNKHint(1, 5),
			want: "1 node needed: 1 disk / max 5 per node",
		},
		{
			name: "step 6.4 title",
			got:  rcLocalKTitle,
			want: "Phase 2 - Redundancy Class Definition\nStep 6.4 of 9: Local K",
		},
		{
			name: "step 6.4 question",
			got:  fmt.Sprintf(rcLocalKQuestionFmt, 4),
			want: "Disks you can lose in a location?\n(Min: 0, Max: 4)",
		},
		{
			name: "step 6.4 explanation",
			got:  rcLocalKExplanation,
			want: "Safe only if they sit on different nodes.",
		},
		{
			name: "step 6.4 hint",
			got:  localKHint(3, 2, 2),
			want: "Local N: 3 data disks + 2 parity.",
		},
		{
			name: "step 6.4 hint singular",
			got:  localNHint(1, 0),
			want: "Local N: 1 data disk + 0 parity.",
		},
		{
			name: "step 6.4 warning when aag exceeds k",
			got:  localKHint(3, 2, 3),
			want: "Local N: 3 data disks + 2 parity.\n⚠ AAG 3 > K 2: a node loss may erase more than K disks.",
		},
		{
			name: "step 6.4 warning when k is zero",
			got:  localKHint(5, 0, 2),
			want: "Local N: 5 data disks + 0 parity.\n⚠ AAG 2 > K 0: a node loss may erase more than K disks.",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.got != tt.want {
				t.Errorf("got %q, want %q", tt.got, tt.want)
			}

			assertLineWidth(t, tt.want, 60)
		})
	}
}

func TestFormatRCPreview_LongNameIsTruncated(t *testing.T) {
	rc := api.RedundancyClassRequest{
		Name:              strings.Repeat("n", 200),
		OuterN:            1,
		OuterK:            0,
		InnerN:            3,
		InnerK:            2,
		AntiAffinityGroup: 3,
	}

	firstLine := strings.Split(formatRCPreview(rc, 1), "\n")[0]

	if !strings.HasSuffix(firstLine, "…") {
		t.Errorf("expected a truncated name, got %q", firstLine)
	}

	name := strings.TrimPrefix(firstLine, "Name: ")
	if got := len([]rune(name)); got != rcPreviewNameLimit {
		t.Errorf("truncated name is %d runes, want %d", got, rcPreviewNameLimit)
	}

	assertLineWidth(t, formatRCPreview(rc, 1), 60)
}

func TestDynamicCopyLineWidth(t *testing.T) {
	rc := api.RedundancyClassRequest{
		Name:              strings.Repeat("n", 200),
		OuterN:            99,
		OuterK:            99,
		InnerN:            99,
		InnerK:            99,
		AntiAffinityGroup: 99,
	}

	assertLineWidth(t, formatRCPreview(rc, 99), 60)
	assertLineWidth(t, localNKHint(999, 3), 60)
	assertLineWidth(t, localNKHint(99999, 1), 60)
	assertLineWidth(t, localKHint(99999, 99, 99), 60)
	assertLineWidth(t, localKHint(99999, 1, 99), 60)
	assertLineWidth(t, geoLocationsHint(99), 60)
}

func assertLineWidth(t *testing.T, value string, limit int) {
	t.Helper()

	for _, line := range strings.Split(value, "\n") {
		if got := len([]rune(line)); got > limit {
			t.Errorf("line %q is %d runes, want <= %d", line, got, limit)
		}
	}
}

func TestNodeFailureWarning(t *testing.T) {
	tests := []struct {
		name   string
		aag    int
		localK int
		want   string
	}{
		{name: "aag above k", aag: 3, localK: 2, want: "⚠ AAG 3 > K 2: a node loss may erase more than K disks."},
		{name: "aag above zero", aag: 2, localK: 0, want: "⚠ AAG 2 > K 0: a node loss may erase more than K disks."},
		{name: "aag equals k", aag: 2, localK: 2, want: ""},
		{name: "aag below k", aag: 1, localK: 2, want: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := nodeFailureWarning(tt.aag, tt.localK); got != tt.want {
				t.Errorf("nodeFailureWarning(%d, %d) = %q, want %q", tt.aag, tt.localK, got, tt.want)
			}
		})
	}
}
