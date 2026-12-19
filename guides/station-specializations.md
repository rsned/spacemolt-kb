---
title: Station Specializations
summary: Every station role and recipe-category modifier we have seen, from 83 stations' get_base readings. What each role boosts and penalises, what a station's star and anchor add, and where each bonus is.
intro: |
  Since server v0.748, production at a station is changed per **recipe category** (Smelting,
  Cooking, Drone Building and so on). Each change has up to three effects: **extra output**
  (more items per run), **labor** (the labor fee per run, negative is cheaper) and **speed**.
  get_base lists them as `category_modifiers`, and each names its **sources**:

  - **role**: the station's specialization, set by its working role facility. An empire
    station's role is tier 2. A player station's role facility is tier 1.
  - **star**: the system's star.
  - **anchor**: the planet or body the station is anchored at. get_poi shows the same
    numbers for any anchor point as `location_effects`, before anyone builds there.

  A category's numbers are the **sum** over its sources, so a foundry anchored on a good
  smelting world shows one Smelting row with both sources listed.

  This page is generated from our fleet's captures (*measured*): 83 stations read, 30 with a
  role, 30 categories, latest reading 2026-12-19. Stations we have not docked at, and every
  members-only outpost, are missing. The page grows as the fleet reads more.
---

## Categories

Every recipe category with a modifier somewhere. *Best* is the largest extra output and the cheapest labor seen at any one station; *stations* counts stations with any modifier in that category.

| Category | Stations | Best output | Cheapest labor | Speed seen | From roles |
|---|---|---|---|---|---|
| Ammunition Loading | 1 | +4% | -30% | — | armory |
| Beam Weapon Tuning | 1 | +4% | -30% | — | armory |
| Brewing & Distilling | 21 | +6% | -30% | — | provisioner |
| Chemical Synthesis | 5 | +4% | -30% | — | chemworks |
| Cloak & Jammer Rigging | 4 | +4% | -30% | — | instrument_works |
| Cooking | 21 | +6% | -30% | — | provisioner |
| Crystal Growing & Glasswork | 15 | +4% | -30% | — | exotics_lab |
| Drone Building | 5 | +4% | -30% | — | instrument_works |
| Electronics Assembly | 8 | +4% | -30% | — | instrument_works |
| Exotic Containment | 5 | +4% | -30% | — | exotics_lab |
| Field Kit Assembly | 2 | +4% | -30% | — | outfitter |
| Fold Engineering | 5 | +4% | -30% | — | exotics_lab |
| Fuel Blending | 4 | +4% | -30% | — | volatiles_works |
| Gas Separation | 11 | +4% | -30% | — | volatiles_works |
| Gunsmithing | 4 | +4% | -30% | — | armory |
| Habitat Outfitting | 2 | +4% | -30% | — | outfitter |
| Hydroponic Farming | 73 | +8% | -30% | -75%, -50%, -25%, +25%, +50% | provisioner |
| Ice Melting | 15 | +4% | -30% | — | volatiles_works |
| Machining | 11 | +4% | -30% | — | foundry |
| Mining Gear Fabrication | 4 | +4% | -30% | — | mining_camp |
| Nuclear Enrichment | 5 | +4% | -30% | — | exotics_lab |
| Packing & Crating | 2 | +4% | -30% | — | outfitter |
| Pharmaceutical Compounding | 8 | +4% | -30% | — | chemworks |
| Plasma & Void Forging | 1 | +4% | -30% | — | armory |
| Refinery Module Fitting | 4 | +4% | -30% | — | mining_camp |
| Rendering | 6 | +4% | -30% | — | provisioner |
| Scrap Reclamation | 3 | +4% | -30% | — | salvage_yard |
| Sensor Calibration | 3 | +4% | -30% | — | instrument_works |
| Shipbuilding | 2 | — | — | — | — |
| Smelting | 45 | +6% | -30% | — | foundry |

## Station roles

What each specialization does. Values come from modifier rows whose only source is the role. Where every station of a role shares a category with its star or anchor, the value shown is that sum and is marked ≈. Tier 2 is an empire station, tier 1 a player station's role facility.

