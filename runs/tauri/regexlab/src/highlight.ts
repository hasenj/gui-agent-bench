import type { CaptureGroupValue, MatchEntry, RegexFlags } from "./types";

export const GROUP_COLOR_COUNT = 6;

export function groupColorIndex(groupIndex: number): number {
  return ((groupIndex - 1) % GROUP_COLOR_COUNT + GROUP_COLOR_COUNT) % GROUP_COLOR_COUNT;
}

export function escapeHtml(input: string): string {
  return input
    .replace(/&/g, "&amp;")
    .replace(/</g, "&lt;")
    .replace(/>/g, "&gt;")
    .replace(/"/g, "&quot;")
    .replace(/'/g, "&#39;");
}

export function formatDurationUs(us: number): string {
  if (us < 1000) {
    return `${us} µs`;
  }
  const ms = us / 1000;
  if (ms < 10) {
    return `${ms.toFixed(2)} ms`;
  }
  if (ms < 100) {
    return `${ms.toFixed(1)} ms`;
  }
  return `${Math.round(ms)} ms`;
}

export function formatFlagsSummary(flags: RegexFlags): string {
  let out = "";
  if (flags.i) out += "i";
  if (flags.m) out += "m";
  if (flags.s) out += "s";
  return out || "none";
}

function buildGroupTooltip(matchIndex: number, groups: CaptureGroupValue[]): string {
  const parts = [`Match #${matchIndex}`];
  for (const g of groups) {
    const label = g.name ? `$${g.index} (${g.name})` : `$${g.index}`;
    parts.push(label);
  }
  return parts.join(" · ");
}

function renderMatchInner(text: string, match: MatchEntry): string {
  const mStart = match.utf16Start;
  const mEnd = match.utf16End;

  if (mEnd <= mStart) {
    return "";
  }

  const activeGroups = match.groups.filter(
    (g): g is CaptureGroupValue & { utf16Start: number; utf16End: number } =>
      g.matched &&
      g.utf16Start !== null &&
      g.utf16End !== null &&
      g.utf16End > g.utf16Start &&
      g.utf16Start >= mStart &&
      g.utf16End <= mEnd
  );

  if (activeGroups.length === 0) {
    return escapeHtml(text.slice(mStart, mEnd));
  }

  const pointSet = new Set<number>([mStart, mEnd]);
  for (const g of activeGroups) {
    pointSet.add(g.utf16Start);
    pointSet.add(g.utf16End);
  }
  const points = Array.from(pointSet).sort((a, b) => a - b);

  let html = "";
  for (let i = 0; i < points.length - 1; i++) {
    const segStart = points[i];
    const segEnd = points[i + 1];
    if (segEnd <= segStart) continue;

    const segText = escapeHtml(text.slice(segStart, segEnd));
    const covering = activeGroups.filter(
      (g) => g.utf16Start <= segStart && g.utf16End >= segEnd
    );

    if (covering.length === 0) {
      html += segText;
      continue;
    }

    // Choose the innermost capture group (smallest span, breaking ties by highest group index).
    covering.sort((a, b) => {
      const lenDiff = a.utf16End - a.utf16Start - (b.utf16End - b.utf16Start);
      if (lenDiff !== 0) return lenDiff;
      return b.index - a.index;
    });
    const innermost = covering[0];
    const colorIdx = groupColorIndex(innermost.index);
    const title = escapeHtml(buildGroupTooltip(match.index, covering));
    html += `<span class="hl-group hl-g-${colorIdx}" data-group-index="${innermost.index}" title="${title}">${segText}</span>`;
  }

  return html;
}

export function renderHighlightedPreview(
  text: string,
  matches: MatchEntry[],
  selectedMatchIndex: number | null
): string {
  if (text.length === 0) {
    return '<span class="preview-placeholder">Enter sample text above to inspect live highlights…</span>';
  }

  if (matches.length === 0) {
    return escapeHtml(text);
  }

  let html = "";
  let cursor = 0;

  for (const match of matches) {
    const start = Math.max(cursor, Math.min(match.utf16Start, text.length));
    const end = Math.max(start, Math.min(match.utf16End, text.length));

    if (start > cursor) {
      html += escapeHtml(text.slice(cursor, start));
    }

    const isSelected = selectedMatchIndex === match.index;
    const selectedClass = isSelected ? " is-selected" : "";
    const title = escapeHtml(`Match #${match.index} [${match.start}:${match.end}]`);

    if (end === start) {
      html += `<mark class="hl-match hl-zero-width${selectedClass}" data-match-index="${match.index}" title="${title} (empty match)"></mark>`;
    } else {
      const inner = renderMatchInner(text, match);
      html += `<mark class="hl-match${selectedClass}" data-match-index="${match.index}" title="${title}">${inner}</mark>`;
    }

    cursor = end;
  }

  if (cursor < text.length) {
    html += escapeHtml(text.slice(cursor));
  }

  return html;
}
