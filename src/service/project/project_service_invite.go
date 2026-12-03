package project

import (
	"fmt"
	"strings"

	"github.com/cubbit/composer-cli/v2/constants"
	api "github.com/cubbit/composer-cli/v2/src/api"
	"github.com/cubbit/composer-cli/v2/utils/printer"
	"github.com/spf13/cobra"
)

const (
	authSourceCubbit = "cubbit"
	authSourceOIDC   = "oidc"
	authSourceSAML   = "saml"
)

func (s ProjectService) InviteUser(cmd *cobra.Command, args []string) error {
	endpoints, err := s.configuration.GetEndpoints()
	if err != nil {
		return fmt.Errorf("%s: %w", constants.ErrorLoadingConfig, err)
	}

	apiKey, err := s.configuration.GetAPIKey()
	if err != nil {
		return fmt.Errorf("%s: %w", constants.ErrorLoadingConfig, err)
	}

	tenantID, err := cmd.Flags().GetString("tenant-id")
	if err != nil {
		return fmt.Errorf("%s tenant-id: %w", constants.ErrorRetrievingField, err)
	}

	if strings.TrimSpace(tenantID) == "" {
		return fmt.Errorf("%s: tenant-id", constants.ErrorEmptyRequiredField)
	}

	projectID, err := cmd.Flags().GetString("project")
	if err != nil {
		return fmt.Errorf("%s project: %w", constants.ErrorRetrievingField, err)
	}

	if strings.TrimSpace(projectID) == "" {
		return fmt.Errorf("%s: project", constants.ErrorEmptyRequiredField)
	}

	email, err := cmd.Flags().GetString("email")
	if err != nil {
		return fmt.Errorf("%s email: %w", constants.ErrorRetrievingField, err)
	}

	if strings.TrimSpace(email) == "" {
		return fmt.Errorf("%s: email", constants.ErrorEmptyRequiredField)
	}

	username, err := cmd.Flags().GetString("username")
	if err != nil {
		return fmt.Errorf("%s username: %w", constants.ErrorRetrievingField, err)
	}

	if strings.TrimSpace(username) == "" {
		return fmt.Errorf("%s: username", constants.ErrorEmptyRequiredField)
	}

	sourceFlag, err := cmd.Flags().GetString("source")
	if err != nil {
		return fmt.Errorf("%s source: %w", constants.ErrorRetrievingField, err)
	}

	source, err := parseAuthSource(sourceFlag)
	if err != nil {
		return err
	}

	policyIDs, err := cmd.Flags().GetStringArray("policy-id")
	if err != nil {
		return fmt.Errorf("%s policy-id: %w", constants.ErrorRetrievingField, err)
	}

	// Cobra's required check verifies flag presence only: reject an invocation without
	// at least one non-blank policy id, or the server would provision a role-less user.
	if len(policyIDs) == 0 {
		return fmt.Errorf("%s: policy-id", constants.ErrorEmptyRequiredField)
	}

	for _, policyID := range policyIDs {
		if strings.TrimSpace(policyID) == "" {
			return fmt.Errorf("%s: policy-id", constants.ErrorEmptyRequiredField)
		}
	}

	useInvitation, err := cmd.Flags().GetBool("use-invitation")
	if err != nil {
		return fmt.Errorf("%s use-invitation: %w", constants.ErrorRetrievingField, err)
	}

	providerFlag, err := cmd.Flags().GetString("sso-provider")
	if err != nil {
		return fmt.Errorf("%s sso-provider: %w", constants.ErrorRetrievingField, err)
	}

	request := &api.InviteProjectUserRequestBody{
		Email:         email,
		Username:      username,
		PolicyIDs:     policyIDs,
		UseInvitation: useInvitation,
		Type:          source,
	}

	provider := strings.TrimSpace(providerFlag)

	switch source {
	case authSourceCubbit:
		if provider != "" {
			return fmt.Errorf("--sso-provider can only be used with --source oidc or saml")
		}
	case authSourceOIDC, authSourceSAML:
		if provider == "" {
			return fmt.Errorf("--sso-provider is required when --source is oidc or saml")
		}

		request.SSOProviderName = &provider
	}

	response, err := s.projectAPI.InviteUser(endpoints, apiKey, tenantID, projectID, request)
	if err != nil {
		return fmt.Errorf("%s: %w", constants.ErrorInvitingProjectUser, err)
	}

	return printer.ComposeStructured(cmd, s.configuration, response,
		func() error {
			_, err := fmt.Fprintf(cmd.OutOrStdout(), "User invited: %s\n", response.ID)
			return err
		})
}

func parseAuthSource(value string) (string, error) {
	source := strings.ToLower(strings.TrimSpace(value))

	switch source {
	case "":
		// The flag already defaults to "cubbit": an explicit empty value is a mistake,
		// not the default, so it is rejected like any other invalid source.
		return "", fmt.Errorf("invalid --source %q: allowed values are cubbit, oidc and saml", value)
	case authSourceCubbit, authSourceOIDC, authSourceSAML:
		return source, nil
	case "sso":
		return "", fmt.Errorf("invalid --source %q: SSO must be specified as oidc or saml", value)
	default:
		return "", fmt.Errorf("invalid --source %q: allowed values are cubbit, oidc and saml", value)
	}
}
