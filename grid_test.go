package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestQueryGRIDSuccess(t *testing.T) {
	server := httptest.NewServer(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(`{"data":{"titles":[]}}`))
		}),
	)

	defer server.Close()

	data, err := queryGRID(
		server.URL,
		"test-key",
		"query Titles { titles { id name } }",
	)

	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	expected := `{"data":{"titles":[]}}`

	if string(data) != expected {
		t.Errorf("Expected %s, got %s", expected, string(data))
	}
}

func TestQueryGRIDUnauthorized(t *testing.T) {
	server := httptest.NewServer(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnauthorized)
			w.Write([]byte(`{"data":{"titles":[]}}`))
		}),
	)

	defer server.Close()

	data, err := queryGRID(
		server.URL,
		"test-key",
		"query Titles { titles { id name } }",
	)

	if err == nil {
		t.Fatal("Expected an unauthorized error, but received nil")
	}

	if data != nil {
		t.Error("Expected nil response data")
	}
}

func TestQueryGRIDGraphQLError(t *testing.T) {
	server := httptest.NewServer(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(`{
				"errors": [
					{"message": "Invalid GraphQL query"}
				]
			}`))
		}),
	)

	defer server.Close()

	data, err := queryGRID(
		server.URL,
		"test-key",
		"query Titles { titles { id name } }",
	)

	if err == nil {
		t.Fatal("Expected a GraphQL error, but received nil")
	}

	if data != nil {
		t.Error("Expected nil response data")
	}
}
