export interface RegexFlags {
  i: boolean;
  m: boolean;
  s: boolean;
}

export interface CaptureGroup {
  index: number;
  name: string | null;
  value: string | null;
  start: number | null;
  end: number | null;
}

export interface RegexMatch {
  index: number;
  start: number;
  end: number;
  text: string;
  groups: CaptureGroup[];
}

export interface EngineResult {
  valid: boolean;
  empty: boolean;
  error: string | null;
  flagsString: string;
  matches: RegexMatch[];
  groupNames: (string | null)[];
  patternGroupCount: number;
  totalCapturedGroups: number;
  truncated: boolean;
  durationMs: number;
}

export interface ReplaceResult {
  valid: boolean;
  error: string | null;
  output: string;
  replacementCount: number;
  durationMs: number;
}

export const MAX_MATCHES = 5000;

export function buildFlagsString(flags: RegexFlags, includeIndices = false): string {
  let out = 'g';
  if (flags.i) out += 'i';
  if (flags.m) out += 'm';
  if (flags.s) out += 's';
  if (includeIndices) out += 'd';
  return out;
}

/**
 * Extracts capturing group names in order (index 0 => $1, index 1 => $2, ...).
 * Handles escapes, character classes, and non-capturing/lookaround groups.
 */
export function extractGroupNames(pattern: string): (string | null)[] {
  const names: (string | null)[] = [];
  let inCharClass = false;

  for (let i = 0; i < pattern.length; i++) {
    const ch = pattern[i];
    if (ch === '\\') {
      i++;
      continue;
    }
    if (inCharClass) {
      if (ch === ']') {
        inCharClass = false;
      }
      continue;
    }
    if (ch === '[') {
      inCharClass = true;
      continue;
    }
    if (ch === '(') {
      if (pattern[i + 1] === '?') {
        // Named capturing group: (?<name>...) — must NOT be lookbehind (?<= or (?<!
        if (
          pattern[i + 2] === '<' &&
          pattern[i + 3] !== '=' &&
          pattern[i + 3] !== '!'
        ) {
          const closeIdx = pattern.indexOf('>', i + 3);
          if (closeIdx !== -1) {
            names.push(pattern.slice(i + 3, closeIdx));
            i = closeIdx;
            continue;
          }
        }
        // Other (?...) constructs (non-capturing, lookaround, inline modifiers) do not capture
        continue;
      }
      names.push(null);
    }
  }

  return names;
}

export function evaluateRegex(
  pattern: string,
  flags: RegexFlags,
  text: string,
  maxMatches = MAX_MATCHES
): EngineResult {
  const flagsString = buildFlagsString(flags, false);
  const startTime = performance.now();

  if (pattern.length === 0) {
    return {
      valid: true,
      empty: true,
      error: null,
      flagsString,
      matches: [],
      groupNames: [],
      patternGroupCount: 0,
      totalCapturedGroups: 0,
      truncated: false,
      durationMs: performance.now() - startTime,
    };
  }

  let regex: RegExp;
  try {
    regex = new RegExp(pattern, buildFlagsString(flags, true));
  } catch (err) {
    const message = err instanceof Error ? err.message : String(err);
    return {
      valid: false,
      empty: false,
      error: message,
      flagsString,
      matches: [],
      groupNames: [],
      patternGroupCount: 0,
      totalCapturedGroups: 0,
      truncated: false,
      durationMs: performance.now() - startTime,
    };
  }

  const groupNames = extractGroupNames(pattern);
  const matches: RegexMatch[] = [];
  let totalCapturedGroups = 0;
  let truncated = false;

  while (true) {
    const execResult = regex.exec(text);
    if (!execResult) {
      break;
    }

    if (matches.length >= maxMatches) {
      truncated = true;
      break;
    }

    const fullText = execResult[0];
    const start = execResult.index;
    const end = start + fullText.length;
    const indices = execResult.indices;

    const groups: CaptureGroup[] = [];
    for (let g = 1; g < execResult.length; g++) {
      const value = execResult[g] === undefined ? null : execResult[g];
      const span = indices?.[g];
      const gStart = span ? span[0] : null;
      const gEnd = span ? span[1] : null;
      if (value !== null) {
        totalCapturedGroups++;
      }
      groups.push({
        index: g,
        name: groupNames[g - 1] ?? null,
        value,
        start: gStart,
        end: gEnd,
      });
    }

    matches.push({
      index: matches.length,
      start,
      end,
      text: fullText,
      groups,
    });

    // Guard against zero-length matches causing an infinite loop
    if (fullText.length === 0) {
      if (regex.lastIndex >= text.length) {
        break;
      }
      regex.lastIndex++;
    }
  }

  const durationMs = performance.now() - startTime;

  return {
    valid: true,
    empty: false,
    error: null,
    flagsString,
    matches,
    groupNames,
    patternGroupCount: groupNames.length,
    totalCapturedGroups,
    truncated,
    durationMs,
  };
}

/**
 * Unescapes common control sequences (\n, \r, \t, \\) in replacement templates
 * while preserving $1, $<name>, $&, etc. for RegExp replacement.
 */
export function unescapeReplacementTemplate(template: string): string {
  let out = '';
  for (let i = 0; i < template.length; i++) {
    const ch = template[i];
    if (ch === '\\' && i + 1 < template.length) {
      const next = template[i + 1];
      if (next === 'n') {
        out += '\n';
        i++;
        continue;
      }
      if (next === 'r') {
        out += '\r';
        i++;
        continue;
      }
      if (next === 't') {
        out += '\t';
        i++;
        continue;
      }
      if (next === '\\') {
        out += '\\';
        i++;
        continue;
      }
    }
    out += ch;
  }
  return out;
}

export function applyReplacement(
  pattern: string,
  flags: RegexFlags,
  text: string,
  replacementTemplate: string
): ReplaceResult {
  const startTime = performance.now();

  if (pattern.length === 0) {
    return {
      valid: true,
      error: null,
      output: text,
      replacementCount: 0,
      durationMs: performance.now() - startTime,
    };
  }

  let regex: RegExp;
  try {
    regex = new RegExp(pattern, buildFlagsString(flags, false));
  } catch (err) {
    const message = err instanceof Error ? err.message : String(err);
    return {
      valid: false,
      error: message,
      output: text,
      replacementCount: 0,
      durationMs: performance.now() - startTime,
    };
  }

  const preparedTemplate = unescapeReplacementTemplate(replacementTemplate);
  let replacementCount = 0;
  const countRegex = new RegExp(pattern, buildFlagsString(flags, false));
  while (true) {
    const m = countRegex.exec(text);
    if (!m) break;
    replacementCount++;
    if (m[0].length === 0) {
      if (countRegex.lastIndex >= text.length) break;
      countRegex.lastIndex++;
    }
    if (replacementCount >= MAX_MATCHES) break;
  }

  const output = text.replace(regex, preparedTemplate);
  const durationMs = performance.now() - startTime;

  return {
    valid: true,
    error: null,
    output,
    replacementCount,
    durationMs,
  };
}

export function formatDuration(durationMs: number): string {
  if (durationMs < 0.05) {
    return '< 0.1 ms';
  }
  if (durationMs < 1) {
    return `${Math.round(durationMs * 1000)} µs`;
  }
  if (durationMs < 100) {
    return `${durationMs.toFixed(2)} ms`;
  }
  return `${Math.round(durationMs)} ms`;
}
