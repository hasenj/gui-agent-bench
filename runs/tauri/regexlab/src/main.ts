import "./styles.css";
import { copyToClipboard, evaluateRegex, isTauriRuntime } from "./engine";
import {
  escapeHtml,
  formatDurationUs,
  formatFlagsSummary,
  groupColorIndex,
  renderHighlightedPreview,
} from "./highlight";
import { DEFAULT_PRESET, PRESETS } from "./presets";
import type {
  EvaluateResponse,
  InspectorTab,
  RegexFlags,
  ThemeMode,
} from "./types";

interface AppState {
  presetId: string;
  pattern: string;
  flags: RegexFlags;
  sampleText: string;
  replacement: string;
  activeTab: InspectorTab;
  selectedMatchIndex: number | null;
  theme: ThemeMode;
  result: EvaluateResponse | null;
}

const THEME_STORAGE_KEY = "regexlab-theme";

function loadInitialTheme(): ThemeMode {
  try {
    const saved = localStorage.getItem(THEME_STORAGE_KEY);
    if (saved === "light" || saved === "dark") return saved;
  } catch {
    // Ignore storage access errors
  }
  return "dark";
}

const state: AppState = {
  presetId: DEFAULT_PRESET.id,
  pattern: DEFAULT_PRESET.pattern,
  flags: { ...DEFAULT_PRESET.flags },
  sampleText: DEFAULT_PRESET.sampleText,
  replacement: DEFAULT_PRESET.replacement,
  activeTab: "matches",
  selectedMatchIndex: null,
  theme: loadInitialTheme(),
  result: null,
};

let evalSeq = 0;
let copyFeedbackTimer: number | null = null;

function applyTheme(theme: ThemeMode): void {
  state.theme = theme;
  document.documentElement.setAttribute("data-theme", theme);
  try {
    localStorage.setItem(THEME_STORAGE_KEY, theme);
  } catch {
    // Ignore storage errors
  }
  const btn = document.getElementById("theme-toggle-btn");
  if (btn) {
    btn.textContent = theme === "dark" ? "☀ Light" : "☾ Dark";
    btn.setAttribute(
      "title",
      theme === "dark" ? "Switch to Light Mode" : "Switch to Dark Mode"
    );
  }
}

