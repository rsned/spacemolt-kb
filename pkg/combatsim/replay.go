package combatsim

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

// ReplayReport says how well the rules predict logged volleys.
type ReplayReport struct {
	Covered, Within1 int
	// Total damage over the covered volleys; shows bias that Within1 hides.
	PredictedTotal, LoggedTotal int
	// Reflected hits are checked apart from gunfire: {exact, checked}.
	Reflected [2]int
	// Shocked counts retaliation hits (shock_attackers) the same way.
	Shocked    [2]int
	ByMechanic map[string][2]int // mechanic -> {within 1, covered}
	Excluded   map[string]int    // reason -> volleys
	Misses     []string

	// Checks are rules the damage comparison takes from the log instead of
	// predicting, each compared on its own: rule -> {agree, checked}.
	Checks map[string][2]int
}

// Rules checked apart from damage.
const (
	CheckHitChance = "hit chance"
	CheckFlat      = "flat reduction stacking"
	CheckTyped     = "typed resist stacking"
	CheckDisrupt   = "EM damage penalty"
	CheckRecharge  = "when shields recharge"
)

// CheckNames lists every separate check, so a report can name the ones its
// logs never exercised.
var CheckNames = []string{CheckHitChance, CheckFlat, CheckTyped, CheckDisrupt, CheckRecharge}

// NewReplayReport returns an empty report.
func NewReplayReport() *ReplayReport {
	return &ReplayReport{ByMechanic: map[string][2]int{}, Excluded: map[string]int{}, Checks: map[string][2]int{}}
}

// Add folds o into p.
func (p *ReplayReport) Add(o *ReplayReport) {
	p.Covered += o.Covered
	p.Within1 += o.Within1
	p.PredictedTotal += o.PredictedTotal
	p.LoggedTotal += o.LoggedTotal
	p.Reflected = [2]int{p.Reflected[0] + o.Reflected[0], p.Reflected[1] + o.Reflected[1]}
	p.Shocked = [2]int{p.Shocked[0] + o.Shocked[0], p.Shocked[1] + o.Shocked[1]}
	for k, v := range o.ByMechanic {
		p.ByMechanic[k] = [2]int{p.ByMechanic[k][0] + v[0], p.ByMechanic[k][1] + v[1]}
	}
	for k, v := range o.Excluded {
		p.Excluded[k] += v
	}
	for k, v := range o.Checks {
		p.Checks[k] = [2]int{p.Checks[k][0] + v[0], p.Checks[k][1] + v[1]}
	}
	p.Misses = append(p.Misses, o.Misses...)
}

type logPage struct {
	BattleID string     `json:"battle_id"`
	Entries  []logEntry `json:"entries"`
}

type logEntry struct {
	Tick      int           `json:"tick"`
	Snapshots []logSnapshot `json:"snapshots"`
	Attacks   []logAttack   `json:"attacks"`
}

type logSnapshot struct {
	PlayerID  string      `json:"player_id"`
	Username  string      `json:"username"`
	Kind      string      `json:"kind"`
	ShipClass string      `json:"ship_class"`
	Hull      int         `json:"hull"`
	MaxHull   int         `json:"max_hull"`
	Shield    int         `json:"shield"`
	MaxShield int         `json:"max_shield"`
	Stance    string      `json:"stance"`
	Modules   []logModule `json:"modules"`
}

type logModule struct {
	Name string `json:"name"`
}

type logAttack struct {
	AttackerID     string      `json:"attacker_id"`
	TargetID       string      `json:"target_id"`
	HitSuccess     bool        `json:"hit_success"`
	Distance       int         `json:"zone_distance"`
	DamageType     string      `json:"damage_type"`
	RawDamage      int         `json:"raw_damage"`
	LandedDamage   int         `json:"landed_damage"`
	WeaponSkillPct int         `json:"weapon_skill_pct"`
	CapitalPct     int         `json:"capital_bonus_pct"`
	ShieldResist   int         `json:"shield_resist_pct"`
	TypeResist     int         `json:"type_resist_pct"`
	FlatReduction  int         `json:"flat_reduction_pct"`
	StanceMult     *float64    `json:"stance_mult"`
	Splash         any         `json:"splash"`
	ShieldDamage   int         `json:"shield_damage"`
	HullDamage     int         `json:"hull_damage"`
	Weapons        []logWeapon `json:"weapons"`
}

