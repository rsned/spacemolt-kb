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