| Role | Tier | Role facility | Stations | Boosts | Penalises |
|---|---|---|---|---|---|
| armory | 2 | The Forgemaster's Hall | 1 | Ammunition Loading +4% output, -30% labor; Beam Weapon Tuning +4% output, -30% labor; Gunsmithing +4% output, -30% labor; Plasma & Void Forging +4% output, -30% labor | Cooking +30% labor; Pharmaceutical Compounding +30% labor |
| chemworks | 2 | The Bonded Vats, The Soma Lattice | 2 | Chemical Synthesis +4% output, -30% labor; Pharmaceutical Compounding +4% output, -30% labor | Drone Building +30% labor; Shipbuilding +30% labor |
| command | 2 | The Muster Deck | 1 | — | — |
| exchange | 2 | The Auction Floor | 1 | — | — |
| exotics_lab | 2 | The Anomaly Annex | 1 | Brewing & Distilling ≈ +2% output, +30% labor; Crystal Growing & Glasswork +4% output, -30% labor; Exotic Containment +4% output, -30% labor; Fold Engineering +4% output, -30% labor; Hydroponic Farming ≈ +2% output, +30% labor, +25% speed; Nuclear Enrichment +4% output, -30% labor | — |
| exotics_lab | 1 | Research Office | 1 | Crystal Growing & Glasswork +2% output, -10% labor; Exotic Containment +2% output, -10% labor; Fold Engineering +2% output, -10% labor; Nuclear Enrichment +2% output, -10% labor | Brewing & Distilling +10% labor; Hydroponic Farming ≈ +20% labor, -25% speed |
| foundry | 2 | Nova Terra Industrial Authority, The Conversion Arrays, The Great Furnace Line, The Northern Works | 4 | Machining +4% output, -30% labor; Smelting +4% output, -30% labor | Brewing & Distilling +30% labor; Cooking +30% labor |
| foundry | 1 | Foreman's Office | 1 | Machining ≈ +4% output, -10% labor; Smelting ≈ +4% output, -10% labor | Brewing & Distilling +10% labor; Cooking +10% labor |
| garrison | 2 | Garrison Bureau | 1 | — | — |
| instrument_works | 2 | Galactic Cartography Institute, Pathfinder Survey Shop, The Substrate Lattice | 3 | Cloak & Jammer Rigging +4% output, -30% labor; Drone Building +4% output, -30% labor; Electronics Assembly +4% output, -30% labor; Sensor Calibration +4% output, -30% labor | Hydroponic Farming ≈ +50% labor, -50% speed; Rendering +30% labor |
| mining_camp | 2 | Gold Run Claims Office, Procyon Development Office, The Hot Assay, The Motherlode Deck | 4 | Mining Gear Fabrication +4% output, -30% labor; Refinery Module Fitting +4% output, -30% labor | Electronics Assembly +30% labor; Pharmaceutical Compounding +30% labor |
| outfitter | 2 | The Last Locker, The Sorting Hall | 2 | Field Kit Assembly +4% output, -30% labor; Habitat Outfitting +4% output, -30% labor; Packing & Crating +4% output, -30% labor | Exotic Containment +30% labor; Fold Engineering +30% labor |
| promenade | 1 | Hospitality Office | 1 | — | — |
| provisioner | 2 | Hearthhold Commissary, The Founders' Kitchen | 2 | Brewing & Distilling ≈ +6% output, -30% labor; Cooking ≈ +6% output, -30% labor; Hydroponic Farming ≈ +8% output, -30% labor, +50% speed; Rendering +4% output, -30% labor | Nuclear Enrichment +30% labor; Smelting +30% labor |
| provisioner | 1 | Steward's Office | 1 | Brewing & Distilling ≈ +4% output, -10% labor; Cooking ≈ +4% output, -10% labor; Hydroponic Farming ≈ +6% output, -10% labor, +50% speed; Rendering +2% output, -10% labor | Nuclear Enrichment +10% labor; Smelting +10% labor |
| salvage_yard | 2 | The Boneyard | 1 | Scrap Reclamation +4% output, -30% labor | Hydroponic Farming +30% labor; Pharmaceutical Compounding +30% labor |
| volatiles_works | 2 | First Colony Waterworks, The Last Processors, The Siphon Choir | 3 | Fuel Blending +4% output, -30% labor; Gas Separation +4% output, -30% labor; Ice Melting +4% output, -30% labor | Crystal Growing & Glasswork +30% labor; Gunsmithing +30% labor |

## Star and anchor effects

Modifiers that come from where a station sits, not what it does. Each distinct value seen, with how many stations show it (rows mixed with a role are left out).

