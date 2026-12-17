package combatsim

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type ShipDef struct {
	ID                 string   `json:"id"`
	Name               string   `json:"name"`
	Class              string   `json:"class"`
	Tier               int      `json:"tier"`
	BaseHull           int      `json:"base_hull"`
	BaseShield         int      `json:"base_shield"`
	BaseShieldRecharge int      `json:"base_shield_recharge"`
	BaseArmor          int      `json:"base_armor"`
	DefaultModules     []string `json:"default_modules"`

	Faction              string       `json:"faction"`
	BaseSpeed            int          `json:"base_speed"`
	CPUCapacity          int          `json:"cpu_capacity"`
	PowerCapacity        int          `json:"power_capacity"`
	WeaponSlots          int          `json:"weapon_slots"`
	DefenseSlots         int          `json:"defense_slots"`
	UtilitySlots         int          `json:"utility_slots"`
	InherentCapabilities []Capability `json:"inherent_capabilities"`
	MobileBase           *MobileBase  `json:"mobile_base"`
}

// MobileBase marks a hull that is a flying station.
type MobileBase struct {
	CombatModel string `json:"combat_model"`
}

// Capability is one built-in hull trait.
type Capability struct {
	Type  string  `json:"type"`
	Value float64 `json:"value"`
	Flag  string  `json:"flag"`
}

type ItemDef struct {
	ID                  string         `json:"id"`
	Name                string         `json:"name"`
	Type                string         `json:"type"`
	Slot                string         `json:"slot"`
	Damage              int            `json:"damage"`
	DamageType          string         `json:"damage_type"`
	Reach               int            `json:"reach"`
	Cooldown            int            `json:"cooldown"`
	MagazineSize        int            `json:"magazine_size"`
	ShieldBonus         int            `json:"shield_bonus"`
	ArmorBonus          int            `json:"armor_bonus"`
	DamageReduction     int            `json:"damage_reduction"`
	ShieldRechargeBonus int            `json:"shield_recharge_bonus"`
	RequiredSkills      map[string]int `json:"required_skills"`

	Special            string         `json:"special"` // comma-separated effect tokens, e.g. "shield_bypass_60"
	HullBonus          int            `json:"hull_bonus"`
	HullPenalty        int            `json:"hull_penalty"`
	PassiveRepair      int            `json:"passive_repair"`
	ReactiveResistance int            `json:"reactive_resistance"`
	ResistanceBonus    map[string]int `json:"resistance_bonus"`
	AccuracyBonus      int            `json:"accuracy_bonus"`
	SpeedBonus         int            `json:"speed_bonus"`
	SpeedPenalty       int            `json:"speed_penalty"`
	DroneCapacity      int            `json:"drone_capacity"`
	TrackingBonus      int            `json:"tracking_bonus"`
	RoundsPerShot      int            `json:"rounds_per_shot"`
	CPUUsage           int            `json:"cpu_usage"`
	PowerUsage         int            `json:"power_usage"`
	JamStrength        float64        `json:"jam_strength"`
	WebifyStrength     float64        `json:"webify_strength"`
	SignatureBonus     float64        `json:"signature_bonus"`
	TargetingReduction float64        `json:"targeting_reduction"`
	Effect             ItemEffect     `json:"effect"`
}

// ItemEffect is what a consumable does; only ammunition matters here.
type ItemEffect struct {
	Ammo AmmoEffect `json:"ammo"`
}

// AmmoEffect changes the weapon that fires the ammunition.
type AmmoEffect struct {
	ArmorBypass float64 `json:"armor_bypass"`
}

type Catalog struct {
	Ships map[string]*ShipDef
	Items map[string]*ItemDef
}

func loadItems[T any](path string) ([]T, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var wrap struct {
		Items []T `json:"items"`
	}
	if err := json.Unmarshal(raw, &wrap); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return wrap.Items, nil
}

// LoadCatalog reads catalog_ships.json and catalog_items.json from dir.
func LoadCatalog(dir string) (*Catalog, error) {
	ships, err := loadItems[*ShipDef](filepath.Join(dir, "catalog_ships.json"))
	if err != nil {
		return nil, err
	}
	items, err := loadItems[*ItemDef](filepath.Join(dir, "catalog_items.json"))
	if err != nil {
		return nil, err
	}
	cat := &Catalog{Ships: map[string]*ShipDef{}, Items: map[string]*ItemDef{}}
	for _, s := range ships {
		cat.Ships[s.ID] = s
	}
	for _, it := range items {
		cat.Items[it.ID] = it
	}
	return cat, nil
}
