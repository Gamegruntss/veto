package main

import (
	"context"
	"fmt"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/joho/godotenv"
)

func TestSaveSeriesDataRollback(t *testing.T) {
	if os.Getenv("VETO_DB_TEST") != "1" {
		t.Skip("Database integration test disabled")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	godotenv.Load()

	db, err := connectDatabase(ctx, os.Getenv("POSTGRES_PASSWORD"))
	cancel()

	if err != nil {
		t.Fatal(err)
	}

	defer db.Close()

	state := SeriesState{
		Valid:    true,
		Finished: true,
		Teams: []GameTeam{
			{ID: "test-team-1", Name: "Test Team A", Score: 1},
			{ID: "test-team-2", Name: "Test Team B", Score: 0},
		},
		Games: []Game{
			{
				ID:             "test-game-001",
				SequenceNumber: 1,
				Finished:       true,
				Map:            MapInfo{Name: "haven"},
				Teams: []GameTeam{
					{ID: "test-team-1", Score: 13, Won: true},
					{ID: "nonexistent-team", Score: 8, Won: false},
				},
			},
		},
	}

	err = saveSeriesData(context.Background(), db, "test-rollback-001", state)

	if err == nil {
		t.Error("expected to fail but received nil.")
	}

}

func TestFetchMapSummaries(t *testing.T) {
	if os.Getenv("VETO_DB_TEST") != "1" {
		t.Skip("Database integration test disabled")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	godotenv.Load()

	db, err := connectDatabase(ctx, os.Getenv("POSTGRES_PASSWORD"))
	cancel()

	if err != nil {
		t.Fatal(err)
	}

	defer db.Close()
	tx, err := db.Begin(context.Background())
	if err != nil {
		t.Fatal(err)
	}

	defer tx.Rollback(context.Background())
	seriesID := "test-analytics-series"

	state := mockSeriesState()
	err = saveSeries(context.Background(), tx, seriesID, state)

	if err != nil {
		t.Errorf("Unexpected error when calling saveSeries: %v", err)
	}

	err = saveSeriesTeams(context.Background(), tx, seriesID, state.Teams)
	if err != nil {
		t.Errorf("Unexpected error when calling saveSeriesTeams: %v", err)
	}

	err = saveGames(context.Background(), tx, seriesID, state.Games)
	if err != nil {
		t.Errorf("Unexpected error when calling saveGames: %v", err)
	}

	summaries, err := fetchMapSummaries(context.Background(), tx, "test-analytics-a")
	if err != nil {
		t.Errorf("Unexpected error when calling fetchMapSummaries: %v", err)
	}

	if len(summaries) != 2 {
		t.Errorf("Expected 2 summaries, got %d", len(summaries))
	}

	expected := []MapSummary{{"Haven", 2, 1, 1, 50}, {"Breeze", 1, 1, 0, 100}}
	if !slices.Equal(summaries, expected) {
		t.Errorf("Expected %v, got %v", expected, summaries)
	}
}

func TestFetchVetoSummaries(t *testing.T) {
	if os.Getenv("VETO_DB_TEST") != "1" {
		t.Skip("Database integration test disabled")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	godotenv.Load()

	db, err := connectDatabase(ctx, os.Getenv("POSTGRES_PASSWORD"))
	cancel()

	if err != nil {
		t.Fatal(err)
	}

	defer db.Close()
	tx, err := db.Begin(context.Background())
	if err != nil {
		t.Fatal(err)
	}

	defer tx.Rollback(context.Background())
	seriesID := "test-analytics-series"

	state := mockSeriesState()

	err = saveSeries(context.Background(), tx, seriesID, state)

	if err != nil {
		t.Errorf("Unexpected error when calling saveSeries: %v", err)
	}

	err = saveDraftActions(context.Background(), tx, seriesID, state.Draft)

	if err != nil {
		t.Errorf("Unexpected error when calling saveDraftActions: %v", err)
	}

	summaries, err := fetchVetoSummaries(context.Background(), tx, "test-analytics-a")
	if err != nil {
		t.Errorf("Unexpected error when calling fetchVetoSummaries: %v", err)
	}

	if len(summaries) != 3 {
		t.Errorf("Expected 3 summaries, got %d", len(summaries))
	}

	expected := []VetoSummary{
		{"Haven", VetoStats{1, 0, 0}},
		{"Bind", VetoStats{0, 1, 0}},
		{"Split", VetoStats{0, 1, 1}},
	}
	if !slices.Equal(summaries, expected) {
		t.Errorf("Expected %v, got %v", expected, summaries)
	}
}
func TestFetchCompSummaries(t *testing.T) {
	if os.Getenv("VETO_DB_TEST") != "1" {
		t.Skip("Database integration test disabled")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	godotenv.Load()

	db, err := connectDatabase(ctx, os.Getenv("POSTGRES_PASSWORD"))
	cancel()

	if err != nil {
		t.Fatal(err)
	}

	defer db.Close()
	tx, err := db.Begin(context.Background())
	if err != nil {
		t.Fatal(err)
	}

	defer tx.Rollback(context.Background())
	seriesID := "test-analytics-series"

	state := mockSeriesState()

	err = saveSeries(context.Background(), tx, seriesID, state)

	if err != nil {
		t.Errorf("Unexpected error when calling saveSeries: %v", err)
	}

	err = saveSeriesTeams(context.Background(), tx, seriesID, state.Teams)
	if err != nil {
		t.Errorf("Unexpected error when calling saveSeriesTeams: %v", err)
	}

	err = saveGames(context.Background(), tx, seriesID, state.Games)
	if err != nil {
		t.Errorf("Unexpected error when calling saveGames: %v", err)
	}

	summaries, err := fetchCompositionSummaries(context.Background(), tx, "test-analytics-a")
	if err != nil {
		t.Errorf("Unexpected error when calling fetchCompositionSummaries: %v", err)
	}

	if len(summaries) != 2 {
		t.Errorf("Expected 2 summaries, got %d", len(summaries))
	}

	expected := []CompositionSummary{
		{"Breeze", Composition{"harbor", "jett", "kay/o", "sova", "viper"}, MapStats{1, 0}, 1, 100},
		{"Haven", Composition{"cypher", "neon", "omen", "phoenix", "sova"}, MapStats{1, 1}, 2, 50},
	}
	if !slices.Equal(summaries, expected) {
		t.Errorf("Expected %v, got %v", expected, summaries)
	}
}

func TestFetchCoverageSummary(t *testing.T) {
	if os.Getenv("VETO_DB_TEST") != "1" {
		t.Skip("Database integration test disabled")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	godotenv.Load()

	db, err := connectDatabase(ctx, os.Getenv("POSTGRES_PASSWORD"))
	cancel()

	if err != nil {
		t.Fatal(err)
	}

	defer db.Close()
	tx, err := db.Begin(context.Background())
	if err != nil {
		t.Fatal(err)
	}

	defer tx.Rollback(context.Background())

	state := mockSeriesState()
	state.Valid = false
	state.Games[2].Teams[0].Players = nil

	testCtx := context.Background()
	seriesID := "test-analytics-series"

	if err := saveSeries(testCtx, tx, seriesID, state); err != nil {
		t.Fatal(err)
	}

	if err := saveSeriesTeams(testCtx, tx, seriesID, state.Teams); err != nil {
		t.Fatal(err)
	}

	if err := saveGames(testCtx, tx, seriesID, state.Games); err != nil {
		t.Fatal(err)
	}

	if err := saveDraftActions(testCtx, tx, seriesID, state.Draft); err != nil {
		t.Fatal(err)
	}

	actual, err := fetchCoverageSummary(context.Background(), tx, "test-analytics-a")

	if err != nil {
		t.Fatal(err)
	}

	expected := CoverageSummary{
		TotalSeries:             1,
		UnreliableSeries:        1,
		SeriesWithVetoData:      1,
		TotalMaps:               3,
		MapsWithCompositionData: 2,
	}

	if actual != expected {
		t.Errorf("Expected %v, got %v", expected, actual)
	}
}

func mockSeriesState() SeriesState {
	havenComp := mockPlayers("test-analytics-a",
		"omen", "neon", "sova", "cypher", "phoenix")

	breezeComp := mockPlayers("test-analytics-a",
		"harbor", "jett", "kay/o", "sova", "viper")

	opponentComp := mockPlayers("test-analytics-b",
		"astra", "raze", "fade", "killjoy", "skye")

	return SeriesState{
		Valid:    true,
		Finished: true,
		Teams: []GameTeam{
			{ID: "test-analytics-a", Name: "Team A", Score: 2},
			{ID: "test-analytics-b", Name: "Team B", Score: 1},
		},
		Games: []Game{
			{
				ID: "test-analytics-g1", SequenceNumber: 1,
				Finished: true, Map: MapInfo{Name: "Haven"},
				Teams: []GameTeam{
					{ID: "test-analytics-a", Score: 13, Won: true, Players: havenComp},
					{ID: "test-analytics-b", Score: 8, Won: false, Players: opponentComp},
				},
			},
			{
				ID: "test-analytics-g2", SequenceNumber: 2,
				Finished: true, Map: MapInfo{Name: "Haven"},
				Teams: []GameTeam{
					{ID: "test-analytics-a", Score: 9, Won: false, Players: havenComp},
					{ID: "test-analytics-b", Score: 13, Won: true, Players: opponentComp},
				},
			},
			{
				ID: "test-analytics-g3", SequenceNumber: 3,
				Finished: true, Map: MapInfo{Name: "Breeze"},
				Teams: []GameTeam{
					{ID: "test-analytics-a", Score: 13, Won: true, Players: breezeComp},
					{ID: "test-analytics-b", Score: 5, Won: false, Players: opponentComp},
				},
			},
		},
		Draft: []DraftActions{
			{
				ID:             "draft-action-1",
				SequenceNumber: "1",
				Type:           "ban",
				Maps:           Draftable{Name: "split", Type: "map"},
				Teams:          Drafter{ID: "test-analytics-a", Type: "team"},
			},
			{
				ID:             "draft-action-2",
				SequenceNumber: "2",
				Type:           "ban",
				Maps:           Draftable{Name: "lotus", Type: "map"},
				Teams:          Drafter{ID: "test-analytics-b", Type: "team"},
			},
			{
				ID:             "draft-action-3",
				SequenceNumber: "3",
				Type:           "pick",
				Maps:           Draftable{Name: "haven", Type: "map"},
				Teams:          Drafter{ID: "test-analytics-a", Type: "team"},
			},
			{
				ID:             "draft-action-4",
				SequenceNumber: "4",
				Type:           "pick",
				Maps:           Draftable{Name: "attacker", Type: "side"},
				Teams:          Drafter{ID: "test-analytics-a", Type: "team"},
			},
			{
				ID:             "draft-action-5",
				SequenceNumber: "5",
				Type:           "ban",
				Maps:           Draftable{Name: "bind", Type: "map"},
				Teams:          Drafter{ID: "test-analytics-a", Type: "team"},
			},
		},
	}
}

func mockPlayers(teamID string, agents ...string) []Player {
	players := make([]Player, 0, len(agents))

	for i, agent := range agents {
		id := fmt.Sprintf("%s-player-%d", teamID, i+1)

		players = append(players, Player{
			ID:       id,
			Username: id,
			Agent: Character{
				ID:   agent,
				Name: agent,
			},
		})
	}

	return players
}
