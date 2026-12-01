package cmd_location

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/cubbit/composer-cli/v2/src/api"
	"github.com/cubbit/composer-cli/v2/src/configuration/configuration_handler"
	"github.com/cubbit/composer-cli/v2/src/configuration/configuration_models"
	"github.com/cubbit/composer-cli/v2/src/service"
)

func setupDescribeMockConfig() *configuration_handler.MockConfigurationHandler {
	mockConfig := configuration_handler.NewMockConfigurationHandler()
	mockConfig.GetActiveProfileFunc = func() (configuration_models.ProfileV2, error) {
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
	return mockConfig
}

// mockDescribeAPI returns a MockLocationAPI whose aggregated list and single-location GET both
// expose the given clusters, so the describe tests exercise the migrated single-endpoint path.
func mockDescribeAPI(clusters ...api.InfraAggregateCluster) *api.MockLocationAPI {
	return &api.MockLocationAPI{
		ListAggregatedFunc: func(_ configuration_models.EndpointsV2, _, _ string, _ ...api.LocationListOption) ([]api.InfraAggregateCluster, error) {
			return clusters, nil
		},
		GetAggregatedFunc: func(_ configuration_models.EndpointsV2, _, _, clusterID string) (*api.InfraAggregateCluster, error) {
			for i := range clusters {
				if clusters[i].ClusterID == clusterID {
					return &clusters[i], nil
				}
			}
			return nil, &api.InfraClusterNotFoundError{ClusterID: clusterID}
		},
	}
}

func TestLocationSubCmd_Describe_Integration_WithClusterName_Found(t *testing.T) {
	baseTime, err := time.Parse("2006-01-02 15:04:05", "2024-01-15 10:30:00")
	if err != nil {
		t.Fatal(err)
	}

	clusters := []api.InfraAggregateCluster{
		{
			ClusterID: "550e8400-e29b-41d4-a716-446655440000",
			Name:      "test-cluster",
			Type:      api.ClusterTypePhysical,
			Details: api.InfraAggregateClusterDetail{
				LastUpdate:   baseTime,
				NextUpdate:   baseTime.Add(time.Hour),
				IsUpdateOk:   true,
				Nodes:        []api.InfraAggregateNodeDetail{},
				VirtualNodes: []api.InfraAggregateVirtualNodeDetail{},
			},
		},
	}
	mockAPI := mockDescribeAPI(clusters...)

	mockConfig := setupDescribeMockConfig()

	locationService := service.NewLocationService(mockConfig, mockAPI, nil, nil)

	locationCmd := NewLocationCmd(&locationService)
	locationCmd.PersistentFlags().Bool("quiet", false, "quiet mode")

	commandOutput := new(bytes.Buffer)
	locationCmd.SetOut(commandOutput)
	locationCmd.SetErr(commandOutput)
	locationCmd.SetArgs([]string{
		"describe",
		"--cluster-name", "test-cluster",
	})
	err = locationCmd.Execute()
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	expectedResult := strings.TrimSpace(`
Cluster Information
─────────────────────────────────────────────────
╭──────────────────────────────────────┬──────────────┬──────────┬────────────────┬───────────────┬─────────────────────╮
│ Cluster ID                           │ Name         │ Type     │ Physical Nodes │ Virtual Nodes │ Last Update         │
├──────────────────────────────────────┼──────────────┼──────────┼────────────────┼───────────────┼─────────────────────┤
│ 550e8400-e29b-41d4-a716-446655440000 │ test-cluster │ physical │ 0              │ 0             │ 2024-01-15 10:30:00 │
╰──────────────────────────────────────┴──────────────┴──────────┴────────────────┴───────────────┴─────────────────────╯

Metadata
─────────────────────────────────────────────────
Description: none
Position: none
Contact name: none
Contact id: none
`)

	actualResult := strings.TrimSpace(commandOutput.String())
	if actualResult != expectedResult {
		t.Error("Expected cluster details output does not match actual output expected:\n" + expectedResult + "\nactual:\n" + actualResult)
	}
}

func TestLocationSubCmd_Describe_Integration_WithClusterID_Found(t *testing.T) {
	baseTime, err := time.Parse("2006-01-02 15:04:05", "2024-01-15 10:30:00")
	if err != nil {
		t.Fatal(err)
	}

	clusters := []api.InfraAggregateCluster{
		{
			ClusterID: "550e8400-e29b-41d4-a716-446655440001",
			Name:      "another-cluster",
			Type:      api.ClusterTypeVirtual,
			Details: api.InfraAggregateClusterDetail{
				LastUpdate:   baseTime,
				NextUpdate:   baseTime.Add(time.Hour),
				IsUpdateOk:   true,
				Nodes:        []api.InfraAggregateNodeDetail{},
				VirtualNodes: []api.InfraAggregateVirtualNodeDetail{},
			},
		},
	}
	mockAPI := mockDescribeAPI(clusters...)

	mockConfig := setupDescribeMockConfig()

	locationService := service.NewLocationService(mockConfig, mockAPI, nil, nil)

	locationCmd := NewLocationCmd(&locationService)
	locationCmd.PersistentFlags().Bool("quiet", false, "quiet mode")

	commandOutput := new(bytes.Buffer)
	locationCmd.SetOut(commandOutput)
	locationCmd.SetErr(commandOutput)
	locationCmd.SetArgs([]string{
		"describe",
		"--cluster-id", "550e8400-e29b-41d4-a716-446655440001",
	})
	err = locationCmd.Execute()
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	expectedResult := strings.TrimSpace(`
Cluster Information
─────────────────────────────────────────────────
╭──────────────────────────────────────┬─────────────────┬─────────┬────────────────┬───────────────┬─────────────────────╮
│ Cluster ID                           │ Name            │ Type    │ Physical Nodes │ Virtual Nodes │ Last Update         │
├──────────────────────────────────────┼─────────────────┼─────────┼────────────────┼───────────────┼─────────────────────┤
│ 550e8400-e29b-41d4-a716-446655440001 │ another-cluster │ virtual │ 0              │ 0             │ 2024-01-15 10:30:00 │
╰──────────────────────────────────────┴─────────────────┴─────────┴────────────────┴───────────────┴─────────────────────╯

Metadata
─────────────────────────────────────────────────
Description: none
Position: none
Contact name: none
Contact id: none
`)

	actualResult := strings.TrimSpace(commandOutput.String())
	if actualResult != expectedResult {
		t.Error("Expected cluster details output does not match actual output expected:\n" + expectedResult + "\nactual:\n" + actualResult)
	}
}

func TestLocationSubCmd_Describe_Integration_WithClusterName_FullOutput(t *testing.T) {
	baseTime, err := time.Parse("2006-01-02 15:04:05", "2024-01-15 10:30:00")
	if err != nil {
		t.Fatal(err)
	}

	osImage := "Ubuntu 22.04 LTS"
	externalIP := "203.0.113.10"
	internalIP := "10.0.0.10"

	clusters := []api.InfraAggregateCluster{
		{
			ClusterID:          "550e8400-e29b-41d4-a716-446655440000",
			Name:               "test-cluster",
			Type:               api.ClusterTypePhysical,
			ContactIAMUserID:   stringPointer("695ed3dd-e77d-42b9-88ed-70bd3a1704ee"),
			ContactIAMUserName: stringPointer("Mario Rossi"),
			Details: api.InfraAggregateClusterDetail{
				LastUpdate: baseTime,
				NextUpdate: baseTime.Add(time.Hour),
				IsUpdateOk: true,
				Nodes: []api.InfraAggregateNodeDetail{
					{
						NodeID:   "6ba7b810-9dad-11d1-80b4-00c04fd430c8",
						NodeName: "node-1-host",
						Status: api.InfraAggregateStatus{
							Code:    string(api.StatusCodeOk),
							Details: "All systems operational",
						},
						OSName:     &osImage,
						CPU:        &api.InfraNodeCPUInfo{Cores: 16},
						RAM:        &api.InfraNodeRAMInfo{Available: 64.0},
						ExternalIP: &externalIP,
						InternalIP: &internalIP,
						Disks: []api.InfraAggregateDiskDetail{
							{
								DiskUUID:              "8e7d7a2e-3c5e-4f9a-9b8c-1d2e3f4a5b6c",
								Path:                  "/dev/sda",
								Used:                  true,
								PVRef:                 "f47ac10b-58cc-4372-a567-0e02b2c3d479",
								TotalStorageSizeBytes: 1099511627776,
								UsedStorageBytes:      549755813888,
								Status: api.InfraAggregateStatus{
									Code: string(api.StatusCodeOk),
								},
							},
						},
					},
				},
				VirtualNodes: []api.InfraAggregateVirtualNodeDetail{
					{
						NodeID:   "4b6e8c2f-9a1d-4f3e-8b5c-7d4a6e5b3c2f",
						NodeName: "vnode-1-host",
						Status: api.InfraAggregateStatus{
							Code:    string(api.StatusCodeOk),
							Details: "S3 service running",
						},
						StorageType: api.VirtualStorageTypeS3,
						StorageConfiguration: map[string]any{
							"endpoint":      "https://s3.example.com",
							"bucket_name":   "cubbit-virtual",
							"region":        "us-east-1",
							"access_key_id": "AKIAIOSFODNN7EXAMPLE",
						},
					},
				},
			},
		},
	}
	mockAPI := mockDescribeAPI(clusters...)

	mockConfig := setupDescribeMockConfig()

	locationService := service.NewLocationService(mockConfig, mockAPI, nil, nil)

	locationCmd := NewLocationCmd(&locationService)
	locationCmd.PersistentFlags().Bool("quiet", false, "quiet mode")

	commandOutput := new(bytes.Buffer)
	locationCmd.SetOut(commandOutput)
	locationCmd.SetErr(commandOutput)
	locationCmd.SetArgs([]string{
		"describe",
		"--cluster-name", "test-cluster",
	})
	err = locationCmd.Execute()
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	expectedResult := strings.TrimSpace(`
Cluster Information
─────────────────────────────────────────────────
╭──────────────────────────────────────┬──────────────┬──────────┬────────────────┬───────────────┬─────────────────────╮
│ Cluster ID                           │ Name         │ Type     │ Physical Nodes │ Virtual Nodes │ Last Update         │
├──────────────────────────────────────┼──────────────┼──────────┼────────────────┼───────────────┼─────────────────────┤
│ 550e8400-e29b-41d4-a716-446655440000 │ test-cluster │ physical │ 1              │ 1             │ 2024-01-15 10:30:00 │
╰──────────────────────────────────────┴──────────────┴──────────┴────────────────┴───────────────┴─────────────────────╯

Metadata
─────────────────────────────────────────────────
Description: none
Position: none
Contact name: Mario Rossi
Contact id: 695ed3dd-e77d-42b9-88ed-70bd3a1704ee

Physical Nodes
─────────────────────────────────────────────────
node-1-host (6ba7b810-9dad-11d1-80b4-00c04fd430c8)
├── Status: status_ok - All systems operational
├── Hardware
│   ├── OS: Ubuntu 22.04 LTS
│   ├── CPU Cores: 16
│   └── RAM: 64.00 GB
├── Network
│   ├── External IP: 203.0.113.10
│   └── Internal IP: 10.0.0.10
└── Disks
    └── Disk: 8e7d7a2e-3c5e-4f9a-9b8c-1d2e3f4a5b6c
        ├── Path: /dev/sda
        ├── Status: status_ok
        ├── Total: 1.0 TB
        ├── Used: 512.0 GB
        └── PV Reference: f47ac10b-58cc-4372-a567-0e02b2c3d479

Virtual Nodes
─────────────────────────────────────────────────
vnode-1-host (4b6e8c2f-9a1d-4f3e-8b5c-7d4a6e5b3c2f)
├── Status: status_ok - S3 service running
└── Storage: s3
    ├── access_key_id: AKIAIOSFODNN7EXAMPLE
    ├── bucket_name: cubbit-virtual
    ├── endpoint: https://s3.example.com
    └── region: us-east-1
`)

	actualResult := strings.TrimSpace(commandOutput.String())
	if actualResult != expectedResult {
		t.Error("Expected cluster details output does not match actual output expected:\n" + expectedResult + "\nactual:\n" + actualResult)
	}
}

func TestLocationSubCmd_Describe_Integration_FilterByClusterName_WithMultipleClusters(t *testing.T) {
	baseTime, err := time.Parse("2006-01-02 15:04:05", "2024-01-15 10:30:00")
	if err != nil {
		t.Fatal(err)
	}

	clusters := []api.InfraAggregateCluster{
		{
			ClusterID: "550e8400-e29b-41d4-a716-446655440000",
			Name:      "production-cluster",
			Type:      api.ClusterTypePhysical,
			Details: api.InfraAggregateClusterDetail{
				LastUpdate:   baseTime,
				NextUpdate:   baseTime.Add(time.Hour),
				IsUpdateOk:   true,
				Nodes:        []api.InfraAggregateNodeDetail{},
				VirtualNodes: []api.InfraAggregateVirtualNodeDetail{},
			},
		},
		{
			ClusterID: "550e8400-e29b-41d4-a716-446655440001",
			Name:      "staging-cluster",
			Type:      api.ClusterTypePhysical,
			Details: api.InfraAggregateClusterDetail{
				LastUpdate:   baseTime,
				NextUpdate:   baseTime.Add(time.Hour),
				IsUpdateOk:   true,
				Nodes:        []api.InfraAggregateNodeDetail{},
				VirtualNodes: []api.InfraAggregateVirtualNodeDetail{},
			},
		},
		{
			ClusterID: "550e8400-e29b-41d4-a716-446655440002",
			Name:      "development-cluster",
			Type:      api.ClusterTypeVirtual,
			Details: api.InfraAggregateClusterDetail{
				LastUpdate:   baseTime,
				NextUpdate:   baseTime.Add(time.Hour),
				IsUpdateOk:   true,
				Nodes:        []api.InfraAggregateNodeDetail{},
				VirtualNodes: []api.InfraAggregateVirtualNodeDetail{},
			},
		},
	}
	mockAPI := mockDescribeAPI(clusters...)

	mockConfig := setupDescribeMockConfig()

	locationService := service.NewLocationService(mockConfig, mockAPI, nil, nil)

	locationCmd := NewLocationCmd(&locationService)
	locationCmd.PersistentFlags().Bool("quiet", false, "quiet mode")

	commandOutput := new(bytes.Buffer)
	locationCmd.SetOut(commandOutput)
	locationCmd.SetErr(commandOutput)
	locationCmd.SetArgs([]string{
		"describe",
		"--cluster-name", "staging-cluster",
	})
	err = locationCmd.Execute()
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	expectedResult := strings.TrimSpace(`
Cluster Information
─────────────────────────────────────────────────
╭──────────────────────────────────────┬─────────────────┬──────────┬────────────────┬───────────────┬─────────────────────╮
│ Cluster ID                           │ Name            │ Type     │ Physical Nodes │ Virtual Nodes │ Last Update         │
├──────────────────────────────────────┼─────────────────┼──────────┼────────────────┼───────────────┼─────────────────────┤
│ 550e8400-e29b-41d4-a716-446655440001 │ staging-cluster │ physical │ 0              │ 0             │ 2024-01-15 10:30:00 │
╰──────────────────────────────────────┴─────────────────┴──────────┴────────────────┴───────────────┴─────────────────────╯

Metadata
─────────────────────────────────────────────────
Description: none
Position: none
Contact name: none
Contact id: none
`)

	actualResult := strings.TrimSpace(commandOutput.String())
	if actualResult != expectedResult {
		t.Error("Expected cluster details output does not match actual output expected:\n" + expectedResult + "\nactual:\n" + actualResult)
	}
}

func TestLocationSubCmd_Describe_Integration_FilterByClusterID_WithMultipleClusters(t *testing.T) {
	baseTime, err := time.Parse("2006-01-02 15:04:05", "2024-01-15 10:30:00")
	if err != nil {
		t.Fatal(err)
	}

	clusters := []api.InfraAggregateCluster{
		{
			ClusterID: "550e8400-e29b-41d4-a716-446655440000",
			Name:      "production-cluster",
			Type:      api.ClusterTypePhysical,
			Details: api.InfraAggregateClusterDetail{
				LastUpdate:   baseTime,
				NextUpdate:   baseTime.Add(time.Hour),
				IsUpdateOk:   true,
				Nodes:        []api.InfraAggregateNodeDetail{},
				VirtualNodes: []api.InfraAggregateVirtualNodeDetail{},
			},
		},
		{
			ClusterID: "550e8400-e29b-41d4-a716-446655440001",
			Name:      "staging-cluster",
			Type:      api.ClusterTypePhysical,
			Details: api.InfraAggregateClusterDetail{
				LastUpdate:   baseTime,
				NextUpdate:   baseTime.Add(time.Hour),
				IsUpdateOk:   true,
				Nodes:        []api.InfraAggregateNodeDetail{},
				VirtualNodes: []api.InfraAggregateVirtualNodeDetail{},
			},
		},
		{
			ClusterID: "550e8400-e29b-41d4-a716-446655440002",
			Name:      "development-cluster",
			Type:      api.ClusterTypeVirtual,
			Details: api.InfraAggregateClusterDetail{
				LastUpdate:   baseTime,
				NextUpdate:   baseTime.Add(time.Hour),
				IsUpdateOk:   true,
				Nodes:        []api.InfraAggregateNodeDetail{},
				VirtualNodes: []api.InfraAggregateVirtualNodeDetail{},
			},
		},
	}
	mockAPI := mockDescribeAPI(clusters...)

	mockConfig := setupDescribeMockConfig()

	locationService := service.NewLocationService(mockConfig, mockAPI, nil, nil)

	locationCmd := NewLocationCmd(&locationService)
	locationCmd.PersistentFlags().Bool("quiet", false, "quiet mode")

	commandOutput := new(bytes.Buffer)
	locationCmd.SetOut(commandOutput)
	locationCmd.SetErr(commandOutput)
	locationCmd.SetArgs([]string{
		"describe",
		"--cluster-id", "550e8400-e29b-41d4-a716-446655440002",
	})
	err = locationCmd.Execute()
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	expectedResult := strings.TrimSpace(`
Cluster Information
─────────────────────────────────────────────────
╭──────────────────────────────────────┬─────────────────────┬─────────┬────────────────┬───────────────┬─────────────────────╮
│ Cluster ID                           │ Name                │ Type    │ Physical Nodes │ Virtual Nodes │ Last Update         │
├──────────────────────────────────────┼─────────────────────┼─────────┼────────────────┼───────────────┼─────────────────────┤
│ 550e8400-e29b-41d4-a716-446655440002 │ development-cluster │ virtual │ 0              │ 0             │ 2024-01-15 10:30:00 │
╰──────────────────────────────────────┴─────────────────────┴─────────┴────────────────┴───────────────┴─────────────────────╯

Metadata
─────────────────────────────────────────────────
Description: none
Position: none
Contact name: none
Contact id: none
`)

	actualResult := strings.TrimSpace(commandOutput.String())
	if actualResult != expectedResult {
		t.Error("Expected cluster details output does not match actual output expected:\n" + expectedResult + "\nactual:\n" + actualResult)
	}
}

func TestLocationSubCmd_Describe_Integration_WithClusterName_NotFound(t *testing.T) {
	clusters := []api.InfraAggregateCluster{}
	mockAPI := mockDescribeAPI(clusters...)

	mockConfig := setupDescribeMockConfig()

	locationService := service.NewLocationService(mockConfig, mockAPI, nil, nil)

	locationCmd := NewLocationCmd(&locationService)
	locationCmd.PersistentFlags().Bool("quiet", false, "quiet mode")

	commandOutput := new(bytes.Buffer)
	locationCmd.SetOut(commandOutput)
	locationCmd.SetErr(commandOutput)
	locationCmd.SetArgs([]string{
		"describe",
		"--cluster-name", "non-existent-cluster",
	})
	err := locationCmd.Execute()
	if err != nil {
		t.Fatalf("Expected no error from Execute (Run doesn't return errors), got %v", err)
	}

	output := commandOutput.String()
	expectedError := "cluster with name 'non-existent-cluster' not found"
	if !strings.Contains(output, expectedError) {
		t.Errorf("Expected output to contain error message %q, got %q", expectedError, output)
	}
}

func TestLocationSubCmd_Describe_Integration_WithClusterID_NotFound(t *testing.T) {
	clusters := []api.InfraAggregateCluster{}
	mockAPI := mockDescribeAPI(clusters...)

	mockConfig := setupDescribeMockConfig()

	locationService := service.NewLocationService(mockConfig, mockAPI, nil, nil)

	locationCmd := NewLocationCmd(&locationService)
	locationCmd.PersistentFlags().Bool("quiet", false, "quiet mode")

	commandOutput := new(bytes.Buffer)
	locationCmd.SetOut(commandOutput)
	locationCmd.SetErr(commandOutput)
	locationCmd.SetArgs([]string{
		"describe",
		"--cluster-id", "00000000-0000-0000-0000-000000000000",
	})
	err := locationCmd.Execute()
	if err != nil {
		t.Fatalf("Expected no error from Execute (Run doesn't return errors), got %v", err)
	}

	output := commandOutput.String()
	expectedError := "cluster with ID '00000000-0000-0000-0000-000000000000' not found"
	if !strings.Contains(output, expectedError) {
		t.Errorf("Expected output to contain error message %q, got %q", expectedError, output)
	}
}

func TestLocationSubCmd_Describe_API_ReturnsError(t *testing.T) {
	mockAPI := &api.MockLocationAPI{
		ListAggregatedFunc: func(endpoints configuration_models.EndpointsV2, apiKey string, organizationID string, opts ...api.LocationListOption) ([]api.InfraAggregateCluster, error) {
			return nil, fmt.Errorf("failed to connect to API")
		},
	}

	mockConfig := setupDescribeMockConfig()

	locationService := service.NewLocationService(mockConfig, mockAPI, nil, nil)

	locationCmd := NewLocationCmd(&locationService)
	locationCmd.PersistentFlags().Bool("quiet", false, "quiet mode")

	commandOutput := new(bytes.Buffer)
	locationCmd.SetOut(commandOutput)
	locationCmd.SetErr(commandOutput)
	locationCmd.SetArgs([]string{
		"describe",
		"--cluster-name", "test-cluster",
	})
	err := locationCmd.Execute()
	if err != nil {
		t.Fatalf("Expected no error from Execute (Run doesn't return errors), got %v", err)
	}

	output := commandOutput.String()
	expectedError := "failed to list aggregated locations"
	if !strings.Contains(output, expectedError) {
		t.Errorf("Expected output to contain error message %q, got %q", expectedError, output)
	}
}
