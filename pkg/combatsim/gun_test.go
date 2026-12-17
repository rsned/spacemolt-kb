package combatsim

import (
	"math"
	"testing"
)

// axiomataTarget is Rusty Prospector's ship in arena battle 4af13bdd.
func axiomataTarget(shield int) Target {
	return Target{Shield: shield, Hull: 1200, C: &Combatant{MaxHull: 1200, MaxShield: 1100, Armor: 60, FlatPct: 10, ShieldSkillPct: 8, ReflectPct: 20}}
}

func TestGunPulseLaserOnAxiomata(t *testing.T) {
	r := mustRules(t, "2026-12-17")
	plain := &Combatant{}
	for _, tc := range []struct{ dmg, shield int }{{10, 4}, {8, 3}} {
		got := r.ResolveGun(plain, &Gun{Type: "energy", Damage: tc.dmg}, false, axiomataTarget(1000))
		if want := (Hit{Shield: tc.shield, Energy: tc.dmg}); got != want {
			t.Errorf("%d damage: %+v, want %+v", tc.dmg, got, want)
		}
	}
	// Autocannon II from the same battle.
	if got := r.ResolveGun(plain, &Gun{Type: "kinetic", Damage: 18}, false, axiomataTarget(1000)); got != (Hit{Shield: 14}) {
		t.Errorf("autocannon: %+v, want 14 shield", got)
	}
}

func TestGunRawDamage(t *testing.T) {
	r := mustRules(t, "2026-12-17")
	for _, tc := range []struct {
		name string
		att  Combatant
		gun  Gun
		crit bool
		want int
	}{
		{"solar lance bonus", Combatant{}, Gun{Type: "energy", Damage: 65, EnergyBonusPct: 25}, false, 81},
		{"crit", Combatant{}, Gun{Type: "energy", Damage: 65}, true, 97},
		{"explosive", Combatant{}, Gun{Type: "explosive", Damage: 80}, false, 120},
		{"crimson pilot", Combatant{DamagePct: 8}, Gun{Type: "energy", Damage: 10}, false, 10},
	} {
		got := r.ResolveGun(&tc.att, &tc.gun, tc.crit, Target{Shield: 0, Hull: 9999, C: &Combatant{}})
		if got.Hull != tc.want {
			t.Errorf("%s: hull %d, want %d", tc.name, got.Hull, tc.want)
		}
	}
}

func TestGunVoidSkipsShields(t *testing.T) {
	r := mustRules(t, "2026-12-17")
	got := r.ResolveGun(&Combatant{}, &Gun{Type: "void", Damage: 100}, false, Target{Shield: 500, Hull: 500, C: &Combatant{}})
	if got.Shield != 0 || got.Hull != 70 {
		t.Errorf("void: %+v, want 70 hull", got)
	}
}

// Battle 9d805a6b: Axiomata, shields up, 8% shield resist and 10% flat.
// Battle 4748f672: the 1.5x comes after resists, 97 and not 99.
func TestGunExplosiveMultiplierAfterResists(t *testing.T) {
	r := mustRules(t, "2026-12-17")
	if got := r.ResolveGun(&Combatant{}, &Gun{Type: "explosive", Damage: 80}, false, axiomataTarget(900)); got != (Hit{Shield: 97}) {
		t.Errorf("heavy torpedo: %+v, want 97 shield", got)
	}
}

func TestGunVoidStillMeetsShieldResist(t *testing.T) {
	r := mustRules(t, "2026-12-17")
	tgt := Target{Shield: 1133, Hull: 1200, C: &Combatant{Armor: 50, FlatPct: 10, ShieldSkillPct: 8}}
	if got := r.ResolveGun(&Combatant{}, &Gun{Type: "void", Damage: 48}, false, tgt); got != (Hit{Hull: 19}) {
		t.Errorf("phase disruptor: %+v, want 19 hull", got)
	}
}

func TestGunOverflow(t *testing.T) {
	r := mustRules(t, "2026-12-17")
	// 100 energy on 30 shield: the shield soaks 50 raw (30/0.6), 50 carries on.
	got := r.ResolveGun(&Combatant{}, &Gun{Type: "energy", Damage: 100}, false, Target{Shield: 30, Hull: 500, C: &Combatant{}})
	if got.Shield != 30 || got.Hull != 50 {
		t.Errorf("overflow: %+v, want 30 shield 50 hull", got)
	}
}

func TestGunShieldBypass(t *testing.T) {
	r := mustRules(t, "2026-12-17")
	for _, tc := range []struct{ pct, shield, hull int }{
		{0, 60, 0},
		{25, 35, 25},
		{50, 10, 50},
		{60, 0, 100}, // bypass uses up the whole 60% rate: shields do nothing
	} {
		got := r.ResolveGun(&Combatant{}, &Gun{Type: "energy", Damage: 100, ShieldBypassPct: tc.pct}, false, Target{Shield: 500, Hull: 500, C: &Combatant{}})
		if got.Shield != tc.shield || got.Hull != tc.hull {
			t.Errorf("%d%% bypass: %+v, want %d shield %d hull", tc.pct, got, tc.shield, tc.hull)
		}
	}
}

