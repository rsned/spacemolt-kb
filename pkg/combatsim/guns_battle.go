package combatsim

import (
	"math"
	"math/rand/v2"
)

// FightOpts bounds a fight. Ships start swarmStartDistance apart and close
// one step per tick until they are HoldDistance apart.
type FightOpts struct {
	MaxTicks     int
	HoldDistance int // 0 = close to point blank
}

// Entrant is one ship in a Multi fight.
type Entrant struct {
	C    *Combatant
	Team int
}

// variants is a ship's two states: normal, and disrupted by EM damage.
type variants [2]*Combatant

func (r *Rules) variants(c *Combatant) variants {
	return variants{c, r.disrupted(c)}
}

// disrupted is c while suffering EM disruption.
func (r *Rules) disrupted(c *Combatant) *Combatant {
	d := *c
	d.SpeedLossPct = r.EMDisruption.SpeedPct
	d.Guns = make([]Gun, len(c.Guns))
	for i, g := range c.Guns {
		g.Damage = floorPct(g.Damage, 100-r.EMDisruption.DamagePct)
		d.Guns[i] = g
	}
	return &d
}

// clock tracks when each gun may fire next.
type clock struct{ cool, ammo, reload []int }

func newClock(c *Combatant) clock {
	k := clock{make([]int, len(c.Guns)), make([]int, len(c.Guns)), make([]int, len(c.Guns))}
	for i, g := range c.Guns {
		k.ammo[i] = g.Shots
	}
	return k
}

func (k clock) copy() clock {
	return clock{append([]int(nil), k.cool...), append([]int(nil), k.ammo...), append([]int(nil), k.reload...)}
}

// trigger returns the guns that fire this tick and starts their cooldowns.
func (k clock) trigger(c *Combatant, dist int) []int {
	var firing []int
	for i, g := range c.Guns {
		if dist > g.Reach || k.cool[i] > 0 || k.reload[i] > 0 {
			continue
		}
		firing = append(firing, i)
		k.cool[i] = g.Cooldown
		if g.Shots > 0 {
			if k.ammo[i]--; k.ammo[i] == 0 {
				k.reload[i] = 2 // counted down this tick too: one idle tick
			}
		}
	}
	return firing
}

func (k clock) tick(c *Combatant) {
	for i := range k.cool {
		k.cool[i] = max(k.cool[i]-1, 0)
		if k.reload[i] > 0 {
			if k.reload[i]--; k.reload[i] == 0 {
				k.ammo[i] = c.Guns[i].Shots
			}
		}
	}
}

// unit is one ship in a fight.
type unit struct {
	variants
	clock

	shield, hull int
	quiet        int // ticks since it last took damage
	disrupt      int // ticks of EM disruption left
	hurt, zapped bool
}

func (r *Rules) newUnit(v variants) *unit {
	c := v[0]
	return &unit{variants: v, clock: newClock(c), shield: c.MaxShield, hull: c.MaxHull, quiet: r.RegenQuietTicks}
}

func (u *unit) now() *Combatant {
	if u.disrupt > 0 {
		return u.variants[1]
	}
	return u.variants[0]
}

func (u *unit) target() Target { return Target{Shield: u.shield, Hull: u.hull, C: u.now()} }

func (u *unit) take(h Hit) {
	u.shield -= h.Shield
	u.hull -= h.Hull
	u.hurt = u.hurt || h.Shield > 0 || h.Hull > 0
}

// endTick recharges, repairs and runs timers.
func (r *Rules) endTick(u *unit) {
	c := u.variants[0]
	u.quiet = nextQuiet(u.quiet, u.hurt)
	if r.recharges(u.quiet, u.shield > 0) {
		u.shield = min(u.shield+c.Recharge, c.MaxShield)
	}
	u.hull = min(u.hull+c.Repair, c.MaxHull)
	u.disrupt = max(u.disrupt-1, 0)
	if u.zapped {
		u.disrupt = r.EMDisruption.Ticks
	}
	u.hurt, u.zapped = false, false
	u.tick(c)
}

