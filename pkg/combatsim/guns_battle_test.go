package combatsim

import (
	"math"
	"math/rand/v2"
	"slices"
	"testing"
)

func rngFor(i int) *rand.Rand { return rand.New(rand.NewPCG(uint64(i)+1, 99)) }

func swarmRate(r *Rules, att, def *Combatant, n, runs int) float64 {
	wins := 0
	for i := range runs {
		if r.Swarm(att, def, n, FightOpts{MaxTicks: 3000}, rngFor(i)).SwarmWin {
			wins++
		}
	}
	return float64(wins) / float64(runs)
}

func multiRate(r *Rules, att, def *Combatant, n, runs int) float64 {
	ships := make([]Entrant, 0, n+1)
	for range n {
		ships = append(ships, Entrant{C: att, Team: 0})
	}
	ships = append(ships, Entrant{C: def, Team: 1})
	wins := 0
	for i := range runs {
		if r.Multi(ships, nil, FightOpts{MaxTicks: 3000}, rngFor(i)).WinningTeam == 0 {
			wins++
		}
	}
	return float64(wins) / float64(runs)
}

// The crowd model must agree with simulating every ship, on a hull that
// reflects damage, which is where the two differ most.
func TestSwarmMatchesMulti(t *testing.T) {
	r := mustRules(t, "2026-12-17")
	opus := mustStock(t, "opus_magna", "2026-12-17")
	if opus.ReflectPct == 0 {
		t.Fatal("stock Opus Magna should reflect energy damage")
	}
	for _, hull := range []string{"shard", "threshold", "prospect"} {
		att := mustStock(t, hull, "2026-12-17")
		n := r.SwarmCrossover(att, opus, 4096, 100, 3000, 7).N
		if n == 0 {
			t.Fatalf("%s: no crossover", hull)
		}
		for _, size := range []int{max(n-2, 1), n, n + 2} {
			a, b := swarmRate(r, att, opus, size, 200), multiRate(r, att, opus, size, 200)
			t.Logf("%s ×%d: swarm %.2f, multi %.2f", hull, size, a, b)
			if math.Abs(a-b) > 0.12 {
				t.Errorf("%s ×%d: swarm model %.2f, ship by ship %.2f", hull, size, a, b)
			}
		}
	}
}

func testShip(guns ...Gun) *Combatant {
	for i := range guns {
		guns[i].Cooldown = max(guns[i].Cooldown, 1)
		guns[i].Reach = 6
	}
	return &Combatant{MaxHull: 100, Speed: 1, Guns: guns}
}

func TestZeroDamageIsInfinite(t *testing.T) {
	r := mustRules(t, "2026-12-17")
	if c := r.SwarmCrossover(testShip(), testShip(Gun{Type: "energy", Damage: 10}), 64, 20, 200, 1); c.N != 0 {
		t.Errorf("unarmed swarm wins at %d, want never", c.N)
	}
}

func TestReflectionCanKillTheSwarm(t *testing.T) {
	r := mustRules(t, "2026-12-17")
	att := testShip(Gun{Type: "energy", Damage: 100})
	att.MaxHull = 20
	mirror := testShip()
	mirror.MaxHull, mirror.ReflectPct = 100000, 75
	got := r.Swarm(att, mirror, 50, FightOpts{MaxTicks: 500}, rngFor(1))
	if got.SwarmWin || got.Kills != 50 {
		t.Errorf("%+v, want all 50 ships lost to their own reflected fire", got)
	}
	// A shot that destroys the target sends nothing back.
	mirror.MaxHull = 1
	if got := r.Swarm(att, mirror, 1, FightOpts{MaxTicks: 500}, rngFor(1)); !got.SwarmWin {
		t.Errorf("%+v, want a win", got)
	}
}

func TestGunRollsAreIndependent(t *testing.T) {
	r := *mustRules(t, "2026-12-17")
	r.HitChanceByDistance = []float64{0.5}
	r.HitChanceA = 0.5
	att := testShip(Gun{Type: "kinetic", Damage: 10}, Gun{Type: "kinetic", Damage: 10})
	single := func(mode string) float64 {
		r.HitRoll = mode
		ones := 0
		for i := range 2000 {
			tgt := r.newUnit(r.variants(&Combatant{MaxHull: 1000, Speed: 1}))
			r.fire(r.newUnit(r.variants(att)), tgt, 0, rngFor(i))
			if tgt.hull == 990 {
				ones++
			}
		}
		return float64(ones) / 2000
	}
	if got := single(HitRollGun); math.Abs(got-0.5) > 0.05 {
		t.Errorf("per-gun rolls: exactly one hit %.2f of the time, want about 0.50", got)
	}
	if got := single(HitRollShip); got != 0 {
		t.Errorf("per-ship rolls: exactly one hit %.2f of the time, want never", got)
	}
}

