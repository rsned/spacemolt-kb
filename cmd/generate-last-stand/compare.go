package main

// How a hull appears in a comparison of two runs.
const (
	StateBoth = "both"
	StateNew  = "new"  // only in the current run
	StateGone = "gone" // only in the earlier run

	// The hull existed in both, but one run could not rate it.
	StateUnratedThen = "unrated_then"
	StateUnratedNow  = "unrated_now"
)

// HullChange compares one hull across two runs.
type HullChange struct {
	ShipID, Name string
	Tier         int
	Class        string
	State        string
	Was, Now     map[string]int // by starter; 0 = ∞; only starters rated in that run
	Steps        map[string]Breakdown
}

// CompareRuns lists every hull rated in either run: the current run's hulls
// in its order, then the ones that are gone.
func CompareRuns(base, cur *Run) []HullChange {
	steps := cur.Steps[base.ID]
	var out []HullChange
	for i := range cur.Matrix.Rows {
		r := &cur.Matrix.Rows[i]
		c := change(r, StateNew)
		c.Now = cellNs(r)
		if was := base.Matrix.row(r.ShipID); was != nil {
			c.State, c.Was, c.Steps = StateBoth, cellNs(was), steps[r.ShipID]
		} else if _, ok := base.Unrated[r.ShipID]; ok {
			c.State = StateUnratedThen
		}
		out = append(out, c)
	}
	for i := range base.Matrix.Rows {
		r := &base.Matrix.Rows[i]
		if cur.Matrix.row(r.ShipID) == nil {
			c := change(r, StateGone)
			if _, ok := cur.Unrated[r.ShipID]; ok {
				c.State = StateUnratedNow
			}
			c.Was = cellNs(r)
			out = append(out, c)
		}
	}
	return out
}

func change(r *Row, state string) HullChange {
	return HullChange{ShipID: r.ShipID, Name: r.Name, Tier: r.Tier, Class: r.Class, State: state}
}

func cellNs(r *Row) map[string]int {
	out := make(map[string]int, len(r.Cells))
	for id, c := range r.Cells {
		if c != nil {
			out[id] = c.N
		}
	}
	return out
}
