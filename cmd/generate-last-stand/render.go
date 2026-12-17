package main

import (
	"cmp"
	_ "embed"
	"errors"
	"fmt"
	"html/template"
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/rsned/spacemolt-kb/internal/kbnav"
	"github.com/rsned/spacemolt-kb/pkg/combatsim"
)

//go:embed page.tmpl.html
var pageTemplate string

// empireDisplay renders an empire id as its display name.
var empireDisplay = map[string]string{
	"crimson":  "Crimson",
	"nebula":   "Nebula",
	"outerrim": "Outer-Rim",
	"solarian": "Solarian",
	"voidborn": "Voidborn",
}

// nText shows a crossover: 0 means no swarm size won.
func nText(n int) string {
	if n == 0 {
		return "∞"
	}
	return strconv.Itoa(n)
}

// nOrNA shows a crossover that may not exist.
func nOrNA(n int, ok bool) string {
	if !ok {
		return "n/a"
	}
	return nText(n)
}

// joinNames lists names as "A, B and C".
func joinNames(names []string) string {
	if len(names) < 2 {
		return strings.Join(names, "")
	}
	return strings.Join(names[:len(names)-1], ", ") + " and " + names[len(names)-1]
}

// monthOf turns a run id such as 2026-12-17 into "December 2026".
func monthOf(id string) string {
	t, err := time.Parse(time.DateOnly, id)
	if err != nil {
		return id
	}
	return t.Format("January 2006")
}

type tableRow struct {
	Name, Note string
	N          []string // one per starter, in column order
}

type opusCell struct {
	Ship, Empire, N string
	Kills           int
}

type opusView struct {
	Name, Class string
	Tier        int
	Cells       []opusCell
}

func buildOpus(m *Matrix, cols []Column) *opusView {
	row := m.row(opusMagnaID)
	if row == nil {
		return nil
	}
	v := &opusView{Name: row.Name, Tier: row.Tier, Class: row.Class}
	for _, c := range cols {
		if cell := row.Cells[c.ID]; cell != nil {
			v.Cells = append(v.Cells, opusCell{c.Name, c.Empire, nText(cell.N), cell.MedianKills})
		}
	}
	return v
}

// toughView lists the hulls that need the biggest swarms.
type toughView struct {
	Rows     []tableRow // Note is "‡" for hulls resting on the untested rule
	OpusRank int        // 0 = not rated
	// OpusRankWithout is its rank if retaliation did nothing; 0 = the same.
	OpusRankWithout int
	Shock           *shockNote
}

// shockNote says what the toughest retaliating hull would need if its
// retaliation did nothing.
type shockNote struct {
	Name, With, Without string
}

const toughCount = 5

type ranked struct {
	row *Row
	sum float64
}

// rankHulls orders hulls by the swarms they need, toughest first.
func rankHulls(m *Matrix, ns func(*Row) map[string]int) []ranked {
	var rs []ranked
	for i := range m.Rows {
		sum := 0.0
		for _, n := range ns(&m.Rows[i]) {
			if n == 0 {
				sum = math.Inf(1)
				break
			}
			sum += float64(n)
		}
		rs = append(rs, ranked{&m.Rows[i], sum})
	}
	slices.SortFunc(rs, func(a, b ranked) int {
		return cmp.Or(cmp.Compare(b.sum, a.sum), strings.Compare(a.row.Name, b.row.Name))
	})
	return rs
}

// opusRank is Opus Magna's place in rs, or 0.
func opusRank(rs []ranked) int {
	return 1 + slices.IndexFunc(rs, func(r ranked) bool { return r.row.ShipID == opusMagnaID })
}

func buildTough(m *Matrix, cols []Column) *toughView {
	rs := rankHulls(m, cellNs)
	v := &toughView{OpusRank: opusRank(rs)}
	if alt := opusRank(rankHulls(m, func(r *Row) map[string]int {
		if r.WithoutShock != nil {
			return r.WithoutShock
		}
		return cellNs(r)
	})); alt != v.OpusRank {
		v.OpusRankWithout = alt
	}
	for _, r := range rs[:min(toughCount, len(rs))] {
		row := nRow(r.row.Name, "", cellNs(r.row), cols)
		if r.row.WithoutShock != nil {
			row.Note = "‡"
			if v.Shock == nil {
				v.Shock = &shockNote{r.row.Name, nRange(cellNs(r.row)), nRange(r.row.WithoutShock)}
			}
		}
		v.Rows = append(v.Rows, row)
	}
	return v
}

