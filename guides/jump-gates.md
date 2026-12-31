---
title: Jump Gates
summary: What a jump gate is, how the recipes are earned, what the parts take, where the rare inputs come from, and how a gate site is founded. Much is still unmeasured.
intro: |
  A **jump gate** is a fold in space held open between two systems: a **Lane Anchor** at each
  end holds the fold, a lot of **Fold Lattice** gives it something to stand on, and **Gate
  Regulators** keep it from drifting. Players build them. The first gate in the galaxy was
  built by another player (*player-reported*), and more are under construction now.

  ### What a whole gate takes

  A gate is two ends, and each end needs the same things, so the pair is double one end.
  These totals are worked out from the phase figures in *Found the site* and the recipes in
  *The parts*; each figure's basis is given there.

  **Credits**

  | | Per end | Pair |
  |---|---|---|
  | Site founding fee | 2,500,000 | 5,000,000 |
  | Phase 1 labor (100 cycles at 37,000) | 3,700,000 | 7,400,000 |
  | Phase 2 labor (150 cycles at 6,000) | 900,000 | 1,800,000 |
  | Phase 3 labor (150 cycles at 25,000) | 3,750,000 | 7,500,000 |
  | Phase 4 labor (200 cycles at 18,000) | 3,600,000 | 7,200,000 |
  | **Total** | **14,450,000** | **28,900,000** |

  Labor is paid from the faction treasury every cycle. One end builds in 600 cycles, about
  seven days if materials never run short. An open gate then costs upkeep at both ends (see
  *Running a gate*).

  **Materials deposited at the sites**

  | Phase | Item | Per end | Pair |
  |---|---|---|---|
  | 1 Base platform | [[hull_plating]] | 500 | 1,000 |
  | | [[reinforced_bulkhead]] | 300 | 600 |
  | | [[structural_frame]] | 300 | 600 |
  | 2 Infrastructure | [[circuit_board]] | 300 | 600 |
  | | [[control_node]] | 60 | 120 |
  | | [[coolant_loop]] | 150 | 300 |
  | | [[station_reactor]] | 2 | 4 |
  | 3 Gate frame | [[docking_ring]] | 90 | 180 |
  | | [[reinforced_frame]] | 220 | 440 |
  | | Fold Lattice | 20 | 40 |
  | 4 Fold array | Fold Lattice | 20 | 40 |
  | | Gate Regulator | 10 | 20 |
  | | Lane Anchor | 1 | 2 |
  | | [[quantum_control_core]] | 60 | 120 |
  | | [[quantum_entangler]] | 1 | 2 |

  **What the three gate parts break down to**

  | Part | Pair needs | Recipe for one | Inputs for the pair |
  |---|---|---|---|
  | Fold Lattice | 80 | 10 seam glass · 2 echo cell · 10 phase matrix | 800 [[seam_glass]] · 160 echo cells · 800 [[phase_matrix]] |
  | Gate Regulator | 20 | 4 echo cell · 10 solarian composite · 5 prismatic lens | 80 echo cells · 200 [[solarian_composite]] · 100 [[prismatic_lens]] |
  | Lane Anchor | 2 | 50 seam glass · 1 fold knot · 10 mirror facet · 40 darksteel plating | 100 [[seam_glass]] · 2 [[fold_knot]] · 20 mirror facets · 80 [[darksteel_plating]] |

  So the scarce inputs for one gate are **900 seam glass, 240 echo cells, 20 mirror facets
  and 2 fold knots**.

  The recipes are not in the public catalog yet. The numbers below come from our own recipe
  capture after finishing the chain that grants them. As elsewhere in the KB, our own
  observations are labelled *measured*, other players' reports *player-reported*, and the
  official docs *doc-quoted*. This guide is young: everything we have not measured is listed
  as such at the bottom, and the guide grows as we learn.

  > ⚠ **Monoliths.** The rare inputs come from Frontier **Repeaters**. The largest kind, the
  > **Repeater Monolith**, cannot be beaten today: every kill spawns two more, and a fight
  > with them cannot be fled. One pilot fought Monoliths for eight hours, destroyed 354 of
  > them, and was lost (*player-reported*). Stay out of any system where you have seen one.

  > ⚠ **A gate costs money for as long as it stands.** Building it pays labor from your
  > faction treasury every facility cycle, and an open gate needs upkeep at both ends. Budget
  > for it the way you would for a station (see the [station guide](player-stations.html)).
  >
  > **Upkeep per gate end, per day** (*player-reported* rates, about 86 cycles a day): 432 fuel
  > cells, 43 circuit boards, 17 coolant loops, 9 Fold Shims and about 52,000 cr of labor,
  > plus one quantum entangler every 200 cycles (a little over two days). A **30-day reserve
  > for one end** is about 12,960 fuel cells, 1,296 circuit boards, 518 coolant loops, 259
  > Fold Shims and 13 entanglers; double it for the gate. If either end runs short of any one
  > item, even by a single fuel cell, the whole gate goes offline (*measured*).
  >
  > ⚠ **Fold Shims are seam glass.** Each shim takes 2 annealed seam glass, and each of those
  > is 5 seam glass through an annealing kiln: **10 seam glass per shim**, about 86 a day per
  > end, or roughly **2,590 seam glass per end for 30 days** (5,180 for the gate). That is far
  > more seam glass than the gate parts themselves take, and it never stops. See *Running a
  > gate*.
