package combatsim

import (
	"maps"
	"path/filepath"
	"slices"
	"testing"
)

var currentLogs = []string{
	"65cfc8296e88b0ac161e16ebf9c14c8f",
	"b60c0cd25f8db3355e7d1f063f814ff6",
	"arena/f48be554cd98662fe4f92a4ca2ce4ffa",
	"arena/9d805a6b4f9d5451380e9aedac71e81d",
	"arena/4748f67283f69cb5eff40537efc71611",
	"arena/27c37d70c889a0c6d16394d53f3da959",
	"arena/4af13bdda242a5cc3443fd0559805562",
}

const replayPassRate = 0.95

func TestReplayCurrentLogs(t *testing.T) {
	r := mustRules(t, "2026-12-17")
	cat := mustCatalog(t, r.CatalogID)
	total := NewReplayReport()
	for _, id := range currentLogs {
		rep, err := ReplayLog(filepath.Join("..", "..", "data", "battles", id+".raw.json"), cat, r)
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("%-40s %d/%d within 1", id, rep.Within1, rep.Covered)
		total.Add(rep)
	}
	for _, k := range slices.Sorted(maps.Keys(total.ByMechanic)) {
		t.Logf("  %-18s %v", k, total.ByMechanic[k])
	}
	t.Logf("total damage: predicted %d, logged %d", total.PredictedTotal, total.LoggedTotal)
	t.Logf("excluded: %v", total.Excluded)
	for i, m := range total.Misses {
		if i == 60 {
			break
		}
		t.Log("miss ", m)
	}
	t.Logf("reflected hits exact: %d of %d", total.Reflected[0], total.Reflected[1])
	if total.Reflected[1] < 200 || total.Reflected[0] < total.Reflected[1]*95/100 {
		t.Errorf("reflected hits: %d of %d exact, want 95%% of at least 200", total.Reflected[0], total.Reflected[1])
	}
	if total.Covered < 500 {
		t.Errorf("only %d volleys covered, want at least 500", total.Covered)
	}
	if rate := float64(total.Within1) / float64(total.Covered); rate < replayPassRate {
		t.Errorf("%.1f%% of volleys within 1 point, want %.0f%%", rate*100, replayPassRate*100)
	}
}