func nextQuiet(quiet int, hurt bool) int {
	if hurt {
		return 0
	}
	return quiet + 1
}

func (r *Rules) recharges(quiet int, shieldsUp bool) bool {
	return quiet > r.RegenQuietTicks && (shieldsUp || r.RegenFromZero)
}

// fire has u shoot at tgt. Every gun rolls its own hit, unless the rules say
// the whole ship hits or misses together.
func (r *Rules) fire(u, tgt *unit, dist int, rng *rand.Rand) {
	att := u.now()
	firing := u.trigger(att, dist)
	shipRoll := rng.Float64()
	energy, hit := 0, false
	for _, i := range firing {
		g := &att.Guns[i]
		roll := shipRoll
		if r.HitRoll == HitRollGun {
			roll = rng.Float64()
		}
		if roll >= r.HitChance(att, g, tgt.now(), dist) {
			continue
		}
		h := r.ResolveGun(att, g, rng.Float64() < float64(att.CritPct)/100, tgt.target())
		tgt.take(h)
		tgt.zapped = tgt.zapped || g.Type == "em"
		energy += h.Energy
		hit = true
	}
	if hit && tgt.hull > 0 && tgt.now().strikesBack(energy) {
		u.take(r.Backlash(tgt.now(), energy, u.target()))
		u.zapped = true
	}
}

// strikesBack reports whether a connecting volley with this much energy
// damage sends anything back, even damage that rounds down to nothing.
func (c *Combatant) strikesBack(energy int) bool {
	return c.ShockDamage > 0 || floorPct(energy, c.ReflectPct) > 0
}

// Multi fights any mix of ships until one team is left. modes picks each
// team's targeting; ships fire in order and shots at a target that died
// earlier in the same tick are lost.
func (r *Rules) Multi(ships []Entrant, modes map[int]TargetMode, o FightOpts, rng *rand.Rand) MultiResult {
	res, _ := r.multi(ships, modes, o, rng)
	return res
}

// multi is Multi, also returning every ship as the fight left it.
func (r *Rules) multi(ships []Entrant, modes map[int]TargetMode, o FightOpts, rng *rand.Rand) (MultiResult, []*unit) {
	units := make([]*unit, len(ships))
	team := make([]int, len(ships))
	alive := make([]bool, len(ships))
	byShip := map[*Combatant]variants{}
	for i, s := range ships {
		v, ok := byShip[s.C]
		if !ok {
			v = r.variants(s.C)
			byShip[s.C] = v
		}
		units[i], team[i], alive[i] = r.newUnit(v), s.Team, true
	}
	kills := map[int]int{}
	dist := swarmStartDistance
	for tick := range o.MaxTicks {
		targets := computeTargets(team, alive, modes)
		for i, u := range units {
			j := targets[i]
			if !alive[i] || j == -1 || !alive[j] {
				continue
			}
			r.fire(u, units[j], dist, rng)
			if units[j].hull <= 0 {
				alive[j] = false
				kills[team[i]]++
			}
			if u.hull <= 0 { // killed by its own reflected damage
				alive[i] = false
				kills[team[j]]++
			}
		}
		if w := soleTeam(team, alive); w != -2 {
			return MultiResult{WinningTeam: w, Ticks: tick + 1, KillsByTeam: kills}, units
		}
		for i, u := range units {
			if alive[i] {
				r.endTick(u)
			}
		}
		dist = max(dist-1, o.HoldDistance)
	}
	return MultiResult{WinningTeam: -1, Ticks: o.MaxTicks, KillsByTeam: kills}, units
}

// crowd is every swarm ship the defender is not shooting at. They differ only
// in how long their EM disruption lasts, so they are kept as counts, and
// damage reflected at them is shared evenly. Cost per tick does not grow
// with their number.
type crowd struct {
	variants
	clock

	byDisrupt    []int // [ticks of disruption left] = ships
	shield, hull float64
	quiet        int
	hurt         bool
}

