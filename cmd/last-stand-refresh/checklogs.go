package main

import (
	"errors"
	"flag"
	"fmt"
	"maps"
	"path/filepath"
	"slices"

	"github.com/rsned/spacemolt-kb/pkg/combatsim"
)

const dataDir = "data/combat-sim"

// passPct is the share of volleys that must match before new numbers are
// published.
const passPct = 95

// rulesFor loads path, or the newest rules file when path is empty.
func rulesFor(path string) (*combatsim.Rules, error) {
	if path == "" {
		return combatsim.LatestRules(filepath.Join(dataDir, "rules"))
	}
	return combatsim.LoadRules(path)
}

// checkLogs replays logs under r and fails if too few volleys match.
func checkLogs(r *combatsim.Rules, cat *combatsim.Catalog, logs []string, showMisses int) error {
	total := combatsim.NewReplayReport()
	for _, path := range logs {
		rep, err := combatsim.ReplayLog(path, cat, r)
		if err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		fmt.Printf("%-44s %4d of %4d volleys within 1 point\n", filepath.Base(path), rep.Within1, rep.Covered)
		total.Add(rep)
	}
	if total.Covered == 0 {
		return errors.New("none of these logs has a volley the simulator can check")
	}
	fmt.Printf("\nAll logs: %d of %d within 1 point (%.1f%%)\n", total.Within1, total.Covered, pct(total.Within1, total.Covered))
	fmt.Printf("Total damage: predicted %d, logged %d\n", total.PredictedTotal, total.LoggedTotal)
	fmt.Printf("Reflected hits exact: %d of %d\n\nBy mechanic:\n", total.Reflected[0], total.Reflected[1])
	for _, k := range slices.Sorted(maps.Keys(total.ByMechanic)) {
		v := total.ByMechanic[k]
		fmt.Printf("  %-22s %4d of %4d\n", k, v[0], v[1])
	}
	fmt.Println("\nNot checked:")
	for _, k := range slices.Sorted(maps.Keys(total.Excluded)) {
		fmt.Printf("  %-40s %4d\n", k, total.Excluded[k])
	}
	if n := min(showMisses, len(total.Misses)); n > 0 {
		fmt.Printf("\nFirst %d misses of %d:\n", n, len(total.Misses))
		for _, m := range total.Misses[:n] {
			fmt.Println("  " + m)
		}
	}
	if pct(total.Within1, total.Covered) < passPct {
		return fmt.Errorf("under %d%% of volleys match: the rules file is wrong somewhere, so do not publish", passPct)
	}
	return nil
}

func pct(n, of int) float64 { return 100 * float64(n) / float64(of) }

func runCheckLogs(args []string) error {
	fs := flag.NewFlagSet("check-logs", flag.ExitOnError)
	rules := fs.String("rules", "", "rules file (default: the newest)")
	misses := fs.Int("misses", 10, "how many mismatched volleys to print")
	_ = fs.Parse(args) // ExitOnError
	if fs.NArg() == 0 {
		return errors.New("name at least one .raw.json battle log")
	}
	r, err := rulesFor(*rules)
	if err != nil {
		return err
	}
	cat, err := combatsim.LoadCatalog(filepath.Join(dataDir, "catalogs", r.CatalogID))
	if err != nil {
		return err
	}
	return checkLogs(r, cat, fs.Args(), *misses)
}
