# Refreshing the Last Stand page

[Last Stand: Swarm vs Dreadnought](../kb/did_you_know/last_stand.html) says how
many starter ships it takes to beat every hull in the game. Ships, weapons and
combat rules change, so redo it every 2-3 months.

Redo it sooner if a patch touches any of these: damage or resistance math, hit
rolls, module stacking, empire bonuses, or the five starter ships (Shard,
Prospect, Cobble, Theoria, Threshold).

Run every command from the repo root.

## What is stored where

| Path | What it is |
|---|---|
| `data/combat-sim/rules/<date>.json` | every combat number on that date, with a source for each |
| `data/combat-sim/catalogs/<date>/` | ships and items on that date |
| `data/combat-sim/runs/<date>.json` | the results. Never edit or regenerate an old one; it is the record the page compares against |
| `data/combat-sim/fits/` | the High-End Opus Magna fits |
| `pkg/combatsim/` | the simulator |
| `cmd/generate-last-stand/` | runs the simulator and renders the page |
| `cmd/last-stand-refresh/` | helpers for steps 2, 3 and 5 |

A refresh is mostly a new catalog, a new rules file and one command. Code only
changes when the game gains a mechanic the simulator has never seen.

## The steps

Pick the date of the refresh and note the previous one:

```bash
OLD=2026-12-17
NEW=2027-03-01
```

### 1. Take a catalog snapshot

The game client scrapes the game data into
`~/spacemolt/spacemolt/data/game-api/latest`. Copy two files from it:

```bash
mkdir -p data/combat-sim/catalogs/$NEW
cp ~/spacemolt/spacemolt/data/game-api/latest/catalog_{ships,items}.json data/combat-sim/catalogs/$NEW/
```

Check that its `version` field is the current game version.

### 2. Read what changed in the patch notes

`-since` is the `game_version` in the last rules file:

```bash
go run ./cmd/last-stand-refresh changelog -since 0.801.1
```

It prints the notes that mention combat, oldest first. Add `-all` to see every
note. It reads the website's HTML, so a site redesign will break it; the error
says which pattern to fix.

