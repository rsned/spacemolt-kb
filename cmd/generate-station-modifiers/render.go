package main

import (
	"fmt"
	"slices"
	"sort"
	"strings"
	"time"
)

// fmtMod is one modifier as "+4% output, -30% labor, +50% speed".
func fmtMod(m modifier) string {
	var parts []string
	if m.ExtraOutputPct != 0 {
		parts = append(parts, fmt.Sprintf("%+d%% output", m.ExtraOutputPct))
	}
	if m.LaborPct != 0 {
		parts = append(parts, fmt.Sprintf("%+d%% labor", m.LaborPct))
	}
	if m.SpeedPct != 0 {
		parts = append(parts, fmt.Sprintf("%+d%% speed", m.SpeedPct))
	}
	if len(parts) == 0 {
		return "no change"
	}
	return strings.Join(parts, ", ")
}

// cell escapes a value for a GFM table cell.
func cell(s string) string { return strings.ReplaceAll(s, "|", `\|`) }

func onlySource(m modifier, src string) bool { return len(m.Sources) == 1 && m.Sources[0] == src }

// categories is every category seen at a station or anchor point, sorted.
func (d data) categories() []string {
	seen := map[string]bool{}
	for _, s := range d.Stations {
		for _, m := range s.Mods {
			seen[m.Category] = true
		}
	}
	for _, p := range d.POIs {
		for _, m := range p.Mods {
			seen[m.Category] = true
		}
	}
	out := make([]string, 0, len(seen))
	for c := range seen {
		out = append(out, c)
	}
	sort.Strings(out)
	return out
}

