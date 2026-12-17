package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/rsned/spacemolt-kb/pkg/combatsim"
)

const testData = "../../data/combat-sim"

func TestParseChangelog(t *testing.T) {
	raw, err := os.ReadFile("testdata/changelog.html")
	if err != nil {
		t.Fatal(err)
	}
	rels := parseChangelog(string(raw))
	if len(rels) != 2 {
		t.Fatalf("got %d releases, want 2", len(rels))
	}
	i := slices.IndexFunc(rels, func(r release) bool { return r.Version == "0.593.0" })
	if i < 0 || rels[i].Date == "" {
		t.Fatalf("v0.593.0 missing or undated: %+v", rels)
	}
	if !slices.ContainsFunc(rels[i].Notes, func(n string) bool {
		return strings.HasPrefix(n, "Every weapon now rolls its own hit") && combatRE.MatchString(n)
	}) {
		t.Errorf("per-weapon hit note not found or filtered out: %q", rels[i].Notes)
	}
	if n := "Market orders now show the station name."; combatRE.MatchString(n) {
		t.Errorf("combat filter keeps %q", n)
	}
}

func TestCompareVersions(t *testing.T) {
	ordered := []string{"0.99.0", "0.100.0", "v0.801.1", "0.801.2", "0.801.10", "1.0.0"}
	for i := range len(ordered) - 1 {
		if compareVersions(ordered[i], ordered[i+1]) >= 0 {
			t.Errorf("%s should come before %s", ordered[i], ordered[i+1])
		}
	}
}

func page(versions ...string) string {
	var b strings.Builder
	for _, v := range versions {
		fmt.Fprintf(&b, `<article id="v%s"><ul><li class="x_releaseNote">note &amp; %s</li></ul></article>`, v, v)
	}
	return b.String()
}

func TestReleasesSince(t *testing.T) {
	pages := []string{page("0.101.0", "0.100.0"), page("0.100.0", "0.99.0"), page("0.98.0")}
	fetch := func(n int) (string, error) {
		if n > 2 {
			return "", errors.New("read past the version asked for")
		}
		return pages[n-1], nil
	}
	rels, err := releasesSince("0.99.0", fetch)
	if err != nil {
		t.Fatal(err)
	}
	if len(rels) != 2 || rels[1].Version != "0.100.0" || rels[0].Notes[0] != "note & 0.101.0" {
		t.Errorf("got %+v", rels)
	}
	if _, err := releasesSince("0.1.0", func(int) (string, error) { return "<html></html>", nil }); err == nil || !strings.Contains(err.Error(), "layout") {
		t.Errorf("a page with no releases gave %v", err)
	}
	if _, err := releasesSince("0.1.0", func(int) (string, error) { return `<article id="v0.5.0"></article>`, nil }); err == nil {
		t.Error("a release with no notes passed silently")
	}
}

func TestCatalogDiff(t *testing.T) {
	d, err := diffCatalogs(testData+"/catalogs/2026-08-27", testData+"/catalogs/2026-12-17")
	if err != nil {
		t.Fatal(err)
	}
	if len(d.NewHulls) != 57 || len(d.GoneHulls) != 0 {
		t.Errorf("%d new and %d removed hulls, want 57 and 0", len(d.NewHulls), len(d.GoneHulls))
	}
	if !slices.ContainsFunc(d.Starters, func(l string) bool {
		return strings.HasPrefix(l, "shard: default_modules") && strings.Contains(l, "pulse_laser_i")
	}) {
		t.Errorf("Shard's new guns missing from %q", d.Starters)
	}
	for _, l := range slices.Concat(d.Starters, d.Hulls, d.Modules) {
		if strings.Contains(l, ": description ") || strings.Contains(l, ": build_materials ") {
			t.Errorf("noise in the diff: %s", l)
		}
	}
	if len(d.Modules) == 0 {
		t.Error("no weapon or module changes found")
	}
}

func TestCheckLogs(t *testing.T) {
	r, err := combatsim.LoadRules(testData + "/rules/2026-12-17.json")
	if err != nil {
		t.Fatal(err)
	}
	cat, err := combatsim.LoadCatalog(testData + "/catalogs/2026-12-17")
	if err != nil {
		t.Fatal(err)
	}
	logs, err := filepath.Glob("../../data/battles/arena/*.raw.json")
	if err != nil || len(logs) != 5 {
		t.Fatalf("arena logs: %v %v", logs, err)
	}
	if err := checkLogs(r, cat, logs, 0); err != nil {
		t.Errorf("today's rules fail today's battle: %v", err)
	}
	energy := r.DamageTypes["energy"]
	energy.ShieldEff = 0.75 // September's value
	r.DamageTypes["energy"] = energy
	if err := checkLogs(r, cat, logs, 0); err == nil {
		t.Error("out-of-date rules passed")
	}

	r, err = combatsim.LoadRules(testData + "/rules/2026-12-17.json")
	if err != nil {
		t.Fatal(err)
	}
	r.FlatStacking = combatsim.StackSum
	if err := checkLogs(r, cat, logs, 0); err == nil || !strings.Contains(err.Error(), combatsim.CheckFlat) {
		t.Errorf("wrong stacking rule gave %v", err)
	}
}
