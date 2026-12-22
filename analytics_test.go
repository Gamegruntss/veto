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
			Maps:  Draftable{Name: "split", Type: "map"},
			Teams: Drafter{ID: "97"},
		},
		{
			Type:  "ban",
			Maps:  Draftable{Name: "lotus", Type: "map"},
			Teams: Drafter{ID: "337"},
		},
		{
			Type:  "pick",
			Maps:  Draftable{Name: "haven", Type: "map"},
			Teams: Drafter{ID: "97"},
		},
		{
			Type:  "pick",
			Maps:  Draftable{Name: "attacker", Type: "side"},
			Teams: Drafter{ID: "97"},
		},
		{
			Type:  "ban",
			Maps:  Draftable{Name: "bind", Type: "map"},
			Teams: Drafter{ID: "97"},
		},
	}

	vetoStats := make(map[string]VetoStats)
	processDraftActions(actions, "97", vetoStats)
	expected := map[string]VetoStats{
		"split": {Picks: 0, Bans: 1, FirstBans: 1},
		"haven": {Picks: 1, Bans: 0, FirstBans: 0},
		"bind":  {Picks: 0, Bans: 1, FirstBans: 0},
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
		"heaven":     "haven",
		"plummet":    "summit",
		"  BREEZE  ": "breeze",
		"lotus":      "lotus",
	}

	for input, want := range expected {
		got := normalizeMapName(input)

		if got != want {
			t.Errorf("input %q: expected %q, got %q", input, want, got)
		}
	}
}
