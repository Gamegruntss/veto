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

type VetoStats struct {
	Picks     int
	Bans      int
	FirstBans int
}

type VetoSummary struct {
	Name string
	VetoStats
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
		mapName := normalizeMapName(game.Map.Name)
		stats := mapStats[mapName]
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
		mapStats[mapName] = stats

		fmt.Printf("%s: NRG %s %d-%d\n", mapName, nrgStatus, nrgScore, otherScore)
	}
}

func processDraftActions(actions []DraftActions, teamID string, vetoStats map[string]VetoStats) {
	firstBanFound := false
	for _, action := range actions {
		if action.Teams.ID != teamID || action.Maps.Type != "map" {
			continue
		}
		mapName := normalizeMapName(action.Maps.Name)
		stats := vetoStats[mapName]
		actionType := strings.ToLower(action.Type)
		switch actionType {
		case "pick":
			stats.Picks++
		case "ban":
			stats.Bans++
			if !firstBanFound {
				stats.FirstBans++
				firstBanFound = true
			}
		default:
			continue
		}
		vetoStats[mapName] = stats
	}
}

func buildVetoSummaries(vetoStats map[string]VetoStats) []VetoSummary {
	var summaries []VetoSummary

	for mapName, stats := range vetoStats {
		mapName = strings.ToUpper(mapName[:1]) + mapName[1:]
		summaries = append(summaries, VetoSummary{
			Name:      mapName,
			VetoStats: stats,
		})
	}

	sort.Slice(summaries, func(i, j int) bool {
		if summaries[i].FirstBans != summaries[j].FirstBans {
			return summaries[i].FirstBans > summaries[j].FirstBans
		}

		return summaries[i].Bans > summaries[j].Bans
	})

	return summaries
}

func normalizeMapName(name string) string {
	name = strings.ToLower(strings.TrimSpace(name))

	if name == "heaven" {
		return "haven"
	}
	if name == "plummet" {
		return "summit"
	}

	return name
}
