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