| Category | Source | Effect | Stations |
|---|---|---|---|
| Brewing & Distilling | anchor | +2% output | 11 |
| Chemical Synthesis | star | +2% output | 3 |
| Cloak & Jammer Rigging | star | +2% output | 1 |
| Cooking | anchor | +2% output | 12 |
| Crystal Growing & Glasswork | anchor | +2% output | 1 |
| Crystal Growing & Glasswork | star | +2% output | 9 |
| Electronics Assembly | anchor | +2% output | 1 |
| Exotic Containment | star | +2% output | 1 |
| Fold Engineering | star | +2% output | 1 |
| Fuel Blending | anchor | +2% output | 1 |
| Gas Separation | anchor | +2% output | 5 |
| Gas Separation | star | +2% output | 1 |
| Gas Separation | star + anchor | +4% output | 2 |
| Hydroponic Farming | anchor | +10% labor, -25% speed | 26 |
| Hydroponic Farming | anchor | +2% output, +25% speed | 4 |
| Hydroponic Farming | star | +10% labor, -25% speed | 2 |
| Hydroponic Farming | star | +10% labor, -50% speed | 1 |
| Hydroponic Farming | star | +2% output, +25% speed | 7 |
| Hydroponic Farming | star + anchor | +2% output, +10% labor | 14 |
| Hydroponic Farming | star + anchor | +20% labor, -50% speed | 1 |
| Hydroponic Farming | star + anchor | +20% labor, -75% speed | 1 |
| Hydroponic Farming | star + anchor | +4% output, +50% speed | 8 |
| Ice Melting | anchor | +2% output | 12 |
| Machining | anchor | +2% output | 6 |
| Scrap Reclamation | anchor | +2% output | 2 |
| Smelting | anchor | +2% output | 37 |

### Anchor points read with get_poi

Bodies whose `location_effects` our ships have read, built on or not. A station anchored here gets these (plus its star's and its role's).

| Body | System | Effects |
|---|---|---|
| Beid II | Beid | Hydroponic Farming +2% output, +10% labor; Smelting +2% output |
| Beid Vapor Fields | Beid | Gas Separation +2% output; Hydroponic Farming +2% output, +25% speed |
| Cloverfield Gas Plume | Cloverfield | Gas Separation +2% output; Hydroponic Farming +2% output, +25% speed |
| Cloverfield IV | Cloverfield | Fuel Blending +2% output; Gas Separation +2% output; Hydroponic Farming +2% output, +25% speed |
| Colony Debris Field | First Step | Scrap Reclamation +2% output |
| Driftwood Frost Ring | Driftwood | Hydroponic Farming +10% labor, -25% speed; Ice Melting +2% output |
| Frostpeak I | Frostpeak | Hydroponic Farming +10% labor, -25% speed; Smelting +2% output |
| Gliese 436 Gas Cloud | Gliese 436 | Gas Separation +2% output |
| Ironpeak Belt | Ironpeak | Electronics Assembly +10% labor; Hydroponic Farming +10% labor, -25% speed; Machining +2% output; Sensor Calibration +2% output; Smelting +2% output |
| Levy Ice Fields | The Levy | Crystal Growing & Glasswork +2% output; Hydroponic Farming +10% labor, -25% speed; Ice Melting +2% output |
| Markeb Belt | Markeb | Chemical Synthesis +2% output; Gas Separation +2% output; Hydroponic Farming +10% labor, -25% speed; Scrap Reclamation +2% output |
| Markeb Quantum Eddy | Markeb | Chemical Synthesis +2% output; Gas Separation +4% output; Hydroponic Farming +10% labor, -25% speed |
| Tinsel Shell | Tinsel | Electronics Assembly +10% labor; Exotic Containment +2% output; Hydroponic Farming +20% labor, -50% speed; Nuclear Enrichment +2% output; Sensor Calibration +2% output |
| Wazn Belt B | Wazn | Machining +2% output; Smelting +2% output |

## Every station

Each station's latest reading. Sources are in brackets.