Patch notes do not mention everything. The server docs
(`~/spacemolt/spacemolt/server_docs/skill.md`, "Defense stacking and battle
logs" and the sections around it) describe the rules as they stand.

### 3. Compare the ships and modules

```bash
go run ./cmd/last-stand-refresh catalog-diff -from data/combat-sim/catalogs/$OLD -to data/combat-sim/catalogs/$NEW
```

Look at the starter ships first: one change there moves a whole column. The
last line says whether the simulator understands every module on every stock
ship. If it names an unknown effect, see [A new mechanic](#a-new-mechanic).

### 4. Write the new rules file

```bash
cp data/combat-sim/rules/$OLD.json data/combat-sim/rules/$NEW.json
```

Then edit the copy:

- Set `id`, `game_version` and `catalog_id`.
- Change every number that moved. Give each one a `source` and a `status`:
  `measured` (seen in battle logs), `documented` (patch notes, server docs or
  catalog) or `assumed`.
- Replace `changes` with what the game changed since the last refresh, in
  plain words. The page prints these.
- Replace `corrections` with anything *we* had wrong last time, or leave it
  empty. The page prints these separately, so readers can tell our mistakes
  from the game's changes.

**If you corrected a mistake of ours, make the same correction in every older
rules file it was already true for.** The page measures "our corrections" by
rerunning the older rules, so a fix made only in the new file is blamed on the
game. This is safe: saved runs never change, only the in-between step does. Leave
the older files alone for anything the *game* changed.

### 5. Check the rules against real battles

Get logs of battles fought **after** the last combat change, then:

```bash
go run ./cmd/last-stand-refresh check-logs data/battles/arena/ID1.raw.json data/battles/arena/ID2.raw.json
```

Name only logs from after the last combat change; a `*` would include old ones.

It replays every volley, predicts the damage, and compares that with what the
server recorded. **At least 95% of volleys must be within 1 point.** If not,
the command fails: do not publish. The misses it prints usually show a pattern
(one damage type, one module) that points at the wrong rule.

The damage comparison takes the hits and the resist percentages from the log, so
the report also checks hit chance, resist stacking, the EM penalty and shield
recharge on their own. Those must reach 95% too. Hit chances are exact in the
logs, so anything under 100% there is worth a look. The player's Tactics and
accuracy skills are not logged and are worked out from the shots.

The report names what these logs did not test, and what it can never test. Mark
those rules `documented`, not `measured`.

Judge the whole set, not one log: a small log can dip below 95% by itself.

Logs from before a rule change fail, as they should. Keep them for reference
but leave them out of the check.

**Getting logs**

- The nightly public feed lists every battle:
  `https://assets.spacemolt.com/public/v1/battles/YYYY-MM.ndjson.gz`. It has the
  battle id, who fought and when, but not the shots.
- Arena drills are the best source: known ships, long fights, many gun types.
  Look for ones with kinetic, void, explosive and EM weapons, since energy is
  easy to come by.
- Export the full log with the client's exporter. It logs an agent in, which
  ends that agent's running session, so check that nothing is using it:

  ```bash
  cd ~/spacemolt/spacemolt
  bin/battle-export --agent battle_bot1 --out-dir ~/spacemolt/kb/data/battles/arena --battle ID1,ID2
  ```

  Put several ids in one call, or wait 35 seconds between calls.
- Add the new logs to `currentLogs` in `pkg/combatsim/replay_test.go`, point that
  test at the new rules file, and drop logs that predate the new rules.

### 6. Run it

```bash
go build -o bin/generate-last-stand ./cmd/generate-last-stand
bin/generate-last-stand
```

This uses the newest rules file, simulates every hull, saves
`data/combat-sim/runs/$NEW.json` and rewrites the page. It also reruns two
in-between cases (our corrections only, then the new ships) to show how much of
each change came from what.

- `-replace` redoes the run for the newest rules file. Older runs are never touched.
- `-render-only` rebuilds the page from saved runs, for wording or layout changes.
- For a quick trial that leaves the real files alone:

  ```bash
  mkdir -p /tmp/ls && cp data/combat-sim/runs/*.json /tmp/ls/
  bin/generate-last-stand -runs /tmp/ls -page /tmp/ls/page.html -limit 20 -battles 50 -replace
  ```

### 7. Check the page

Open `kb/did_you_know/last_stand.html` and look at:

- **Biggest movers.** Explain each one from the "step by step" breakdown (click
  a ship in the last table). A jump nobody can explain is a bug until proven
  otherwise.
- **New ∞ entries.** The simulator gives every hit at least 1 damage (inferred from
  one logged hit), so ∞ should only
  happen to hulls that repair faster than any swarm can hurt them.
- **Analysis notes.** Most numbers in the text are computed, but a few
  sentences are written by hand in `cmd/generate-last-stand/page.tmpl.html`:
  the 1.4 times figure, the NPC swarm note, and the 96% match rate with its battle,
  volley and hit-chance counts (from step 5). Also check
  the High-End fit notes in `opus.go`.
- The assumptions box, in light and dark, on a wide and a narrow window.

Then:

```bash
go build ./... && go test ./... && golangci-lint run ./...
LAST_STAND_FULL=1 go test ./cmd/generate-last-stand -run Reproduces
```

The last command proves the September 2026 simulator still gives the September
numbers, so the comparison stays honest.

## A new mechanic

If a module or hull has an effect the simulator does not know, the run stops
and names it. Choose one:

1. **It does not affect a battle** (cargo, mining, scanning): add it to the
   ignored list in `pkg/combatsim/combatant.go`.
2. **It does, but it is rare or too complex:** add the effect name and a short key
   to `unmodelledEffects` in `pkg/combatsim/combatant.go`, then describe that key
   under `not_modelled` in **every** rules file. Ships that use it get a † on the page.
3. **It matters:** model it.
   - Add a name to the mechanics list in `pkg/combatsim/rules.go`, and an entry
     to `mechanics` in **every** rules file. Use `"on": false` in files from
     before it existed, so old results do not change.
   - Read the number from the catalog in `combatant.go` and use it in `gun.go`
     (one shot) or `guns_battle.go` (the fight).
   - Write a test with a hand-worked example, from a real log if there is one.
   - Run `check-logs` again.

## The High-End fits

The three fits are real or legal builds, but not proven to be the best. If a
patch changes what is worth fitting, add a new file to
`data/combat-sim/fits/` and to `highEndCases` in
`cmd/generate-last-stand/opus.go`. Keep the old ones, since the comparison uses
them. `TestEnergyWallFitsAreLegal` checks slots, CPU and power.

## Known gaps

- Retaliation damage (Nebula Storm Barrier) was first seen in battle cd62dec9
  (December 2026): eight barriers sent 120 EM damage back once per volley that
  hit, whatever the volley's damage type. `TestReplayShockLog` holds the
  simulator to those 199 hits. If the `shock` rule ever goes back to
  `documented`, the page marks the hulls that carry it with ‡ again.
- **Splash damage is not simulated.** Battle be447408 shows a Null Cannon
  (`aoe_radius_2`) volley also hitting every other enemy for roughly two-thirds
  of what landed on its target, but three volleys are too few to fit a rule.
- Pilot skill is zero except on the High-End ships. `tactics` works in a fit file,
  but no published fit uses it.
- Mobile stations are not rated, and drones are not simulated.
- Nobody brakes, evades or flees, and everybody closes to point-blank.
- Computer-controlled swarms hold at distance 3 and do much worse.
- Caps on weapon skill and crit exist in the game, but their values are unknown.
