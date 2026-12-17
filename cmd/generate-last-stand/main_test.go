package main

import (
	"path/filepath"
	"testing"

	"github.com/rsned/spacemolt-kb/pkg/combatsim"
)

const testData = "../../data/combat-sim"

// quick keeps test simulations small.
var quick = crossOpts{Battles: 15, NMax: 2000, MaxTicks: 2000}

func testRules(t *testing.T, id string) (*combatsim.Rules, *combatsim.Catalog) {
	t.Helper()
	r, cat, err := loadRules(testData, id)
	if err != nil {
		t.Fatal(err)
	}
	return r, cat
}

func TestBuildMatrixSubset(t *testing.T) {
	r, cat := testRules(t, "2026-12-17")
	m, unrated, err := BuildMatrix(cat, r, []string{"axiom", opusMagnaID, "counterexample"}, quick)
	if err != nil {
		t.Fatal(err)
	}
	if len(m.Rows) != 2 || unrated["counterexample"] == "" {
		t.Fatalf("got %d rows, unrated %v; want 2 rows and counterexample unrated", len(m.Rows), unrated)
	}
	axiom, _ := m.cell("axiom", "prospect")
	opus, _ := m.cell(opusMagnaID, "prospect")
	if axiom == 0 || axiom >= opus {
		t.Errorf("axiom N=%d should be finite and below Opus Magna's %d", axiom, opus)
	}
	if len(m.Columns) != 5 {
		t.Fatalf("got %d columns, want 5", len(m.Columns))
	}
	for i, c := range m.Columns {
		if c.ID != starterColumnIDs()[i] || c.Name == "" || c.Empire == "" || c.Weapon == "" || c.DamageType != "energy" || c.Hull == 0 {
			t.Errorf("column %d is incomplete: %+v", i, c)
		}
	}
	// +8% and +3% of a 10-damage laser round away; nobody else has a damage bonus.
	for _, c := range m.Columns {
		if want := c.ID == "shard" || c.ID == "theoria"; c.BonusLost != want {
			t.Errorf("%s bonus lost = %v, want %v", c.ID, c.BonusLost, want)
		}
	}
}

// TestEnergyWallFitsAreLegal checks the invented fits against what the hull
// can hold.
func TestEnergyWallFitsAreLegal(t *testing.T) {
	_, cat := testRules(t, "2026-12-17")
	hull := cat.Ships[opusMagnaID]
	for _, id := range []string{"energy_wall_opus", "energy_wall_opus_veteran"} {
		fit, err := combatsim.LoadFit(filepath.Join(testData, "fits", id+".json"))
		if err != nil {
			t.Fatal(err)
		}
		slots := map[string]int{}
		cpu, power, cpuCap, powerCap := 0, 0, hull.CPUCapacity, hull.PowerCapacity
		for _, m := range fit.Modules {
			it := cat.Items[m]
			if it == nil {
				t.Fatalf("%s: unknown module %s", id, m)
			}
			slots[it.Slot]++
			cpu += it.CPUUsage
			power += it.PowerUsage
			if m == "quantum_computer_core" {
				cpuCap += 20
			}
		}
		if slots["weapon"] > hull.WeaponSlots || slots["defense"] > hull.DefenseSlots || slots["utility"] > hull.UtilitySlots {
			t.Errorf("%s: slots %v do not fit", id, slots)
		}
		if cpu > cpuCap || power > powerCap {
			t.Errorf("%s: uses CPU %d of %d, power %d of %d", id, cpu, cpuCap, power, powerCap)
		}
	}
}