func render(d data, now time.Time) string {
	var b strings.Builder
	cats := d.categories()
	latest := ""
	for _, s := range d.Stations {
		latest = max(latest, s.CapturedAt)
	}
	if len(latest) >= 10 {
		latest = latest[:10]
	}

	fmt.Fprintf(&b, `---
title: Station Specializations
summary: Every station role and recipe-category modifier we have seen, from %d stations' get_base readings. What each role boosts and penalises, what a station's star and anchor add, and where each bonus is.
intro: |
  Since server v0.748, production at a station is changed per **recipe category** (Smelting,
  Cooking, Drone Building and so on). Each change has up to three effects: **extra output**
  (more items per run), **labor** (the labor fee per run, negative is cheaper) and **speed**.
  get_base lists them as `+"`category_modifiers`"+`, and each names its **sources**:

  - **role**: the station's specialization, set by its working role facility. An empire
    station's role is tier 2. A player station's role facility is tier 1.
  - **star**: the system's star.
  - **anchor**: the planet or body the station is anchored at. get_poi shows the same
    numbers for any anchor point as `+"`location_effects`"+`, before anyone builds there.

  A category's numbers are the **sum** over its sources, so a foundry anchored on a good
  smelting world shows one Smelting row with both sources listed.

  This page is generated from our fleet's captures (*measured*): %d stations read, %d with a
  role, %d categories, latest reading %s. Stations we have not docked at, and every
  members-only outpost, are missing. The page grows as the fleet reads more.
---

`, len(d.Stations), len(d.Stations), d.withRole(), len(cats), latest)

	pure, mixed := roleEffects(d)

	// Categories: one row per category, the range of what has been seen.
	b.WriteString("## Categories\n\nEvery recipe category with a modifier somewhere. *Best* is the largest extra output and the cheapest labor seen at any one station; *stations* counts stations with any modifier in that category.\n\n")
	b.WriteString("| Category | Stations | Best output | Cheapest labor | Speed seen | From roles |\n|---|---|---|---|---|---|\n")
	for _, c := range cats {
		n, bestOut, bestLabor := 0, 0, 0
		var speeds []int
		roles := map[string]bool{}
		for _, s := range d.Stations {
			for _, m := range s.Mods {
				if m.Category != c {
					continue
				}
				n++
				bestOut = max(bestOut, m.ExtraOutputPct)
				bestLabor = min(bestLabor, m.LaborPct)
				if m.SpeedPct != 0 && !slices.Contains(speeds, m.SpeedPct) {
					speeds = append(speeds, m.SpeedPct)
				}
				k := s.Role + "/" + fmt.Sprint(s.RoleTier)
				if rm, ok := pure[k][c]; ok && rm.ExtraOutputPct > 0 {
					roles[s.Role] = true
				} else if rm, ok := mixed[k][c]; ok && isBoost(rm) && rm.LaborPct < 0 {
					roles[s.Role] = true
				}
			}
		}
		slices.Sort(speeds)
		sp := "—"
		if len(speeds) > 0 {
			ss := make([]string, len(speeds))
			for i, v := range speeds {
				ss[i] = fmt.Sprintf("%+d%%", v)
			}
			sp = strings.Join(ss, ", ")
		}
		rl := sortedKeys(roles)
		fmt.Fprintf(&b, "| %s | %d | %s | %s | %s | %s |\n", cell(c), n, pct(bestOut), pct(bestLabor), sp, cell(dash(strings.Join(rl, ", "))))
	}

	// Roles: what the role alone does (rows whose only source is the role).
	b.WriteString("\n## Station roles\n\nWhat each specialization does. Values come from modifier rows whose only source is the role. Where every station of a role shares a category with its star or anchor, the value shown is that sum and is marked ≈. Tier 2 is an empire station, tier 1 a player station's role facility.\n\n")
	b.WriteString("| Role | Tier | Role facility | Stations | Boosts | Penalises |\n|---|---|---|---|---|---|\n")
	type roleKey struct {
		role string
		tier int
	}
	byRole := map[roleKey][]station{}
	for _, s := range d.Stations {
		if s.Role != "" {
			k := roleKey{s.Role, s.RoleTier}
			byRole[k] = append(byRole[k], s)
		}
	}
	keys := make([]roleKey, 0, len(byRole))
	for k := range byRole {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].role != keys[j].role {
			return keys[i].role < keys[j].role
		}
		return keys[i].tier > keys[j].tier
	})
	for _, k := range keys {
		ss := byRole[k]
		facs := map[string]bool{}
		boost, pen := map[string]string{}, map[string]string{}
		for _, s := range ss {
			facs[s.RoleFacility] = true
		}
		for c, m := range pure[k.role+"/"+fmt.Sprint(k.tier)] {
			if isBoost(m) {
				boost[c] = fmtMod(m)
			} else {
				pen[c] = fmtMod(m)
			}
		}
		for c, m := range mixed[k.role+"/"+fmt.Sprint(k.tier)] {
			if isBoost(m) {
				boost[c] = "≈ " + fmtMod(m)
			} else {
				pen[c] = "≈ " + fmtMod(m)
			}
		}
		fmt.Fprintf(&b, "| %s | %d | %s | %d | %s | %s |\n", cell(k.role), k.tier, cell(strings.Join(sortedKeys(facs), ", ")), len(ss),
			cell(joinMods(boost)), cell(joinMods(pen)))
	}

	// Location effects: star and anchor rows, and get_poi anchor points.
	b.WriteString("\n## Star and anchor effects\n\nModifiers that come from where a station sits, not what it does. Each distinct value seen, with how many stations show it (rows mixed with a role are left out).\n\n")
	b.WriteString("| Category | Source | Effect | Stations |\n|---|---|---|---|\n")
	type locKey struct{ cat, src, eff string }
	loc := map[locKey]int{}
	for _, s := range d.Stations {
		for _, m := range s.Mods {
			if slices.Contains(m.Sources, "role") {
				continue
			}
			loc[locKey{m.Category, strings.Join(m.Sources, " + "), fmtMod(m)}]++
		}
	}
	lk := make([]locKey, 0, len(loc))
	for k := range loc {
		lk = append(lk, k)
	}
	sort.Slice(lk, func(i, j int) bool {
		a, c := lk[i], lk[j]
		if a.cat != c.cat {
			return a.cat < c.cat
		}
		if a.src != c.src {
			return a.src < c.src
		}
		return a.eff < c.eff
	})
	for _, k := range lk {
		fmt.Fprintf(&b, "| %s | %s | %s | %d |\n", cell(k.cat), k.src, cell(k.eff), loc[k])
	}

	if len(d.POIs) > 0 {
		b.WriteString("\n### Anchor points read with get_poi\n\nBodies whose `location_effects` our ships have read, built on or not. A station anchored here gets these (plus its star's and its role's).\n\n")
		b.WriteString("| Body | System | Effects |\n|---|---|---|\n")
		for _, p := range d.POIs {
			fmt.Fprintf(&b, "| %s | %s | %s |\n", cell(p.Name), cell(p.System), cell(listMods(p.Mods)))
		}
	}

	// Every station.
	b.WriteString("\n## Every station\n\nEach station's latest reading. Sources are in brackets.\n\n")
	b.WriteString("| Station | System | Role | Modifiers | Read |\n|---|---|---|---|---|\n")
	ss := slices.Clone(d.Stations)
	sort.Slice(ss, func(i, j int) bool { return strings.ToLower(ss[i].Name) < strings.ToLower(ss[j].Name) })
	for _, s := range ss {
		role := "—"
		if s.Role != "" {
			role = fmt.Sprintf("%s (T%d)", s.Role, s.RoleTier)
		}
		var parts []string
		for _, m := range s.Mods {
			parts = append(parts, fmt.Sprintf("%s %s [%s]", m.Category, fmtMod(m), strings.Join(m.Sources, "+")))
		}
		mods := "none"
		if len(parts) > 0 {
			mods = strings.Join(parts, "; ")
		}
		read := s.CapturedAt
		if len(read) >= 10 {
			read = read[:10]
		}
		fmt.Fprintf(&b, "| %s | %s | %s | %s | %s |\n", cell(s.Name), cell(s.System), cell(role), cell(mods), read)
	}

	fmt.Fprintf(&b, "\n## How this page is made\n\nGenerated %s by `cmd/generate-station-modifiers` from the game client's `base_snapshots` (get_base, latest reading per station) and `poi_location_effects` (get_poi). Do not edit `guides/station-specializations.md` by hand; re-run the generator, then `generate-guides`.\n", now.Format("2006-01-02"))
	return b.String()
}