function mountShell(): void {
  const app = document.getElementById("app");
  if (!app) throw new Error("Missing #app root element");

  const presetOptions = PRESETS.map(
    (p) => `<option value="${escapeHtml(p.id)}">${escapeHtml(p.name)}</option>`
  ).join("");

  app.innerHTML = `
    <div class="app-shell">
      <header class="topbar">
        <div class="brand">
          <span class="brand-mark mono">/.*/</span>
          <span class="brand-name">regexlab</span>
          <span class="brand-subtitle">Live Regex &amp; Replacement Scratchpad</span>
        </div>
        <div class="toolbar-controls">
          <div class="preset-group">
            <label class="toolbar-label" for="preset-select">Preset</label>
            <select id="preset-select" class="preset-select" aria-label="Preset selector">
              ${presetOptions}
            </select>
          </div>
          <button id="theme-toggle-btn" class="btn" type="button"></button>
        </div>
      </header>

      <section class="pattern-bar-wrap" aria-label="Pattern and flags">
        <div class="pattern-bar">
          <div id="pattern-input-box" class="pattern-input-box">
            <span class="pattern-delim mono">/</span>
            <input
              id="pattern-input"
              class="pattern-input mono"
              type="text"
              spellcheck="false"
              autocomplete="off"
              autocapitalize="off"
              placeholder="Enter regular expression pattern…"
              aria-label="Regular expression pattern"
            />
            <span class="pattern-delim mono">/</span>
            <span id="pattern-flags-readout" class="pattern-flags-readout mono"></span>
          </div>
          <div class="flags-toggle-group" role="group" aria-label="Regex flags">
            <button id="flag-i" class="flag-btn mono" type="button" data-flag="i" title="Case-insensitive (i)" aria-pressed="false">i</button>
            <button id="flag-m" class="flag-btn mono" type="button" data-flag="m" title="Multiline: ^ and $ match line boundaries (m)" aria-pressed="true">m</button>
            <button id="flag-s" class="flag-btn mono" type="button" data-flag="s" title="Dotall: . matches newline (s)" aria-pressed="false">s</button>
          </div>
        </div>
        <div id="error-banner" class="error-banner mono" role="alert" hidden></div>
      </section>

      <main class="workspace" id="workspace">
        <section class="pane left-pane" id="left-pane" aria-label="Sample text and highlighted preview">
          <div class="subpane sample-subpane" id="sample-subpane">
            <div class="pane-header">
              <span class="pane-title">Sample Text</span>
              <div class="pane-meta">
                <span id="sample-stats" class="mono"></span>
                <button id="clear-sample-btn" class="btn btn-ghost" type="button" title="Clear sample text">Clear</button>
              </div>
            </div>
            <textarea
              id="sample-textarea"
              class="sample-textarea mono"
              spellcheck="false"
              placeholder="Paste logs or sample text here…"
              aria-label="Sample text input"
            ></textarea>
          </div>

          <div id="split-handle-v" class="split-handle-v" role="separator" aria-orientation="horizontal" title="Drag to resize"></div>

          <div class="subpane preview-subpane">
            <div class="pane-header">
              <span class="pane-title">Highlighted Preview</span>
              <div id="preview-legend" class="preview-legend"></div>
            </div>
            <pre id="highlighted-preview" class="preview-content mono" aria-live="polite"></pre>
          </div>
        </section>

        <div id="split-handle-h" class="split-handle-h" role="separator" aria-orientation="vertical" title="Drag to resize"></div>

        <section class="pane right-pane" aria-label="Matches and replacement inspector">
          <div class="tab-bar" role="tablist" aria-label="Inspector tabs">
            <div class="tabs">
              <button id="tab-matches" class="tab-btn" type="button" role="tab" aria-selected="true" aria-controls="panel-matches">
                Matches <span id="tab-matches-count" class="tab-count">0</span>
              </button>
              <button id="tab-replace" class="tab-btn" type="button" role="tab" aria-selected="false" aria-controls="panel-replace">
                Replace
              </button>
            </div>
            <div class="pane-meta">
              <span id="inspector-hint">Click a match to highlight</span>
            </div>
          </div>

          <div id="panel-matches" class="tab-panel" role="tabpanel" aria-labelledby="tab-matches">
            <div id="truncation-banner" class="truncation-banner" hidden></div>
            <div class="matches-scroll" id="matches-scroll"></div>
          </div>

          <div id="panel-replace" class="tab-panel" role="tabpanel" aria-labelledby="tab-replace" hidden>
            <div class="replace-controls">
              <div class="replace-input-row">
                <input
                  id="replace-input"
                  class="replace-input mono"
                  type="text"
                  spellcheck="false"
                  autocomplete="off"
                  placeholder="Replacement template (e.g. $1, $2, $name)…"
                  aria-label="Replacement template"
                />
                <button id="copy-result-btn" class="btn btn-primary" type="button">Copy Result</button>
              </div>
              <div id="replace-hints" class="replace-hints"></div>
            </div>
            <div class="replace-output-wrap">
              <div class="pane-header">
                <span class="pane-title">Replaced Output</span>
                <div class="pane-meta">
                  <span id="replace-stats" class="mono"></span>
                </div>
              </div>
              <pre id="replace-output" class="replace-output mono"></pre>
            </div>
          </div>
        </section>
      </main>

      <footer class="statusbar" aria-label="Summary status bar">
        <div class="status-group">
          <span class="status-item">
            <span id="status-dot" class="status-dot"></span>
            <span id="status-validity">Ready</span>
          </span>
          <span class="status-sep">|</span>
          <span class="status-item">
            Matches: <strong id="status-matches">0</strong>
          </span>
          <span class="status-sep">|</span>
          <span class="status-item">
            Capture Groups: <strong id="status-groups">0</strong>
          </span>
        </div>
        <div class="status-group">
          <span class="status-item">
            Flags: <strong id="status-flags" class="mono">m</strong>
          </span>
          <span class="status-sep">|</span>
          <span class="status-item">
            Time: <strong id="status-time" class="mono">0 µs</strong>
          </span>
          <span class="status-sep">|</span>
          <span class="status-item" id="status-engine"></span>
        </div>
      </footer>
    </div>
  `;
}

function syncInputsFromState(): void {
  const presetSelect = document.getElementById("preset-select") as HTMLSelectElement;
  const patternInput = document.getElementById("pattern-input") as HTMLInputElement;
  const sampleTextarea = document.getElementById("sample-textarea") as HTMLTextAreaElement;
  const replaceInput = document.getElementById("replace-input") as HTMLInputElement;

  presetSelect.value = state.presetId;
  patternInput.value = state.pattern;
  sampleTextarea.value = state.sampleText;
  replaceInput.value = state.replacement;

  syncFlagButtons();
  updateSampleStats();
}

