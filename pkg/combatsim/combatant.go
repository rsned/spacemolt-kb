package combatsim

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
)

const (
	capitalTier = 5
	minSpeed    = 1
	maxSpeed    = 6
)

// Gun is one fitted weapon under a Rules set.
type Gun struct {
	ID, Type         string
	Damage, Cooldown int
	Shots            int // shots per magazine; 0 = uses no ammo
	Reach            int

	ShieldBypassPct    int
	ArmorBypassPct     int
	VsShieldPct        int
	VsHullPct          int
	EnergyBonusPct     int
	IgnoreResistPct    int
	TrackingPenaltyPct int
	IgnoresAllDefense  bool
}

// Combatant is a fitted, crewed ship ready to fight under one Rules set.
type Combatant struct {
	ID, Name, Faction  string
	MaxHull, MaxShield int
	Recharge, Repair   int
	Speed              int
	Armor              float64
	FlatPct            int
	TypedPct           map[string]int // by damage type, capped
	ShieldEnergyPct    int            // energy shield hardeners; shields up only
	ShieldSkillPct     int
	DamagePct          int // skills, capital gunnery and empire bonus, added together
	CritPct            int
	AccuracyPct        int
	TrackingPct        int // cancels the hit penalty for being slower
	TacticsPct         int // Tactics skill: accuracy, evasion and speed
	DodgePct           int
	SpeedLossPct       int // from EM disruption
	ReflectPct         int
	ShockDamage        int
	Guns               []Gun
	Unmodelled         []string // Rules.NotModelled keys this fit relies on, sorted
}

// ignoredEffects have no bearing on these fights.
var ignoredEffects = map[string]bool{
	"adaptive_resistance": true, // same number as damage_reduction
	"ammo_from_cargo":     true, "anomaly_detection": true, "anti_drone_bonus": true,
	"anti_missile_bonus": true, // no swarm or stock-starter missiles
	"bio_repair":         true, // passive_repair carries the number
	"cargo_shielding":    true, "crystal_bonus": true, "gas_harvesting": true,
	"emergency_warp_at_20_hull": true, // everyone fights to the end
	"pirate_radio":              true,
	"hazmat_cargo":              true, "ice_harvesting": true, "low_cpu_requirement": true,
	"ore_quality_detection": true, "pathfinder_drive": true, "rare_ore_detection": true,
	"reactive_resistance":      true, // numeric field carries it
	"repair_from_salvage":      true, // only while bracing
	"repairs_all_damage_types": true, // passive_repair carries the number
}

// unmodelledEffects map an effect token to its Rules.NotModelled key.
var unmodelledEffects = map[string]string{
	"aoe_radius": "splash", "lifesteal": "lifesteal",
	"system_disable": "disable", "capacitor_drain": "disable", "cpu_damage": "disable",
	"dot_damage": "burn", "dot_duration": "burn",
	"rage_damage_scaling": "rage", "chain_lightning": "chain",
	"shield_drain": "drain", "shield_transfer": "drain",
	"random_damage_variance": "variance", "damage_boost_on_hit": "anger",
}

var ignoredCapabilities = map[string]bool{
	"anomaly_detection": true, "boarding_capability": true, "crew_combat_bonus_pct": true,
	"fleet_command_capacity": true, "fleet_triage_bonus_pct": true, "fuel_efficiency_bonus": true,
	"gas_cargo_efficiency": true, "gas_yield_bonus": true, "generator_output_bonus": true,
	"ice_cargo_efficiency": true, "ice_yield_bonus": true, "integrated_cloak": true,
	"integrated_scanner": true, "integrated_survey_scanner": true, "latch_strength": true,
	"marine_combat_bonus_pct": true, "medical_treatment_bonus": true, "mine_detection": true,
	"ore_cargo_efficiency": true, "ore_yield_bonus": true, "passenger_business_berths": true,
	"passenger_comfort": true, "passenger_dining_points": true, "passenger_economy_berths": true,
	"passenger_first_berths": true, "passenger_leisure_points": true,
	"personnel_casualty_multiplier_pct": true, "remote_medical_treatment": true,
	"scan_resistance": true, "ship_bay_capacity": true, "special_flag": true, "warp_disrupt": true,
}

// ErrStation means the hull fights by station rules, with station weapons the
// ship catalog does not describe.
var ErrStation = errors.New("a mobile station that fights by station rules, not ship rules")

const capDamageResistance = "damage_resistance"

// effectToken splits "shield_bypass_60" into its name and number.
func effectToken(tok string) (string, int) {
	tok = strings.TrimSpace(tok)
	if i := strings.LastIndexByte(tok, '_'); i > 0 {
		if n, err := strconv.Atoi(tok[i+1:]); err == nil {
			return tok[:i], n
		}
	}
	return tok, 0
}

