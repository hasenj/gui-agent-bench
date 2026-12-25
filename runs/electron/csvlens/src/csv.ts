import type { SortState } from './types';

export interface ParsedCsv {
  headers: string[];
  rows: string[][];
}

/**
 * Fast, RFC 4180-compliant CSV parser supporting CRLF/LF, quoted fields,
 * escaped quotes (""), and embedded commas/newlines.
 */
export function parseCsv(input: string): ParsedCsv {
  if (!input || input.length === 0) {
    return { headers: [], rows: [] };
  }

  let i = input.charCodeAt(0) === 0xfeff ? 1 : 0; // Strip UTF-8 BOM
  const len = input.length;
  const records: string[][] = [];
  let row: string[] = [];

  while (i < len) {
    const ch = input.charCodeAt(i);

    if (ch === 34) {
      // Quoted field (")
      i++;
      let field = '';
      let segStart = i;
      while (i < len) {
        if (input.charCodeAt(i) === 34) {
          if (i + 1 < len && input.charCodeAt(i + 1) === 34) {
            field += input.slice(segStart, i) + '"';
            i += 2;
            segStart = i;
          } else {
            field += input.slice(segStart, i);
            i++;
            break;
          }
        } else {
          i++;
        }
      }
      row.push(field);

      // Consume delimiter or line ending after closing quote
      if (i < len) {
        const next = input.charCodeAt(i);
        if (next === 44) {
          i++;
          if (i === len) {
            row.push('');
          }
        } else if (next === 13) {
          i++;
          if (i < len && input.charCodeAt(i) === 10) i++;
          records.push(row);
          row = [];
        } else if (next === 10) {
          i++;
          records.push(row);
          row = [];
        }
      }
    } else {
      // Unquoted field
      const start = i;
      while (i < len) {
        const c = input.charCodeAt(i);
        if (c === 44 || c === 10 || c === 13) break;
        i++;
      }
      const field = input.slice(start, i);
      if (i < len) {
        const delim = input.charCodeAt(i);
        if (delim === 44) {
          row.push(field);
          i++;
          if (i === len) {
            row.push('');
          }
        } else {
          // End of line: ignore completely blank trailing line
          if (field.length > 0 || row.length > 0) {
            row.push(field);
            records.push(row);
            row = [];
          }
          i++;
          if (delim === 13 && i < len && input.charCodeAt(i) === 10) {
            i++;
          }
        }
      } else {
        if (field.length > 0 || row.length > 0) {
          row.push(field);
        }
      }
    }
  }

  if (row.length > 0) {
    records.push(row);
  }

  if (records.length === 0) {
    return { headers: [], rows: [] };
  }

  const headers = records[0].map((h, idx) => {
    const trimmed = h.trim();
    return trimmed.length > 0 ? trimmed : `Column ${idx + 1}`;
  });
  const colCount = headers.length;
  const rows: string[][] = new Array(records.length - 1);

  for (let r = 1; r < records.length; r++) {
    const rec = records[r];
    if (rec.length === colCount) {
      rows[r - 1] = rec;
    } else if (rec.length < colCount) {
      const padded = rec.slice();
      while (padded.length < colCount) padded.push('');
      rows[r - 1] = padded;
    } else {
      rows[r - 1] = rec.slice(0, colCount);
    }
  }

  return { headers, rows };
}

const NUMERIC_PATTERN = /^[+-]?\$?\s*(?:\d{1,3}(?:,\d{3})+|\d+)(?:\.\d+)?%?$/;

/**
 * Parses a numeric cell value (supports optional currency sign, commas, percent).
 * Returns NaN if the value is not strictly numeric.
 */
export function parseNumericValue(raw: string): number {
  const trimmed = raw.trim();
  if (trimmed.length === 0) return Number.NaN;
  if (!NUMERIC_PATTERN.test(trimmed)) return Number.NaN;
  const cleaned = trimmed.replace(/[$,%\s]/g, '');
  const val = Number(cleaned);
  return Number.isFinite(val) ? val : Number.NaN;
}

/**
 * Detects which columns contain numeric values by sampling across the dataset.
 */
export function detectNumericColumns(headers: string[], rows: string[][]): boolean[] {
  const colCount = headers.length;
  const result = new Array<boolean>(colCount).fill(false);
  if (rows.length === 0) return result;

  const sampleLimit = 500;
  const step = Math.max(1, Math.floor(rows.length / sampleLimit));

  for (let c = 0; c < colCount; c++) {
    let seenNonEmpty = 0;
    let validNumeric = true;
    for (let r = 0; r < rows.length; r += step) {
      const val = rows[r][c];
      if (!val || val.trim().length === 0) continue;
      seenNonEmpty++;
      if (Number.isNaN(parseNumericValue(val))) {
        validNumeric = false;
        break;
      }
    }
    result[c] = seenNonEmpty > 0 && validNumeric;
  }

  return result;
}

const PREFERRED_FILTER_NAMES = ['status', 'state', 'category', 'region', 'type', 'priority', 'tier'];

