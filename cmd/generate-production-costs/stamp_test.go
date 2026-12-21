package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSnapshotStamp(t *testing.T) {
	dir := t.TempDir()
	write := func(name, body string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	if v, tick := snapshotStamp(dir); v != "" || tick != "" {
		t.Errorf("empty snapshot: got %q, %q, want both empty", v, tick)
	}

	write("catalog_recipes.json", `{"items": [], "version": "0.807.0"}`)
	write("get_listings.json", `{"current_tick": 2691597}`)
	if v, tick := snapshotStamp(dir); v != "0.807.0" || tick != "2,691,597" {
		t.Errorf("listings only: got %q, %q, want 0.807.0, 2,691,597", v, tick)
	}

	// The market view is preferred when both are present.
	write("view_market.json", `{"current_tick": 2691601}`)
	if _, tick := snapshotStamp(dir); tick != "2,691,601" {
		t.Errorf("tick = %q, want 2,691,601", tick)
	}
}

func TestGroupThousands(t *testing.T) {
	for n, want := range map[int64]string{0: "0", 999: "999", 1000: "1,000", 2717177: "2,717,177"} {
		if got := groupThousands(n); got != want {
			t.Errorf("groupThousands(%d) = %q, want %q", n, got, want)
		}
	}
}

func TestCredits(t *testing.T) {
	for v, want := range map[float64]string{
		0: "0", 12.5: "12.5", 999: "999", 1000: "1,000", 1234567.456: "1,234,567.46", -45000: "-45,000",
	} {
		if got := credits(v); got != want {
			t.Errorf("credits(%v) = %q, want %q", v, got, want)
		}
	}
}

func TestEscLabelGroupsAmounts(t *testing.T) {
	got := string(escLabel("BUSY L1 @ Dock 12345 (labor 18 + fee 27000)"))
	if want := "BUSY L1 @ Dock 12345 (labor 18 + fee 27,000)"; got != want {
		t.Errorf("escLabel = %q, want %q", got, want)
	}
}
