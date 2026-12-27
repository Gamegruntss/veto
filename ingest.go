package main

import (
	"context"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"
)

func ingestTeamSeries(ctx context.Context, db *pgxpool.Pool, apiKey string, teamID string) error {

	response, err := fetchTeamSeries(apiKey, teamID)

	if err != nil {
		log.Fatal(err)
	}

	allSeries := response.Data.AllSeries

	for _, match := range allSeries.MatchHistory {
		seriesState, err := fetchSeriesState(apiKey, match.Node.ID)
		if err != nil {
			return err
		}

		state := seriesState.Data.SeriesState

		if !isSeriesReliable(state) {
			log.Printf("Potentially unreliable series: %s", match.Node.ID)
		}

		err = saveSeriesData(ctx, db, match.Node.ID, state)
		if err != nil {
			return err
		}
	}

	return nil
}
