package main

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/rsned/spacemolt-kb/pkg/combatsim"
)

type changeLine struct{ Text, Evidence string }

// changeGroup is the changes one run brought.
type changeGroup struct {
	Date  string
	Lines []changeLine
}

type thenNow struct{ Name, Was, Now string }

type runOption struct{ ID, Name string }

// changesView is the "How things have changed" section.
type changesView struct {
	BaseDate, BaseVersion, CurDate string
	Summary                        string
	Game, Ours                     []changeGroup
	Opus                           []tableRow
	Special                        []thenNow
	MoverMin                       int
	Tougher, Easier                []thenNow
	Picker                         []runOption // only with more than one earlier run
}

// changeSet is one earlier run's comparison, as the page's script reads it.
type changeSet struct {
	ID    string       `json:"id"`
	Name  string       `json:"name"`
	Hulls []changeHull `json:"hulls"`
}

type changeHull struct {
	Name  string         `json:"name"`
	Tier  int            `json:"tier"`
	State string         `json:"state"`
	Trend int            `json:"trend,omitempty"` // 1 tougher, -1 easier
	Was   map[string]int `json:"was,omitempty"`
	Now   map[string]int `json:"now,omitempty"`
	Fixes map[string]int `json:"fixes,omitempty"`
	Ships map[string]int `json:"ships,omitempty"`
}

const (
	// moverMin keeps hulls that only went from 1 ship to 2 out of the lists
	// of biggest movers.
	moverMin = 5
	// moverCount is how many movers each list shows.
	moverCount = 5
)

func buildChanges(runs []*Run, rules map[string]*combatsim.Rules, cols []Column) (*changesView, []changeSet) {
	base, cur := runs[0], runs[len(runs)-1]
	v := &changesView{
		BaseDate: monthOf(base.ID), BaseVersion: base.GameVersion, CurDate: monthOf(cur.ID), MoverMin: moverMin,
	}
	for _, run := range runs[1:] {
		if r := rules[run.RulesID]; r != nil {
			if len(r.Changes) > 0 {
				v.Game = append(v.Game, changeGroup{monthOf(run.ID), changeLines(r.Changes)})
			}
			if len(r.Corrections) > 0 {
				v.Ours = append(v.Ours, changeGroup{monthOf(run.ID), changeLines(r.Corrections)})
			}
		}
	}
	hulls := CompareRuns(base, cur)
	v.Summary = summarize(hulls)
	v.Opus = opusSteps(hulls, cols, v.BaseDate)
	v.Special = specialCases(base, cur, cols)
	v.Tougher, v.Easier = movers(hulls)

	var sets []changeSet
	for _, run := range runs[:len(runs)-1] {
		sets = append(sets, newChangeSet(run, cur))
		if len(runs) > 2 {
			v.Picker = append(v.Picker, runOption{run.ID, monthOf(run.ID)})
		}
	}
	return v, sets
}

func changeLines(cs []combatsim.Change) []changeLine {
	how := map[string]string{
		combatsim.StatusMeasured:   "Measured",
		combatsim.StatusDocumented: "Documented, not measured",
		combatsim.StatusAssumed:    "Assumed",
	}
	var out []changeLine
	for _, c := range cs {
		out = append(out, changeLine{c.Text, fmt.Sprintf("%s: %s.", how[c.Status], c.Source)})
	}
	return out
}

func newChangeSet(base, cur *Run) changeSet {
	set := changeSet{ID: base.ID, Name: monthOf(base.ID)}
	for _, h := range CompareRuns(base, cur) {
		ch := changeHull{Name: h.Name, Tier: h.Tier, State: h.State, Was: h.Was, Now: h.Now}
		if h.State == StateBoth {
			ch.Trend = cmp.Compare(trend(h), 0)
		}
		if len(h.Steps) > 0 {
			ch.Fixes, ch.Ships = stepNs(h.Steps)
		}
		set.Hulls = append(set.Hulls, ch)
	}
	slices.SortFunc(set.Hulls, func(a, b changeHull) int { return strings.Compare(a.Name, b.Name) })
	return set
}

func stepNs(steps map[string]Breakdown) (fixes, ships map[string]int) {
	fixes, ships = map[string]int{}, map[string]int{}
	for id, b := range steps {
		if b.Fixes != nil {
			fixes[id] = *b.Fixes
		}
		if b.Ships != nil {
			ships[id] = *b.Ships
		}
	}
	return fixes, ships
}

