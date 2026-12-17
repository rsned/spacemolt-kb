package combatsim

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
)

// Hit-roll, stacking and reflection modes a Rules file may name.
const (
	HitRollShip = "ship" // one roll decides the whole volley
	HitRollGun  = "gun"  // every gun rolls its own hit

	StackSum = "sum" // flat reductions add up
	StackMax = "max" // only the strongest flat reduction counts

	ReflectIncoming = "incoming" // measured before the target's defenses
	ReflectFinal    = "final"    // measured on the damage that got through
)

// Evidence levels for a rule.
const (
	StatusMeasured   = "measured"
	StatusDocumented = "documented"
	StatusAssumed    = "assumed"
)

// Mechanic names a rules file must switch on or off.
const (
	MechShieldBypass = "shield_bypass"
	MechArmorBypass  = "armor_bypass"
	MechVsShield     = "vs_shield_bonus"
	MechVsHull       = "vs_hull_bonus"
	MechEnergyBonus  = "energy_bonus"
	MechIgnoreResist = "ignore_resistance"
	MechReflection   = "reflection"
	MechShock        = "shock"
	MechRepair       = "hull_repair"
	MechHullBonus    = "hull_bonus"
	MechDodge        = "phase_dodge"
	MechAccuracy     = "accuracy"
	MechTracking     = "tracking_penalty"
	MechSpeedHit     = "speed_hit"
)

var mechanicNames = []string{
	MechShieldBypass, MechArmorBypass, MechVsShield, MechVsHull, MechEnergyBonus,
	MechIgnoreResist, MechReflection, MechShock, MechRepair, MechHullBonus,
	MechDodge, MechAccuracy, MechTracking, MechSpeedHit,
}

var damageTypeNames = []string{"energy", "kinetic", "void", "explosive", "em", "thermal"}

// DamageType is how one damage type treats shields and armor.
type DamageType struct {
	ShieldEff  float64 `json:"shield_eff"`  // share of damage shields take (0 = passes through)
	ArmorMult  float64 `json:"armor_mult"`  // how strongly armor counts against it
	DamageMult float64 `json:"damage_mult"` // applied to base damage
}

// EmpireBonus is the combat part of a pilot's empire bonus.
type EmpireBonus struct {
	DamagePct int `json:"damage_pct"`
	ShieldPct int `json:"shield_pct"`
}

// Mechanic switches one optional rule and records how we know it.
type Mechanic struct {
	On     bool   `json:"on"`
	Status string `json:"status"`
	Source string `json:"source"`
}

// Change is one plain-language difference from the previous rules file.
type Change struct {
	Text   string `json:"text"`
	Source string `json:"source"`
	Status string `json:"status"`
}

// Rules is one dated set of combat rules (data/combat-sim/rules/<id>.json).
type Rules struct {
	ID          string `json:"id"`
	GameVersion string `json:"game_version"`
	CatalogID   string `json:"catalog_id"`

	Calibration

	HitRoll      string `json:"hit_roll"`
	FlatStacking string `json:"flat_stacking"`
	ReflectBasis string `json:"reflect_basis"`
	ResistCapPct int    `json:"resist_cap_pct"`

	// ArmorK is the armor value that halves hull damage.
	ArmorK float64 `json:"armor_k"`

	// RegenQuietTicks is how many ticks without damage a ship needs before
	// its shield starts recharging again on the next one.
	RegenQuietTicks int `json:"regen_quiet_ticks"`

	EMDisruption EMDisruption `json:"em_disruption"`

	DamageTypes map[string]DamageType  `json:"damage_types"`
	EmpireBonus map[string]EmpireBonus `json:"empire_bonus"`
	Mechanics   map[string]Mechanic    `json:"mechanics"`

	// Zero means the cap exists but its value is unknown, so none is applied.
	WeaponSkillCapPct int `json:"weapon_skill_cap_pct"`
	CritCapPct        int `json:"crit_cap_pct"`

	// SpeedHitPctPerPoint changes hit chance per point the attacker is
	// faster (or slower) than its target, capped at SpeedHitCapPct.
	SpeedHitPctPerPoint float64 `json:"speed_hit_pct_per_point"`
	SpeedHitCapPct      float64 `json:"speed_hit_cap_pct"`

	Changes     []Change          `json:"changes"`
	Corrections []Change          `json:"corrections"`
	NotModelled map[string]string `json:"not_modelled"`
}