// nRange shows the smallest and largest crossover, e.g. "27 to 39".
func nRange(ns map[string]int) string {
	lo, hi := math.MaxInt, 0
	for _, n := range ns {
		if n == 0 {
			n = math.MaxInt
		}
		lo, hi = min(lo, n), max(hi, n)
	}
	text := func(n int) string {
		if n == math.MaxInt {
			return "∞"
		}
		return strconv.Itoa(n)
	}
	if lo == hi {
		return text(lo)
	}
	return text(lo) + " to " + text(hi)
}

// spreadView names the swarms an Opus Magna falls to fastest and slowest.
type spreadView struct {
	Low, High   string
	LowN, HighN string
}

func buildSpread(m *Matrix, cols []Column) *spreadView {
	byN := map[int][]string{}
	for _, c := range cols {
		if n, ok := m.cell(opusMagnaID, c.ID); ok {
			if n == 0 {
				n = math.MaxInt
			}
			byN[n] = append(byN[n], c.Name)
		}
	}
	if len(byN) < 2 {
		return nil
	}
	ns := slices.Sorted(maps.Keys(byN))
	text := func(n int) string {
		if n == math.MaxInt {
			return "∞"
		}
		return strconv.Itoa(n)
	}
	low, high := ns[0], ns[len(ns)-1]
	return &spreadView{Low: joinNames(byN[low]), High: joinNames(byN[high]), LowN: text(low), HighN: text(high)}
}

type highEndView struct {
	Rows []tableRow
	Best string // best ratio to the stock ship, e.g. "2.1"
}

func nRow(name, note string, ns map[string]int, cols []Column) tableRow {
	r := tableRow{Name: name, Note: note}
	for _, c := range cols {
		n, ok := ns[c.ID]
		r.N = append(r.N, nOrNA(n, ok))
	}
	return r
}

func buildHighEnd(run *Run, cols []Column) *highEndView {
	stock := run.Matrix.row(opusMagnaID)
	if len(run.HighEnd) == 0 || stock == nil {
		return nil
	}
	stockN := cellNs(stock)
	v := &highEndView{Rows: []tableRow{nRow("Stock", "The ship as the shipyard sells it, with an unskilled pilot.", stockN, cols)}}
	best := 0.0
	for _, hc := range highEndCases {
		i := slices.IndexFunc(run.HighEnd, func(c HighEndCase) bool { return c.ID == hc.ID })
		if i < 0 {
			continue
		}
		ns := run.HighEnd[i].N
		v.Rows = append(v.Rows, nRow(hc.Name, hc.Note, ns, cols))
		if was, now, ok := averages(stockN, ns); ok {
			best = max(best, now/was)
		}
	}
	if best > 1 {
		v.Best = strconv.FormatFloat(best, 'f', 1, 64)
	}
	return v
}

// averages returns the mean crossover over the starters both sides have. ok
// is false if any of them is ∞ or there are none.
func averages(was, now map[string]int) (a, b float64, ok bool) {
	n := 0
	for id, w := range was {
		v, both := now[id]
		if !both {
			continue
		}
		if w == 0 || v == 0 {
			return 0, 0, false
		}
		a, b, n = a+float64(w), b+float64(v), n+1
	}
	if n == 0 {
		return 0, 0, false
	}
	return a / float64(n), b / float64(n), true
}

type multiRow struct {
	D                                  int
	Dogpile, DogpileX, Spread, SpreadX string
}

type multiView struct {
	N1   string
	Rows []multiRow
}

func times(n, base int) string {
	if n == 0 || base == 0 {
		return "n/a"
	}
	return fmt.Sprintf("%.2f×", float64(n)/float64(base))
}

func buildMulti(d *MultiOpusData) *multiView {
	if d == nil {
		return nil
	}
	v := &multiView{N1: nText(d.N1)}
	for _, r := range d.Rows {
		v.Rows = append(v.Rows, multiRow{r.D, nText(r.DogpileN), times(r.DogpileN, d.N1), nText(r.SpreadN), times(r.SpreadN, d.N1)})
	}
	return v
}

// twoOpus is how many times the swarm two dreadnoughts need, as a range if
// the targeting choice matters, or "" when they need at least twice as many.
func twoOpus(d *MultiOpusData) string {
	if d == nil || d.N1 == 0 || len(d.Rows) == 0 || d.Rows[0].DogpileN == 0 || d.Rows[0].SpreadN == 0 {
		return ""
	}
	a, b := float64(d.Rows[0].DogpileN)/float64(d.N1), float64(d.Rows[0].SpreadN)/float64(d.N1)
	if a > b {
		a, b = b, a
	}
	if b >= 1.95 {
		return ""
	}
	lo, hi := fmt.Sprintf("%.1f", a), fmt.Sprintf("%.1f", b)
	if lo == hi {
		return lo
	}
	return lo + " to " + hi
}

