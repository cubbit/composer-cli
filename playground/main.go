package main

import (
	"fmt"

	api "github.com/cubbit/composer-cli/v2/src/api"
	"github.com/cubbit/composer-cli/v2/src/cmd"
	"github.com/cubbit/composer-cli/v2/src/configuration/configuration_handler"
	"github.com/cubbit/composer-cli/v2/src/configuration/configuration_models"
	service "github.com/cubbit/composer-cli/v2/src/service"
	servicegateway "github.com/cubbit/composer-cli/v2/src/service/gateway"
	serviceproject "github.com/cubbit/composer-cli/v2/src/service/project"
	servicetenant "github.com/cubbit/composer-cli/v2/src/service/tenant"
	"github.com/spf13/cobra"
)

func main() {
	// --- Mock config ---
	mockCfg := configuration_handler.NewMockConfigurationHandler()
	mockCfg.GetActiveProfileFunc = func() (configuration_models.ProfileV2, error) {
		return configuration_models.ProfileV2{
			Output:         configuration_models.OutputHuman,
			APIKey:         "test-api-key",
			OrganizationID: "test-org-id",
			Endpoints:      configuration_models.EndpointsV2{},
		}, nil
	}

	// --- Mock APIs with simulated delays ---
	gatewayAPI := &api.MockGatewayAPI{}
	swarmAPI := &api.MockSwarmAPI{}
	processAPI := &api.MockProcessAPI{}
	redundancyClassAPI := &api.MockRedundancyClassAPI{}
	locationAPI := &api.MockLocationAPI{}
	tenantAPI := &api.MockTenantAPI{}
	domainAPI := &api.MockDomainAPI{}
	projectAPI := &api.MockProjectAPI{}

	wireGatewayAPI(gatewayAPI)
	wireSwarmAPI(swarmAPI)
	wireProcessAPI(processAPI)
	wireRedundancyClassAPI(redundancyClassAPI)
	wireLocationAPI(locationAPI)
	wireTenantAPI(tenantAPI)
	wireDomainAPI(domainAPI)
	wireProjectAPI(projectAPI)
	wireGatewayListAPI(gatewayAPI)

	// --- Real services using mocked APIs ---
	gatewayService := servicegateway.NewGatewayService(mockCfg, gatewayAPI, swarmAPI, redundancyClassAPI, processAPI, locationAPI)
	swarmService := service.NewSwarmService(mockCfg, swarmAPI, locationAPI, processAPI, service.NewRedundancyClassValidator())

	connectionAPI := &api.MockConnectionAPI{}

	tenantService := servicetenant.NewTenantService(mockCfg, tenantAPI, domainAPI, gatewayAPI, processAPI, connectionAPI)
	projectService := serviceproject.NewProjectService(mockCfg, projectAPI)

	// Trivial stubs for services not under test (avoids needing MockAuthAPI etc.)
	rootCmd := cmd.NewRootCommand(
		mockCfg,
		&trivialAuthService{},
		&trivialOperatorService{},
		&trivialUserService{},
		&trivialAPIKeyService{},
		&trivialLocationService{},
		&trivialConfigService{},
		swarmService,
		&trivialDomainService{},
		tenantService,
		gatewayService,
		projectService,
		"0.0.0-playground",
	)

	if err := rootCmd.Execute(); err != nil {
		fmt.Printf("Error: %v\n", err)
	}
}

// --- Trivial service stubs for commands not under test ---

type trivialAuthService struct{}

func (s *trivialAuthService) Activate(c *cobra.Command, a []string) error { return nil }
func (s *trivialAuthService) SignUp(c *cobra.Command, a []string) error   { return nil }
func (s *trivialAuthService) Login(c *cobra.Command, a []string) error    { return nil }
func (s *trivialAuthService) Logout(c *cobra.Command, a []string) error   { return nil }

type trivialLocationService struct{}

