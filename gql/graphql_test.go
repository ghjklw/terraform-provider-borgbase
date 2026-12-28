package gql

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestExecuteSendsVariablesObject(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Variables map[string]interface{} `json:"variables"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if req.Variables["name"] != "example" {
			http.Error(w, "wrong variables", http.StatusBadRequest)
			return
		}
		_, _ = w.Write([]byte(`{"data":{"repoList":[{"id":"test"}]}}`))
	}))
	defer server.Close()

	var result []struct {
		ID string `json:"id"`
	}
	if err := NewClient(server.URL, "").Query("repoList", &result, Arguments{"name": Optional("example")}); err != nil {
		t.Fatal(err)
	}
	if len(result) != 1 || result[0].ID != "test" {
		t.Fatalf("unexpected result: %+v", result)
	}
}

func TestExecuteReportsBadRequest(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "invalid variables", http.StatusBadRequest)
	}))
	defer server.Close()

	var result []struct {
		ID string `json:"id"`
	}
	err := NewClient(server.URL, "").Query("repoList", &result, Arguments{"name": Optional("example")})
	if err == nil || !strings.Contains(err.Error(), "400") || !strings.Contains(err.Error(), "invalid variables") {
		t.Fatalf("expected HTTP 400 diagnostic, got %v", err)
	}
}
