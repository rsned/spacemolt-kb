---
title: Building a Player Station
maintenance_cycle_ticks: 3000
maintenance_cycle_basis: "measured ~3,000 at Conjunction Junction 2026-10-27 from three facilities' storage drops; approximate (rent bills every 100 ticks)"
summary: From Station Core to a running home station, with every facility's build cost and upkeep, measured at Conjunction Junction (Cloverfield).
intro: |
  A **player station** is a base your faction owns outright, founded in lawless space from a
  [[station_core]]. Owning one means no rent at NPC stations, your own storage and services,
  and a market other pilots can use if your station sits on a crossroads.

  The official guides leave the important parts out: what a new station actually comes with,
  what each facility consumes to keep running, and in what order to build. This guide records
  what we measured while founding **Conjunction Junction** in Cloverfield on 2026-10-25, and
  while running it since. A second station, in Beid (founded 2026-11-16), confirmed the build
  order. Last updated 2026-11-19: 47 faction facilities, 248 dps of guns, a 48,000 shield, and
  about 90,000 cr a day of tourism from a single lounge. Condition is `operational`, 12 of 15
  counted facilities satisfied, because we let circuit boards run out (see
  [Power](#step-4)).
  Build costs and upkeep below come from the game catalog. Our own observations are labelled
  *measured*, other players' reports *player-reported*, and the official docs *doc-quoted*.

  > **The one rule:** stock every facility's upkeep in faction storage **before** the build
  > finishes. A facility short of upkeep doesn't stop outright: it drops into a reduced
  > operating mode (for example running at half speed) and its description switches to its
  > *degraded* text. The station's condition steps down gradually with the share of
  > facilities left unsatisfied (*measured*: one unpaid dock out of four took us from
  > `thriving` to `operational`). On a young station with only one or two facilities, that
  > one shortfall is most of the station, which is how ours hit `critical` (*measured*).

  > ⚠ **The second rule: budget for labor.** Besides its upkeep items, almost every facility
  > charges the faction treasury a flat **labor fee every 100 ticks**, about 86 times a day.
  > Rent is 0 at your own station, but labor is not. Our two stations (37 billing facilities)
  > cost **about 177,000 cr a day** in labor alone, and it drained a 1,000,000 cr treasury in
  > under a week (*measured* 2026-11-27). See [Running costs](#running-costs) before you build
  > defenses or a shipyard.
steps:
  - title: Found the station
    facts:
      - {label: Founding fee, value: "5,000,000 cr", credits: 5000000, basis: "measured 2026-10-25 (treasury first, then your wallet)"}
      - {label: Requires, value: "Station Core in cargo · manage_bases · undocked · lawless system with no station", basis: "doc-quoted"}
      - {label: Faction storage, value: "500k per item type, included", basis: "player-reported; deposits work on a bare station (measured)"}
      - {label: Power / life support, value: "0 / 0", basis: "player-reported"}
      - {label: Personal storage, value: "none (view_storage → no_storage)", basis: "measured"}
      - {label: Stock defense, value: "hull 60,000 · shield 12,000 · armor 15", basis: "measured (get_base)"}
      - {label: Fuel tank, value: "0 / 200", basis: "measured (get_base)"}
    notes: |
      `build_base --name "Your Station"` (the factions guide's command; base-builder's
      `found_station` is not what we used). The station anchors at **its own new point of
      interest** next to where you are, and your ship is docked there automatically (*measured*).

      The station's built-in faction storage satisfies the "Faction Storage is required before
      any other faction facility" rule: `faction_build` works straight away (*measured*).
      Building a [[faction_lockbox]] on top is refused as already included (*measured* at
      Beid, 2026-11-16). Any faction officer can run `faction_build` at the station, not only
      the founder (*measured*).
  - title: Personal storage
    facility: locker_bay
    notes: |
      Adds personal storage for anyone docked. At your own station rent is **0**, and the build
      gave **750 corporation_management XP to every faction member** (*measured*).

      **What we learned building it first:** we built it with no [[flex_polymer]] in faction
      storage, and `get_base` read `critical` with zero services (`satisfied_count 0 /
      total_service_infra 1`). That wasn't the station collapsing: the Locker Bay was the
      only facility counted, so one unpaid facility was 100% of the station. Once its upkeep
      arrived it read `thriving`, 1 of 1 (*measured* 2026-10-26). With more facilities, the
      same shortfall costs a step of condition, not the whole station. Deposit a few days of
      [[flex_polymer]] and [[steel_plate]] first.
  - title: Crafting
    facility: faction_workshop
    notes: |
      Build this second, so the faction can craft at the station straight away. Crafting by
      hand is slow next to real production lines, but it means build materials and upkeep
      items can be made on site until those lines come online. Hand crafting has no labor fee.

      **Without it, nothing crafts at all, production lines included.** The workshop is what
      gives the station its `crafting` service. At Beid, before it was built, every craft was
      refused with *"no_service: This station does not offer crafting service"*, even with
      the [[h2_fuel_combustor]] named by `--facility_id` (*measured* 2026-11-16). The same
      goes for a workshop short of upkeep: on 2026-11-18 Conjunction Junction's `services`
      list lost `crafting` while the workshop's circuit boards had run out (*measured*).

      Hand crafts queue **per member**: each member who orders hand crafts gets one Station
      Workshop queue, so one big hand-craft order delays everything else that member orders.
      Spread hand crafting across members (*measured* 2026-11-12, 98 queued jobs on one
      member).

      ⚠ Upkeep consumes one [[focused_crystal]] a cycle, and each is made from 4
      [[energy_crystal]] + 1 [[palladium_ore]], so **4 energy crystals every cycle**. Decide
      where those come from before building it.
  - title: Life Support
    facility: atmospheric_recycler
    break_before: |
      **Next: production support.** With storage and crafting in place, build life support
      and power, the two things production facilities need, so production lines (including
      the fuel combustor that fills the refuel tank) can start moving to the station.
    notes: |
      The heaviest upkeep of the early build: five different inputs every cycle.
      [[water_ice]] is usually mineable nearby (Cloverfield has an ice field); plan a supply of
      the other four before you build. Other players build it third (*player-reported*); so do
      we, together with power, because the two of them are what production facilities need:
      this is where more advanced crafting and processing can move to the station. (We
      actually built the refueling dock first, and its empty tank had to wait for both.)

      **Stock all five before it finishes, and keep them stocked.** If one input runs out, the
      plant goes `starved` and the station drops to `operational`. `get_base` then shows a
      `life_support.starved` list naming **every** upkeep input, not just the missing one, so
      check faction storage for the real gap. Ours was oxygen. After a restock, the plant only
      recovers at its next maintenance check: ours went from `starved` to `thriving` within about
      60 ticks, taking just the 1 oxygen it still owed (*measured* 2026-10-27).

      Without it, production is refused outright: *"no_life_support: This station has no life
      support yet. Build a life support facility (faction_build) before adding facilities that
      draw life support."* (*measured* 2026-10-27, building an [[h2_fuel_combustor]]).

      There is no other level-1 life-support facility a player station can build. The
      recycler upgrades to [[climate_control_array]] (life support 20), [[biosphere_ring]] (35)
      and [[full_habitat_dome]] (60).

      **Upgrade, don't stack.** When you need more life support, upgrade toward the
      [[full_habitat_dome]] rather than building more recyclers. One station that stacked
      recyclers spends roughly twice the consumables of a few domes for the same life support
      (*player-reported*). The upgrades cost more credits up front, but upkeep never stops, so
      the domes come out ahead over time. (We stacked anyway: a second recycler on 2026-11-09,
      because the [[climate_control_array]] needed 300 [[water_recycler]] we didn't have. Life
      support is now 24 supply against 13 demand, and upkeep is exactly double: 2 scrubbers,
      4 oxygen, 2 purified water, 2 sunspindle and 6 water ice a cycle.)

      Each production line draws 1 life support. Defense and service facilities draw none:
      demand went from 10 to 11 with a scrubber line and from 11 to 13 with two more lines,
      and didn't move for any of the defense facilities or reactors (*measured* 2026-11-09 to
      11-13).
  - title: Power
    facility: stellar_collector_grid
    default_label: our pick
    alternatives: [fuel_cell_generator, bunker_fed_reactor, scrap_reactor, dark_matter_reactor]
    notes: |
      Service facilities list **no power draw** in the catalog, but production facilities do,
      so power, with life support, is what unlocks production lines at the station.
      [[capacitor_bank]], [[buffer_array]] and [[cryo_capacitor_vault]] add battery storage
      on top of any of these. We chose the collector grid because we had circuit boards to
      spare, and its upkeep is 2 [[circuit_board]] per cycle and nothing else. For many
      builders the Bunker-Fed Reactor is the easier starting choice: it is cheaper to build
      and burns only [[fuel]], 55 per cycle.

      **Size power for your defenses, not your production.** Production facilities draw
      little unless every one of them runs at once, and players report never getting near the
      power limit that way. In combat, production stops and the defenses get all the power.
      So build only enough to run your defense facilities at peak (*player-reported*). One
      experienced builder would rebuild all their power as Bunker-Fed Reactors if
      infrastructure could be dismantled. It can: see [Moving a facility](#moving-a-facility).

      We built the grid at Conjunction Junction on 2026-10-26; the build reply again gave
      750 corporation_management XP to every member and showed rent 0. Once it finished,
      `get_base` gained a `power` block (absent until then) showing `supply: 20`, matching the
      catalog, and the grid counted toward station health alongside the Locker Bay
      (`satisfied_count 2 / total_service_infra 2`) (*measured*).

      Power at Conjunction Junction grew from 20 to **76**: a second grid (40), then three
      [[bunker_fed_reactor]]s at 12 each (2026-11-09 and 11-13). Power sources stack.

      ⚠ **Our power failure (2026-11-15 to now, *measured*).** Circuit boards are the grids'
      only upkeep, but they are also an input to our power cells, targeting computers and every
      build. Production used them up, and faction storage reached 0. Each time it did, both
      grids starved and supply fell from 76 to **36**, the three reactors alone. It has stayed
      at 36 since 2026-11-18 20:30. The Faction Workshop, which also takes a circuit board a
      cycle, starved with them. `get_base` names the cause:
      `power.fuel_inputs` lists what the plants burn, and `power.remediation` reads *"A power
      plant is starved of fuel. Deposit at least one of each of these into this station's
      faction storage; the plant comes back online at the next facility cycle."* The reactors
      kept running throughout because their fuel comes from the station tank, which our
      combustor keeps full. That is the case for the Bunker-Fed Reactor above: an upkeep you
      make in a dedicated line is safer than one your production lines also consume. If an
      upkeep item is also a production input, keep a reserve of it where production can't take
      it (see [Storage buckets](#step-19)).
  - title: Refuel service
    facility: refueling_dock
    notes: |
      Right after life support and power, because everyone needs fuel: your own miners and
      haulers working out of the station, and every pilot passing through. Waiting for those
      two first pays off here: the dock's tank starts empty, and the way to fill it, a fuel
      production facility, needs both. The dock brings its **own 5,000-unit tank**:
      `get_base` `max_fuel` went from 200 to 5,000 when ours was built, with no tank expansion
      (*measured* 2026-10-26). Faction members draw from the shared tank for free; everyone
      else pays your station price (set with `station set_refuel_price`).

      ⚠ **Stock its upkeep before it finishes:** [[fuel_cell]] and [[liquid_hydrogen]] every
      cycle. Ours finished with no fuel cells in faction storage, and `get_base` showed
      `satisfied_count 3 / total_service_infra 4`, condition `operational` ("signs of deferred
      maintenance") and **no `refuel` in `services`**: an unpaid dock is built but sells
      nothing. After we deposited 1,000 fuel cells the station was back to `thriving`, 4/4,
      with `refuel` listed, within 69 ticks (*measured*).

      ⚠ **Then fill the tank.** The dock starts empty, and a refuel answers *"station_fuel_empty:
      This station's fuel reserves are depleted"* (*measured*). You fill it with a fuel
      production facility, and there are many to choose from. The catalog has four level-1
      lines, each upgrading through three more levels, so pick the one whose input you can
      supply most easily:

      | Level 1 | Input per run | Fuel per run | Upgrades to |
      |---|---|---|---|
      | [[h2_fuel_combustor]] | 10 [[liquid_hydrogen]] | 100 | [[h2_fuel_plant]], [[h2_fuel_complex]], [[h2_fuel_hub]] |
      | [[peroxide_reaction_cell]] | 2 [[liquid_hydrogen]] + 2 [[liquid_oxygen]] | 200 | [[h2o2_combustion_plant]], [[bipropellant_fuel_complex]], [[h2o2_synthesis_hub]] |
      | [[catalytic_fuel_refinery]] | 1 [[platinum_catalyst]] + 4 [[liquid_hydrogen]] | 200 | [[catalytic_fuel_plant]], [[catalytic_fuel_complex]], [[catalytic_fuel_hub]] |
      | [[plasma_fuel_combustor]] | 4 [[plasma_gas]] | 500 | [[plasma_fuel_plant]], [[plasma_fuel_complex]], [[plasma_synthesis_reactor]] |

      We chose the [[h2_fuel_combustor]]: crafting `manufacture_fuel_basic` there turns 10
      [[liquid_hydrogen]] into 100 fuel per run (about 1 s a run, 8 cr labor), and the output
      goes straight into the station's tank, not into faction storage, whatever the craft
      reply says. Each completed run adds its 100 fuel as it finishes, so the tank climbs
      steadily while the job runs. Faction storage and the treasury cover the job when the crafter's own
      can't (*measured* 2026-10-27). Until your fuel facility is up,
      a CRFT member can top the tank up from their own ship (`faction_deposit_items`,
      `item_id=fuel`).

      Until a refuel service exists, ships docked at your station can't refuel at all; the
      server's message (`no_fuel_source … insufficient credits for station refueling`) is
      misleading, because credits are not the problem (*measured*).
  - title: Market
    facility: trade_concourse
    break_before: |
      **From here on the order is flexible.** With storage, crafting, production support
      and fuel in place, build the remaining services as you need them. Our suggestion is
      the market, shipyard, repair and salvage yard first, then missions, medical, personnel
      and marine training, and more fuel tank once the dock's 5,000 runs short.
    notes: |
      The rest of a full station is its **services**. A mature station lists eleven:
      `crafting`, `marine_training`, `market`, `medical`, `missions`, `personnel`, `refuel`,
      `repair`, `salvage_yard`, `shipyard` and `storage` (*player-reported*). Each has a level-1
      facility a player station can build.

      Build the market early among these, because it starts the station earning: crossroads
      traffic trades here, and you set the listing fee they pay with
      `station set_market_fee`. The catalog lists its upkeep as one [[trade_authenticator]] a
      cycle, but players have found the authenticators go **per trade**, possibly on top of
      the per-cycle charge, so a busy market eats them much faster than any other upkeep
      (*player-reported*). Line up a steady source before you build, sized to your trade
      volume rather than to the cycle.
  - title: Shipyard
    facility: outfitting_bay
    notes: |
      The most expensive level-1 service to build: thousands of [[steel_plate]] plus
      [[circuit_board]], and the longest build time. Upkeep includes [[titanium_alloy]].
      It upgrades to [[fabrication_yard]], [[assembly_complex]] and [[grand_shipworks]].

      We built the Outfitting Bay on 2026-11-01 and upgraded it to a [[fabrication_yard]] the
      next day (14,000 [[steel_plate]] for the upgrade). An upgrade is its own action:
      `faction_build fabrication_yard` is refused with *"this is an upgrade — use 'upgrade'
      action instead"*, and `upgrade` needs both `facility_id` and `facility_type`
      (*measured*). The level-2 yard **builds two hulls at once**; further commissions queue as
      `PENDING` (*measured* 2026-11-08).

      **Building ships here.** Empire designs are exclusive: a station can build another
      empire's class only with a **ship license**, bought once per class by the faction
      (`buy_ship_license`; T1 1M, T2 5M, T3 10M, T4 20M, T5 50M). We licensed the outerrim
      Congregation (1,900 cargo) for 1M. A **faction-funded commission** then draws every
      material from faction storage, the treasury pays the labor plus a 10% royalty on the
      materials' value at current market rates to the design's empire (about 650–820 cr per
      Congregation), and the finished hull is delivered to whoever placed the order
      (*measured*).

      **Bigger hulls need a bigger yard.** Each ship in the catalog has a `shipyard_tier`,
      which we read as the yard level needed to build it (*not yet tested*). The Tier-4 bulk
      haulers (the Frankenhauler, for example, is `shipyard_tier` 3) would then need the
      level-3 [[assembly_complex]]: 4,500,000 cr + 36,000
      [[steel_plate]] + 7,200 [[circuit_board]] + 1,200 [[power_cell]] on top of the
      fabrication yard, plus a 20M Tier-4 license for another empire's design (catalog
      2026-11-19).

      Compared to empire stations, where anyone can commission any class they have the skills
      to fly, player stations are limited to classes unlocked by faction achievements and
      licenses. (And at an empire station, paying cash for a commission can still stall
      forever, because the shipyard has to source the materials itself and can't progress
      without them (*player-reported*).)
  - title: Repair
    facility: repair_slip
    notes: |
      Outside pilots pay your `station set_repair_price` per hull point. Upkeep is
      [[repair_kit]] and [[steel_plate]].
  - title: Salvage yard
    facility: reclamation_dock
    notes: |
      Breaks down what pilots drag in from debris fields. Upkeep includes a [[fuel_cell]],
      like the refueling dock.
  - title: Missions
    facility: contract_terminal
    notes: |
      A job board for the faction or anyone passing through. Cheap to build and to keep:
      [[circuit_board]] and [[copper_wiring]].
  - title: Medical
    facility: first_aid_ward
    notes: |
      Medical heals injured personnel and marines.

      It **does** have upkeep, listed in a different place from the usual upkeep: a service
      pool fed by [[medical_supplies]] (catalog `service_pool_supply_item`). Running out
      hurts the station's operational status, and the pool may refill on a different cycle
      from the regular consumables (*player-reported*). The catalog gives the pool 32 units,
      refilling 8 per cycle at 5 units per supply. Our reading is about 1.6 medical_supplies a
      cycle, *not yet measured*. The build also needs [[medical_supplies]]. It upgrades to
      [[trauma_clinic]], [[surgical_center]] and [[regenerative_medical_complex]], each with a
      four-times-larger pool.
  - title: Personnel
    facility: crew_registry
    notes: |
      Upkeep is a service pool fed by [[protein_rations]], listed apart from the usual upkeep;
      running out hurts operational status (*player-reported*). The catalog pool is 32 units,
      refilling 8 per cycle at 8 units per ration: about 1 protein_rations a cycle by our
      reading, *not yet measured*. It upgrades to [[personnel_bureau]],
      [[sector_labor_exchange]] and [[fleet_personnel_command]].
  - title: Marine training
    facility: security_training_post
    notes: |
      Upkeep is a service pool fed by [[protein_rations]], listed apart from the usual upkeep;
      running out hurts operational status (*player-reported*). The catalog pool is 8 units,
      refilling 2 per cycle at 2 units per ration: about 1 protein_rations a cycle by our
      reading, *not yet measured*. The upgrades use rations faster (2 units each).
      It upgrades to [[marine_training_barracks]], [[fleet_marine_academy]] and
      [[expeditionary_warfare_command]].
  - title: Fuel storage
    facility: fuel_tank_expansion
    notes: |
      Late in the build: the refueling dock's own 5,000-unit tank is enough to get a station
      started. Add expansions when that runs short. Each expansion adds 50,000 to the
      station's shared tank, and you can build several. Fill it from fuel-production
      facilities or by depositing a docked ship's fuel (storage deposit, `item_id=fuel`). With
      `station set_auto_buy_fuel` on, visiting pilots can sell fuel into the tank too, paid
      from the treasury.

      Fuel production needs tank capacity, and the refueling dock's tank counts: you do not
      need an expansion first. ⚠ **Server bug (developer-confirmed, being fixed):** for up to
      about 17 minutes after the dock finishes, the station does not count its tank yet.
      During that window, building a fuel producer or depositing fuel wrongly answers
      *"no_fuel_bunker: This station needs fuel tank capacity … Use 'faction_build' with
      facility_type='fuel_tank_expansion' first."* We hit exactly that with an
      [[h2_fuel_combustor]] (*measured* 2026-10-26). Wait and retry; don't build an expansion
      because of it. Fuel production also draws life support and power.

      Conjunction Junction has one expansion (tank 55,000). **Reactors drink from it.** Once
      the first [[bunker_fed_reactor]] was running, the tank fell from 21,293 to 8,605 in about
      14 hours against a combustor making 500 an hour (*measured* 2026-11-09). We raised the
      combustor to 2,000 fuel an hour, and with three reactors the tank has stayed within a
      few hundred of full since (*measured* 2026-11-10 to 11-19). Size your fuel production for
      the reactors, the refuel service and your own ships together.

      ⚠ **Don't build a [[faction_fuel_bunker]] here.** At your own station the server refuses
      it: *"a private Faction Fuel Bunker doesn't make sense on your own station — its fuel
      would just sit unused. Build a Fuel Tank Expansion … instead"* (*measured* 2026-10-26).
  - title: Ship garage
    facility: faction_ship_garage
    break_before: |
      **Faction facilities.** These serve the faction rather than visitors: a shared ship
      pool, more members, and named storage buckets.
    notes: |
      A shared pool of up to 20 hulls at the station. Put a ship in with
      `faction_deposit_items` and its ship ID (the reply's action is `faction_garage_store`);
      any member docked there takes it with `switch_ship`, which **transfers ownership** to
      them and parks their old ship at the station (*measured*). This is how we hand freshly
      built Congregations to haulers. For a pilot outside the faction, the owner can gift the
      parked hull instead: `send_gift <username> <ship_id>` while docked where it is
      (`gift_ship`, *measured* 2026-11-08).
  - title: Recruitment
    facility: hiring_board
    notes: |
      Without a recruitment facility a faction is capped at **20 members**: invites still go
      out, but accepting one answers *"faction_full: This faction has reached its maximum of 20
      members"*. The Hiring Board raises the cap to 50 (the upgrades: 100, 200 and more).
      Members already above the cap keep their seats; we had 38 (*measured* 2026-11-08). We
      built ours from a dismantled package, with no other materials (see
      [Moving a facility](#moving-a-facility)), and upgraded it to a [[recruitment_desk]] on
      2026-11-13; the upgrade reply reported `capacity: 100` (*measured*).
  - title: Intel
    facility: intel_terminal
    notes: |
      Faction intelligence. We rebuilt ours from packages moved from Grand Exchange
      (2026-11-12) and upgraded it to an [[intel_center]] two days later. At level 2 it
      collects verified system and point-of-interest data automatically from what members
      read as they fly (*measured*).
  - title: Faction missions
    facility: notice_board
    notes: |
      A faction job board (service `faction_missions`). Cheap: 50,000 cr + 50 [[steel_plate]] +
      20 [[circuit_board]]. Ours, built 2026-11-18, reported `capacity: 3` (*measured*).
  - title: Storage buckets
    facility: storage_extension
    notes: |
      Adds a named bucket to faction storage (ours holds up to 100,000 of each item, up to
      1,000 packages). We use it to keep a repair reserve apart from working stock, since
      builds and upgrades can take their materials from a named bucket. Faction crafting can
      also pull from a bucket and deliver into one (`deliver_to="faction:<name>"`,
      *doc-quoted*). *Not yet tested:* whether facility upkeep draws from a bucket. Until it
      is, treat a bucket as a reserve you move into the main pool by hand, not one the
      facilities use themselves.
---
## Reading your station

The official guides don't say how to tell what a station needs. These are the places the
server does tell you, all *measured* at Conjunction Junction and Grand Exchange in October 2026.

| Question | Command | Field to read |
|---|---|---|
| Is the station healthy overall? | `get_base`, or the reply when you dock | `condition` (`thriving` … `critical`), `satisfied_count` / `total_service_infra`, `satisfaction_pct` |
| Which facility is starving? | `facility list` | `maintenance_satisfied` (true/false) and `maintenance_level` (0–1) per facility; the description switches to its *degraded* text |
| What does a facility consume? | `facility types --facility_type <id>` | `maintenance_per_cycle` (also shown on some facilities in `facility list`) |
| What is life support short of right now? | `facility list` or `get_base` | `life_support.starved` and `life_support.remediation` (only present when short), against `supply`, `demand`, `maintenance` |
| Is there enough power? | `get_base` or `facility list` | `power.supply` vs `power.current_draw`, `battery_stored` / `battery_capacity`, `efficiency`. `get_base` shows the `power` block only once a power source exists |
| What is a build still waiting on? | `facility list` | `construction.pending[].status` (`waiting_for_materials`) and `materials[].quantity_missing` |
| What does it cost the treasury? | `facility list` | `labor_per_cycle` per facility; `faction_rent` (0 at your own station) |
| Which input is a power plant short of? | `get_base` | `power.fuel_inputs` (what the plants burn, per cycle) and `power.remediation` (only present when one is starved) |
| Which services are actually up? | `get_base` | `services`: a service drops off the list while its facility is unpaid (`crafting` vanished while the workshop's circuit boards were out on 2026-11-18; `market` was missing on 2026-11-12 while one facility was unsatisfied) |

**Only some facilities count toward condition:** the ones in the catalog's **`service`** and
**`infrastructure`** categories. With 47 faction facilities built, `get_base` reads
`total_service_infra 15` (*measured* 2026-11-18). Those 15 are 6 services (locker bay, workshop,
refueling dock, trade concourse, fabrication yard, reclamation dock) and 9 infrastructure (2
grids, 3 reactors, 2 recyclers, the fuel tank expansion, and the Rec Lounge, a tourism venue).
Defense, production and `faction` facilities (garage, office, recruitment, intel, transit
lounge, storage buckets) don't count. Building 7 defense facilities on 2026-11-09 left the
count unchanged, while each reactor, recycler or service added one (*measured*). (Earlier
versions of this guide said defenses count; they don't.) A starving production line slows
itself down without moving the station's condition. A starving venue does move it.

**What the server doesn't tell you:** for a *service* facility (the Locker Bay, the Faction
Workshop) there is no "starved" list, only `maintenance_satisfied: false`. To know what to haul,
compare the facility's `maintenance_per_cycle` (the upkeep tables in the steps above) against
`view_faction_storage` at the station.

**Two clocks:** facility **rent and labor** bill every **100 ticks** (about 17 minutes;
labor *measured* 2026-11-27, see [Running costs](#running-costs)), but facilities **consume their upkeep** on a separate maintenance cycle
of about **3,000 ticks** (about 8.3 hours). We measured that at Conjunction Junction: the
Locker Bay, Faction Workshop and Refueling Dock each used one cycle's upkeep roughly every
3,000 ticks, each on its own phase, counted from its build (*measured* 2026-10-27). A 100-tick
cycle would have used about 30 times as much.

`get_base` now confirms it. Its `life_support.maintenance` and `power.fuel_inputs` lists give
each input a `quantity_per_cycle` and an `average_burn_per_cycle` measured over the
100-tick reporting cycle, and the burn is always **one thirtieth** of the quantity: 6 water ice
a cycle shows a burn of 0.2, and 2 scrubbers show 0.067 (*measured* 2026-11-18). So the
`maintenance_cycle_ticks: 100` there is the reporting step, not the upkeep cycle: a full
cycle's upkeep is used every 30 × 100 = 3,000 ticks, life support included. That is about
**2.9 cycles a day**, so a day's upkeep is about three times the per-cycle figures on this page.

**What happens when it runs dry:** the effect is graduated, not a switch.
- **The facility** drops into a reduced operating mode rather than stopping: it keeps running,
  but slower (for example at half speed). Its description switches from the *satisfied* text
  to the *degraded* text, and `maintenance_level` falls below 1 (*player-reported*). For example, the catalog text
  for the Climate Control Array reads *"Thermal regulators hold steady.
  Water purification runs ahead of consumption, building a healthy reserve."* when satisfied,
  and *"Temperature swings between sections and water purification lags behind demand."*
  when degraded (*doc-quoted*).
- **The station's `condition`** steps down through its levels with the share of facilities
  unsatisfied. One unpaid Refueling Dock out of four gave `satisfied_count 3 /
  total_service_infra 4` and condition `operational` (*measured*).
- **On a very young station** that share is large. Early on, the Locker Bay went
  `maintenance_satisfied: false` with `maintenance_level` 0.4, the station dropped from
  `thriving` to `critical` (*"Critical infrastructure failure. Emergency lighting only."*),
  and `get_base` listed **no services at all**, so personal storage stopped working
  (*measured*).

## Running costs

**Labor is the big one.** Every facility that bills labor charges a fixed number of credits
to the faction treasury on the **100-tick** rent clock (16 min 40 s, about **86 charges a
day**), not on the 3,000-tick upkeep cycle. Each charge appears in the faction action log
(`get_action_log --category faction --faction_id <id>`) as a `faction.maintenance_paid`
entry with `labor_cost` and, on the cycles where upkeep is consumed, `items`. The per-cycle
figure is `labor_per_cycle` in `facility list` (*measured* 2026-11-27 over 20 cycles, 564
entries).

A facility's labor never pauses and doesn't depend on how busy it is. It is charged whether or
not its upkeep items are stocked, and stocking them doesn't reduce it. It ends only when the
facility is gone. Hand crafting has no labor fee; production jobs escrow their own, separately.

Labor per facility, Conjunction Junction plus Beid (*measured* 2026-11-27):

| Facility | At CJ | At Beid | Labor per 100 ticks, each | All copies per day |
|---|---|---|---|---|
| [[fabrication_yard]] | 1 | 0 | 250 | 21,600 |
| [[stellar_collector_grid]] | 2 | 1 | 80 | 20,736 |
| [[shield_projector]] | 2 | 1 | 60 | 15,552 |
| [[point_defense_battery]] | 5 | 3 | 20 | 13,824 |
| [[bunker_fed_reactor]] | 3 | 0 | 50 | 12,960 |
| [[reinforced_plating]] | 2 | 1 | 50 | 12,960 |
| [[siege_lance]] | 1 | 0 | 140 | 12,096 |
| [[atmospheric_recycler]] | 2 | 1 | 40 | 10,368 |
| [[refueling_dock]] | 1 | 1 | 60 | 10,368 |
| [[faction_workshop]] | 1 | 1 | 60 | 10,368 |
| [[trade_concourse]] | 1 | 0 | 100 | 8,640 |
| [[heavy_defense_battery]] | 1 | 0 | 90 | 7,776 |
| [[locker_bay]] | 1 | 1 | 40 | 6,912 |
| [[fire_control_center]] | 1 | 0 | 70 | 6,048 |
| [[reclamation_dock]] | 1 | 0 | 60 | 5,184 |
| [[fuel_tank_expansion]] | 1 | 0 | 10 | 864 |
| Rec Lounge | 1 | 0 | 3–12 (varies) | ~260 |
| **Total** | 27 | 10 | 2,043 | **~176,500** |

That is about **137,600 cr a day at Conjunction Junction** and **38,900 at Beid**. The
other facilities we own (garage, office, recruitment, intel, transit lounge, storage buckets,
production lines) logged no labor charge in that window.

**What to take from it:**
- Multiply any `labor_per_cycle` by **86.4** to get its daily cost. A 20 cr gun is 1,728 cr a
  day; a 250 cr shipyard is 21,600.
- **Defense is a standing bill.** The 17 defense facilities above (shields, guns, plating, fire control) cost about 68,000 cr a day
  together, nearly 40% of our labor, and they earn nothing.
- Tourism and station revenue did not cover it: income ran at about 60,000 cr a day against
  about 177,000 labor plus rent elsewhere (*measured* 2026-11-27).
- Keep the treasury funded for **days** of labor, not one cycle. Watch it with `faction_info`
  (`Treasury`), and the per-cycle drain in the faction action log.

**When the treasury runs dry** (*measured* 2026-11-27, 19:44–21:24Z): each cycle only some
facilities got paid (6 to 20 of 37 entries instead of 37), and a few took odd partial amounts
(10, 13, 31, 40, 69 cr) as the last credits went. Upkeep items kept being consumed with
`labor_cost: 0` on those cycles. All 37 charges resumed on the first cycle after a deposit. We
did not check whether unpaid labor degrades the facility the way missing upkeep does.

## Station administration

Run these while docked at your own station. `info` is open to any member; every other
action needs the **ManageBases** permission. Outposts support only `info`, `set_name` and
`set_description`. Rows marked ✅ have been run live.

| Action | Params | v1 client example | Raw payload | What it does |
|---|---|---|---|---|
| `info` ✅ 2026-10-25 | — | `station action=info` | `{"action":"info"}` | Current config: name, description, public_access, allow_outsider_facilities, auto_buy_fuel, contraband_mode/items, service_access (once services exist). |
| `set_name` | `name` | `station action=set_name name="Conjunction Junction"` | `{"action":"set_name","name":"Conjunction Junction"}` | Rename the station. |
| `set_description` ✅ 2026-10-25 | `description` (≤500 chars) | `station action=set_description description="CRFT home. Crossroads of Haven and the Rim."` | `{"action":"set_description","description":"…"}` | Station blurb shown on dock. |
| `set_public` ✅ reply seen 2026-10-25 | `public` true/false | `station action=set_public public=true` | `{"action":"set_public","public":true}` | When false, only the owning faction, allowed factions and allowed players may dock. |
| `set_build_policy` | `allow_outsiders` true/false | `station action=set_build_policy allow_outsiders=true` | `{"action":"set_build_policy","allow_outsiders":true}` | Let non-members build their own facilities. Tenants pay rent each cycle to our treasury. |
| `set_service_access` | `service` = market\|refuel\|repair\|shipyard\|crafting\|salvage_yard\|missions, `access` = public\|allies\|faction | `station action=set_service_access service=refuel access=public` | `{"action":"set_service_access","service":"refuel","access":"public"}` | Gate one service to the faction, allies, or everyone. |
| `set_market_fee` | `fee_percent` 0–10 | `station action=set_market_fee fee_percent=3` | `{"action":"set_market_fee","fee_percent":3}` | Listing fee outside traders pay; goes to our treasury. |
| `set_refuel_price` | `price` (per fuel unit) | `station action=set_refuel_price price=12` | `{"action":"set_refuel_price","price":12}` | What outside pilots pay per unit of fuel; to treasury. |
| `set_repair_price` | `price` (per hull point) | `station action=set_repair_price price=4` | `{"action":"set_repair_price","price":4}` | What outside pilots pay per hull point repaired; to treasury. |
| `set_auto_buy_fuel` | `auto_buy_fuel` true/false | `station action=set_auto_buy_fuel auto_buy_fuel=true` | `{"action":"set_auto_buy_fuel","auto_buy_fuel":true}` | Off by default. When on, any docked pilot can sell fuel from their tank into our shared tank at live scarcity prices, paid from the treasury (capped to what it can afford). |
| `set_contraband` | `contraband_items` (array of item ids) | `station action=set_contraband contraband_items=[pirate_moonshine,void_spice]` | `{"action":"set_contraband","contraband_items":["pirate_moonshine"]}` | Replaces this station market's contraband (banned) list. `[]` allows **all** items. Smuggling skill bypass still applies; empire customs unchanged. |
| `reset_contraband` | — | `station action=reset_contraband` | `{"action":"reset_contraband"}` | Back to the default contraband rules. |
| `allow_player` | `player` (id or username) | `station action=allow_player player=marketbot_home` | `{"action":"allow_player","player":"marketbot_home"}` | Let a non-member dock while the station is private. |
| `remove_player` | `player` | `station action=remove_player player=marketbot_home` | `{"action":"remove_player","player":"marketbot_home"}` | Take a player off the allow list. |
| `ban` | `player` | `station action=ban player=<username>` | `{"action":"ban","player":"<username>"}` | Blocks docking immediately and drops them from the allow list. |
| `unban` | `player` | `station action=unban player=<username>` | `{"action":"unban","player":"<username>"}` | Lift a ban. |
| `allow_faction` | `faction` (id) | `station action=allow_faction faction=6686e24354619eadffc738b607425457` | `{"action":"allow_faction","faction":"6686e…"}` | Let a whole faction dock while private (example id: Explorers Guild, a CRFT ally). |
| `remove_faction` | `faction` (id) | `station action=remove_faction faction=6686e24354619eadffc738b607425457` | `{"action":"remove_faction","faction":"6686e…"}` | Remove that faction's access. |
| `set_toll` | *not yet tried* | — | — | Listed in the server's valid actions since at least 2026-11-16; parameters unknown. |
| `set_gate_access` | *not yet tried* | — | — | Listed alongside `set_toll`; parameters unknown. |

> A missing value is **not refused**: the server reads it as false or 0. `set_public` with no
> value makes a station private (*measured*).

**What we charge** (`get_base`, 2026-11-18): market fee 1% (`market_fee_bps: 100`), refuel 3 cr
a unit, repair 1 cr a hull point. We keep prices low so crossroads traffic stops here.

**Renting out your production lines.** `facility set_access public --facility_id <id>` opens
one of your faction's production facilities to other players: *"Facility is now public —
other players may rent your…"* (*measured* 2026-11-09). We have opened seven this way,
including the alloy foundry, polymer extruder, fiber draw tower and scrubber line.

## Station specializations

Where you anchor a station, and what role facility you give it, changes production there per
**recipe category**: extra output, labor fee and speed. `get_base` lists the totals as
`category_modifiers`, each naming its sources: the station's **role**, its system's **star**,
and the body it is **anchored** at. `get_poi` shows a body's anchor effects as
`location_effects` before anything is built there, so read it before you found a station
(*measured*: Driftwood IV, an anchor point in Driftwood, gives Ice Melting +2% output and
Hydroponic Farming +10% labor, -25% speed).

Every role and modifier we have seen, and which stations have each one, is on
[Station Specializations](station-specializations.html).

## What you can build here

The facility catalog marks every facility a player station can build with
**`player_station_buildable: true`**: 63 of the catalog's 2,907 facilities (catalog read
2026-10-26). Plan from that flag, not from the official guides. Besides the steps above, it covers:

- **Power:** [[stellar_collector_grid]], [[fuel_cell_generator]], [[bunker_fed_reactor]],
  [[scrap_reactor]], [[dark_matter_reactor]], plus [[capacitor_bank]] and [[buffer_array]] storage.
- **Services for visitors:** [[refueling_dock]], [[trade_concourse]], [[repair_slip]],
  [[outfitting_bay]], [[contract_terminal]], [[reclamation_dock]], [[fabrication_yard]].
- **Defense:** [[point_defense_battery]], [[station_defense_turret]], [[shield_projector]],
  [[reinforced_plating]], up to [[siege_lance]] and [[shield_bastion]].
- **Food and leisure venues:** [[dockside_diner]], [[frontier_cantina]], [[rec_lounge]] and others.

The `faction_*` facilities you rent space for at NPC stations (fuel bunkers and similar) are
**not** on the list.

## Moving a facility

`facility action=faction_dismantle` takes a facility apart so you can rebuild it somewhere
else. We first ran it on 2026-10-27, on an [[iron_refinery]] that CRFT rented at Grand
Exchange Station (*measured*):

- **The facility goes offline at once** and vanishes when the dismantle finishes. Any repair
  in progress is cancelled, and repair costs already spent are not refunded.
- **It takes a few minutes**: 231 ticks for the refinery.
- **All the build materials come back.** The refinery returned 250 [[control_node]] and
  2,510 [[copper_piping]], exactly its catalog recipe, packed into 28 labeled packages.
- **Packages land in the faction storage at that station.** Haul them like any cargo, unpack
  them at the destination, and rebuild from the recovered materials.
- Items left in faction storage can still be viewed and withdrawn after the storage facility
  itself is dismantled.
- Rent pauses while a facility is dismantling (from the rent note).

**Rebuilding from packages (*measured*).** You don't have to unpack: pass the package IDs
straight to the build, `facility faction_build <type> --package_ids <id>[,<id>…]`. Each
package must hold exactly what the build still needs of an item, or the build is refused up
front. A long list of ids can come from a file: `--package_ids @packages.json`, a JSON array
of `package:<id>` strings. **Don't unpack first.** `craft unpack_package` puts each package
into a hand-craft job that waits behind every other hand craft that member has queued (an ETA
of about 1,240 ticks for us), and `faction_build` without `--package_ids` reports "0 in
packages" even with the packages sitting in faction storage. `craft cancel --job_ids=…` gives
escrowed packages back intact (*measured* 2026-11-12). We rebuilt the iron refinery at
Conjunction Junction this way on 2026-10-28, on 2026-11-08 built a Hiring Board from its
single package with no other materials, and on 2026-11-12 rebuilt the Intel Terminal, Fiber
Draw Tower and Polymer Extruder. Each package
takes **100 cargo**, and dismantling costs one [[cargo_container]] per package
(*doc-quoted*). Moving four facilities' packages (Fiber Draw Tower 41, Polymer Extruder 40,
Intel Terminal 3, Hiring Board 1) from Grand Exchange took three Congregation trips of up
to 19 packages each.

**The credit part of the build cost does not come back: you pay it again on the rebuild.**
The refinery's 89,000 was charged again on 2026-10-28, and on 2026-11-12 the Intel Terminal
(150,000), Fiber Draw Tower (127,000) and Polymer Extruder (110,000) were each charged their
full fee from the treasury (*measured*). Moving a facility saves its materials, not its
credits. Rented `faction_*` facilities at NPC
stations cannot be rebuilt at your own station. Check that the facility is on the
[buildable list](#what-you-can-build-here) before dismantling it to move it.

## Defense

**Why bother before an attack.** A wrecked station has to be repaired before it works again,
at about 30% of each facility's original build cost, in credits and in that facility's own
build materials, which must already be at the station (*player-reported*). Until then every
service, life support and power is down. So defense is two jobs: make the station a harder
target than its neighbours, and keep a repair reserve on site.

**What Conjunction Junction has (2026-11-19, *measured*):** 12 defense facilities, about
9.9M cr of them at catalog prices. Hull 110,000, shield 48,000, armor 105, `weapon_dps` 248,
reach 3. Nobody has attacked it yet: hourly readings since 2026-11-09 never show hull or
shield below maximum.

| Count | Facility | Level | Built | What it added (`get_base`) |
|---|---|---|---|---|
| 5× | [[point_defense_battery]] | L1 | 2026-11-06, 11-09 | 30 dps each, reach 1 |
| 1× | [[heavy_defense_battery]] | L3 | upgraded from a sixth battery, 11-09 and 11-12 | 47 dps, reach 3 |
| 1× | [[siege_lance]] | L3 | 2026-11-13, built directly | 52 dps, reach 3 |
| 2× | [[shield_projector]] | L1 | 2026-11-09 | shield 12,000 → 48,000 |
| 2× | [[reinforced_plating]] | L1 | 2026-11-08, 11-09 | hull 60,000 → 110,000, armor 15 → 105 |
| 1× | [[fire_control_center]] | L1 | 2026-11-08 | no visible number |

How `weapon_dps` got there: 30 (one battery) → 180 (six) → 177 (one upgraded to a turret,
27.5 dps) → 150 while that turret was upgrading again → 196 (heavy battery done) → **248**
(siege lance). A gun's dps is its catalog damage divided by its cooldown: 30/1, 55/2, 140/3,
420/8.

**Ammunition on hand** (faction storage, 2026-11-19): 4,600 [[ferrous_slug_case]] for the
batteries, 7,526 [[fragmentation_rounds_box]] for the heavy battery, and only **26**
[[focused_plasma_cell_pack]] for the siege lance. Coolant for upkeep: 3,218.

**Power in a fight.** Our defenses list a combined draw of 52 (two shields at 10, the lance
14, the heavy battery 8, five batteries at 2), and our 13 production lines 1 each. `get_base`
has read a draw of 0 to 4 the whole time, so defenses seem to draw only in combat
(*hypothesis*: not yet seen under attack). With all power plants fed, 76 covers all of it. With
the grids starved, as now, 36 does not: an upkeep failure in power can cost you your shields
in a fight.

**What we know so far:**
- **Defense facilities stack.** Every defense facility can be built more than once, and
  each copy adds to the station's guns, shields or armor (*player-reported*). So a station
  grows its defense by adding copies as well as by upgrading. On the public stations list
  (`/api/stations`, 2026-11-08), 63 of 97 stations show `weapon_dps` above 0: all 42 empire
  stations and 21 player stations. Player stations range from 30 (ours, one L1 battery) to
  914, with 242 the most common value.
- Guns fire ammunition from faction storage: [[ferrous_slug_case]] for the point defense
  battery, [[armor_piercing_rounds_box]] for the turret, [[fragmentation_rounds_box]] for the
  heavy battery. All three are hand recipes.
- Shields and guns draw power in combat, so stored charge matters. Production stops in a
  fight and the defenses get the power (*player-reported*).
- The [[shield_projector]], [[capacitor_bank]] and [[bunker_fed_reactor]]
  all need [[power_cell]] to build and some to run. We make cells at the station in an
  [[argon_cell_lab]] and a [[neon_cell_lab]].
- **Generator ships.** Since v0.669.0 a ship with a field generator docked at a station can
  feed its power grid (`generator`), burning 1 ship fuel a tick for up to 360 ticks per link,
  which charges batteries and powers shields and guns. The outerrim **Jump Start** (T2,
  1,200 fuel) is built for it, with a +100% generator output bonus (*doc-quoted*).

**The reference build: Ironlight Crossroads** (Ironlight Combine, LHS 1140). Its builders
were wiped out by pirate raids early on, said "never again", and went all in on defense
(*player-reported*). Its public listing (`/api/stations/<id>`, 2026-11-08) shows what
stacking adds up to: hull 345,000, shield 193,000, armor 600, `weapon_dps` 914, reach 3, from
42 defense facilities:

| Count | Facility | Level | Role | Credits each¹ | Power each | Upkeep each / cycle | Ammo |
|---|---|---|---|---|---|---|---|
| 10× | [[siege_lance]] | L3 | Gun, reach 3 | 2,600,000 | 14 | 5 [[coolant_fluid]] | [[focused_plasma_cell_pack]] |
| 1× | [[heavy_defense_battery]] | L3 | Gun, reach 3 | 2,000,000 | 8 | 3 [[coolant_fluid]] | [[fragmentation_rounds_box]] |
| 4× | [[station_defense_turret]] | L2 | Gun, reach 2 | 600,000 | 4 | 2 [[coolant_fluid]] | [[armor_piercing_rounds_box]] |
| 8× | [[point_defense_battery]] | L1 | Gun, reach 1 | 180,000 | 2 | 1 [[coolant_fluid]] | [[ferrous_slug_case]] |
| 7× | [[shield_projector]] | L1 | Shield | 900,000 | 10 | 4 [[power_cell]], 2 [[coolant_fluid]] | — |
| 1× | [[shield_bastion]] | L2 | Shield | 4,100,000 | 26 | 10 [[power_cell]], 5 [[coolant_fluid]] | — |
| 3× | [[reinforced_plating]] | L1 | Armor | 700,000 | — | 1 [[armor_plate]] | — |
| 3× | [[bulwark_plating]] | L2 | Armor | 3,500,000 | — | 2 [[armor_plate]] | — |
| 3× | [[automated_repair_dock]] | L1 | Hull repair between fights | 1,100,000 | 6 | 1 [[power_cell]] | — |
| 1× | [[damage_control_center]] | L2 | Damage control | 2,400,000 | — | 3 [[repair_kit]] | — |
| 1× | [[fire_control_center]] | L1 | Gun accuracy | 1,200,000 | — | 2 [[circuit_board]] | — |
| **42** | | | | **≈ 61.7M total** | **294 total** | 88 coolant, 41 power cells, 9 armor plate, 3 repair kits, 2 circuit boards | |

¹ Catalog credit cost, including the lower levels an upgrade is built from (a turret is a
point defense battery plus its 420,000 upgrade). Build materials come on top.

What carries it is everything behind the guns: 6 [[bunker_fed_reactor]], 5
[[fuel_cell_generator]], 3 [[stellar_collector_grid]] and a [[dark_matter_reactor]] for power,
3 [[capacitor_bank]] for storage, 26 [[atmospheric_recycler]] plus 4 [[climate_control_array]]
for life support, and its own ammunition lines. Power and life support, not credits, are what
cap how many defenses a station can run.

Each defense facility below, in the order we suggest building them. Build and upkeep
figures are from the catalog; upkeep is per cycle.

### Point defense

[[point_defense_battery]] · **Build:** 180,000 cr + 400 [[steel_plate]] + 60
[[circuit_board]] + 4 [[targeting_computer]] · 80 ticks · **Upkeep:** 1 [[coolant_fluid]] ·
**Power:** draws 2

The cheapest gun, and it upgrades twice for reach ([[station_defense_turret]], then
[[heavy_defense_battery]]). After ours finished, `get_base` showed `weapon_dps` 30
(*measured* 2026-11-06). ⚠ **Every gun needs ammunition** in faction storage: this one
fires [[ferrous_slug_case]] (hand recipe: 3 [[iron_ore]] + 2 [[steel_plate]] → 5). Its
degraded text describes empty magazines, so a gun built without ammo likely does
nothing in a fight.

**Upgrading a gun.** `facility upgrade --facility_id <id> --facility_type
station_defense_turret`; the target type is required (*"Must specify 'facility_type' to
upgrade to"*). The upgrade replaces the facility under a new id, and while it builds the old
gun's damage and reach are gone (*measured*). Until v0.677.5 a loaded battery could not be
upgraded at all (*"loaded station weapons cannot be upgraded; dismantle the battery…"*); the
developer confirmed it as a bug and said not to dismantle (*measured* 2026-11-09). Note the
L2 [[station_defense_turret]] does **less** damage per second than the L1 battery (27.5
against 30): upgrade for reach, and go on to the [[heavy_defense_battery]] (L3, 47 dps,
reach 3, 1,400,000 cr + 2,600 [[steel_plate]] + 200 [[armor_plate]] + 30
[[targeting_computer]] + 160 [[superconductor]]).

### Siege lance

[[siege_lance]] · **Build:** 2,600,000 cr + 3,200 [[steel_plate]] + 400
[[superconductor]] + 40 [[targeting_computer]] + 30 [[dark_matter_cell]] · 400 ticks ·
**Upkeep:** 5 [[coolant_fluid]] · **Power:** draws 14

The biggest gun: 420 damage with a cooldown of 8, reach 3. It is a level-3 facility with **no
lower level**, built straight away with `faction_build siege_lance` (*measured*
2026-11-13), so it reaches 3 without the battery → turret → heavy battery upgrades. It added
52 dps to ours. It fires [[focused_plasma_cell_pack]].

### Shields

[[shield_projector]] · **Build:** 900,000 cr + 1,200 [[steel_plate]] + 200
[[superconductor]] + 300 [[power_cell]] · 200 ticks · **Upkeep:** 4 [[power_cell]], 2
[[coolant_fluid]] · **Power:** draws 10

Each projector adds **18,000 station shield** on top of the base 12,000, and projectors
stack. It draws the most power of any level-1 defense, so check your power supply first.
When the cells run out the projector goes cold and the shield drops back to the base
value. It upgrades to [[shield_bastion]]. Our two took the shield from 12,000 to 48,000
(*measured* 2026-11-09).

### Battery

[[capacitor_bank]] · **Build:** 500,000 cr + 1,000 [[steel_plate]] + 600 [[power_cell]] ·
120 ticks · **Upkeep:** 1 [[power_cell]]

Stores charge (30 capacity) so shields and guns keep firing when a fight draws more than
your generators supply. [[battery_bank]] has the same stats but is not buildable at a
player station; build the Capacitor Bank. It upgrades to [[buffer_array]] (75) and
[[cryo_capacitor_vault]]. *Not yet built at Conjunction Junction.*

### Armor plating

[[reinforced_plating]] · **Build:** 700,000 cr + 2,000 [[steel_plate]] + 240
[[armor_plate]] · 180 ticks · **Upkeep:** 1 [[armor_plate]] · **Power:** none

Armor cuts each hit to the hull by its amount, and the plating repairs itself after
combat. The first raised `get_base` **hull from 60,000 to 85,000 and armor from 15 to 60**,
and the second to 110,000 and 105 (*measured* 2026-11-08 and 11-09). Repairs also use
[[armor_plate]].

### Fire control

[[fire_control_center]] · **Build:** 1,200,000 cr + 900 [[steel_plate]] + 300
[[circuit_board]] + 80 [[superconductor]] + 60 [[targeting_computer]] · 220 ticks ·
**Upkeep:** 2 [[circuit_board]] · **Power:** none

Improves the guns' accuracy (*player-reported*); `get_base` shows no new number for it.

**Not yet measured:** how much ammunition a fight uses; what fire control changes in
numbers; whether defenses draw power only in combat; shield and battery behaviour under fire;
how fast a wrecked station repairs. We still have no battery storage ([[capacitor_bank]]).

## Tourism

**What one venue earns (*measured*).** Conjunction Junction has a single venue, a
[[rec_lounge]] (2 leisure points, 0 dining), built 2026-11-08 together with a
[[transit_lounge]]. From the hourly `tourism_revenue` readings:

| Day (UTC) | Tourism revenue | Leisure points |
|---|---|---|
| 2026-11-10 | 93,283 | 2 |
| 2026-11-11 | 98,017 | 2 |
| 2026-11-12 | 101,111 | 2 |
| 2026-11-14 | 90,368 | 2 |
| 2026-11-15 | 95,512 | 2 |
| 2026-11-16 | 91,921 | 2 |
| 2026-11-17 | 91,005 | 2 |
| 2026-11-18 | 70,521 | 2 |
| 2026-11-19, first 22 h | 43,216 | **1** |

(2026-11-13 is left out: readings were missing for part of the day.) About
**90,000–100,000 cr a day** from a 150,000 cr venue, against upkeep of 2
[[purified_water]], 1 [[crimson_iron_rations]], 1 [[biogas_fizz]] and 1 [[station_seltzer]] a
cycle, about 8,000–9,000 cr a day at market prices. It paid for itself in under two days.
The lifetime counter passed 994,000 on 2026-11-19.

⚠ **A starved venue loses points, and income with them.** Around 01:00 UTC on 2026-11-19
leisure points fell from 2 to 1, and hourly revenue fell from about 4,000 to about 1,700 cr.
Faction storage then held no [[biogas_fizz]] or [[station_seltzer]] (*measured*). The Rec
Lounge is in the `infrastructure` category, so it also counts toward station condition.
Stock venue upkeep like any other.

Food and leisure venues are infrastructure a player station can build. Each one adds
**dining points** or **leisure points** to the station, and `get_base` reports those along
with a lifetime **`tourism_revenue`** in credits (the play_as client prints them as a
`Tourism:` line). Stations we have docked at reported dining and leisure points from 2 to 10.

| Venue type | Level 1 (150,000 cr) | Higher levels |
|---|---|---|
| Dining | [[dockside_diner]], [[slice_deck]], [[sunrise_griddle]] (2 points each) | [[grazer_grill]], [[stellar_bistro]] (4), [[the_tide_line]] (5), [[the_golden_table]] (7), [[the_leviathan_table]] (10) |
| Leisure | [[frontier_cantina]], [[rec_lounge]] (2 points each) | [[zero_g_lounge_bar]] (4), [[orbital_spa_resort_deck]] (7), [[grand_hotel_resort]] (9) |

⚠ **Venues eat food and drink.** The catalog marks every venue `tourism_upkeep`, and the
upkeep lists are long: the Dockside Diner alone takes seven different items a cycle
([[algae_wafer]], [[crimson_iron_rations]], [[purified_water]], [[frontier_hash]],
[[station_seltzer]], [[sustagel_bowl]], [[vat_protein_loaf]]). Line up the supply first.

### Passenger area: Transit Lounge

[[transit_lounge]] · **Build:** 500,000 cr + 250 [[steel_plate]] + 100 [[circuit_board]] +
100 [[flex_polymer]] · 60 ticks · **Upkeep:** none listed · **Holds:** 20 passengers ·
needs faction storage

The starting passenger area, and what brings visitors to your venues. Faction ships drop
connecting passengers here (`unload_passenger target=lounge`) and other members fly them
onward (`load_passenger` picks them up alongside the platform queue). Fares and fare
deadlines carry over, and whoever completes the delivery collects the full fare. While
they wait, layover passengers spend a little at the station's dining and leisure venues.
The departures board warns the faction when a passenger is about to miss a connection;
one whose fare deadline runs out mid-layover walks out to the public pickup queue and the
fare is lost (catalog description, *doc-quoted*).

It upgrades to [[transit_terminal]] (2,500,000 cr, 60 passengers, +180 ticks on each
connecting passenger's fare deadline) and [[transit_concourse]] (9,000,000 cr, 150
passengers, +360 ticks). The Obsidian Well runs a Transit Concourse. Conjunction Junction
has had the level-1 lounge since 2026-11-08. It is in the `faction` category, so it doesn't
count toward condition. We haven't yet routed passengers through it on purpose.

**The reference build: The Obsidian Well** (Busy Being Dead, Arneb). It runs **one of
every venue** a player station can build: all eight dining venues and all five leisure
venues, every one with its upkeep met. Its public listing
(`/api/stations/cca9e51e6eaf8dada77f698ccc4a09c7`, 2026-11-08) shows **22 dining and 16
leisure points** and a lifetime `tourism_revenue` of **72,628,846 cr**, condition
`thriving`.

Those points are less than the venues' catalog points added up (36 dining, 24 leisure), so
venues don't simply add their points together. The 22 dining points equal the three best
dining venues (10 + 7 + 5), but the leisure total doesn't follow the same pattern, so the
rule is still unknown.

**Not yet measured:** where tourism revenue comes from and whether it reaches the treasury;
whether a second venue adds revenue in proportion to its points; how `tourism_upkeep` scales
with visitors; how a station's venues combine into its dining and leisure points; what those
points do beyond revenue.

## Where the official docs are wrong

- **What a station comes with.** The factions guide says market, refuel, repair, shipyard,
  crafting, power and life support are included. A fresh station has faction storage only,
  with 0 power, 0 life support and no services (*measured / player-reported*).
- **Founding command.** base-builder says `facility action=found_station`; what works is
  `build_base` (*measured*).
- **Storage capacity units.** base-builder lists faction storage in total items (500 → 50,000);
  the factions guide lists per item type (100k → 500k). The station's 500k is per item type
  (*player-reported*).
- **Fuel storage.** The [[faction_fuel_bunker]] is refused at your own station; the server
  points you to the [[fuel_tank_expansion]] instead (*measured*).
- **"Build a fuel tank expansion first" right after the dock finishes.** For up to about
  17 minutes after a [[refueling_dock]] completes, fuel producers and fuel deposits are refused
  with `no_fuel_bunker`, naming the [[fuel_tank_expansion]]. It is a server timing bug
  (developer-confirmed); the dock's own tank is enough, so retry later (*measured*).
- **`fuel_depot` is not yours to build.** It is the empire-station fuel facility; at your own
  station the refuel facility is the [[refueling_dock]] (developer-confirmed).

## Not yet measured

- Real upkeep consumption per cycle (catalog figures are shown above until we have it; the
  cycle length itself is settled at about 3,000 ticks).
- How fast a `critical` station recovers once its upkeep is stocked.
- Defense and tourism: see their sections above.
- Exactly how [[trade_authenticator]] upkeep scales with trades.
- What `set_toll` and `set_gate_access` do.
- Whether facility upkeep can draw from a storage bucket.
- Whether unpaid labor (an empty treasury) degrades a facility or the station's condition.
- How service pools ([[medical_supplies]], [[protein_rations]]) draw down, and on what cycle.
