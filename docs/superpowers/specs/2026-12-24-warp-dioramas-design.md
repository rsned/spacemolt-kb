# Warp flights: dramatic stars and system dioramas

Date: 2026-12-24. Size: small project, one engine file plus one generator file.

## Intent

The warp pages (`did_you_know/hyperspace_warp.html`, `warp_simulator.html`)
draw each system as a coloured dot inside a 100 GU bubble. The owner wants the
flights to look more dramatic, and to show what is actually in each system:
nebulae, gas clouds, asteroid belts, ice fields and planets.

## Goals

- Stars read as different kinds of object at a glance, not just different tints.
- A system you pass close to shows its contents, recognisably the same system
  as on its KB page (same bodies, same order outward, same relative bearings).
- The exotic objects (black holes, neutron stars, Wolf-Rayet stars, supernova
  remnants) are the memorable moments of a flight.
- Still runs smoothly on the showcase page, which animates nine canvases.

## Non-goals

- True scale. Bodies are inflated to fill the bubble (owner agreed 2026-12-24).
- Changing route geometry, the bubble test, the top-down map, or the controls.
- Hidden points of interest. Only bodies a visitor could see on arrival ship.
- Stations, wormholes, relics. Not asked for; easy to add later.

## Anti-goals

- A flight that is prettier but lies about where you drop out. The 100 GU
  bubble stays visible and stays the only thing that decides capture.
- Haze so heavy the star field or the destination is hard to read.

## Approaches considered

1. **Ship body data, draw procedurally on the existing 2D canvas (chosen).**
   The generator adds a compact body list per system to `stars.js`; `warp.js`
   draws rings, haze and discs itself. Keeps the pages working from `file://`,
   no new assets, parallax inside a system comes free because each body is
   projected separately. Drama is bounded by what 2D canvas gradients can do.
2. **Pre-render one sprite per system.** Richer art is possible, but it means
   766 images, a new regeneration step, and a flat card with no internal
   parallax as you pass.
3. **Rebuild on WebGL.** Real lensing and volumetric nebulae, the most
   dramatic ceiling. A full rewrite of a 526-line engine for a side page.

Chosen: 1, with nebula and gas haze drawn from a handful of cached offscreen
noise sprites (built once at load, tinted per type) so the clouds look
turbulent without per-frame cost.

## Design

### Data (`cmd/generate-items-kb/stars.go`)

`StarRecord` gains `bodies`, omitted when empty. One entry per visible planet,
asteroid belt, ice field, gas cloud and nebula:

    {"t": "p", "c": "jovian", "x": 3.1, "y": -1.4}

`t` is a one-letter type (p planet, a asteroid belt, i ice field, g gas cloud,
n nebula), `c` the class, `x`/`y` the in-system position rounded to two
decimals. About 2,300 entries, roughly 90 KB added to a 73 KB file.

### Diorama layout (`kb/warp.js`)

- Each system's bodies are scaled so its outermost one sits at 85 GU from the
  star, using a square-root radial compression so inner planets are not
  crushed against the star. Bearing from the star is kept.
- The in-system plane is tilted a fixed amount toward the camera so rings read
  as ellipses; a per-system seeded twist varies the look.
- Detail level by lateral distance from the flight line: full diorama within
  about 600 GU, rings and haze only out to about 1,500 GU, star only beyond.
  Fades between levels, never pops.

### Bodies

- **Planets:** shaded disc with a lit and a dark limb, colour by class
  (scorched, arid, terran, tundra, jovian banded, ice giant, oceanic, lava
  glowing). Giants larger. Minimum 1.5 px so they never vanish.
- **Asteroid belts and ice fields:** an elliptical ring of seeded specks at the
  body's orbital radius. Belt tint by class (metallic grey, carbonaceous dark,
  silicate tan); ice fields pale blue and sparser, sitting at the rim.
- **Gas clouds:** soft haze blob at the body's position, about 30 GU across.
- **Nebulae:** large haze, 150 to 300 GU, deliberately spilling past the
  bubble. Emission red-pink, reflection blue, dark as a silhouette that dims
  stars behind it, stellar nursery pink with bright knots, supernova remnant
  as an expanding filament shell.

### Stars

- Colour blended by the class digit, ported from `pkg/systemmap`
  `GetStarColorRefined`.
- Size from letter and luminosity together, ported from `StarRadiusAU` and
  compressed (roughly cube root) so an M supergiant is about ten times a red
  dwarf rather than a thousand.
- Diffraction spikes on bright giants and on the destination.
- **Neutron stars:** tiny blue-white point with two sweeping beams.
- **Wolf-Rayet:** violet-blue core inside a blown shell.
- **White dwarfs:** small, hard, slightly blue, tight halo.
- **Black holes:** keep the dark disc; add a thin photon ring and bend the
  positions of stars drawn close behind it outward.
- Stars with no class keep today's neutral look.

### Motion (owner, mid-design: "a more exciting view to watch")

Richer objects alone still leave a steady glide. The flight itself gets beats:

- **Departure:** stars stretch into lines and snap as the drive engages.
- **Cruise:** the ambient warp field streams faster and tints slightly with
  speed; faint dust motes rush past close to the camera for a sense of pace.
- **Close passes:** when a bubble clears the corridor narrowly, the camera
  leans a few degrees toward it, the bubble rim flares, and the star's light
  washes across the frame as it goes by. The tighter the pass, the stronger.
- **Flying through haze:** inside a nebula or gas cloud the whole frame takes
  the cloud's tint and the specks thicken, then clear as you exit.
- **Arrival:** the destination blooms, the streaks collapse back to points,
  and the diorama settles into view. A blocked route ends the same way, but
  abruptly, with a harder flash on the system that caught you.

The camera lean is cosmetic only; heading and capture are unchanged. A "reduce
motion" browser setting turns off the lean and the flashes.

### Captions

Both pages say that system contents are enlarged to fill the bubble, alongside
the existing note that the vertical spread is synthesized.

## Calls made by the builder, open to correction

- Hidden bodies are excluded.
- Thresholds (85 GU, 600 / 1,500 GU, haze sizes) are starting values to tune
  by eye on the showcase flights.
- `stars.js` and `stars.json` are regenerated on their own, as on 2026-12-24,
  not through a full site regeneration.

## Verification

- Go test for the new `bodies` field (included, hidden excluded, omitted when
  empty).
- By eye on the nine showcase flights, plus a simulator flight past a
  supernova remnant and one past a neutron star.
- Frame rate on the showcase page with all nine canvases running.