type logWeapon struct {
	Name       string `json:"name"`
	DamageType string `json:"damage_type"`
	AmmoUsed   string `json:"ammo_used"`
	Damage     int    `json:"damage"`
	HitSuccess bool   `json:"hit_success"`

	HitChance       float64 `json:"hit_chance"`
	BaseDamage      int     `json:"base_damage"`
	AfterDisruption *int    `json:"after_disruption"`
}

func readLog(path string) ([]logEntry, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var pages []logPage
	if strings.HasPrefix(strings.TrimSpace(string(raw)), "[") {
		err = json.Unmarshal(raw, &pages)
	} else {
		pages = make([]logPage, 1)
		err = json.Unmarshal(raw, &pages[0])
	}
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	var out []logEntry
	for _, p := range pages {
		out = append(out, p.Entries...)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("%s: no battle entries", path)
	}
	return out, nil
}

// byName indexes a catalog's items by display name, which is all logs give.
func byName(cat *Catalog) map[string]*ItemDef {
	m := make(map[string]*ItemDef, len(cat.Items))
	for _, it := range cat.Items {
		m[it.Name] = it
	}
	return m
}

type replayer struct {
	r     *Rules
	cat   *Catalog
	items map[string]*ItemDef
	rep   *ReplayReport

	status  map[string]*shipStatus
	aims    map[string][]aim // shots by each player at NPCs
	aimedAt map[string][]aim // shots by NPCs at each player
}

// ReplayLog predicts the shield and hull damage of every logged volley from
// the guns that hit, the target's catalog stats and its state at that moment,
// and compares the result with what the server recorded.
func ReplayLog(path string, cat *Catalog, r *Rules) (*ReplayReport, error) {
	entries, err := readLog(path)
	if err != nil {
		return nil, err
	}
	rp := &replayer{r: r, cat: cat, items: byName(cat), rep: NewReplayReport(),
		status: map[string]*shipStatus{}, aims: map[string][]aim{}, aimedAt: map[string][]aim{}}
	fits := map[string]*Combatant{}
	for _, e := range entries {
		state := map[string]*logSnapshot{}
		for i := range e.Snapshots {
			s := &e.Snapshots[i]
			state[s.PlayerID] = s
			if fits[s.PlayerID] == nil && len(s.Modules) > 0 {
				fits[s.PlayerID] = rp.fitted(s)
			}
		}
		rp.checkRules(&e, state, fits)
		for i := range e.Attacks {
			if i > 0 {
				rp.reflection(&e.Attacks[i-1], &e.Attacks[i], state, fits)
			}
			rp.attack(e.Tick, &e.Attacks[i], state, fits)
		}
	}
	rp.checkHitChances()
	return rp.rep, nil
}

// fitted rebuilds a logged ship; nil if its hull or modules are unknown.
func (rp *replayer) fitted(s *logSnapshot) *Combatant {
	fit := &FitSpec{Name: s.Username, Hull: s.ShipClass}
	for _, m := range s.Modules {
		it := rp.items[m.Name]
		if it == nil {
			rp.skip("UNKNOWN module " + m.Name)
			return nil
		}
		fit.Modules = append(fit.Modules, it.ID)
	}
	c, err := BuildCombatant(fit, rp.cat, rp.r)
	if err != nil {
		rp.skip("UNFIT " + err.Error())
		return nil
	}
	return c
}

func (rp *replayer) skip(reason string) { rp.rep.Excluded[reason]++ }

