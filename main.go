package main

import (
	"encoding/json"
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

	query := `query NRGSeries {
		allSeries(
			first: 50
			filter: {
				titleId: "6"
				teamId: "97"
				startTimeScheduled: {
					gte: "2026-01-01T00:00:00Z"
					lte: "2026-12-20T23:59:59Z"
				}
			}
		) {
			totalCount
			edges {
				node {
					id
				}
			}
		}
	}`

	data, err := queryGRID(
		"https://api-op.grid.gg/central-data/graphql",
		grid_key,
		query,
	)

	if err != nil {
		log.Fatal(err)
	}

	var response SeriesResponse

	err = json.Unmarshal(data, &response)

	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("NRG: %d series found in 2026:\n", response.Data.AllSeries.Count)

	mapStats := make(map[string]MapStats)

	for _, match := range response.Data.AllSeries.MatchHistory {
		matchQuery := fmt.Sprintf(`query MatchResults {
			seriesState(id: %q) {
				valid
				finished
				teams {
						id
						name
						score
					}
				games {
					finished
					map {
						name
					}
					teams {
						id
						won
						score
					}
				}
			}
		}`, match.Node.ID)

		data, err := queryGRID(
			"https://api-op.grid.gg/live-data-feed/series-state/graphql",
			grid_key,
			matchQuery,
		)

		if err != nil {
			log.Printf("Failed to retrieve series %s: %v", match.Node.ID, err)
			continue
		}

		var seriesState SeriesStateResponse

		err = json.Unmarshal(data, &seriesState)

		if err != nil {
			log.Printf("Failed to retrieve series state %s: %v", match.Node.ID, err)
			continue
		}

		expectedMaps := 0

		for _, team := range seriesState.Data.SeriesState.Teams {
			expectedMaps += team.Score
		}

		actualMaps := len(seriesState.Data.SeriesState.Games)

		if !seriesState.Data.SeriesState.Valid || expectedMaps != actualMaps {
			log.Printf("Potentially unreliable series: %s", match.Node.ID)
		}

		opponent := "Unknown"

		for _, team := range seriesState.Data.SeriesState.Teams {
			if team.ID != "97" {
				opponent = team.Name
				break
			}
		}

		fmt.Printf("NRG vs %s\n", opponent)

		fmt.Printf("Series ID: %s\n", match.Node.ID)
		fmt.Printf("Valid: %t\n", seriesState.Data.SeriesState.Valid)
		fmt.Printf("Finished: %t\n\n", seriesState.Data.SeriesState.Finished)

		var nrgWin bool
		nrgScore := 0
		otherScore := 0

		for _, game := range seriesState.Data.SeriesState.Games {
			stats := mapStats[game.Map.Name]
			for _, team := range game.Teams {
				if team.ID == "97" {
					nrgWin = team.Won
					nrgScore = team.Score
				} else {
					otherScore = team.Score
				}
			}

			nrgStatus := "lost"
			if nrgWin {
				nrgStatus = "won"
				stats.Wins++
			} else {
				stats.Losses++
			}
			mapStats[game.Map.Name] = stats

			fmt.Printf("%s: NRG %s %d-%d\n", game.Map.Name, nrgStatus, nrgScore, otherScore)
		}

		fmt.Println()
		fmt.Println()
	}

	fmt.Println("NRG - 2026 Map Statistics")
	fmt.Println("")
	fmt.Printf("%-12s %8s %8s %8s %10s\n",
		"Map", "Played", "Wins", "Losses", "Win Rate")

	summaries := buildMapSummaries(mapStats)
	for _, valMap := range summaries {
		fmt.Printf("%-12s %8d %8d %8d %9.2f%%\n",
			valMap.Name, valMap.Played, valMap.Wins, valMap.Losses, valMap.WinRate)
	}

}