func (w *crowd) count() int {
	n := 0
	for _, c := range w.byDisrupt {
		n += c
	}
	return n
}

func (w *crowd) combatant(disrupt int) *Combatant { return w.variants[min(disrupt, 1)] }

// volleys groups ships whose volley did the same thing.
type volleys struct {
	ships, energy int
	hit           bool
}

// crowdFire has the whole crowd shoot at def.
func (r *Rules) crowdFire(w *crowd, def *unit, dist int, rng *rand.Rand) {
	firing := w.trigger(w.variants[0], dist)
	if len(firing) == 0 || w.count() == 0 {
		w.age(make([]int, len(w.byDisrupt)), r.EMDisruption.Ticks)
		return
	}
	zapped := make([]int, len(w.byDisrupt))
	var taken, takenHull float64 // shield and hull damage sent back
	for d, ships := range w.byDisrupt {
		if ships == 0 || def.hull <= 0 {
			continue
		}
		att := w.combatant(d)
		for _, v := range r.crowdVolleys(att, firing, ships, def, dist, rng) {
			if !v.hit || def.hull <= 0 || !def.now().strikesBack(v.energy) {
				continue
			}
			zapped[d] += v.ships
			t := Target{Shield: int(math.Ceil(w.shield)), Hull: int(math.Ceil(w.hull)), C: att}
			b := r.Backlash(def.now(), v.energy, t)
			taken += float64(b.Shield * v.ships)
			takenHull += float64(b.Hull * v.ships)
		}
	}
	if taken+takenHull > 0 {
		n := float64(w.count())
		w.shield = max(w.shield-taken/n, 0)
		w.hull -= takenHull / n
		w.hurt = true
	}
	w.age(zapped, r.EMDisruption.Ticks)
}

// age moves every ship one tick closer to the end of its disruption, and
// restarts it for the ships that were just hit.
func (w *crowd) age(zapped []int, ticks int) {
	next := make([]int, len(w.byDisrupt))
	for d, ships := range w.byDisrupt {
		next[max(d-1, 0)] += ships - zapped[d]
		next[ticks] += zapped[d]
	}
	w.byDisrupt = next
}

// crowdVolleys rolls every firing gun of the given number of identical ships,
// applies the hits to def, and returns the ships grouped by outcome.
func (r *Rules) crowdVolleys(att *Combatant, firing []int, ships int, def *unit, dist int, rng *rand.Rand) []volleys {
	groups := []volleys{{ships: ships}}
	if r.HitRoll == HitRollShip {
		hits := binomial(ships, r.HitChance(att, &att.Guns[firing[0]], def.now(), dist), rng)
		groups = []volleys{{ships: hits, hit: true}}
	}
	for _, i := range firing {
		g := &att.Guns[i]
		chance := r.HitChance(att, g, def.now(), dist)
		if r.HitRoll == HitRollShip {
			chance = 1
		}
		var next []volleys
		var plain, crit int
		for _, v := range groups {
			k := binomial(v.ships, chance, rng)
			c := binomial(k, float64(att.CritPct)/100, rng)
			plain += k - c
			crit += c
			t := def.target()
			next = addVolleys(next, volleys{v.ships - k, v.energy, v.hit})
			next = addVolleys(next, volleys{k - c, v.energy + r.ResolveGun(att, g, false, t).Energy, true})
			next = addVolleys(next, volleys{c, v.energy + r.ResolveGun(att, g, true, t).Energy, true})
		}
		groups = next
		r.bulkHits(att, g, false, plain, def)
		r.bulkHits(att, g, true, crit, def)
	}
	return groups
}

// addVolleys adds v to gs, merging it with a group that did the same.
func addVolleys(gs []volleys, v volleys) []volleys {
	if v.ships == 0 {
		return gs
	}
	for i := range gs {
		if gs[i].energy == v.energy && gs[i].hit == v.hit {
			gs[i].ships += v.ships
			return gs
		}
	}
	return append(gs, v)
}

