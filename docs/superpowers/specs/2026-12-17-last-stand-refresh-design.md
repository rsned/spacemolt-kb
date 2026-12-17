# Last Stand refresh: current combat rules, September comparison, repeatable process

Status: approved by the owner 2026-12-17. Page: `kb/did_you_know/last_stand.html`.

## Intent

The page answers "how many identical starter ships beat this hull more than
half the time?" It was computed on 2026-09-02 and combat has changed a lot
since. The owner wants it to show where things stand now, to keep the original
numbers in a section at the end so readers see how things changed, and to have
a documented process for repeating this every 2-3 months as ships, weapons and
rules are rebalanced.

## Goals

1. Same URL, current ships and rules, with the game version and date shown.
2. A final section comparing September with now, for every hull.
3. A refresh that needs a data file edit, a check, and one command, unless the
   game adds a mechanic the simulator has never had.
4. A runbook someone with no memory of this work can follow.

## Non-goals

Boarding, drones, mines, stations, movement tactics, stances other than fire,
changes to the 1v1 `combat-sim` CLI beyond keeping it working, automatic
extraction of rules from patch notes.

## Anti-goals

- A page whose text contradicts its numbers (today's hard-coded prose).
- Rules stated as fact without a source.
- Losing or silently altering the September results.

## Approaches considered

- **A. Dated rule sets + saved runs + one command (picked by the owner).**
  More work now; a truly new mechanic still needs code. Old rules stay
  runnable, so old tests survive and changes can be split into rules vs ships.
- **B. Update the simulator in place + checklist.** Faster once, but every
  refresh edits code and page text by hand and breaks the tests that replay
  August and September battles.

## What changed in the game (v0.575 to v0.801.1)

| Rule | September | Now | Source |
|---|---|---|---|
| To-hit | one roll per ship volley | one roll per gun | v0.593.0, logs |
| Energy damage vs shields | 75% | 60% | v0.770.0, logs consistent |
| Flat/adaptive reduction | adds, cap 75% | strongest module only, cap 75% | v0.677.2 |
| Typed hardeners | add, cap 75% | same | docs |
| Empire pilot bonus | none | Crimson +8% damage, Voidborn +12% shield, Solarian +3% both | v0.686.0, v0.715.3 |
| Starter weapons | autocannon / pulse laser / EM disruptor | Pulse Laser I on all; Shard has two | v0.607.0, v0.612.7, catalog |
| Energy reflection | not modelled | percentage of energy damage that hits, before the target's defences | v0.722.1 |
| Plasma vs exposed hull | none | +50% | v0.587.0 |
| Magazines, weapon damage, reach | | rebalanced | catalog |
| Hulls in catalog | 335 | 392 (v0.801.1, 2026-12-17) | catalog |

Hit chance by distance (90/80/65/50/35/22/12%) is unchanged.

### What the September simulator got wrong or left out

These were already in the game in September. They are our corrections, not
balance changes, and the page must not credit them to the developers:

- Shield and armor bypass, typed hardeners, and weapons' own energy bonus
  (logs: Solar Lance 65 becomes 81).
- Explosive damage's 1.5x multiplier (in the docs since August).
- Module hull bonuses and hull repair per tick. The stock Opus Magna has +100
  hull and repairs 10 per tick.

## Design

### 1. Dated rules and catalogs

- `data/combat-sim/rules/<date>.json` holds every combat number now split
  between `calibration.json` and constants in `pkg/combatsim/engine.go`:
  damage-type tables, hit table, hit-roll mode, flat-stacking mode, caps,
  empire bonuses, and an on/off switch for each optional mechanic. It also
  holds the game version, and a `changes` list: plain-language text, source
  (patch version or battle id), and status (`measured`, `documented` or
  `assumed`) for each change from the previous set.
- `data/combat-sim/catalogs/<date>/` holds the matching ships and items,
  committed, because `data/snapshots/` is gitignored.
- September's two files are the current ones, moved without changing values.
  Existing tests pin to them. `cmd/combat-sim` defaults to the newest set.

### 2. Simulator additions (each switched by the rules file)

- Roll each gun separately, and resolve damage per gun.
- Because guns resolve separately, rate the hulls with mixed weapon types
  (35 in the 2026-12-17 catalog) that the September page left out.
- Strongest-only flat reduction; typed hardeners matched to damage type.
- Shield bypass, armor bypass, bonus vs shields, bonus vs exposed hull,
  ignores-resistance.
- Energy reflection back onto the attacker. In the swarm engine it must land
  on swarm ships and be able to kill them.
- Weapon energy bonus, explosive 1.5x, module hull bonus or penalty, hull
  repair per tick, phase dodge, accuracy modules, and Storm Barrier's EM
  return damage (handled like reflection).
- Weapon-skill and crit caps as optional rules-file values. The docs say caps
  exist but not what they are; the highest seen in our logs are +33% damage
  and 20% crit. The page uses no pilot above those.
- Multi-round bursts use that many rounds from the magazine per shot.
- Speed difference affecting hit chance. The docs say up to +/-30% at +/-5
  speed; our September duels measured an uneven effect. Fit it from December
  logs. If no formula fits, leave it off and say so on the page.

Not modelled, and listed on the page: splash, lifesteal, EM slowdown, burn,
rage, chain lightning, tracking penalty, shield drain, random damage variance. A hull whose stock weapons or modules
rely on one gets a marker in the table. A hull whose stock fit names an item
missing from the catalog (`siege_howitzer` today) is unrated, with the reason.

### 3. Assumptions for the new run

- Every ship, attacker or defender, is flown by a pilot from the hull's own
  empire and gets that empire's bonus (owner's decision). An Opus Magna gets
  the Solarian bonus. The game ties the bonus to the pilot, not the hull, so
  the page states this as an assumption. Hulls with no empire get none.
