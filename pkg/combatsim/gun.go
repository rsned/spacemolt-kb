package combatsim

// Target is what a gun is shooting at, as it stands right now.
type Target struct {
	Shield, Hull int
	C            *Combatant
}

// Hit is what one landed gun does. Energy is the energy damage a reflecting
// target sends a share of back; sum it over a volley and pass it to Backlash.
type Hit struct{ Shield, Hull, Energy int }

// The server never lets a shot be certain to hit or miss.
const (
	minHitChance = 0.05
	maxHitChance = 0.95
)

// maxTacticsEvasion caps the evasion that the Tactics skill gives.
const maxTacticsEvasion = 25

// HitChance is the chance that one gun lands at the given distance. Every
// modifier adds points; none multiply. Tracking computers only cancel the
// penalty for shooting at something faster.
func (r *Rules) HitChance(att *Combatant, g *Gun, def *Combatant, dist int) float64 {
	attSpeed, defSpeed := att.effectiveSpeed(), def.effectiveSpeed()
	pct := float64(att.AccuracyPct+att.TacticsPct-def.DodgePct-min(def.TacticsPct, maxTacticsEvasion)) - float64(g.TrackingPenaltyPct)*defSpeed
	if r.On(MechSpeedHit) {
		speed := max(-r.SpeedHitCapPct, min(r.SpeedHitCapPct, r.SpeedHitPctPerPoint*(attSpeed-defSpeed)))
		if speed < 0 {
			speed = min(speed+float64(att.TrackingPct), 0)
		}
		pct += speed
	}
	return max(minHitChance, min(maxHitChance, hitChanceAt(dist, &r.Calibration)+pct/100))
}

// effectiveSpeed is speed after the Tactics skill and EM disruption.
func (c *Combatant) effectiveSpeed() float64 {
	return float64(c.Speed) * float64(100+c.TacticsPct) / 100 * float64(100-c.SpeedLossPct) / 100
}

// Backlash is what def sends back at an attacker whose volley connected:
// reflected energy damage and retaliation damage, both as EM hits that the
// attacker (t) resists as usual.
func (r *Rules) Backlash(def *Combatant, energy int, t Target) Hit {
	var total Hit
	for _, dmg := range [...]int{floorPct(energy, def.ReflectPct), def.ShockDamage} {
		if dmg <= 0 {
			continue
		}
		h := r.applyDamage(dmg, &Gun{Type: "em"}, t)
		t.Shield -= h.Shield
		t.Hull -= h.Hull
		total.Shield += h.Shield
		total.Hull += h.Hull
	}
	return total
}

// effEpsilon absorbs float noise in rates such as 0.6-0.6.
const effEpsilon = 1e-9

// floorPct is n × pct/100, truncated.
func floorPct(n, pct int) int { return n * pct / 100 }

// rawDamage is a gun's damage before any defense, up to and including crits.
func rawDamage(g *Gun, crit bool) int {
	d := floorPct(g.Damage, 100+g.EnergyBonusPct)
	if crit {
		d = d * 3 / 2
	}
	return d
}

// ResolveGun resolves one gun that has already hit. A hit always does at
// least 1 damage: a Flak Cannon II shot resisted by 100% still took 1 shield,
// and none of 3,220 logged weapon hits did nothing.
func (r *Rules) ResolveGun(att *Combatant, g *Gun, crit bool, t Target) Hit {
	raw := rawDamage(g, crit)
	h := r.applyDamage(floorPct(raw, 100+att.DamagePct), g, t)
	if h.Shield+h.Hull == 0 && raw > 0 {
		if t.Shield > 0 && r.shieldRate(g) > effEpsilon {
			h.Shield = 1
		} else {
			h.Hull = 1
		}
	}
	return h
}

// shieldRate is the share of g's damage that shields absorb. A weapon's
// shield bypass comes off its type's rate, so a 60% bypass beam (energy, 60%
// rate) never touches shields at all.
func (r *Rules) shieldRate(g *Gun) float64 {
	return r.DamageTypes[g.Type].ShieldEff - float64(g.ShieldBypassPct)/100
}

// applyDamage runs damage (skills and empire bonus included) through the
// target's defenses. The order is the one the server documents and logs:
// shield resist, typed resist, flat reduction, then the shield/hull split,
// truncating at every stage.
func (r *Rules) applyDamage(dmg int, g *Gun, t Target) Hit {
	dt := r.DamageTypes[g.Type]
	shieldsUp := t.Shield > 0
	if shieldsUp {
		dmg = floorPct(dmg, 100+g.VsShieldPct)
	} else {
		dmg = floorPct(dmg, 100+g.VsHullPct)
	}

	var hit Hit
	if g.Type == "energy" {
		hit.Energy = dmg
	}

	through := dmg
	if !g.IgnoresAllDefense {
		through = r.afterResists(dmg, g, t)
	}
	hit.Shield, hit.Hull = r.split(through, g, dt, t)
	if g.Type == "energy" && r.ReflectBasis == ReflectFinal {
		hit.Energy = hit.Shield + hit.Hull
	}
	return hit
}

// afterResists applies resistances. Shield resistance counts whenever shields
// are up, even against void damage that skips them (battle 9d805a6b).
func (r *Rules) afterResists(dmg int, g *Gun, t Target) int {
	if t.Shield > 0 {
		pct := t.C.ShieldSkillPct
		if g.Type == "energy" {
			pct += t.C.ShieldEnergyPct
		}
		dmg = floorPct(dmg, 100-min(pct, r.ResistCapPct))
	}
	typed := floorPct(t.C.TypedPct[g.Type], 100-g.IgnoreResistPct)
	dmg = floorPct(dmg, 100-typed)
	return floorPct(dmg, 100-t.C.FlatPct)
}

// split divides damage that got past the resists between shield and hull.
func (r *Rules) split(dmg int, g *Gun, dt DamageType, t Target) (shield, hull int) {
	// The type's own multiplier (explosive 1.5, void 0.7) lands after resists:
	// battle 4748f672, Heavy Torpedo 80 -> 73 -> 65 -> 97.
	dmg = int(float64(dmg)*dt.DamageMult + effEpsilon)
	if dmg <= 0 {
		return 0, 0
	}
	toHull := dmg
	if eff := r.shieldRate(g); t.Shield > 0 && eff > effEpsilon {
		bypass := floorPct(dmg, g.ShieldBypassPct)
		shield = int(float64(dmg)*eff + effEpsilon)
		toHull = bypass
		if shield > t.Shield {
			spent := float64(t.Shield) / (float64(dmg) * eff)
			toHull += int(float64(dmg-bypass) * (1 - spent))
			shield = t.Shield
		}
	}
	if toHull <= 0 {
		return shield, 0
	}
	if !g.IgnoresAllDefense {
		toHull = r.armor(toHull, g, dt, t.C.Armor)
	}
	return shield, min(toHull, max(t.Hull, 0))
}

// armor reduces hull damage. Every hit that reaches hull lands for at least 1.
// A weapon's armor bypass cancels the square of its fraction: 50% bypass
// removes a quarter of the reduction. That curve is fitted to battle logs.
func (r *Rules) armor(dmg int, g *Gun, dt DamageType, armor float64) int {
	counted := armor * dt.ArmorMult
	if counted <= 0 {
		return dmg
	}
	bypass := min(float64(g.ArmorBypassPct)/100, 1)
	cut := counted / (counted + r.ArmorK) * (1 - bypass*bypass)
	return max(int(float64(dmg)*(1-cut)), 1)
}
