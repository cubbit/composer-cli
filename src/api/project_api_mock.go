package api

import "github.com/cubbit/composer-cli/v2/src/configuration/configuration_models"

type MockProjectAPI struct {
	CreateFunc func(
		endpoints configuration_models.EndpointsV2,
		apiKey string,
		tenantID string,
		request *CreateProjectRequestBody,
	) (*ProjectIDResponseModel, error)

	ListUsersFunc func(
		endpoints configuration_models.EndpointsV2,
		apiKey string,
		tenantID string,
		projectID string,
	) (*ProjectUsersList, error)

	InviteUserFunc func(
		endpoints configuration_models.EndpointsV2,
		apiKey string,
		tenantID string,
		projectID string,
		request *InviteProjectUserRequestBody,
	) (*GenericIDResponseModel, error)

	ListPoliciesFunc func(
		endpoints configuration_models.EndpointsV2,
		apiKey string,
		tenantID string,
		projectID string,
		page int,
		items int,
	) (*GenericPaginatedResponse[ProjectPolicyListItem], error)
}

func (m *MockProjectAPI) Create(
	endpoints configuration_models.EndpointsV2,
	apiKey string,
	tenantID string,
	request *CreateProjectRequestBody,
) (*ProjectIDResponseModel, error) {
	if m.CreateFunc != nil {
		return m.CreateFunc(endpoints, apiKey, tenantID, request)
	}

	return &ProjectIDResponseModel{}, nil
}

func (m *MockProjectAPI) ListUsers(
	endpoints configuration_models.EndpointsV2,
	apiKey string,
	tenantID string,
	projectID string,
) (*ProjectUsersList, error) {
	if m.ListUsersFunc != nil {
		return m.ListUsersFunc(endpoints, apiKey, tenantID, projectID)
	}

	return &ProjectUsersList{}, nil
}

var _ ProjectAPIInterface = (*MockProjectAPI)(nil)

func (m *MockProjectAPI) InviteUser(
	endpoints configuration_models.EndpointsV2,
	apiKey string,
	tenantID string,
	projectID string,
	request *InviteProjectUserRequestBody,
) (*GenericIDResponseModel, error) {
	if m.InviteUserFunc != nil {
		return m.InviteUserFunc(endpoints, apiKey, tenantID, projectID, request)
	}

	return &GenericIDResponseModel{}, nil
}

func (m *MockProjectAPI) ListPolicies(
	endpoints configuration_models.EndpointsV2,
	apiKey string,
	tenantID string,
	projectID string,
	page int,
	items int,
) (*GenericPaginatedResponse[ProjectPolicyListItem], error) {
	if m.ListPoliciesFunc != nil {
		return m.ListPoliciesFunc(endpoints, apiKey, tenantID, projectID, page, items)
	}

	return &GenericPaginatedResponse[ProjectPolicyListItem]{}, nil
}