type lowEndView struct {
	FiniteCount, OneCount, LeTwoCount int
	FragileHulls                      string
	MirrorCols                        []string
	Mirror                            []tableRow
}

// maxFragileHulls caps how many example hulls the low-end callout names.
const maxFragileHulls = 6

func buildLowEnd(m *Matrix, cols []Column) *lowEndView {
	v := &lowEndView{}
	var fragile []*Row
	for i := range m.Rows {
		r := &m.Rows[i]
		ones := 0
		for _, c := range r.Cells {
			if c == nil || c.N == 0 {
				continue
			}
			v.FiniteCount++
			if c.N <= 2 {
				v.LeTwoCount++
			}
			if c.N == 1 {
				v.OneCount++
				ones++
			}
		}
		if ones == len(cols) {
			fragile = append(fragile, r)
		}
	}
	if v.FiniteCount == 0 {
		return nil
	}
	slices.SortFunc(fragile, func(a, b *Row) int {
		return cmp.Or(cmp.Compare(b.Tier, a.Tier), cmp.Compare(a.Name, b.Name)) // biggest surprises first
	})
	var names []string
	for _, r := range fragile[:min(len(fragile), maxFragileHulls)] {
		names = append(names, r.Name)
	}
	v.FragileHulls = joinNames(names)
	for _, c := range cols {
		v.MirrorCols = append(v.MirrorCols, c.Name)
		if r := m.row(c.ID); r != nil {
			v.Mirror = append(v.Mirror, nRow(r.Name, "", cellNs(r), cols))
		}
	}
	return v
}

type damageCard struct{ Name, Text string }

// damageOrder is the display order of the damage type cards.
var damageOrder = []string{"kinetic", "energy", "explosive", "thermal", "em", "void"}

func buildDamageTypes(r *combatsim.Rules) []damageCard {
	var out []damageCard
	for _, id := range damageOrder {
		dt, ok := r.DamageTypes[id]
		if !ok {
			continue
		}
		var parts []string
		if dt.DamageMult != 1 {
			parts = append(parts, fmt.Sprintf("Deals %s of its listed damage.", percent(dt.DamageMult)))
		}
		if dt.ShieldEff == 0 {
			parts = append(parts, "Skips shields.")
		} else {
			parts = append(parts, fmt.Sprintf("%s to shields.", percent(dt.ShieldEff)))
		}
		parts = append(parts, fmt.Sprintf("Armor counts at %s.", percent(dt.ArmorMult)))
		if d := r.EMDisruption; id == "em" && d.Ticks > 0 {
			parts = append(parts, fmt.Sprintf("Any hit also costs the target %d%% damage and %d%% speed for %d ticks.", d.DamagePct, d.SpeedPct, d.Ticks))
		}
		name := strings.ToUpper(id)
		if id != "em" {
			name = name[:1] + id[1:]
		}
		out = append(out, damageCard{name, strings.Join(parts, " ")})
	}
	return out
}

func percent(f float64) string { return fmt.Sprintf("%.0f%%", f*100) }

func assumptions(r *combatsim.Rules) []string {
	out := []string{
		"Every ship flies its stock fit with an unskilled pilot, apart from the High-End ships.",
		"Every pilot is from their ship's own empire and gets that empire's bonus" + bonusText(r) + ". The game ties the bonus to the pilot, so a ship flown by someone else will differ a little.",
		"Ships start 6 steps apart and close one step a tick to point-blank. A gun fires once its target is within reach.",
		"Every ship shoots at one target per tick and stays in fire stance. The swarm shoots first each tick, so an even match leans its way.",
		"A hit always does at least 1 damage. We have seen one logged hit that should have done nothing and did 1, so this is a guess.",
		"Standard ammo, unlimited, with one idle tick to reload an empty magazine.",
	}
	if r.RegenQuietTicks > 0 {
		out = append(out, fmt.Sprintf("Shields recharge only after %d ticks without damage, so never while a swarm is on you.", r.RegenQuietTicks))
	}
	return out
}