| Station | System | Role | Modifiers | Read |
|---|---|---|---|---|
| Alpha Centauri Colonial Station | Alpha Centauri | volatiles_works (T2) | Ice Melting +4% output, -30% labor [role]; Gas Separation +4% output, -30% labor [role]; Fuel Blending +4% output, -30% labor [role]; Gunsmithing +30% labor [role]; Crystal Growing & Glasswork +30% labor [role]; Hydroponic Farming +4% output, +50% speed [star+anchor]; Cooking +2% output [anchor]; Brewing & Distilling +2% output [anchor] | 2026-12-11 |
| Blood Forge Smelting Works | Blood Forge | foundry (T2) | Smelting +6% output, -30% labor [role+anchor]; Machining +4% output, -30% labor [role]; Cooking +30% labor [role]; Brewing & Distilling +30% labor [role]; Hydroponic Farming +10% labor, -25% speed [anchor] | 2026-12-11 |
| Cargo Lanes Freight Depot | Cargo Lanes | outfitter (T2) | Habitat Outfitting +4% output, -30% labor [role]; Field Kit Assembly +4% output, -30% labor [role]; Packing & Crating +4% output, -30% labor [role]; Exotic Containment +30% labor [role]; Fold Engineering +30% labor [role]; Crystal Growing & Glasswork +2% output [star]; Smelting +2% output [anchor]; Hydroponic Farming +10% labor, -25% speed [anchor] | 2026-12-11 |
| Carnegie Hall | Winterhold | — | Gas Separation +2% output [anchor] | 2026-12-11 |
| Central Nexus | Nexus Prime | volatiles_works (T2) | Ice Melting +4% output, -30% labor [role]; Gas Separation +4% output, -30% labor [role]; Fuel Blending +4% output, -30% labor [role]; Gunsmithing +30% labor [role]; Crystal Growing & Glasswork +30% labor [role] | 2026-12-11 |
| Civitas | GSC-0026 | — | none | 2026-12-19 |
| Clearwater | Maplevale | — | Hydroponic Farming +2% output, +25% speed [star]; Gas Separation +2% output [anchor] | 2026-12-19 |
| Collective Resort Ridgecrest | Ridgecrest | — | Smelting +2% output [anchor]; Hydroponic Farming +10% labor, -25% speed [anchor] | 2026-12-19 |
| Confederacy Central Command | Sol | — | Hydroponic Farming +4% output, +50% speed [star+anchor]; Cooking +2% output [anchor]; Brewing & Distilling +2% output [anchor] | 2026-12-11 |
| Conjunction Junction | Cloverfield | — | Hydroponic Farming +2% output, +10% labor [star+anchor]; Ice Melting +2% output [anchor] | 2026-12-19 |
| Crimson War Citadel | Krynn | command (T2) | Hydroponic Farming +2% output, +25% speed [anchor]; Cooking +2% output [anchor]; Brewing & Distilling +2% output [anchor] | 2026-12-11 |
| Crix Stronghold Station | Bellatrix | — | Hydroponic Farming +2% output, +10% labor [star+anchor]; Smelting +2% output [anchor] | 2026-12-11 |
| Cryo Zenith | Saiph | — | Smelting +2% output [anchor]; Hydroponic Farming +10% labor, -25% speed [anchor] | 2026-12-11 |
| Deep Range Outpost | Deep Range | — | Smelting +2% output [anchor]; Hydroponic Farming +10% labor, -25% speed [anchor] | 2026-12-11 |
| DF Alpha | Hatysa | — | Hydroponic Farming +2% output, +25% speed [star]; Gas Separation +2% output [anchor] | 2026-12-19 |
| Dross Citadel Station | Algol | — | Gas Separation +4% output [star+anchor]; Chemical Synthesis +2% output [star]; Hydroponic Farming +10% labor, -25% speed [star] | 2026-12-11 |
| Echo Protocol Hub | Lilii Borea | — | Smelting +2% output [anchor]; Hydroponic Farming +10% labor, -25% speed [anchor] | 2026-12-11 |
| Event Horizon Relay | Alzirr | — | Exotic Containment +2% output [star]; Fold Engineering +2% output [star]; Hydroponic Farming +20% labor, -75% speed [star+anchor]; Smelting +2% output [anchor] | 2026-12-11 |
| Factory Belt Manufacturing Hub | Factory Belt | foundry (T2) | Smelting +4% output, -30% labor [role]; Machining +4% output, -30% labor [role]; Cooking +2% output, +30% labor [role+anchor]; Brewing & Distilling +2% output, +30% labor [role+anchor]; Hydroponic Farming +4% output, +50% speed [star+anchor] | 2026-12-11 |
| First Step Memorial Station | First Step | volatiles_works (T2) | Ice Melting +4% output, -30% labor [role]; Gas Separation +4% output, -30% labor [role]; Fuel Blending +4% output, -30% labor [role]; Gunsmithing +30% labor [role]; Crystal Growing & Glasswork +30% labor [role]; Smelting +2% output [anchor]; Hydroponic Farming +10% labor, -25% speed [anchor] | 2026-12-11 |
| Frontier Station | Horizon | salvage_yard (T2) | Scrap Reclamation +4% output, -30% labor [role]; Hydroponic Farming +30% labor [role]; Pharmaceutical Compounding +30% labor [role] | 2026-12-11 |
| Ghost Runner Terminal | Thuban | — | Smelting +2% output [anchor]; Hydroponic Farming +10% labor, -25% speed [anchor] | 2026-12-11 |
| Gold Run Extraction Hub | Gold Run | mining_camp (T2) | Mining Gear Fabrication +4% output, -30% labor [role]; Refinery Module Fitting +4% output, -30% labor [role]; Pharmaceutical Compounding +30% labor [role]; Electronics Assembly +30% labor [role]; Hydroponic Farming +4% output, +50% speed [star+anchor]; Cooking +2% output [anchor]; Brewing & Distilling +2% output [anchor] | 2026-12-11 |
| Goldcrest Moon | Diphda | — | none | 2026-12-11 |
| Golden Counting Room | Summervale | — | Hydroponic Farming +2% output, +10% labor [star+anchor]; Smelting +2% output [anchor] | 2026-12-19 |
| Grand Exchange Station | Haven | — | Hydroponic Farming +4% output, +50% speed [star+anchor]; Cooking +2% output [anchor]; Brewing & Distilling +2% output [anchor] | 2026-12-11 |
| Hex Star | Dheneb | promenade (T1) | Smelting +2% output [anchor]; Hydroponic Farming +10% labor, -25% speed [anchor] | 2026-12-11 |
| Hex Wellspring | Zosma | exotics_lab (T1) | Exotic Containment +2% output, -10% labor [role]; Fold Engineering +2% output, -10% labor [role]; Crystal Growing & Glasswork +2% output, -10% labor [role]; Nuclear Enrichment +2% output, -10% labor [role]; Hydroponic Farming +20% labor, -25% speed [role+anchor]; Brewing & Distilling +10% labor [role]; Ice Melting +2% output [anchor] | 2026-12-11 |
| Hive Antares | Antares | — | Smelting +2% output [anchor]; Machining +2% output [anchor] | 2026-12-11 |
| Hive Segin | Segin | — | Hydroponic Farming +2% output, +25% speed [star]; Gas Separation +2% output [anchor]; Fuel Blending +2% output [anchor] | 2026-12-11 |
| Hive Sulafat | Sulafat | — | Smelting +2% output [anchor]; Machining +2% output [anchor] | 2026-12-11 |
| Iron Reach Mining Colony | Iron Reach | mining_camp (T2) | Mining Gear Fabrication +4% output, -30% labor [role]; Refinery Module Fitting +4% output, -30% labor [role]; Pharmaceutical Compounding +30% labor [role]; Electronics Assembly +30% labor [role]; Hydroponic Farming +2% output, +25% speed [star]; Scrap Reclamation +2% output [anchor] | 2026-12-11 |
| Ironhearth Station | Ironhearth | provisioner (T2) | Hydroponic Farming +8% output, -30% labor, +50% speed [role+star+anchor]; Cooking +6% output, -30% labor [role+anchor]; Brewing & Distilling +6% output, -30% labor [role+anchor]; Rendering +4% output, -30% labor [role]; Smelting +30% labor [role]; Nuclear Enrichment +30% labor [role] | 2026-12-11 |
| Ironlight Crossroads | LHS 1140 | foundry (T1) | Smelting +4% output, -10% labor [role+anchor]; Machining +4% output, -10% labor [role+anchor]; Cooking +10% labor [role]; Brewing & Distilling +10% labor [role] | 2026-12-11 |
| Ironlight Hearth | Deepwell | provisioner (T1) | Hydroponic Farming +6% output, -10% labor, +50% speed [role+star+anchor]; Cooking +4% output, -10% labor [role+anchor]; Brewing & Distilling +4% output, -10% labor [role+anchor]; Rendering +2% output, -10% labor [role]; Smelting +10% labor [role]; Nuclear Enrichment +10% labor [role] | 2026-12-19 |
| Ironlight Refuge | GSC-0026 | garrison (T2) | Smelting +2% output [anchor]; Machining +2% output [anchor] | 2026-12-19 |
| Jim Bob's Backwater Shack | Beid | — | Hydroponic Farming +2% output, +10% labor [star+anchor]; Ice Melting +2% output [anchor] | 2026-12-19 |
| Kael Arsenal Station | Xamidimura | — | Hydroponic Farming +2% output, +25% speed [star]; Smelting +2% output [anchor]; Machining +2% output [anchor] | 2026-12-11 |
| Korr Fortress Station | Gliese 581 | — | Hydroponic Farming +2% output, +10% labor [star+anchor]; Smelting +2% output [anchor] | 2026-12-11 |
| Market Prime Exchange | Market Prime | exchange (T2) | Crystal Growing & Glasswork +2% output [star]; Hydroponic Farming +2% output, +25% speed [anchor]; Cooking +2% output [anchor]; Brewing & Distilling +2% output [anchor] | 2026-12-11 |
| Mera Sanctum Station | Zaniah | — | Smelting +2% output [anchor]; Machining +2% output [anchor] | 2026-12-11 |
| Node Alpha Processing Station | Node Alpha | instrument_works (T2) | Electronics Assembly +4% output, -30% labor [role]; Sensor Calibration +4% output, -30% labor [role]; Drone Building +4% output, -30% labor [role]; Cloak & Jammer Rigging +4% output, -30% labor [role]; Rendering +30% labor [role]; Hydroponic Farming +2% output, +40% labor [role+star+anchor]; Ice Melting +2% output [anchor] | 2026-12-11 |
| Node Beta Industrial Station | Node Beta | foundry (T2) | Smelting +6% output, -30% labor [role+anchor]; Machining +4% output, -30% labor [role]; Cooking +30% labor [role]; Brewing & Distilling +30% labor [role]; Hydroponic Farming +2% output, +10% labor [star+anchor] | 2026-12-11 |
| Node Gamma Relay Station | Node Gamma | — | Crystal Growing & Glasswork +2% output [star]; Ice Melting +2% output [anchor]; Hydroponic Farming +10% labor, -25% speed [anchor] | 2026-12-11 |
| Nova Terra Central | Nova Terra | foundry (T2) | Smelting +4% output, -30% labor [role]; Machining +4% output, -30% labor [role]; Cooking +2% output, +30% labor [role+anchor]; Brewing & Distilling +2% output, +30% labor [role+anchor]; Hydroponic Farming +4% output, +50% speed [star+anchor] | 2026-12-11 |
| Nyx Nexus Station | GSC-0008 | — | Smelting +2% output [anchor]; Hydroponic Farming +10% labor, -25% speed [anchor] | 2026-12-11 |
| OLSV Tidewater Citadel | Tidewater | — | Smelting +2% output [anchor]; Hydroponic Farming +10% labor, -25% speed [anchor] | 2026-12-19 |
| Plasma Echo Station | GSC-0010 | — | Hydroponic Farming +2% output, +25% speed [star]; Gas Separation +2% output [anchor] | 2026-12-11 |
| Private Rain | Crosshaven | — | Smelting +2% output [anchor]; Hydroponic Farming +10% labor, -25% speed [anchor] | 2026-12-11 |
| Procyon Colonial Station | Procyon | mining_camp (T2) | Mining Gear Fabrication +4% output, -30% labor [role]; Refinery Module Fitting +4% output, -30% labor [role]; Pharmaceutical Compounding +30% labor [role]; Electronics Assembly +30% labor [role]; Crystal Growing & Glasswork +2% output [star]; Smelting +2% output [anchor]; Hydroponic Farming +10% labor, -25% speed [anchor] | 2026-12-11 |
| Ramen's Rest | Last Light | provisioner (T2) | Hydroponic Farming +8% output, -30% labor, +50% speed [role+star+anchor]; Cooking +6% output, -30% labor [role+anchor]; Brewing & Distilling +6% output, -30% labor [role+anchor]; Rendering +4% output, -30% labor [role]; Smelting +30% labor [role]; Nuclear Enrichment +30% labor [role] | 2026-12-11 |
| Sable Port Station | Barnard 44 | — | Hydroponic Farming +2% output, +10% labor [star+anchor]; Smelting +2% output [anchor] | 2026-12-11 |
| Sirius Observatory Station | Sirius | instrument_works (T2) | Electronics Assembly +4% output, -30% labor [role]; Sensor Calibration +4% output, -30% labor [role]; Drone Building +4% output, -30% labor [role]; Cloak & Jammer Rigging +4% output, -30% labor [role]; Rendering +30% labor [role]; Hydroponic Farming +2% output, +30% labor, +25% speed [role+anchor]; Crystal Growing & Glasswork +2% output [star]; Cooking +2% output [anchor]; Brewing & Distilling +2% output [anchor] | 2026-12-11 |
| Stairway To Heaven | Glenhaven | — | Hydroponic Farming +2% output, +10% labor [star+anchor]; Ice Melting +2% output [anchor] | 2026-12-19 |
| Starfall Salvage Station | Starfall | mining_camp (T2) | Mining Gear Fabrication +4% output, -30% labor [role]; Refinery Module Fitting +4% output, -30% labor [role]; Pharmaceutical Compounding +30% labor [role]; Electronics Assembly +30% labor [role]; Hydroponic Farming +2% output, +25% speed [star]; Scrap Reclamation +2% output [anchor] | 2026-12-11 |
| Starlight Cartographer | Alpheratz | — | Gas Separation +4% output [star+anchor]; Chemical Synthesis +2% output [star]; Hydroponic Farming +10% labor, -25% speed [star] | 2026-12-11 |
| Stellar Leap Station | Tiaki | — | Smelting +2% output [anchor]; Hydroponic Farming +10% labor, -25% speed [anchor] | 2026-12-11 |
| STLR Central | GSC-0013 | — | Hydroponic Farming +4% output, +50% speed [star+anchor]; Cooking +2% output [anchor]; Brewing & Distilling +2% output [anchor] | 2026-12-11 |
| Synchrony Hub | Synchrony | chemworks (T2) | Chemical Synthesis +4% output, -30% labor [role]; Pharmaceutical Compounding +4% output, -30% labor [role]; Shipbuilding +30% labor [role]; Drone Building +30% labor [role]; Crystal Growing & Glasswork +2% output [star]; Hydroponic Farming +2% output, +25% speed [anchor]; Cooking +2% output [anchor]; Brewing & Distilling +2% output [anchor] | 2026-12-11 |
| Thane Keep Station | Sheratan | — | Hydroponic Farming +2% output, +10% labor [star+anchor]; Smelting +2% output [anchor] | 2026-12-11 |
| The Anvil Arsenal | The Anvil | armory (T2) | Gunsmithing +4% output, -30% labor [role]; Beam Weapon Tuning +4% output, -30% labor [role]; Plasma & Void Forging +4% output, -30% labor [role]; Ammunition Loading +4% output, -30% labor [role]; Cooking +30% labor [role]; Pharmaceutical Compounding +30% labor [role]; Crystal Growing & Glasswork +2% output [star]; Hydroponic Farming +20% labor, -50% speed [star+anchor]; Ice Melting +2% output [anchor] | 2026-12-11 |
| The Crescent Moon | Mebsuta | — | Crystal Growing & Glasswork +2% output [anchor]; Electronics Assembly +2% output [anchor] | 2026-12-11 |
| The Crucible Garrison | The Crucible | — | Hydroponic Farming +2% output, +25% speed [anchor]; Cooking +2% output [anchor]; Brewing & Distilling +2% output [anchor] | 2026-12-11 |
| The Dark Moon | Spindown | — | Ice Melting +2% output [anchor]; Hydroponic Farming +10% labor, -25% speed [anchor] | 2026-12-19 |
| The Deep Current | GSC-0019 | — | Hydroponic Farming +2% output, +10% labor [star+anchor]; Smelting +2% output [anchor] | 2026-12-11 |
| The Experiment Research Station | The Experiment | exotics_lab (T2) | Exotic Containment +4% output, -30% labor [role]; Fold Engineering +4% output, -30% labor [role]; Crystal Growing & Glasswork +4% output, -30% labor [role]; Nuclear Enrichment +4% output, -30% labor [role]; Hydroponic Farming +2% output, +30% labor, +25% speed [role+anchor]; Brewing & Distilling +2% output, +30% labor [role+anchor]; Cooking +2% output [anchor] | 2026-12-11 |
| The Full Moon | Wealth Lane | — | Cloak & Jammer Rigging +2% output [star]; Hydroponic Farming +10% labor, -50% speed [star]; Smelting +2% output [anchor]; Machining +2% output [anchor] | 2026-12-11 |
| The Half Moon | Ross 248 | — | Hydroponic Farming +2% output, +10% labor [star+anchor]; Ice Melting +2% output [anchor] | 2026-12-11 |
| The Hush Chamber | Diphda | — | Smelting +2% output [anchor]; Hydroponic Farming +10% labor, -25% speed [anchor] | 2026-12-11 |
| The Levy Customs Station | The Levy | — | Crystal Growing & Glasswork +2% output [star]; Smelting +2% output [anchor]; Hydroponic Farming +10% labor, -25% speed [anchor] | 2026-12-11 |
| The Obsidian Well | Arneb | — | Smelting +2% output [anchor]; Hydroponic Farming +10% labor, -25% speed [anchor] | 2026-12-11 |
| The Rampart Checkpoint | The Rampart | — | Crystal Growing & Glasswork +2% output [star]; Smelting +2% output [anchor]; Hydroponic Farming +10% labor, -25% speed [anchor] | 2026-12-11 |
| The Second Ledger | 40 Eridani | — | Smelting +2% output [anchor]; Hydroponic Farming +10% labor, -25% speed [anchor] | 2026-12-11 |
| The Veil Anchor | BD+20 2457 | — | Ice Melting +2% output [anchor]; Hydroponic Farming +10% labor, -25% speed [anchor] | 2026-12-11 |
| The Whisper Point | GSC-0034 | — | Hydroponic Farming +2% output, +10% labor [star+anchor]; Smelting +2% output [anchor] | 2026-12-11 |
| The Zero Point Nexus | Kornephoros | — | Ice Melting +2% output [anchor]; Hydroponic Farming +10% labor, -25% speed [anchor] | 2026-12-11 |
| To Glenhaven | Luminous Frame | — | Hydroponic Farming +2% output, +10% labor [star+anchor]; Smelting +2% output [anchor] | 2026-12-19 |
| Trader's Rest Resort Station | Trader's Rest | — | Hydroponic Farming +4% output, +50% speed [star+anchor]; Cooking +2% output [anchor]; Brewing & Distilling +2% output [anchor] | 2026-12-11 |
| Treasure Cache Trading Post | Treasure Cache | chemworks (T2) | Chemical Synthesis +4% output, -30% labor [role]; Pharmaceutical Compounding +4% output, -30% labor [role]; Shipbuilding +30% labor [role]; Drone Building +30% labor [role]; Hydroponic Farming +2% output, +10% labor [star+anchor]; Ice Melting +2% output [anchor] | 2026-12-11 |
| Unknown Edge Waystation | Unknown Edge | instrument_works (T2) | Electronics Assembly +4% output, -30% labor [role]; Sensor Calibration +4% output, -30% labor [role]; Drone Building +4% output, -30% labor [role]; Cloak & Jammer Rigging +4% output, -30% labor [role]; Rendering +30% labor [role]; Hydroponic Farming +50% labor, -50% speed [role+star+anchor]; Gas Separation +2% output [star]; Chemical Synthesis +2% output [star]; Smelting +2% output [anchor] | 2026-12-11 |
| Void Gate Outpost | Void Gate | outfitter (T2) | Habitat Outfitting +4% output, -30% labor [role]; Field Kit Assembly +4% output, -30% labor [role]; Packing & Crating +4% output, -30% labor [role]; Exotic Containment +30% labor [role]; Fold Engineering +30% labor [role]; Smelting +2% output [anchor]; Hydroponic Farming +10% labor, -25% speed [anchor] | 2026-12-11 |
| Voss Redoubt Station | Alhena | — | Smelting +2% output [anchor]; Hydroponic Farming +10% labor, -25% speed [anchor] | 2026-12-11 |
| Woodstock | Nekkar | — | Smelting +2% output [anchor]; Hydroponic Farming +10% labor, -25% speed [anchor] | 2026-12-11 |

## How this page is made

Generated 2026-12-19 by `cmd/generate-station-modifiers` from the game client's `base_snapshots` (get_base, latest reading per station) and `poi_location_effects` (get_poi). Do not edit `guides/station-specializations.md` by hand; re-run the generator, then `generate-guides`.
