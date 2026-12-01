package api

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/cubbit/composer-cli/v2/src/configuration/configuration_models"
)

const domainInUsePayload = `{
	"message": "The domain cannot be deleted because it is referenced by at least one tenant connection",
	"type": "conflict",
	"data": {
		"reason": "domain_in_use",
		"connections": [
			{
				"connection_id": "connection-1",
				"tenant": {"id": "tenant-1", "name": "Acme Corp"},
				"domain": {"id": "domain-1", "name": "app.mycompany.com", "subdomain": "console"},
				"gateways": [{"id": "gateway-1", "name": "gateway-1"}],
				"status": "verified"
			}
		]
	}
}`

func TestDomainAPI_DeleteDryRun_CanBeDeleted(t *testing.T) {
	var method, path, rawQuery string

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		method = r.Method
		path = r.URL.Path
		rawQuery = r.URL.RawQuery
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	api := NewDomainAPI()
	check, err := api.DeleteDryRun(configuration_models.EndpointsV2{CH: server.URL}, "api-key", "org-1", "domain-1")
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if method != http.MethodDelete {
		t.Errorf("Expected DELETE, got %s", method)
	}
	if path != "/v1/organizations/org-1/domains/domain-1" {
		t.Errorf("Unexpected path %q", path)
	}
	if rawQuery != "dry_run=true" {
		t.Errorf("Expected dry_run=true query, got %q", rawQuery)
	}
	if check == nil || !check.CanDelete {
		t.Errorf("Expected CanDelete true, got %+v", check)
	}
}

func TestDomainAPI_DeleteDryRun_Conflict(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusConflict)
		_, _ = w.Write([]byte(domainInUsePayload))
	}))
	defer server.Close()

	api := NewDomainAPI()
	_, err := api.DeleteDryRun(configuration_models.EndpointsV2{CH: server.URL}, "api-key", "org-1", "domain-1")
	if err == nil {
		t.Fatal("Expected a conflict error")
	}

	var conflict *DomainDeletionConflictError
	if !errors.As(err, &conflict) {
		t.Fatalf("Expected a DomainDeletionConflictError, got %T", err)
	}
	if conflict.Reason != DomainConflictReasonInUse {
		t.Errorf("Expected domain_in_use reason, got %q", conflict.Reason)
	}
	if len(conflict.Connections) != 1 {
		t.Fatalf("Expected 1 blocking connection, got %d", len(conflict.Connections))
	}

	connection := conflict.Connections[0]
	if connection.ConnectionID != "connection-1" {
		t.Errorf("Expected connection-1, got %q", connection.ConnectionID)
	}
	if connection.Tenant.ID != "tenant-1" || connection.Tenant.Name != "Acme Corp" {
		t.Errorf("Expected tenant-1/Acme Corp, got %+v", connection.Tenant)
	}
	if connection.Gateways[0].ID != "gateway-1" || connection.Gateways[0].Name != "gateway-1" {
		t.Errorf("Expected gateway-1, got %+v", connection.Gateways[0])
	}
	if connection.Status != "verified" {
		t.Errorf("Expected status verified, got %q", connection.Status)
	}
}

func TestDomainAPI_Delete_NoContent(t *testing.T) {
	var method, path, rawQuery string

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		method = r.Method
		path = r.URL.Path
		rawQuery = r.URL.RawQuery
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	api := NewDomainAPI()
	if err := api.Delete(configuration_models.EndpointsV2{CH: server.URL}, "api-key", "org-1", "domain-1"); err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if method != http.MethodDelete {
		t.Errorf("Expected DELETE, got %s", method)
	}
	if path != "/v1/organizations/org-1/domains/domain-1" {
		t.Errorf("Unexpected path %q", path)
	}
	if rawQuery != "" {
		t.Errorf("Expected no query on the real deletion, got %q", rawQuery)
	}
}

func TestDomainAPI_Delete_Conflict(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusConflict)
		_, _ = w.Write([]byte(domainInUsePayload))
	}))
	defer server.Close()

	api := NewDomainAPI()
	err := api.Delete(configuration_models.EndpointsV2{CH: server.URL}, "api-key", "org-1", "domain-1")
	if err == nil {
		t.Fatal("Expected a conflict error")
	}

	var conflict *DomainDeletionConflictError
	if !errors.As(err, &conflict) {
		t.Fatalf("Expected a DomainDeletionConflictError, got %T", err)
	}
	if conflict.Reason != DomainConflictReasonInUse {
		t.Errorf("Expected domain_in_use reason, got %q", conflict.Reason)
	}
	if len(conflict.Connections) != 1 {
		t.Errorf("Expected the blocking connections to be carried, got %d", len(conflict.Connections))
	}
}

