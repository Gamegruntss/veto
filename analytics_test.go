package main

import "testing"

func TestBuildMapSummaries(t *testing.T) {
	testStats := make(map[string]MapStats)
	testStats["Haven"] = MapStats{6, 4}
	testStats["Split"] = MapStats{10, 3}
	testStats["Fracture"] = MapStats{4, 8}

	summaries := buildMapSummaries(testStats)

	if len(summaries) != 3 {
		t.Fatalf("expected 3 summaries, got %d", len(summaries))
	}

	if summaries[0].Name != "Split" {
		t.Fatalf("fail: expected Split but got %s", summaries[0].Name)
	}
	if summaries[1].Name != "Fracture" {
		t.Fatalf("fail: expected Fracture but got %s", summaries[1].Name)
	}
	if summaries[2].Name != "Haven" {
		t.Fatalf("fail: expected Haven but got %s", summaries[2].Name)
	}

	if summaries[2].WinRate != 60.0 {
		t.Errorf("expected win rate of 60, got %f", summaries[2].WinRate)
	}
}

func TestProcessDraftActions(t *testing.T) {
	actions := []DraftActions{
		{
			Type:  "ban",
			Maps:  Draftable{Name: "Split", Type: "map"},
			Teams: Drafter{ID: "97"},
		},
		{
			Type:  "ban",
			Maps:  Draftable{Name: "Lotus", Type: "map"},
			Teams: Drafter{ID: "337"},
		},
		{
			Type:  "pick",
			Maps:  Draftable{Name: "Haven", Type: "map"},
			Teams: Drafter{ID: "97"},
		},
		{
			Type:  "pick",
			Maps:  Draftable{Name: "attacker", Type: "side"},
			Teams: Drafter{ID: "97"},
		},
		{
			Type:  "ban",
			Maps:  Draftable{Name: "Bind", Type: "map"},
			Teams: Drafter{ID: "97"},
		},
	}

	vetoStats := make(map[string]VetoStats)
	processDraftActions(actions, "97", vetoStats)
	expected := map[string]VetoStats{
		"Split": {Picks: 0, Bans: 1, FirstBans: 1},
		"Haven": {Picks: 1, Bans: 0, FirstBans: 0},
		"Bind":  {Picks: 0, Bans: 1, FirstBans: 0},
	}

	for name, want := range expected {
		if got := vetoStats[name]; got != want {
			t.Errorf("%s: expected %+v, got %+v", name, want, got)
		}
	}

	if len(vetoStats) != len(expected) {
		t.Errorf("expected %d maps, got %d", len(expected), len(vetoStats))
	}

}

func TestNormalizeMapName(t *testing.T) {
	expected := map[string]string{
		"heaven":     "Haven",
		"plummet":    "Summit",
		"  BREEZE  ": "Breeze",
		"lotus":      "Lotus",
	}

	for input, want := range expected {
		got := normalizeMapName(input)

		if got != want {
			t.Errorf("input %q: expected %q, got %q", input, want, got)
		}
	}
}

func TestBuildAgentComposition(t *testing.T) {
	players := []Player{
		{Username: "brawk", Agent: Character{Name: "sova"}},
		{Username: "Ethan", Agent: Character{Name: "omen"}},
		{Username: "mada", Agent: Character{Name: "jett"}},
		{Username: "skuba", Agent: Character{Name: "cypher"}},
		{Username: "keiko", Agent: Character{Name: "breach"}},
	}

	expected := Composition{"Breach", "Cypher", "Jett", "Omen", "Sova"}

	got, valid := buildAgentComposition(players)

	if !valid {
		t.Fatal("expected a valid composition")
	}

	if got != expected {
		t.Errorf("expected %v, got %v", expected, got)
	}

	// Incomplete composition
	if _, valid := buildAgentComposition(players[:4]); valid {
		t.Error("expected incomplete composition to be rejected")
	}

	// Duplicate agent
	players[4].Agent.Name = "Sova"

	if _, valid := buildAgentComposition(players); valid {
		t.Error("expected duplicate agent to be rejected")
	}

	// Empty agent
	players[4].Agent.Name = ""

	if _, valid := buildAgentComposition(players); valid {
		t.Error("expected empty agent to be rejected")
	}
}
