package main

import (
	"encoding/json"
	"fmt"
	"log"
)

// fetchTeamSeries retrieves the historical series for a given team.
func fetchTeamSeries(apiKey string, teamID string) (SeriesResponse, error) {
	query := fmt.Sprintf(`query TeamsSeries {
		allSeries(
			first: 50
			filter: {
				titleId: "6"
				teamId: %s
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
	}`, teamID)

	data, err := queryGRID(
		"https://api-op.grid.gg/central-data/graphql",
		apiKey,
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

	return response, nil
}

// fetchSeriesState retrieves detailed results and draft actions for a series.
func fetchSeriesState(apiKey string, seriesID string) (SeriesStateResponse, error) {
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
					id
					sequenceNumber
					finished
					map {
						name
					}
					teams {
						id
						won
						score
						players {
							id	
							name
							character {
								id
								name
							}
						}	
					}
					
				}
				draftActions{
					id
					type
					sequenceNumber
					draftable{
						name
						type
					}
					drafter{
						id
						type
					}
				}
			}
		}`, seriesID)

	data, err := queryGRID(
		"https://api-op.grid.gg/live-data-feed/series-state/graphql",
		apiKey,
		matchQuery,
	)

	if err != nil {
		log.Printf("Failed to retrieve series %s: %v", seriesID, err)
	}

	var seriesState SeriesStateResponse

	err = json.Unmarshal(data, &seriesState)

	if err != nil {
		log.Printf("Failed to retrieve series state %s: %v", seriesID, err)
	}

	return seriesState, nil
}

// isSeriesReliable checks for potential inconsistencies in series data.
func isSeriesReliable(state SeriesState) bool {
	if !state.Valid {
		return false
	}

	expectedMaps := 0

	for _, team := range state.Teams {
		expectedMaps += team.Score
	}

	actualMaps := len(state.Games)

	return expectedMaps == actualMaps
}