func TestDomainAPI_Delete_NotFound(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()

	api := NewDomainAPI()
	err := api.Delete(configuration_models.EndpointsV2{CH: server.URL}, "api-key", "org-1", "domain-1")
	if err == nil {
		t.Fatal("Expected a not found error")
	}

	var notFound *DomainNotFoundError
	if !errors.As(err, &notFound) {
		t.Fatalf("Expected a DomainNotFoundError, got %T", err)
	}
	if notFound.DomainID != "domain-1" {
		t.Errorf("Expected the domain id in the error, got %q", notFound.DomainID)
	}
}

// TestDomainAPI_DeleteDryRun_ConflictWithoutData pins that a parseable conflict envelope without
// data is not classified as a domain usage conflict: the generic path keeps the server
// message and no typed conflict is fabricated.
func TestDomainAPI_DeleteDryRun_ConflictWithoutData(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusConflict)
		_, _ = w.Write([]byte(`{"type":"conflict","message":"The domain cannot be deleted"}`))
	}))
	defer server.Close()

	api := NewDomainAPI()
	_, err := api.DeleteDryRun(configuration_models.EndpointsV2{CH: server.URL}, "api-key", "org-1", "domain-1")
	if err == nil {
		t.Fatal("Expected a conflict error")
	}

	var conflict *DomainDeletionConflictError
	if errors.As(err, &conflict) {
		t.Fatalf("Expected no fabricated conflict, got %+v", conflict)
	}
	if !strings.Contains(err.Error(), "unexpected status 409: The domain cannot be deleted") {
		t.Fatalf("Expected the generic unexpected status with the server message, got %q", err.Error())
	}
}

// TestDomainAPI_DeleteDryRun_ConflictUnrelatedReason pins that a 409 carrying a reason other than
// domain_in_use is reported generically, preserving the server message.
func TestDomainAPI_DeleteDryRun_ConflictUnrelatedReason(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusConflict)
		_, _ = w.Write([]byte(`{"type":"conflict","message":"another operation is in progress","data":{"reason":"deletion_in_progress"}}`))
	}))
	defer server.Close()

	api := NewDomainAPI()
	_, err := api.DeleteDryRun(configuration_models.EndpointsV2{CH: server.URL}, "api-key", "org-1", "domain-1")
	if err == nil {
		t.Fatal("Expected a conflict error")
	}

	var conflict *DomainDeletionConflictError
	if errors.As(err, &conflict) {
		t.Fatalf("Expected no typed conflict for an unrelated reason, got %+v", conflict)
	}
	if !strings.Contains(err.Error(), "unexpected status 409: another operation is in progress") {
		t.Fatalf("Expected the generic unexpected status with the server message, got %q", err.Error())
	}
}

// TestDomainAPI_DeleteDryRun_ConflictEmptyBodies pins that degenerate 409 bodies (null and the
// empty object) are not classified as domain usage conflicts.
func TestDomainAPI_DeleteDryRun_ConflictEmptyBodies(t *testing.T) {
	for name, body := range map[string]string{"null body": "null", "empty object": "{}"} {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusConflict)
			_, _ = w.Write([]byte(body))
		}))

		api := NewDomainAPI()
		_, err := api.DeleteDryRun(configuration_models.EndpointsV2{CH: server.URL}, "api-key", "org-1", "domain-1")
		server.Close()

		if err == nil {
			t.Fatalf("%s: expected a conflict error", name)
		}

		var conflict *DomainDeletionConflictError
		if errors.As(err, &conflict) {
			t.Fatalf("%s: expected no typed conflict, got %+v", name, conflict)
		}
		if !strings.Contains(err.Error(), "unexpected status 409") {
			t.Fatalf("%s: expected the generic unexpected status, got %q", name, err.Error())
		}
	}
}

