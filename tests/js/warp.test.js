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
