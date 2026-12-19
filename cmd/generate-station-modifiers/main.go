// Command generate-station-modifiers writes guides/station-specializations.md,
// the reference guide of every station specialization (role) and recipe-category
// modifier we have seen. Data comes from the game client's captures: get_base
// category_modifiers (assets.db base_snapshots, latest row per base) and get_poi
// location_effects (knowledge DB poi_location_effects). generate-guides renders
// the markdown into kb/guides/ like any hand-written guide.
package main

import (
	"database/sql"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	_ "modernc.org/sqlite"
)

func main() {
	assetsPath := flag.String("assets", "../spacemolt/data/assets.db", "client asset captures (base_snapshots)")
	kbPath := flag.String("kb", "spacemolt-knowledge.db", "knowledge DB (bases, pois, systems, poi_location_effects)")
	out := flag.String("out", "guides/station-specializations.md", "guide markdown to write")
	flag.Parse()

	d, err := load(*assetsPath, *kbPath)
	if err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile(*out, []byte(render(d, time.Now().UTC())), 0o644); err != nil { //nolint:gosec // guide source, not secret
		log.Fatal(err)
	}
	fmt.Printf("wrote %s: %d stations, %d with a role, %d categories, %d anchor POIs\n",
		*out, len(d.Stations), d.withRole(), len(d.categories()), len(d.POIs))
}

// modifier is one recipe category's change at a station or anchor point.
type modifier struct {
	Category       string   `json:"category"`
	ExtraOutputPct int      `json:"extra_output_pct"`
	LaborPct       int      `json:"labor_pct"`
	SpeedPct       int      `json:"speed_pct"`
	Sources        []string `json:"sources"`
}

type station struct {
	BaseID, Name, System, Role, RoleFacility, CapturedAt string
	RoleTier                                             int
	Mods                                                 []modifier
}

type poiEffects struct {
	POIID, Name, System string
	Mods                []modifier
}

type data struct {
	Stations []station
	POIs     []poiEffects
}

func (d data) withRole() int {
	n := 0
	for _, s := range d.Stations {
		if s.Role != "" {
			n++
		}
	}
	return n
}

func load(assetsPath, kbPath string) (data, error) {
	var d data
	adb, err := sql.Open("sqlite", "file:"+assetsPath+"?mode=ro")
	if err != nil {
		return d, err
	}
	defer func() { _ = adb.Close() }()
	kdb, err := sql.Open("sqlite", "file:"+kbPath+"?mode=ro")
	if err != nil {
		return d, err
	}
	defer func() { _ = kdb.Close() }()

	rows, err := adb.Query(`
		SELECT b.base_id, COALESCE(b.role,''), COALESCE(b.role_tier,0), COALESCE(b.role_facility,''),
		       COALESCE(b.category_modifiers,''), b.captured_at
		FROM base_snapshots b
		WHERE b.captured_at = (SELECT MAX(captured_at) FROM base_snapshots WHERE base_id = b.base_id)
		GROUP BY b.base_id`)
	if err != nil {
		return d, fmt.Errorf("base_snapshots: %w", err)
	}
	for rows.Next() {
		var s station
		var mods string
		if err := rows.Scan(&s.BaseID, &s.Role, &s.RoleTier, &s.RoleFacility, &mods, &s.CapturedAt); err != nil {
			_ = rows.Close()
			return d, err
		}
		if mods != "" && mods != "null" {
			if err := json.Unmarshal([]byte(mods), &s.Mods); err != nil {
				_ = rows.Close()
				return d, fmt.Errorf("%s category_modifiers: %w", s.BaseID, err)
			}
		}
		d.Stations = append(d.Stations, s)
	}
	_ = rows.Close()
	if err := rows.Err(); err != nil {
		return d, err
	}

	for i := range d.Stations {
		s := &d.Stations[i]
		_ = kdb.QueryRow(`
			SELECT COALESCE(b.name,''), COALESCE(sy.name, p.system_id, '')
			FROM bases b LEFT JOIN pois p ON p.id = b.poi_id LEFT JOIN systems sy ON sy.id = p.system_id
			WHERE b.id = ?`, s.BaseID).Scan(&s.Name, &s.System)
		if s.Name == "" {
			s.Name = s.BaseID
		}
	}

	prow, err := kdb.Query(`
		SELECT e.poi_id, COALESCE(p.name, e.poi_id), COALESCE(sy.name, p.system_id, ''),
		       e.category, e.extra_output_pct, e.labor_pct, e.speed_pct
		FROM poi_location_effects e LEFT JOIN pois p ON p.id = e.poi_id LEFT JOIN systems sy ON sy.id = p.system_id
		ORDER BY e.poi_id, e.category`)
	if err != nil {
		// A knowledge DB from before migration 82 has no table yet: no anchors.
		return d, nil //nolint:nilerr // optional table
	}
	defer func() { _ = prow.Close() }()
	for prow.Next() {
		var id, name, sys string
		var m modifier
		if err := prow.Scan(&id, &name, &sys, &m.Category, &m.ExtraOutputPct, &m.LaborPct, &m.SpeedPct); err != nil {
			return d, err
		}
		if n := len(d.POIs); n == 0 || d.POIs[n-1].POIID != id {
			d.POIs = append(d.POIs, poiEffects{POIID: id, Name: name, System: sys})
		}
		d.POIs[len(d.POIs)-1].Mods = append(d.POIs[len(d.POIs)-1].Mods, m)
	}
	return d, prow.Err()
}
