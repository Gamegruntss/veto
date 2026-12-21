package main

import (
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
