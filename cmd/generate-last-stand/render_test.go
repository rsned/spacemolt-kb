package main

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/rsned/spacemolt-kb/pkg/combatsim"
)

// testPage renders the September run against a small run under today's rules.
func testPage(t *testing.T) (string, []*Run, map[string]*combatsim.Rules) {
	t.Helper()
	old, _ := testRules(t, "2026-09-02")
	r, cat := testRules(t, "2026-12-17")
	base := septemberRun(t)
	cur := &Run{ID: r.ID, RulesID: r.ID, CatalogID: r.CatalogID, GameVersion: r.GameVersion, Battles: quick.Battles, NMax: quick.NMax}
	var fresh string // a hull September did not have
	for _, id := range allHullIDs(cat) {
		if base.Matrix.row(id) == nil && base.Unrated[id] == "" {
			if _, err := combatsim.StockCombatant(id, cat, r); err == nil {
				fresh = id
				break
			}
		}
	}
	var err error
	if cur.Matrix, cur.Unrated, err = BuildMatrix(cat, r, append(starterColumnIDs(), opusMagnaID, "counterexample", "hegemon", "civitas", fresh), quick); err != nil {
		t.Fatal(err)
	}
	if cur.HighEnd, err = highEndResults(cat, r, testData+"/fits", quick); err != nil {
		t.Fatal(err)
	}
	cur.MultiOpus = &MultiOpusData{N1: 50, Rows: []MultiOpusRow{{2, 75, 85}}}
	runs, rules := []*Run{base, cur}, map[string]*combatsim.Rules{old.ID: old, r.ID: r}
	html, err := RenderPage(runs, rules)
	if err != nil {
		t.Fatal(err)
	}
	return html, runs, rules
}

func TestRenderPage(t *testing.T) {
	html, runs, rules := testPage(t)

	t.Run("sections", func(t *testing.T) {
		for _, want := range []string{
			"<title", "smui.css", "v0.801.1", `id="matrix"`, `id="ls-high-end"`, `id="ls-multi-opus"`,
			`id="ls-low-end"`, `id="ls-assumptions"`, "Counterexample", "1.5 to 1.7 times",
		} {
			if !strings.Contains(html, want) {
				t.Errorf("page lacks %q", want)
			}
		}
	})

	t.Run("no stale claims", func(t *testing.T) {
		for _, old := range []string{"Only 75%", "two-autocannon", "335 hulls", "1.3&ndash;2", "no capital weapon bonus", "ZgotmplZ", "<no value>"} {
			if strings.Contains(html, old) {
				t.Errorf("page still says %q", old)
			}
		}
	})

	t.Run("comparison is last", func(t *testing.T) {
		changes := strings.Index(html, `id="ls-changes"`)
		for _, before := range []string{`id="matrix"`, `id="ls-notes"`, `id="ls-assumptions"`} {
			if i := strings.Index(html, before); i < 0 || i > changes {
				t.Errorf("%s does not come before the comparison", before)
			}
		}
		now, _ := runs[1].Matrix.cell(opusMagnaID, "shard")
		steps := html[changes:]
		for _, want := range []string{"September 2026, as published", `<td class="ls-num">32</td>`, fmt.Sprintf(`<td class="ls-num">%d</td>`, now), `"state":"new"`, `"state":"gone"`, `"state":"unrated_then"`} {
			if !strings.Contains(steps, want) {
				t.Errorf("comparison lacks %q", want)
			}
		}
	})

	t.Run("deterministic", func(t *testing.T) {
		again, err := RenderPage(runs, rules)
		if err != nil {
			t.Fatal(err)
		}
		if again != html {
			t.Error("two renders of the same runs differ")
		}
	})

	t.Run("first run alone has no comparison", func(t *testing.T) {
		alone, err := RenderPage(runs[1:], rules)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(alone, `id="ls-changes"`) || strings.Contains(alone, `href="#ls-changes"`) {
			t.Error("comparison shown with nothing to compare")
		}
	})

	t.Run("stations are not rated", func(t *testing.T) {
		if !strings.Contains(html, "Civitas (a mobile station") {
			t.Error("Civitas is not listed as unrated with its reason")
		}
	})

	t.Run("run picker only with three runs", func(t *testing.T) {
		option := regexp.MustCompile(`<option value="2026-\d\d-\d\d">`)
		if option.MatchString(html) {
			t.Error("picker shown with two runs")
		}
		if !strings.Contains(html, `<div class="ls-field" style="display:none"><label for="c-base">`) {
			t.Error("empty picker is not hidden")
		}
		mid := *runs[0]
		mid.ID = "2026-10-01"
		three, err := RenderPage([]*Run{runs[0], &mid, runs[1]}, rules)
		if err != nil {
			t.Fatal(err)
		}
		if n := len(option.FindAllString(three, -1)); n != 2 {
			t.Errorf("picker has %d runs, want 2", n)
		}
	})
}

// TestToughestMarksUntestedRule: a hull that tops the list only because of
// retaliation damage nobody has seen in a log must say so.
func TestToughestMarksUntestedRule(t *testing.T) {
	r, cat := testRules(t, "2026-12-17")
	shock := r.Mechanics[combatsim.MechShock]
	shock.Status = combatsim.StatusDocumented // as it was before battle cd62dec9
	r.Mechanics[combatsim.MechShock] = shock
	m, _, err := BuildMatrix(cat, r, []string{"hegemon", opusMagnaID, "shard"}, quick)
	if err != nil {
		t.Fatal(err)
	}
	v := buildTough(&m, m.Columns)
	if v.Rows[0].Name != "Hegemon" || v.Rows[0].Note != "‡" || v.Shock == nil || v.Shock.Name != "Hegemon" || v.OpusRank != 2 || v.OpusRankWithout != 1 {
		t.Fatalf("got %+v", v)
	}
	if a, b := m.row("hegemon").WithoutShock["prospect"], m.row("hegemon").Cells["prospect"].N; a == 0 || a >= b {
		t.Errorf("without retaliation N=%d, with %d; want fewer", a, b)
	}

	shock.Status = combatsim.StatusMeasured
	r.Mechanics[combatsim.MechShock] = shock
	if m, _, err = BuildMatrix(cat, r, []string{"hegemon"}, quick); err != nil {
		t.Fatal(err)
	}
	if buildTough(&m, m.Columns).Shock != nil {
		t.Error("still marked untested once a log has confirmed the rule")
	}
}

func TestDamageTypesFromRules(t *testing.T) {
	r, _ := testRules(t, "2026-12-17")
	cards := buildDamageTypes(r)
	if len(cards) != 6 {
		t.Fatalf("got %d cards, want 6", len(cards))
	}
	energy := r.DamageTypes["energy"]
	energy.ShieldEff = 0.42
	r.DamageTypes["energy"] = energy
	for _, c := range buildDamageTypes(r) {
		if c.Name == "Energy" && !strings.Contains(c.Text, "42% to shields") {
			t.Errorf("energy card ignores the rules: %q", c.Text)
		}
		if c.Name == "EM" && !strings.Contains(c.Text, "20% damage and 30% speed for 2 ticks") {
			t.Errorf("EM card lacks disruption: %q", c.Text)
		}
	}
}

func TestSmallHelpers(t *testing.T) {
	for in, want := range map[int]string{0: "0", 999: "999", 25000: "25,000", 1234567: "1,234,567"} {
		if got := thousands(in); got != want {
			t.Errorf("thousands(%d) = %q, want %q", in, got, want)
		}
	}
	if got := joinNames([]string{"a", "b", "c"}); got != "a, b and c" {
		t.Errorf("joinNames = %q", got)
	}
}
