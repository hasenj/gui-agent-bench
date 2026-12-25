import type { SortDirection, TableRow } from "./api";

export const ROW_HEIGHT = 32;
export const GUTTER_WIDTH = 64;
export const MIN_COL_WIDTH = 72;
export const MAX_COL_WIDTH = 520;
export const MAX_VIRTUAL_HEIGHT = 8_000_000;

export interface VirtualRange {
  startIndex: number;
  endIndex: number;
  totalHeight: number;
  scale: number;
}

export function computeVirtualHeight(totalRows: number, rowHeight = ROW_HEIGHT): {
  totalHeight: number;
  scale: number;
} {
  const rawHeight = Math.max(0, totalRows) * rowHeight;
  if (rawHeight <= MAX_VIRTUAL_HEIGHT || rawHeight === 0) {
    return { totalHeight: rawHeight, scale: 1 };
  }
  return {
    totalHeight: MAX_VIRTUAL_HEIGHT,
    scale: MAX_VIRTUAL_HEIGHT / rawHeight,
  };
}

export function computeVirtualRange(
  scrollTop: number,
  viewportHeight: number,
  totalRows: number,
  rowHeight = ROW_HEIGHT,
  overscan = 12,
): VirtualRange {
  const { totalHeight, scale } = computeVirtualHeight(totalRows, rowHeight);
  if (totalRows <= 0 || viewportHeight <= 0) {
    return { startIndex: 0, endIndex: 0, totalHeight, scale };
  }

  const effectiveRowHeight = rowHeight * scale;
  const clampedScroll = Math.max(0, scrollTop);
  const firstVisible = Math.floor(clampedScroll / effectiveRowHeight);
  const visibleCount = Math.ceil(viewportHeight / rowHeight) + 1;

  const startIndex = Math.max(0, firstVisible - overscan);
  const endIndex = Math.min(totalRows, firstVisible + visibleCount + overscan);

  return { startIndex, endIndex, totalHeight, scale };
}

export function rowOffsetY(
  rowIndex: number,
  rowHeight = ROW_HEIGHT,
  scale = 1,
): number {
  return Math.round(rowIndex * rowHeight * scale);
}

export function scrollTopForRow(
  rowIndex: number,
  currentScrollTop: number,
  viewportHeight: number,
  totalRows: number,
  rowHeight = ROW_HEIGHT,
): number {
  if (totalRows <= 0 || viewportHeight <= 0) {
    return 0;
  }
  const { scale } = computeVirtualHeight(totalRows, rowHeight);
  const top = rowIndex * rowHeight * scale;
  const bottom = top + rowHeight;

  if (top < currentScrollTop) {
    return top;
  }
  if (bottom > currentScrollTop + viewportHeight) {
    return Math.max(0, bottom - viewportHeight);
  }
  return currentScrollTop;
}

export function nextSortState(
  currentCol: number | null,
  currentDir: SortDirection | null,
  clickedCol: number,
): { sortCol: number; sortDir: SortDirection } {
  if (currentCol === clickedCol) {
    return {
      sortCol: clickedCol,
      sortDir: currentDir === "asc" ? "desc" : "asc",
    };
  }
  return { sortCol: clickedCol, sortDir: "asc" };
}

export function computeInitialColumnWidths(
  headers: string[],
  numericCols: boolean[],
  sampleRows: TableRow[],
): number[] {
  const sample = sampleRows.slice(0, 40);
  return headers.map((header, idx) => {
    let maxChars = header.length + 3;
    for (const row of sample) {
      const len = (row.cells[idx] ?? "").length;
      if (len > maxChars) {
        maxChars = len;
      }
    }
    const charWidth = numericCols[idx] ? 8.5 : 8;
    const estimated = Math.round(maxChars * charWidth + 28);
    return Math.min(Math.max(estimated, 104), 280);
  });
}

export function clampColumnWidth(width: number): number {
  return Math.min(MAX_COL_WIDTH, Math.max(MIN_COL_WIDTH, Math.round(width)));
}

export function formatRowCount(filtered: number, total: number): string {
  const fmt = new Intl.NumberFormat("en-US");
  return `Showing ${fmt.format(filtered)} of ${fmt.format(total)} rows`;
}

export type StatusTone = "positive" | "warning" | "danger" | "neutral" | "info";

export function statusTone(value: string): StatusTone {
  const v = value.trim().toLowerCase();
  if (["paid", "active", "completed", "done", "approved", "success", "ok"].includes(v)) {
    return "positive";
  }
  if (["pending", "in progress", "review", "processing", "queued"].includes(v)) {
    return "warning";
  }
  if (["overdue", "failed", "error", "rejected", "cancelled", "canceled"].includes(v)) {
    return "danger";
  }
  if (["refunded", "archived", "info", "new"].includes(v)) {
    return "info";
  }
  return "neutral";
}

export function suggestExportFilename(originalFileName: string): string {
  const base = originalFileName.replace(/\.csv$/i, "") || "export";
  return `${base}_filtered.csv`;
}