function syncFlagButtons(): void {
  (["i", "m", "s"] as const).forEach((flag) => {
    const btn = document.getElementById(`flag-${flag}`);
    if (btn) {
      btn.setAttribute("aria-pressed", String(state.flags[flag]));
    }
  });
  const readout = document.getElementById("pattern-flags-readout");
  if (readout) {
    const active = `${state.flags.i ? "i" : ""}${state.flags.m ? "m" : ""}${state.flags.s ? "s" : ""}`;
    readout.textContent = active;
  }
  const statusFlags = document.getElementById("status-flags");
  if (statusFlags) {
    statusFlags.textContent = formatFlagsSummary(state.flags);
  }
}

function updateSampleStats(): void {
  const el = document.getElementById("sample-stats");
  if (!el) return;
  const lines = state.sampleText.length === 0 ? 0 : state.sampleText.split("\n").length;
  el.textContent = `${lines} ${lines === 1 ? "line" : "lines"} · ${state.sampleText.length} chars`;
}

function setActiveTab(tab: InspectorTab): void {
  state.activeTab = tab;
  const matchesTab = document.getElementById("tab-matches")!;
  const replaceTab = document.getElementById("tab-replace")!;
  const matchesPanel = document.getElementById("panel-matches")!;
  const replacePanel = document.getElementById("panel-replace")!;
  const hint = document.getElementById("inspector-hint")!;

  const isMatches = tab === "matches";
  matchesTab.setAttribute("aria-selected", String(isMatches));
  replaceTab.setAttribute("aria-selected", String(!isMatches));
  matchesPanel.hidden = !isMatches;
  replacePanel.hidden = isMatches;
  hint.textContent = isMatches
    ? "Click a match to highlight"
    : "Supports $0, $1, $2, $name, ${1}, $$";
}

function renderPreviewAndLegend(): void {
  const preview = document.getElementById("highlighted-preview")!;
  const legend = document.getElementById("preview-legend")!;
  const res = state.result;

  const matches = res && res.valid ? res.matches : [];
  preview.innerHTML = renderHighlightedPreview(
    state.sampleText,
    matches,
    state.selectedMatchIndex
  );

  if (!res || !res.valid || res.groupSpecs.length === 0) {
    legend.innerHTML = '<span class="legend-chip legend-chip-match mono">Full Match</span>';
    return;
  }

  const chips = [
    '<span class="legend-chip legend-chip-match mono">$0</span>',
    ...res.groupSpecs.slice(0, 8).map((g) => {
      const colorIdx = groupColorIndex(g.index);
      const label = g.name ? `$${g.index} ${g.name}` : `$${g.index}`;
      return `<span class="legend-chip group-badge-${colorIdx} mono">${escapeHtml(label)}</span>`;
    }),
  ];
  if (res.groupSpecs.length > 8) {
    chips.push(
      `<span class="legend-chip mono">+${res.groupSpecs.length - 8} more</span>`
    );
  }
  legend.innerHTML = chips.join("");
}

