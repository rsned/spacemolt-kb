package main

import (
	"reflect"
	"strings"
	"testing"
)

func TestExtraStats(t *testing.T) {
	type decoded struct {
		Damage int `json:"damage,omitempty"`
	}
	raw := map[string]any{
		"id":                      "boarding_pod",
		"damage":                  float64(12),
		"marine_combat_bonus_pct": float64(15),
		"latch_strength":          float64(3),
		"repair_item":             "hull_plate",
		"is_recycler":             true,
		"disguised":               false,
		"webify_strength":         float64(0),
		"combat_effects":          map[string]any{"x": float64(1)},
		"logistics":               []any{"a"},
	}
	got := extraStats(raw, jsonTags(reflect.TypeFor[decoded]()))
	want := []ExtraStat{
		{"Is Recycler", "Yes"},
		{"Latch Strength", "3"},
		{"Marine Combat Bonus", "15%"},
		{"Repair Item", "Hull Plate"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("extraStats = %v, want %v", got, want)
	}
}

func TestMineStatsHTML(t *testing.T) {
	row := func(label, val string) string { return label + "=" + val + ";" }
	got := mineStatsHTML(map[string]any{
		"damage": float64(300), "damage_type": "em", "concealment": float64(0),
		"chance_pct": 1.5, "weapon_lock_ticks": float64(3), "tracking": true,
		"fallout_ticks": float64(4),
	}, row)
	for _, want := range []string{
		"Blast Damage=300 Em (a near miss deals 20% to 50%);",
		"Detonation Chance=1.5% per battle tick;",
		"Concealment=0 (every ship sees it);",
		"Weapon Lock=3 ticks;",
		"Tracking=Hits the largest hull in the battle;",
		"Fallout Ticks=4;",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("mine stats missing %q in %q", want, got)
		}
	}
	if mineStatsHTML(nil, row) != "" {
		t.Error("no mine block should render nothing")
	}
}