- Attackers: stock fit, zero skills.
- Defenders: stock fit, zero skills. The High-End and Multi-Opus ships follow
  the same empire rule.
- Everything else as in September: fire stance, closing from distance 6 to 0,
  one target per tick, default ammo, unlimited reloads, 300 battles per probe.
  The page notes that computer-controlled swarms hold at distance 3 and do
  worse than these numbers, which assume pilots who close in.

### 4. Saved runs

`data/combat-sim/runs/<date>.json` holds one run: rules id, catalog id, game
version, the matrix, and the High-End and Multi-Opus results. September's file
is built from `last_stand_matrix.json` plus those two callouts' numbers, which
today exist only in the page's HTML. Saved runs are never overwritten.

Two in-between matrices split each change from September into three parts:

1. September as published
2. corrected simulator, September rules and ships -> "our fixes"
3. corrected simulator, September rules, today's ships -> "ships"
4. corrected simulator, today's rules and ships -> "rules"

Later refreshes use the previous run as step 1 as well, so they can show what
moved since last time. A hull with no value at a step shows "n/a" there.

### 5. The page

Kept: opening, Opus Magna feature, Multi-Opus, low end, mirror match, matrix
with filters and drawer, assumptions, analysis notes.

Changed:
- **High-End** becomes three rows on the Opus Magna hull:
  1. the September Combat Drone fit as it was (Weapons 20, Gunnery 5), whose
     reduction is now 35% instead of 75%;
  2. a fit built for today's rules around energy hardeners, same skills;
  3. that fit with Shields 20 and Armor 20 added.
  Tactics is not modelled, and the page says so.
- **Damage types** shows all six types from the rules file, states that every
  starter now fires energy, and explains that the starters now differ by gun
  count, hull, shield and empire bonus.
- Every number in the text, and every claim of order ("falls fastest to"),
  is computed from the run.

New final section, "How things have changed":

```
How things have changed            Sep 2026 -> Dec 2026
What moved: short list from the rules file's changes, with patch versions
Opus Magna:  Shard 32 -> ?   of which rules ?, ships ?, our fixes ?
Biggest movers: 5 hulls that got tougher, 5 that got easier

[search]   Ship        Shard    Prospect  Cobble   Theoria  Threshold
           Opus Magna  32 -> ?  41 -> ?   56 -> ?  41 -> ?  80 -> ?
           (new hull)  new -> ? ...
```