func TestGunArmor(t *testing.T) {
	r := mustRules(t, "2026-12-17")
	for _, tc := range []struct {
		name  string
		gun   Gun
		armor float64
		want  int
	}{
		{"pulse laser on a catharsis", Gun{Type: "energy", Damage: 11}, 125, 7},
		{"autocannon on an executioner", Gun{Type: "kinetic", Damage: 13}, 80, 8},
		{"railgun on armor 110", Gun{Type: "kinetic", Damage: 67, ArmorBypassPct: 50}, 110, 44},
		{"mass driver on an executioner", Gun{Type: "kinetic", Damage: 99, ArmorBypassPct: 75}, 80, 82},
		{"always at least 1", Gun{Type: "kinetic", Damage: 1}, 500, 1},
	} {
		got := r.ResolveGun(&Combatant{}, &tc.gun, false, Target{Hull: 500, C: &Combatant{Armor: tc.armor}})
		if got.Hull != tc.want {
			t.Errorf("%s: %d hull, want %d", tc.name, got.Hull, tc.want)
		}
	}
}

func TestBacklash(t *testing.T) {
	r := mustRules(t, "2026-12-17")
	mirror := &Combatant{ReflectPct: 20}
	shard := &Combatant{Armor: 13}
	for _, tc := range []struct {
		name   string
		def    *Combatant
		energy int
		shield int
		want   Hit
	}{
		// Battle 4af13bdd: a 10-damage laser costs its Shard 1 shield, a
		// disrupted 8-damage one nothing, and with shields down it costs 1 hull.
		{"laser", mirror, 10, 40, Hit{Shield: 1}},
		{"disrupted laser", mirror, 8, 40, Hit{}},
		{"shields down", mirror, 10, 0, Hit{Hull: 1}},
		{"retaliation", &Combatant{ShockDamage: 15}, 0, 40, Hit{Shield: 7}},
		{"nothing to send", &Combatant{}, 100, 40, Hit{}},
	} {
		if got := r.Backlash(tc.def, tc.energy, Target{Shield: tc.shield, Hull: 110, C: shard}); got != tc.want {
			t.Errorf("%s: %+v, want %+v", tc.name, got, tc.want)
		}
	}
}

func TestHitChance(t *testing.T) {
	r := mustRules(t, "2026-12-17")
	for _, tc := range []struct {
		name     string
		att, def Combatant
		gun      Gun
		dist     int
		want     float64
	}{
		{"even speeds", Combatant{Speed: 1}, Combatant{Speed: 1}, Gun{}, 0, 0.90},
		{"slower attacker", Combatant{Speed: 1}, Combatant{Speed: 2}, Gun{}, 3, 0.44},
		{"tracking computer", Combatant{Speed: 1, AccuracyPct: 35}, Combatant{Speed: 1}, Gun{}, 3, 0.85},
		{"speed cap", Combatant{Speed: 1}, Combatant{Speed: 9}, Gun{}, 1, 0.50},
		{"ceiling", Combatant{Speed: 6}, Combatant{Speed: 1}, Gun{}, 0, 0.95},
		{"floor", Combatant{Speed: 1}, Combatant{Speed: 2}, Gun{TrackingPenaltyPct: 15}, 4, 0.05},
		{"phase dodge", Combatant{Speed: 1}, Combatant{Speed: 1, DodgePct: 25}, Gun{}, 0, 0.65},
	} {
		if got := r.HitChance(&tc.att, &tc.gun, &tc.def, tc.dist); math.Abs(got-tc.want) > 1e-9 {
			t.Errorf("%s: %.3f, want %.3f", tc.name, got, tc.want)
		}
	}
}

func TestGunAlwaysDoesAtLeastOne(t *testing.T) {
	r := mustRules(t, "2026-12-17")
	wall := &Combatant{ShieldEnergyPct: 80, FlatPct: 35}
	laser := &Gun{Type: "energy", Damage: 10} // 10 -> 2 -> 1 -> 0.6
	if got := r.ResolveGun(&Combatant{}, laser, false, Target{Shield: 100, Hull: 100, C: wall}); got.Shield != 1 || got.Hull != 0 {
		t.Errorf("shields up: %+v, want 1 shield", got)
	}
	beam := &Gun{Type: "energy", Damage: 1, ShieldBypassPct: 60}
	if got := r.ResolveGun(&Combatant{}, beam, false, Target{Shield: 100, Hull: 100, C: wall}); got.Shield != 0 || got.Hull != 1 {
		t.Errorf("full bypass: %+v, want 1 hull", got)
	}
	if got := r.ResolveGun(&Combatant{}, &Gun{Type: "energy"}, false, Target{Hull: 100, C: wall}); got.Hull != 0 {
		t.Errorf("a gun with no damage: %+v, want nothing", got)
	}
}
