package main

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
)

// ExtraStat is one catalog field that has no dedicated row on a page. The
// server adds fields faster than the templates learn them, so any scalar the
// decode structs do not name is still shown, under a label made from its key.
type ExtraStat struct {
	Label string
	Value string
}

// catalogNoiseKeys are record fields every page already shows in its header,
// or that only repeat another field (combat_effects restates special).
var catalogNoiseKeys = []string{
	"id", "name", "description", "category", "size", "base_value",
	"stackable", "tradeable", "rarity", "combat_effects", "legacy",
}

// jsonTags returns the JSON field names struct type t decodes, plus the
// catalog noise keys, as the set of keys extraStats must leave alone.
func jsonTags(t reflect.Type) map[string]bool {
	known := make(map[string]bool, t.NumField()+len(catalogNoiseKeys))
	for _, k := range catalogNoiseKeys {
		known[k] = true
	}
	for i := range t.NumField() {
		name, _, _ := strings.Cut(t.Field(i).Tag.Get("json"), ",")
		if name != "" && name != "-" {
			known[name] = true
		}
	}
	return known
}

// extraStats lists the non-zero scalar fields of a raw catalog record whose
// keys are not in known, sorted by key. Objects and arrays are skipped: they
// need a layout of their own.
func extraStats(raw map[string]any, known map[string]bool) []ExtraStat {
	keys := make([]string, 0, len(raw))
	for k := range raw {
		if !known[k] {
			keys = append(keys, k)
		}
	}
	slices.Sort(keys)

	var out []ExtraStat
	for _, k := range keys {
		label, isPct := strings.CutSuffix(k, "_pct")
		suffix := ""
		if isPct {
			suffix = "%"
		}
		var val string
		switch v := raw[k].(type) {
		case bool:
			if !v {
				continue
			}
			val = "Yes"
		case float64:
			if v == 0 {
				continue
			}
			val = fmt.Sprintf("%g%s", v, suffix)
		case string:
			if v == "" {
				continue
			}
			val = titleCase(v)
		default:
			continue
		}
		out = append(out, ExtraStat{Label: titleCase(label), Value: val})
	}
	return out
}

// mineStatsHTML renders the effect.mine block of a mine ammo item: what one
// mine does when it goes off. Keys the server adds later fall through to a
// plain labelled row.
func mineStatsHTML(mine map[string]any, row func(label, val string) string) string {
	if len(mine) == 0 {
		return ""
	}
	numOf := func(k string) (float64, bool) {
		v, ok := mine[k].(float64)
		return v, ok
	}
	var rows strings.Builder
	done := map[string]bool{"damage": true, "damage_type": true}

	if dmg, ok := numOf("damage"); ok {
		val := fmt.Sprintf("%g", dmg)
		if dt, _ := mine["damage_type"].(string); dt != "" {
			val += " " + titleCase(dt)
		}
		rows.WriteString(row("Blast Damage", val+" (a near miss deals 20% to 50%)"))
	}
	labelled := []struct{ key, label, format string }{
		{"chance_pct", "Detonation Chance", "%g%% per battle tick"},
		{"concealment", "Concealment", "%g scan power to see and clear"},
		{"hull_cap", "Hull Damage Cap", "%g per blast"},
		{"weapon_lock_ticks", "Weapon Lock", "%g ticks"},
		{"shrapnel_damage", "Shrapnel Damage", "%g to each other ship hit"},
		{"shrapnel_targets", "Shrapnel Targets", "up to %g other ships"},
	}
	for _, l := range labelled {
		done[l.key] = true
		v, ok := numOf(l.key)
		if !ok {
			continue
		}
		if l.key == "concealment" && v == 0 {
			rows.WriteString(row(l.label, "0 (every ship sees it)"))
			continue
		}
		if v != 0 {
			rows.WriteString(row(l.label, fmt.Sprintf(l.format, v)))
		}
	}
	done["tracking"] = true
	if t, _ := mine["tracking"].(bool); t {
		rows.WriteString(row("Tracking", "Hits the largest hull in the battle"))
	}
	for _, e := range extraStats(mine, done) {
		rows.WriteString(row(e.Label, e.Value))
	}
	if rows.Len() == 0 {
		return ""
	}
	return `<div class="section-label">Mine</div><table>` + rows.String() + `</table>`
}
