# Last Stand Refresh Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Rebuild the Last Stand page on v0.801.1 ships and rules, show September vs now, and make the next refresh a data edit plus one command.

**Architecture:** The September engine (`engine.go`, `battle.go`, `swarm.go`) stays untouched as the reference. A second, rules-driven engine resolves damage gun by gun from a dated rules file and is checked against real battle logs. `cmd/generate-last-stand` runs it, saves a dated run, and renders the page from saved runs. `cmd/last-stand-refresh` holds the refresh helpers.

**Tech Stack:** Go 1.24+, standard library only, text/template, plain JS.

**Spec:** `docs/superpowers/specs/2026-12-17-last-stand-refresh-design.md`

**Execution:** native, in this session (owner asked to start building right away). Branch `last-stand-refresh`, worktree `~/spacemolt/kb-last-stand`.

## Global Constraints

- September results are never altered: `data/combat-sim/last_stand_matrix.json` must still be reproduced exactly by the September engine.
- Pass bar: shield and hull damage within 1 point on at least 95% of covered volleys from battles on v0.770.0 or later. Below that, stop and report; do not publish.
- Every rule carries a status: `measured`, `documented` or `assumed`.
- Every ship gets its own hull faction's empire bonus; pirate and factionless hulls get none.
- Stock fits, zero skills, fire stance, distance 6 closing to 0, one target per tick, 300 battles per probe, seeded.
- Go 1.24 idioms (range over int, `b.Loop()`); `golangci-lint` adds no findings; binaries only in `bin/`.
- Commit on the branch per task. Do not push; ask the owner first.

## Review Focus

- A defender whose damage truncates to 0 per hit: result is infinity, not an endless run or a divide by zero (Task 4).
- A swarm ship killed by reflection on the same tick it lands the winning shot: the defender's death still counts as a win (Task 4).
- Weapon with `rounds_per_shot` 10 and a 180-500 round magazine: reloads after magazine/10 shots, not 180-500 (Task 2).
- New catalog effect nobody has classified: the build fails naming the effect and hull (Task 2).
- A hull present in only one of the two runs: the comparison shows "new" or "gone", never 0 or infinity (Task 6).

## File map

| File | Responsibility |
|---|---|
| `data/combat-sim/rules/2026-09-02.json`, `2026-12-17.json` | dated rules |
| `data/combat-sim/catalogs/2026-08-27/`, `2026-12-17/` | dated ships and items |
| `data/combat-sim/runs/2026-09-02.json`, `2026-12-17.json` | saved results |
| `pkg/combatsim/rules.go` | rules type, loading, validation |
| `pkg/combatsim/combatant.go` | fit + rules -> fighting stats; effect audit |
| `pkg/combatsim/gun.go` | one gun's damage chain |
| `pkg/combatsim/guns_battle.go` | swarm and multi-ship fights, crossover |
| `pkg/combatsim/replay.go` | compare predictions with logged volleys |
| `cmd/generate-last-stand/runs.go`, `compare.go` | run files, change breakdown |
| `cmd/last-stand-refresh/` | changelog, catalog diff, log check |
| `docs/LAST_STAND_REFRESH.md` | runbook |

---

### Task 1: Dated rules and catalogs

**Files:** Create `pkg/combatsim/rules.go`, `rules_test.go`, both rules files, both catalog dirs. Modify `pkg/combatsim/loader.go` (new fields), `data/combat-sim/README.md`. The old `catalog/` and `calibration.json` move; update the paths in `cmd/combat-sim`, `cmd/generate-last-stand` and tests.