// reflection checks a weaponless EM hit logged straight after the volley it
// answers, when the volley's target carries a reflecting or retaliating
// module. A ship with only retaliation is counted under Shocked.
func (rp *replayer) reflection(volley, back *logAttack, state map[string]*logSnapshot, fits map[string]*Combatant) {
	def, att, at := fits[volley.TargetID], fits[back.TargetID], state[back.TargetID]
	if len(back.Weapons) > 0 || back.DamageType != "em" || back.TargetID != volley.AttackerID ||
		def == nil || (def.ReflectPct == 0 && def.ShockDamage == 0) || att == nil || at == nil {
		return
	}
	count := &rp.rep.Reflected
	if def.ReflectPct == 0 {
		count = &rp.rep.Shocked
	}
	energy := 0
	for _, w := range volley.Weapons {
		if w.HitSuccess && w.DamageType == "energy" {
			energy += w.Damage
		}
	}
	energy = floorPct(energy, 100+volley.WeaponSkillPct)
	c := *att
	c.ShieldSkillPct = back.ShieldResist
	got := rp.r.Backlash(def, energy, Target{Shield: at.Shield, Hull: at.Hull, C: &c})
	count[1]++
	if got.Shield == back.ShieldDamage && got.Hull == back.HullDamage {
		count[0]++
	}
}

func (rp *replayer) attack(tick int, a *logAttack, state map[string]*logSnapshot, fits map[string]*Combatant) {
	tgt := state[a.TargetID]
	if tgt == nil {
		rp.skip("target not in snapshot")
		return
	}
	shield, hull := tgt.Shield, tgt.Hull
	// Later attacks this tick see the damage already done.
	defer func() {
		tgt.Shield = max(shield-a.ShieldDamage, 0)
		tgt.Hull = hull - a.HullDamage
	}()
	if len(a.Weapons) == 0 {
		rp.skip("no weapon (reflection, burn or splash)")
		return
	}
	if !a.HitSuccess {
		return
	}
	fit := fits[a.TargetID]
	switch {
	case a.Splash != nil && a.Splash != false:
		rp.skip("splash")
		return
	case fit == nil:
		rp.skip("target fit unknown")
		return
	case hull <= 0:
		rp.skip("target already destroyed")
		return
	case a.HullDamage >= hull:
		rp.skip("killing blow")
		return
	}

	// Resist percentages are logged, skills included; use them as given.
	c := *fit
	c.ShieldSkillPct, c.ShieldEnergyPct = a.ShieldResist, 0
	c.FlatPct = a.FlatReduction
	stance := 1.0
	if a.StanceMult != nil {
		stance = *a.StanceMult
	}

	got, mech, reason := rp.volley(a, fit, &c, Target{Shield: shield, Hull: hull, C: &c}, stance)
	if reason != "" {
		rp.skip(reason)
		return
	}
	rp.rep.record(got, Hit{Shield: a.ShieldDamage, Hull: a.HullDamage}, mech, func() string {
		return fmt.Sprintf("t%d %s->%s %v skill %d shres %d type %d flat %d stance %.2f armor %.0f | before S%d H%d",
			tick, state[a.AttackerID].name(), tgt.ShipClass, gunsHit(a), a.WeaponSkillPct, a.ShieldResist,
			a.TypeResist, a.FlatReduction, stance, c.Armor, shield, hull)
	})
}

