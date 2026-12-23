package main

import (
	"fmt"
	"slices"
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

type Composition [5]string

type CompositionSummary struct {
	MapName string
	Agents  Composition
	MapStats
	Played  int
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
func processSeriesGames(games []Game, teamID string, mapStats map[string]MapStats, compStats map[string]map[Composition]MapStats, print bool) {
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

		if print {
			fmt.Printf("%s: NRG %s %d-%d\n", mapName, nrgStatus, nrgScore, otherScore)
		}
		buildCompStats(game, mapName, "97", nrgWin, compStats)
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
		return "Haven"
	}
	if name == "plummet" {
		return "Summit"
	}

	return strings.ToUpper(name[:1]) + name[1:]
}

func buildCompStats(game Game, mapName string, teamID string, win bool, compStats map[string]map[Composition]MapStats) {
	for _, team := range game.Teams {
		if team.ID == teamID {
			comp, valid := buildAgentComposition(team.Players)
			if !valid {
				continue
			}
			if compStats[mapName] == nil {
				compStats[mapName] = make(map[Composition]MapStats)
			}
			compstat := compStats[mapName][comp]
			if win {
				compstat.Wins++
			} else {
				compstat.Losses++
			}
			compStats[mapName][comp] = compstat
		}
	}
}

func buildAgentComposition(rawComp []Player) (Composition, bool) {
	var comp Composition
	valid := true
	for idx, player := range rawComp {
		if strings.TrimSpace(player.Username) == "" || strings.TrimSpace(player.Agent.Name) == "" || slices.Contains(comp[:], player.Agent.Name) {
			valid = false
			continue
		}
		comp[idx] = strings.ToUpper(player.Agent.Name[:1]) + player.Agent.Name[1:]
	}
	sort.Strings(comp[:])

	if comp[0] == "" {
		valid = false
	}

	return comp, valid
}

func buildCompositionSummaries(compStats map[string]map[Composition]MapStats) []CompositionSummary {
	var summaries []CompositionSummary

	for mapName, composition := range compStats {
		for comp, mapStat := range composition {
			played := mapStat.Wins + mapStat.Losses
			if played == 0 {
				continue
			}
			winRate := float64(mapStat.Wins) / float64(played) * 100
			summaries = append(summaries, CompositionSummary{
				mapName,
				comp,
				mapStat,
				played,
				winRate,
			})
		}

	}

	sort.Slice(summaries, func(i, j int) bool {
		if summaries[i].MapName != summaries[j].MapName {
			return summaries[i].MapName < summaries[j].MapName
		}

		return summaries[i].Played > summaries[j].Played
	})

	return summaries
}

func calculateCompCoverage(mapStats map[string]MapStats, summaries []CompositionSummary) (int, int) {
	totalMapStat := 0
	totalCompStat := 0
	for _, mapStat := range mapStats {
		totalMapStat += mapStat.Wins + mapStat.Losses
	}

	for _, summary := range summaries {
		totalCompStat += summary.Played
	}
	return totalCompStat, totalMapStat
}
