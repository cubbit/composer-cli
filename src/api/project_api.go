package api

import (
	"net/http"

	"github.com/cubbit/composer-cli/v2/src/configuration/configuration_models"
	"github.com/cubbit/composer-cli/v2/src/request_utils"
)

type ProjectAPIInterface interface {
	Create(
		endpoints configuration_models.EndpointsV2,
		apiKey string,
		tenantID string,
		request *CreateProjectRequestBody,
	) (*ProjectIDResponseModel, error)

	ListUsers(
		endpoints configuration_models.EndpointsV2,
		apiKey string,
		tenantID string,
		projectID string,
	) (*ProjectUsersList, error)

	InviteUser(
		endpoints configuration_models.EndpointsV2,
		apiKey string,
		tenantID string,
		projectID string,
		request *InviteProjectUserRequestBody,
	) (*GenericIDResponseModel, error)

	ListPolicies(
		endpoints configuration_models.EndpointsV2,
		apiKey string,
		tenantID string,
		projectID string,
		page int,
		items int,
	) (*GenericPaginatedResponse[ProjectPolicyListItem], error)
}

type ProjectAPI struct{}

func NewProjectAPI() *ProjectAPI {
	return &ProjectAPI{}
}

func (api *ProjectAPI) Create(
	endpoints configuration_models.EndpointsV2,
	apiKey string,
	tenantID string,
	request *CreateProjectRequestBody,
) (*ProjectIDResponseModel, error) {
	url := NewURLBuilder(endpoints.CH).
		Path("v1", "tenants", tenantID, "projects").
		Build()

	var response ProjectIDResponseModel

	if err := request_utils.DoRequest(
		url,
		request_utils.WithRequestMethod(http.MethodPost),
		request_utils.WithExpectedStatusCode(http.StatusOK),
		request_utils.WithApiKey(apiKey),
		request_utils.WithRequestBodyObject(request),
		ExtractGenericModel(&response),
	); err != nil {
		return nil, err
	}

	return &response, nil
}

func (api *ProjectAPI) ListUsers(
	endpoints configuration_models.EndpointsV2,
	apiKey string,
	tenantID string,
	projectID string,
) (*ProjectUsersList, error) {
	url := NewURLBuilder(endpoints.IAM).
		Path("v1", "tenants", tenantID, "projects", projectID, "users").
		Build()

	var response ProjectUsersList

	if err := request_utils.DoRequest(
		url,
		request_utils.WithRequestMethod(http.MethodGet),
		request_utils.WithExpectedStatusCode(http.StatusOK),
		request_utils.WithApiKey(apiKey),
		ExtractGenericModel(&response),
	); err != nil {
		return nil, err
	}

	return &response, nil
}

func (api *ProjectAPI) InviteUser(
	endpoints configuration_models.EndpointsV2,
	apiKey string,
	tenantID string,
	projectID string,
	request *InviteProjectUserRequestBody,
) (*GenericIDResponseModel, error) {
	url := NewURLBuilder(endpoints.IAM).
		Path("v1", "tenants", tenantID, "projects", projectID, "invites").
		Build()

	var response GenericIDResponseModel

	if err := request_utils.DoRequest(
		url,
		request_utils.WithRequestMethod(http.MethodPost),
		request_utils.WithExpectedStatusCode(http.StatusOK),
		request_utils.WithApiKey(apiKey),
		request_utils.WithRequestBodyObject(request),
		ExtractGenericModel(&response),
	); err != nil {
		return nil, err
	}

	return &response, nil
}

func (api *ProjectAPI) ListPolicies(
	endpoints configuration_models.EndpointsV2,
	apiKey string,
	tenantID string,
	projectID string,
	page int,
	items int,
) (*GenericPaginatedResponse[ProjectPolicyListItem], error) {
	url := NewURLBuilder(endpoints.IAM).
		Path("v1", "tenants", tenantID, "projects", projectID, "policies").
		QueryParamInt("page", page).
		QueryParamInt("items", items).
		Build()

	var response GenericPaginatedResponse[ProjectPolicyListItem]

	if err := request_utils.DoRequest(
		url,
		request_utils.WithRequestMethod(http.MethodGet),
		request_utils.WithExpectedStatusCode(http.StatusOK),
		request_utils.WithApiKey(apiKey),
		ExtractGenericModel(&response),
	); err != nil {
		return nil, err
	}

	return &response, nil
}
