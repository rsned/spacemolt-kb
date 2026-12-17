package combatsim

import (
	"errors"
	"slices"
	"strings"
	"testing"
)

func mustStock(t testing.TB, hull, rules string) *Combatant {
	t.Helper()
	r := mustRules(t, rules)
	c, err := StockCombatant(hull, mustCatalog(t, r.CatalogID), r)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func findGun(t testing.TB, c *Combatant, id string) *Gun {
	t.Helper()
	for i := range c.Guns {
		if c.Guns[i].ID == id {
			return &c.Guns[i]
		}
	}
	t.Fatalf("%s has no %s", c.Name, id)
	return nil
}

func TestStockOpus(t *testing.T) {
	o := mustStock(t, "opus_magna", "2026-12-17")
	if o.MaxHull != 3100 || o.MaxShield != 2472 || o.Repair != 10 || o.Recharge != 25 {
		t.Errorf("hull/shield/repair/recharge = %d/%d/%d/%d, want 3100/2472/10/25", o.MaxHull, o.MaxShield, o.Repair, o.Recharge)
	}
	if o.ReflectPct != 20 || o.FlatPct != 35 || o.Armor != 155 || o.DamagePct != 3 || o.Speed != 1 {
		t.Errorf("reflect/flat/armor/damage/speed = %d/%d/%v/%d/%d, want 20/35/155/3/1", o.ReflectPct, o.FlatPct, o.Armor, o.DamagePct, o.Speed)
	}
	if len(o.Guns) != 8 {
		t.Fatalf("guns = %d, want 8", len(o.Guns))
	}
	if g := findGun(t, o, "judgment_beam"); g.ShieldBypassPct != 50 || g.EnergyBonusPct != 50 {
		t.Errorf("judgment beam = %+v", g)
	}
}

func TestFlatStackingModes(t *testing.T) {
	fit, err := LoadFit(testDataDir + "/fits/high_end_opus_drone.json")
	if err != nil {
		t.Fatal(err)
	}
	for id, want := range map[string]int{"2026-09-02": 75, "2026-12-17": 35} {
		r := mustRules(t, id)
		c, err := BuildCombatant(fit, mustCatalog(t, r.CatalogID), r)
		if err != nil {
			t.Fatal(err)
		}
		if c.FlatPct != want {
			t.Errorf("%s flat = %d, want %d", id, c.FlatPct, want)
		}
	}
}

func TestStarterStats(t *testing.T) {
	for _, tc := range []struct {
		hull                 string
		guns, damage, shield int
	}{
		{"shard", 2, 8, 40}, {"prospect", 1, 0, 50}, {"cobble", 1, 0, 35}, {"theoria", 1, 3, 56}, {"threshold", 1, 0, 89},
	} {
		c := mustStock(t, tc.hull, "2026-12-17")
		if len(c.Guns) != tc.guns || c.DamagePct != tc.damage || c.MaxShield != tc.shield {
			t.Errorf("%s guns/damage/shield = %d/%d/%d, want %d/%d/%d", tc.hull, len(c.Guns), c.DamagePct, c.MaxShield, tc.guns, tc.damage, tc.shield)
		}
		for _, g := range c.Guns {
			if g.ID != "pulse_laser_i" {
				t.Errorf("%s carries %s, want pulse_laser_i", tc.hull, g.ID)
			}
		}
	}
}

func TestSkills(t *testing.T) {
	r := mustRules(t, "2026-12-17")
	fit := &FitSpec{Name: "x", Hull: "opus_magna", Modules: []string{"pulse_laser_i"},
		Skills: map[string]int{"weapons": 20, "gunnery": 5, "shields": 20, "armor": 20}}
	c, err := BuildCombatant(fit, mustCatalog(t, r.CatalogID), r)
	if err != nil {
		t.Fatal(err)
	}
	// 20 weapons + 5 gunnery + 5 capital gunnery + 3 Solarian.
	if c.DamagePct != 33 || c.CritPct != 20 || c.ShieldSkillPct != 20 {
		t.Errorf("damage/crit/shield skill = %d/%d/%d, want 33/20/20", c.DamagePct, c.CritPct, c.ShieldSkillPct)
	}
	if c.MaxShield != 2214 || c.MaxHull != 3600 || c.Armor != 144 {
		t.Errorf("shield/hull/armor = %d/%d/%v, want 2214/3600/144", c.MaxShield, c.MaxHull, c.Armor)
	}
}

func TestRotaryMagazineAndMixedWeapons(t *testing.T) {
	r := mustRules(t, "2026-12-17")
	fit := &FitSpec{Name: "x", Hull: "shard", Modules: []string{"rotary_autocannon_i", "pulse_laser_i"}}
	c, err := BuildCombatant(fit, mustCatalog(t, r.CatalogID), r)
	if err != nil {
		t.Fatal(err)
	}
	if g := findGun(t, c, "rotary_autocannon_i"); g.Shots != 30 {
		t.Errorf("rotary shots = %d, want 30", g.Shots)
	}
	if g := findGun(t, c, "pulse_laser_i"); g.Shots != 0 {
		t.Errorf("laser shots = %d, want 0 (no ammo)", g.Shots)
	}
}

func TestMissingModule(t *testing.T) {
	r := mustRules(t, "2026-12-17")
	_, err := StockCombatant("counterexample", mustCatalog(t, r.CatalogID), r)
	if err == nil || !strings.Contains(err.Error(), "siege_howitzer") {
		t.Errorf("err = %v, want mention of siege_howitzer", err)
	}
}

func TestUnmodelledEffectsAreListed(t *testing.T) {
	r := mustRules(t, "2026-12-17")
	fit := &FitSpec{Name: "x", Hull: "shard", Modules: []string{"blood_reaver", "storm_lance"}}
	c, err := BuildCombatant(fit, mustCatalog(t, r.CatalogID), r)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(c.Unmodelled, []string{"chain", "lifesteal"}) {
		t.Errorf("unmodelled = %v, want [chain lifesteal]", c.Unmodelled)
	}
}

func TestAuditEffects(t *testing.T) {
	for _, id := range []string{"2026-09-02", "2026-12-17"} {
		r := mustRules(t, id)
		if err := AuditEffects(mustCatalog(t, r.CatalogID), r); err != nil {
			t.Errorf("%s: %v", id, err)
		}
	}
	r := mustRules(t, "2026-12-17")
	cat := mustCatalog(t, r.CatalogID)
	cat.Items["pulse_laser_i"].Special = "quantum_wobble_5"
	err := AuditEffects(cat, r)
	if err == nil || !strings.Contains(err.Error(), "quantum_wobble") || !strings.Contains(err.Error(), "hull ") {
		t.Errorf("err = %v, want quantum_wobble and a hull name", err)
	}
	cat = mustCatalog(t, r.CatalogID)
	cat.Ships["shard"].InherentCapabilities = []Capability{{Type: "hull_of_glass", Value: 5}}
	if err := AuditEffects(cat, r); err == nil || !strings.Contains(err.Error(), "hull_of_glass") {
		t.Errorf("err = %v, want hull_of_glass", err)
	}
}

func TestStationsAreNotShips(t *testing.T) {
	r := mustRules(t, "2026-12-17")
	cat := mustCatalog(t, r.CatalogID)
	for _, id := range []string{"civitas", "emanation", "foundation", "here_to_stay", "siege_foundry"} {
		if _, err := StockCombatant(id, cat, r); !errors.Is(err, ErrStation) {
			t.Errorf("%s: err = %v, want ErrStation", id, err)
		}
	}
}

func TestDroneBaysAreMarkedUnmodelled(t *testing.T) {
	r := mustRules(t, "2026-12-17")
	c, err := StockCombatant("superposition", mustCatalog(t, r.CatalogID), r)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(c.Unmodelled, "drones") {
		t.Errorf("unmodelled = %v, want drones listed", c.Unmodelled)
	}
}
