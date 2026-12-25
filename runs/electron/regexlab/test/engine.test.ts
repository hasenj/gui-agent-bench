import assert from 'node:assert/strict';
import test from 'node:test';

import {
  applyReplacement,
  evaluateRegex,
  extractGroupNames,
  formatDuration,
} from '../src/engine.js';
import {
  buildPreviewTokens,
  flattenPreviewTokens,
} from '../src/highlighter.js';
import { DEFAULT_PRESET_ID, getPresetById, PRESETS } from '../src/presets.js';

test('extractGroupNames handles named, numbered, non-capturing, escaped, and char classes', () => {
  const pattern =
    '\\(literal\\)[(not-a-group)](?:noncap)(?=ahead)(?<=behind)(?<first>\\w+)-(\\d+)-(?<last>[a-z]+)';
  const names = extractGroupNames(pattern);
  assert.deepEqual(names, ['first', null, 'last']);
});

test('evaluateRegex reports invalid syntax cleanly without throwing', () => {
  const res = evaluateRegex('([unclosed', { i: false, m: false, s: false }, 'abc');
  assert.equal(res.valid, false);
  assert.equal(res.empty, false);
  assert.ok(res.error && res.error.length > 0);
  assert.equal(res.matches.length, 0);
});

test('evaluateRegex handles empty pattern gracefully', () => {
  const res = evaluateRegex('', { i: false, m: false, s: false }, 'hello');
  assert.equal(res.valid, true);
  assert.equal(res.empty, true);
  assert.equal(res.matches.length, 0);
});

test('evaluateRegex honors i, m, and s flags', () => {
  const text = 'Alpha\nBeta';

  const caseSensitive = evaluateRegex('alpha', { i: false, m: false, s: false }, text);
  assert.equal(caseSensitive.matches.length, 0);

  const caseInsensitive = evaluateRegex('alpha', { i: true, m: false, s: false }, text);
  assert.equal(caseInsensitive.matches.length, 1);
  assert.equal(caseInsensitive.matches[0].text, 'Alpha');

  const noMultiline = evaluateRegex('^Beta$', { i: false, m: false, s: false }, text);
  assert.equal(noMultiline.matches.length, 0);

  const multiline = evaluateRegex('^Beta$', { i: false, m: true, s: false }, text);
  assert.equal(multiline.matches.length, 1);

  const noDotAll = evaluateRegex('Alpha.Beta', { i: false, m: false, s: false }, text);
  assert.equal(noDotAll.matches.length, 0);

  const dotAll = evaluateRegex('Alpha.Beta', { i: false, m: false, s: true }, text);
  assert.equal(dotAll.matches.length, 1);
});

test('evaluateRegex extracts exact spans for full matches and named/numbered capture groups', () => {
  const text = 'user=alice id=42';
  const res = evaluateRegex(
    '(?<key>\\w+)=(\\w+)',
    { i: false, m: false, s: false },
    text
  );
  assert.equal(res.valid, true);
  assert.equal(res.patternGroupCount, 2);
  assert.equal(res.matches.length, 2);

  const first = res.matches[0];
  assert.equal(first.text, 'user=alice');
  assert.equal(first.start, 0);
  assert.equal(first.end, 10);
  assert.equal(first.groups.length, 2);
  assert.deepEqual(first.groups[0], {
    index: 1,
    name: 'key',
    value: 'user',
    start: 0,
    end: 4,
  });
  assert.deepEqual(first.groups[1], {
    index: 2,
    name: null,
    value: 'alice',
    start: 5,
    end: 10,
  });
});

test('evaluateRegex handles zero-length matches without infinite loop', () => {
  const res = evaluateRegex('^', { i: false, m: true, s: false }, 'a\nb\nc');
  assert.equal(res.valid, true);
  assert.equal(res.matches.length, 3);
  assert.deepEqual(
    res.matches.map((m) => [m.start, m.end]),
    [
      [0, 0],
      [2, 2],
      [4, 4],
    ]
  );
});

test('buildPreviewTokens preserves exact input text and highlights nested capture groups', () => {
  const text = 'date: 2026-12-26 end';
  const res = evaluateRegex(
    '(?<full>(?<yr>\\d{4})-(?<mo>\\d{2})-(?<dy>\\d{2}))',
    { i: false, m: false, s: false },
    text
  );
  const tokens = buildPreviewTokens(text, res.matches);
  assert.equal(flattenPreviewTokens(tokens), text);

  const matchToken = tokens.find((t) => t.kind === 'match');
  assert.ok(matchToken && matchToken.kind === 'match');
  // Innermost groups should win for digits, while '-' falls back to outer group $1
  assert.deepEqual(
    matchToken.parts.map((p) => [p.text, p.groupIndex, p.groupName]),
    [
      ['2026', 2, 'yr'],
      ['-', 1, 'full'],
      ['12', 3, 'mo'],
      ['-', 1, 'full'],
      ['26', 4, 'dy'],
    ]
  );
});

test('applyReplacement supports numbered groups, named groups, and escape sequences', () => {
  const text = 'foo=1 bar=2';
  const res = applyReplacement(
    '(?<k>\\w+)=(\\d+)',
    { i: false, m: false, s: false },
    text,
    '$<k>:$2\\n'
  );
  assert.equal(res.valid, true);
  assert.equal(res.replacementCount, 2);
  assert.equal(res.output, 'foo:1\n bar:2\n');
});

test('all built-in presets compile, match, highlight losslessly, and replace cleanly', () => {
  assert.ok(PRESETS.length >= 5);
  const defaultPreset = getPresetById(DEFAULT_PRESET_ID);
  assert.equal(defaultPreset.name, 'HTTP Access Logs');

  for (const preset of PRESETS) {
    const evalRes = evaluateRegex(preset.pattern, preset.flags, preset.sampleText);
    assert.equal(evalRes.valid, true, `Preset ${preset.id} failed: ${evalRes.error}`);
    assert.ok(
      evalRes.matches.length >= 3,
      `Preset ${preset.id} expected >= 3 matches, got ${evalRes.matches.length}`
    );
    assert.ok(
      evalRes.patternGroupCount >= 2,
      `Preset ${preset.id} expected >= 2 capture groups`
    );

    const tokens = buildPreviewTokens(preset.sampleText, evalRes.matches);
    assert.equal(
      flattenPreviewTokens(tokens),
      preset.sampleText,
      `Preset ${preset.id} highlighter must preserve exact input text`
    );

    const repRes = applyReplacement(
      preset.pattern,
      preset.flags,
      preset.sampleText,
      preset.replacement
    );
    assert.equal(repRes.valid, true);
    assert.equal(repRes.replacementCount, evalRes.matches.length);
    assert.notEqual(repRes.output, preset.sampleText);
  }
});

test('formatDuration formats sub-millisecond and millisecond durations clearly', () => {
  assert.equal(formatDuration(0.01), '< 0.1 ms');
  assert.match(formatDuration(0.142), /µs$/);
  assert.match(formatDuration(2.345), /ms$/);
  assert.equal(formatDuration(150.4), '150 ms');
});
