import { describe, expect, it } from "vitest";
import { formatJpy, formatSignedJpy } from "../format";
import {
  computeCustomRemainder,
  computeEqualSharesPreview,
  filterExpenses,
  parseNonNegativeInt,
  parsePositiveInt,
} from "../split";
import type { ExpenseView } from "../../types";

describe("format helpers", () => {
  it("formats JPY amounts cleanly with commas and signs", () => {
    expect(formatJpy(0)).toBe("¥0");
    expect(formatJpy(149000)).toBe("¥149,000");
    expect(formatJpy(-31000)).toBe("-¥31,000");
    expect(formatSignedJpy(36600)).toBe("+¥36,600");
    expect(formatSignedJpy(-23400)).toBe("-¥23,400");
    expect(formatSignedJpy(0)).toBe("¥0");
  });
});

describe("split and validation helpers", () => {
  it("parses valid positive amounts and rejects invalid input", () => {
    expect(parsePositiveInt("48,000")).toBe(48000);
    expect(parsePositiveInt("¥1200")).toBe(1200);
    expect(parsePositiveInt("0")).toBeNull();
    expect(parsePositiveInt("-500")).toBeNull();
    expect(parsePositiveInt("abc")).toBeNull();
    expect(parseNonNegativeInt("")).toBe(0);
    expect(parseNonNegativeInt("1500")).toBe(1500);
  });

  it("distributes equal split remainders deterministically without rounding loss", () => {
    const shares = computeEqualSharesPreview(1000, ["p1", "p2", "p3"]);
    expect(shares).toEqual({ p1: 334, p2: 333, p3: 333 });
    expect(Object.values(shares).reduce((a, b) => a + b, 0)).toBe(1000);
  });

  it("computes live custom split remainder states", () => {
    expect(computeCustomRemainder(7200, { p1: 1800, p2: 2200, p3: 1600, p4: 1600 })).toEqual({
      assigned: 7200,
      remaining: 0,
      status: "exact",
    });

    expect(computeCustomRemainder(7200, { p1: 2000, p2: 2000 })).toEqual({
      assigned: 4000,
      remaining: 3200,
      status: "under",
    });

    expect(computeCustomRemainder(7200, { p1: 5000, p2: 3000 })).toEqual({
      assigned: 8000,
      remaining: -800,
      status: "over",
    });
  });

  it("filters expenses by category and payer", () => {
    const sample: ExpenseView[] = [
      {
        id: "e1",
        description: "Ryokan",
        amount: 48000,
        category: "Lodging",
        payer_id: "p1",
        payer_name: "Ken",
        split: { type: "equal", participants: ["p1", "p2"] },
        resolved_shares: { p1: 24000, p2: 24000 },
        created_at: "Fri",
      },
      {
        id: "e2",
        description: "Kaiseki",
        amount: 26400,
        category: "Food",
        payer_id: "p1",
        payer_name: "Ken",
        split: { type: "equal", participants: ["p1", "p2"] },
        resolved_shares: { p1: 13200, p2: 13200 },
        created_at: "Fri",
      },
      {
        id: "e3",
        description: "Shinkansen",
        amount: 56000,
        category: "Transit",
        payer_id: "p2",
        payer_name: "Yuki",
        split: { type: "equal", participants: ["p1", "p2"] },
        resolved_shares: { p1: 28000, p2: 28000 },
        created_at: "Fri",
      },
    ];

    expect(filterExpenses(sample, "All", "All")).toHaveLength(3);
    expect(filterExpenses(sample, "Food", "All").map((e) => e.id)).toEqual(["e2"]);
    expect(filterExpenses(sample, "All", "p1").map((e) => e.id)).toEqual(["e1", "e2"]);
    expect(filterExpenses(sample, "Transit", "p1")).toHaveLength(0);
  });
});
