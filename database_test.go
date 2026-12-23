package main

import (
	"context"
	"os"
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