**Interfaces, produces:**
- `type Rules struct` with `ID, GameVersion, CatalogID string`; embedded `Calibration`; `HitRoll string` (`"ship"|"gun"`); `FlatStacking string` (`"sum"|"max"`); `ResistCapPct int`; `DamageTypes map[string]DamageType`; `EmpireBonus map[string]EmpireBonus`; `Mechanics map[string]Mechanic`; `WeaponSkillCapPct, CritCapPct int` (0 = unknown); `Changes, Corrections []Change`; `NotModelled map[string]string` (effect -> page text)
- `type DamageType struct{ ShieldEff, ArmorMult, DamageMult float64 }`
- `type EmpireBonus struct{ DamagePct, ShieldPct int }`
- `type Mechanic struct{ On bool; Status, Source string }`
- `type Change struct{ Text, Source, Status string }`
- `func LoadRules(path string) (*Rules, error)`; `func LatestRules(dir string) (*Rules, error)`
- `ShipDef` gains `Faction string`, `BaseSpeed int`, slot counts, `CPUCapacity`, `PowerCapacity`, `InherentCapabilities`; `ItemDef` gains `Special string`, `CombatEffects`, `HullBonus`, `HullPenalty`, `PassiveRepair`, `ResistanceBonus`, `AccuracyBonus`, `TrackingBonus`, `SpeedBonus`, `SpeedPenalty`, `RoundsPerShot`, `CPUUsage`, `PowerUsage`

Values: hit table 90/80/65/50/35/22/12 in both. Energy `ShieldEff` 0.75 then 0.60; armor multipliers as in `engine.go`; explosive `DamageMult` 1.5 in both. September: `ship`, `sum`, no empire bonus. December: `gun`, `max`, Crimson damage 8, Voidborn shield 12, Solarian 3 and 3. Cap 75.

- [ ] Test `TestLoadRules`: both files load; September energy 0.75/`ship`/`sum`; December energy 0.60/`gun`/`max`; `LatestRules` returns ID `2026-12-17`; every change has a source and a valid status.
- [ ] Test `TestRulesRejectsBadStatus`: unknown status, unknown `HitRoll`, or missing damage type returns an error naming the field.
- [ ] Implement; `go test ./pkg/combatsim/ ./cmd/combat-sim/ ./cmd/generate-last-stand/` passes with only paths changed in old tests.
- [ ] Re-run the September generator; compare with the committed matrix ignoring `generated_utc`: identical. Commit.

### Task 2: Fighting stats from fit and rules

**Files:** Create `pkg/combatsim/combatant.go`, `combatant_test.go`.

**Interfaces, produces:**
- `type Gun struct{ ID, Type string; Damage, Cooldown, Shots, Reach int; ShieldBypassPct, ArmorBypassPct, VsShieldPct, VsHullPct, EnergyBonusPct, IgnoreResistPct, TrackingPenaltyPct int }` (`Shots` = magazine / rounds per shot, 0 = no ammo)
- `type Combatant struct{ ID, Name, Faction string; MaxHull, MaxShield, Recharge, Repair, Speed int; Armor float64; FlatPct int; TypedPct map[string]int; ShieldEnergyPct, ShieldSkillPct, DamagePct, CritPct, AccuracyPct, DodgePct, ReflectPct, ShockDamage int; Guns []Gun; Unmodelled []string }`
- `func BuildCombatant(fit *FitSpec, cat *Catalog, r *Rules) (*Combatant, error)`; `func StockCombatant(hullID string, cat *Catalog, r *Rules) (*Combatant, error)`
- `func AuditEffects(cat *Catalog, r *Rules) error`

- [ ] Test `TestStockOpus` (December): hull 3100, shield 2400 raised by 3%, repair 10, reflect 20, flat 35, 8 guns, Judgment Beam bypass 50 and energy bonus 50.
- [ ] Test `TestFlatStacking`: the Combat Drone fit gives 75 under September rules, 35 under December.
- [ ] Test `TestStarters` (December): all guns Pulse Laser I; Shard 2 guns and damage +8%; Threshold shield 80 raised 12%; Cobble and Prospect unchanged.
- [ ] Test `TestRotaryMagazine`: 300 rounds at 10 per shot gives `Shots` 30.
- [ ] Test `TestMixedWeaponsAllowed` and `TestMissingModule` (`counterexample` errors naming `siege_howitzer`).
- [ ] Test `TestAuditEffects`: passes on both real catalogs; an injected special `quantum_wobble_5` fails naming it and the hull.
- [ ] Implement. Non-combat effects (mining, cargo, passengers, scanning) go in a fixed ignore list in code. Splash, lifesteal, disable, damage over time, rage, chain, drain, damage variance, damage boost on hit, anti-missile, jammer, painter, web and dampener go in `NotModelled`. Commit.