September is always the baseline. With three or more runs, a picker chooses
which run to compare it with.

### 6. Refresh process

`docs/LAST_STAND_REFRESH.md`, with a helper command for each step:

1. Take a new catalog snapshot and copy it in under its date.
2. List combat-related changelog entries since the last rules file's version.
3. Diff the catalogs: new and removed hulls, weapon and starter changes, and
   any weapon or module effect the simulator does not know.
4. Copy the last rules file to the new date, edit it, and fill in `changes`.
5. Replay recent battle logs against the new rules and read the report.
6. Run the one build command, then review the page.

It also covers when to refresh early (a patch that touches damage, hit rolls,
stacking or starters), what to do when a new effect shows up, how to get
battle logs, and how the numbers are sanity-checked. This first refresh is
done by following it, so gaps get fixed while they are fresh.

## Acceptance

1. September rules + September catalog reproduce the committed September
   matrix exactly, apart from the timestamp.
2. Existing golden tests pass against the September rules.
3. For battles on v0.770.0 or later, predicted shield and hull damage is
   within 1 point of the log on at least 95% of the volleys the model claims
   to cover. Older logs may validate only rules that have not changed since.
   The report lists, per mechanic, how many volleys tested it. A mechanic with
   none is marked `documented`, not `measured`, on the page. If the 95% is
   missed, stop and report instead of publishing.
   Hit rates by distance, shield regeneration and hull repair are compared
   with the same logs and reported, with any clear mismatch explained first.
4. The fast swarm engine and the per-ship engine agree under the new rules,
   as the existing tests require under the old ones.
5. The build fails if a stock hull has an effect that is neither modelled nor
   listed as not modelled.
6. `go build ./...`, `go test ./...` and `golangci-lint` are clean, and the
   page is checked in a browser in light and dark.

## Left to the builder

File formats and field names, package layout, language of the helper commands,
how reflection is kept fast for large swarms, exact modules in the new High-End
fit (it must be legal for the hull's slots, CPU and power), and page styling
within the existing look.

## Data for this run

- Catalog: `~/spacemolt/spacemolt/data/game-api/20261217`, v0.801.1, scraped
  by the owner. Its ship and weapon stats match the 2026-12-13 scrape.
- Battle logs under current rules: `b60c0cd2`, `65cfc829`, and five arena
  drills exported 2026-12-17 to `data/battles/arena/`. The owner allows
  battle_bot1 and battle_bot2 to log in and fetch more. Raw logs used by tests
  get committed.

| Arena log | Fight | Covers |
|---|---|---|
| `4af13bdd` | Axiomata vs 30 Shards | the page's own experiment, reflection |
| `f48be554` | Axiomata vs 3 Dialectic | kinetic, railgun armor bypass |
| `9d805a6b` | Axiomata vs 3 Membrane | void |
| `4748f672` | Axiomata vs 3 Hells Bells | missiles and torpedoes |
| `27c37d70` | Precept vs 3 Palinode + Annihilation | ion and EM |

Already read from `4af13bdd`:

- The defender's guns hit one target per tick in all 48 firing ticks, and at
  most one Shard died per tick.
- A 10-damage pulse laser hit costs the shield 4, exactly the new rules: 8%
  shield resist, 10% flat reduction, 60% energy, truncating at each step.
- Reflection returns floor(20%) of the energy part only, for every hit, logged
  as a weaponless `em` attack at distance 0. These must not be counted as gun
  fire when reading logs.
- The Shards stayed at the outer ring, distance 3, hitting about 28% of the
  time, instead of closing to point-blank.

The simulator must also reproduce this fight as a whole (same fits, skills
read from the log, distance held at 3): the Axiomata wins, with total shield
loss and length inside the simulated spread. It is one sample, so this is a
sanity check, not a fit target.

## Calls made by Claude, open to correction

The High-End skill levels; rating mixed-weapon hulls; September as the permanent baseline;
separating "our fixes" from game changes; the 95% bar.
