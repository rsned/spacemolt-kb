# Warp Dioramas Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Make the warp flights dramatic: stars that look like their class, each system's planets, belts, clouds and nebulae drawn inflated inside its 100 GU bubble, and motion beats at departure, close passes and arrival.

**Architecture:** The Go generator adds a compact `bodies` list per system to the star data. `kb/warp.js` stays a dependency-free 2D canvas engine; every visual decision is a pure helper exported for Node tests, and the draw loop only calls them. Nothing new is fetched at run time.

**Tech Stack:** Go 1.24 (`cmd/generate-items-kb`), plain ES5-style JavaScript in an IIFE (`kb/warp.js`), `node --test` (Node 22), canvas 2D.

**Spec:** `docs/superpowers/specs/2026-12-24-warp-dioramas-design.md`

## Global Constraints

- The 100 GU bubble stays visible and is the only thing that decides capture. `buildScene`'s `blockedAt` / `endStar` logic and `MARGIN = 100` do not change.
- Route geometry, the top-down map and the controls do not change.
- Hidden bodies (`SystemPOI.Hidden`) never ship.
- Everything seeded comes from `hashStr(systemId + suffix)`; `Math.random` is allowed only for the ambient field and dust motes.
- `warp.js` keeps working from `file://`, with no imports and no new assets.
- A star record with no `bodies`, no `class`, or an unrecognised class must render as it does today.
- Go: `golangci-lint run ./cmd/generate-items-kb/` adds no findings; `go build ./...` and `go test ./...` pass before each commit.
- JS tests run with `node --test tests/js/warp.test.js`.
- Commit only the files a task names. The working tree has unrelated modified files; never `git add -A`.

## Review Focus

