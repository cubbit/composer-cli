package api

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/cubbit/composer-cli/v2/src/configuration/configuration_models"
)

func TestProjectAPI_Create_UsesOperatorRoute(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Fatalf("expected POST method, got %q", r.Method)
		}
		if r.URL.Path != "/v1/tenants/tenant-123/projects" {
			t.Fatalf("expected project route, got %q", r.URL.Path)
		}
		if r.URL.RawQuery != "" {
			t.Fatalf("expected no query string, got %q", r.URL.RawQuery)
		}
		if r.Header.Get("Authorization") != "ApiKey test-api-key" {
			t.Fatalf("expected API key authorization header, got %q", r.Header.Get("Authorization"))
		}

		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Fatalf("failed to read request body: %v", err)
		}

		expectedBody := `{"name":"My Project","description":"A test project","image_url":"https://example.com/project.png"}`
		if string(body) != expectedBody {
			t.Fatalf("expected body %q, got %q", expectedBody, string(body))
		}

		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(ProjectIDResponseModel{ID: "project-123", UserID: "user-123"})
	}))
	defer server.Close()

	response, err := (&ProjectAPI{}).Create(
		configuration_models.EndpointsV2{CH: server.URL},
		"test-api-key",
		"tenant-123",
		&CreateProjectRequestBody{
			Name:        "My Project",
			Description: "A test project",
			ImageURL:    "https://example.com/project.png",
		},
	)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if response.ID != "project-123" || response.UserID != "user-123" {
		t.Fatalf("unexpected response: %+v", response)
	}
}

func TestProjectAPI_ListUsers_UsesOperatorRoute(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Fatalf("expected GET method, got %q", r.Method)
		}
		if r.URL.Path != "/v1/tenants/tenant-123/projects/project-123/users" {
			t.Fatalf("expected project users route, got %q", r.URL.Path)
		}
		if r.URL.RawQuery != "" {
			t.Fatalf("expected no query string, got %q", r.URL.RawQuery)
		}
		if r.Header.Get("Authorization") != "ApiKey test-api-key" {
			t.Fatalf("expected API key authorization header, got %q", r.Header.Get("Authorization"))
		}

		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(ProjectUsersList{
			Users: []ProjectUser{
				{
					ID:        "user-1",
					Name:      "Alice",
					ProjectID: "project-123",
					Status:    "active",
					TenantID:  "tenant-123",
				},
			},
		})
	}))
	defer server.Close()

	response, err := (&ProjectAPI{}).ListUsers(
		configuration_models.EndpointsV2{IAM: server.URL},
		"test-api-key",
		"tenant-123",
		"project-123",
	)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(response.Users) != 1 {
		t.Fatalf("expected 1 user, got %d", len(response.Users))
	}
	if response.Users[0].ID != "user-1" || response.Users[0].Name != "Alice" {
		t.Fatalf("unexpected user: %+v", response.Users[0])
	}
}

func TestProjectAPI_ListUsers_ReturnsErrorOnNon2xx(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		_ = json.NewEncoder(w).Encode(map[string]any{})
	}))
	defer server.Close()

	response, err := (&ProjectAPI{}).ListUsers(
		configuration_models.EndpointsV2{IAM: server.URL},
		"test-api-key",
		"tenant-123",
		"project-123",
	)
	if err == nil {
		t.Fatal("expected an error for a 403 response, got nil")
	}
	if response != nil {
		t.Fatalf("expected nil response, got %+v", response)
	}
	if !strings.Contains(err.Error(), "code status expected 200, but received 403 instead") {
		t.Fatalf("expected status mismatch error, got %q", err.Error())
	}
}

func TestProjectAPI_Create_ReturnsErrorOnNon2xx(t *testing.T) {
	tests := []struct {
		name       string
		statusCode int
	}{
		{name: "forbidden", statusCode: http.StatusForbidden},
		{name: "not found", statusCode: http.StatusNotFound},
		{name: "internal server error", statusCode: http.StatusInternalServerError},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tt.statusCode)
				_ = json.NewEncoder(w).Encode(map[string]any{})
			}))
			defer server.Close()

			response, err := (&ProjectAPI{}).Create(
				configuration_models.EndpointsV2{CH: server.URL},
				"test-api-key",
				"tenant-123",
				&CreateProjectRequestBody{Name: "My Project"},
			)
			if err == nil {
				t.Fatalf("expected an error for status %d, got nil", tt.statusCode)
			}
			if response != nil {
				t.Fatalf("expected nil response for status %d, got %+v", tt.statusCode, response)
			}

			expected := fmt.Sprintf("code status expected %d, but received %d instead", http.StatusOK, tt.statusCode)
			if !strings.Contains(err.Error(), expected) {
				t.Fatalf("expected error to contain %q, got %q", expected, err.Error())
			}
		})
	}
}

func TestProjectAPI_InviteUser_UsesOperatorRoute(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Fatalf("expected POST method, got %q", r.Method)
		}
		if r.URL.Path != "/v1/tenants/tenant-123/projects/project-123/invites" {
			t.Fatalf("expected project invites route, got %q", r.URL.Path)
		}
		if r.Header.Get("Authorization") != "ApiKey test-api-key" {
			t.Fatalf("expected API key authorization header, got %q", r.Header.Get("Authorization"))
		}

		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Fatalf("failed to read request body: %v", err)
		}

		expectedBody := `{"email":"alice@example.com","username":"alice","policy_ids":["policy-member"],"use_invitation":true,"type":"cubbit"}`
		if string(body) != expectedBody {
			t.Fatalf("expected body %q, got %q", expectedBody, string(body))
		}

		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(GenericIDResponseModel{ID: "user-1"})
	}))
	defer server.Close()

	response, err := (&ProjectAPI{}).InviteUser(
		configuration_models.EndpointsV2{IAM: server.URL},
		"test-api-key",
		"tenant-123",
		"project-123",
		&InviteProjectUserRequestBody{
			Email:         "alice@example.com",
			Username:      "alice",
			PolicyIDs:     []string{"policy-member"},
			UseInvitation: true,
			Type:          "cubbit",
		},
	)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if response.ID != "user-1" {
		t.Fatalf("unexpected response: %+v", response)
	}
}

func TestProjectAPI_ListPolicies_UsesOperatorRoute(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Fatalf("expected GET method, got %q", r.Method)
		}
		if r.URL.Path != "/v1/tenants/tenant-123/projects/project-123/policies" {
			t.Fatalf("expected project policies route, got %q", r.URL.Path)
		}
		if r.URL.Query().Get("page") != "2" || r.URL.Query().Get("items") != "50" {
			t.Fatalf("unexpected query string: %q", r.URL.RawQuery)
		}
		if r.Header.Get("Authorization") != "ApiKey test-api-key" {
			t.Fatalf("expected API key authorization header, got %q", r.Header.Get("Authorization"))
		}

		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(GenericPaginatedResponse[ProjectPolicyListItem]{
			Data: []ProjectPolicyListItem{
				{ID: "policy-member", Name: "Member"},
			},
		})
	}))
	defer server.Close()

	response, err := (&ProjectAPI{}).ListPolicies(
		configuration_models.EndpointsV2{IAM: server.URL},
		"test-api-key",
		"tenant-123",
		"project-123",
		2,
		50,
	)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(response.Data) != 1 || response.Data[0].ID != "policy-member" {
		t.Fatalf("unexpected response: %+v", response)
	}
}
