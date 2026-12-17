package main

import (
	"math"
	"strings"
	"testing"
)

func testRow(id string, n int) Row {
	return Row{ShipID: id, Name: hullTitle(id), Tier: 1, Cells: map[string]*CellResult{"shard": {N: n}}}
}

func testRunPair() (base, cur *Run) {
	base = &Run{ID: "2026-01-01", Matrix: Matrix{Rows: []Row{testRow("kept", 10), testRow("sunk", 4), testRow("opened", 0), testRow("walled", 7), testRow("lost", 5)}}, Unrated: map[string]string{"mixed": "why"}}
	cur = &Run{ID: "2026-04-01", Matrix: Matrix{Rows: []Row{testRow("kept", 12), testRow("fresh", 3), testRow("opened", 90), testRow("walled", 0), testRow("mixed", 8)}}, Unrated: map[string]string{"lost": "why"}}
	eleven := 11
	cur.Steps = map[string]map[string]map[string]Breakdown{"2026-01-01": {"kept": {"shard": {Fixes: &eleven}}}}
	return base, cur
}

func TestCompareStates(t *testing.T) {
	base, cur := testRunPair()
	got := map[string]HullChange{}
	for _, h := range CompareRuns(base, cur) {
		got[h.ShipID] = h
	}
	if len(got) != 7 {
		t.Fatalf("got %d hulls, want 7", len(got))
	}
	if a, b := got["mixed"].State, got["lost"].State; a != StateUnratedThen || b != StateUnratedNow {
		t.Errorf("hulls that existed all along = %q and %q", a, b)
	}
	if h := got["kept"]; h.State != StateBoth || h.Was["shard"] != 10 || h.Now["shard"] != 12 || *h.Steps["shard"].Fixes != 11 || h.Steps["shard"].Ships != nil {
		t.Errorf("kept = %+v", h)
	}
	if h := got["fresh"]; h.State != StateNew || h.Was != nil || h.Now["shard"] != 3 {
		t.Errorf("fresh = %+v", h)
	}
	if h := got["sunk"]; h.State != StateGone || h.Now != nil || h.Was["shard"] != 4 {
		t.Errorf("sunk = %+v", h)
	}
	if tr := trend(got["opened"]); !math.IsInf(tr, -1) {
		t.Errorf("∞ to 90 trend = %v, want -Inf", tr)
	}
	if tr := trend(got["walled"]); !math.IsInf(tr, 1) {
		t.Errorf("7 to ∞ trend = %v, want +Inf", tr)
	}
	trends := map[string]int{}
	for _, h := range newChangeSet(base, cur).Hulls {
		trends[h.Name] = h.Trend
	}
	if trends["Kept"] != 1 || trends["Opened"] != -1 || trends["Walled"] != 1 || trends["Fresh"] != 0 || trends["Sunk"] != 0 {
		t.Errorf("filter trends = %v", trends)
	}
	s := summarize(CompareRuns(base, cur))
	for _, want := range []string{"Of 3 hulls rated both times, 2 now take a bigger swarm, 1 a smaller one, and 0 the same", "1 are new to the game", "1 existed before but could not be rated then", "1 can no longer be rated", "1 are no longer in the game"} {
		if !strings.Contains(s, want) {
			t.Errorf("summary %q lacks %q", s, want)
		}
	}
}
