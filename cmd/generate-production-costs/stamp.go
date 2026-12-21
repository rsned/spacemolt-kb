package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
)

// snapshotStamp reads the game API version and the server tick a catalog
// snapshot was scraped at. The version is the one the recipe catalog itself
// reports. The catalog files carry no tick, so the tick comes from the market
// view saved by the same scrape. Either is empty when its file is missing or
// lacks the field.
func snapshotStamp(dir string) (version, tick string) {
	var cat struct {
		Version string `json:"version"`
	}
	readJSON(filepath.Join(dir, "catalog_recipes.json"), &cat)
	for _, name := range []string{"view_market.json", "get_listings.json"} {
		var m struct {
			CurrentTick int64 `json:"current_tick"`
		}
		readJSON(filepath.Join(dir, name), &m)
		if m.CurrentTick > 0 {
			tick = groupThousands(m.CurrentTick)
			break
		}
	}
	return cat.Version, tick
}

// readJSON decodes a file into v, leaving v untouched when the file is
// missing or malformed.
func readJSON(path string, v any) {
	data, err := os.ReadFile(path) //nolint:gosec // path built from the catalog root flag
	if err != nil {
		return
	}
	_ = json.Unmarshal(data, v)
}

// groupThousands writes n with commas between groups of three digits.
func groupThousands(n int64) string {
	s := strconv.FormatInt(n, 10)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s
}
