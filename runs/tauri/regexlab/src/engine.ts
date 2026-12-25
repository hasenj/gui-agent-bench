import { invoke } from "@tauri-apps/api/core";
import type {
  CaptureGroupValue,
  EvaluateRequest,
  EvaluateResponse,
  GroupSpec,
  MatchEntry,
} from "./types";

const MAX_DISPLAY_MATCHES = 5000;

export function isTauriRuntime(): boolean {
  return (
    typeof window !== "undefined" &&
    "__TAURI_INTERNALS__" in (window as unknown as Record<string, unknown>)
  );
}

/**
 * Pure JavaScript fallback evaluator used when running outside the Tauri webview
 * (e.g. during unit tests or Vite browser preview). Inside the native Tauri app,
 * evaluation runs in the Rust `regex` engine via IPC.
 */
export function evaluateRegexFallback(req: EvaluateRequest): EvaluateResponse {
  const started = performance.now();

  if (req.pattern.length === 0) {
    return {
      valid: true,
      error: null,
      emptyPattern: true,
      matches: [],
      totalMatches: 0,
      truncated: false,
      groupSpecs: [],
      captureGroupCount: 0,
      totalCapturedGroups: 0,
      replacedText: req.text,
      elapsedUs: Math.round((performance.now() - started) * 1000),
    };
  }

  // Translate Rust (?P<name>...) syntax to JS (?<name>...) if present.
  const jsPattern = req.pattern.replace(/\(\?P<([a-zA-Z_][a-zA-Z0-9_]*)>/g, "(?<$1>");
  let flags = "gd";
  if (req.flags.i) flags += "i";
  if (req.flags.m) flags += "m";
  if (req.flags.s) flags += "s";

  let re: RegExp;
  try {
    re = new RegExp(jsPattern, flags);
  } catch (err) {
    return {
      valid: false,
      error: err instanceof Error ? err.message : String(err),
      emptyPattern: false,
      matches: [],
      totalMatches: 0,
      truncated: false,
      groupSpecs: [],
      captureGroupCount: 0,
      totalCapturedGroups: 0,
      replacedText: req.text,
      elapsedUs: Math.round((performance.now() - started) * 1000),
    };
  }

  const groupSpecs = extractGroupSpecs(jsPattern);
  const matches: MatchEntry[] = [];
  let totalMatches = 0;
  let totalCapturedGroups = 0;
  let truncated = false;

  // Map UTF-16 offset to Unicode code point index
  const utf16ToChar = buildUtf16ToCharMap(req.text);

  re.lastIndex = 0;
  let m: RegExpExecArray | null;
  while ((m = re.exec(req.text)) !== null) {
    totalMatches += 1;
    const indices = (m as RegExpExecArray & { indices?: Array<[number, number] | undefined> })
      .indices;
    const fullStart = m.index;
    const fullEnd = fullStart + m[0].length;

    if (matches.length < MAX_DISPLAY_MATCHES) {
      const groups: CaptureGroupValue[] = [];
      for (let g = 1; g <= groupSpecs.length; g++) {
        const spec = groupSpecs[g - 1];
        const value = m[g];
        const span = indices?.[g];
        if (value !== undefined && span !== undefined) {
          totalCapturedGroups += 1;
          groups.push({
            index: spec.index,
            name: spec.name,
            matched: true,
            text: value,
            start: utf16ToChar[span[0]] ?? span[0],
            end: utf16ToChar[span[1]] ?? span[1],
            utf16Start: span[0],
            utf16End: span[1],
          });
        } else {
          groups.push({
            index: spec.index,
            name: spec.name,
            matched: false,
            text: null,
            start: null,
            end: null,
            utf16Start: null,
            utf16End: null,
          });
        }
      }

      matches.push({
        index: totalMatches,
        start: utf16ToChar[fullStart] ?? fullStart,
        end: utf16ToChar[fullEnd] ?? fullEnd,
        utf16Start: fullStart,
        utf16End: fullEnd,
        text: m[0],
        groups,
      });
    } else {
      truncated = true;
      for (let g = 1; g <= groupSpecs.length; g++) {
        if (m[g] !== undefined) totalCapturedGroups += 1;
      }
    }

    if (m[0].length === 0) {
      re.lastIndex += 1;
      if (re.lastIndex > req.text.length) break;
    }
  }

  const replacedText = applyReplacementFallback(re, req.text, req.replacement);

  return {
    valid: true,
    error: null,
    emptyPattern: false,
    matches,
    totalMatches,
    truncated,
    groupSpecs,
    captureGroupCount: groupSpecs.length,
    totalCapturedGroups,
    replacedText,
    elapsedUs: Math.round((performance.now() - started) * 1000),
  };
}

function buildUtf16ToCharMap(text: string): number[] {
  const map = new Array<number>(text.length + 1);
  let charIdx = 0;
  let i = 0;
  while (i < text.length) {
    map[i] = charIdx;
    const cp = text.codePointAt(i) ?? 0;
    const width = cp > 0xffff ? 2 : 1;
    if (width === 2) {
      map[i + 1] = charIdx;
    }
    i += width;
    charIdx += 1;
  }
  map[text.length] = charIdx;
  return map;
}

function extractGroupSpecs(pattern: string): GroupSpec[] {
  const specs: GroupSpec[] = [];
  let inCharClass = false;
  let index = 0;

  for (let i = 0; i < pattern.length; i++) {
    const ch = pattern[i];
    if (ch === "\\") {
      i += 1;
      continue;
    }
    if (ch === "[") {
      inCharClass = true;
      continue;
    }
    if (ch === "]" && inCharClass) {
      inCharClass = false;
      continue;
    }
    if (inCharClass || ch !== "(") continue;

    if (pattern[i + 1] === "?") {
      if (pattern[i + 2] === "<" && pattern[i + 3] !== "=" && pattern[i + 3] !== "!") {
        const end = pattern.indexOf(">", i + 3);
        if (end !== -1) {
          index += 1;
          specs.push({ index, name: pattern.slice(i + 3, end) });
          i = end;
        }
      }
      continue;
    }

    index += 1;
    specs.push({ index, name: null });
  }

  return specs;
}

function applyReplacementFallback(re: RegExp, text: string, template: string): string {
  const replaceRe = new RegExp(re.source, re.flags.replace("d", ""));
  return text.replace(replaceRe, (...args) => {
    const full = String(args[0]);
    const maybeNamed = args[args.length - 1];
    const namedGroups: Record<string, string | undefined> =
      typeof maybeNamed === "object" && maybeNamed !== null ? maybeNamed : {};
    const groupCount =
      typeof maybeNamed === "object" && maybeNamed !== null
        ? args.length - 4
        : args.length - 3;

    return template.replace(
      /\$\$|\$\{([a-zA-Z0-9_]+)\}|\$([0-9]+|[a-zA-Z_][a-zA-Z0-9_]*)/g,
      (token, braced: string | undefined, bare: string | undefined) => {
        if (token === "$$") return "$";
        const ref = braced ?? bare ?? "";
        if (/^\d+$/.test(ref)) {
          const n = Number(ref);
          if (n === 0) return full;
          if (n >= 1 && n <= groupCount) {
            return args[n] !== undefined ? String(args[n]) : "";
          }
          return "";
        }
        return namedGroups[ref] ?? "";
      }
    );
  });
}

export async function evaluateRegex(request: EvaluateRequest): Promise<EvaluateResponse> {
  if (isTauriRuntime()) {
    return invoke<EvaluateResponse>("evaluate_regex", { request });
  }
  return evaluateRegexFallback(request);
}

export async function copyToClipboard(text: string): Promise<void> {
  if (navigator.clipboard && typeof navigator.clipboard.writeText === "function") {
    try {
      await navigator.clipboard.writeText(text);
      return;
    } catch {
      // Fall through to native Tauri command or textarea fallback.
    }
  }

  if (isTauriRuntime()) {
    await invoke<void>("copy_to_clipboard", { text });
    return;
  }

  const ta = document.createElement("textarea");
  ta.value = text;
  ta.style.position = "fixed";
  ta.style.opacity = "0";
  document.body.appendChild(ta);
  ta.select();
  document.execCommand("copy");
  document.body.removeChild(ta);
}