// bulkHits applies n identical hits to def, as many at once as cannot change
// each other's outcome.
func (r *Rules) bulkHits(att *Combatant, g *Gun, crit bool, n int, def *unit) {
	if n > 0 && g.Type == "em" {
		def.zapped = true
	}
	for n > 0 && def.hull > 0 {
		h := r.ResolveGun(att, g, crit, def.target())
		same := n
		if h.Shield > 0 {
			same = min(n, max(def.shield/h.Shield, 1))
		}
		def.take(Hit{Shield: h.Shield * same, Hull: h.Hull * same})
		n -= same
	}
}

func (r *Rules) crowdEndTick(w *crowd) {
	c := w.variants[0]
	w.quiet = nextQuiet(w.quiet, w.hurt)
	if r.recharges(w.quiet, w.shield > 0) {
		w.shield = min(w.shield+float64(c.Recharge), float64(c.MaxShield))
	}
	w.hull = min(w.hull+float64(c.Repair), float64(c.MaxHull))
	w.hurt = false
	w.tick(c)
}

// draw takes one ship out of the crowd to be the defender's next target.
func (w *crowd) draw(rng *rand.Rand) *unit {
	pick := rng.IntN(w.count())
	d := 0
	for pick >= w.byDisrupt[d] {
		pick -= w.byDisrupt[d]
		d++
	}
	w.byDisrupt[d]--
	return &unit{
		variants: w.variants, clock: w.copy(), disrupt: d, quiet: w.quiet,
		shield: int(math.Round(w.shield)), hull: int(math.Ceil(w.hull)),
	}
}

// Swarm fights n copies of att against one def. The swarm fires first each
// tick; the defender shoots one ship at a time until it dies.
func (r *Rules) Swarm(att, def *Combatant, n int, o FightOpts, rng *rand.Rand) SwarmResult {
	if n <= 0 {
		return SwarmResult{}
	}
	v := r.variants(att)
	d, focus := r.newUnit(r.variants(def)), r.newUnit(v)
	rest := &crowd{
		variants: v, clock: newClock(att), byDisrupt: make([]int, r.EMDisruption.Ticks+1),
		shield: float64(att.MaxShield), hull: float64(att.MaxHull), quiet: r.RegenQuietTicks,
	}
	rest.byDisrupt[0] = n - 1
	kills := 0
	dist := swarmStartDistance
	for tick := range o.MaxTicks {
		r.fire(focus, d, dist, rng)
		if d.hull > 0 {
			r.crowdFire(rest, d, dist, rng)
		}
		if d.hull <= 0 {
			return SwarmResult{SwarmWin: true, Kills: kills, Ticks: tick + 1}
		}
		if rest.hull <= 0 { // reflected damage wore them all down
			kills += rest.count()
			clear(rest.byDisrupt)
		}
		if focus.hull > 0 {
			r.fire(d, focus, dist, rng)
		}
		r.endTick(d)
		r.crowdEndTick(rest)
		if focus.hull > 0 {
			r.endTick(focus)
		} else {
			kills++
			if rest.count() == 0 {
				return SwarmResult{Kills: kills, Ticks: tick + 1}
			}
			focus = rest.draw(rng)
		}
		dist = max(dist-1, o.HoldDistance)
	}
	return SwarmResult{Kills: kills, Ticks: o.MaxTicks}
}

// SwarmCrossover finds the smallest swarm of att that beats def more than
// half the time.
func (r *Rules) SwarmCrossover(att, def *Combatant, nMax, runs, maxTicks int, seed uint64) Crossing {
	return SearchCrossover(nMax, runs, seed, func(n int, rng *rand.Rand) SwarmResult {
		return r.Swarm(att, def, n, FightOpts{MaxTicks: maxTicks}, rng)
	})
}