func TestEndTickRecharge(t *testing.T) {
	r := mustRules(t, "2026-12-17")
	u := r.newUnit(r.variants(&Combatant{MaxHull: 100, MaxShield: 100, Recharge: 10, Repair: 3}))
	u.shield, u.hull = 50, 50
	var shields, hulls []int
	u.hurt = true
	for range 4 {
		r.endTick(u)
		shields, hulls = append(shields, u.shield), append(hulls, u.hull)
	}
	// Battle 4748f672, ticks 2673358-2673361: two quiet ticks, then recharge.
	if want := []int{50, 50, 50, 60}; !slices.Equal(shields, want) {
		t.Errorf("shields %v, want %v", shields, want)
	}
	if want := []int{53, 56, 59, 62}; !slices.Equal(hulls, want) {
		t.Errorf("hull %v, want %v: repair runs every tick", hulls, want)
	}
}

func TestEMDisruptsForTwoTicks(t *testing.T) {
	r := mustRules(t, "2026-12-17")
	u := r.newUnit(r.variants(testShip(Gun{Type: "energy", Damage: 10})))
	u.zapped = true
	var damage []int
	for range 4 {
		damage = append(damage, u.now().Guns[0].Damage)
		r.endTick(u)
	}
	if want := []int{10, 8, 8, 10}; !slices.Equal(damage, want) {
		t.Errorf("damage by tick %v, want %v", damage, want)
	}
}

// Arena battle 4af13bdd: Rusty Prospector's Axiomata against 30 NPC Shards
// that kept three steps away. Logged: the Axiomata won on tick 49.
func TestArenaSwarmReplay(t *testing.T) {
	r := mustRules(t, "2026-12-17")
	cat := mustCatalog(t, r.CatalogID)
	axiomata, shard := arenaShips(t, r, cat)
	var ticks, taken []int
	wins := 0
	const runs = 200
	for i := range runs {
		res, left := arenaFight(r, axiomata, shard, 30, rngFor(i))
		if res.WinningTeam == 1 {
			wins++
		}
		ticks = append(ticks, res.Ticks)
		taken = append(taken, axiomata.MaxShield-left)
	}
	if wins < runs*9/10 {
		t.Errorf("Axiomata won %d of %d, want at least 90%%", wins, runs)
	}
	slices.Sort(ticks)
	slices.Sort(taken)
	lo, hi := runs*25/1000, runs*975/1000
	t.Logf("won %d/%d, length %d-%d (logged 49), shield lost %d-%d (logged %d)", wins, runs, ticks[lo], ticks[hi], taken[lo], taken[hi], arenaShieldLost)
	if ticks[lo] > 49 || ticks[hi] < 49 {
		t.Errorf("logged length 49 is outside the simulated %d-%d", ticks[lo], ticks[hi])
	}
	if taken[lo] > arenaShieldLost || taken[hi] < arenaShieldLost {
		t.Errorf("logged shield loss %d is outside the simulated %d-%d", arenaShieldLost, taken[lo], taken[hi])
	}
}

// arenaShieldLost is what the Axiomata lost to fire from distance 3. Another
// 144 came from one volley the Shards fired at distance 2 on their way in,
// which a fight held at 3 does not have.
const arenaShieldLost = 690

// arenaShips rebuilds both sides of battle 4af13bdd. The pilot's skills are
// taken from the logged percentages: damage +28, crit 14%, shield resistance
// 8%, and the evasion and accuracy that explain the logged hit chances.
func arenaShips(t *testing.T, r *Rules, cat *Catalog) (axiomata, shard *Combatant) {
	t.Helper()
	items := byName(cat)
	build := func(hull string, modules ...string) *Combatant {
		fit := &FitSpec{Name: hull, Hull: hull}
		for _, m := range modules {
			fit.Modules = append(fit.Modules, items[m].ID)
		}
		c, err := BuildCombatant(fit, cat, r)
		if err != nil {
			t.Fatal(err)
		}
		return c
	}
	axiomata = build("axiomata", "Solar Lance", "Focused Beam III", "Focused Beam III", "Heavy Pulse Laser",
		"Pulse Laser III", "Pulse Laser III", "Solarian Aegis", "Shield Booster IV", "Shield Booster III",
		"Damage Control System", "CPU Co-Processor", "Tracking Computer II", "Ship Scanner II",
		"Survey Scanner II", "Pirate Radio Scanner")
	axiomata.MaxShield = 1133
	axiomata.DamagePct, axiomata.CritPct, axiomata.ShieldSkillPct = 28, 14, 8
	axiomata.DodgePct, axiomata.AccuracyPct = 16, 37
	shard = build("shard", "Autocannon II", "Pulse Laser I", "Armor Plate I")
	shard.DamagePct = 0 // NPC pilots get no empire bonus: lasers landed 10 raw
	shard.MaxShield, shard.MaxHull = 40, 110
	return axiomata, shard
}

// arenaFight returns the result and the Axiomata's shield at the end.
func arenaFight(r *Rules, axiomata, shard *Combatant, n int, rng *rand.Rand) (MultiResult, int) {
	ships := make([]Entrant, 0, n+1)
	for range n {
		ships = append(ships, Entrant{C: shard, Team: 0})
	}
	ships = append(ships, Entrant{C: axiomata, Team: 1})
	res, units := r.multi(ships, nil, FightOpts{MaxTicks: 500, HoldDistance: 3}, rng)
	return res, units[n].shield
}
