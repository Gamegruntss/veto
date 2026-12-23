package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/joho/godotenv"
)

func main() {
	fmt.Println("Welcome to Veto!")
	fmt.Println("VCT Competitive Analytics Platform")
	godotenv.Load()
	grid_key := os.Getenv("GRID_API_KEY")

	if grid_key == "" {
		log.Fatal("GRID API key not found.")
	}

	fmt.Println("GRID API key loaded successfully.")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)

	db, err := connectDatabase(ctx, os.Getenv("POSTGRES_PASSWORD"))
	cancel()

	if err != nil {
		log.Fatal(err)
	}

	defer db.Close()

	fmt.Println("PostgreSQL connected successfully.")

	response, err := fetchTeamSeries(grid_key, "97")

	if err != nil {
		log.Fatal(err)
	}

	allSeries := response.Data.AllSeries
	print := false

	fmt.Printf("NRG: %d series found in 2026:\n", allSeries.Count)

	mapStats := make(map[string]MapStats)
	vetoStats := make(map[string]VetoStats)
	compStats := make(map[string]map[Composition]MapStats)
	seriesWithVetoData := 0

	for _, match := range allSeries.MatchHistory {

		seriesState, err := fetchSeriesState(grid_key, match.Node.ID)

		testErr(err)

		state := seriesState.Data.SeriesState
		if len(state.Draft) > 0 {
			seriesWithVetoData++
		}
		err = saveSeriesData(context.Background(), db, match.Node.ID, state)
		testErr(err)

		if !isSeriesReliable(state) {
			log.Printf("Potentially unreliable series: %s", match.Node.ID)
		}

		//displaySeriesDetails(state, match.Node.ID, "97", "NRG")

		processSeriesGames(state.Games, "97", mapStats, compStats, print)

		processDraftActions(state.Draft, "97", vetoStats)

		if print {
			fmt.Println()
			fmt.Println()
		}
	}

	fmt.Printf("Veto data available %d/%d series.\n", seriesWithVetoData, allSeries.Count)

	displayMapSummaries(buildMapSummaries(mapStats), "NRG")

	displayVetoSummaries(buildVetoSummaries(vetoStats), "NRG")

	compSummaries := buildCompositionSummaries(compStats)
	displayCompSummaries(compSummaries, "NRG")

	covered, total := calculateCompCoverage(mapStats, compSummaries)

	if total > 0 {
		coverage := float64(covered) / float64(total) * 100

		fmt.Printf("Composition data coverage: %d/%d maps (%.2f%%)\n",
			covered, total, coverage)
	}

}

func testErr(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
