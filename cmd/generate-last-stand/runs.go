package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// Run is one dated set of results. Once saved it is the record of what the
// page said at the time and is never recomputed.
type Run struct {
	ID          string         `json:"id"` // date, same as its rules file
	RulesID     string         `json:"rules_id"`
	CatalogID   string         `json:"catalog_id"`
	GameVersion string         `json:"game_version"`
	Battles     int            `json:"battles"` // per probed swarm size
	NMax        int            `json:"n_max"`   // largest swarm tried
	Matrix      Matrix         `json:"matrix"`
	HighEnd     []HighEndCase  `json:"high_end,omitempty"`
	MultiOpus   *MultiOpusData `json:"multi_opus,omitempty"`

	// Steps splits the change from an earlier run: earlier run id -> hull ->
	// starter -> in-between results.
	Steps map[string]map[string]map[string]Breakdown `json:"steps,omitempty"`

	// Unrated hulls and why.
	Unrated map[string]string `json:"unrated,omitempty"`
}

// HighEndCase is one tricked-out Opus Magna fit and the swarm each starter
// needs to beat it (0 = ∞).
type HighEndCase struct {
	ID string         `json:"id"`
	N  map[string]int `json:"n"`
}

// MultiOpusRow is one dreadnought count and the Prospect swarm that beats it
// under each way the dreadnoughts can pick targets (0 = ∞).
type MultiOpusRow struct {
	D        int `json:"d"`
	DogpileN int `json:"dogpile_n"`
	SpreadN  int `json:"spread_n"`
}

// MultiOpusData is the Multi-Opus Effect callout's results.
type MultiOpusData struct {
	N1   int            `json:"n1"` // against one Opus Magna
	Rows []MultiOpusRow `json:"rows"`
}

// Breakdown holds the crossover N at two points between an earlier run and
// this one, changing one thing at a time. nil = not rated at that point.
type Breakdown struct {
	// Fixes: today's simulator with the earlier run's rules and ships.
	Fixes *int `json:"fixes"`
	// Ships: the same, with this run's ships.
	Ships *int `json:"ships"`
}

// SaveRun writes r to dir/<id>.json. It will not overwrite a saved run unless
// replace is set.
func SaveRun(dir string, r *Run, replace bool) error {
	path := filepath.Join(dir, r.ID+".json")
	if _, err := os.Stat(path); err == nil && !replace {
		return fmt.Errorf("%s already exists; pass -replace to overwrite it", path)
	} else if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	raw, err := json.Marshal(r)
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(raw, '\n'), 0o644)
}

// LoadRuns reads every saved run in dir, oldest first.
func LoadRuns(dir string) ([]*Run, error) {
	paths, err := filepath.Glob(filepath.Join(dir, "*.json"))
	if err != nil {
		return nil, err
	}
	var runs []*Run
	for _, p := range paths {
		raw, err := os.ReadFile(p)
		if err != nil {
			return nil, err
		}
		r := &Run{}
		if err := json.Unmarshal(raw, r); err != nil {
			return nil, fmt.Errorf("%s: %w", p, err)
		}
		if want := strings.TrimSuffix(filepath.Base(p), ".json"); r.ID != want {
			return nil, fmt.Errorf("%s: run id is %q, want %q", p, r.ID, want)
		}
		runs = append(runs, r)
	}
	slices.SortFunc(runs, func(a, b *Run) int { return strings.Compare(a.ID, b.ID) })
	return runs, nil
}
