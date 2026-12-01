package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/cubbit/composer-cli/v2/src/configuration/configuration_models"
	"github.com/cubbit/composer-cli/v2/src/request_utils"
)

type DomainAPIInterface interface {
	Create(
		endpoints configuration_models.EndpointsV2,
		apiKey string,
		organizationID string,
		request *CreateDomainRequestBody,
	) (*DomainDTO, error)
	Get(
		endpoints configuration_models.EndpointsV2,
		apiKey string,
		organizationID string,
		domainID string,
	) (*DomainDTO, error)
	List(
		endpoints configuration_models.EndpointsV2,
		apiKey string,
		organizationID string,
		page int,
		itemPerPage int,
	) (*GenericPaginatedResponse[DomainDTO], error)
	Delete(
		endpoints configuration_models.EndpointsV2,
		apiKey string,
		organizationID string,
		domainID string,
	) error
	DeleteDryRun(
		endpoints configuration_models.EndpointsV2,
		apiKey string,
		organizationID string,
		domainID string,
	) (*DomainDeletionCheck, error)
	Verify(
		endpoints configuration_models.EndpointsV2,
		apiKey string,
		organizationID string,
		domainID string,
	) (*DomainVerifyResult, error)
}

type DomainAPI struct{}

func NewDomainAPI() *DomainAPI {
	return &DomainAPI{}
}

func (api *DomainAPI) Create(
	endpoints configuration_models.EndpointsV2,
	apiKey string,
	organizationID string,
	request *CreateDomainRequestBody,
) (*DomainDTO, error) {
	url := NewURLBuilder(endpoints.CH).
		Path("v1", "organizations", organizationID, "domains").
		Build()

	var response DomainDTO

	if err := request_utils.DoRequest(
		url,
		request_utils.WithRequestMethod(http.MethodPost),
		request_utils.WithExpectedStatusCode(http.StatusCreated),
		request_utils.WithApiKey(apiKey),
		request_utils.WithRequestBodyObject(request),
		ExtractGenericModel(&response),
	); err != nil {
		return nil, err
	}

	return &response, nil
}

func (api *DomainAPI) Get(
	endpoints configuration_models.EndpointsV2,
	apiKey string,
	organizationID string,
	domainID string,
) (*DomainDTO, error) {
	url := NewURLBuilder(endpoints.CH).
		Path("v1", "organizations", organizationID, "domains", domainID).
		Build()

	var response DomainDTO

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

func (api *DomainAPI) List(
	endpoints configuration_models.EndpointsV2,
	apiKey string,
	organizationID string,
	page int,
	itemPerPage int,
) (*GenericPaginatedResponse[DomainDTO], error) {
	url := NewURLBuilder(endpoints.CH).
		Path("v1", "organizations", organizationID, "domains").
		QueryParamInt("page", page).
		QueryParamInt("items", itemPerPage).
		Build()

	var response GenericPaginatedResponse[DomainDTO]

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

func (api *DomainAPI) Delete(
	endpoints configuration_models.EndpointsV2,
	apiKey string,
	organizationID string,
	domainID string,
) error {
	url := NewURLBuilder(endpoints.CH).
		Path("v1", "organizations", organizationID, "domains", domainID).
		Build()

	_, err := deleteDomain(url, apiKey, domainID)

	return err
}

// DeleteDryRun evaluates a domain deletion without performing it. A deletable domain returns a
// DomainDeletionCheck with CanDelete set; a blocked domain returns the same typed
// *DomainDeletionConflictError as the real deletion.
func (api *DomainAPI) DeleteDryRun(
	endpoints configuration_models.EndpointsV2,
	apiKey string,
	organizationID string,
	domainID string,
) (*DomainDeletionCheck, error) {
	url := NewURLBuilder(endpoints.CH).
		Path("v1", "organizations", organizationID, "domains", domainID).
		QueryParam("dry_run", "true").
		Build()

	return deleteDomain(url, apiKey, domainID)
}

// deleteDomain performs the DELETE request against the given URL and maps the response:
// 204 the domain was deleted (or can be deleted on a dry run), 409 with reason
// "domain_in_use" the deletion is blocked by tenant connections, 404 unknown domain.
func deleteDomain(url string, apiKey string, domainID string) (*DomainDeletionCheck, error) {
	status, body, err := doRawRequest(url, http.MethodDelete, apiKey, nil)
	if err != nil {
		return nil, err
	}

	switch status {
	case http.StatusNoContent:
		return &DomainDeletionCheck{CanDelete: true}, nil
	case http.StatusConflict:
		return nil, parseDomainDeletionConflict(body)
	case http.StatusNotFound:
		return nil, &DomainNotFoundError{DomainID: domainID}
	default:
		return nil, unexpectedDomainStatusError(status, body)
	}
}

// unexpectedDomainStatusError maps any other status to the Composer Hub error payload,
// preserving every detail the generic request path reported (actions required, reason,
// param, params, issue found). An unparseable or empty payload keeps the raw-text
// fallback of unexpectedStatusError.
func unexpectedDomainStatusError(status int, body []byte) error {
	var apiErr request_utils.Error
	if err := json.Unmarshal(body, &apiErr); err == nil {
		if lines := request_utils.FormatErrorDetails(apiErr); len(lines) > 0 {
			return fmt.Errorf("unexpected status %d: %s", status, strings.Join(lines, "\n"))
		}
	}

	return unexpectedStatusError(status, body)
}

// domainDeletionEnvelope is the Composer Hub V2 error envelope carrying the domain
// deletion conflict payload in data.
type domainDeletionEnvelope struct {
	Message string                         `json:"message"`
	Data    domainDeletionConflictBodyData `json:"data"`
}

type domainDeletionConflictBodyData struct {
	Reason      string                  `json:"reason"`
	Connections []DomainConnectionUsage `json:"connections"`
}

// parseDomainDeletionConflict maps a 409 response body to a typed conflict error only
// when data.reason is exactly "domain_in_use". Any other 409 — empty reason, unrelated
// reason, null, empty envelope or unparseable body — is reported through the generic
// unexpected status path so the server message and its details survive. The reason is
// the only trust signal shared with the dashboard's extract_domain_in_use_conflict
// (client/composer domain delete action): the CLI types the conflict on the reason
// alone and renders an empty connections array neutrally, while the dashboard refuses
// the blocked modal without at least one connection.
func parseDomainDeletionConflict(body []byte) error {
	var envelope domainDeletionEnvelope
	if err := json.Unmarshal(body, &envelope); err != nil {
		return unexpectedDomainStatusError(http.StatusConflict, body)
	}

	if envelope.Data.Reason != DomainConflictReasonInUse {
		return unexpectedDomainStatusError(http.StatusConflict, body)
	}

	return &DomainDeletionConflictError{
		Reason:      envelope.Data.Reason,
		Connections: envelope.Data.Connections,
	}
}

func (api *DomainAPI) Verify(
	endpoints configuration_models.EndpointsV2,
	apiKey string,
	organizationID string,
	domainID string,
) (*DomainVerifyResult, error) {
	url := NewURLBuilder(endpoints.CH).
		Path("v1", "organizations", organizationID, "domains", domainID, "verify").
		Build()

	var response DomainVerifyResult

	if err := request_utils.DoRequest(
		url,
		request_utils.WithRequestMethod(http.MethodPatch),
		request_utils.WithExpectedStatusCode(http.StatusOK),
		request_utils.WithApiKey(apiKey),
		ExtractGenericModel(&response),
	); err != nil {
		return nil, err
	}

	return &response, nil
}