1. **Stale or partial star data** (a cached `stars.js` with no `bodies`, a body with an unknown `t` or `c`): the flight still plays, the unknown body is skipped. Pinned in Task 3.
2. **Degenerate systems** (one body, a body at the star's own position, all bodies at the same radius): no division by zero, nothing drawn at NaN. Pinned in Task 3.
3. **Unrecognised classes** (`NS`, `WR`, `DA`, `DAV`, `""`, `M2Ib`, `O9I`, `K2 III` with a space): each maps to a defined kind, colour and size. Pinned in Task 2.
4. **Nine canvases at once** on the showcase page: frame time stays under 16 ms on the owner's machine with all nine running. Checked in Task 7.
5. **Destination and blocked-end systems**: the destination's diorama is centred (its `z` is 0) and fully visible on arrival; a blocked route still ends at the bubble it hit. Checked in Task 6.

---

### Task 1: Ship body data

**Files:**
- Modify: `cmd/generate-items-kb/stars.go`
- Modify: `cmd/generate-items-kb/main.go` (flag only)
- Test: `cmd/generate-items-kb/stars_test.go`
- Regenerate: `kb/systems/stars.js`, `kb/systems/stars.json`

**Interfaces:**
- Produces: each star record may carry `"bodies":[{"t":"p","c":"jovian","x":3.1,"y":-1.4}, ...]`. `t` is `p` planet, `a` asteroid_belt, `i` ice_field, `g` gas_cloud, `n` nebula. `c` is the POI class, possibly `""`. `x`,`y` are the POI's in-system position rounded to 2 decimals. Order: as in `System.POIs`. Field omitted when empty.

- [ ] **Step 1: Write the failing test** `TestStarRecordsBodies` in `stars_test.go`:

```go
systems := []*System{{ID: "a", Name: "A", POIs: []SystemPOI{
	{Type: "sun", Class: "G2V"},
	{Type: "planet", Class: "jovian", PositionX: 3.104, PositionY: -1.396},
	{Type: "asteroid_belt", Class: "metallic", PositionX: 5},
	{Type: "nebula", Class: "", PositionX: -9, PositionY: 2},
	{Type: "planet", Class: "terran", PositionX: 1, Hidden: true},
	{Type: "station", PositionX: 1},
}}, {ID: "b", Name: "B"}}
recs := starRecords(systems)
// recs[0].Bodies == [{T:"p",C:"jovian",X:3.1,Y:-1.4}, {T:"a",C:"metallic",X:5,Y:0}, {T:"n",C:"",X:-9,Y:2}]
// recs[1].Bodies == nil, and json.Marshal(recs[1]) does not contain "bodies"
```

- [ ] **Step 2:** Run `go test ./cmd/generate-items-kb/ -run TestStarRecordsBodies`. Expected: FAIL, `Bodies` undefined.
- [ ] **Step 3:** Add `type StarBody struct { T, C string; X, Y float64 }` with json tags `t`, `c`, `x`, `y`, the field `Bodies []StarBody` (`json:"bodies,omitempty"`) on `StarRecord`, and `func starBodies(pois []SystemPOI) []StarBody` called from `starRecords`.
- [ ] **Step 4:** Run the test. Expected: PASS.
- [ ] **Step 5:** Add a `-stars-only` bool flag to `main.go`: after `loadSystems`, write `stars.json` and `stars.js` into the systems output directory with the existing `writeStarsJSON` / `writeStarsJS`, log the count, and exit before any other generation. (Until now these two files were regenerated with a throwaway test; this replaces that.)
- [ ] **Step 6:** Run `go run ./cmd/generate-items-kb -stars-only` from the repo root. Expected: both files rewritten, 766 records; `git diff --stat` touches only those two files.
- [ ] **Step 7:** `go build ./... && go test ./cmd/generate-items-kb/ && golangci-lint run ./cmd/generate-items-kb/`. Expected: all clean.
- [ ] **Step 8: Commit** the four source/data files: `warp: ship each system's visible bodies in the star data`.

### Task 2: Star look helpers

**Files:**
- Modify: `kb/warp.js` (pure helpers section and the `api` export)
- Create: `tests/js/warp.test.js`

**Interfaces:**
- Produces, all exported on `Warp`:
  - `parseClass(cls) -> {letter, digit, lum, kind}`. `kind` is one of `star`, `bh`, `ns`, `wr`, `wd`, `unknown`. `digit` is 0-9 or -1. `lum` is `Ia|Ib|I|II|III|IV|V|VI` or `''`.
  - `classToColor(cls) -> '#rrggbb'`, digit-blended.
  - `classToSize(cls) -> number`, relative draw size, red dwarf about 0.7, Sun 1.
  - `starKind(cls) -> string`, shorthand for `parseClass(cls).kind`.
- `centerColor` keeps its current behaviour.

- [ ] **Step 1: Write the failing tests** in `tests/js/warp.test.js` (`const W = require('../../kb/warp.js')`):

```js
test('parseClass', () => {
  assert.deepStrictEqual(W.parseClass('G2V'), {letter: 'G', digit: 2, lum: 'V', kind: 'star'});
  assert.deepStrictEqual(W.parseClass('K2 III'), {letter: 'K', digit: 2, lum: 'III', kind: 'star'});
  assert.strictEqual(W.parseClass('M2Ib').lum, 'Ib');
  assert.strictEqual(W.parseClass('O9I').lum, 'I');
  assert.strictEqual(W.parseClass('BH').kind, 'bh');
  assert.strictEqual(W.parseClass('NS').kind, 'ns');
  assert.strictEqual(W.parseClass('WR').kind, 'wr');
  assert.strictEqual(W.parseClass('DA').kind, 'wd');
  assert.strictEqual(W.parseClass('DAV').kind, 'wd');
  assert.strictEqual(W.parseClass('').kind, 'unknown');
  assert.strictEqual(W.parseClass(undefined).kind, 'unknown');
});
test('colour blends by digit', () => {
  assert.strictEqual(W.classToColor('G5V'), '#fff4a0');           // pure G
  assert.notStrictEqual(W.classToColor('G0V'), W.classToColor('G9V'));
  assert.strictEqual(W.classToColor(''), '#c8ccd8');               // unchanged fallback
  assert.match(W.classToColor('NS'), /^#[0-9a-f]{6}$/);
});
test('size orders by true radius, compressed', () => {
  const s = W.classToSize;
  assert.ok(s('M5V') < s('G2V') && s('G2V') < s('A0V') && s('A0V') < s('K2III'));
  assert.ok(s('K2III') < s('M2Ib') && s('M2Ib') < s('M2Ia'));
  assert.ok(s('M2Ia') / s('M5V') > 6 && s('M2Ia') / s('M5V') < 16);
  assert.ok(s('DA') < s('M5V') && s('NS') < s('DA'));
  assert.strictEqual(s(''), 1);
});
```

- [ ] **Step 2:** Run `node --test tests/js/warp.test.js`. Expected: FAIL, `parseClass` is not a function.
- [ ] **Step 3:** Implement. Port from `pkg/systemmap/stars.go`: the spectral colour table (`spectralTypes`, letters O B A F G K M and the white-dwarf and Wolf-Rayet entries), the blend rule of `GetStarColorRefined` (digit 5 is pure; below 5 blend toward the hotter neighbour by `1 - digit/5`, above toward the cooler by `(digit-5)/5`), and the radius tables of `StarRadiusAU` (`dwarfRadius`, `giantRadius`, `supergiantRadius`, the II ×3, Ia ×1.5, IV ×2 and M-dwarf rules). Size is `cbrt(radiusInSolar)`, with `wd` 0.45, `ns` 0.3, `wr` 1.3, `bh` 2.4, `unknown` 1. Neutron stars use colour `#cfe4ff`.
- [ ] **Step 4:** Run the tests. Expected: PASS. Run `node --test tests/js/` to confirm no other suite broke.
- [ ] **Step 5: Commit** `kb/warp.js`, `tests/js/warp.test.js`: `warp: star colour and size from the full class`.

### Task 3: Diorama layout

**Files:**
- Modify: `kb/warp.js`
- Test: `tests/js/warp.test.js`

**Interfaces:**
- Consumes: `hashStr` (existing).
- Produces:
  - `layoutBodies(star) -> [{t, c, dperp, dz, r, ang, seed}]`. `dperp`,`dz` are view-space offsets in GU from the star, the same convention as `rosetteOffset`. `r` is the laid-out orbital radius in GU, `ang` the in-plane bearing, `seed` an integer from `hashStr(star.id + ':' + index)`. Unknown `t` values are dropped.
  - `detailLevel(absPerp) -> number` in 0..2: 2 at or below 500 GU, falling linearly to 1 at 700, 1 to 1,300, falling to 0 at 1,700.
  - `DIORAMA_R = 85`, `PLANE_TILT = 0.42` (vertical squash of the in-system plane).
  - `buildScene` attaches `bodies: layoutBodies(s)` to every scene star.

- [ ] **Step 1: Write the failing tests:**

```js
const sys = {id: 'x', bodies: [
  {t: 'p', c: 'terran', x: 1, y: 0}, {t: 'p', c: 'jovian', x: 0, y: 4},
  {t: 'a', c: 'metallic', x: -16, y: 0}, {t: 'q', c: '', x: 2, y: 2}]};
test('layout: outermost at DIORAMA_R, order and bearing kept, unknown dropped', () => {
  const b = W.layoutBodies(sys);
  assert.strictEqual(b.length, 3);
  assert.ok(Math.abs(b[2].r - 85) < 1e-9);
  assert.ok(b[0].r < b[1].r && b[1].r < b[2].r);
  assert.ok(Math.abs(b[0].r - 85 * Math.sqrt(1 / 16)) < 1e-9);   // sqrt compression
  assert.ok(Math.abs(b[1].ang - b[0].ang - Math.PI / 2) < 1e-9);  // relative bearing kept
  assert.ok(Math.abs(b[2].dz) <= 85 * W.PLANE_TILT + 1e-9);
});
test('layout is deterministic and survives degenerate input', () => {
  assert.deepStrictEqual(W.layoutBodies(sys), W.layoutBodies(sys));
  assert.deepStrictEqual(W.layoutBodies({id: 'n'}), []);
  for (const bodies of [[{t: 'p', c: '', x: 0, y: 0}], [{t: 'p', c: '', x: 2, y: 0}],
                         [{t: 'p', c: '', x: 2, y: 0}, {t: 'a', c: '', x: 0, y: 2}]]) {
    for (const o of W.layoutBodies({id: 'd', bodies})) {
      assert.ok(Number.isFinite(o.dperp) && Number.isFinite(o.dz) && Number.isFinite(o.r));
    }
  }
});
test('detailLevel', () => {
  assert.strictEqual(W.detailLevel(0), 2); assert.strictEqual(W.detailLevel(600), 1.5);
  assert.strictEqual(W.detailLevel(1000), 1); assert.strictEqual(W.detailLevel(1500), 0.5);
  assert.strictEqual(W.detailLevel(5000), 0);
});
test('buildScene attaches bodies and leaves capture alone', () => {
  const o = {id: 'o', x: 0, y: 0}, d = {id: 'd', x: 1000, y: 0};
  const sc = W.buildScene(o, d, [o, d, Object.assign({x: 500, y: 50}, sys)], {});
  assert.strictEqual(sc.endStar, 'x');
  assert.strictEqual(sc.stars.find(s => s.id === 'x').bodies.length, 3);
});
```

- [ ] **Step 2:** Run. Expected: FAIL, `layoutBodies` is not a function.
- [ ] **Step 3:** Implement. Radius `r = DIORAMA_R * sqrt(d / dMax)` where `d` is the body's distance from the star and `dMax` the largest in the system (a system whose `dMax` is 0 puts every body at `DIORAMA_R / 2`). Bearing `ang = atan2(y, x) + twist`, twist `= (hashStr(id + ':twist') % 360)` degrees. Offsets `dperp = r * cos(ang)`, `dz = r * sin(ang) * PLANE_TILT`.
- [ ] **Step 4:** Run. Expected: PASS.
- [ ] **Step 5: Commit** both files: `warp: lay each system's bodies out inside its bubble`.

### Task 4: Draw the bodies

**Files:**
- Modify: `kb/warp.js` (inside `playWarp`)
- Test: `tests/js/warp.test.js`

**Interfaces:**
- Consumes: scene stars' `bodies` and `detailLevel` (Task 3), `project(perp, z, forward)` (existing).
- Produces:
  - `planetLook(c) -> {color, size, banded, glow}` for the 12 planet classes; unknown class gives `{color: '#9aa3ad', size: 1, banded: false, glow: false}`. `jovian` and `ice_giant` have `size` 2.2 and 1.7 and `banded` true; `lava_world` has `glow` true.
  - `hazeLook(t, c) -> {color, radius, dark, shell}`; `radius` in GU: gas cloud 30, nebula 150 to 300 seeded by the body's `seed`; `dark` true for `nebula/dark`; `shell` true for `nebula/supernova_remnant`. Colours: emission `#ff5a7a`, reflection `#6ea8ff`, molecular_cloud `#8a7a9c`, atmospheric `#9fd8c8`, stellar_nursery `#ff8fb8`, supernova_remnant `#7fe0d0`, dark `#05060d`, anything else `#8f9bb8`.
  - `ringLook(t, c) -> {color, count}`: asteroid belts 90 specks (metallic `#b9bcc4`, carbonaceous `#6b6660`, silicate `#c9b48a`, mixed or unknown `#a39c92`), ice fields 45 specks `#cfe8ff`.

- [ ] **Step 1: Write failing tests** asserting the values listed above for `planetLook('jovian')`, `planetLook('nope')`, `hazeLook('n','dark').dark`, `hazeLook('n','supernova_remnant').shell`, `hazeLook('g','emission').radius === 30`, `ringLook('a','metallic')`, `ringLook('i','kuiper').count === 45`, and that every returned colour matches `/^#[0-9a-f]{6}$/`.
- [ ] **Step 2:** Run. Expected: FAIL.
- [ ] **Step 3:** Implement the three look functions, then the drawing:
  - Build four 128 px offscreen haze sprites once per `playWarp` (seeded value-noise multiplied by a radial falloff, white on transparent). Haze is the sprite drawn with `globalAlpha` and tinted by a same-size `source-atop` fill on a scratch canvas, cached per colour.
  - New pass between the bubble pass and the star pass, for stars with `forward` in range and `detailLevel(|perp|) > 0`: haze first (`lighter`, or `source-over` for dark nebulae so they dim what is behind), then rings as specks on the ellipse of radius `r` (speck angles from the body's `seed`), then, only above detail 1, planets as a filled disc with a `source-atop` darker crescent on the side away from the star.
  - Alpha of each layer is its detail level clamped to 0..1 (`level` for haze and rings, `level - 1` for planets) times the star's existing distance falloff.
  - Planet radius in px is `max(1.5, planetLook.size * 5 * focal / forward)`.
  - A supernova remnant draws as a ring of the sprite at its radius rather than a filled blob.
- [ ] **Step 4:** Run tests. Expected: PASS.
- [ ] **Step 5: Verify by eye.** Serve `kb/` (`python3 -m http.server -d kb 8499`) and open `did_you_know/warp_simulator.html`. Fly Sol → Alpha Centauri (planets and belts on departure), then a route passing a system with a nebula (query the star data for one with `t: 'n'` and pick a neighbour). Expected: bodies fade in near the line, nothing pops, the bubble is still visible, the console is clean.
- [ ] **Step 6: Commit** both files: `warp: draw planets, belts, clouds and nebulae inside each bubble`.

### Task 5: Exotic stars

**Files:**
- Modify: `kb/warp.js`
- Test: `tests/js/warp.test.js`

**Interfaces:**
- Consumes: `starKind`, `classToSize`, `classToColor` (Task 2).
- Produces:
  - `lensOffset(dx, dy, rs) -> [ox, oy]`: screen-space push away from a black hole at the origin for a point at `(dx, dy)` px, where `rs` is the hole's drawn radius. Magnitude `rs*rs*2.5 / max(dist, rs)`, direction radially outward, `[0, 0]` beyond `8 * rs`.
  - `beamAngle(seed, tSeconds) -> radians`: neutron star beam rotation, period 0.7 to 1.6 s chosen by `seed`.
  - `drawStar` takes the star's `kind` and dispatches.

- [ ] **Step 1: Write failing tests:**

```js
test('lensOffset pushes outward and dies off', () => {
  const [ox, oy] = W.lensOffset(30, 0, 10);
  assert.ok(ox > 0 && oy === 0);
  assert.ok(W.lensOffset(15, 0, 10)[0] > ox);
  assert.deepStrictEqual(W.lensOffset(81, 0, 10), [0, 0]);
  assert.ok(Number.isFinite(W.lensOffset(0, 0, 10)[0]));
});
test('beamAngle is periodic per seed', () => {
  const a = W.beamAngle(7, 0), b = W.beamAngle(7, 10);
  assert.ok(Number.isFinite(a) && Number.isFinite(b));
  assert.notStrictEqual(W.beamAngle(7, 0.2), a);
});
```

- [ ] **Step 2:** Run. Expected: FAIL.
- [ ] **Step 3:** Implement the two helpers and the looks:
  - `star` with `classToSize >= 2.5`, and the destination: four diffraction spikes, length 6× the core, alpha 0.5.
  - `ns`: core 0.3 size, tight halo, two opposed beams as thin gradient triangles at `beamAngle`, length 90 GU projected.
  - `wr`: core plus a stroked shell at 45 GU projected, colour from `classToColor`, alpha 0.35, with three seeded brighter arcs.
  - `wd`: hard small core, halo radius 2× instead of 3.6×.
  - `bh`: keep `drawBlackHole`; add a 1.5 px bright ring at 1.5× the horizon. In the star pass, before drawing any other star within `8 * rs` px of a black hole that is nearer the camera, add `lensOffset` to its screen position.
- [ ] **Step 4:** Run tests. Expected: PASS.
- [ ] **Step 5: Verify by eye** in the simulator: TRAPPIST-1 → Alzirr (black hole ring, background stars bow outward), a route to a neutron star and one past a Wolf-Rayet star (pick ids from the star data by class `NS` and `WR`). GSC-0050 → Ironpeak still shows the giant against the dwarf.
- [ ] **Step 6: Commit** both files: `warp: distinct looks for giants, neutron stars, Wolf-Rayet stars and black holes`.

### Task 6: Motion beats

**Files:**
- Modify: `kb/warp.js`
- Test: `tests/js/warp.test.js`

**Interfaces:**
- Consumes: scene stars' `proj`, `perp`, `bodies`; `hazeLook`.
- Produces:
  - `passIntensity(clearanceGU) -> 0..1`: 1 at 0 GU clear of the bubble, 0 at or beyond 60 GU, linear.
  - `phase(t, endProj) -> {depart, arrive}` each 0..1: `depart` falls from 1 to 0 over the first 250 GU; `arrive` rises from 0 to 1 over the last 300 GU.
  - `opts.reduceMotion` (default: `matchMedia('(prefers-reduced-motion: reduce)').matches` when `matchMedia` exists) disables the camera lean and the flashes; tint and streak length stay.

- [ ] **Step 1: Write failing tests:**

```js
test('passIntensity', () => {
  assert.strictEqual(W.passIntensity(0), 1); assert.strictEqual(W.passIntensity(30), 0.5);
  assert.strictEqual(W.passIntensity(60), 0); assert.strictEqual(W.passIntensity(500), 0);
  assert.strictEqual(W.passIntensity(-5), 1);
});
test('phase', () => {
  assert.deepStrictEqual(W.phase(0, 3000), {depart: 1, arrive: 0});
  assert.deepStrictEqual(W.phase(125, 3000), {depart: 0.5, arrive: 0});
  assert.deepStrictEqual(W.phase(2850, 3000), {depart: 0, arrive: 0.5});
  assert.deepStrictEqual(W.phase(3000, 3000), {depart: 0, arrive: 1});
  const short = W.phase(100, 200);                       // route shorter than both ramps
  assert.ok(short.depart >= 0 && short.depart <= 1 && short.arrive >= 0 && short.arrive <= 1);
});
```

- [ ] **Step 2:** Run. Expected: FAIL.
- [ ] **Step 3:** Implement the helpers and wire them into the frame:
  - Streak length multiplier `1 + 3 * depart`; a white frame flash of alpha `0.5 * depart^3` in the first frames.
  - 60 dust motes within 40 GU of the camera, recycled like the ambient field, drawn as short bright streaks.
  - For each star, clearance is `|perp| - 100`. While it is within 250 GU ahead or behind the camera, its `passIntensity` drives: camera roll toward it of up to 4° (applied with `ctx.rotate` about the canvas centre, eased), bubble rim alpha boosted by up to 0.5, and a full-frame wash of the star's colour at alpha up to 0.18.
  - When the camera is inside a haze body's radius (distance from the camera to the body's laid-out position), tint the frame with `hazeLook.color` at alpha up to 0.25 and double the dust count.
  - Arrival: streak multiplier eases back to 1 with `arrive`; a bloom on the end star scaled by `arrive`. When the route is blocked (`scene.endStar !== dest.id`) skip the ease and flash at alpha 0.6 on the final frame instead.
- [ ] **Step 4:** Run tests. Expected: PASS.
- [ ] **Step 5: Verify by eye** on `hyperspace_warp.html`: The Squeeze leans toward Tianyi and flares; The Dead End ends hard on Mimosa at 891 GU; every clear flight ends with its destination centred and its diorama visible. Then, with the browser's reduced-motion setting on, the lean and flashes are gone.
- [ ] **Step 6: Commit** both files: `warp: departure, close-pass and arrival motion`.

### Task 7: Captions, tuning and frame rate

**Files:**
- Modify: `kb/did_you_know/hyperspace_warp.html`, `kb/did_you_know/warp_simulator.html`
- Modify: `kb/warp.js` (constants only)

- [ ] **Step 1:** In both pages' intro text, after the note that the vertical spread is synthesized, add: "Each system's planets, belts and clouds are enlarged to fill its 100 GU bubble so they can be seen; at true scale a whole system would be a single point. The bubble itself is to scale."
- [ ] **Step 2:** Add two showcase clips to `hyperspace_warp.html`, following the existing clip markup and the flights list: one that passes a supernova remnant and one that ends at a neutron star. Choose clear routes from the star data, state distance and ticks (`ceil(GU / 10)`) in the caption, and update the "Nine demonstration flights" count.
- [ ] **Step 3: Measure.** Open the showcase page, start all clips, and record frame time in the browser's performance panel for 10 seconds. Expected: median under 16 ms. If not, in order: pause canvases that are off-screen (`IntersectionObserver`), halve ring speck counts, lower `detailLevel` thresholds by 100 GU.
- [ ] **Step 4:** Tune the spec's starting values (85 GU, the detail thresholds, haze radii, lean angle) by eye across all showcase flights. Update the matching test expectations in the same commit if a tested constant changes.
- [ ] **Step 5:** `node --test tests/js/ && go test ./cmd/generate-items-kb/`. Expected: PASS.
- [ ] **Step 6: Commit** the three files: `warp: captions, two new showcase flights, tuning`.
