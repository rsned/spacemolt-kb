package combatsim

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const testDataDir = "../../data/combat-sim"

func rulesPath(id string) string { return filepath.Join(testDataDir, "rules", id+".json") }

func mustRules(t testing.TB, id string) *Rules {
	t.Helper()
	r, err := LoadRules(rulesPath(id))
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func mustCatalog(t testing.TB, id string) *Catalog {
	t.Helper()
	c, err := LoadCatalog(filepath.Join(testDataDir, "catalogs", id))
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestLoadRules(t *testing.T) {
	sep, dec := mustRules(t, "2026-09-02"), mustRules(t, "2026-12-17")
	for _, tc := range []struct {
		r                  *Rules
		energy             float64
		hitRoll, stack     string
		crimson, voidborns int
		catalog            string
	}{
		{sep, 0.75, "ship", "sum", 0, 0, "2026-08-27"},
		{dec, 0.60, "gun", "max", 8, 12, "2026-12-17"},
	} {
		if got := tc.r.DamageTypes["energy"].ShieldEff; got != tc.energy {
			t.Errorf("%s energy shield eff = %v, want %v", tc.r.ID, got, tc.energy)
		}
		if tc.r.HitRoll != tc.hitRoll || tc.r.FlatStacking != tc.stack {
			t.Errorf("%s hit/stack = %s/%s, want %s/%s", tc.r.ID, tc.r.HitRoll, tc.r.FlatStacking, tc.hitRoll, tc.stack)
		}
		if c, v := tc.r.EmpireBonus["crimson"].DamagePct, tc.r.EmpireBonus["voidborn"].ShieldPct; c != tc.crimson || v != tc.voidborns {
			t.Errorf("%s crimson/voidborn bonus = %d/%d, want %d/%d", tc.r.ID, c, v, tc.crimson, tc.voidborns)
		}
		if tc.r.CatalogID != tc.catalog {
			t.Errorf("%s catalog = %s, want %s", tc.r.ID, tc.r.CatalogID, tc.catalog)
		}
		if got := tc.r.HitChanceByDistance; len(got) != 7 || got[0] != 0.90 || got[6] != 0.12 {
			t.Errorf("%s hit table = %v", tc.r.ID, got)
		}
		if tc.r.DamageTypes["explosive"].DamageMult != 1.5 {
			t.Errorf("%s explosive multiplier = %v, want 1.5", tc.r.ID, tc.r.DamageTypes["explosive"].DamageMult)
		}
	}
	if len(dec.Changes) == 0 || len(dec.Corrections) == 0 {
		t.Error("December rules must list changes and corrections")
	}
	files, err := filepath.Glob(filepath.Join(testDataDir, "rules", "*.json"))
	if err != nil {
		t.Fatal(err)
	}
	latest, err := LatestRules(filepath.Join(testDataDir, "rules"))
	if err != nil {
		t.Fatal(err)
	}
	if want := strings.TrimSuffix(filepath.Base(slices.Max(files)), ".json"); latest.ID != want {
		t.Errorf("LatestRules = %s, want %s", latest.ID, want)
	}
}

func TestRulesRejectsBadInput(t *testing.T) {
	base, err := os.ReadFile(rulesPath("2026-12-17"))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, want string
		edit       func(map[string]any)
	}{
		{"status", "status", func(m map[string]any) { m["changes"].([]any)[0].(map[string]any)["status"] = "guessed" }},
		{"source", "source", func(m map[string]any) { m["changes"].([]any)[0].(map[string]any)["source"] = "" }},
		{"hit roll", "hit_roll", func(m map[string]any) { m["hit_roll"] = "fleet" }},
		{"stacking", "flat_stacking", func(m map[string]any) { m["flat_stacking"] = "avg" }},
		{"damage type", "thermal", func(m map[string]any) { delete(m["damage_types"].(map[string]any), "thermal") }},
		{"mechanic", "reflection", func(m map[string]any) { delete(m["mechanics"].(map[string]any), "reflection") }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var m map[string]any
			if err := json.Unmarshal(base, &m); err != nil {
				t.Fatal(err)
			}
			tc.edit(m)
			raw, err := json.Marshal(m)
			if err != nil {
				t.Fatal(err)
			}
			p := filepath.Join(t.TempDir(), "r.json")
			if err := os.WriteFile(p, raw, 0o600); err != nil {
				t.Fatal(err)
			}
			if _, err := LoadRules(p); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("err = %v, want mention of %q", err, tc.want)
			}
		})
	}
}