steps:
  - title: Earn the recipes
    facts:
      - {label: Given by, value: "Sinter, Starfall Salvage Station", basis: "measured"}
      - {label: Chain ends, value: "Taking the Machine Apart → Bench Test → The Method", basis: "measured"}
      - {label: Unlocks, value: "Lane Anchor, Lane Anchor Prototype, Fold Lattice, Gate Regulator, Fold Shim", basis: "measured 2026-11-21 (recipe capture); time per run is skill-adjusted"}
    notes: |
      The recipes are granted when you complete **The Method**, the last mission of Sinter's
      chain. Its completion text sums the build up: "A Lane Anchor at each end, holding the
      fold. Fold Lattice, a lot of it, to give the fold something to stand on. Gate Regulators
      to keep it from drifting. The fold wears through its shims, and the shims are seam glass,
      so whoever builds a gate had better plan to keep feeding it. Every empire's materials and
      a lot of the frontier's."

      Earlier in the chain, *Taking the Machine Apart* is where the first [[fold_knot]] turns
      up; the fold knot is the hinge every Lane Anchor is built around.
  - title: The parts
    facts:
      - {label: Lane Anchor, value: "50 seam glass · 1 fold knot · 10 mirror facet · 40 darksteel plating · 8.62 ticks", basis: "measured 2026-11-21 (recipe capture); time per run is skill-adjusted"}
      - {label: Lane Anchor Prototype, value: "10 seam glass · 1 fold knot · 2 mirror facet · 10 darksteel plating · 1.72 ticks", basis: "measured 2026-11-21 (recipe capture); time per run is skill-adjusted"}
      - {label: Fold Lattice, value: "10 seam glass · 2 echo cell · 10 phase matrix · 2.59 ticks", basis: "measured 2026-11-21 (recipe capture); time per run is skill-adjusted"}
      - {label: Gate Regulator, value: "4 echo cell · 10 solarian composite · 5 prismatic lens · 3.45 ticks", basis: "measured 2026-11-21 (recipe capture); time per run is skill-adjusted"}
      - {label: Fold Shim, value: "2 annealed seam glass · 2 circuit board · 2.59 ticks", basis: "measured 2026-11-21 (recipe capture); time per run is skill-adjusted"}
    notes: |
      All five are hand-crafted in a station workshop. Hand crafting charges no labor fee. The
      times above are ticks per run for the crafter who captured them, already sped up by their
      skills; yours will differ.

      - **Lane Anchor:** one at each end of the gate, so two per gate. Each takes a whole
        [[fold_knot]], which is the scarcest input in the whole build. Per the recipe note,
        dismantling a gate returns each fully built end's Lane Anchor.
      - **Lane Anchor Prototype:** a test build with a fifth of the [[seam_glass]] and mirror
        facets and a quarter of the [[darksteel_plating]]. It still needs a full fold knot.
      - **Fold Lattice:** "a lot of it": 40 per end, 80 per gate (see *Found the site*). Each
        one uses [[seam_glass]], echo cells and [[phase_matrix]].
      - **Gate Regulator:** keeps the fold from drifting. 10 per end, 20 per gate. Uses echo
        cells, [[solarian_composite]] and [[prismatic_lens]].

      Put together, the gate parts for a whole gate (2 Lane Anchors, 80 Fold Lattice, 20 Gate
      Regulators) come to about **900 seam glass, 240 echo cells, 20 mirror facets and 2 fold
      knots**, plus 80 darksteel plating, 800 phase matrix, 200 solarian composite and 100
      prismatic lens (computed from the recipes above and the phase lists).
      - **Fold Shim:** the wear part. The fold wears through its shims, so a standing gate needs
        a steady supply of [[annealed_seam_glass]] and [[circuit_board]].

      > ⚠ **Seam glass for shims.** [[annealed_seam_glass]] is not hand-made: a Seam Glass
      > Annealing Kiln turns 5 [[seam_glass]] into 1 (public recipe catalog). So one Fold Shim is 10 seam
      > glass and 2 circuit boards, and no echo cells. At the *player-reported* wear of 0.1
      > shim per cycle, one gate end uses about 86 seam glass a day: 2,590 for a 30-day reserve
      > of 259 shims, 5,180 for both ends. Building the whole gate took about 900.

      The common inputs ([[darksteel_plating]], [[phase_matrix]], [[solarian_composite]],
      [[prismatic_lens]], [[circuit_board]]) are ordinary refined goods. The hard ones are
      [[seam_glass]], echo cells, mirror facets and above all the [[fold_knot]]: see the next
      step.
  - title: The rare inputs
    facts:
      - {label: Repeater Sliver, value: "100 hull / 150 shield · drops 1 mirror facet (plus seam glass or trade crystal, by site)", basis: "measured (wreck reads)"}
      - {label: Repeater Pane, value: "400 / 600 · drops 1 echo cell + 2 mirror facets", basis: "measured (wreck reads)"}
      - {label: Repeater Spire, value: "1,600 / 2,400 · drops 2 echo cells + 4 mirror facets, sometimes a fold knot", basis: "measured (wreck reads); too few kills to give a rate"}
      - {label: Seam glass, value: "about 17,700 across 10 systems", basis: "player-reported"}
    notes: |
      **Repeaters** are Frontier hostiles, crystalline machines found in small groups out past
      charted space. Echo cells, mirror facets and fold knots all come from their wrecks: loot
      the wreck after each kill. The [[fold_knot]] is an uncommon **spire** drop (too few kills
      yet to give a rate), so a gate's two anchors mean a lot of spires.

      Repeaters **reflect damage**. Every hit on a pane sends back a flat amount (about 15)
      as EM damage; a spire sends back a share of the *energy* damage it takes. Kinetic weapons
      are the better choice against spires, and the reflected damage counts against your ship
      even though the repeater never "fires".

      **[[seam_glass]]** is mined, not crafted. It sits in **nebula shells guarded by
      repeaters**: in the deposits we know, every shell of any size had a group sitting on
      it. Deposit sizes vary widely. We are not publishing where they are; look for nebulae with repeaters on them in frontier systems.

      **Working a guarded shell.** Repeaters respawn, so clearing a shell once is not enough.
      The approach that fits is a **heavily tanked miner** that can sit on the shell and take the
      reflected and direct damage, plus an **escort** that kills each repeater as it respawns.
      Each round of kills also pays out echo cells and mirror facets, so the mining trip and the
      repeater hunt are the same trip. Frontier systems are mostly off the lanes, so both ships
      usually need a pathfinder drive.
  - title: Monoliths
    facts:
      - {label: Repeater Monolith, value: "6,400 hull / 9,600 shield", basis: "measured (sighting)"}
      - {label: On a kill, value: "spawns two more", basis: "player-reported"}
      - {label: Escape, value: "none: the fight cannot be fled", basis: "player-reported"}
    notes: |
      Monoliths are not a harder spire: today they are **undefeatable**. Every kill spawns two
      more, so the fight only grows, and a ship in that fight cannot flee it. One player fought
      Monoliths continuously for eight hours, destroyed 354, and was lost (*player-reported*).

      Treat any system where a Monolith has been seen as closed, even if it holds seam glass.
      Only slivers, panes and spires simply respawn; only Monoliths multiply.
  - title: Found the site
    facts:
      - {label: Command, value: "build_gate_site {\"name\": \"…\", \"far_system\": \"<system id>\"}", basis: "measured"}
      - {label: Founding fee, value: "2,500,000 cr", credits: 2500000, basis: "measured"}
      - {label: Public access, value: "off at founding", basis: "measured"}
      - {label: Site defenses, value: "an outpost: 12,000 hull · 0 shield · no weapons, at founding", basis: "measured (get_base)"}
      - {label: Phases, value: "4 per site", basis: "measured (station info)"}
      - {label: "Phase 1: Base platform", value: "500 hull plating · 300 reinforced bulkhead · 300 structural frame · 100 cycles · 37,000 cr labor per cycle (3.7M for the phase)", basis: "measured (station info)"}
      - {label: "Phase 2: Infrastructure", value: "300 circuit board · 60 control node · 150 coolant loop · 2 station reactor · 150 cycles · 6,000 cr labor per cycle (0.9M)", basis: "measured (station info at our own site)"}
      - {label: "Phase 3: Gate frame", value: "90 docking ring · 20 Fold Lattice · 220 reinforced frame · 150 cycles · 25,000 cr labor per cycle (3.75M)", basis: "measured (station info at our own site)"}
      - {label: "Phase 4: Fold array", value: "20 Fold Lattice · 10 Gate Regulator · 1 Lane Anchor · 60 quantum control core · 1 quantum entangler · 200 cycles · 18,000 cr labor per cycle (3.6M)", basis: "measured (station info at our own site)"}
      - {label: Labor per end, value: "about 11.95M cr over 600 cycles (about 7 days); a whole gate about 23.9M", basis: "computed from the measured phase figures"}
      - {label: One end built, value: "our first end finished all 4 phases on 2026-12-24, 11 days after founding (including a pause while wrecked); its gate block then read built true, online false, partner_built false, power on", basis: "measured 2026-12-24 (station info)"}
      - {label: One pair at a time, value: "a faction can build only one gate pair at once", basis: "player-reported (build_failed error)"}
      - {label: Under attack, value: "a fresh site in a lawless system was attacked by NPC pirates 1 h 48 min after founding and reported destroyed (base_destroyed); station info afterward still showed the site at phase 1 with its gate block intact", basis: "measured 2026-11-28"}
      - {label: After the attack, value: "outpost wrecked: hull 2,280 of 12,000; repair target 6,000 hull; the Faction Lockbox needs 60 steel plate + 15 circuit board in faction storage at the site; hull 6,000 and repairs done about 9 h 15 min after the first reading, back online (station_repaired push) on the next station repair cycle, under two minutes later", basis: "measured 2026-11-28 (get_base)"}
      - {label: Wrecked again, value: "our second site was wrecked on 2026-12-13 with phase 1 at 41 of 100 cycles; phase progress stopped while it was wrecked; the hull regenerated to the full 12,000 (4,560 to 12,000 in about 26 h 40 min) but the site still read wrecked: true because the Faction Lockbox repair (60 steel plate + 15 circuit board) was unsupplied", basis: "measured 2026-12-14 (get_base, station info); the pause is operator-observed"}
      - {label: Drone guard, value: "40 combat drones (30 from a ship parked at the site, 10 left deployed by two others) beat six NPC pirates (3 four_on_the_floor, 2 flight_risk, 1 close_enough) in 17 ticks; 8 drones lost, no ships lost; the site was never a participant (has_station false)", basis: "measured 2026-12-14 (battle b60c0cd25f8db3355e7d1f063f814ff6)"}
      - {label: Storage while wrecked, value: "faction storage at the wrecked site was still there: 331 hull plating, 114 reinforced bulkhead, 321 structural frame", basis: "measured 2026-12-14"}
      - {label: Materials draw ahead of cycles, value: "at 41 of 100 cycles phase_materials_left listed only 66 reinforced bulkhead: all 500 hull plating and 300 structural frame were already counted, while storage still held more of each", basis: "measured 2026-12-14 (station info)"}
      - {label: Site bonuses, value: "get_base category_modifiers at a gate site: Hydroponic Farming +2% output, labor_pct 10 (sources star, anchor); Ice Melting +2% output, labor_pct 0 (source anchor)", basis: "measured 2026-12-14 (get_base)"}
      - {label: Visibility, value: "listed in get_system as a station POI (base type outpost) for anyone in the system, even with public access off", basis: "measured"}
      - {label: Achievement, value: "The Gatekeeper (industry, 40 points): found one end of a jump gate", basis: "measured"}
    notes: |
      Found one end from the system it will stand in, naming the system the **other** end
      will stand in as `far_system`. The field is `far_system`: `system_id` is rejected with
      `invalid_payload` (*measured*). The site anchors at **its own new point of interest**
      and your ship is docked there.

      From the server's reply (*measured*):

      > Deposit construction materials into faction storage here; each facility cycle builds a
      > share of the current phase and pays labor from your faction treasury. Use 'station' info
      > to see the phase and what it still needs. Found the far end the same way, naming this
      > system as its far_system. The gate opens when both ends are built and both hold upkeep.

      So a gate is two construction sites, one at each end, each fed from its own faction
      storage, each paying labor from the treasury while it builds. `station info` at the site shows
      a `gate` block: the phase number and name, `phases_total` (4), `phase_cycles`,
      `phase_labor_per_cycle` and `phase_materials_left` (*measured*).

      **Guard the site from the moment it exists.** It shows up in `get_system` for everyone
      in the system, it has no shield and no weapons, and in a lawless system nobody else
      will defend it. NPC pirates attacked a site less than two hours after founding and the
      server sent `base_destroyed` (*measured*). Outposts cannot build weapons, defenses or
      production facilities, only faction facilities, so any guard has to be ships or drones. The site itself survived: `station info` afterward
      still showed it at phase 1 with its gate block unchanged. "Destroyed" means
      **wrecked**: `get_base` shows `wrecked: true`, hull down to 2,280 of 12,000, and a
      `repairs` block. The repair brings the hull back to 6,000 and fixes the damaged
      Faction Lockbox, which needs 60 [[steel_plate]] and 15 [[circuit_board]]. Deposit
      them into the founding faction's storage at the site; a fully supplied repair starts
      on the next station repair cycle (server text, *measured*). The hull also climbs back
      on its own while wrecked: 2,280 to 5,520 in eight hours before any repair started,
      about **400 hull an hour** (*measured*). From the bottom of a wreck to the 6,000
      repair target takes roughly ten hours. When the hull reaches 6,000 and every repair is
      done, the site still reads `wrecked: true` until the next station repair cycle; ours
      came back online under two minutes later, and the server sent a `station_repaired`
      push (*measured*). After that the `wrecked` flag and the `repairs` block are gone, and
      the hull keeps climbing toward full at the same pace, 120 a cycle (*measured*). Found the site
      with an escort already in the system, or pick an end where you can keep ships on
      station for the whole build, about a week.

      **A wrecked site stops building.** Our second site was wrecked with phase 1 at 41 of
      100 cycles, and phase progress stopped until the wreck was repaired (*operator-observed*).
      The hull is not what clears it: the hull regenerated all the way to 12,000, yet the site
      still read `wrecked: true` because the Faction Lockbox repair was unsupplied
      (*measured*). The `repairs` block names what is missing (`next_blocked`, then
      `materials` with `quantity_missing`) and says to deposit it into faction storage
      (`supply_method: faction_storage`). Faction storage deposited there survived the wreck
      (*measured*). **Keep spare repair stock in the site's faction storage**, at least
      60 [[steel_plate]] and 15 [[circuit_board]] per Faction Lockbox repair: a fully supplied
      repair starts on its own on the next station repair cycle, so a stocked site comes back
      without anyone flying in. Construction draws from the same storage, so later phases
      that use circuit boards can eat the spares.

      **Drones hold a site.** Outposts cannot build guns, but drones deployed at the site's
      point of interest stay and fight without their ship. On 2026-12-14 six NPC pirates
      (three *four_on_the_floor*, two *flight_risk*, one *close_enough*) attacked our guarded
      site. Forty drones, 30 from a ship parked there and 10 left deployed by two others,
      killed all six in 17 ticks for the loss of 8 drones; the site never entered the battle
      (*measured*, battle `b60c0cd25f8db3355e7d1f063f814ff6`). Drones that only retaliate
      never start a fight, so they cost no pirate standing.

      **Phase 1, Base platform,** takes 500 [[hull_plating]], 300 [[reinforced_bulkhead]] and
      300 [[structural_frame]], runs 100 cycles and pays **37,000 cr of labor per cycle**:
      3.7M cr for the phase, about 3.2M cr a day while it builds, and that is for one end.
      Have the treasury ready before materials go in.

      **Phase 2, Infrastructure,** takes 300 [[circuit_board]], 60 [[control_node]], 150
      [[coolant_loop]] and 2 [[station_reactor]]. **Phase 3, Gate frame,** takes 90
      [[docking_ring]], 20 **Fold Lattice** and 220 [[reinforced_frame]]. **Phase 4** takes the
      gate parts: 20 more **Fold Lattice**, 10 **Gate Regulator**, the end's one **Lane Anchor**,
      60 [[quantum_control_core]] and 1 [[quantum_entangler]] (*measured* on our own build; first
      seen as a player report from `station info` at another builder's site). So each end takes **40 Fold Lattice, 10 Gate
      Regulators and 1 Lane Anchor**; a whole gate twice that.

      Labor for the later phases is lower: **6,000**, **25,000** and **18,000 cr per cycle** for
      phases 2, 3 and 4, which run 150, 150 and 200 cycles (*measured* at our own site). Phase 4
      is called **Fold array**. Phase by phase that
      is 3.7M, 0.9M, 3.75M and 3.6M: **about 11.95M cr of labor per end** over 600 cycles, about
      seven days if materials never run short, and **about 23.9M cr for the whole gate**, before
      materials and the two 2.5M founding fees. The gate block also carries a `toll` (0
      at founding) and a `faction_only` flag.

      **One pair at a time.** While your faction has a gate under construction, founding another
      site fails with `build_failed: your faction is already building a gate (<name>) — finish
      that pair before starting another` (*player-reported*, seen during phases 2 and 3). Pick
      the far system before you pay the 2.5M founding fee: the far end has to be the system you
      named, and no second pair can start until this one is finished.

      **A finished end waits for its partner.** When an end completes phase 4, its `gate` block
      shows `built: true` but `online: false` until the far end is built too (`partner_built`
      tells you which side you are waiting on). The finished end already reports upkeep: ours
      showed `entangler_due_in_cycles: 200` and, with no fuel cells in its storage,
      `upkeep_short: {"fuel_cell": 5}`, one cycle's worth (*measured*). Stock the finished end's
      upkeep before the far end completes so the gate can open the moment both are built.
  - title: Running a gate
    facts:
      - {label: Fuel cells, value: "5 / cycle (432 / day)", basis: "player-reported (one open gate end); a built end with empty storage reported upkeep_short fuel_cell 5 (measured)"}
      - {label: Circuit boards, value: "0.5 / cycle (43.2 / day)", basis: "player-reported (one open gate end)"}
      - {label: Coolant loops, value: "0.2 / cycle (17.3 / day)", basis: "player-reported (one open gate end)"}
      - {label: Fold Shims, value: "0.1 / cycle (8.6 / day)", basis: "player-reported (one open gate end)"}
      - {label: Quantum entanglers, value: "1 per 200 cycles", basis: "player-reported (one open gate end)"}
      - {label: Labor, value: "600 cr / cycle from the treasury (about 51,840 cr / day)", credits: 600, basis: "player-reported (one open gate end)"}
      - {label: Shim coverage, value: "each Fold Shim deposited added 10 cycles to upkeep_cycles_covered (4 shims: 8 → 48 cycles), matching 0.1 shim a cycle", basis: "measured 2026-12-26 (station info)"}
      - {label: First opening, value: "our gate opened once both ends were built and stocked, then closed about 17 minutes later because the far end held no circuit boards or coolant loops", basis: "developer-reported 2026-12-26"}
      - {label: upkeep_short, value: "on a stocked end it names the item that runs out first and its per-cycle need, not a missing item: 395 fuel cells showed fuel_cell 5 with 79 cycles covered (395 / 5), 209 showed 41 cycles (209 / 5). Only 0 cycles covered means a real shortage", basis: "measured 2026-12-27 (station info, v0.833.0)"}
      - {label: closed_reason / partner_upkeep, value: "since v0.833.0 station info and get_base at a gate end say why the gate is closed (e.g. \"To <far system> is wrecked\") and show the far end's upkeep_cycles_covered and upkeep_short", basis: "doc-quoted (v0.833.0 notes); measured 2026-12-27"}
      - {label: Before v0.833.0, value: "upkeep_short could name an item your end had plenty of (fuel_cell with 295 in storage, coolant_loop with 12) while the shortage was at the far end", basis: "measured 2026-12-26/27; cause developer-confirmed"}
      - {label: Upkeep bucket, value: "station set_upkeep_bucket names a Storage Extension that upkeep and turret reloads draw from exclusively; empty means main faction storage", basis: "doc-quoted (station info field)"}
      - {label: Gate controls, value: "station set_toll (price) · set_gate_access (access) · set_gate_power (power: on, off or auto)", basis: "measured 2026-12-26"}
    notes: |
      These rates come from another player's upkeep panel for one end of an open gate, a facility
      cycle being about 100 ticks (86.4 a day). Their panel notes the rates are read from an API
      change, not reported by the game, so treat them as a guide. Upkeep is drawn from the
      faction storage at that end, and the gate opens only while **both** ends hold upkeep, so
      budget for two ends: roughly 864 [[fuel_cell]]s, 86 [[circuit_board]]s, 35
      [[coolant_loop]]s, 17 Fold Shims and about 104,000 cr of labor a day for the pair.

      **Stock both ends, and read `upkeep_short` as the pair.** An end's `station info` shows
      `online`, `upkeep_cycles_covered` and `upkeep_short`. When our gate closed, the end we
      were reading had 295 [[fuel_cell]]s, 164 [[circuit_board]]s and 12 [[coolant_loop]]s, yet
      `upkeep_short` named first fuel cells and then a coolant loop. The real gap was the far
      end, which had fuel cells and shims but no circuit boards, no coolant loops and no
      [[quantum_entangler]] (*developer-confirmed*). Since v0.833.0 you no longer have to guess:
      `closed_reason` says what closed the gate, and `partner_upkeep` shows the far end's
      `upkeep_cycles_covered` and `upkeep_short` from either end. Read `upkeep_short` together with
      `upkeep_cycles_covered`: while cycles are covered it only names the item that runs out
      first, so to lengthen an end's runway bring more of *that* item (each 5 [[fuel_cell]]s is one
      more cycle). At 0 cycles covered it is a real shortage, and the gate closes. And plan how
      stock reaches the far end *before* the gate first opens: once it closes, the gate is no
      longer a way to get there.

      **Shims.** The fold wears through its Fold Shims, so a gate keeps eating
      [[annealed_seam_glass]] and [[circuit_board]] for as long as it stands. Only a pilot who
      has completed *The Method* can assemble Fold Shims (the recipe is locked for everyone
      else), so whoever holds the recipe has to keep crafting about 9 shims a day per end.
      Annealing seam glass (5 [[seam_glass]] → 1 [[annealed_seam_glass]]) is open to any
      crafter.

      **Entanglers.** [[quantum_entangler]]s sit in a gate's storage as upkeep (*player-reported*;
      the mission text agrees). Sometimes one
      goes wrong: the logs call it **incoherent**. [[incoherent_entangler]]s have been found in
      gate storage, including one in an unfinished gate's storage on its inaccessible side
      (*player-reported*). First Step Memorial Station's mission *It Hums* asks for one, and
      its text now explains how they come about.
  - title: Defending and repairing a built end
    facts:
      - {label: Gate defenses, value: "16 gate-only facilities in 4 lines (shields, armor, guns, repair), L1 to L4, one of each line per end, powered by the built end itself", basis: "measured (v0.816 catalog)"}
      - {label: Wrecked built end, value: "a large NPC pirate raid took a built end with armor and gun lines from 48,000 hull to wrecked and destroyed all 23 guard drones", basis: "measured 2026-12-25 (get_base)"}
      - {label: Repair target, value: "half of max hull (20,000 of 40,000; later 24,000 of 48,000)", basis: "measured (get_base)"}
      - {label: "Repair, first wreck", value: "Ring Cladding: 8 reinforced bulkhead", basis: "measured 2026-12-25 (get_base, repair_failed text)"}
      - {label: "Repair, second wreck", value: "Ring Cladding: 450 steel plate · 210 copper piping · 54 control node · 120 armor plate · 8 reinforced bulkhead; Ring Picket Battery: 130 copper piping; Faction Lockbox repaired as well; hull 20,000 required", basis: "measured 2026-12-27 (get_base repairs block, quantity_required)"}
      - {label: Repair time, value: "a supplied facility repair showed 99 ticks left; the picket battery and lockbox repaired while the cladding still waited", basis: "measured 2026-12-27 (get_base)"}
      - {label: Shared stock, value: "every fully supplied repair starts on the next station repair cycle; priority decides which repairs use shared stock first", basis: "measured (get_base remediation text)"}
      - {label: Ring Cladding upkeep, value: "1 armor plate per maintenance cycle; it also repairs 250 hull per plate", basis: "measured (catalog)"}
      - {label: Hull recovery, value: "after facility repairs finish, the wrecked end regains about 500 hull per cycle (≈1,800 / hour): a slow base regen of about 100, Ring Cladding self_repair_rate 150, and 250 from the 1 armor plate it burns each cycle", basis: "measured 2026-12-27 (get_base hull 16,490 → 19,010 in 83 min; armor 200 → 195 in 93 min); base share derived, gates heal slowly with no cladding (operator-observed)"}
      - {label: Recovery without armor, value: "about 250 hull per cycle (base regen + self-repair), roughly 2× slower", basis: "derived"}
      - {label: Second raid, value: "12 NPC pirates: a boss (1,110 hull / 450 shield), 6 raider elites (up to 480 / 200), 2 raid fleets (760 / 80), 2 haulers and a salvager", basis: "measured 2026-12-27 (battle read)"}
      - {label: Bombardment support, value: "facility faction_fire target=poi:<id> (or ship:<id>, mine:<type>) fires one Bombardment Battery at another POI in the same system", basis: "measured 2026-12-25"}
    notes: |
      **A wrecked end needs materials, not just time.** `get_base` at the end shows
      `WRECKED hull 0 / <target> to repair` and one `Repair` line per damaged facility, each
      naming what it is still waiting for. Deposit those into faction storage at that end; each
      facility repair starts on its own once supplied (*measured*). A repair can need a part
      that cannot be crafted at a gate end: crafting happens only in a station, and
      [[reinforced_bulkhead]] needs a Bulkhead Framing Station. So **keep a full spare repair
      set in each end's faction storage**: for one wreck of an end with the L1 armor and gun
      lines that is 8 [[reinforced_bulkhead]], 340 [[copper_piping]], 450 [[steel_plate]],
      54 [[control_node]] and 120 [[armor_plate]]. The `repairs` block's `quantity_required`
      per facility is the number to stock; `quantity_missing` only tells you the gap today. Keep the spares away from upkeep items you also stock
      there, because construction and repairs draw from the same storage.

      **Hull comes back on its own, faster with armor.** Once every facility repair is done,
      `repairs.remediation` says hull crews continue automatically and no materials are needed,
      but the end stays wrecked (and the gate closed) until hull reaches `hull_required`. The
      end heals slowly on its own (about 100 hull a cycle); the Ring Cladding adds 150 of
      self-repair plus 250 for each [[armor_plate]] it burns, one a cycle, so about 500 a cycle
      while armor lasts (*measured*). From 0 to a 24,000 target that is about 48 cycles
      (13–14 hours) and 48 plates; with no armor in storage it is about 96 cycles. Keep armor at
      each end beyond the repair set.

      **Plan for the end you cannot reach.** While an end is wrecked or the gate is offline,
      the far end is only reachable the long way, if at all. Stock its upkeep and a repair set
      before you rely on the gate.

      **Drones need ids and need to advance.** In DroneLang, `ATTACK` takes a pirate's **id**;
      a name is rejected with `invalid_target` (*measured*). Combat drones start a battle in the
      **outer** ring, and drones that never move hardly hit anything (*operator-observed*). The
      bare `ADVANCE` action moves a drone one ring closer in its own battle and `RETREAT` one
      ring farther (*doc-quoted*, spacemolt.com/docs/guides/drones); no condition reports which
      ring a drone is in, so scripts advance on a timer such as `tick() % 4 == 0`. A script
      may be at most **2,000 characters, comments included** (`script_too_long`, *measured*).
      In a mixed raid, focus fire: rotating through a dozen ids spreads damage thin, while
      naming the boss or the wounded kills them first. `bulk_upload_drone_script` (game client)
      or one `upload_drone_script` per drone pushes a new script mid-fight; uploads are one per
      tick.

      **A Bombardment Battery elsewhere in the system can help.** Its `faction_fire` shells
      another point of interest in the same system, so a station with a battery can fire on a
      raid at the gate's POI (*measured*). Station guns only fire at their own POI.
---

## Not yet measured

- Whether a cycle with no materials in storage still charges labor.
- What the server says, and whether the phase stops, when the treasury cannot pay a cycle's labor.
- Whether labor is still charged for cycles while a site is wrecked.
- How long a station repair cycle is.
- Whether a site's hull can be repaired or raised during construction.
- Our own measurement of open-gate upkeep (the rates above are player-reported), and whether a built end burns upkeep before its partner is built. (When a gate end runs out, the gate closes: see *Running a gate*.)
- Whether a gate stays open while one end is wrecked.
- How often NPC pirates raid a built gate end, and whether the gun and shield lines change that.
- What crossing a gate costs, who may cross (the public access setting), and how fast it is.
- How often an entangler in gate storage turns incoherent.
- Whether any repeater besides the spire drops a fold knot.
