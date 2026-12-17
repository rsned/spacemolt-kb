// Command generate-last-stand finds, for every hull in the catalog, how many
// stock empire-starter ships it takes to beat it more than half the time. It
// runs pkg/combatsim under the newest dated rules file, saves the results as
// a dated run, and renders the "Last Stand" page from all saved runs.
//
// docs/LAST_STAND_REFRESH.md is the step-by-step guide to a refresh.
package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"github.com/rsned/spacemolt-kb/pkg/combatsim"
)

// defaultMaxTicks gives long grinds against capital ships room to finish.
const defaultMaxTicks = 4000

type config struct {
	dataDir    string // holds rules, catalogs, fits and runs
	runsDir    string
	page       string
	opts       crossOpts
	limit      int
	replace    bool
	renderOnly bool
}

func loadRules(dataDir, id string) (*combatsim.Rules, *combatsim.Catalog, error) {
	r, err := combatsim.LoadRules(filepath.Join(dataDir, "rules", id+".json"))
	if err != nil {
		return nil, nil, err
	}
	cat, err := loadCatalog(dataDir, r.CatalogID)
	return r, cat, err
}

func loadCatalog(dataDir, id string) (*combatsim.Catalog, error) {
	return combatsim.LoadCatalog(filepath.Join(dataDir, "catalogs", id))
}

// compute runs everything the page shows under rules r.
func compute(c config, r *combatsim.Rules, earlier []*Run) (*Run, error) {
	cat, err := loadCatalog(c.dataDir, r.CatalogID)
	if err != nil {
		return nil, err
	}
	if err := combatsim.AuditEffects(cat, r); err != nil {
		return nil, err
	}
	hulls := allHullIDs(cat)
	if c.limit > 0 {
		hulls = hulls[:min(c.limit, len(hulls))]
		if !slices.Contains(hulls, opusMagnaID) {
			hulls = append(hulls, opusMagnaID)
		}
	}
	out := &Run{ID: r.ID, RulesID: r.ID, CatalogID: r.CatalogID, GameVersion: r.GameVersion, Battles: c.opts.Battles, NMax: c.opts.NMax}
	if out.Matrix, out.Unrated, err = BuildMatrix(cat, r, hulls, c.opts); err != nil {
		return nil, err
	}
	if out.HighEnd, err = highEndResults(cat, r, filepath.Join(c.dataDir, "fits"), c.opts); err != nil {
		return nil, err
	}
	if out.MultiOpus, err = multiOpusResults(cat, r, c.opts); err != nil {
		return nil, err
	}
	out.Steps = map[string]map[string]map[string]Breakdown{}
	for _, base := range stepBases(earlier) {
		fmt.Printf("splitting the change since %s\n", base.ID)
		if out.Steps[base.ID], err = steps(c, base, cat, hulls); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// stepBases picks the earlier runs whose difference gets split into parts:
// the first one ever and the latest.
func stepBases(earlier []*Run) []*Run {
	switch n := len(earlier); n {
	case 0, 1:
		return earlier
	default:
		return []*Run{earlier[0], earlier[n-1]}
	}
}

// steps fills in the two points between base and the current run.
func steps(c config, base *Run, cat *combatsim.Catalog, hulls []string) (map[string]map[string]Breakdown, error) {
	rules, baseCat, err := loadRules(c.dataDir, base.RulesID)
	if err != nil {
		return nil, err
	}
	known := slices.DeleteFunc(slices.Clone(hulls), func(id string) bool { return baseCat.Ships[id] == nil })
	fixes, _, err := BuildMatrix(baseCat, rules, known, c.opts)
	if err != nil {
		return nil, err
	}
	ships, _, err := BuildMatrix(cat, rules, known, c.opts)
	if err != nil {
		return nil, err
	}
	out := map[string]map[string]Breakdown{}
	for _, id := range known {
		out[id] = map[string]Breakdown{}
		for _, s := range starterColumnIDs() {
			out[id][s] = Breakdown{Fixes: cellPtr(&fixes, id, s), Ships: cellPtr(&ships, id, s)}
		}
	}
	return out, nil
}

func cellPtr(m *Matrix, defID, atkID string) *int {
	if n, ok := m.cell(defID, atkID); ok {
		return &n
	}
	return nil
}

func run(c config) error {
	rules, err := combatsim.LatestRules(filepath.Join(c.dataDir, "rules"))
	if err != nil {
		return err
	}
	saved, err := LoadRuns(c.runsDir)
	if err != nil {
		return err
	}
	if !c.renderOnly {
		exists := slices.ContainsFunc(saved, func(r *Run) bool { return r.ID == rules.ID })
		if exists && !c.replace {
			return fmt.Errorf("run %s is already saved; pass -replace to redo it or -render-only to rebuild the page", rules.ID)
		}
		earlier := slices.DeleteFunc(saved, func(r *Run) bool { return r.ID >= rules.ID })
		cur, err := compute(c, rules, earlier)
		if err != nil {
			return err
		}
		if err := SaveRun(c.runsDir, cur, c.replace); err != nil {
			return err
		}
		fmt.Printf("saved run %s (%s): %d hulls rated, %d not\n", cur.ID, cur.GameVersion, len(cur.Matrix.Rows), len(cur.Unrated))
		if saved, err = LoadRuns(c.runsDir); err != nil {
			return err
		}
	}
	if len(saved) == 0 {
		return errors.New("no saved runs to render")
	}
	if c.page == "" {
		return nil
	}
	byID := map[string]*combatsim.Rules{}
	for _, r := range saved {
		if byID[r.RulesID], err = combatsim.LoadRules(filepath.Join(c.dataDir, "rules", r.RulesID+".json")); err != nil {
			return err
		}
	}
	html, err := RenderPage(saved, byID)
	if err != nil {
		return fmt.Errorf("render page: %w", err)
	}
	if err := os.WriteFile(c.page, []byte(html), 0o644); err != nil {
		return err
	}
	fmt.Printf("wrote %s\n", c.page)
	return nil
}

func main() {
	c := config{opts: crossOpts{MaxTicks: defaultMaxTicks}}
	flag.StringVar(&c.dataDir, "data", "data/combat-sim", "directory with rules, catalogs and fits")
	flag.StringVar(&c.runsDir, "runs", "data/combat-sim/runs", "directory of saved runs")
	flag.StringVar(&c.page, "page", "kb/did_you_know/last_stand.html", "HTML output path (empty = skip)")
	flag.IntVar(&c.opts.Battles, "battles", 300, "battles per probed swarm size")
	flag.IntVar(&c.opts.NMax, "n-max", 25000, "largest swarm size probed before reporting ∞")
	flag.IntVar(&c.limit, "limit", 0, "rate only the first N hulls, for a quick trial (0 = all; use with -runs elsewhere)")
	flag.BoolVar(&c.replace, "replace", false, "overwrite the saved run for the newest rules")
	flag.BoolVar(&c.renderOnly, "render-only", false, "rebuild the page from saved runs without simulating")
	flag.Parse()

	if err := run(c); err != nil {
		fmt.Fprintln(os.Stderr, "generate-last-stand:", err)
		os.Exit(1)
	}
}
