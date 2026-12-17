package main

import (
	"fmt"
	"hash/fnv"
	"maps"
	"runtime"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/rsned/spacemolt-kb/pkg/combatsim"
)

// Column is one attacker (empire-starter hull) column in the matrix.
type Column struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Empire     string `json:"empire"`
	Weapon     string `json:"weapon"`
	DamageType string `json:"damage_type"`

	Hull   int `json:"hull,omitempty"`
	Shield int `json:"shield,omitempty"`
	Armor  int `json:"armor,omitempty"`
	Speed  int `json:"speed,omitempty"`

	// BonusLost: the pilot's empire damage bonus rounds away to nothing on
	// this ship's guns.
	BonusLost bool `json:"bonus_lost,omitempty"`
}

// starterColumnIDs returns the 5 empire-starter hull ids used as swarm
// attackers, in display order.
func starterColumnIDs() []string {
	return []string{"shard", "prospect", "cobble", "theoria", "threshold"}
}

// starterEmpire maps each empire-starter attacker id to its owning empire.
var starterEmpire = map[string]string{
	"shard":     "crimson",
	"prospect":  "nebula",
	"cobble":    "outerrim",
	"theoria":   "solarian",
	"threshold": "voidborn",
}

// CellResult is one defender×attacker crossover result in the matrix JSON.
// Curve carries every swarm size probed en route to N, so the KB page can
// render a crossover curve for the cell without re-running the simulation.
type CellResult struct {
	N           int                    `json:"n"` // 0 = no swarm up to the probe cap wins (∞)
	PWin        float64                `json:"p_win"`
	MedianKills int                    `json:"median_kills"`
	Curve       []combatsim.CrossPoint `json:"curve"`
}

// Row is one defender hull's crossover results against every attacker column.
type Row struct {
	ShipID     string                 `json:"ship_id"`
	Name       string                 `json:"name"`
	Tier       int                    `json:"tier"`
	Class      string                 `json:"class"`
	Faction    string                 `json:"faction,omitempty"`
	Unmodelled []string               `json:"unmodelled,omitempty"` // keys of Rules.NotModelled
	Cells      map[string]*CellResult `json:"cells"`

	// WithoutShock is the crossover by starter if the hull's retaliation
	// damage did nothing. Only filled in while no battle log has confirmed
	// that rule, because it decides which hulls are toughest.
	WithoutShock map[string]int `json:"without_shock,omitempty"`
}

// Matrix is the full swarm-threshold matrix: every defender hull's
// crossover swarm size against each attacker column.
type Matrix struct {
	GeneratedUTC string   `json:"generated_utc"`
	Assumptions  []string `json:"assumptions"`
	Columns      []Column `json:"columns"`
	Rows         []Row    `json:"rows"`
	Notes        []string `json:"notes,omitempty"`
}

// row returns defender defID's row, or nil.
func (m *Matrix) row(defID string) *Row {
	for i := range m.Rows {
		if m.Rows[i].ShipID == defID {
			return &m.Rows[i]
		}
	}
	return nil
}

// cell returns the crossover N for defender defID against attacker atkID.
// ok is false when the matrix has no such cell; n 0 means ∞.
func (m *Matrix) cell(defID, atkID string) (n int, ok bool) {
	r := m.row(defID)
	if r == nil || r.Cells[atkID] == nil {
		return 0, false
	}
	return r.Cells[atkID].N, true
}

// cellSeed derives a deterministic per-cell RNG seed from the defender and
// attacker ids, so the matrix is reproducible regardless of worker
// scheduling order.
func cellSeed(defID, atkID string) uint64 {
	h := fnv.New64a()
	_, _ = h.Write([]byte(defID))
	_, _ = h.Write([]byte{0})
	_, _ = h.Write([]byte(atkID))
	return h.Sum64()
}

// crossOpts are the search settings behind every number.
type crossOpts struct {
	Battles  int // per probed swarm size
	NMax     int // largest swarm probed before giving up (∞)
	MaxTicks int
}

