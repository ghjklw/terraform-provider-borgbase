package gql

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGenerateQueryIsDeterministic(t *testing.T) {
	type payload struct {
		ID string `json:"id"`
	}
	args := Arguments{
		"name":      Required("n"),
		"alertDays": Optional(int64(2)),
		"id":        Required("i"),
	}
	want := "mutation repoEdit($alertDays: Int, $id: String!, $name: String!) " +
		"{ repoEdit(alertDays: $alertDays, id: $id, name: $name) { id } }"
	for i := 0; i < 20; i++ {
		got, err := generateQuery(MUTATION, "repoEdit", payload{}, args)
		if err != nil {
			t.Fatal(err)
		}
		if got != want {
			t.Fatalf("got %q want %q", got, want)
		}
	}
}

func TestGenerateQueryWithoutArguments(t *testing.T) {
	type repo struct {
		ID string `json:"id"`
	}
	got, err := generateQuery(QUERY, "repoList", []repo{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if want := "query repoList { repoList { id } }"; got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestMissingGraphQLPayloadIsAnError(t *testing.T) {
	for _, body := range []string{`{"data":{}}`, `{"data":{"repoList":null}}`} {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			_, _ = w.Write([]byte(body))
		}))
		var payload []struct {
			ID string `json:"id"`
		}
		err := NewClient(server.URL, "").Query("repoList", &payload, nil)
		server.Close()
		if err == nil {
			t.Fatalf("accepted missing payload: %s", body)
		}
	}
}

func TestEmptyGraphQLListIsValid(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"data":{"repoList":[]}}`))
	}))
	defer server.Close()
	var payload []struct {
		ID string `json:"id"`
	}
	if err := NewClient(server.URL, "").Query("repoList", &payload, nil); err != nil {
		t.Fatal(err)
	}
	if payload == nil || len(payload) != 0 {
		t.Fatalf("expected an empty list, got %#v", payload)
	}
}
