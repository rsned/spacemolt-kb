package main

import (
	"fmt"
	"math/rand/v2"
	"path/filepath"

	"github.com/rsned/spacemolt-kb/pkg/combatsim"
)

// opusMagnaID is the catalog id of the dreadnought the page is framed around.
const opusMagnaID = "opus_magna"

// highEndCases are the tricked-out Opus Magna fits, weakest first. Each is
// data/combat-sim/fits/<id>.json.
var highEndCases = []struct{ ID, Name, Note string }{
	{"high_end_opus_drone", "September's high-end fit",
		"A real Combat Drone gunline Opus Magna rebuilt from a played battle. It leaned on stacking flat damage reduction to the 75% cap, which no longer works."},
	{"energy_wall_opus", "Energy wall",
		"Same guns and pilot skills, new defenses: an Energy Shield Hardener and an Adaptive Shield III cut a starter laser to 1 damage a hit while shields are up, the least a hit can do. The other slots go to dodging, reflecting and repairing."},
	{"energy_wall_opus_veteran", "Energy wall, veteran pilot",
		"The same ship with Shields 20 and Armor 20 added."},
}

func highEndResults(cat *combatsim.Catalog, r *combatsim.Rules, fitsDir string, o crossOpts) ([]HighEndCase, error) {
	out := make([]HighEndCase, len(highEndCases))
	defenders := make([]*combatsim.Combatant, len(highEndCases))
	for i, hc := range highEndCases {
		fit, err := combatsim.LoadFit(filepath.Join(fitsDir, hc.ID+".json"))
		if err != nil {
			return nil, err
		}
		if defenders[i], err = combatsim.BuildCombatant(fit, cat, r); err != nil {
			return nil, fmt.Errorf("fit %s: %w", hc.ID, err)
		}
		out[i] = HighEndCase{ID: hc.ID, N: map[string]int{}}
	}
	starters := starterColumnIDs()
	ns := make([]int, len(out)*len(starters))
	attackers := make([]*combatsim.Combatant, len(starters))
	for i, id := range starters {
		c, err := combatsim.StockCombatant(id, cat, r)
		if err != nil {
			return nil, err
		}
		attackers[i] = c
	}
	parallel(len(ns), func(i int) {
		hc, s := i/len(starters), i%len(starters)
		ns[i] = r.SwarmCrossover(attackers[s], defenders[hc], o.NMax, o.Battles, o.MaxTicks, cellSeed(out[hc].ID, starters[s])).N
	})
	for i, n := range ns {
		out[i/len(starters)].N[starters[i%len(starters)]] = n
	}
	return out, nil
}

// multiOpusDMax is the largest dreadnought count the Multi-Opus Effect
// callout tries.
const multiOpusDMax = 4

// multiOpusNMax bounds the Prospect swarm there. Every ship is simulated
// individually, so this has to stay far below the matrix's cap.
const multiOpusNMax = 4000

func multiOpusResults(cat *combatsim.Catalog, r *combatsim.Rules, o crossOpts) (*MultiOpusData, error) {
	prospect, err := combatsim.StockCombatant("prospect", cat, r)
	if err != nil {
		return nil, err
	}
	opus, err := combatsim.StockCombatant(opusMagnaID, cat, r)
	if err != nil {
		return nil, err
	}
	cross := func(d int, mode combatsim.TargetMode) int {
		modes := map[int]combatsim.TargetMode{1: mode}
		fight := func(n int, rng *rand.Rand) combatsim.SwarmResult {
			ships := make([]combatsim.Entrant, 0, n+d)
			for range n {
				ships = append(ships, combatsim.Entrant{C: prospect, Team: 0})
			}
			for range d {
				ships = append(ships, combatsim.Entrant{C: opus, Team: 1})
			}
			res := r.Multi(ships, modes, combatsim.FightOpts{MaxTicks: o.MaxTicks}, rng)
			return combatsim.SwarmResult{SwarmWin: res.WinningTeam == 0, Kills: res.KillsByTeam[1], Ticks: res.Ticks}
		}
		seed := cellSeed(fmt.Sprintf("multiopus-d%d-%d", d, mode), "prospect_vs_opus_magna")
		return combatsim.SearchCrossover(multiOpusNMax, o.Battles, seed, fight).N
	}
	data := &MultiOpusData{Rows: make([]MultiOpusRow, multiOpusDMax-1)}
	// One job per (count, mode) pair, plus the single-dreadnought one.
	parallel(1+2*len(data.Rows), func(i int) {
		if i == 0 {
			data.N1 = cross(1, combatsim.TargetConcentrate)
			return
		}
		row := &data.Rows[(i-1)/2]
		d := (i-1)/2 + 2
		if i%2 == 1 {
			row.D, row.DogpileN = d, cross(d, combatsim.TargetConcentrate)
		} else {
			row.SpreadN = cross(d, combatsim.TargetSpread)
		}
	})
	return data, nil
}