// weaponSummary renders a weapon loadout as e.g. "2× Pulse Laser I",
// grouping identical weapons and preserving mount order.
func weaponSummary(cat *combatsim.Catalog, ids []string) string {
	if len(ids) == 0 {
		return "unarmed"
	}
	counts := make(map[string]int, len(ids))
	var order []string
	for _, id := range ids {
		if counts[id] == 0 {
			order = append(order, id)
		}
		counts[id]++
	}
	parts := make([]string, 0, len(order))
	for _, id := range order {
		name := id
		if it, ok := cat.Items[id]; ok {
			name = it.Name
		}
		parts = append(parts, fmt.Sprintf("%d× %s", counts[id], name))
	}
	return strings.Join(parts, ", ")
}

// parallel runs work(0..n-1) on every processor.
func parallel(n int, work func(i int)) {
	next := make(chan int)
	var wg sync.WaitGroup
	for range min(runtime.GOMAXPROCS(0), max(n, 1)) {
		wg.Go(func() {
			for i := range next {
				work(i)
			}
		})
	}
	for i := range n {
		next <- i
	}
	close(next)
	wg.Wait()
}

// allHullIDs returns every ship id in cat, sorted.
func allHullIDs(cat *combatsim.Catalog) []string {
	return slices.Sorted(maps.Keys(cat.Ships))
}

// BuildMatrix finds, for every hull in the catalog, the swarm size N each
// starter needs to beat it. Hulls that cannot be rated come back in unrated
// with the reason. Each cell's seed depends only on its two ship ids, so the
// result does not depend on scheduling.
func BuildMatrix(cat *combatsim.Catalog, r *combatsim.Rules, defenderIDs []string, o crossOpts) (m Matrix, unrated map[string]string, err error) {
	m.GeneratedUTC = time.Now().UTC().Format(time.RFC3339)
	attackers := map[string]*combatsim.Combatant{}
	for _, id := range starterColumnIDs() {
		c, err := combatsim.StockCombatant(id, cat, r)
		if err != nil {
			return m, nil, fmt.Errorf("starter %s: %w", id, err)
		}
		attackers[id] = c
		m.Columns = append(m.Columns, column(cat, id, c))
	}

	unrated = map[string]string{}
	var defenders []*combatsim.Combatant
	for _, id := range defenderIDs {
		c, err := combatsim.StockCombatant(id, cat, r)
		if err != nil {
			unrated[id] = err.Error()
			continue
		}
		defenders = append(defenders, c)
	}

	m.Rows = make([]Row, len(defenders))
	parallel(len(defenders), func(i int) {
		def := defenders[i]
		hull := cat.Ships[def.ID]
		row := Row{
			ShipID: def.ID, Name: hull.Name, Tier: hull.Tier, Class: hull.Class,
			Faction: hull.Faction, Unmodelled: def.Unmodelled, Cells: map[string]*CellResult{},
		}
		for id, att := range attackers {
			c := r.SwarmCrossover(att, def, o.NMax, o.Battles, o.MaxTicks, cellSeed(def.ID, id))
			row.Cells[id] = &CellResult{N: c.N, PWin: c.PWin, MedianKills: c.MedianKills, Curve: c.Curve}
		}
		if def.ShockDamage > 0 && r.Mechanics[combatsim.MechShock].Status != combatsim.StatusMeasured {
			calm := *def
			calm.ShockDamage = 0
			row.WithoutShock = map[string]int{}
			for id, att := range attackers {
				row.WithoutShock[id] = r.SwarmCrossover(att, &calm, o.NMax, o.Battles, o.MaxTicks, cellSeed(def.ID, id)).N
			}
		}
		m.Rows[i] = row
	})
	return m, unrated, nil
}

func column(cat *combatsim.Catalog, id string, c *combatsim.Combatant) Column {
	col := Column{
		ID: id, Name: cat.Ships[id].Name, Empire: starterEmpire[id],
		Hull: c.MaxHull, Shield: c.MaxShield, Armor: int(c.Armor), Speed: c.Speed,
		BonusLost: c.DamagePct > 0,
	}
	guns := make([]string, len(c.Guns))
	types := map[string]bool{}
	for i, g := range c.Guns {
		guns[i] = g.ID
		types[g.Type] = true
		if g.Damage*(100+c.DamagePct)/100 != g.Damage {
			col.BonusLost = false
		}
	}
	col.Weapon = weaponSummary(cat, guns)
	col.DamageType = strings.Join(slices.Sorted(maps.Keys(types)), ", ")
	return col
}
