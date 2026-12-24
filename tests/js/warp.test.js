'use strict';
const test = require('node:test');
const assert = require('node:assert');
const W = require('../../kb/warp.js');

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
  assert.strictEqual(W.starKind('NS'), 'ns');
});

test('colour blends by digit', () => {
  assert.strictEqual(W.classToColor('G5V'), '#fff4a0'); // pure G
  assert.notStrictEqual(W.classToColor('G0V'), W.classToColor('G9V'));
  assert.strictEqual(W.classToColor(''), '#c8ccd8'); // unchanged fallback
  assert.match(W.classToColor('NS'), /^#[0-9a-f]{6}$/);
  for (const c of ['O9I', 'B2III', 'M9V', 'WR', 'DA', 'DAV', 'BH', 'K2 III', 'zz']) {
    assert.match(W.classToColor(c), /^#[0-9a-f]{6}$/, c);
  }
});

test('size orders by true radius, compressed', () => {
  const s = W.classToSize;
  assert.ok(s('M5V') < s('G2V') && s('G2V') < s('A0V') && s('A0V') < s('K2III'));
  assert.ok(s('K2III') < s('M2Ib') && s('M2Ib') < s('M2Ia'));
  assert.ok(s('M2Ia') / s('M5V') > 6 && s('M2Ia') / s('M5V') < 16);
  assert.ok(s('DA') < s('M5V') && s('NS') < s('DA'));
  assert.strictEqual(s(''), 1);
  assert.ok(Number.isFinite(s('zz')) && s('zz') > 0);
});

const sys = {id: 'x', bodies: [
  {t: 'p', c: 'terran', x: 1, y: 0}, {t: 'p', c: 'jovian', x: 0, y: 4},
  {t: 'a', c: 'metallic', x: -16, y: 0}, {t: 'q', c: '', x: 2, y: 2}]};

test('layout: outermost at DIORAMA_R, order and bearing kept, unknown dropped', () => {
  const b = W.layoutBodies(sys);
  assert.strictEqual(b.length, 3);
  assert.strictEqual(W.DIORAMA_R, 85);
  assert.ok(Math.abs(b[2].r - 85) < 1e-9);
  assert.ok(b[0].r < b[1].r && b[1].r < b[2].r);
  assert.ok(Math.abs(b[0].r - 85 * Math.sqrt(1 / 16)) < 1e-9); // sqrt compression
  assert.ok(Math.abs(b[1].ang - b[0].ang - Math.PI / 2) < 1e-9); // relative bearing kept
  assert.ok(Math.abs(b[2].dz) <= 85 * W.PLANE_TILT + 1e-9);
  assert.deepStrictEqual([b[0].t, b[0].c], ['p', 'terran']);
  assert.ok(Number.isInteger(b[0].seed) && b[0].seed !== b[1].seed);
});

test('layout is deterministic and survives degenerate input', () => {
  assert.deepStrictEqual(W.layoutBodies(sys), W.layoutBodies(sys));
  assert.deepStrictEqual(W.layoutBodies({id: 'n'}), []);
  for (const bodies of [[{t: 'p', c: '', x: 0, y: 0}], [{t: 'p', c: '', x: 2, y: 0}],
    [{t: 'p', c: '', x: 2, y: 0}, {t: 'a', c: '', x: 0, y: 2}]]) {
    const out = W.layoutBodies({id: 'd', bodies});
    assert.strictEqual(out.length, bodies.length);
    for (const o of out) {
      assert.ok(Number.isFinite(o.dperp) && Number.isFinite(o.dz) && Number.isFinite(o.r));
    }
  }
});

test('detailLevel', () => {
  assert.strictEqual(W.detailLevel(0), 2);
  assert.strictEqual(W.detailLevel(600), 1.5);
  assert.strictEqual(W.detailLevel(1000), 1);
  assert.strictEqual(W.detailLevel(1500), 0.5);
  assert.strictEqual(W.detailLevel(5000), 0);
});

test('buildScene attaches bodies and leaves capture alone', () => {
  const o = {id: 'o', x: 0, y: 0}, d = {id: 'd', x: 1000, y: 0};
  const sc = W.buildScene(o, d, [o, d, Object.assign({x: 500, y: 50}, sys)], {});
  assert.strictEqual(sc.endStar, 'x');
  assert.strictEqual(sc.stars.find(s => s.id === 'x').bodies.length, 3);
  assert.deepStrictEqual(sc.stars.find(s => s.id === 'd').bodies, []);
});

const HEX = /^#[0-9a-f]{6}$/;

test('planetLook', () => {
  assert.deepStrictEqual(W.planetLook('nope'), {color: '#9aa3ad', size: 1, banded: false, glow: false});
  const j = W.planetLook('jovian');
  assert.strictEqual(j.size, 2.2); assert.strictEqual(j.banded, true);
  assert.strictEqual(W.planetLook('ice_giant').size, 1.7);
  assert.strictEqual(W.planetLook('ice_giant').banded, true);
  assert.strictEqual(W.planetLook('lava_world').glow, true);
  for (const c of ['scorched', 'arid', 'terran', 'tundra', 'jovian', 'glacial', 'ice_world',
    'ice_giant', 'oceanic', 'super_terran', 'hothouse', 'lava_world', '']) {
    assert.match(W.planetLook(c).color, HEX, c);
  }
  assert.notStrictEqual(W.planetLook('terran').color, W.planetLook('scorched').color);
});

test('hazeLook', () => {
  assert.strictEqual(W.hazeLook('g', 'emission', 1).radius, 30);
  assert.strictEqual(W.hazeLook('g', 'emission', 1).color, '#ff5a7a');
  assert.strictEqual(W.hazeLook('n', 'dark', 1).dark, true);
  assert.strictEqual(W.hazeLook('n', 'emission', 1).dark, false);
  assert.strictEqual(W.hazeLook('n', 'supernova_remnant', 1).shell, true);
  assert.strictEqual(W.hazeLook('n', 'reflection', 1).color, '#6ea8ff');
  for (const seed of [0, 1, 77, 4294967295]) {
    const r = W.hazeLook('n', 'emission', seed).radius;
    assert.ok(r >= 150 && r <= 300, String(r));
  }
  for (const c of ['molecular_cloud', 'atmospheric', 'stellar_nursery', 'dark', '', 'zz']) {
    assert.match(W.hazeLook('n', c, 3).color, HEX, c);
  }
});

test('ringLook', () => {
  assert.deepStrictEqual(W.ringLook('a', 'metallic'), {color: '#b9bcc4', count: 90});
  assert.deepStrictEqual(W.ringLook('a', ''), {color: '#a39c92', count: 90});
  assert.strictEqual(W.ringLook('a', 'carbonaceous').color, '#6b6660');
  assert.strictEqual(W.ringLook('a', 'silicate').color, '#c9b48a');
  assert.deepStrictEqual(W.ringLook('i', 'kuiper'), {color: '#cfe8ff', count: 45});
});

test('lensOffset pushes outward and dies off', () => {
  const [ox, oy] = W.lensOffset(30, 0, 10);
  assert.ok(ox > 0 && oy === 0);
  assert.ok(W.lensOffset(15, 0, 10)[0] > ox);
  assert.deepStrictEqual(W.lensOffset(81, 0, 10), [0, 0]);
  assert.ok(Number.isFinite(W.lensOffset(0, 0, 10)[0]));
  const [dx, dy] = W.lensOffset(-12, 16, 10); // radially outward in any direction
  assert.ok(dx < 0 && dy > 0 && Math.abs(dx / dy + 12 / 16) < 1e-9);
});

test('beamAngle is periodic per seed', () => {
  const a = W.beamAngle(7, 0), b = W.beamAngle(7, 10);
  assert.ok(Number.isFinite(a) && Number.isFinite(b));
  assert.notStrictEqual(W.beamAngle(7, 0.2), a);
  for (const seed of [0, 7, 12345]) {
    // one full turn takes between 0.7 and 1.6 seconds
    const turnsIn16 = (W.beamAngle(seed, 1.6) - W.beamAngle(seed, 0)) / (2 * Math.PI);
    assert.ok(turnsIn16 >= 1 - 1e-9 && turnsIn16 <= 1.6 / 0.7 + 1e-9, String(turnsIn16));
  }
});

test('passIntensity', () => {
  assert.strictEqual(W.passIntensity(0), 1);
  assert.strictEqual(W.passIntensity(30), 0.5);
  assert.strictEqual(W.passIntensity(60), 0);
  assert.strictEqual(W.passIntensity(500), 0);
  assert.strictEqual(W.passIntensity(-5), 1);
});

test('phase', () => {
  assert.deepStrictEqual(W.phase(0, 3000), {depart: 1, arrive: 0});
  assert.deepStrictEqual(W.phase(125, 3000), {depart: 0.5, arrive: 0});
  assert.deepStrictEqual(W.phase(2850, 3000), {depart: 0, arrive: 0.5});
  assert.deepStrictEqual(W.phase(3000, 3000), {depart: 0, arrive: 1});
  assert.deepStrictEqual(W.phase(9000, 3000), {depart: 0, arrive: 1});
  const short = W.phase(100, 200); // route shorter than both ramps
  assert.ok(short.depart >= 0 && short.depart <= 1 && short.arrive >= 0 && short.arrive <= 1);
});

// ---- frame(): whole flights driven against a recording stub canvas ----
function flight(from, to, extra) {
  const noop = () => {};
  const log = {orangeFills: 0, blueFills: 0, maxDepth: 0, depth: 0};
  function mkctx() {
    const state = {};
    return new Proxy(state, {
      get(t, k) {
        if (k in t) return t[k];
        if (k === 'createRadialGradient' || k === 'createLinearGradient') return () => ({addColorStop: noop});
        if (k === 'measureText') return () => ({width: 50});
        if (k === 'getImageData' || k === 'createImageData') {
          return (a, b, w, h) => ({data: new Uint8ClampedArray((w || a) * (h || b) * 4), width: w || a, height: h || b});
        }
        if (k === 'save') return () => { log.depth++; log.maxDepth = Math.max(log.maxDepth, log.depth); };
        if (k === 'restore') return () => { log.depth--; };
        // only a large disc is a flash; the minimaps use the same colours for dots
        if (k === 'arc') return (x, y, r) => { t.lastArc = r; };
        if (k === 'fill') return () => {
          if (t.lastArc > 80 && t.fillStyle === '#ff7a4d') log.orangeFills++;
          if (t.lastArc > 80 && t.fillStyle === '#9fd2ff') log.blueFills++;
        };
        return noop;
      },
      set(t, k, v) { t[k] = v; return true; }
    });
  }
  const doc = {};
  function mkcanvas() {
    const ctx = mkctx();
    return {width: 1100, height: 540, clientWidth: 1100, clientHeight: 540, style: {}, dataset: {},
      getContext: () => ctx, getBoundingClientRect: () => ({width: 1100, height: 540, left: 0, top: 0}),
      addEventListener: noop, removeEventListener: noop, ownerDocument: doc};
  }
  doc.createElement = mkcanvas;
  let cb = null;
  const saved = {raf: global.requestAnimationFrame, caf: global.cancelAnimationFrame,
    ael: global.addEventListener, rel: global.removeEventListener};
  global.requestAnimationFrame = (f) => { cb = f; return 1; };
  global.cancelAnimationFrame = () => { cb = null; };
  global.addEventListener = noop; global.removeEventListener = noop;
  const stars = require('../../kb/systems/stars.json');
  const by = Object.fromEntries(stars.map((s) => [s.id, s]));
  let arrivedAt = null, ctrl = null;
  try {
    ctrl = W.playWarp(mkcanvas(), Object.assign({origin: by[from], dest: by[to], stars: stars, speed: 450,
      onArrive: (scene) => { arrivedAt = Object.assign({scene: scene}, ctrl.position()); }}, extra || {}));
    ctrl.play();
    let now = 1000, n = 0;
    while (cb && n < 20000) { const f = cb; cb = null; now += 1000 / 60; f(now); n++; }
    ctrl.destroy();
  } finally {
    global.requestAnimationFrame = saved.raf; global.cancelAnimationFrame = saved.caf;
    global.addEventListener = saved.ael; global.removeEventListener = saved.rel;
  }
  return {log: log, arrivedAt: arrivedAt};
}

test('a clean flight ends holding short of the destination, not past it', () => {
  const r = flight('alpheratz', 'old_clock');
  assert.ok(r.arrivedAt, 'onArrive fired');
  assert.strictEqual(r.arrivedAt.scene.blocked, false);
  const end = r.arrivedAt.scene.endProj;
  assert.strictEqual(r.arrivedAt.t, end);               // the ship stops at the star
  assert.ok(Math.abs((end - r.arrivedAt.cam) - 260) < 1); // the camera holds 260 GU short
  assert.strictEqual(r.log.depth, 0);                    // save/restore balanced
});

test('a blocked flight stops at the block and flashes orange', () => {
  const r = flight('grumium', 'haven');
  assert.strictEqual(r.arrivedAt.scene.blocked, true);
  assert.ok(r.arrivedAt.t <= r.arrivedAt.scene.endProj);
  assert.ok(r.log.orangeFills > 0);
  assert.strictEqual(r.log.depth, 0);
});

test('reduced motion draws no arrival flash, clean or blocked', () => {
  assert.strictEqual(flight('grumium', 'haven', {reduceMotion: true}).log.orangeFills, 0);
  assert.strictEqual(flight('alpheratz', 'old_clock', {reduceMotion: true}).log.blueFills, 0);
  assert.ok(flight('alpheratz', 'old_clock').log.blueFills > 0);
});

test('reduced motion holds neutron-star beams still', () => {
  assert.strictEqual(W.beamAngle(7, 3.3, true), W.beamAngle(7, 0, true));
  assert.notStrictEqual(W.beamAngle(7, 3.3), W.beamAngle(7, 0));
});

test('a supernova remnant shell is centred on the star', () => {
  const out = W.layoutBodies({id: 'hw', bodies: [
    {t: 'a', c: 'metallic', x: 2, y: 0}, {t: 'p', c: 'scorched', x: 1, y: 1},
    {t: 'n', c: 'supernova_remnant', x: 3, y: -2}, {t: 'n', c: 'emission', x: 3, y: -2}]});
  const snr = out.find((b) => b.c === 'supernova_remnant');
  assert.strictEqual(snr.dperp, 0);
  assert.strictEqual(snr.dz, 0);
  const emi = out.find((b) => b.c === 'emission');
  assert.ok(Math.hypot(emi.dperp, emi.dz) > 1); // other clouds keep their place
});