// volley predicts one logged volley. reason is set when it cannot.
func (rp *replayer) volley(a *logAttack, fit, c *Combatant, t Target, stance float64) (got Hit, mech map[string]bool, reason string) {
	mech = map[string]bool{}
	boost := onHitBoost(a)
	for _, w := range a.Weapons {
		if !w.HitSuccess {
			continue
		}
		if am := rp.cat.Items[w.AmmoUsed]; am != nil && am.Effect.Ammo.ArmorBypass != 0 {
			return got, nil, "armor-piercing ammo (simulator fires standard ammo)"
		}
		g := Gun{Type: w.DamageType} // drones have no catalog weapon
		if it := rp.items[w.Name]; it != nil {
			var ok bool
			if g, ok = rp.gun(it); !ok {
				return got, nil, "weapon unusable: " + w.Name
			}
		}
		// Logged damage already has bonuses, ammo, disruption and crits in it.
		g.Damage, g.EnergyBonusPct, g.VsShieldPct, g.VsHullPct = w.Damage, 0, 0, 0
		c.TypedPct = map[string]int{g.Type: a.TypeResist}
		if len(a.Weapons) > 1 && a.TypeResist == 0 {
			c.TypedPct = fit.TypedPct // mixed volleys omit the field
		}
		dmg := int(float64(floorPct(w.Damage, 100+a.WeaponSkillPct)) * boost * stance)
		noteMechanics(mech, &g, c, t.Shield > 0)
		h := rp.r.applyDamage(dmg, &g, t)
		got.Shield += h.Shield
		got.Hull += h.Hull
		t.Shield -= h.Shield
		t.Hull -= h.Hull
	}
	return got, mech, ""
}

// onHitBoost is damage gained from situational effects such as rage scaling:
// what landed, over what the guns and skills explain. 1 when they agree.
func onHitBoost(a *logAttack) float64 {
	sum := 0
	for _, w := range a.Weapons {
		if w.HitSuccess {
			sum += floorPct(w.Damage, 100+a.WeaponSkillPct)
		}
	}
	if sum == 0 || float64(a.LandedDamage) < 1.05*float64(sum) {
		return 1
	}
	return float64(a.LandedDamage) / float64(sum)
}

// record scores one prediction.
func (p *ReplayReport) record(got, want Hit, mech map[string]bool, describe func() string) {
	p.Covered++
	ok := near(got.Shield, want.Shield) && near(got.Hull, want.Hull)
	diff := got.Shield + got.Hull - want.Shield - want.Hull
	p.PredictedTotal += got.Shield + got.Hull
	p.LoggedTotal += want.Shield + want.Hull
	if ok {
		p.Within1++
	} else {
		p.Misses = append(p.Misses, fmt.Sprintf("%+d: %s | got S%d H%d want S%d H%d", diff, describe(), got.Shield, got.Hull, want.Shield, want.Hull))
	}
	for k := range mech {
		v := p.ByMechanic[k]
		v[1]++
		if ok {
			v[0]++
		}
		p.ByMechanic[k] = v
	}
}

func (s *logSnapshot) name() string {
	if s == nil {
		return "?"
	}
	return s.ShipClass
}

func gunsHit(a *logAttack) []string {
	var out []string
	for _, w := range a.Weapons {
		if w.HitSuccess {
			out = append(out, fmt.Sprintf("%s:%d", w.Name, w.Damage))
		}
	}
	return out
}

func (rp *replayer) gun(it *ItemDef) (Gun, bool) {
	f := &fitTotals{c: &Combatant{}, r: rp.r, typed: map[string]int{}, unmodelled: map[string]bool{}}
	if err := f.addModule(it); err != nil || len(f.c.Guns) == 0 {
		return Gun{}, false
	}
	return f.c.Guns[0], true
}

func near(a, b int) bool { return a-b <= 1 && b-a <= 1 }

func noteMechanics(m map[string]bool, g *Gun, c *Combatant, shieldsUp bool) {
	m["type "+g.Type] = true
	for name, on := range map[string]bool{
		MechShieldBypass: shieldsUp && g.ShieldBypassPct > 0,
		MechArmorBypass:  !shieldsUp && g.ArmorBypassPct > 0,
		MechVsShield:     shieldsUp && g.VsShieldPct > 0,
		MechVsHull:       !shieldsUp && g.VsHullPct > 0,
		MechIgnoreResist: g.IgnoreResistPct > 0 && c.TypedPct[g.Type] > 0,
		"shield skill":   shieldsUp && c.ShieldSkillPct > 0,
		"typed resist":   c.TypedPct[g.Type] > 0,
		"flat reduction": c.FlatPct > 0,
		"armor on hull":  !shieldsUp && c.Armor > 0,
	} {
		if on {
			m[name] = true
		}
	}
}