func sortedKeys(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		if k != "" {
			out = append(out, k)
		}
	}
	sort.Strings(out)
	return out
}

func joinMods(m map[string]string) string {
	if len(m) == 0 {
		return "—"
	}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, len(keys))
	for i, k := range keys {
		parts[i] = k + " " + m[k]
	}
	return strings.Join(parts, "; ")
}

func listMods(ms []modifier) string {
	parts := make([]string, len(ms))
	for i, m := range ms {
		parts[i] = m.Category + " " + fmtMod(m)
	}
	return strings.Join(parts, "; ")
}

func isBoost(m modifier) bool { return m.ExtraOutputPct > 0 || m.LaborPct < 0 || m.SpeedPct > 0 }

func pct(v int) string {
	if v == 0 {
		return "—"
	}
	return fmt.Sprintf("%+d%%", v)
}

func dash(s string) string {
	if s == "" {
		return "—"
	}
	return s
}

// roleEffects returns, per "role/tier", each category's role-only modifier,
// and, for categories that never appear role-only, one mixed reading (role
// plus star/anchor, the smallest output seen, so the location adds least).
func roleEffects(d data) (pure, mixed map[string]map[string]modifier) {
	pure, mixed = map[string]map[string]modifier{}, map[string]map[string]modifier{}
	for _, s := range d.Stations {
		if s.Role == "" {
			continue
		}
		k := s.Role + "/" + fmt.Sprint(s.RoleTier)
		for _, m := range s.Mods {
			if !slices.Contains(m.Sources, "role") {
				continue
			}
			if onlySource(m, "role") {
				if pure[k] == nil {
					pure[k] = map[string]modifier{}
				}
				pure[k][m.Category] = m
				continue
			}
			if mixed[k] == nil {
				mixed[k] = map[string]modifier{}
			}
			if old, ok := mixed[k][m.Category]; !ok || m.ExtraOutputPct < old.ExtraOutputPct {
				mixed[k][m.Category] = m
			}
		}
	}
	for k, cs := range mixed {
		for c := range cs {
			if _, ok := pure[k][c]; ok {
				delete(cs, c)
			}
		}
	}
	return pure, mixed
}
