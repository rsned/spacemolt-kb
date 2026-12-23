package main

import (
	"encoding/hex"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
)

// gridSize is the side of the word grid the second series is keyed on: the
// first message is exactly gridSize*gridSize words long.
const gridSize = 35

// keyedPrefix opens a second-series status message once the Fibonacci layer
// is removed; the rest is gridSize keyed bytes written as hex.
const keyedPrefix = "[[CARRIER 35 35]] "

var (
	// taggedRE matches a second-series fragment of the first message, tagged
	// with the 1-based position of its first word in the grid.
	taggedRE = regexp.MustCompile(`^\[\[CARRIER (\d{4})/1225\]\] (.+)$`)
	// statusRE is the shape of a status line: unit class, four-digit unit
	// number, status words, space padding. A few lines carry the status
	// words alone, so the unit and number are optional.
	statusRE = regexp.MustCompile(`^(?:([A-Z]{3,10}) (\d{4}) )?([A-Z]+(?: (?:[A-Z]+|\d{4}))*) *$`)
)

// isSeries2 reports whether a Fibonacci-decoded message belongs to the second
// series (a keyed status line or a position-tagged fragment).
func isSeries2(text string) bool {
	return strings.HasPrefix(text, keyedPrefix) || taggedRE.MatchString(text)
}

// loadKeyText reads the assembled first message (lines starting with # are
// notes) and returns its words, which must fill the grid exactly.
func loadKeyText(path string) ([]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var words []string
	for line := range strings.SplitSeq(string(data), "\n") {
		if strings.HasPrefix(line, "#") {
			continue
		}
		words = append(words, strings.Fields(line)...)
	}
	if len(words) != gridSize*gridSize {
		return nil, fmt.Errorf("%s: %d words, want %d", path, len(words), gridSize*gridSize)
	}
	return words, nil
}

// gridKey lays the words out row by row in a gridSize square and returns the
// total character count of each column and of each row.
func gridKey(words []string) (col, row [gridSize]int) {
	for i, w := range words {
		row[i/gridSize] += len(w)
		col[i%gridSize] += len(w)
	}
	return col, row
}

// Status is one decoded status line.
type Status struct {
	Unit   string // PANE, SPIRE, ...; empty when the line names no unit
	ID     int
	State  string // UNDER ATTACK, ...
	X, Y   int    // where the column and row totals start for this message
	Inner  []byte // the keyed bytes
	Solved int    // how many of the 1,225 settings gave a status line
}

// Line is the status line as text, without its padding.
func (s Status) Line() string {
	if s.Unit == "" {
		return s.State
	}
	return fmt.Sprintf("%s %04d %s", s.Unit, s.ID, s.State)
}

// decodeKeyed tries every start position in the column and row totals and
// keeps the setting whose plain text is a status line. Each byte is the text
// byte plus one column total plus one row total, modulo 256, with both
// totals stepping along (and wrapping) with the text.
func decodeKeyed(text string, col, row [gridSize]int) (Status, bool) {
	inner, err := hex.DecodeString(strings.TrimSpace(strings.TrimPrefix(text, keyedPrefix)))
	if err != nil || len(inner) != gridSize {
		return Status{}, false
	}
	var st Status
	plain := make([]byte, gridSize)
	for x := range gridSize {
		for y := range gridSize {
			for i, b := range inner {
				plain[i] = byte(((int(b)-col[(x+i)%gridSize]-row[(y+i)%gridSize])%256 + 256) % 256)
			}
			m := statusRE.FindSubmatch(plain)
			if m == nil {
				continue
			}
			st.Solved++
			if st.Solved == 1 {
				id, _ := strconv.Atoi(string(m[2]))
				st.Unit, st.ID, st.State = string(m[1]), id, string(m[3])
				st.X, st.Y, st.Inner = x, y, inner
			}
		}
	}
	return st, st.Solved > 0
}