function renderMatchesTable(): void {
  const container = document.getElementById("matches-scroll")!;
  const truncBanner = document.getElementById("truncation-banner")!;
  const countBadge = document.getElementById("tab-matches-count")!;
  const res = state.result;

  if (!res) return;

  countBadge.textContent = String(res.totalMatches);

  if (res.truncated) {
    truncBanner.hidden = false;
    truncBanner.textContent = `Showing first ${res.matches.length.toLocaleString()} of ${res.totalMatches.toLocaleString()} total matches.`;
  } else {
    truncBanner.hidden = true;
  }

  if (!res.valid) {
    container.innerHTML = `
      <div class="empty-state">
        <div class="empty-state-title">Pattern has a syntax error</div>
        <div>Fix the regular expression above to inspect matches.</div>
      </div>
    `;
    return;
  }

  if (res.emptyPattern) {
    container.innerHTML = `
      <div class="empty-state">
        <div class="empty-state-title">Empty pattern</div>
        <div>Type a regular expression or pick a preset to start matching.</div>
      </div>
    `;
    return;
  }

  if (res.matches.length === 0) {
    container.innerHTML = `
      <div class="empty-state">
        <div class="empty-state-title">No matches found</div>
        <div>Adjust the pattern, flags, or sample text to see live results.</div>
      </div>
    `;
    return;
  }

  const rowsHtml = res.matches
    .map((m) => {
      const selectedClass = state.selectedMatchIndex === m.index ? " is-selected" : "";
      const groupsHtml =
        m.groups.length === 0
          ? '<span style="color: var(--text-muted)">—</span>'
          : `<div class="groups-list">${m.groups
              .map((g) => {
                const colorIdx = groupColorIndex(g.index);
                const key = g.name ? `$${g.index} ${g.name}` : `$${g.index}`;
                if (!g.matched) {
                  return `<span class="group-item is-unmatched mono"><span class="group-key">${escapeHtml(key)}</span><span class="group-val">∅</span></span>`;
                }
                const displayVal = g.text === "" ? '""' : g.text ?? "";
                return `<span class="group-item group-badge-${colorIdx} mono"><span class="group-key">${escapeHtml(key)}</span><span class="group-val">${escapeHtml(displayVal)}</span></span>`;
              })
              .join("")}</div>`;

      const fullDisplay = m.text === "" ? "(empty)" : m.text;
      return `
        <tr class="match-row${selectedClass}" data-match-index="${m.index}">
          <td class="col-idx mono">#${m.index}</td>
          <td class="col-span mono">[${m.start}:${m.end}]</td>
          <td><span class="match-text-pill mono">${escapeHtml(fullDisplay)}</span></td>
          <td>${groupsHtml}</td>
        </tr>
      `;
    })
    .join("");

  container.innerHTML = `
    <table class="matches-table">
      <thead>
        <tr>
          <th>#</th>
          <th>Span</th>
          <th>Match</th>
          <th>Capture Groups</th>
        </tr>
      </thead>
      <tbody>${rowsHtml}</tbody>
    </table>
  `;
}

function renderReplaceTab(): void {
  const output = document.getElementById("replace-output")!;
  const stats = document.getElementById("replace-stats")!;
  const hints = document.getElementById("replace-hints")!;
  const res = state.result;

  if (!res) return;

  output.textContent = res.replacedText;
  const outLines =
    res.replacedText.length === 0 ? 0 : res.replacedText.split("\n").length;
  stats.textContent = `${outLines} ${outLines === 1 ? "line" : "lines"} · ${res.replacedText.length} chars`;

  const tokens: Array<{ token: string; label: string }> = [
    { token: "$0", label: "$0 (full)" },
    ...res.groupSpecs.map((g) => ({
      token: g.name ? `$${g.name}` : `$${g.index}`,
      label: g.name ? `$${g.index} / $${g.name}` : `$${g.index}`,
    })),
  ];

  hints.innerHTML =
    `<span>Insert:</span>` +
    tokens
      .map(
        (t) =>
          `<button class="token-chip mono" type="button" data-insert-token="${escapeHtml(t.token)}">${escapeHtml(t.label)}</button>`
      )
      .join("");
}

function renderStatusBar(): void {
  const res = state.result;
  if (!res) return;

  const patternBox = document.getElementById("pattern-input-box")!;
  const errorBanner = document.getElementById("error-banner")!;
  const dot = document.getElementById("status-dot")!;
  const validity = document.getElementById("status-validity")!;
  const matchesEl = document.getElementById("status-matches")!;
  const groupsEl = document.getElementById("status-groups")!;
  const timeEl = document.getElementById("status-time")!;

  if (!res.valid) {
    patternBox.classList.add("is-invalid");
    errorBanner.hidden = false;
    errorBanner.textContent = res.error ?? "Invalid regular expression";
    dot.className = "status-dot is-error";
    validity.textContent = "Syntax error";
  } else {
    patternBox.classList.remove("is-invalid");
    errorBanner.hidden = true;
    errorBanner.textContent = "";
    if (res.emptyPattern) {
      dot.className = "status-dot is-idle";
      validity.textContent = "Empty pattern";
    } else {
      dot.className = "status-dot";
      validity.textContent = "Valid regex";
    }
  }

  matchesEl.textContent = res.totalMatches.toLocaleString();
  groupsEl.textContent =
    res.captureGroupCount === 0
      ? "0"
      : `${res.captureGroupCount} defined · ${res.totalCapturedGroups.toLocaleString()} captured`;
  timeEl.textContent = formatDurationUs(res.elapsedUs);
}

