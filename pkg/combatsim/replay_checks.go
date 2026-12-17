package combatsim

import "math"

// shipStatus is what the rules say about a logged ship between ticks.
type shipStatus struct {
	quiet      int // ticks since it last took damage
	disruptEnd int // last tick EM disruption covers

	// Set when the next tick's shield shows whether this ship recharged.
	watched bool
	shield  int // after this tick's damage
	expect  bool
}

// aim is one logged hit chance in a fight between a player and an NPC. The
// player's accuracy, evasion and speed skills are not logged, so they are
// fitted afterwards from all the shots to and from that player.
type aim struct {
	att, def *Combatant
	gun      Gun
	dist     int
	logged   float64
}

// Skill levels tried when fitting a pilot. Accuracy covers what is left
// after Tactics, such as Solarian Doctrine.
const maxFitTactics, maxFitAccuracy = 40, 40

// aimSlack absorbs float noise; logged hit chances are exact.
const aimSlack = 1e-4

func (p *ReplayReport) check(name string, ok bool) {
	v := p.Checks[name]
	v[1]++
	if ok {
		v[0]++
	}
	p.Checks[name] = v
}

// checkRules compares one tick of a log with the rules that the damage
// comparison cannot see, because it takes their results from the log.
func (rp *replayer) checkRules(e *logEntry, state map[string]*logSnapshot, fits map[string]*Combatant) {
	for id, s := range state {
		if rp.status[id] == nil {
			rp.status[id] = &shipStatus{quiet: rp.r.RegenQuietTicks}
		}
		if st := rp.status[id]; st.watched {
			rp.rep.check(CheckRecharge, (s.Shield > st.shield) == st.expect)
		}
	}
	damage, zapped := map[string]int{}, map[string]bool{}
	shieldLoss := map[string]int{}
	for i := range e.Attacks {
		a := &e.Attacks[i]
		damage[a.TargetID] += a.ShieldDamage + a.HullDamage
		shieldLoss[a.TargetID] += a.ShieldDamage
		// Reflected hits have no weapon and no hit flag.
		if a.DamageType == "em" && len(a.Weapons) == 0 {
			zapped[a.TargetID] = true
		}
		for _, w := range a.Weapons {
			if w.HitSuccess && w.DamageType == "em" {
				zapped[a.TargetID] = true
			}
		}
		rp.checkVolley(e.Tick, a, state, fits)
	}
	for id, st := range rp.status {
		s := state[id]
		if s == nil {
			st.watched = false
			continue
		}
		st.quiet = nextQuiet(st.quiet, damage[id] > 0)
		if zapped[id] {
			st.disruptEnd = e.Tick + rp.r.EMDisruption.Ticks
		}
		// NPCs and pirates recharge under fire. The simulator's ships are
		// flown by players, who do not, so only players are checked.
		c := fits[id]
		st.shield = max(s.Shield-shieldLoss[id], 0)
		st.watched = c != nil && s.Kind == "player" && s.Stance == "fire" && c.Recharge > 0 && st.shield < s.MaxShield
		st.expect = rp.r.recharges(st.quiet, st.shield > 0)
	}
}

func (rp *replayer) checkVolley(tick int, a *logAttack, state map[string]*logSnapshot, fits map[string]*Combatant) {
	att, def := fits[a.AttackerID], fits[a.TargetID]
	from, to := state[a.AttackerID], state[a.TargetID]
	if len(a.Weapons) == 0 || def == nil || to == nil {
		return
	}
	if a.HitSuccess {
		rp.rep.check(CheckFlat, a.FlatReduction == def.FlatPct)
		if t, ok := a.singleType(); ok && def.TypedPct[t]+a.TypeResist > 0 {
			rp.rep.check(CheckTyped, a.TypeResist == def.TypedPct[t])
		}
	}
	if att == nil || from == nil {
		return
	}
	weak, slow := rp.status[a.AttackerID].disruptEnd >= tick, rp.status[a.TargetID].disruptEnd >= tick
	if weak {
		att = rp.r.disrupted(att)
	}
	if slow {
		def = rp.r.disrupted(def)
	}
	for _, w := range a.Weapons {
		if w.AfterDisruption != nil && (weak || *w.AfterDisruption != w.BaseDamage) {
			want := w.BaseDamage
			if weak {
				want = floorPct(want, 100-rp.r.EMDisruption.DamagePct)
			}
			rp.rep.check(CheckDisrupt, *w.AfterDisruption == want)
		}
		it := rp.items[w.Name]
		if it == nil {
			continue // a drone
		}
		g, ok := rp.gun(it)
		if !ok {
			continue
		}
		shot := aim{att, def, g, a.Distance, w.HitChance}
		switch {
		case from.Kind == "player" && to.Kind == "npc":
			rp.aims[a.AttackerID] = append(rp.aims[a.AttackerID], shot)
		case from.Kind == "npc" && to.Kind == "player":
			rp.aimedAt[a.TargetID] = append(rp.aimedAt[a.TargetID], shot)
		}
	}
}

// checkHitChances fits each player's skills to the logged hit chances of
// their shots and of the shots at them, then counts how many the rules
// reproduce. Wrong rules cannot hide behind the fit: two skill levels have to
// explain every distance, speed and disruption at once.
func (rp *replayer) checkHitChances() {
	players := map[string]bool{}
	for id := range rp.aims {
		players[id] = true
	}
	for id := range rp.aimedAt {
		players[id] = true
	}
	for id := range players {
		best := 0
		for tactics := range maxFitTactics + 1 {
			dodged := 0
			for _, s := range rp.aimedAt[id] {
				def := *s.def
				def.TacticsPct = tactics
				dodged += rp.aimMatches(s.att, &def, &s)
			}
			for extra := range maxFitAccuracy + 1 {
				n := dodged
				for _, s := range rp.aims[id] {
					att := *s.att
					att.TacticsPct = tactics
					att.AccuracyPct += extra
					n += rp.aimMatches(&att, s.def, &s)
				}
				best = max(best, n)
			}
		}
		v := rp.rep.Checks[CheckHitChance]
		rp.rep.Checks[CheckHitChance] = [2]int{v[0] + best, v[1] + len(rp.aims[id]) + len(rp.aimedAt[id])}
	}
}

func (rp *replayer) aimMatches(att, def *Combatant, s *aim) int {
	if math.Abs(rp.r.HitChance(att, &s.gun, def, s.dist)-s.logged) <= aimSlack {
		return 1
	}
	return 0
}

// singleType is the damage type of a volley whose guns all share one.
func (a *logAttack) singleType() (string, bool) {
	t := a.Weapons[0].DamageType
	for _, w := range a.Weapons {
		if w.DamageType != t {
			return "", false
		}
	}
	return t, true
}
