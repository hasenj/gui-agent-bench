import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import test from 'node:test';
import {
  buildSearchIndex,
  detectFilterColumn,
  detectNumericColumns,
  filterAndSortIndices,
  parseCsv,
  parseNumericValue,
  serializeCsv,
} from '../src/csv';

test('parseCsv handles CRLF, quotes, escaped quotes, and embedded commas/newlines', () => {
  const raw =
    '\uFEFFid,name,amount,notes\r\n' +
    '1,"Acme, Corp",1250.50,"Line 1\n""Quoted"" Line 2"\r\n' +
    '2,Beta LLC,42.00,Simple note\r\n';

  const parsed = parseCsv(raw);
  assert.deepEqual(parsed.headers, ['id', 'name', 'amount', 'notes']);
  assert.equal(parsed.rows.length, 2);
  assert.deepEqual(parsed.rows[0], ['1', 'Acme, Corp', '1250.50', 'Line 1\n"Quoted" Line 2']);
  assert.deepEqual(parsed.rows[1], ['2', 'Beta LLC', '42.00', 'Simple note']);
});

test('detectNumericColumns distinguishes numeric columns from IDs and timestamps', () => {
  const headers = ['id', 'timestamp', 'amount_usd', 'status'];
  const rows = [
    ['INV-000001', '2025-01-01 00:11', '2426.53', 'Pending'],
    ['INV-000002', '2025-01-01 00:22', '331.46', 'Paid'],
    ['INV-000003', '2025-01-01 00:33', '5536.60', 'Draft'],
  ];

  assert.deepEqual(detectNumericColumns(headers, rows), [false, false, true, false]);
  assert.equal(parseNumericValue('2426.53'), 2426.53);
  assert.equal(parseNumericValue('$1,234.50'), 1234.5);
  assert.ok(Number.isNaN(parseNumericValue('INV-000001')));
  assert.ok(Number.isNaN(parseNumericValue('2025-01-01 00:11')));
});

test('filterAndSortIndices performs case-insensitive search, status filter, and numeric sort', () => {
  const headers = ['id', 'region', 'amount_usd', 'status'];
  const rows = [
    ['1', 'Osaka', '100.00', 'Paid'],
    ['2', 'Tokyo', '9.50', 'Paid'],
    ['3', 'Osaka', '25.25', 'Paid'],
    ['4', 'Osaka', '500.00', 'Overdue'],
  ];
  const numeric = detectNumericColumns(headers, rows);
  const searchIndex = buildSearchIndex(rows);

  // Filter status=Paid + search "osaka", sort numeric asc
  const asc = filterAndSortIndices(rows, searchIndex, {
    query: 'osaka',
    filterColumnIndex: 3,
    filterValue: 'Paid',
    sort: { columnIndex: 2, direction: 'asc' },
    numericColumns: numeric,
  });
  assert.deepEqual(asc, [2, 0]); // 25.25 before 100.00

  // Sort numeric desc without search
  const desc = filterAndSortIndices(rows, searchIndex, {
    query: '',
    filterColumnIndex: 3,
    filterValue: '',
    sort: { columnIndex: 2, direction: 'desc' },
    numericColumns: numeric,
  });
  assert.deepEqual(desc, [3, 0, 2, 1]); // 500, 100, 25.25, 9.50
});

test('serializeCsv round-trips special characters cleanly', () => {
  const headers = ['a', 'b', 'c'];
  const rows = [
    ['hello, world', 'say "hi"', 'multi\nline'],
    ['plain', '123.45', 'ok'],
  ];

  const csv = serializeCsv(headers, rows, [1, 0]);
  const reparsed = parseCsv(csv);
  assert.deepEqual(reparsed.headers, headers);
  assert.deepEqual(reparsed.rows, [rows[1], rows[0]]);
});

test('parses full 50,000-row sample_50k.csv fixture accurately and fast', () => {
  const fixturePath = path.resolve(__dirname, '../../../../..', 'fixtures', 'sample_50k.csv');
  const text = fs.readFileSync(fixturePath, 'utf8');
  const t0 = performance.now();
  const { headers, rows } = parseCsv(text);
  const elapsed = performance.now() - t0;

  assert.equal(headers.length, 8);
  assert.equal(rows.length, 50000);
  assert.ok(elapsed < 2000, `Expected parse < 2000ms, took ${elapsed.toFixed(1)}ms`);

  const numeric = detectNumericColumns(headers, rows);
  assert.equal(numeric[headers.indexOf('amount_usd')], true);
  assert.equal(numeric[headers.indexOf('id')], false);

  const filterCol = detectFilterColumn(headers, rows, numeric);
  assert.equal(headers[filterCol.columnIndex], 'status');
  assert.deepEqual(filterCol.values, ['Draft', 'Overdue', 'Paid', 'Pending', 'Refunded']);
});
