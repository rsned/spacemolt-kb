package main

import (
	"maps"
	"math/rand/v2"
	"os"
	"reflect"
	"slices"
	"testing"

	"github.com/rsned/spacemolt-kb/pkg/combatsim"
)

func septemberRun(t *testing.T) *Run {
	t.Helper()
	runs, err := LoadRuns(testData + "/runs")
	if err != nil {
		t.Fatal(err)
	}
	if len(runs) == 0 || runs[0].ID != "2026-09-02" {
		t.Fatal("the September run is not the oldest saved run")
	}
	return runs[0]
}

func TestSeptemberRunMatchesPublished(t *testing.T) {
	run := septemberRun(t)
	if len(run.Matrix.Rows) != 305 {
		t.Errorf("got %d hulls, want 305", len(run.Matrix.Rows))
	}
	want := map[string]int{"shard": 32, "prospect": 41, "cobble": 56, "theoria": 41, "threshold": 80}
	if got := cellNs(run.Matrix.row(opusMagnaID)); !maps.Equal(got, want) {
		t.Errorf("Opus Magna = %v, want %v", got, want)
	}
	want = map[string]int{"shard": 49, "prospect": 84, "cobble": 69, "theoria": 81, "threshold": 124}
	if len(run.HighEnd) != 1 || !maps.Equal(run.HighEnd[0].N, want) {
		t.Errorf("high end = %v, want %v", run.HighEnd, want)
	}
	multi := &MultiOpusData{N1: 39, Rows: []MultiOpusRow{{2, 60, 66}, {3, 78, 94}, {4, 93, 121}}}
	if !reflect.DeepEqual(run.MultiOpus, multi) {
		t.Errorf("multi-Opus = %+v, want %+v", run.MultiOpus, multi)
	}
}

// TestSeptemberEngineStillReproduces reruns the original simulator and checks
// it still gives the saved September numbers, win-rate curves included. Every
// 25th hull by default; LAST_STAND_FULL=1 checks all of them.
func TestSeptemberEngineStillReproduces(t *testing.T) {
	run := septemberRun(t)
	cat, err := loadCatalog(testData, run.CatalogID)
	if err != nil {
		t.Fatal(err)
	}
	cal, err := combatsim.LoadCalibration(testData + "/calibration.json")
	if err != nil {
		t.Fatal(err)
	}
	step := 25
	if os.Getenv("LAST_STAND_FULL") != "" {
		step = 1
	}
	var rows []*Row
	for i := 0; i < len(run.Matrix.Rows); i += step {
		rows = append(rows, &run.Matrix.Rows[i])
	}
	parallel(len(rows), func(i int) {
		row := rows[i]
		def, err := combatsim.ResolveHull(row.ShipID, cat, true)
		if err != nil {
			t.Errorf("%s: %v", row.ShipID, err)
			return
		}
		for id, want := range row.Cells {
			att, err := combatsim.ResolveHull(id, cat, false)
			if err != nil {
				t.Errorf("%s: %v", id, err)
				return
			}
			c := combatsim.Crossover(att, def, cal, run.NMax, run.Battles, defaultMaxTicks, cellSeed(row.ShipID, id))
			if c.N != want.N || c.MedianKills != want.MedianKills || !slices.Equal(c.Curve, want.Curve) {
				t.Errorf("%s vs %s: N=%d kills=%d, saved N=%d kills=%d", row.ShipID, id, c.N, c.MedianKills, want.N, want.MedianKills)
			}
		}
	})
}

func TestSaveRunRefusesOverwrite(t *testing.T) {
	dir := t.TempDir()
	first := &Run{ID: "2026-01-02", GameVersion: "v1"}
	if err := SaveRun(dir, first, false); err != nil {
		t.Fatal(err)
	}
	second := &Run{ID: "2026-01-02", GameVersion: "v2"}
	if err := SaveRun(dir, second, false); err == nil {
		t.Fatal("overwrote a saved run without -replace")
	}
	if runs, _ := LoadRuns(dir); len(runs) != 1 || runs[0].GameVersion != "v1" {
		t.Fatal("the refused save still changed the file")
	}
	if err := SaveRun(dir, second, true); err != nil {
		t.Fatal(err)
	}
	if err := SaveRun(dir, &Run{ID: "2025-12-31"}, false); err != nil {
		t.Fatal(err)
	}
	runs, err := LoadRuns(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(runs) != 2 || runs[0].ID != "2025-12-31" || runs[1].GameVersion != "v2" {
		t.Fatalf("runs out of order or not replaced: %+v", runs)
	}
}

// TestSeedIsStable pins the seed a cell gets: changing it would change every
// number on the page.
func TestSeedIsStable(t *testing.T) {
	a, b := cellSeed("opus_magna", "shard"), cellSeed("shard", "opus_magna")
	if a == b {
		t.Fatal("seed ignores which side is which")
	}
	if rand.New(rand.NewPCG(a, 0)).Uint64() != rand.New(rand.NewPCG(cellSeed("opus_magna", "shard"), 0)).Uint64() {
		t.Fatal("seed is not deterministic")
	}
}
