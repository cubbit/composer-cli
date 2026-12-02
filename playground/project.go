package main

import (
	api "github.com/cubbit/composer-cli/v2/src/api"
	"github.com/cubbit/composer-cli/v2/src/configuration/configuration_models"
)

func init() {
	wireProjectAPI = func(m *api.MockProjectAPI) {
		m.CreateFunc = func(
			endpoints configuration_models.EndpointsV2,
			apiKey string,
			tenantID string,
			req *api.CreateProjectRequestBody,
		) (*api.ProjectIDResponseModel, error) {
			delay()
			return &api.ProjectIDResponseModel{
				ID:     "c1d2e3f4-a5b6-7890-cdef-123456789012",
				UserID: "u1s2e3r4-b5c6-7890-abcd-ef1234567890",
			}, nil
		}
	}
}