/**
 * Picks the best categorical filter column (prefers "status" when present)
 * and extracts its sorted unique non-empty values.
 */
export function detectFilterColumn(
  headers: string[],
  rows: string[][],
  numericColumns: boolean[],
): { columnIndex: number; values: string[] } {
  if (headers.length === 0 || rows.length === 0) {
    return { columnIndex: -1, values: [] };
  }

  const lowerHeaders = headers.map((h) => h.toLowerCase());

  const collectUnique = (colIndex: number, maxUnique: number): string[] | null => {
    const set = new Set<string>();
    for (let r = 0; r < rows.length; r++) {
      const v = rows[r][colIndex]?.trim();
      if (v) {
        set.add(v);
        if (set.size > maxUnique) return null;
      }
    }
    if (set.size < 2) return null;
    return Array.from(set).sort((a, b) => a.localeCompare(b));
  };

  for (const name of PREFERRED_FILTER_NAMES) {
    const idx = lowerHeaders.indexOf(name);
    if (idx !== -1) {
      const values = collectUnique(idx, 40);
      if (values) return { columnIndex: idx, values };
    }
  }

  for (let c = 0; c < headers.length; c++) {
    if (numericColumns[c]) continue;
    const values = collectUnique(c, 25);
    if (values) return { columnIndex: c, values };
  }

  return { columnIndex: -1, values: [] };
}

/**
 * Precomputes lowercased search strings per row separated by ASCII unit separator
 * so substring matching never accidentally bridges adjacent columns.
 */
export function buildSearchIndex(rows: string[][]): string[] {
  const index = new Array<string>(rows.length);
  for (let i = 0; i < rows.length; i++) {
    index[i] = rows[i].join('\x1f').toLowerCase();
  }
  return index;
}

export interface FilterSortOptions {
  query: string;
  filterColumnIndex: number;
  filterValue: string;
  sort: SortState | null;
  numericColumns: boolean[];
}

/**
 * Filters row indices by categorical column and case-insensitive substring query,
 * then applies numeric-aware or lexicographical sorting.
 */
export function filterAndSortIndices(
  rows: string[][],
  searchIndex: string[],
  options: FilterSortOptions,
): number[] {
  const { query, filterColumnIndex, filterValue, sort, numericColumns } = options;
  const q = query.trim().toLowerCase();
  const hasQuery = q.length > 0;
  const hasFilter = filterColumnIndex >= 0 && filterValue.length > 0;

  const indices: number[] = [];
  for (let i = 0; i < rows.length; i++) {
    if (hasFilter && rows[i][filterColumnIndex]?.trim() !== filterValue) {
      continue;
    }
    if (hasQuery && !searchIndex[i].includes(q)) {
      continue;
    }
    indices.push(i);
  }

  if (!sort || sort.columnIndex < 0 || indices.length <= 1) {
    return indices;
  }

  const col = sort.columnIndex;
  const dir = sort.direction === 'asc' ? 1 : -1;

  if (numericColumns[col]) {
    const numCache = new Float64Array(rows.length);
    for (let i = 0; i < indices.length; i++) {
      const idx = indices[i];
      numCache[idx] = parseNumericValue(rows[idx][col] ?? '');
    }
    indices.sort((a, b) => {
      const va = numCache[a];
      const vb = numCache[b];
      const aNan = Number.isNaN(va);
      const bNan = Number.isNaN(vb);
      if (aNan && bNan) return a - b;
      if (aNan) return 1;
      if (bNan) return -1;
      if (va !== vb) return (va - vb) * dir;
      return a - b;
    });
  } else {
    const strCache = new Array<string>(rows.length);
    for (let i = 0; i < indices.length; i++) {
      const idx = indices[i];
      strCache[idx] = (rows[idx][col] ?? '').toLowerCase();
    }
    indices.sort((a, b) => {
      const sa = strCache[a];
      const sb = strCache[b];
      if (sa < sb) return -dir;
      if (sa > sb) return dir;
      return a - b;
    });
  }

  return indices;
}

/**
 * Escapes and serializes headers + selected rows to RFC 4180 CSV format.
 */
export function serializeCsv(
  headers: string[],
  rows: string[][],
  rowIndices?: number[],
): string {
  const escapeCell = (val: string): string => {
    if (
      val.includes(',') ||
      val.includes('"') ||
      val.includes('\n') ||
      val.includes('\r')
    ) {
      return `"${val.replace(/"/g, '""')}"`;
    }
    return val;
  };

  const count = rowIndices ? rowIndices.length : rows.length;
  const lines = new Array<string>(count + 1);
  lines[0] = headers.map(escapeCell).join(',');

  if (rowIndices) {
    for (let i = 0; i < rowIndices.length; i++) {
      const row = rows[rowIndices[i]];
      lines[i + 1] = row ? row.map(escapeCell).join(',') : '';
    }
  } else {
    for (let i = 0; i < rows.length; i++) {
      lines[i + 1] = rows[i].map(escapeCell).join(',');
    }
  }

  return lines.join('\n') + '\n';
}