// TestDomainAPI_DeleteDryRun_ConflictWithoutReason pins the dashboard-aligned classification
// rule: a 409 carrying blocking connections but no "domain_in_use" reason is not a typed
// domain usage conflict. The reason is the only signal both consumers trust.
func TestDomainAPI_DeleteDryRun_ConflictWithoutReasonIsGeneric(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusConflict)
		_, _ = w.Write([]byte(`{"data":{"connections":[{"connection_id":"conn-1","tenant":{"id":"tenant-1","name":"Acme Corp"},"domain":{"id":"domain-1","name":"app.mycompany.com"},"gateways":[],"status":"verified"}]}}`))
	}))
	defer server.Close()

	api := NewDomainAPI()
	_, err := api.DeleteDryRun(configuration_models.EndpointsV2{CH: server.URL}, "api-key", "org-1", "domain-1")
	if err == nil {
		t.Fatal("Expected a conflict error")
	}

	var conflict *DomainDeletionConflictError
	if errors.As(err, &conflict) {
		t.Fatalf("Expected no typed conflict without the domain_in_use reason, got %+v", conflict)
	}
	if !strings.Contains(err.Error(), "unexpected status 409") {
		t.Fatalf("Expected the generic unexpected status, got %q", err.Error())
	}
}

// TestDomainAPI_Delete_ConflictUndecodableBody pins that a 409 whose body cannot be
// unmarshalled is reported as an unexpected status instead of a fabricated domain_in_use
// conflict with zero connections.
func TestDomainAPI_Delete_ConflictUndecodableBody(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusConflict)
		_, _ = w.Write([]byte(`<html>not json</html>`))
	}))
	defer server.Close()

	api := NewDomainAPI()
	err := api.Delete(configuration_models.EndpointsV2{CH: server.URL}, "api-key", "org-1", "domain-1")
	if err == nil {
		t.Fatal("Expected an error")
	}

	var conflict *DomainDeletionConflictError
	if errors.As(err, &conflict) {
		t.Fatalf("Expected no fabricated conflict, got %+v", conflict)
	}
	if !strings.Contains(err.Error(), "unexpected status 409") {
		t.Fatalf("Expected the raw conflict to surface as an unexpected status, got %q", err.Error())
	}
}

// TestDomainAPI_Delete_ForbiddenKeepsActionsRequired pins that the policy middleware 403
// keeps its actionable detail: the message plus the actions required line.
func TestDomainAPI_Delete_ForbiddenKeepsActionsRequired(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(`{"message":"iam:DeleteDomain is required to perform the action","actions_required":["iam:DeleteDomain"]}`))
	}))
	defer server.Close()

	api := NewDomainAPI()
	err := api.Delete(configuration_models.EndpointsV2{CH: server.URL}, "api-key", "org-1", "domain-1")
	if err == nil {
		t.Fatal("Expected an error")
	}

	errorOutput := err.Error()
	if !strings.Contains(errorOutput, "unexpected status 403: iam:DeleteDomain is required to perform the action") {
		t.Fatalf("Expected the status with the policy message, got %q", errorOutput)
	}
	if !strings.Contains(errorOutput, "actions required [iam:DeleteDomain]") {
		t.Fatalf("Expected the actions required detail, got %q", errorOutput)
	}
}

// TestDomainAPI_DeleteDryRun_ForbiddenKeepsNestedActionsRequired pins the same 403 rendering when
// the middleware reports the actions in data.actions_required.
func TestDomainAPI_DeleteDryRun_ForbiddenKeepsNestedActionsRequired(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(`{"message":"iam:DeleteDomain is required to perform the action","data":{"actions_required":["iam:DeleteDomain"]}}`))
	}))
	defer server.Close()

	api := NewDomainAPI()
	_, err := api.DeleteDryRun(configuration_models.EndpointsV2{CH: server.URL}, "api-key", "org-1", "domain-1")
	if err == nil {
		t.Fatal("Expected an error")
	}

	errorOutput := err.Error()
	if !strings.Contains(errorOutput, "unexpected status 403: iam:DeleteDomain is required to perform the action") {
		t.Fatalf("Expected the status with the policy message, got %q", errorOutput)
	}
	if !strings.Contains(errorOutput, "actions required [iam:DeleteDomain]") {
		t.Fatalf("Expected the actions required detail, got %q", errorOutput)
	}
}

// TestDomainAPI_Delete_UnexpectedStatusRawBody pins the default-branch fallback: a body
// that carries no renderable detail keeps the raw response text.
func TestDomainAPI_Delete_UnexpectedStatusRawBody(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`<html>not json</html>`))
	}))
	defer server.Close()

	api := NewDomainAPI()
	err := api.Delete(configuration_models.EndpointsV2{CH: server.URL}, "api-key", "org-1", "domain-1")
	if err == nil {
		t.Fatal("Expected an error")
	}

	if !strings.Contains(err.Error(), "unexpected status 500: <html>not json</html>") {
		t.Fatalf("Expected the raw body fallback, got %q", err.Error())
	}
}
