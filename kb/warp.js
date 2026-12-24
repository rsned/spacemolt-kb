// warp.js — dependency-free first-person "hyperspace warp" renderer for a
// Pathfinder Drive route. Flies a camera along origin->dest at the heading; real
// stars (from stars.json) stream past with parallax, colored by spectral class,
// over an ambient warp starfield. Page-agnostic: call playWarp(canvas, opts).
(function (global) {
  'use strict';

  // ---------- pure helpers (visual derivation, unit-testable) ----------

  function hashStr(s) {
    var h = 2166136261 >>> 0;
    for (var i = 0; i < s.length; i++) {
      h ^= s.charCodeAt(i);
      h = Math.imul(h, 16777619) >>> 0;
    }
    return h >>> 0;
  }

  // seededHeight: stable per-id vertical offset in [-1, 1] (the synthesized
  // depth dimension the 2-D galaxy lacks).
  function seededHeight(id) {
    return (hashStr(id) / 0xffffffff) * 2 - 1;
  }

  var CLUSTER_R = 55; // GU; multi-star cluster ring radius (inside the 100 GU bubble)

  // rosetteOffset: deterministic view-space [dperp, dz] for component i of n in
  // a multi-star cluster. All components fan evenly on the ring around the
  // center point — a symmetric pair for binaries, an equilateral triangle for
  // trinaries. Seeded by id so the ring orientation varies per system.
  function rosetteOffset(id, i, n) {
    var ang = (hashStr(id) % 360) * Math.PI / 180 + (i / n) * 6.2832;
    return [CLUSTER_R * Math.cos(ang), CLUSTER_R * Math.sin(ang)];
  }

  // Spectral colours, ported from pkg/systemmap/stars.go so a star looks the
  // same here as on its system page.
  var SPECTRAL = {
    O: '#a0c8ff', B: '#c8d8ff', A: '#e8eeff', F: '#fffff0', G: '#fff4a0',
    K: '#ffcf6e', M: '#ff8060', L: '#cc4020', T: '#882010', Y: '#440a05'
  };
  var SPECTRAL_ORDER = 'OBAFGKMLTY';
  var DWARF_COLOR = {
    DA: '#f0f8ff', DB: '#e8eeff', DC: '#e8e8e8', DO: '#d8e8ff',
    DQ: '#f0e8d8', DZ: '#e8f0f8', DX: '#e8e8e8'
  };
  var UNKNOWN_COLOR = '#c8ccd8';

  // parseClass splits a Morgan-Keenan class ("G2V", "K2 III", "M2Ib") into
  // its spectral letter, digit (-1 when absent) and luminosity class, and
  // names what kind of object it is: star, bh (black hole), ns (neutron
  // star), wr (Wolf-Rayet), wd (white dwarf) or unknown.
  function parseClass(cls) {
    var s = String(cls || '').replace(/\s+/g, '');
    if (!s) return { letter: '', digit: -1, lum: '', kind: 'unknown' };
    if (s === 'BH') return { letter: 'BH', digit: -1, lum: '', kind: 'bh' };
    if (s === 'NS') return { letter: 'NS', digit: -1, lum: '', kind: 'ns' };
    if (s.charAt(0) === 'W') return { letter: s.slice(0, 2), digit: -1, lum: '', kind: 'wr' };
    if (s.charAt(0) === 'D') return { letter: s.slice(0, 2), digit: -1, lum: '', kind: 'wd' };
    var m = s.match(/^([OBAFGKMLTY])(\d)?(?:\.\d)?(Ia|Ib|III|II|IV|VI|V|I)?$/);
    if (!m) return { letter: '', digit: -1, lum: '', kind: 'unknown' };
    return { letter: m[1], digit: m[2] === undefined ? -1 : +m[2], lum: m[3] || '', kind: 'star' };
  }

  function starKind(cls) { return parseClass(cls).kind; }

  // blendHex mixes two #rrggbb colours; f = 0 gives a, f = 1 gives b.
  function blendHex(a, b, f) {
    var out = '#';
    for (var i = 1; i < 7; i += 2) {
      var x = parseInt(a.substr(i, 2), 16), y = parseInt(b.substr(i, 2), 16);
      var v = Math.round(x + (y - x) * f).toString(16);
      out += v.length < 2 ? '0' + v : v;
    }
    return out;
  }

  // classToColor: Morgan-Keenan class -> CSS color. The digit slides the
  // colour toward the neighbouring letter: digit 5 is the pure letter, 0 is
  // halfway to the hotter one, 9 most of the way to halfway toward the cooler
  // one, so the sequence runs smoothly through F9, G0, G1.
  function classToColor(cls) {
    var c = parseClass(cls);
    if (c.kind === 'unknown') return UNKNOWN_COLOR;
    if (c.kind === 'bh') return '#15102a';
    if (c.kind === 'ns') return '#cfe4ff';
    if (c.kind === 'wr') return '#aab0ff';
    if (c.kind === 'wd') return DWARF_COLOR[c.letter] || '#dfe9ff';
    var base = SPECTRAL[c.letter];
    var idx = SPECTRAL_ORDER.indexOf(c.letter);
    if (c.digit < 0 || c.digit === 5 || idx > 6) return base; // brown dwarfs never blend
    var toward = c.digit < 5 ? idx - 1 : idx + 1;
    if (toward < 0 || toward >= SPECTRAL_ORDER.length) return base;
    var f = Math.abs(c.digit - 5) / 5 * 0.5;
    return blendHex(base, SPECTRAL[SPECTRAL_ORDER.charAt(toward)], f);
  }

  // centerColor: the star's hot-center dot. Hot stars (O/B/A and white dwarfs)
  // get a true white-hot core; cooler stars keep a warm tint so red/orange
  // giants don't wash out to yellow-white.
  function centerColor(cls) {
    if (!cls) return '#fff6ec';
    if (cls === 'BH') return '#000000';
    var c = cls.charAt(0);
    if (c === 'O' || c === 'B' || c === 'A' || c === 'D' || c === 'W' || c === 'N') return '#ffffff';
    if (c === 'F' || c === 'G') return '#fff2db';
    if (c === 'K') return '#ffcf95';
    if (c === 'M') return '#ffac74';
    return '#fff6ec';
  }

  // Typical stellar radii in solar radii, ported from pkg/systemmap/stars.go.
  var DWARF_R = { O: 10, B: 4, A: 1.8, F: 1.3, G: 1.0, K: 0.8, M: 0.45 };
  var GIANT_R = { O: 15, B: 8, A: 4, F: 6, G: 10, K: 20, M: 60 };
  var SUPER_R = { O: 20, B: 40, A: 70, F: 100, G: 200, K: 400, M: 700 };

  // classToSize: relative draw size. Stars use the cube root of their typical
  // true radius, so a red supergiant is about ten times a red dwarf on screen
  // instead of a thousand. The Sun is 1.
  function classToSize(cls) {
    var c = parseClass(cls);
    if (c.kind === 'unknown') return 1;
    if (c.kind === 'bh') return 2.4;
    if (c.kind === 'ns') return 0.3;
    if (c.kind === 'wd') return 0.45;
    if (c.kind === 'wr') return 1.3;
    var r;
    if (c.lum === 'III') r = GIANT_R[c.letter];
    else if (c.lum === 'II') r = GIANT_R[c.letter] * 3;
    else if (c.lum === 'Ib' || c.lum === 'I') r = SUPER_R[c.letter];
    else if (c.lum === 'Ia') r = SUPER_R[c.letter] * 1.5;
    else if (c.lum === 'IV') r = DWARF_R[c.letter] * 2;
    else {
      r = DWARF_R[c.letter];
      if (c.letter === 'M' && c.digit >= 0) r = Math.max(0.12, 0.6 - 0.053 * c.digit);
    }
    return Math.cbrt(r || 0.1); // L/T/Y brown dwarfs have no table entry
  }

  // ---------- system dioramas ----------

  // A system's bodies are drawn enlarged inside its 100 GU bubble: at true
  // scale a whole system is a point. DIORAMA_R is where the outermost body
  // sits; PLANE_TILT squashes the in-system plane so orbits read as ellipses.
  var DIORAMA_R = 85;
  var PLANE_TILT = 0.42;
  var BODY_TYPES = { p: 1, a: 1, i: 1, g: 1, n: 1 };
  var PLANET_GU = 2.4;   // radius of a rocky planet's disc, in GU
  var RING_DOTS_PX = 48;                   // bubble radius (px) below which a belt is one dotted ellipse
  var RING_MIN_PX = 14;  // bubble radius on screen below which rings are skipped
  var PLANET_MIN_PX = 22; // and below which planets are skipped

  // layoutBodies places a star record's bodies in view space around the star.
  // Radius is the square root of the body's share of the system's extent, so
  // inner planets are not crushed against the star; bearing is the body's true
  // bearing plus a per-system twist. Everything is seeded from the system id,
  // so a system looks the same on every flight. Unknown body types are dropped.
  function layoutBodies(star) {
    var src = (star && star.bodies) || [];
    var kept = [], dMax = 0, i;
    for (i = 0; i < src.length; i++) {
      var b = src[i];
      if (!b || !BODY_TYPES[b.t]) continue;
      var d = Math.hypot(+b.x || 0, +b.y || 0);
      if (d > dMax) dMax = d;
      kept.push({ b: b, d: d, i: i });
    }
    var twist = (hashStr(star.id + ':twist') % 360) * Math.PI / 180;
    var out = [];
    for (i = 0; i < kept.length; i++) {
      var k = kept[i];
      var r = dMax > 0 ? DIORAMA_R * Math.sqrt(k.d / dMax) : DIORAMA_R / 2;
      var ang = Math.atan2(+k.b.y || 0, +k.b.x || 0) + twist;
      // a supernova remnant is the shell the star itself threw off: it wraps
      // the star, wherever the survey filed the POI
      if (k.b.c === 'supernova_remnant') r = 0;
      out.push({
        t: k.b.t, c: k.b.c || '', r: r, ang: ang,
        dperp: r * Math.cos(ang) || 0, dz: r * Math.sin(ang) * PLANE_TILT || 0, // || 0: no negative zero
        seed: hashStr(star.id + ':' + k.i)
      });
    }
    return out;
  }

  // detailLevel says how much of a system to draw from its lateral distance
  // to the flight line (GU): 2 = everything, 1 = rings and haze, 0 = star only,
  // with linear fades between so nothing pops.
  function detailLevel(absPerp) {
    if (absPerp <= 500) return 2;
    if (absPerp < 700) return 2 - (absPerp - 500) / 200;
    if (absPerp <= 1300) return 1;
    if (absPerp < 1700) return 1 - (absPerp - 1300) / 400;
    return 0;
  }

  // planetLook: how a planet class is drawn. size is relative to a rocky
  // world; banded planets get cloud stripes; glow adds a molten halo.
  var PLANETS = {
    scorched: ['#b5653a', 0.9], arid: ['#c9a36a', 1], terran: ['#4f8fd0', 1.1],
    tundra: ['#a9b8b2', 1], jovian: ['#d9b48a', 2.2, 1], glacial: ['#cfe6f5', 1],
    ice_world: ['#e4f2ff', 0.95], ice_giant: ['#7fc4d8', 1.7, 1], oceanic: ['#2f6fd6', 1.1],
    super_terran: ['#5fae7a', 1.35], hothouse: ['#e0c070', 1.05], lava_world: ['#e2502a', 0.95, 0, 1]
  };
  function planetLook(c) {
    var p = PLANETS[c];
    if (!p) return { color: '#9aa3ad', size: 1, banded: false, glow: false };
    return { color: p[0], size: p[1], banded: !!p[2], glow: !!p[3] };
  }

  // hazeLook: how a gas cloud (t 'g') or nebula (t 'n') is drawn. radius is
  // in GU; nebulae run 150-300 GU by seed and spill past the bubble on
  // purpose. dark nebulae are drawn as silhouettes; shell marks a supernova
  // remnant, drawn as a hollow ring of filaments.
  var HAZE = {
    emission: '#ff5a7a', reflection: '#6ea8ff', molecular_cloud: '#8a7a9c',
    atmospheric: '#9fd8c8', stellar_nursery: '#ff8fb8', supernova_remnant: '#7fe0d0',
    dark: '#05060d'
  };
  function hazeLook(t, c, seed) {
    return {
      color: HAZE[c] || '#8f9bb8',
      radius: t === 'n' ? 150 + ((seed >>> 0) % 1000) / 999 * 150 : 30,
      dark: c === 'dark',
      shell: c === 'supernova_remnant'
    };
  }

  // ringLook: asteroid belts (t 'a') and ice fields (t 'i') as speck rings.
  var BELTS = { metallic: '#b9bcc4', carbonaceous: '#6b6660', silicate: '#c9b48a' };
  function ringLook(t, c) {
    if (t === 'i') return { color: '#cfe8ff', count: 45 };
    return { color: BELTS[c] || '#a39c92', count: 90 };
  }

  // lensOffset: how far a black hole pushes the image of a star behind it,
  // in screen px. (dx, dy) is the star's offset from the hole and rs the
  // hole's drawn radius; the push is radially outward, strongest at the rim
  // and gone beyond eight radii.
  function lensOffset(dx, dy, rs) {
    var dist = Math.hypot(dx, dy);
    if (dist > 8 * rs) return [0, 0];
    var mag = rs * rs * 2.5 / Math.max(dist, rs);
    if (dist === 0) return [mag, 0];
    return [dx / dist * mag, dy / dist * mag];
  }

  // beamAngle: a neutron star's beam rotation at tSeconds. Each one turns at
  // its own steady rate, a full turn every 0.7 to 1.6 s by seed.
  // With still set (reduced motion) the beams hold their starting angle.
  function beamAngle(seed, tSeconds, still) {
    if (still) tSeconds = 0;
    var period = 0.7 + ((seed >>> 0) % 1000) / 999 * 0.9;
    return ((seed >>> 0) % 628) / 100 + 6.283185307179586 * tSeconds / period;
  }

  // passIntensity: how dramatic a close pass is, from how far the flight
  // line clears the system's bubble (GU): 1 for a graze, 0 at 60 GU or more.
  function passIntensity(clearanceGU) {
    return Math.max(0, Math.min(1, 1 - clearanceGU / 60));
  }

  // phase: where a flight is in its arc. depart is 1 at launch and gone by
  // 250 GU; arrive rises over the last 300 GU to 1 at the end.
  function phase(t, endProj) {
    return {
      depart: Math.max(0, Math.min(1, 1 - t / 250)),
      arrive: Math.max(0, Math.min(1, 1 - (endProj - t) / 300))
    };
  }

  // mulberry32: small seeded PRNG for the haze textures.
  function mulberry32(a) {
    return function () {
      a = (a + 0x6D2B79F5) | 0;
      var x = Math.imul(a ^ (a >>> 15), 1 | a);
      x = (x + Math.imul(x ^ (x >>> 7), 61 | x)) ^ x;
      return ((x ^ (x >>> 14)) >>> 0) / 4294967296;
    };
  }

  // makeHazeSprite paints one white-on-transparent cloud texture: two octaves
  // of seeded value noise under a radial falloff. shell hollows the middle.
  function makeHazeSprite(doc, seed, shell) {
    var N = 128, c = doc.createElement('canvas');
    c.width = c.height = N;
    var g = c.getContext('2d'), img = g.createImageData(N, N);
    var rnd = mulberry32(seed), G = 9, grid = [];
    for (var i = 0; i < G * G * 2; i++) grid.push(rnd());
    function noise(x, y, o) {
      var xi = Math.floor(x), yi = Math.floor(y), fx = x - xi, fy = y - yi;
      fx = fx * fx * (3 - 2 * fx); fy = fy * fy * (3 - 2 * fy);
      function at(ix, iy) { return grid[o + (iy % G) * G + (ix % G)]; }
      var a = at(xi, yi), b = at(xi + 1, yi), d = at(xi, yi + 1), e = at(xi + 1, yi + 1);
      return a + (b - a) * fx + (d - a) * fy + (a - b - d + e) * fx * fy;
    }
    for (var y = 0; y < N; y++) {
      for (var x = 0; x < N; x++) {
        var u = x / N, v = y / N;
        var n = noise(u * 4, v * 4, 0) * 0.65 + noise(u * 8, v * 8, G * G) * 0.35;
        var r = Math.hypot(u - 0.5, v - 0.5) * 2;
        var fall = shell ? Math.max(0, 1 - Math.abs(r - 0.72) / 0.26) : Math.max(0, 1 - r);
        var al = Math.pow(fall, shell ? 1.2 : 1.6) * (0.25 + 1.1 * n * n);
        var k = (y * N + x) * 4;
        img.data[k] = img.data[k + 1] = img.data[k + 2] = 255;
        img.data[k + 3] = Math.max(0, Math.min(255, al * 255));
      }
    }
    g.putImageData(img, 0, 0);
    return c;
  }

  // ---------- scene construction ----------

  var MARGIN = 100; // GU bubble radius (interruption test)

  function buildScene(origin, dest, stars, opt) {
    var dx = dest.x - origin.x, dy = dest.y - origin.y;
    var routeLen = Math.hypot(dx, dy);
    var ux = dx / routeLen, uy = dy / routeLen;

    var scene = [];
    var blockedAt = Infinity, blockedStar = null;
    for (var i = 0; i < stars.length; i++) {
      var s = stars[i];
      if (s.id === origin.id) continue;
      var rx = s.x - origin.x, ry = s.y - origin.y;
      var proj = rx * ux + ry * uy;        // along-track (GU)
      var perp = rx * uy - ry * ux;        // signed lateral (GU)
      var isDest = s.id === dest.id;
      // First system whose bubble the ray crosses before the destination.
      if (!isDest && proj > 0 && proj < routeLen && Math.abs(perp) <= MARGIN) {
        if (proj < blockedAt) { blockedAt = proj; blockedStar = s.id; }
      }
      scene.push({
        id: s.id, name: s.name, proj: proj, perp: perp,
        x: s.x, y: s.y,                       // world coords (for the top-down map)
        // The target sits on the route line (perp == 0); drop its z jitter too
        // so it arrives dead-center in the viewport.
        z: isDest ? 0 : seededHeight(s.id) * (opt.heightSpread || 600),
        color: classToColor(s.class), size: classToSize(s.class),
        center: centerColor(s.class),
        isDest: isDest, bh: s.class === 'BH', kind: starKind(s.class), seed: hashStr(s.id),
        suns: (s.suns && s.suns.length > 1) ? s.suns : null,  // multi-star cluster
        bodies: layoutBodies(s)
      });
    }
    var endProj = isFinite(blockedAt) ? blockedAt : routeLen;
    return {
      ux: ux, uy: uy, routeLen: routeLen, stars: scene,
      endProj: endProj, blocked: isFinite(blockedAt),
      endStar: isFinite(blockedAt) ? blockedStar : dest.id
    };
  }

  // ambient warp starfield: faint filler that recycles as it passes, giving the
  // speed sensation the ~500 real stars are too sparse to provide alone.
  function makeAmbient(n, near, far, spread) {
    var a = [];
    for (var i = 0; i < n; i++) {
      a.push({
        perp: (Math.random() * 2 - 1) * spread,
        z: (Math.random() * 2 - 1) * spread,
        depth: near + Math.random() * (far - near)
      });
    }
    return a;
  }

  // ---------- player ----------

  function playWarp(canvas, opts) {
    opts = opts || {};
    var ctx = canvas.getContext('2d');
    var focal = opts.focal || 520;
    var near = opts.near || 8;
    var far = opts.far || 6000;
    var spread = opts.heightSpread || 600;  // synthesized vertical jitter (half the original for a flatter plane)
    var baseSpeed = opts.speed || 450;    // GU per second at 1x
    var speed = baseSpeed;                 // current speed (base * multiplier)
    var ambient = makeAmbient(opts.ambient || 320, near, far, spread * 2.2);

    var scene = buildScene(opts.origin, opts.dest, opts.stars, opts);
    var prev = {};                         // id -> last screen pos (for streaks)

    // Haze textures: four cloud shapes and one hollow shell, built once and
    // tinted on demand (cached per shape and colour).
    var doc = canvas.ownerDocument || global.document;
    var hazeSprites = [], hazeTinted = {};
    for (var hs = 0; hs < 4; hs++) hazeSprites.push(makeHazeSprite(doc, 101 + hs * 7919, false));
    hazeSprites.push(makeHazeSprite(doc, 4242, true));
    var glowSprites = {};
    function glowSprite(color) {
      var c = glowSprites[color];
      if (c) return c;
      c = doc.createElement('canvas');
      c.width = c.height = 64;
      var g = c.getContext('2d');
      var grad = g.createRadialGradient(32, 32, 0, 32, 32, 32);
      grad.addColorStop(0, color);
      grad.addColorStop(1, 'rgba(0,0,0,0)');
      g.fillStyle = grad;
      g.fillRect(0, 0, 64, 64);
      glowSprites[color] = c;
      return c;
    }
    function hazeSprite(idx, color) {
      var key = idx + color, c = hazeTinted[key];
      if (c) return c;
      c = doc.createElement('canvas');
      c.width = c.height = 128;
      var g = c.getContext('2d');
      g.drawImage(hazeSprites[idx], 0, 0);
      g.globalCompositeOperation = 'source-in';
      g.fillStyle = color;
      g.fillRect(0, 0, 128, 128);
      hazeTinted[key] = c;
      return c;
    }

    function fadeAt(forward) {
      return Math.max(0, Math.min(1, 1.7 * Math.pow(1 - forward / far, 0.4)));
    }

    // drawHaze: one gas cloud or nebula. dark selects the silhouette pass.
    function drawHaze(s, body, forward, level, dark) {
      var look = hazeLook(body.t, body.c, body.seed);
      // a dark nebula is drawn twice: a faint dusty rim with the glowing
      // haze, then its silhouette over the stars
      var rim = look.dark && !dark;
      if (look.dark !== dark && !rim) return;
      var p = project(s.perp + body.dperp, s.z + body.dz, forward);
      var r = look.radius * focal / forward;
      if (r < 3 || p.x < -r || p.x > W() + r || p.y < -r || p.y > H() + r) return;
      r = Math.min(r, W() * 2.5); // inside the cloud the frame tint takes over
      var idx = look.shell ? 4 : body.seed % 4;
      if (rim) r *= 1.25;
      ctx.globalAlpha = Math.min(1, level) * fadeAt(forward) * (dark ? 0.85 : rim ? 0.3 : 0.6);
      ctx.drawImage(hazeSprite(idx, dark ? '#020308' : rim ? '#6b4a3a' : look.color), p.x - r, p.y - r, r * 2, r * 2);
      ctx.globalAlpha = 1;
    }

    // drawRing: an asteroid belt or ice field as specks on the body's orbit.
    function drawRing(s, body, forward, level) {
      var look = ringLook(body.t, body.c);
      var px = focal / forward;              // px per GU at this depth
      var n = Math.min(look.count, Math.floor(body.r * px * 1.6));
      if (n < 6) return;
      var sz = Math.max(1, Math.min(2.4, px * 1.4));
      var base = (body.seed % 6283) / 1000 + t * 0.00004;
      ctx.fillStyle = look.color;
      var ra = Math.min(1, level) * fadeAt(forward) * 0.85;
      if (ra < 0.02) return;
      ctx.globalAlpha = ra;
      // a distant system's belt is one dotted ellipse, not a dot per rock
      if (focal * MARGIN / forward < RING_DOTS_PX) {
        var c0 = project(s.perp, s.z, forward);
        ctx.strokeStyle = look.color;
        ctx.lineWidth = 1;
        ctx.setLineDash([1, 2.2]);
        ctx.lineDashOffset = -base * body.r * px;
        ctx.beginPath();
        ctx.ellipse(c0.x, c0.y, body.r * px, body.r * px * PLANE_TILT, 0, 0, 6.2832);
        ctx.stroke();
        ctx.setLineDash([]);
        ctx.globalAlpha = 1;
        return;
      }
      ctx.beginPath();                       // one path, one fill: far cheaper than a fill per dot
      for (var q = 0; q < n; q++) {
        var a = base + q * 2.399963;         // golden angle: even, unpatterned
        var rr = body.r * (1 + 0.07 * Math.sin(q * 12.9898 + body.seed % 97));
        var sp = project(s.perp + rr * Math.cos(a), s.z + rr * Math.sin(a) * PLANE_TILT, forward);
        ctx.rect(sp.x - sz / 2, sp.y - sz / 2, sz, sz);
      }
      ctx.fill();
      ctx.globalAlpha = 1;
    }

    // drawPlanet: a solid disc lit from its star, with class colour, optional
    // cloud bands and a molten glow.
    function drawPlanet(s, body, forward, level) {
      var look = planetLook(body.c);
      var p = project(s.perp + body.dperp, s.z + body.dz, forward);
      var r = Math.max(1.5, look.size * PLANET_GU * focal / forward);
      if (p.x < -r || p.x > W() + r || p.y < -r || p.y > H() + r) return;
      var alpha = Math.min(1, level - 1) * fadeAt(forward);
      var star = project(s.perp, s.z, forward);
      var dx = star.x - p.x, dy = star.y - p.y, dl = Math.hypot(dx, dy) || 1;
      if (look.glow) {
        ctx.globalCompositeOperation = 'lighter';
        var gg = ctx.createRadialGradient(p.x, p.y, r * 0.6, p.x, p.y, r * 2.4);
        gg.addColorStop(0, 'rgba(255,110,40,0.55)'); gg.addColorStop(1, 'rgba(0,0,0,0)');
        ctx.globalAlpha = alpha; ctx.fillStyle = gg;
        ctx.beginPath(); ctx.arc(p.x, p.y, r * 2.4, 0, 6.2832); ctx.fill();
      }
      ctx.globalCompositeOperation = 'source-over';
      ctx.globalAlpha = alpha;
      var lx = p.x + dx / dl * r * 0.55, ly = p.y + dy / dl * r * 0.55;
      var sh = ctx.createRadialGradient(lx, ly, r * 0.1, lx, ly, r * 1.7);
      sh.addColorStop(0, look.color); sh.addColorStop(0.55, look.color); sh.addColorStop(1, '#05060d');
      ctx.fillStyle = r < 3 ? look.color : sh;
      ctx.beginPath(); ctx.arc(p.x, p.y, r, 0, 6.2832); ctx.fill();
      if (look.banded && r > 5) {
        ctx.save();
        ctx.beginPath(); ctx.arc(p.x, p.y, r, 0, 6.2832); ctx.clip();
        ctx.fillStyle = 'rgba(40,24,12,0.28)';
        for (var bnd = -2; bnd <= 2; bnd += 2) ctx.fillRect(p.x - r, p.y + bnd * r * 0.3 - r * 0.09, r * 2, r * 0.18);
        ctx.restore();
      }
      ctx.globalAlpha = 1;
    }

    // drawBodies: everything inside one system's bubble, by detail level.
    // pass 0 = glowing haze, rings and planets; pass 1 = dark nebulae, drawn
    // after the stars so they blot out what lies behind.
    function drawBodies(s, forward, pass) {
      if (!s.bodies.length || focal * MARGIN / forward < 3) return;
      var level = detailLevel(Math.abs(s.perp));
      if (level <= 0) return;
      var i, body;
      if (pass === 1) {
        ctx.globalCompositeOperation = 'source-over';
        for (i = 0; i < s.bodies.length; i++) {
          body = s.bodies[i];
          if (body.t === 'g' || body.t === 'n') drawHaze(s, body, forward, level, true);
        }
        return;
      }
      ctx.globalCompositeOperation = 'lighter';
      for (i = 0; i < s.bodies.length; i++) {
        body = s.bodies[i];
        if (body.t === 'g' || body.t === 'n') drawHaze(s, body, forward, level, false);
      }
      var bubblePx = focal * MARGIN / forward;
      if (bubblePx >= RING_MIN_PX) {
        for (i = 0; i < s.bodies.length; i++) {
          body = s.bodies[i];
          if (body.t === 'a' || body.t === 'i') drawRing(s, body, forward, level);
        }
      }
      if (level > 1 && bubblePx >= PLANET_MIN_PX) {
        for (i = 0; i < s.bodies.length; i++) {
          body = s.bodies[i];
          if (body.t === 'p') drawPlanet(s, body, forward, level);
        }
      }
    }
    var startAt = Math.max(0, opts.startAt || 0);  // GU along the route to begin at
    var t = startAt, raf = null, last = 0, arrived = 0, running = false, seeking = false, drawn = false;
    var clock = 0;                         // seconds of playback, for effects that animate in place
    var roll = 0;                          // camera lean toward a close pass, radians
    // The camera rides at the ship's position t until the last stretch of a
    // clean flight, where it eases back to hold ARRIVE_STANDOFF GU short of
    // the destination, so the flight ends with the whole system in view
    // instead of inside its star. A blocked flight gets no such courtesy.
    var ARRIVE_STANDOFF = 260, ARRIVE_EASE = 900;
    var cam = t;
    var dust = makeAmbient(120, near, 400, 40); // motes rushing past the camera
    var mm = global.matchMedia && global.matchMedia('(prefers-reduced-motion: reduce)');
    var reduceMotion = opts.reduceMotion !== undefined ? !!opts.reduceMotion : !!(mm && mm.matches);

    // closePass finds the most dramatic near miss within 250 GU of the camera
    // (ahead or behind): its strength, which side it is on and its colour.
    function closePass() {
      var best = { k: 0, side: 0, color: '#ffffff', id: null };
      for (var i = 0; i < scene.stars.length; i++) {
        var s = scene.stars[i], f = s.proj - cam;
        if (f < -250 || f > 250 || s.isDest || s.id === scene.endStar) continue;
        var k = passIntensity(Math.abs(s.perp) - MARGIN) * (1 - Math.abs(f) / 250);
        if (k > best.k) best = { k: k, side: s.perp < 0 ? -1 : 1, color: s.color, id: s.id, star: s };
      }
      return best;
    }

    // hazeAround: the cloud the camera is inside, if any, and how deep (0..1).
    function hazeAround() {
      var best = { k: 0, color: null, dark: false };
      for (var i = 0; i < scene.stars.length; i++) {
        var s = scene.stars[i], f = s.proj - cam;
        if (f < -320 || f > 320 || !s.bodies.length || detailLevel(Math.abs(s.perp)) <= 0) continue;
        for (var j = 0; j < s.bodies.length; j++) {
          var b = s.bodies[j];
          if (b.t !== 'g' && b.t !== 'n') continue;
          var look = hazeLook(b.t, b.c, b.seed);
          if (look.shell) continue;          // a remnant is hollow
          var d = Math.hypot(s.perp + b.dperp, s.z + b.dz, f);
          var k = 1 - d / look.radius;
          if (k > best.k) best = { k: k, color: look.color, dark: look.dark };
        }
      }
      return best;
    }

    function resize() {
      var dpr = Math.min(global.devicePixelRatio || 1, 2);
      var w = canvas.clientWidth || 640, h = canvas.clientHeight || 360;
      canvas.width = w * dpr; canvas.height = h * dpr;
      ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
      // Resizing clears the canvas; a paused or scrubbed flight has no next
      // frame coming to repaint it, so redraw the still.
      if (drawn && !running) still();
    }

    function W() { return canvas.clientWidth || 640; }
    function H() { return canvas.clientHeight || 360; }

    function project(perp, z, forward) {
      return { x: W() / 2 + focal * perp / forward, y: H() / 2 - focal * z / forward };
    }

    var STAR_SCALE = 1.6; // px of core radius per unit size at focal distance

    function starPx(size, forward) { return Math.max(0.8, size * focal / forward * STAR_SCALE); }

    // drawStar draws one star by kind: ordinary stars as a glowing core (with
    // diffraction spikes on giants and the destination), white dwarfs small
    // and hard, neutron stars with sweeping beams, Wolf-Rayet stars inside a
    // blown shell, black holes as a dark disc with an accretion ring.
    function drawStar(p, prevP, forward, color, size, glow, kind, center, seed) {
      var sz = starPx(size, forward);
      // brighter falloff: gentle curve holds luminosity far longer than linear.
      var alpha = fadeAt(forward);
      if (kind === 'bh') { drawBlackHole(p, sz, alpha); return; }
      ctx.fillStyle = color;
      ctx.strokeStyle = color;
      if (prevP) { // streak from last frame
        ctx.globalAlpha = alpha;
        ctx.lineWidth = Math.max(0.8, sz * 1.1);
        ctx.beginPath(); ctx.moveTo(prevP.x, prevP.y); ctx.lineTo(p.x, p.y); ctx.stroke();
      }
      var px = focal / forward;
      if (kind === 'wr') drawShell(p, px, color, alpha, seed);
      if (kind === 'ns') drawBeams(p, px, color, alpha, seed);
      // wide soft glow on every star: a radial gradient fading to nothing, so
      // the halo has no hard outer edge (which read as a second circle on big
      // giants). Additive 'lighter' is in effect.
      var glowR = sz * (kind === 'wd' ? 2 : glow ? 6 : 3.6);
      // (a cached sprite per colour: building a gradient per star per frame
      // was the single largest cost of a frame)
      ctx.globalAlpha = alpha * (glow ? 0.9 : 0.7);
      ctx.drawImage(glowSprite(color), p.x - glowR, p.y - glowR, glowR * 2, glowR * 2);
      // diffraction spikes on giants and on the star you are flying to
      if (kind === 'star' && (size >= 2.5 || glow) && sz > 1.5) {
        ctx.strokeStyle = color;
        ctx.globalAlpha = alpha * 0.5;
        ctx.lineWidth = Math.max(1, sz * 0.12);
        var len = sz * 6;
        ctx.beginPath();
        ctx.moveTo(p.x - len, p.y); ctx.lineTo(p.x + len, p.y);
        ctx.moveTo(p.x, p.y - len); ctx.lineTo(p.x, p.y + len);
        ctx.stroke();
      }
      // colored core
      ctx.fillStyle = color;
      ctx.globalAlpha = Math.min(1, alpha);
      if (sz < 1.1) {                        // a distant star is a point: no discs to trace
        ctx.fillRect(p.x - sz, p.y - sz, sz * 2, sz * 2);
        ctx.globalAlpha = 1;
        return;
      }
      ctx.beginPath(); ctx.arc(p.x, p.y, sz, 0, 6.2832); ctx.fill();
      // hot center (white for hot stars, warm-tinted for cool ones)
      ctx.globalAlpha = Math.min(1, alpha);
      ctx.fillStyle = center || '#ffffff';
      ctx.beginPath(); ctx.arc(p.x, p.y, sz * 0.45, 0, 6.2832); ctx.fill();
      ctx.globalAlpha = 1;
    }

    // drawShell: the shell of gas a Wolf-Rayet star has blown off, 45 GU out,
    // with three brighter arcs at seeded bearings.
    function drawShell(p, px, color, alpha, seed) {
      var r = 45 * px;
      if (r < 3) return;
      ctx.strokeStyle = color;
      ctx.lineWidth = Math.max(1, 3 * px);
      ctx.globalAlpha = alpha * 0.35;
      ctx.beginPath(); ctx.arc(p.x, p.y, r, 0, 6.2832); ctx.stroke();
      ctx.globalAlpha = alpha * 0.7;
      ctx.lineWidth = Math.max(1, 5 * px);
      for (var a = 0; a < 3; a++) {
        var st = ((seed >>> (a * 5)) % 628) / 100;
        ctx.beginPath(); ctx.arc(p.x, p.y, r, st, st + 0.9); ctx.stroke();
      }
    }

    // drawBeams: a neutron star's two opposed beams, 90 GU long, sweeping.
    function drawBeams(p, px, color, alpha, seed) {
      var len = 90 * px;
      if (len < 4) return;
      var ang = beamAngle(seed, clock, reduceMotion), half = Math.max(1, 5 * px);
      for (var side = 0; side < 2; side++) {
        var a = ang + side * Math.PI;
        var ex = p.x + Math.cos(a) * len, ey = p.y + Math.sin(a) * len * 0.6;
        var nx = -Math.sin(a) * half, ny = Math.cos(a) * half;
        var g = ctx.createLinearGradient(p.x, p.y, ex, ey);
        g.addColorStop(0, color); g.addColorStop(1, 'rgba(0,0,0,0)');
        ctx.fillStyle = g;
        ctx.globalAlpha = alpha * 0.8;
        ctx.beginPath(); ctx.moveTo(p.x, p.y); ctx.lineTo(ex + nx, ey + ny); ctx.lineTo(ex - nx, ey - ny);
        ctx.closePath(); ctx.fill();
      }
    }

    // drawBlackHole renders the lone BH-class star: an actual dark event horizon
    // (source-over so it occludes the field) ringed by a bright accretion glow.
    function drawBlackHole(p, sz, alpha) {
      var r = sz * 1.6;
      // event horizon — a real dark disk that blocks what's behind it
      ctx.globalCompositeOperation = 'source-over';
      ctx.globalAlpha = Math.min(1, alpha * 1.2);
      ctx.fillStyle = '#000000';
      ctx.beginPath(); ctx.arc(p.x, p.y, r, 0, 6.2832); ctx.fill();
      // accretion ring + glow (additive)
      ctx.globalCompositeOperation = 'lighter';
      ctx.globalAlpha = alpha;
      ctx.lineWidth = Math.max(1, r * 0.45);
      ctx.strokeStyle = '#ffcf8a';
      ctx.beginPath(); ctx.arc(p.x, p.y, r * 1.5, 0, 6.2832); ctx.stroke();
      ctx.globalAlpha = alpha * 0.55;
      ctx.lineWidth = Math.max(1, r * 0.3);
      ctx.strokeStyle = '#9fc1ff';
      ctx.beginPath(); ctx.arc(p.x, p.y, r * 2.1, 0, 6.2832); ctx.stroke();
      // photon ring: a thin bright line hugging the horizon
      ctx.globalAlpha = alpha;
      ctx.lineWidth = 1.5;
      ctx.strokeStyle = '#fff4dc';
      ctx.beginPath(); ctx.arc(p.x, p.y, r * 1.08, 0, 6.2832); ctx.stroke();
      ctx.globalAlpha = 1;
    }

    // drawBubble renders a star's 100 GU capture sphere as a translucent
    // light-gray shell: a faint fill plus a brighter rim so it reads as glass.
    // flare (0..1) brightens the rim of a bubble the flight is squeezing past.
    function drawBubble(p, forward, flare) {
      var r = focal * MARGIN / forward;
      if (r < 2) return;
      var fade = Math.max(0, Math.min(1, 1 - forward / far));
      ctx.beginPath(); ctx.arc(p.x, p.y, r, 0, 6.2832);
      if (r >= 5) {                          // the faint fill is invisible on a speck
        ctx.fillStyle = 'rgba(208,213,226,' + (0.08 * fade) + ')';
        ctx.fill();
      }
      ctx.strokeStyle = 'rgba(216,221,234,' + Math.min(1, 0.293 * fade + 0.5 * (flare || 0)) + ')';
      ctx.lineWidth = 1 + 2 * (flare || 0);
      ctx.stroke();
    }

    // ---------- top-down picture-in-picture minimaps ----------

    function roundRect(x, y, w, h, rad) {
      ctx.beginPath();
      ctx.moveTo(x + rad, y);
      ctx.arcTo(x + w, y, x + w, y + h, rad);
      ctx.arcTo(x + w, y + h, x, y + h, rad);
      ctx.arcTo(x, y + h, x, y, rad);
      ctx.arcTo(x, y, x + w, y, rad);
      ctx.closePath();
    }

    // panelRect: a square inset 1/3 the canvas height in a bottom corner.
    function panelRect(corner) {
      var s = Math.round(H() / 3), pad = 12;
      var x = corner === 'right' ? W() - s - pad : pad;
      return { x: x, y: H() - s - pad, s: s };
    }

    // drawPanel: dark rounded backdrop, runs body() clipped inside, then frames
    // it and writes the caption on top.
    function drawPanel(r, title, body) {
      ctx.globalCompositeOperation = 'source-over';
      ctx.globalAlpha = 1;
      ctx.fillStyle = 'rgba(6,9,18,0.80)';
      roundRect(r.x, r.y, r.s, r.s, 6); ctx.fill();
      ctx.save();
      ctx.beginPath(); ctx.rect(r.x, r.y, r.s, r.s); ctx.clip();
      body(r);
      ctx.restore();
      ctx.strokeStyle = 'rgba(150,162,196,0.55)'; ctx.lineWidth = 1;
      roundRect(r.x, r.y, r.s, r.s, 6); ctx.stroke();
      ctx.fillStyle = 'rgba(190,200,224,0.85)'; ctx.font = '10px monospace';
      ctx.fillText(title, r.x + 8, r.y + 14);
    }

    // shipMarker: small filled triangle pointing along the unit direction (dx, dy).
    function shipMarker(cx, cy, dx, dy, a) {
      var nx = -dy, ny = dx; // perpendicular to travel
      ctx.fillStyle = '#ffffff';
      ctx.beginPath();
      ctx.moveTo(cx + dx * a, cy + dy * a);
      ctx.lineTo(cx - dx * a * 0.7 + nx * a * 0.7, cy - dy * a * 0.7 + ny * a * 0.7);
      ctx.lineTo(cx - dx * a * 0.7 - nx * a * 0.7, cy - dy * a * 0.7 - ny * a * 0.7);
      ctx.closePath(); ctx.fill();
    }

    // fullRouteBody: a galaxy-map-oriented overview of the whole route (equal
    // scale, +X right and +Y up to match the galaxy map). The route is drawn
    // at its true bearing through the local star field; a 100 GU bubble rings
    // every system, and a ship marker tracks along the route as you fly.
    function fullRouteBody(r) {
      var pad = 16, o = opts.origin, d = opts.dest;
      var minX = Math.min(o.x, d.x), maxX = Math.max(o.x, d.x);
      var minY = Math.min(o.y, d.y), maxY = Math.max(o.y, d.y);
      var mX = Math.max((maxX - minX) * 0.15, 280);     // GU margin (room for bubbles)
      var mY = Math.max((maxY - minY) * 0.15, 280);
      minX -= mX; maxX += mX; minY -= mY; maxY += mY;
      var rangeX = maxX - minX, rangeY = maxY - minY;
      var inner = r.s - 2 * pad;
      var scale = inner / Math.max(rangeX, rangeY);      // equal scale, galaxy-map style
      var offX = r.x + pad + (inner - rangeX * scale) / 2;
      var offY = r.y + pad + (inner - rangeY * scale) / 2;
      // +X right, +Y up: matches the in-game galaxy map and keeps left/right
      // consistent with the first-person view and radar (perp-based).
      function px(x, y) { return { x: offX + (x - minX) * scale, y: offY + (maxY - y) * scale }; }
      function inBox(x, y) { return x >= minX && x <= maxX && y >= minY && y <= maxY; }
      var br = Math.max(1.2, MARGIN * scale);            // 100 GU bubble radius in px
      // systems in view: 100 GU bubble + dot; near-passes glow orange
      for (var i = 0; i < scene.stars.length; i++) {
        var s = scene.stars[i];
        if (!inBox(s.x, s.y)) continue;
        var p = px(s.x, s.y);
        var near = Math.abs(s.perp) <= MARGIN && s.proj > 0 && s.proj < scene.routeLen;
        ctx.strokeStyle = near ? 'rgba(255,150,110,0.5)' : 'rgba(208,213,226,0.28)';
        ctx.lineWidth = 1;
        ctx.beginPath(); ctx.arc(p.x, p.y, br, 0, 6.2832); ctx.stroke();
        ctx.fillStyle = near ? '#ff9b6e' : s.color;
        ctx.beginPath(); ctx.arc(p.x, p.y, s.bh ? 3 : 1.8, 0, 6.2832); ctx.fill();
      }
      // route: flown portion solid, blocked remainder dashed
      var pO = px(o.x, o.y), pD = px(d.x, d.y);
      var pE = px(o.x + scene.ux * scene.endProj, o.y + scene.uy * scene.endProj);
      // origin's own bubble
      ctx.strokeStyle = 'rgba(208,213,226,0.28)'; ctx.lineWidth = 1;
      ctx.beginPath(); ctx.arc(pO.x, pO.y, br, 0, 6.2832); ctx.stroke();
      if (scene.blocked) {
        ctx.setLineDash([3, 3]); ctx.strokeStyle = 'rgba(120,150,210,0.4)'; ctx.lineWidth = 1;
        ctx.beginPath(); ctx.moveTo(pE.x, pE.y); ctx.lineTo(pD.x, pD.y); ctx.stroke();
        ctx.setLineDash([]);
      }
      ctx.strokeStyle = 'rgba(159,210,255,0.75)'; ctx.lineWidth = 1.5;
      ctx.beginPath(); ctx.moveTo(pO.x, pO.y); ctx.lineTo(pE.x, pE.y); ctx.stroke();
      // origin (green dot) and endpoint (blue dest, or red X where a route drops out)
      ctx.fillStyle = '#7fe0a0';
      ctx.beginPath(); ctx.arc(pO.x, pO.y, 3, 0, 6.2832); ctx.fill();
      if (scene.blocked) {
        ctx.strokeStyle = '#ff7a4d'; ctx.lineWidth = 1.4;
        ctx.beginPath();
        ctx.moveTo(pE.x - 3, pE.y - 3); ctx.lineTo(pE.x + 3, pE.y + 3);
        ctx.moveTo(pE.x + 3, pE.y - 3); ctx.lineTo(pE.x - 3, pE.y + 3); ctx.stroke();
      } else {
        ctx.fillStyle = '#9fd2ff';
        ctx.beginPath(); ctx.arc(pD.x, pD.y, 3, 0, 6.2832); ctx.fill();
      }
      // ship marker, pointing along travel (screen Y is flipped, so negate uy)
      var prog = Math.min(t, scene.endProj);
      var pS = px(o.x + scene.ux * prog, o.y + scene.uy * prog);
      shipMarker(pS.x, pS.y, scene.ux, -scene.uy, 5);
    }

    // radarBody: true-scale overhead view tracking the ship — the corridor just
    // ahead with 100 GU bubbles as real circles. Bubbles the lane threads
    // (|perp| <= 100 GU) glow orange. Ship sits near the bottom; the world
    // scrolls down past it, matching the first-person view above.
    function radarBody(r) {
      var pad = 14, spanGU = 2200, behindGU = 450;
      var cx = r.x + r.s / 2;
      var scale = (r.s - 2 * pad) / spanGU;             // px / GU, equal both axes
      var shipY = r.y + r.s - pad - behindGU * scale;
      function px(proj, perp) { return { x: cx + perp * scale, y: shipY - (proj - t) * scale }; }
      ctx.strokeStyle = 'rgba(120,150,210,0.4)'; ctx.lineWidth = 1;
      ctx.beginPath(); ctx.moveTo(cx, r.y); ctx.lineTo(cx, r.y + r.s); ctx.stroke();
      for (var i = 0; i < scene.stars.length; i++) {
        var s = scene.stars[i];
        var rel = s.proj - t;
        if (rel < -behindGU - 120 || rel > (spanGU - behindGU) + 120) continue;
        if (Math.abs(s.perp) * scale > r.s / 2) continue;
        var p = px(s.proj, s.perp);
        ctx.strokeStyle = Math.abs(s.perp) <= MARGIN ? 'rgba(255,150,110,0.55)' : 'rgba(208,213,226,0.3)';
        ctx.lineWidth = 1;
        ctx.beginPath(); ctx.arc(p.x, p.y, 100 * scale, 0, 6.2832); ctx.stroke();
        ctx.fillStyle = s.color;
        ctx.beginPath(); ctx.arc(p.x, p.y, s.bh ? 3 : 2.2, 0, 6.2832); ctx.fill();
      }
      shipMarker(cx, shipY, 0, -1, 6);
    }

    function frame(now) {
      if (!running && !seeking) return;
      drawn = true;
      var dt = last ? Math.min(0.05, (now - last) / 1000) : 0;
      last = now;
      t += speed * dt;
      // the ship stops at the end of the flight; the closing beat plays in place
      if (t > scene.endProj) t = scene.endProj;
      clock += dt;
      var ph = phase(t, scene.endProj);
      if (scene.blocked) ph.arrive = 0;      // a blocked flight gets no gentle arrival
      var ease = scene.blocked ? 0 : Math.max(0, Math.min(1, 1 - (scene.endProj - t) / ARRIVE_EASE));
      cam = t - ARRIVE_STANDOFF * ease * ease;
      var pass = closePass();
      var haze = hazeAround();
      // streaks are longest at launch, long in cruise, and settle on arrival
      var streak = 1 + (reduceMotion ? 0 : 3 * ph.depart) + 0.8 * (1 - ph.depart) * (1 - ph.arrive);
      var sdt = (dt || 1 / 60) * streak;     // a still frame streaks like a 60 Hz one
      var lean = reduceMotion ? 0 : pass.side * pass.k * 4 * Math.PI / 180;
      roll = seeking ? lean : roll + (lean - roll) * Math.min(1, dt * 4);
      // settle to exactly level: a canvas left rotated by a hair draws everything slower
      if (lean === 0 && Math.abs(roll) < 0.002) roll = 0;

      ctx.globalCompositeOperation = 'source-over';
      ctx.fillStyle = '#05060d';
      ctx.fillRect(0, 0, W(), H());
      // the world leans toward a close pass; the HUD and maps stay level
      ctx.save();
      if (roll !== 0) { ctx.translate(W() / 2, H() / 2); ctx.rotate(roll); ctx.translate(-W() / 2, -H() / 2); }
      ctx.globalCompositeOperation = 'lighter';

      // ambient field
      for (var i = 0; i < ambient.length; i++) {
        var a = ambient[i];
        a.depth -= speed * dt;
        if (a.depth < near) {
          a.depth += (far - near);
          a.perp = (Math.random() * 2 - 1) * spread * 2.2;
          a.z = (Math.random() * 2 - 1) * spread * 2.2;
        }
        var ap = project(a.perp, a.z, a.depth);
        if (ap.x < -50 || ap.x > W() + 50 || ap.y < -50 || ap.y > H() + 50) continue;
        var pa = project(a.perp, a.z, a.depth + speed * sdt);
        ctx.strokeStyle = 'rgba(190,205,245,' + Math.max(0, 0.75 - a.depth / far) + ')';
        ctx.lineWidth = 1.1;
        ctx.beginPath(); ctx.moveTo(pa.x, pa.y); ctx.lineTo(ap.x, ap.y); ctx.stroke();
      }

      // dust motes close to the camera, for a sense of pace; thicker in a cloud
      var motes = haze.k > 0 ? dust.length : dust.length / 2;
      for (var dm = 0; dm < motes; dm++) {
        var m = dust[dm];
        m.depth -= speed * dt;
        if (m.depth < near) {
          m.depth += (400 - near);
          m.perp = (Math.random() * 2 - 1) * 40;
          m.z = (Math.random() * 2 - 1) * 40;
        }
        var mp = project(m.perp, m.z, m.depth);
        if (mp.x < -50 || mp.x > W() + 50 || mp.y < -50 || mp.y > H() + 50) continue;
        var mq = project(m.perp, m.z, m.depth + speed * sdt * 1.5);
        ctx.strokeStyle = 'rgba(235,240,255,' + (0.45 * (1 - m.depth / 400)) + ')';
        ctx.lineWidth = 1;
        ctx.beginPath(); ctx.moveTo(mq.x, mq.y); ctx.lineTo(mp.x, mp.y); ctx.stroke();
      }

      // Pass 1: the 100 GU bubbles, as translucent light-gray spheres behind
      // the stars (source-over so they read as glass, not additive glow).
      ctx.globalCompositeOperation = 'source-over';
      for (var b = 0; b < scene.stars.length; b++) {
        var sb = scene.stars[b];
        var fb = sb.proj - cam;
        if (fb <= near || fb > far) continue;
        drawBubble(project(sb.perp, sb.z, fb), fb, sb.id === pass.id ? pass.k : 0);
      }

      // Pass 1b: each nearby system's contents, enlarged inside its bubble.
      for (var d1 = 0; d1 < scene.stars.length; d1++) {
        var sd = scene.stars[d1];
        var fd = sd.proj - cam;
        if (fd <= near || fd > far) continue;
        drawBodies(sd, fd, 0);
      }

      // Pass 2: the stars themselves, additive and bright. Multi-star systems
      // expand into a small cluster, each component drawn by its own class.
      ctx.globalCompositeOperation = 'lighter';
      // black holes in view, so stars behind them can be bent around them
      var holes = [];
      for (var h = 0; h < scene.stars.length; h++) {
        var sh = scene.stars[h], fh = sh.proj - cam;
        if (fh <= near || fh > far) continue;
        if (sh.suns) {
          for (var hc = 0; hc < sh.suns.length; hc++) {
            if (sh.suns[hc].class !== 'BH') continue;
            var ho = rosetteOffset(sh.id, hc, sh.suns.length);
            var hp = project(sh.perp + ho[0], sh.z + ho[1], fh);
            holes.push({ x: hp.x, y: hp.y, rs: starPx(classToSize('BH'), fh) * 1.6, forward: fh });
          }
        } else if (sh.bh) {
          var hp2 = project(sh.perp, sh.z, fh);
          holes.push({ x: hp2.x, y: hp2.y, rs: starPx(sh.size, fh) * 1.6, forward: fh });
        }
      }
      function lensed(pt, forward) {
        for (var q = 0; q < holes.length; q++) {
          var hole = holes[q];
          if (forward <= hole.forward + 1) continue;   // only what lies behind
          var off = lensOffset(pt.x - hole.x, pt.y - hole.y, hole.rs);
          pt.x += off[0]; pt.y += off[1];
        }
        return pt;
      }
      for (var j = 0; j < scene.stars.length; j++) {
        var s = scene.stars[j];
        var forward = s.proj - cam;
        if (forward <= near || forward > far) { prev[s.id] = null; continue; }
        var headlit = s.isDest || s.id === scene.endStar;
        if (s.suns) {
          for (var c = 0; c < s.suns.length; c++) {
            var comp = s.suns[c];
            var off = rosetteOffset(s.id, c, s.suns.length);
            var pc = lensed(project(s.perp + off[0], s.z + off[1], forward), forward);
            drawStar(pc, null, forward, classToColor(comp.class), classToSize(comp.class),
              headlit, starKind(comp.class), centerColor(comp.class), s.seed + c);
          }
          prev[s.id] = null;
        } else {
          var p = lensed(project(s.perp, s.z, forward), forward);
          drawStar(p, prev[s.id], forward, s.color, s.size, headlit, s.kind, s.center, s.seed);
          prev[s.id] = p;
        }
      }

      // Pass 2b: dark nebulae, silhouetted over whatever is behind them.
      for (var d2 = 0; d2 < scene.stars.length; d2++) {
        var sk = scene.stars[d2];
        var fk = sk.proj - cam;
        if (fk <= near || fk > far) continue;
        drawBodies(sk, fk, 1);
      }

      // close pass: the star's light washes across the frame
      if (pass.k > 0.03 && !reduceMotion) {
        ctx.globalCompositeOperation = 'lighter';
        // from the side the star is on, fading across the view
        var wp = project(pass.star.perp, pass.star.z, Math.max(60, Math.abs(pass.star.proj - cam)));
        var wx = Math.max(-W() * 0.2, Math.min(W() * 1.2, wp.x));
        var wy = Math.max(-H() * 0.2, Math.min(H() * 1.2, wp.y));
        var wg = ctx.createRadialGradient(wx, wy, 0, wx, wy, W() * 0.9);
        wg.addColorStop(0, pass.color);
        wg.addColorStop(1, 'rgba(0,0,0,0)');
        ctx.globalAlpha = 0.55 * pass.k;
        ctx.fillStyle = wg;
        ctx.fillRect(-W(), -H(), W() * 3, H() * 3);
        ctx.globalAlpha = 1;
      }
      // inside a cloud the whole view takes its colour
      if (haze.k > 0.02) {
        ctx.globalCompositeOperation = haze.dark ? 'source-over' : 'lighter';
        ctx.globalAlpha = (haze.dark ? 0.4 : 0.25) * Math.min(1, haze.k * 2);
        ctx.fillStyle = haze.dark ? '#020308' : haze.color;
        ctx.fillRect(-W(), -H(), W() * 3, H() * 3);
        ctx.globalAlpha = 1;
      }
      // arrival: the destination blooms as the streaks settle
      if (ph.arrive > 0.03) {
        var bl = 80 + 260 * ph.arrive;
        var bg = ctx.createRadialGradient(W() / 2, H() / 2, 0, W() / 2, H() / 2, bl);
        bg.addColorStop(0, 'rgba(255,250,235,' + (0.3 * ph.arrive) + ')');
        bg.addColorStop(1, 'rgba(0,0,0,0)');
        ctx.globalCompositeOperation = 'lighter';
        ctx.fillStyle = bg;
        ctx.beginPath(); ctx.arc(W() / 2, H() / 2, bl, 0, 6.2832); ctx.fill();
      }

      // Pass 3: labels for stars close ahead and near the flight line. A dark
      // outline keeps them legible against the bright starfield.
      ctx.globalCompositeOperation = 'source-over';
      ctx.font = 'bold 16px monospace';
      ctx.lineJoin = 'round';
      for (var k = 0; k < scene.stars.length; k++) {
        var sl = scene.stars[k];
        var fl = sl.proj - cam;
        if (fl <= near || fl > far) continue;
        if (fl < 1100 && Math.abs(sl.perp) < 800) {
          var la = Math.max(0, Math.min(1, 1 - fl / 1100));
          ctx.lineWidth = 3.5;
          if (sl.suns) {
            // label each component at its cluster position
            for (var c2 = 0; c2 < sl.suns.length; c2++) {
              var offL = rosetteOffset(sl.id, c2, sl.suns.length);
              var plc = project(sl.perp + offL[0], sl.z + offL[1], fl);
              if (plc.x < 0 || plc.x > W()) continue;
              ctx.globalAlpha = la;
              ctx.strokeStyle = 'rgba(4,5,12,0.9)';
              ctx.strokeText(sl.suns[c2].name, plc.x + 10, plc.y - 8);
              ctx.fillStyle = '#e2e7f4';
              ctx.fillText(sl.suns[c2].name, plc.x + 10, plc.y - 8);
            }
            ctx.globalAlpha = 1;
          } else {
            var pl = project(sl.perp, sl.z, fl);
            if (pl.x >= 0 && pl.x <= W()) {
              ctx.globalAlpha = la;
              ctx.strokeStyle = 'rgba(4,5,12,0.9)';
              ctx.strokeText(sl.name, pl.x + 10, pl.y - 8);
              ctx.fillStyle = '#e2e7f4';
              ctx.fillText(sl.name, pl.x + 10, pl.y - 8);
              ctx.globalAlpha = 1;
            }
          }
        }
      }

      ctx.restore();                         // level again for the flashes, HUD and maps

      // departure: the drive engages with a flash
      if (ph.depart > 0.5 && !reduceMotion) {
        ctx.globalCompositeOperation = 'lighter';
        ctx.globalAlpha = 0.5 * Math.pow(ph.depart, 6);
        ctx.fillStyle = '#dfe9ff';
        ctx.fillRect(0, 0, W(), H());
        ctx.globalAlpha = 1;
      }

      // arrival flash when the camera reaches the endpoint star: soft on a
      // clean arrival, hard when a bubble catches you short
      if (t >= scene.endProj - (scene.blocked ? near : 0)) {
        arrived += dt;
        if (!reduceMotion) {
          var r = arrived * 900;
          ctx.globalCompositeOperation = 'source-over';
          ctx.globalAlpha = Math.max(0, 1 - arrived * 1.2) * (scene.blocked ? 1 : 0.45);
          ctx.fillStyle = scene.blocked ? '#ff7a4d' : '#9fd2ff';
          ctx.beginPath(); ctx.arc(W() / 2, H() / 2, r, 0, 6.2832); ctx.fill();
          ctx.globalAlpha = 1;
        }
        if (arrived > 1.1) {
          running = false;
          if (opts.onArrive) opts.onArrive(scene);
          return;
        }
      }

      // HUD (top-left, clear of the bottom-corner minimaps)
      ctx.globalCompositeOperation = 'source-over';
      ctx.fillStyle = '#cdd3e0'; ctx.font = '12px monospace';
      var pct = Math.min(100, (t / scene.endProj) * 100);
      ctx.fillText(Math.round(t) + ' / ' + Math.round(scene.endProj) + ' GU  (' +
        Math.round(pct) + '%)', 10, 20);

      // top-down picture-in-picture: full route (left) + tracking radar (right)
      if (opts.minimaps !== false) {
        drawPanel(panelRect('left'), 'FULL ROUTE', fullRouteBody);
        drawPanel(panelRect('right'), 'RADAR', radarBody);
      }

      if (running) raf = global.requestAnimationFrame(frame);
    }

    // seek draws one still frame at gu along the route (for scrubbing and
    // for checking a moment of a flight without playing up to it).
    function still() { last = 0; seeking = true; frame(0); seeking = false; }
    function seek(gu) {
      pause(); t = Math.max(0, gu); arrived = 0; prev = {};
      still();
    }

    function play() { if (!running) { running = true; last = 0; raf = global.requestAnimationFrame(frame); } }
    function pause() { running = false; if (raf) global.cancelAnimationFrame(raf); }
    function replay() { pause(); t = startAt; arrived = 0; prev = {}; play(); }
    function setSpeedMul(m) { speed = baseSpeed * m; } // live speed adjust
    function destroy() { pause(); global.removeEventListener('resize', resize); }

    resize();
    global.addEventListener('resize', resize);
    return {
      play: play, pause: pause, replay: replay, seek: seek,
      setSpeedMul: setSpeedMul, destroy: destroy, scene: scene,
      position: function () { return { t: t, cam: cam }; }
    };
  }

  var api = {
    playWarp: playWarp,
    // exposed for inspection/testing:
    hashStr: hashStr, seededHeight: seededHeight,
    classToColor: classToColor, classToSize: classToSize, buildScene: buildScene,
    parseClass: parseClass, starKind: starKind,
    layoutBodies: layoutBodies, detailLevel: detailLevel,
    DIORAMA_R: DIORAMA_R, PLANE_TILT: PLANE_TILT,
    planetLook: planetLook, hazeLook: hazeLook, ringLook: ringLook,
    lensOffset: lensOffset, beamAngle: beamAngle,
    passIntensity: passIntensity, phase: phase
  };
  if (typeof module !== 'undefined' && module.exports) module.exports = api;
  global.Warp = api;
})(typeof window !== 'undefined' ? window : typeof globalThis !== 'undefined' ? globalThis : this);
