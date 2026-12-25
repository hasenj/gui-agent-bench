import { describe, expect, it } from "vitest";
import {
  clampColumnWidth,
  computeInitialColumnWidths,
  computeVirtualRange,
  formatRowCount,
  nextSortState,
  ROW_HEIGHT,
  scrollTopForRow,
  statusTone,
  suggestExportFilename,
} from "./state";

describe("virtualizer and table state helpers", () => {
  it("computes virtual window bounds for 50,000 rows", () => {
    const range = computeVirtualRange(0, 640, 50_000, ROW_HEIGHT, 10);
    expect(range.startIndex).toBe(0);
    expect(range.endIndex).toBe(31);
    expect(range.totalHeight).toBe(50_000 * ROW_HEIGHT);
    expect(range.scale).toBe(1);

    const mid = computeVirtualRange(320_000, 640, 50_000, ROW_HEIGHT, 10);
    expect(mid.startIndex).toBe(9990);
    expect(mid.endIndex).toBe(10031);
  });

  it("scrolls selected row into view smoothly", () => {
    // Already visible -> unchanged
    expect(scrollTopForRow(5, 0, 320, 50_000, 32)).toBe(0);
    // Below viewport -> scroll down just enough
    expect(scrollTopForRow(15, 0, 320, 50_000, 32)).toBe(16 * 32 - 320);
    // Above viewport -> snap top
    expect(scrollTopForRow(2, 320, 320, 50_000, 32)).toBe(64);
  });

  it("toggles sort direction cleanly on repeated header clicks", () => {
    expect(nextSortState(null, null, 2)).toEqual({ sortCol: 2, sortDir: "asc" });
    expect(nextSortState(2, "asc", 2)).toEqual({ sortCol: 2, sortDir: "desc" });
    expect(nextSortState(2, "desc", 2)).toEqual({ sortCol: 2, sortDir: "asc" });
    expect(nextSortState(2, "desc", 5)).toEqual({ sortCol: 5, sortDir: "asc" });
  });

  it("estimates initial column widths and clamps resized widths", () => {
    const widths = computeInitialColumnWidths(
      ["id", "amount_usd", "notes"],
      [false, true, false],
      [
        {
          filteredIndex: 0,
          originalRow: 1,
          cells: ["INV-000001", "2426.53", "Expedited onboarding requested"],
        },
      ],
    );
    expect(widths).toHaveLength(3);
    expect(widths[2]).toBeGreaterThan(widths[0]);
    expect(clampColumnWidth(20)).toBe(72);
    expect(clampColumnWidth(999)).toBe(520);
  });

  it("formats row counts, status tones, and export filenames", () => {
    expect(formatRowCount(1234, 50_000)).toBe("Showing 1,234 of 50,000 rows");
    expect(statusTone("Paid")).toBe("positive");
    expect(statusTone("Pending")).toBe("warning");
    expect(statusTone("Overdue")).toBe("danger");
    expect(statusTone("Refunded")).toBe("info");
    expect(statusTone("Draft")).toBe("neutral");
    expect(suggestExportFilename("sample_50k.csv")).toBe("sample_50k_filtered.csv");
  });
});
