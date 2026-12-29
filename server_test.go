package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
)

func TestHealthEndpoint(t *testing.T) {
	router := setupRouter(nil)

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", recorder.Code)
	}
}

func TestTeamStatsHandlerSuccess(t *testing.T) {
	router := http.NewServeMux()
	var actual []MapSummary

	router.HandleFunc("GET /api/teams/{teamID}/maps",
		teamStatsHandler(nil, mockFetchMapSummaries))

	req := httptest.NewRequest(http.MethodGet, "/api/teams/97/maps", nil)
	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, req)
	if recorder.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", recorder.Code)
	}
	if recorder.Header().Get("Content-Type") != "application/json" {
		t.Errorf("Expected Content-Type: applications/json, got %s", recorder.Header().Get("Content-Type"))
	}

	err := json.Unmarshal(recorder.Body.Bytes(), &actual)

	if err != nil {
		t.Fatal(err)
	}
	expected := []MapSummary{{"Haven", 2, 1, 1, 50}}
	if !slices.Equal(actual, expected) {
		t.Errorf("Expected %v, got %v", expected, actual)
	}
}

func TestTeamStatsHandlerError(t *testing.T) {
	mockFetch := func(ctx context.Context, db DBReader, teamID string) ([]MapSummary, error) {
		return nil, errors.New("simulated database failure")
	}

	router := http.NewServeMux()

	router.HandleFunc("GET /api/teams/{teamID}/maps",
		teamStatsHandler(nil, mockFetch))

	req := httptest.NewRequest(http.MethodGet, "/api/teams/97/maps", nil)
	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusInternalServerError {
		t.Errorf("Expected status 500, got %d", recorder.Code)
	}

	if !strings.Contains(recorder.Body.String(), "Failed to retrieve statistics") {
		t.Errorf("Unexpected response: %s", recorder.Body.String())
	}
}

func TestTeamStatsHandlerEmpty(t *testing.T) {
	router := http.NewServeMux()

	router.HandleFunc("GET /api/teams/{teamID}/maps",
		teamStatsHandler(nil, mockFetchEmptyMapSummaries))

	req := httptest.NewRequest(http.MethodGet, "/api/teams/97/maps", nil)
	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, req)
	if recorder.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", recorder.Code)
	}

	if strings.TrimSpace(recorder.Body.String()) != "[]" {
		t.Errorf("Expected '[]' but got, %s", recorder.Body.String())
	}
}

func mockFetchMapSummaries(ctx context.Context, db DBReader, teamID string) ([]MapSummary, error) {
	return []MapSummary{
		{Name: "Haven", Played: 2, Wins: 1, Losses: 1, WinRate: 50},
	}, nil
}

func mockFetchEmptyMapSummaries(ctx context.Context, db DBReader, teamID string) ([]MapSummary, error) {
	return nil, nil
}
