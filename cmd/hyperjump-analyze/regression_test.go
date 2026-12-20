package main

import (
	"database/sql"
	"os"
	"testing"

	"github.com/rsned/spacemolt-kb/pkg/hyperjump"

	_ "modernc.org/sqlite"
)

// realDB returns an open handle to the live KB if it can be found, else skips.
func realDB(t *testing.T) *sql.DB {
	t.Helper()
	candidates := []string{
		"../../../spacemolt/data/spacemolt-knowledge.db",
		"../../../spacemolt-knowledge.db",
	}
	for _, p := range candidates {
		if _, err := os.Stat(p); err == nil {
			db, err := sql.Open("sqlite", p)
			if err != nil {
				t.Fatalf("open %s: %v", p, err)
			}
			return db
		}
	}
	t.Skip("live KB not found; skipping regression test")
	return nil
}

// TestSolEscapeDirections locks the end-to-end pipeline against the live galaxy.
// Calibrated 2026-12-20 at 766 systems: from Sol, headings are 99.95% blocked,
// leaving one void gap ~0.17 deg wide centered near heading 226.25 deg. The
// figures move when systems are added (at ~500 systems it was 99.32% and 6
// gaps), so recalibrate after the galaxy grows.
func TestSolEscapeDirections(t *testing.T) {
	db := realDB(t)
	defer func() { _ = db.Close() }()

	systems, err := loadSystems(db)
	if err != nil {
		t.Fatalf("loadSystems: %v", err)
	}

	var sol hyperjump.System
	found := false
	for _, s := range systems {
		if s.ID == "sol" {
			sol, found = s, true
			break
		}
	}
	if !found {
		t.Skip("sol not in KB; skipping")
	}

	pct, gaps := hyperjump.Coverage(sol, systems, 100)

	if pct < 0.999 || pct > 0.9999 {
		t.Errorf("Sol coverage = %.5f, want ~0.9995", pct)
	}
	if len(gaps) != 1 {
		t.Fatalf("Sol gaps = %d, want 1", len(gaps))
	}
	widest := gaps[0] // Coverage returns gaps widest-first
	if widest.WidthDeg < 0.12 || widest.WidthDeg > 0.22 {
		t.Errorf("widest gap = %.4f deg, want ~0.17", widest.WidthDeg)
	}
	if widest.CenterDeg < 226.0 || widest.CenterDeg > 226.5 {
		t.Errorf("widest gap center = %.4f deg, want ~226.25", widest.CenterDeg)
	}
}
