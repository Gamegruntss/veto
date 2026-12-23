package main

import (
	"fmt"
	"strings"
)

// displayMapSummaries prints formatted map statistics.
func displayMapSummaries(summaries []MapSummary, teamName string) {
	fmt.Printf("%s - 2026 Map Statistics\n", teamName)
	fmt.Println("")
	fmt.Printf("%-12s %8s %8s %8s %10s\n",
		"Map", "Played", "Wins", "Losses", "Win Rate")

	for _, valMap := range summaries {
		fmt.Printf("%-12s %8d %8d %8d %9.2f%%\n",
			valMap.Name, valMap.Played, valMap.Wins, valMap.Losses, valMap.WinRate)
	}
	fmt.Println()
}

// displaySeriesDetails prints series information and draft actions.
func displaySeriesDetails(state SeriesState, seriesID string, teamID string, teamName string) {
	opponent := "Unknown"

	for _, team := range state.Teams {
		if team.ID != teamID {
			opponent = team.Name
			break
		}
	}

	fmt.Printf("%s vs %s\n", teamName, opponent)

	fmt.Printf("Series ID: %s\n", seriesID)
	fmt.Printf("Valid: %t\n", state.Valid)
	fmt.Printf("Finished: %t\n\n", state.Finished)

	for _, draft := range state.Draft {
		fmt.Printf("%s = Team %s: %s %s\n", draft.SequenceNumber, draft.Teams.ID, draft.Type, draft.Maps.Name)
	}
	fmt.Println()
}

func displayVetoSummaries(summaries []VetoSummary, teamName string) {
	fmt.Printf("%s - 2026 Veto Statistics\n", teamName)
	fmt.Println("")
	fmt.Printf("%-12s %8s %8s %8s\n",
		"Map", "Picked", "Ban", "First Ban")

	for _, valMap := range summaries {
		fmt.Printf("%-12s %8d %8d %8d\n",
			valMap.Name, valMap.Picks, valMap.Bans, valMap.FirstBans)
	}
	fmt.Println()
}

func displayCompSummaries(summaries []CompositionSummary, teamName string) {
	fmt.Printf("%s - 2026 Composition Statistics\n\n", teamName)
	fmt.Printf("%-12s %-45s %8s %8s %8s %10s\n",
		"Map", "Composition", "Played", "Wins", "Losses", "Win Rate")

	for _, summary := range summaries {
		fmt.Printf("%-12s %-45s %8d %8d %8d %9.2f%%\n",
			summary.MapName,
			strings.Join(summary.Agents[:], ", "),
			summary.Played,
			summary.Wins,
			summary.Losses,
			summary.WinRate)
	}
	fmt.Println()
}
