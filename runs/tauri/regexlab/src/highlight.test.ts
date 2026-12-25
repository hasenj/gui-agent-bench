import { describe, expect, it } from "vitest";
import { evaluateRegexFallback } from "./engine";
import {
  escapeHtml,
  formatDurationUs,
  formatFlagsSummary,
  renderHighlightedPreview,
} from "./highlight";
import { DEFAULT_PRESET, PRESETS } from "./presets";

describe("presets", () => {
  it("provides at least 5 presets and defaults to HTTP Access Logs", () => {
    expect(PRESETS.length).toBeGreaterThanOrEqual(5);
    expect(DEFAULT_PRESET.name).toBe("HTTP Access Logs");
  });

  it("evaluates every built-in preset cleanly with matches and replacements", () => {
    for (const preset of PRESETS) {
      const res = evaluateRegexFallback({
        pattern: preset.pattern,
        flags: preset.flags,
        text: preset.sampleText,
        replacement: preset.replacement,
      });

      expect(res.valid, `Preset "${preset.name}" should be valid`).toBe(true);
      expect(res.error).toBeNull();
      expect(res.totalMatches, `Preset "${preset.name}" should match sample text`).toBeGreaterThan(0);
      expect(res.captureGroupCount, `Preset "${preset.name}" should have capture groups`).toBeGreaterThan(0);
      expect(res.replacedText).not.toBe(preset.sampleText);
    }
  });

  it("matches 7 of 8 lines in HTTP Access Logs preset (skipping comment line)", () => {
    const res = evaluateRegexFallback({
      pattern: DEFAULT_PRESET.pattern,
      flags: DEFAULT_PRESET.flags,
      text: DEFAULT_PRESET.sampleText,
      replacement: DEFAULT_PRESET.replacement,
    });

    expect(res.valid).toBe(true);
    expect(res.totalMatches).toBe(7);
    expect(res.captureGroupCount).toBe(7);
    expect(res.matches[0].groups[0].name).toBe("ip");
    expect(res.matches[0].groups[0].text).toBe("203.0.113.42");
    expect(res.replacedText).toContain(
      "[26/Dec/2026:01:12:04 +0000] GET /api/v2/orders?limit=25 -> HTTP 200 (4821 B) from 203.0.113.42"
    );
  });
});

describe("highlight rendering", () => {
  it("escapes HTML safely in matched and unmatched text", () => {
    const text = '<script>alert("x")</script> & ok';
    const res = evaluateRegexFallback({
      pattern: "(<script>)",
      flags: { i: false, m: false, s: false },
      text,
      replacement: "",
    });
    const html = renderHighlightedPreview(text, res.matches, 1);

    expect(html).not.toContain("<script>");
    expect(html).toContain("&lt;script&gt;");
    expect(html).toContain("&amp; ok");
    expect(html).toContain("is-selected");
  });

  it("renders nested capture groups cleanly (e.g. email domain and tld)", () => {
    const emailPreset = PRESETS.find((p) => p.id === "email-addresses")!;
    const text = "Contact alice@infra.example.com today";
    const res = evaluateRegexFallback({
      pattern: emailPreset.pattern,
      flags: emailPreset.flags,
      text,
      replacement: emailPreset.replacement,
    });

    expect(res.totalMatches).toBe(1);
    const html = renderHighlightedPreview(text, res.matches, null);
    expect(html).toContain('data-group-index="1"');
    expect(html).toContain('data-group-index="2"');
    expect(html).toContain('data-group-index="3"');
    expect(html).toContain(">alice<");
    expect(html).toContain(">infra.example.<");
    expect(html).toContain(">com<");
  });

  it("renders zero-width matches without crashing", () => {
    const res = evaluateRegexFallback({
      pattern: "^",
      flags: { i: false, m: true, s: false },
      text: "a\nb",
      replacement: "> ",
    });

    expect(res.totalMatches).toBe(2);
    expect(res.replacedText).toBe("> a\n> b");
    const html = renderHighlightedPreview("a\nb", res.matches, null);
    expect(html).toContain("hl-zero-width");
  });

  it("handles invalid regexes without throwing", () => {
    const res = evaluateRegexFallback({
      pattern: "[unterminated",
      flags: { i: false, m: false, s: false },
      text: "sample",
      replacement: "$1",
    });

    expect(res.valid).toBe(false);
    expect(res.error).toBeTruthy();
    expect(res.matches).toHaveLength(0);
    expect(res.replacedText).toBe("sample");
  });
});

describe("formatting utilities", () => {
  it("formats microseconds and milliseconds cleanly", () => {
    expect(formatDurationUs(42)).toBe("42 µs");
    expect(formatDurationUs(999)).toBe("999 µs");
    expect(formatDurationUs(1250)).toBe("1.25 ms");
    expect(formatDurationUs(14200)).toBe("14.2 ms");
    expect(formatDurationUs(125000)).toBe("125 ms");
  });

  it("formats flags summary", () => {
    expect(formatFlagsSummary({ i: false, m: false, s: false })).toBe("none");
    expect(formatFlagsSummary({ i: true, m: true, s: false })).toBe("im");
    expect(formatFlagsSummary({ i: true, m: true, s: true })).toBe("ims");
  });

  it("escapes special HTML characters", () => {
    expect(escapeHtml(`a & <b> "c" 'd'`)).toBe("a &amp; &lt;b&gt; &quot;c&quot; &#39;d&#39;");
  });
});