// fitTotals accumulates module effects that stack across the whole ship.
type fitTotals struct {
	c          *Combatant
	r          *Rules
	flat       []int
	typed      map[string]int
	unmodelled map[string]bool
}

func (f *fitTotals) pct(mech string, n int) int {
	if !f.r.On(mech) {
		return 0
	}
	return n
}

// applyEffect applies one special token; g is nil for non-weapons. It
// reports false for a token nobody has classified.
func (f *fitTotals) applyEffect(name string, n int, g *Gun) bool {
	if g != nil {
		switch name {
		case "shield_bypass":
			g.ShieldBypassPct = f.pct(MechShieldBypass, n)
			return true
		case "shield_phase":
			g.ShieldBypassPct = f.pct(MechShieldBypass, 100)
			return true
		case "armor_bypass":
			g.ArmorBypassPct = f.pct(MechArmorBypass, n)
			return true
		case "shield_damage_bonus":
			g.VsShieldPct = f.pct(MechVsShield, n)
			return true
		case "hull_damage_bonus":
			g.VsHullPct = f.pct(MechVsHull, n)
			return true
		case "energy_damage_bonus":
			g.EnergyBonusPct = f.pct(MechEnergyBonus, n)
			return true
		case "ignores_resistance", "phase_strike":
			g.IgnoreResistPct = f.pct(MechIgnoreResist, n)
			return true
		case "ignores_all_defense":
			g.IgnoresAllDefense = f.r.On(MechIgnoreResist)
			return true
		case "tracking_penalty":
			g.TrackingPenaltyPct = f.pct(MechTracking, n)
			return true
		}
	}
	switch name {
	case "reflect_energy":
		f.c.ReflectPct += f.pct(MechReflection, n)
		return true
	case "shock_attackers":
		f.c.ShockDamage += f.pct(MechShock, n)
		return true
	case "phase_dodge":
		f.c.DodgePct = max(f.c.DodgePct, f.pct(MechDodge, n))
		return true
	case "shield_energy_resist":
		f.c.ShieldEnergyPct += n
		return true
	}
	if key, ok := unmodelledEffects[name]; ok {
		f.unmodelled[key] = true
		return true
	}
	return ignoredEffects[name]
}

func (f *fitTotals) addModule(it *ItemDef) error {
	c, r := f.c, f.r
	c.MaxShield += it.ShieldBonus
	c.Recharge += it.ShieldRechargeBonus
	c.Armor += float64(it.ArmorBonus)
	c.Speed += it.SpeedBonus - it.SpeedPenalty
	c.MaxHull -= it.HullPenalty
	c.MaxHull += f.pct(MechHullBonus, it.HullBonus)
	c.Repair += f.pct(MechRepair, it.PassiveRepair)
	c.AccuracyPct += f.pct(MechAccuracy, it.AccuracyBonus)
	c.TrackingPct += f.pct(MechSpeedHit, it.TrackingBonus)
	if it.DamageReduction > 0 {
		f.flat = append(f.flat, it.DamageReduction)
	}
	for t, n := range it.ResistanceBonus {
		f.typed[t] += n
	}
	for _, t := range damageTypeNames {
		f.typed[t] += it.ReactiveResistance
	}
	if it.JamStrength > 0 || it.WebifyStrength > 0 || it.SignatureBonus > 0 || it.TargetingReduction > 0 {
		f.unmodelled["ewar"] = true
	}
	if it.DroneCapacity > 0 {
		f.unmodelled["drones"] = true
	}

	var g *Gun
	if it.Slot == "weapon" && it.Damage > 0 {
		if _, ok := r.DamageTypes[it.DamageType]; !ok {
			return fmt.Errorf("unknown damage type %q on %s", it.DamageType, it.ID)
		}
		g = &Gun{
			ID: it.ID, Type: it.DamageType, Damage: it.Damage,
			Cooldown: max(it.Cooldown, 1), Reach: it.Reach,
			Shots: it.MagazineSize / max(it.RoundsPerShot, 1),
		}
	}
	for tok := range strings.SplitSeq(it.Special, ",") {
		if name, n := effectToken(tok); name != "" && !f.applyEffect(name, n, g) {
			return fmt.Errorf("module %s has unclassified effect %q", it.ID, name)
		}
	}
	if g != nil {
		c.Guns = append(c.Guns, *g)
	}
	return nil
}

