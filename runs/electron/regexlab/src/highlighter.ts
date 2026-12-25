import type { CaptureGroup, RegexMatch } from './engine.js';

export interface MatchPart {
  text: string;
  groupIndex: number | null;
  groupName: string | null;
}

export interface PlainToken {
  kind: 'plain';
  text: string;
}

export interface MatchToken {
  kind: 'match';
  matchIndex: number;
  start: number;
  end: number;
  isEmpty: boolean;
  parts: MatchPart[];
}

export type PreviewToken = PlainToken | MatchToken;

/**
 * Splits a single match into contiguous non-overlapping parts annotated with
 * the innermost participating capture group (if any).
 */
export function buildMatchParts(text: string, match: RegexMatch): MatchPart[] {
  if (match.start === match.end) {
    return [];
  }

  const validGroups: Array<CaptureGroup & { start: number; end: number }> = [];
  for (const g of match.groups) {
    if (
      g.start !== null &&
      g.end !== null &&
      g.start >= match.start &&
      g.end <= match.end &&
      g.end > g.start
    ) {
      validGroups.push({
        ...g,
        start: g.start,
        end: g.end,
      });
    }
  }

  if (validGroups.length === 0) {
    return [
      {
        text: text.slice(match.start, match.end),
        groupIndex: null,
        groupName: null,
      },
    ];
  }

  const boundarySet = new Set<number>([match.start, match.end]);
  for (const g of validGroups) {
    boundarySet.add(g.start);
    boundarySet.add(g.end);
  }
  const boundaries = Array.from(boundarySet).sort((a, b) => a - b);

  const parts: MatchPart[] = [];

  for (let i = 0; i < boundaries.length - 1; i++) {
    const segStart = boundaries[i];
    const segEnd = boundaries[i + 1];
    if (segEnd <= segStart) continue;

    // Pick the innermost capture group covering [segStart, segEnd)
    let chosen: (CaptureGroup & { start: number; end: number }) | null = null;
    for (const g of validGroups) {
      if (g.start <= segStart && g.end >= segEnd) {
        if (!chosen) {
          chosen = g;
        } else {
          const chosenLen = chosen.end - chosen.start;
          const candidateLen = g.end - g.start;
          if (
            candidateLen < chosenLen ||
            (candidateLen === chosenLen && g.index > chosen.index)
          ) {
            chosen = g;
          }
        }
      }
    }

    const segText = text.slice(segStart, segEnd);
    const groupIndex = chosen ? chosen.index : null;
    const groupName = chosen ? chosen.name : null;

    const prev = parts[parts.length - 1];
    if (prev && prev.groupIndex === groupIndex && prev.groupName === groupName) {
      prev.text += segText;
    } else {
      parts.push({
        text: segText,
        groupIndex,
        groupName,
      });
    }
  }

  return parts;
}

/**
 * Builds an ordered list of plain and match tokens spanning the entire input text
 * with zero dropped or duplicated characters.
 */
export function buildPreviewTokens(
  text: string,
  matches: RegexMatch[]
): PreviewToken[] {
  if (matches.length === 0) {
    return text.length > 0 ? [{ kind: 'plain', text }] : [];
  }

  const tokens: PreviewToken[] = [];
  let cursor = 0;

  for (const match of matches) {
    if (match.start < cursor) {
      continue;
    }
    if (match.start > cursor) {
      tokens.push({
        kind: 'plain',
        text: text.slice(cursor, match.start),
      });
    }

    tokens.push({
      kind: 'match',
      matchIndex: match.index,
      start: match.start,
      end: match.end,
      isEmpty: match.start === match.end,
      parts: buildMatchParts(text, match),
    });

    cursor = match.end;
  }

  if (cursor < text.length) {
    tokens.push({
      kind: 'plain',
      text: text.slice(cursor),
    });
  }

  return tokens;
}

/**
 * Reconstructs plain text from preview tokens (useful for invariant testing).
 */
export function flattenPreviewTokens(tokens: PreviewToken[]): string {
  let out = '';
  for (const tok of tokens) {
    if (tok.kind === 'plain') {
      out += tok.text;
    } else {
      for (const part of tok.parts) {
        out += part.text;
      }
    }
  }
  return out;
}