// trend is the natural log of how much the average swarm grew. Going to or
// from ∞ is an infinite change.
func trend(h HullChange) float64 {
	if was, now, ok := averages(h.Was, h.Now); ok {
		return math.Log(now / was)
	}
	infinite := func(ns map[string]int) int {
		n := 0
		for _, v := range ns {
			if v == 0 {
				n++
			}
		}
		return n
	}
	return math.Inf(cmp.Compare(infinite(h.Now), infinite(h.Was)))
}

func summarize(hulls []HullChange) string {
	var up, down, same, added, gone, unratedThen, unratedNow int
	for _, h := range hulls {
		switch h.State {
		case StateNew:
			added++
		case StateGone:
			gone++
		case StateUnratedThen:
			unratedThen++
		case StateUnratedNow:
			unratedNow++
		default:
			switch t := trend(h); {
			case h.Was == nil || h.Now == nil || t == 0:
				same++
			case t > 0:
				up++
			default:
				down++
			}
		}
	}
	s := fmt.Sprintf("Of %d hulls rated both times, %d now take a bigger swarm, %d a smaller one, and %d the same.", up+down+same, up, down, same)
	if added > 0 {
		s += fmt.Sprintf(" %d are new to the game.", added)
	}
	if unratedThen > 0 {
		s += fmt.Sprintf(" %d existed before but could not be rated then.", unratedThen)
	}
	if unratedNow > 0 {
		s += fmt.Sprintf(" %d can no longer be rated.", unratedNow)
	}
	if gone > 0 {
		s += fmt.Sprintf(" %d are no longer in the game.", gone)
	}
	return s
}

func opusSteps(hulls []HullChange, cols []Column, baseDate string) []tableRow {
	i := slices.IndexFunc(hulls, func(h HullChange) bool { return h.ShipID == opusMagnaID && h.State == StateBoth })
	if i < 0 {
		return nil
	}
	h := hulls[i]
	rows := []tableRow{nRow(baseDate+", as published", "", h.Was, cols)}
	if len(h.Steps) > 0 {
		fixes, ships := stepNs(h.Steps)
		rows = append(rows,
			nRow("After our corrections", "", fixes, cols),
			nRow("Plus today's ships and modules", "", ships, cols),
			nRow("Plus today's rules (now)", "", h.Now, cols))
	} else {
		rows = append(rows, nRow("Now", "", h.Now, cols))
	}
	return rows
}

// specialCases compares the callouts both runs have.
func specialCases(base, cur *Run, cols []Column) []thenNow {
	var out []thenNow
	for _, hc := range highEndCases {
		was := slices.IndexFunc(base.HighEnd, func(c HighEndCase) bool { return c.ID == hc.ID })
		now := slices.IndexFunc(cur.HighEnd, func(c HighEndCase) bool { return c.ID == hc.ID })
		if was < 0 || now < 0 {
			continue
		}
		for _, c := range cols {
			a, okA := base.HighEnd[was].N[c.ID]
			b, okB := cur.HighEnd[now].N[c.ID]
			out = append(out, thenNow{hc.Name + " vs " + c.Name, nOrNA(a, okA), nOrNA(b, okB)})
		}
	}
	if base.MultiOpus == nil || cur.MultiOpus == nil {
		return out
	}
	for _, a := range base.MultiOpus.Rows {
		for _, b := range cur.MultiOpus.Rows {
			if a.D == b.D {
				out = append(out,
					thenNow{fmt.Sprintf("%d Opus Magnas, dogpile", a.D), nText(a.DogpileN), nText(b.DogpileN)},
					thenNow{fmt.Sprintf("%d Opus Magnas, spread", a.D), nText(a.SpreadN), nText(b.SpreadN)})
			}
		}
	}
	return out
}

// movers returns the hulls whose average swarm grew and shrank the most.
func movers(hulls []HullChange) (tougher, easier []thenNow) {
	type mover struct {
		name     string
		was, now float64
	}
	var ms []mover
	for _, h := range hulls {
		if was, now, ok := averages(h.Was, h.Now); ok && h.State == StateBoth && max(was, now) >= moverMin {
			ms = append(ms, mover{h.Name, was, now})
		}
	}
	slices.SortFunc(ms, func(a, b mover) int {
		return cmp.Or(cmp.Compare(b.now/b.was, a.now/a.was), strings.Compare(a.name, b.name))
	})
	text := func(m mover) thenNow {
		return thenNow{m.name, fmt.Sprintf("%.1f", m.was), fmt.Sprintf("%.1f", m.now)}
	}
	for _, m := range ms[:min(moverCount, len(ms))] {
		if m.now > m.was {
			tougher = append(tougher, text(m))
		}
	}
	slices.Reverse(ms)
	for _, m := range ms[:min(moverCount, len(ms))] {
		if m.now < m.was {
			easier = append(easier, text(m))
		}
	}
	return tougher, easier
}
