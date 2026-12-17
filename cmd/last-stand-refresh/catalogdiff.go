package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"

	"github.com/rsned/spacemolt-kb/pkg/combatsim"
)

// starters are the swarm ships; a change to one moves a whole column.
var starters = []string{"shard", "prospect", "cobble", "theoria", "threshold"}

// ignoredFields say nothing about how a ship or module fights.
var ignoredFields = map[string]bool{
	"description": true, "lore": true, "flavor_tags": true, "build_materials": true, "required_skills": true,
	"required_reputation": true, "base_value": true, "default_loadout_version": true, "based_on": true, "price": true,
	"minimum_crew": true, "crew_capacity": true, "marine_capacity": true, "capture_policy": true,
	"boarding_defense_bonus_pct": true, "latch_resistance": true, "cargo_capacity": true,
}

type entry = map[string]any

// catalogDiff is what changed between two catalogs, for things that fight.
type catalogDiff struct {
	NewHulls, GoneHulls []string
	Starters            []string // changed starter ships, one line per field
	Hulls               []string // other changed ships
	NewModules          []string
	GoneModules         []string
	Modules             []string // changed weapons, modules and ammo
}

func loadEntries(path string) (map[string]entry, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var doc struct {
		Items []entry `json:"items"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if len(doc.Items) == 0 {
		return nil, fmt.Errorf("%s: no items", path)
	}
	out := make(map[string]entry, len(doc.Items))
	for _, it := range doc.Items {
		id, _ := it["id"].(string)
		out[id] = it
	}
	return out, nil
}

// fights reports whether an item can matter in a battle.
func fights(it entry) bool {
	if slot, _ := it["slot"].(string); slot != "" {
		return it["type"] != "mining"
	}
	return it["category"] == "ammo"
}

// fieldChanges lists the fields of id that differ, as "id: field old -> new".
func fieldChanges(id string, a, b entry) []string {
	fields := map[string]bool{}
	for k := range a {
		fields[k] = true
	}
	for k := range b {
		fields[k] = true
	}
	var out []string
	for _, k := range slices.Sorted(maps.Keys(fields)) {
		if !ignoredFields[k] && !reflect.DeepEqual(a[k], b[k]) {
			out = append(out, fmt.Sprintf("%s: %s %s -> %s", id, k, show(a[k]), show(b[k])))
		}
	}
	return out
}

func show(v any) string {
	if v == nil {
		return "(none)"
	}
	raw, err := json.Marshal(v)
	if err != nil {
		return fmt.Sprint(v)
	}
	return string(raw)
}

func diffCatalogs(from, to string) (*catalogDiff, error) {
	var maps4 [4]map[string]entry
	for i, p := range []string{
		filepath.Join(from, "catalog_ships.json"), filepath.Join(to, "catalog_ships.json"),
		filepath.Join(from, "catalog_items.json"), filepath.Join(to, "catalog_items.json"),
	} {
		var err error
		if maps4[i], err = loadEntries(p); err != nil {
			return nil, err
		}
	}
	oldShips, newShips, oldItems, newItems := maps4[0], maps4[1], maps4[2], maps4[3]

	d := &catalogDiff{NewHulls: missingFrom(oldShips, newShips), GoneHulls: missingFrom(newShips, oldShips)}
	for _, id := range slices.Sorted(maps.Keys(newShips)) {
		old, ok := oldShips[id]
		if !ok {
			continue
		}
		lines := fieldChanges(id, old, newShips[id])
		if slices.Contains(starters, id) {
			d.Starters = append(d.Starters, lines...)
		} else {
			d.Hulls = append(d.Hulls, lines...)
		}
	}
	maps.DeleteFunc(oldItems, func(_ string, it entry) bool { return !fights(it) })
	maps.DeleteFunc(newItems, func(_ string, it entry) bool { return !fights(it) })
	d.NewModules, d.GoneModules = missingFrom(oldItems, newItems), missingFrom(newItems, oldItems)
	for _, id := range slices.Sorted(maps.Keys(newItems)) {
		if old, ok := oldItems[id]; ok {
			d.Modules = append(d.Modules, fieldChanges(id, old, newItems[id])...)
		}
	}
	return d, nil
}

// missingFrom lists the ids in b that a lacks.
func missingFrom(a, b map[string]entry) []string {
	var out []string
	for _, id := range slices.Sorted(maps.Keys(b)) {
		if a[id] == nil {
			out = append(out, id)
		}
	}
	return out
}

func runCatalogDiff(args []string) error {
	fs := flag.NewFlagSet("catalog-diff", flag.ExitOnError)
	from := fs.String("from", "", "older catalog directory")
	to := fs.String("to", "", "newer catalog directory")
	rules := fs.String("rules", "", "rules file to check the newer catalog against (default: the newest)")
	_ = fs.Parse(args) // ExitOnError
	if *from == "" || *to == "" {
		return errors.New("-from and -to are required")
	}
	d, err := diffCatalogs(*from, *to)
	if err != nil {
		return err
	}
	section := func(name string, lines []string) {
		if len(lines) > 0 {
			fmt.Printf("%s (%d)\n  %s\n\n", name, len(lines), strings.Join(lines, "\n  "))
		}
	}
	section("Starter ships changed", d.Starters)
	section("New hulls", d.NewHulls)
	section("Removed hulls", d.GoneHulls)
	section("Other hulls changed", d.Hulls)
	section("New weapons, modules and ammo", d.NewModules)
	section("Removed weapons, modules and ammo", d.GoneModules)
	section("Weapons, modules and ammo changed", d.Modules)

	r, err := rulesFor(*rules)
	if err != nil {
		return err
	}
	cat, err := combatsim.LoadCatalog(*to)
	if err != nil {
		return err
	}
	if err := combatsim.AuditEffects(cat, r); err != nil {
		return fmt.Errorf("the simulator does not cover this catalog yet: %w", err)
	}
	fmt.Printf("Every stock fit in %s is covered by rules %s.\n", *to, r.ID)
	return nil
}
