package main

import (
	"fmt"
	"sort"
	"strings"
)

type MapStats struct {
	Wins   int
	Losses int
}

type MapSummary struct {
	Name    string
	Played  int
	Wins    int
	Losses  int
	WinRate float64
}

// buildMapSummaries calculates and sorts aggregated map statistics.
func buildMapSummaries(mapStats map[string]MapStats) []MapSummary {
	var summaries []MapSummary

	for mapName, stats := range mapStats {
		mapName = strings.ToUpper(mapName[:1]) + mapName[1:]
		totalCount := stats.Wins + stats.Losses
		winRate := float64(stats.Wins) / float64(totalCount) * 100

		summaries = append(summaries, MapSummary{mapName, totalCount, stats.Wins, stats.Losses, winRate})
		sort.Slice(summaries, func(i, j int) bool {
			return summaries[i].Played > summaries[j].Played
		})
	}

	return summaries
}

// processSeriesGames aggregates map wins and losses for a given team.
func processSeriesGames(games []Game, teamID string, mapStats map[string]MapStats) {
	var nrgWin bool
	nrgScore := 0
	otherScore := 0

	for _, game := range games {
		stats := mapStats[game.Map.Name]
		for _, team := range game.Teams {
			if team.ID == teamID {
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
}