function selectMatch(matchIndex: number | null, scrollTarget: "preview" | "table" | "both"): void {
  state.selectedMatchIndex = matchIndex;
  renderPreviewAndLegend();
  renderMatchesTable();

  if (matchIndex === null) return;

  if (scrollTarget === "preview" || scrollTarget === "both") {
    const previewEl = document.querySelector(
      `#highlighted-preview .hl-match[data-match-index="${matchIndex}"]`
    );
    previewEl?.scrollIntoView({ behavior: "smooth", block: "center" });
  }

  if (scrollTarget === "table" || scrollTarget === "both") {
    const rowEl = document.querySelector(
      `#matches-scroll .match-row[data-match-index="${matchIndex}"]`
    );
    rowEl?.scrollIntoView({ behavior: "smooth", block: "nearest" });
  }
}

async function runEvaluation(): Promise<void> {
  const currentSeq = ++evalSeq;

  const response = await evaluateRegex({
    pattern: state.pattern,
    flags: { ...state.flags },
    text: state.sampleText,
    replacement: state.replacement,
  });

  if (currentSeq !== evalSeq) {
    return;
  }

  state.result = response;
  if (
    state.selectedMatchIndex !== null &&
    (!response.valid || state.selectedMatchIndex > response.matches.length)
  ) {
    state.selectedMatchIndex = null;
  }

  renderStatusBar();
  renderPreviewAndLegend();
  renderMatchesTable();
  renderReplaceTab();
}

function setupSplitResizers(): void {
  const workspace = document.getElementById("workspace")!;
  const leftPane = document.getElementById("left-pane")!;
  const handleH = document.getElementById("split-handle-h")!;
  const sampleSubpane = document.getElementById("sample-subpane")!;
  const handleV = document.getElementById("split-handle-v")!;

  handleH.addEventListener("pointerdown", (e) => {
    e.preventDefault();
    handleH.classList.add("is-dragging");
    handleH.setPointerCapture(e.pointerId);

    const onMove = (ev: PointerEvent) => {
      const rect = workspace.getBoundingClientRect();
      if (window.innerWidth <= 780) {
        const pct = Math.min(75, Math.max(25, ((ev.clientY - rect.top) / rect.height) * 100));
        leftPane.style.setProperty("--left-pane-basis", `${pct.toFixed(1)}%`);
      } else {
        const pct = Math.min(75, Math.max(25, ((ev.clientX - rect.left) / rect.width) * 100));
        leftPane.style.setProperty("--left-pane-basis", `${pct.toFixed(1)}%`);
      }
    };

    const onUp = () => {
      handleH.classList.remove("is-dragging");
      handleH.removeEventListener("pointermove", onMove);
      handleH.removeEventListener("pointerup", onUp);
    };

    handleH.addEventListener("pointermove", onMove);
    handleH.addEventListener("pointerup", onUp);
  });

  handleV.addEventListener("pointerdown", (e) => {
    e.preventDefault();
    handleV.classList.add("is-dragging");
    handleV.setPointerCapture(e.pointerId);

    const onMove = (ev: PointerEvent) => {
      const rect = leftPane.getBoundingClientRect();
      const pct = Math.min(78, Math.max(22, ((ev.clientY - rect.top) / rect.height) * 100));
      sampleSubpane.style.setProperty("--sample-pane-basis", `${pct.toFixed(1)}%`);
    };

    const onUp = () => {
      handleV.classList.remove("is-dragging");
      handleV.removeEventListener("pointermove", onMove);
      handleV.removeEventListener("pointerup", onUp);
    };

    handleV.addEventListener("pointermove", onMove);
    handleV.addEventListener("pointerup", onUp);
  });
}