func bonusText(r *combatsim.Rules) string {
	var parts []string
	for _, id := range slices.Sorted(maps.Keys(r.EmpireBonus)) {
		b := r.EmpireBonus[id]
		var what []string
		if b.DamagePct > 0 {
			what = append(what, fmt.Sprintf("%d%% damage", b.DamagePct))
		}
		if b.ShieldPct > 0 {
			what = append(what, fmt.Sprintf("%d%% shield", b.ShieldPct))
		}
		if len(what) > 0 {
			parts = append(parts, empireDisplay[id]+" "+joinNames(what))
		}
	}
	if len(parts) == 0 {
		return ""
	}
	return " (" + strings.Join(parts, "; ") + ")"
}

type unratedHull struct{ Name, Why string }

func buildUnrated(run *Run) []unratedHull {
	var out []unratedHull
	for _, id := range slices.Sorted(maps.Keys(run.Unrated)) {
		out = append(out, unratedHull{hullTitle(id), strings.TrimPrefix(run.Unrated[id], "hull "+id+": ")})
	}
	return out
}

// hullTitle makes a readable name from a hull id.
func hullTitle(id string) string {
	words := strings.Split(id, "_")
	for i, w := range words {
		if w != "" {
			words[i] = strings.ToUpper(w[:1]) + w[1:]
		}
	}
	return strings.Join(words, " ")
}

// pageData is everything page.tmpl.html shows.
type pageData struct {
	Title, Version, RunDate string
	RowCount, Battles       int
	NMax                    string
	SiteHeader              template.HTML
	Columns                 []Column
	Opus                    *opusView
	Tough                   *toughView
	Spread                  *spreadView
	HighEnd                 *highEndView
	MultiOpus               *multiView
	TwoOpusX                string
	LowEnd                  *lowEndView
	OneType                 string // the damage type all starters share, if they do
	BonusLost               string
	DamageTypes             []damageCard
	Assumptions             []string
	NotModelled             string
	NotModelledBy           map[string]string
	Unrated                 []unratedHull
	Changes                 *changesView
	ChangeData              []changeSet
	Matrix                  *Matrix
}

// RenderPage builds the page from every saved run, oldest first, and the
// rules each ran under. The newest run is the page; the oldest is what it is
// compared with. The result depends on nothing else.
func RenderPage(runs []*Run, rules map[string]*combatsim.Rules) (string, error) {
	if len(runs) == 0 {
		return "", errors.New("no runs")
	}
	cur := runs[len(runs)-1]
	r := rules[cur.RulesID]
	if r == nil {
		return "", fmt.Errorf("no rules %s for run %s", cur.RulesID, cur.ID)
	}
	m := &cur.Matrix
	cols := slices.Clone(m.Columns)
	var lost []string
	types := map[string]bool{}
	for i := range cols {
		c := &cols[i]
		if name, ok := empireDisplay[c.Empire]; ok {
			c.Empire = name
		}
		if c.BonusLost {
			lost = append(lost, c.Name)
		}
		types[c.DamageType] = true
	}

	d := pageData{
		Title: "Last Stand: Swarm vs Dreadnought", Version: cur.GameVersion, RunDate: monthOf(cur.ID),
		RowCount: len(m.Rows), Battles: cur.Battles, NMax: thousands(cur.NMax),
		SiteHeader: template.HTML(kbnav.Header("../")), //nolint:gosec // our own markup
		Columns:    cols, Opus: buildOpus(m, cols), Tough: buildTough(m, cols), Spread: buildSpread(m, cols),
		HighEnd: buildHighEnd(cur, cols), MultiOpus: buildMulti(cur.MultiOpus), TwoOpusX: twoOpus(cur.MultiOpus),
		LowEnd: buildLowEnd(m, cols), BonusLost: joinNames(lost), DamageTypes: buildDamageTypes(r),
		Assumptions: assumptions(r), NotModelledBy: r.NotModelled, Unrated: buildUnrated(cur), Matrix: m,
	}
	if len(types) == 1 {
		d.OneType = cols[0].DamageType
	}
	used := map[string]bool{}
	for i := range m.Rows {
		for _, k := range m.Rows[i].Unmodelled {
			used[r.NotModelled[k]] = true
		}
	}
	d.NotModelled = strings.Join(slices.Sorted(maps.Keys(used)), ", ")
	if len(runs) > 1 {
		d.Changes, d.ChangeData = buildChanges(runs, rules, cols)
	}

	tmpl, err := template.New("last_stand").Parse(pageTemplate)
	if err != nil {
		return "", fmt.Errorf("parse template: %w", err)
	}
	var buf strings.Builder
	if err := tmpl.Execute(&buf, d); err != nil {
		return "", fmt.Errorf("execute template: %w", err)
	}
	return buf.String(), nil
}

// thousands writes 25000 as 25,000.
func thousands(n int) string {
	s := strconv.Itoa(n)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s
}