// On reports whether mechanic name is switched on.
func (r *Rules) On(name string) bool { return r.Mechanics[name].On }

// EMDisruption is what any EM hit does to its victim, starting the next tick.
type EMDisruption struct {
	Ticks     int `json:"ticks"`
	DamagePct int `json:"damage_pct"`
	SpeedPct  int `json:"speed_pct"`
}

// LoadRules reads and validates one rules file.
func LoadRules(path string) (*Rules, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	r := &Rules{Calibration: *DefaultCalibration()}
	if err := json.Unmarshal(raw, r); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if err := r.validate(); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return r, nil
}

// LatestRules loads the newest rules file in dir (names are dates).
func LatestRules(dir string) (*Rules, error) {
	paths, err := filepath.Glob(filepath.Join(dir, "*.json"))
	if err != nil {
		return nil, err
	}
	if len(paths) == 0 {
		return nil, fmt.Errorf("no rules files in %s", dir)
	}
	sort.Strings(paths)
	return LoadRules(paths[len(paths)-1])
}

func oneOf(field, got string, allowed ...string) error {
	for _, a := range allowed {
		if got == a {
			return nil
		}
	}
	return fmt.Errorf("%s: %q is not one of %v", field, got, allowed)
}

func (r *Rules) validate() error {
	for field, v := range map[string]string{"id": r.ID, "game_version": r.GameVersion, "catalog_id": r.CatalogID} {
		if v == "" {
			return fmt.Errorf("%s is empty", field)
		}
	}
	if r.ArmorK <= 0 {
		return fmt.Errorf("rules %s: armor_k must be positive, got %v", r.ID, r.ArmorK)
	}
	if err := r.Calibration.validate(); err != nil {
		return err
	}
	if err := oneOf("hit_roll", r.HitRoll, HitRollShip, HitRollGun); err != nil {
		return err
	}
	if err := oneOf("flat_stacking", r.FlatStacking, StackSum, StackMax); err != nil {
		return err
	}
	if err := oneOf("reflect_basis", r.ReflectBasis, ReflectIncoming, ReflectFinal); err != nil {
		return err
	}
	if r.ResistCapPct <= 0 || r.ResistCapPct > 100 {
		return fmt.Errorf("resist_cap_pct: %d out of range", r.ResistCapPct)
	}
	for _, name := range damageTypeNames {
		d, ok := r.DamageTypes[name]
		if !ok {
			return fmt.Errorf("damage_types: missing %s", name)
		}
		if d.DamageMult <= 0 {
			return fmt.Errorf("damage_types.%s: damage_mult must be positive", name)
		}
	}
	for _, name := range mechanicNames {
		m, ok := r.Mechanics[name]
		if !ok {
			return fmt.Errorf("mechanics: missing %s", name)
		}
		if err := checkEvidence("mechanics."+name, m.Source, m.Status); err != nil {
			return err
		}
	}
	for label, list := range map[string][]Change{"changes": r.Changes, "corrections": r.Corrections} {
		for i, c := range list {
			if err := checkEvidence(fmt.Sprintf("%s[%d]", label, i), c.Source, c.Status); err != nil {
				return err
			}
		}
	}
	return nil
}

func checkEvidence(field, source, status string) error {
	if source == "" {
		return fmt.Errorf("%s: source is empty", field)
	}
	return oneOf(field+".status", status, StatusMeasured, StatusDocumented, StatusAssumed)
}