function bindEvents(): void {
  const presetSelect = document.getElementById("preset-select") as HTMLSelectElement;
  const patternInput = document.getElementById("pattern-input") as HTMLInputElement;
  const sampleTextarea = document.getElementById("sample-textarea") as HTMLTextAreaElement;
  const replaceInput = document.getElementById("replace-input") as HTMLInputElement;
  const themeBtn = document.getElementById("theme-toggle-btn")!;
  const clearBtn = document.getElementById("clear-sample-btn")!;
  const copyBtn = document.getElementById("copy-result-btn")!;
  const matchesScroll = document.getElementById("matches-scroll")!;
  const preview = document.getElementById("highlighted-preview")!;
  const replaceHints = document.getElementById("replace-hints")!;

  presetSelect.addEventListener("change", () => {
    const preset = PRESETS.find((p) => p.id === presetSelect.value);
    if (!preset) return;
    state.presetId = preset.id;
    state.pattern = preset.pattern;
    state.flags = { ...preset.flags };
    state.sampleText = preset.sampleText;
    state.replacement = preset.replacement;
    state.selectedMatchIndex = null;
    syncInputsFromState();
    void runEvaluation();
  });

  patternInput.addEventListener("input", () => {
    state.pattern = patternInput.value;
    void runEvaluation();
  });

  sampleTextarea.addEventListener("input", () => {
    state.sampleText = sampleTextarea.value;
    updateSampleStats();
    void runEvaluation();
  });

  replaceInput.addEventListener("input", () => {
    state.replacement = replaceInput.value;
    void runEvaluation();
  });

  (["i", "m", "s"] as const).forEach((flag) => {
    const btn = document.getElementById(`flag-${flag}`)!;
    btn.addEventListener("click", () => {
      state.flags[flag] = !state.flags[flag];
      syncFlagButtons();
      void runEvaluation();
    });
  });

  themeBtn.addEventListener("click", () => {
    applyTheme(state.theme === "dark" ? "light" : "dark");
  });

  clearBtn.addEventListener("click", () => {
    state.sampleText = "";
    state.selectedMatchIndex = null;
    sampleTextarea.value = "";
    updateSampleStats();
    sampleTextarea.focus();
    void runEvaluation();
  });

  document.getElementById("tab-matches")!.addEventListener("click", () => {
    setActiveTab("matches");
  });

  document.getElementById("tab-replace")!.addEventListener("click", () => {
    setActiveTab("replace");
  });

  matchesScroll.addEventListener("click", (e) => {
    const target = (e.target as HTMLElement).closest<HTMLElement>(".match-row");
    if (!target) return;
    const idx = Number(target.dataset.matchIndex);
    if (!Number.isFinite(idx)) return;
    const next = state.selectedMatchIndex === idx ? null : idx;
    selectMatch(next, "preview");
  });

  preview.addEventListener("click", (e) => {
    const target = (e.target as HTMLElement).closest<HTMLElement>(".hl-match");
    if (!target) return;
    const idx = Number(target.dataset.matchIndex);
    if (!Number.isFinite(idx)) return;
    const next = state.selectedMatchIndex === idx ? null : idx;
    setActiveTab("matches");
    selectMatch(next, "table");
  });

  replaceHints.addEventListener("click", (e) => {
    const btn = (e.target as HTMLElement).closest<HTMLButtonElement>("[data-insert-token]");
    if (!btn) return;
    const token = btn.dataset.insertToken ?? "";
    const start = replaceInput.selectionStart ?? replaceInput.value.length;
    const end = replaceInput.selectionEnd ?? replaceInput.value.length;
    const nextValue =
      replaceInput.value.slice(0, start) + token + replaceInput.value.slice(end);
    replaceInput.value = nextValue;
    state.replacement = nextValue;
    replaceInput.focus();
    replaceInput.setSelectionRange(start + token.length, start + token.length);
    void runEvaluation();
  });

  copyBtn.addEventListener("click", async () => {
    const textToCopy = state.result?.replacedText ?? "";
    try {
      await copyToClipboard(textToCopy);
      copyBtn.textContent = "Copied!";
      if (copyFeedbackTimer !== null) window.clearTimeout(copyFeedbackTimer);
      copyFeedbackTimer = window.setTimeout(() => {
        copyBtn.textContent = "Copy Result";
        copyFeedbackTimer = null;
      }, 1500);
    } catch {
      copyBtn.textContent = "Copy Failed";
      if (copyFeedbackTimer !== null) window.clearTimeout(copyFeedbackTimer);
      copyFeedbackTimer = window.setTimeout(() => {
        copyBtn.textContent = "Copy Result";
        copyFeedbackTimer = null;
      }, 1800);
    }
  });

  window.addEventListener("keydown", (e) => {
    if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === "k") {
      e.preventDefault();
      patternInput.focus();
      patternInput.select();
    }
  });
}

function bootstrap(): void {
  mountShell();
  applyTheme(state.theme);
  syncInputsFromState();
  setActiveTab("matches");
  setupSplitResizers();
  bindEvents();

  const engineEl = document.getElementById("status-engine");
  if (engineEl) {
    engineEl.textContent = isTauriRuntime() ? "Rust regex" : "JS preview";
  }

  void runEvaluation();
}

bootstrap();