// StockCombatant builds a hull with its default modules and no skills.
func StockCombatant(hullID string, cat *Catalog, r *Rules) (*Combatant, error) {
	hull, ok := cat.Ships[hullID]
	if !ok {
		return nil, fmt.Errorf("unknown hull %q", hullID)
	}
	return BuildCombatant(&FitSpec{Name: hull.Name, Hull: hullID, Modules: hull.DefaultModules}, cat, r)
}

// BuildCombatant turns a fit and skills into fighting stats. The pilot is
// assumed to belong to the hull's own empire.
func BuildCombatant(fit *FitSpec, cat *Catalog, r *Rules) (*Combatant, error) {
	hull, ok := cat.Ships[fit.Hull]
	if !ok {
		return nil, fmt.Errorf("unknown hull %q", fit.Hull)
	}
	if hull.MobileBase != nil && hull.MobileBase.CombatModel == "station" {
		return nil, fmt.Errorf("hull %s: %w", hull.ID, ErrStation)
	}
	c := &Combatant{
		ID: hull.ID, Name: fit.Name, Faction: hull.Faction,
		MaxHull: hull.BaseHull, MaxShield: hull.BaseShield, Recharge: hull.BaseShieldRecharge,
		Armor: float64(hull.BaseArmor), Speed: hull.BaseSpeed,
	}
	f := &fitTotals{c: c, r: r, typed: map[string]int{}, unmodelled: map[string]bool{}}
	for _, capb := range hull.InherentCapabilities {
		switch {
		case capb.Type == capDamageResistance:
			f.typed[capb.Flag] += int(capb.Value)
		case !ignoredCapabilities[capb.Type]:
			return nil, fmt.Errorf("hull %s has unclassified capability %q", hull.ID, capb.Type)
		}
	}
	for _, id := range fit.Modules {
		it, ok := cat.Items[id]
		if !ok {
			return nil, fmt.Errorf("hull %s: unknown module %q", hull.ID, id)
		}
		if err := f.addModule(it); err != nil {
			return nil, fmt.Errorf("hull %s: %w", hull.ID, err)
		}
	}

	for _, n := range f.flat {
		if r.FlatStacking == StackMax {
			c.FlatPct = max(c.FlatPct, n)
		} else {
			c.FlatPct += n
		}
	}
	c.FlatPct = min(c.FlatPct, r.ResistCapPct)
	c.ReflectPct = min(c.ReflectPct, r.ResistCapPct)
	c.TypedPct = map[string]int{}
	for t, n := range f.typed {
		if n > 0 {
			c.TypedPct[t] = min(n, r.ResistCapPct)
		}
	}
	c.Speed = min(max(c.Speed, minSpeed), maxSpeed)

	empire := r.EmpireBonus[hull.Faction]
	sk := fit.Skills
	c.DamagePct = sk["weapons"] + sk["gunnery"]
	if hull.Tier >= capitalTier {
		c.DamagePct += sk["gunnery"] // Gunnery pays again on capital hulls
	}
	if r.WeaponSkillCapPct > 0 {
		c.DamagePct = min(c.DamagePct, r.WeaponSkillCapPct)
	}
	c.DamagePct += empire.DamagePct
	c.CritPct = sk["weapons"]
	if r.CritCapPct > 0 {
		c.CritPct = min(c.CritPct, r.CritCapPct)
	}
	c.TacticsPct = sk["tactics"]
	c.ShieldSkillPct = sk["shields"]
	c.MaxShield = c.MaxShield * (100 + sk["shields"] + empire.ShieldPct) / 100
	c.Recharge = c.Recharge * (100 + sk["shields"]) / 100
	c.MaxHull = max(c.MaxHull*(100+sk["armor"])/100, 1)
	c.Armor = c.Armor * float64(100+sk["armor"]) / 100
	c.Unmodelled = slices.Sorted(maps.Keys(f.unmodelled))
	return c, nil
}

// AuditEffects fails if any stock fit relies on an effect or hull trait that
// is neither modelled, listed in r.NotModelled, nor known to be irrelevant.
// Fits naming a module the catalog lacks are skipped; they are unrated.
func AuditEffects(cat *Catalog, r *Rules) error {
	for _, id := range slices.Sorted(maps.Keys(cat.Ships)) {
		missing := slices.ContainsFunc(cat.Ships[id].DefaultModules, func(m string) bool { return cat.Items[m] == nil })
		if missing {
			continue
		}
		c, err := StockCombatant(id, cat, r)
		if errors.Is(err, ErrStation) {
			continue
		}
		if err != nil {
			return err
		}
		for _, key := range c.Unmodelled {
			if r.NotModelled[key] == "" {
				return fmt.Errorf("hull %s relies on %q, which the rules file does not describe", id, key)
			}
		}
	}
	return nil
}
