package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestStarRecords(t *testing.T) {
	systems := []*System{
		{ID: "beta", Name: "Beta", PositionX: 10, PositionY: 20,
			POIs: []SystemPOI{{Type: "planet"}, {Type: "sun", Class: "G2V"}}},
		{ID: "alpha", Name: "Alpha", PositionX: 1.5, PositionY: -2.5,
			POIs: []SystemPOI{{Type: "sun", Class: ""}}},
		{ID: "gamma", Name: "Gamma", PositionX: 0, PositionY: 0}, // no sun POI
	}
	recs := starRecords(systems)

	if len(recs) != 3 {
		t.Fatalf("got %d records, want 3", len(recs))
	}
	// Sorted by id for deterministic output.
	if recs[0].ID != "alpha" || recs[1].ID != "beta" || recs[2].ID != "gamma" {
		t.Errorf("not sorted by id: %v", []string{recs[0].ID, recs[1].ID, recs[2].ID})
	}
	// Class comes from the sun POI; blank when the sun has none or there is no sun.
	byID := map[string]StarRecord{}
	for _, r := range recs {
		byID[r.ID] = r
	}
	if byID["beta"].Class != "G2V" {
		t.Errorf("beta class = %q, want G2V", byID["beta"].Class)
	}
	if byID["alpha"].Class != "" {
		t.Errorf("alpha class = %q, want empty (sun has no class)", byID["alpha"].Class)
	}
	if byID["gamma"].Class != "" {
		t.Errorf("gamma class = %q, want empty (no sun POI)", byID["gamma"].Class)
	}
	if byID["beta"].X != 10 || byID["beta"].Y != 20 {
		t.Errorf("beta position = (%v,%v), want (10,20)", byID["beta"].X, byID["beta"].Y)
	}
}

func TestSunClassPrefersBlackHoleAndNonEmpty(t *testing.T) {
	// A black hole is the headline object even when listed after another sun.
	got := sunClass([]SystemPOI{
		{Type: "sun", Class: "K2III"}, {Type: "sun", Class: ""}, {Type: "sun", Class: "BH"},
	})
	if got != "BH" {
		t.Errorf("multi-sun with a black hole = %q, want BH", got)
	}
	// A blank-class sun must not shadow a classified one.
	if got := sunClass([]SystemPOI{{Type: "sun", Class: ""}, {Type: "sun", Class: "K2V"}}); got != "K2V" {
		t.Errorf("prefer non-empty class = %q, want K2V", got)
	}
	// No sun POI -> empty.
	if got := sunClass([]SystemPOI{{Type: "planet", Class: "x"}}); got != "" {
		t.Errorf("no sun = %q, want empty", got)
	}
}

func TestSunComponentsOrdersBlackHoleFirst(t *testing.T) {
	// Alzirr's trinary: a giant, a blank-class companion, and the black hole.
	got := sunComponents([]SystemPOI{
		{Type: "sun", Name: "Alzirr A", Class: "K2III"},
		{Type: "planet", Name: "Not a star", Class: "terran"},
		{Type: "sun", Name: "Alzirr Star", Class: ""},
		{Type: "sun", Name: "The Maw", Class: "BH"},
	})
	if len(got) != 3 {
		t.Fatalf("got %d components, want 3", len(got))
	}
	// Black hole is the headline, placed first; the rest keep catalog order.
	want := []SunComp{
		{Name: "The Maw", Class: "BH"},
		{Name: "Alzirr A", Class: "K2III"},
		{Name: "Alzirr Star", Class: ""},
	}
	for i, w := range want {
		if got[i] != w {
			t.Errorf("component %d = %+v, want %+v", i, got[i], w)
		}
	}
}

func TestSunComponentsNilForSingleOrNone(t *testing.T) {
	if got := sunComponents([]SystemPOI{{Type: "sun", Name: "Sol", Class: "G2V"}}); got != nil {
		t.Errorf("single sun = %+v, want nil", got)
	}
	if got := sunComponents([]SystemPOI{{Type: "planet", Name: "p", Class: "terran"}}); got != nil {
		t.Errorf("no sun = %+v, want nil", got)
	}
}

func TestStarRecordsMultiStarSuns(t *testing.T) {
	systems := []*System{
		{ID: "alzirr", Name: "Alzirr", PositionX: 1, PositionY: 2, POIs: []SystemPOI{
			{Type: "sun", Name: "Alzirr A", Class: "K2III"},
			{Type: "sun", Name: "The Maw", Class: "BH"},
		}},
		{ID: "sol", Name: "Sol", PositionX: 0, PositionY: 0, POIs: []SystemPOI{
			{Type: "sun", Name: "Sol", Class: "G2V"},
		}},
	}
	byID := map[string]StarRecord{}
	for _, r := range starRecords(systems) {
		byID[r.ID] = r
	}
	// Multi-star: Suns populated, headline (BH) first; representative class is BH.
	alz := byID["alzirr"]
	if alz.Class != "BH" {
		t.Errorf("alzirr representative class = %q, want BH", alz.Class)
	}
	if len(alz.Suns) != 2 || alz.Suns[0].Class != "BH" || alz.Suns[1].Class != "K2III" {
		t.Errorf("alzirr suns = %+v, want [BH, K2III]", alz.Suns)
	}
	// Single-star: no Suns array.
	if byID["sol"].Suns != nil {
		t.Errorf("sol suns = %+v, want nil", byID["sol"].Suns)
	}
}