func (s *trivialLocationService) List(c *cobra.Command, a []string) error              { return nil }
func (s *trivialLocationService) Describe(c *cobra.Command, a []string) error          { return nil }
func (s *trivialLocationService) Update(c *cobra.Command, a []string) error            { return nil }
func (s *trivialLocationService) Delete(c *cobra.Command, a []string) error            { return nil }
func (s *trivialLocationService) CreateVirtual(c *cobra.Command, a []string) error     { return nil }
func (s *trivialLocationService) CreateVirtualNode(c *cobra.Command, a []string) error { return nil }

type trivialOperatorService struct{}

func (s *trivialOperatorService) Connect(c *cobra.Command, a []string) error { return nil }

type trivialUserService struct{}

func (s *trivialUserService) ImportUsers(c *cobra.Command, a []string) error       { return nil }
func (s *trivialUserService) CreateUser(c *cobra.Command, a []string) error        { return nil }
func (s *trivialUserService) ListUsers(c *cobra.Command, a []string) error         { return nil }
func (s *trivialUserService) DescribeUser(c *cobra.Command, a []string) error      { return nil }
func (s *trivialUserService) EditUser(c *cobra.Command, a []string) error          { return nil }
func (s *trivialUserService) EnableUser(c *cobra.Command, a []string) error        { return nil }
func (s *trivialUserService) DisableUser(c *cobra.Command, a []string) error       { return nil }
func (s *trivialUserService) DeleteUser(c *cobra.Command, a []string) error        { return nil }
func (s *trivialUserService) ResetUserPassword(c *cobra.Command, a []string) error { return nil }
func (s *trivialUserService) EnableUserTFA(c *cobra.Command, a []string) error     { return nil }
func (s *trivialUserService) DisableUserTFA(c *cobra.Command, a []string) error    { return nil }

type trivialAPIKeyService struct{}

func (s *trivialAPIKeyService) CreateAPIKey(c *cobra.Command, a []string) error   { return nil }
func (s *trivialAPIKeyService) ListAPIKeys(c *cobra.Command, a []string) error    { return nil }
func (s *trivialAPIKeyService) DescribeAPIKey(c *cobra.Command, a []string) error { return nil }
func (s *trivialAPIKeyService) EditAPIKey(c *cobra.Command, a []string) error     { return nil }
func (s *trivialAPIKeyService) RevokeAPIKey(c *cobra.Command, a []string) error   { return nil }

type trivialDomainService struct{}

func (s *trivialDomainService) Create(c *cobra.Command, a []string) error   { return nil }
func (s *trivialDomainService) Describe(c *cobra.Command, a []string) error { return nil }
func (s *trivialDomainService) List(c *cobra.Command, a []string) error     { return nil }
func (s *trivialDomainService) Delete(c *cobra.Command, a []string) error   { return nil }
func (s *trivialDomainService) Verify(c *cobra.Command, a []string) error   { return nil }

type trivialConfigService struct{}

func (s *trivialConfigService) InitConfiguration(c *cobra.Command, a []string) error { return nil }
func (s *trivialConfigService) View(c *cobra.Command, a []string) error              { return nil }
func (s *trivialConfigService) Edit(c *cobra.Command, a []string) error              { return nil }
func (s *trivialConfigService) Profiles(c *cobra.Command, a []string) error          { return nil }
func (s *trivialConfigService) SwitchProfile(c *cobra.Command, a []string) error     { return nil }
func (s *trivialConfigService) Validate(c *cobra.Command, a []string) error          { return nil }

// Wire function variables — defined in gateway.go to keep simulation logic together
var (
	wireGatewayAPI         func(*api.MockGatewayAPI)
	wireSwarmAPI           func(*api.MockSwarmAPI)
	wireProcessAPI         func(*api.MockProcessAPI)
	wireRedundancyClassAPI func(*api.MockRedundancyClassAPI)
	wireLocationAPI        func(*api.MockLocationAPI)
	wireTenantAPI          func(*api.MockTenantAPI)
	wireDomainAPI          func(*api.MockDomainAPI)
	wireProjectAPI         func(*api.MockProjectAPI)
	wireGatewayListAPI     func(*api.MockGatewayAPI)
)
