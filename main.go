package main

import (
	"fmt"
	"log"
	"os"
)

func main() {
	fmt.Println("Welcome to Veto!")
	fmt.Println("VCT Competitive Analytics Platform")
	grid_key := os.Getenv("GRID_API_KEY")

	if grid_key == "" {
		log.Fatal("GRID API key not found.")
	}

	fmt.Println("GRID API key loaded successfully.")

	response, err := fetchTeamSeries(grid_key, "97")

	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("NRG: %d series found in 2026:\n", response.Data.AllSeries.Count)

	mapStats := make(map[string]MapStats)

	for _, match := range response.Data.AllSeries.MatchHistory {

		seriesState, err := fetchSeriesState(grid_key, match.Node.ID)

		if err != nil {
			log.Fatal(err)
		}

		if !isSeriesReliable(seriesState.Data.SeriesState) {
			log.Printf("Potentially unreliable series: %s", match.Node.ID)
		}

		displaySeriesDetails(seriesState.Data.SeriesState, match.Node.ID, "97", "NRG")

		processSeriesGames(seriesState.Data.SeriesState.Games, "97", mapStats)

		fmt.Println()
		fmt.Println()
	}

	displayMapSummaries(buildMapSummaries(mapStats), "NRG")

}