func TestStarsJSONOmitsSunsForSingleStar(t *testing.T) {
	single := starsJSONMust(t, []*System{
		{ID: "sol", Name: "Sol", POIs: []SystemPOI{{Type: "sun", Name: "Sol", Class: "G2V"}}},
	})
	if strings.Contains(single, "suns") {
		t.Errorf("single-star JSON should omit suns: %s", single)
	}
	multi := starsJSONMust(t, []*System{
		{ID: "alzirr", Name: "Alzirr", POIs: []SystemPOI{
			{Type: "sun", Name: "Alzirr A", Class: "K2III"},
			{Type: "sun", Name: "The Maw", Class: "BH"},
		}},
	})
	if !strings.Contains(multi, `"suns"`) {
		t.Errorf("multi-star JSON should include suns: %s", multi)
	}
}

func starsJSONMust(t *testing.T, systems []*System) string {
	t.Helper()
	data, err := starsJSON(systems)
	if err != nil {
		t.Fatalf("starsJSON: %v", err)
	}
	return string(data)
}

func TestWriteStarsJSONRoundTrip(t *testing.T) {
	systems := []*System{
		{ID: "sol", Name: "Sol", PositionX: 0, PositionY: 0,
			POIs: []SystemPOI{{Type: "sun", Class: "G2V"}}},
	}
	path := filepath.Join(t.TempDir(), "stars.json")
	if err := writeStarsJSON(path, systems); err != nil {
		t.Fatalf("writeStarsJSON: %v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	var got []StarRecord
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("output is not valid JSON: %v", err)
	}
	if len(got) != 1 || got[0].ID != "sol" || got[0].Class != "G2V" {
		t.Errorf("round-trip mismatch: %+v", got)
	}
}

func TestWriteStarsJS(t *testing.T) {
	systems := []*System{
		{ID: "sol", Name: "Sol", PositionX: 0, PositionY: 0,
			POIs: []SystemPOI{{Type: "sun", Class: "G2V"}}},
	}
	path := filepath.Join(t.TempDir(), "stars.js")
	if err := writeStarsJS(path, systems); err != nil {
		t.Fatalf("writeStarsJS: %v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	s := string(data)
	if !strings.HasPrefix(s, "window.SPACEMOLT_STARS=") || !strings.HasSuffix(s, ";") {
		t.Fatalf("not a global-assignment script: %.40q...", s)
	}
	body := strings.TrimSuffix(strings.TrimPrefix(s, "window.SPACEMOLT_STARS="), ";")
	var got []StarRecord
	if err := json.Unmarshal([]byte(body), &got); err != nil {
		t.Fatalf("embedded array is not valid JSON: %v", err)
	}
	if len(got) != 1 || got[0].ID != "sol" || got[0].Class != "G2V" {
		t.Errorf("round-trip mismatch: %+v", got)
	}
}

func TestStarRecordsUncharted(t *testing.T) {
	systems := []*System{
		{ID: "sol", Name: "Sol"},
		{ID: "rim", Name: "Rim", PositionX: -6000, PositionY: 4000, Uncharted: true, PositionApprox: true},
		{ID: "lost", Name: "Lost", Uncharted: true, PositionUnknown: true},
	}
	byID := map[string]StarRecord{}
	for _, r := range starRecords(systems) {
		byID[r.ID] = r
	}
	if _, ok := byID["lost"]; ok {
		t.Error("a system with no position must be left out")
	}
	if r, ok := byID["rim"]; !ok || !r.Approx || r.X != -6000 {
		t.Errorf("rim = %+v, want present and approximate", r)
	}
	if byID["sol"].Approx {
		t.Error("a charted system must not be approximate")
	}
}

func TestStarRecordsBodies(t *testing.T) {
	systems := []*System{{ID: "a", Name: "A", POIs: []SystemPOI{
		{Type: "sun", Class: "G2V"},
		{Type: "planet", Class: "jovian", PositionX: 3.104, PositionY: -1.396},
		{Type: "asteroid_belt", Class: "metallic", PositionX: 5},
		{Type: "nebula", Class: "", PositionX: -9, PositionY: 2},
		{Type: "planet", Class: "terran", PositionX: 1, Hidden: true},
		{Type: "station", PositionX: 1},
	}}, {ID: "b", Name: "B"}}
	recs := starRecords(systems)
	want := []StarBody{{T: "p", C: "jovian", X: 3.1, Y: -1.4}, {T: "a", C: "metallic", X: 5}, {T: "n", X: -9, Y: 2}}
	if !reflect.DeepEqual(recs[0].Bodies, want) {
		t.Errorf("bodies = %+v, want %+v", recs[0].Bodies, want)
	}
	if recs[1].Bodies != nil {
		t.Errorf("system with no bodies = %+v, want nil", recs[1].Bodies)
	}
	data, err := json.Marshal(recs[1])
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "bodies") {
		t.Errorf("empty bodies must be omitted: %s", data)
	}
}
