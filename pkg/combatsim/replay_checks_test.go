package combatsim

import (
	"path/filepath"
	"testing"
)

func replayAll(t *testing.T, r *Rules) *ReplayReport {
	t.Helper()
	cat := mustCatalog(t, r.CatalogID)
	total := NewReplayReport()
	for _, id := range currentLogs {
		rep, err := ReplayLog(filepath.Join("..", "..", "data", "battles", id+".raw.json"), cat, r)
		if err != nil {
			t.Fatal(err)
		}
		t.Log(id, rep.Checks)
		total.Add(rep)
	}
	return total
}

func passes(v [2]int) bool { return v[1] > 0 && float64(v[0]) >= replayPassRate*float64(v[1]) }

// TestRuleChecksCatchWrongRules breaks one rule at a time. Damage alone cannot
// notice any of these, because the log supplies the hits and percentages.
func TestRuleChecksCatchWrongRules(t *testing.T) {
	good := replayAll(t, mustRules(t, "2026-12-17"))
	for _, name := range CheckNames {
		if !passes(good.Checks[name]) {
			t.Errorf("%s: %v agree under today's rules", name, good.Checks[name])
		}
	}
	for _, tc := range []struct {
		check string
		wreck func(r *Rules)
	}{
		{CheckHitChance, func(r *Rules) { r.SpeedHitPctPerPoint = 30 }},
		{CheckHitChance, func(r *Rules) {
			for i := range r.HitChanceByDistance {
				r.HitChanceByDistance[i] = 0.2
			}
		}},
		{CheckFlat, func(r *Rules) { r.FlatStacking = StackSum }},
		{CheckDisrupt, func(r *Rules) { r.EMDisruption.DamagePct = 90 }},
		{CheckDisrupt, func(r *Rules) { r.EMDisruption.Ticks = 5 }},
		{CheckRecharge, func(r *Rules) { r.RegenQuietTicks = 0 }},
	} {
		r := mustRules(t, "2026-12-17")
		tc.wreck(r)
		if got := replayAll(t, r).Checks[tc.check]; passes(got) {
			t.Errorf("%s: %v agree under a wrong rule", tc.check, got)
		}
	}
}

// TestHitChanceMatchesLogExactly uses logged values: a pilot with Tactics 14
// and Solarian Doctrine 2 in an Axiomata with a Tracking Computer II.
func TestHitChanceMatchesLogExactly(t *testing.T) {
	r := mustRules(t, "2026-12-17")
	ax := &Combatant{Speed: 2, AccuracyPct: 22, TacticsPct: 14, TrackingPct: 30}
	g := &Gun{}
	for _, tc := range []struct {
		name     string
		att, def *Combatant
		want     float64
	}{
		{"at a slower Shard", ax, &Combatant{Speed: 1}, 0.9368},
		{"tracking cancels the faster target", ax, &Combatant{Speed: 3}, 0.86},
		{"from a Shard", &Combatant{Speed: 1}, ax, 0.2832},
		{"from a disrupted Shard", &Combatant{Speed: 1, SpeedLossPct: 30}, ax, 0.2652},
		{"from a faster ship", &Combatant{Speed: 3}, ax, 0.4032},
	} {
		if got := r.HitChance(tc.att, g, tc.def, 3); got < tc.want-aimSlack || got > tc.want+aimSlack {
			t.Errorf("%s: %.4f, logged %.4f", tc.name, got, tc.want)
		}
	}
}