### Task 3: One gun's damage, checked against logs

**Files:** Create `pkg/combatsim/gun.go`, `gun_test.go`, `replay.go`, `replay_test.go`.

**Interfaces, produces:**
- `type Target struct{ Shield, Hull int; C *Combatant }`; `type Hit struct{ Shield, Hull, Reflect int }`
- `func (r *Rules) ResolveGun(att *Combatant, g *Gun, crit bool, t Target) Hit`
- `type ReplayReport struct{ Covered, Within1 int; ByMechanic map[string][2]int; Excluded map[string]int; Misses []string }`; `func ReplayLog(path string, cat *Catalog, r *Rules) (*ReplayReport, error)`

Chain, truncating at each stage: base damage, weapon energy bonus, type multiplier, skills plus empire, crit x1.5, conditional shield or hull bonus; then shield resist (skill plus energy shield hardener, shields up only, cap 75), typed resist less ignore (cap 75), flat; then the bypass share goes to hull and the rest to shield at `ShieldEff`; overflow goes to hull; armor uses the existing `armorReduce` law with the bypass share removed. Where logs disagree with this order, logs win and the change is noted in a comment with the battle id.

- [ ] Test `TestGunPulseLaserOnAxiomata`: 10 raw, 8% shield resist, 10% flat, energy -> 4 shield, 0 hull, reflect 2; 8 raw -> 3 shield, reflect 1 (from `4af13bdd`).
- [ ] Test `TestGunSolarLance`: 65 base becomes 81 before defences. `TestGunVoidSkipsShields`. `TestGunOverflow`: a hit larger than the remaining shield carries over at the un-reduced rate.
- [ ] Test `TestReplayCurrentLogs`: over `b60c0cd2`, `65cfc829` and the five arena logs, `Within1/Covered >= 0.95`, with excluded volleys counted by reason. Skip weaponless `em` entries as gun fire; check them separately as reflection.
- [ ] Implement, iterate against the report, record per-mechanic counts, set each mechanic's status in the December rules. Try a speed/hit-chance formula on zero-skill pairs; if none fits, leave `speed_hit` off. Commit.

### Task 4: Fights

**Files:** Create `pkg/combatsim/guns_battle.go`, `guns_battle_test.go`.

**Interfaces, produces:**
- `type FightOpts struct{ MaxTicks, HoldDistance int }` (`HoldDistance` -1 = close to 0)
- `func (r *Rules) Swarm(att, def *Combatant, n int, o FightOpts, rng *rand.Rand) SwarmResult`
- `func (r *Rules) Multi(teams []Ship2, modes map[int]TargetMode, o FightOpts, rng *rand.Rand) MultiResult` with `type Ship2 struct{ C *Combatant; Team int }`
- `func (r *Rules) SwarmCrossover(att, def *Combatant, nMax, runs, maxTicks int, seed uint64) Crossing` (shares the search in `Crossover` through an extracted helper; September output must not change)

Reflected and shock damage is spread evenly over the living swarm, tracked as a shared damage pool for the untouched ships, so cost per tick does not grow with n. The focused ship takes its own share.

- [ ] Test `TestSwarmMatchesMulti`: win rates within 0.08 at 200 runs for Shard and Threshold against Opus Magna near the crossover, with reflection on.
- [ ] Test `TestZeroDamageIsInfinite`, `TestReflectionKillStillWins`, `TestGunRollsAreIndependent` (two guns at 50% land exactly one about half the time under `gun`, never under `ship`), `TestRepairAppliesEachTick`.
- [ ] Test `TestArenaSwarmReplay`: 30 Shards with the logged fit, held at 3, logged skills: Axiomata wins at least 90% of 200 runs; logged length 49 and shield loss sit inside the simulated 2.5-97.5% range.
- [ ] Implement; September regeneration still identical. Commit.

### Task 5: Saved runs and the change breakdown

**Files:** Create `cmd/generate-last-stand/runs.go`, `runs_test.go`, `compare.go`, `compare_test.go`, `data/combat-sim/runs/2026-09-02.json`, `data/combat-sim/fits/energy_wall_opus.json`. Modify `main.go`.

