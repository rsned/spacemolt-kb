package main

import (
	"strings"
	"testing"
	"time"
)

func TestRender(t *testing.T) {
	d := data{
		Stations: []station{
			{BaseID: "b1", Name: "Blood Forge Smelting Works", System: "Blood Forge", Role: "foundry", RoleTier: 2, CapturedAt: "2026-12-11T00:00:00Z",
				Mods: []modifier{
					{Category: "Smelting", ExtraOutputPct: 6, LaborPct: -30, Sources: []string{"role", "anchor"}},
					{Category: "Machining", ExtraOutputPct: 4, LaborPct: -30, Sources: []string{"role"}},
					{Category: "Cooking", LaborPct: 30, Sources: []string{"role"}},
					{Category: "Hydroponic Farming", LaborPct: 10, SpeedPct: -25, Sources: []string{"anchor"}},
				}},
			{BaseID: "b2", Name: "Plain Dock", System: "Nowhere", CapturedAt: "2026-12-19T00:00:00Z"},
		},
		POIs: []poiEffects{{POIID: "driftwood_iv", Name: "Driftwood IV", System: "Driftwood",
			Mods: []modifier{{Category: "Ice Melting", ExtraOutputPct: 2}}}},
	}
	got := render(d, time.Date(2026, 12, 19, 0, 0, 0, 0, time.UTC))
	for _, want := range []string{
		"title: Station Specializations",
		"2 stations read, 1 with a\n  role, 5 categories, latest reading 2026-12-19.",
		"| Machining | 1 | +4% | -30% | — | foundry |",
		"| Cooking | 1 | — | — | — | — |",
		"| foundry | 2 |  | 1 | Machining +4% output, -30% labor; Smelting ≈ +6% output, -30% labor | Cooking +30% labor |",
		"| Hydroponic Farming | anchor | +10% labor, -25% speed | 1 |",
		"| Driftwood IV | Driftwood | Ice Melting +2% output |",
		"| Plain Dock | Nowhere | — | none | 2026-12-19 |",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in:\n%s", want, got)
		}
	}
}