**Interfaces, produces:**
- `type Run struct{ ID, RulesID, CatalogID, GameVersion string; Matrix Matrix; HighEnd []HighEndCase; MultiOpus *MultiOpusData; Steps map[string]map[string]Breakdown; Unrated map[string]string }`
- `type HighEndCase struct{ Name, Note string; N map[string]int }`; `type Breakdown struct{ Fixes, Ships, Rules *int }` (N after each step; nil = n/a)
- `func SaveRun(dir string, r *Run) error` (refuses to overwrite an existing ID unless `-replace`), `LoadRuns(dir string) ([]*Run, error)` (date order), `CompareRuns(base, cur *Run) []Change2` with `State` `"both"|"new"|"gone"`

September's High-End numbers 49/84/69/81/124 and Multi-Opus 39; 60/66; 78/94; 93/121 come from the published page.

- [ ] Test `TestSeptemberRunMatchesPublished`: Opus 32/41/56/41/80, the callout numbers above, 305 rows.
- [ ] Test `TestCompareStates` (both, new, gone, infinity to finite) and `TestSaveRunRefusesOverwrite`.
- [ ] Test `TestEnergyWallFitIsLegal`: within Opus Magna's 8/6/6 slots, 125 CPU and 350 power.
- [ ] Implement the `-rules`, `-catalogs`, `-runs`, `-page` flags and the three-step breakdown. Commit.

### Task 6: The page

**Files:** Modify `cmd/generate-last-stand/render.go` and `render_test.go`; create `cmd/generate-last-stand/page.tmpl.html` (template moved out of the Go string, embedded).

**Interfaces, consumes:** `Run`, `LoadRuns`, `CompareRuns`. **Produces:** `func RenderPage(runs []*Run, rules *Rules) (string, error)`.

- [ ] Test `TestPageHasNoStaleClaims`: rendered text lacks `75% cap`, `Only 75%`, `two-autocannon`, `335 hulls`, `EM disruptor` as a starter weapon; shows v0.801.1.
- [ ] Test `TestComparisonIsLast`: `id="ls-changes"` follows the matrix and the notes; Opus row shows `32` and the new N; a new hull shows "new".
- [ ] Test `TestDamageTypesFromRules`: six cards whose numbers come from the rules file.
- [ ] Test `TestPageDeterministic`: two renders of the same runs are byte-identical.
- [ ] Implement per spec section 5, including hull markers for unmodelled effects, the unrated list, empire-bonus assumption, the note on computer-controlled swarms, and a run picker shown only with three or more runs. Commit.

### Task 7: Refresh tool and runbook

**Files:** Create `cmd/last-stand-refresh/{main,changelog,catalogdiff,checklogs}.go` with tests, `docs/LAST_STAND_REFRESH.md`.

**Interfaces, produces:** `last-stand-refresh changelog -since 0.801.1`, `catalog-diff -from DIR -to DIR`, `check-logs -rules FILE LOG...`.

- [ ] Test `TestParseChangelog` on a saved two-release HTML sample: versions and notes extracted, combat filter keeps "Every weapon now rolls its own hit" and drops a market note; `-since` is numeric, so 0.99.0 sorts before 0.100.0.
- [ ] Test `TestCatalogDiff`: between the two committed catalogs it reports the starter weapon changes, 57 new hulls, and any unclassified effects.
- [ ] Implement with a pause between page requests and a clear error when a page yields no versions. Write the runbook: triggers, the six steps with exact commands, finding battles in the public feed (the arena drills especially), exporting logs, adding a mechanic, sanity checks. Commit.

### Task 8: Run, check, hand over

- [ ] Generate the December run and page. Review the biggest movers by hand: explain the top five in each direction from the breakdown, and investigate anything that cannot be explained.
- [ ] `go build ./...`, `go test ./...`, `golangci-lint run ./...`.
- [ ] Check the page in a browser, light and dark, wide and narrow: filters, drawer, comparison search.
- [ ] Follow the runbook from the top on a scratch copy and fix every gap.
- [ ] Fresh reviewer on the whole branch; fix findings. Commit, then report to the owner and ask before merging or pushing.
