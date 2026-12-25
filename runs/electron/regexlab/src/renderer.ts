import {
  applyReplacement,
  evaluateRegex,
  formatDuration,
  type EngineResult,
  type RegexFlags,
  type RegexMatch,
} from './engine.js';
import { buildPreviewTokens } from './highlighter.js';
import { DEFAULT_PRESET_ID, getPresetById, PRESETS, type RegexPreset } from './presets.js';

interface RegexlabBridge {
  platform: string;
  copyText: (text: string) => Promise<boolean>;
  setTheme: (mode: 'light' | 'dark') => Promise<'light' | 'dark'>;
  getTheme: () => Promise<'light' | 'dark'>;
}

declare global {
  interface Window {
    regexlabAPI?: RegexlabBridge;
    __regexlabSetTheme?: (mode: 'light' | 'dark') => void;
  }
}

interface AppState {
  activePresetId: string | null;
  pattern: string;
  flags: RegexFlags;
  sampleText: string;
  replacement: string;
  activeTab: 'matches' | 'replace';
  selectedMatchIndex: number | null;
  theme: 'light' | 'dark';
  lastResult: EngineResult | null;
  lastReplaceOutput: string;
}

const SUN_SVG =
  '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="4"/><path d="M12 2v2"/><path d="M12 20v2"/><path d="m4.93 4.93 1.41 1.41"/><path d="m17.66 17.66 1.41 1.41"/><path d="M2 12h2"/><path d="M20 12h2"/><path d="m6.34 17.66-1.41 1.41"/><path d="m19.07 4.93-1.41 1.41"/></svg>';
const MOON_SVG =
  '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 3a6 6 0 0 0 9 9 9 9 0 1 1-9-9Z"/></svg>';

function groupColorClass(groupIndex: number): string {
  const slot = ((groupIndex - 1) % 7) + 1;
  return `gc-${slot}`;
}

function el<T extends HTMLElement>(id: string): T {
  const node = document.getElementById(id);
  if (!node) {
    throw new Error(`Missing required element #${id}`);
  }
  return node as T;
}

const dom = {
  themeToggle: el<HTMLButtonElement>('theme-toggle'),
  themeIcon: el<HTMLSpanElement>('theme-icon'),
  themeLabel: el<HTMLSpanElement>('theme-label'),
  patternWrap: el<HTMLDivElement>('pattern-input-wrap'),
  patternInput: el<HTMLInputElement>('pattern-input'),
  flagsPreview: el<HTMLSpanElement>('flags-preview'),
  flagI: el<HTMLButtonElement>('flag-i'),
  flagM: el<HTMLButtonElement>('flag-m'),
  flagS: el<HTMLButtonElement>('flag-s'),
  errorBanner: el<HTMLDivElement>('error-banner'),
  errorMessage: el<HTMLSpanElement>('error-message'),
  presetsList: el<HTMLDivElement>('presets-list'),
  sampleInput: el<HTMLTextAreaElement>('sample-input'),
  sampleMeta: el<HTMLSpanElement>('sample-meta'),
  btnResetPreset: el<HTMLButtonElement>('btn-reset-preset'),
  btnClearSample: el<HTMLButtonElement>('btn-clear-sample'),
  groupLegend: el<HTMLDivElement>('group-legend'),
  highlightedPreview: el<HTMLPreElement>('highlighted-preview'),
  workspace: el<HTMLElement>('workspace'),
  paneLeft: el<HTMLElement>('pane-left'),
  splitHandle: el<HTMLDivElement>('split-handle'),
  tabBtnMatches: el<HTMLButtonElement>('tab-btn-matches'),
  tabBtnReplace: el<HTMLButtonElement>('tab-btn-replace'),
  badgeMatches: el<HTMLSpanElement>('badge-matches'),
  badgeReplace: el<HTMLSpanElement>('badge-replace'),
  tabPanelMatches: el<HTMLDivElement>('tab-panel-matches'),
  tabPanelReplace: el<HTMLDivElement>('tab-panel-replace'),
  matchesTbody: el<HTMLTableSectionElement>('matches-tbody'),
  matchesEmpty: el<HTMLDivElement>('matches-empty'),
  matchesEmptyTitle: el<HTMLDivElement>('matches-empty-title'),
  matchesEmptyDesc: el<HTMLDivElement>('matches-empty-desc'),
  matchDetail: el<HTMLDivElement>('match-detail'),
  detailIndex: el<HTMLSpanElement>('detail-index'),
  detailSpan: el<HTMLSpanElement>('detail-span'),
  detailFull: el<HTMLSpanElement>('detail-full'),
  detailGroups: el<HTMLDivElement>('detail-groups'),
  btnDeselectMatch: el<HTMLButtonElement>('btn-deselect-match'),
  replaceInput: el<HTMLTextAreaElement>('replace-input'),
  replaceMeta: el<HTMLSpanElement>('replace-meta'),
  replaceOutput: el<HTMLPreElement>('replace-output'),
  btnCopyReplace: el<HTMLButtonElement>('btn-copy-replace'),
  statusDot: el<HTMLSpanElement>('status-dot'),
  statusStateText: el<HTMLSpanElement>('status-state-text'),
  statusMatches: el<HTMLSpanElement>('status-matches'),
  statusGroups: el<HTMLSpanElement>('status-groups'),
  statusTime: el<HTMLSpanElement>('status-time'),
  statusSelection: el<HTMLSpanElement>('status-selection'),
  statusFlags: el<HTMLSpanElement>('status-flags'),
};

const initialPreset = getPresetById(DEFAULT_PRESET_ID);

const state: AppState = {
  activePresetId: initialPreset.id,
  pattern: initialPreset.pattern,
  flags: { ...initialPreset.flags },
  sampleText: initialPreset.sampleText,
  replacement: initialPreset.replacement,
  activeTab: 'matches',
  selectedMatchIndex: 0,
  theme: 'light',
  lastResult: null,
  lastReplaceOutput: '',
};

let copyTimer: number | null = null;

function applyTheme(mode: 'light' | 'dark', syncNative = true): void {
  state.theme = mode;
  document.documentElement.setAttribute('data-theme', mode);
  if (mode === 'dark') {
    dom.themeIcon.innerHTML = SUN_SVG;
    dom.themeLabel.textContent = 'Light';
  } else {
    dom.themeIcon.innerHTML = MOON_SVG;
    dom.themeLabel.textContent = 'Dark';
  }
  if (syncNative && window.regexlabAPI) {
    void window.regexlabAPI.setTheme(mode);
  }
}

window.__regexlabSetTheme = (mode: 'light' | 'dark') => {
  document.documentElement.classList.add('no-transitions');
  applyTheme(mode, false);
  // Force reflow so theme styles apply instantaneously without fade
  void document.documentElement.offsetHeight;
  document.documentElement.classList.remove('no-transitions');
};

function renderPresetPills(): void {
  dom.presetsList.textContent = '';
  for (const preset of PRESETS) {
    const btn = document.createElement('button');
    btn.type = 'button';
    btn.className = 'preset-pill';
    btn.textContent = preset.name;
    btn.title = preset.description;
    btn.dataset.presetId = preset.id;
    if (preset.id === state.activePresetId) {
      btn.classList.add('is-active');
    }
    btn.addEventListener('click', () => loadPreset(preset));
    dom.presetsList.appendChild(btn);
  }
}

function updateActivePresetHighlight(): void {
  const pills = dom.presetsList.querySelectorAll<HTMLButtonElement>('.preset-pill');
  for (const pill of pills) {
    pill.classList.toggle('is-active', pill.dataset.presetId === state.activePresetId);
  }
}

function loadPreset(preset: RegexPreset): void {
  state.activePresetId = preset.id;
  state.pattern = preset.pattern;
  state.flags = { ...preset.flags };
  state.sampleText = preset.sampleText;
  state.replacement = preset.replacement;
  state.selectedMatchIndex = 0;

  dom.patternInput.value = state.pattern;
  dom.sampleInput.value = state.sampleText;
  dom.replaceInput.value = state.replacement;

  syncFlagButtons();
  updateActivePresetHighlight();
  recomputeAndRender();
}

function syncFlagButtons(): void {
  const map: Array<[HTMLButtonElement, keyof RegexFlags]> = [
    [dom.flagI, 'i'],
    [dom.flagM, 'm'],
    [dom.flagS, 's'],
  ];
  for (const [btn, key] of map) {
    const active = state.flags[key];
    btn.classList.toggle('is-active', active);
    btn.setAttribute('aria-pressed', String(active));
  }
}

function switchTab(tab: 'matches' | 'replace'): void {
  state.activeTab = tab;
  const isMatches = tab === 'matches';

  dom.tabBtnMatches.classList.toggle('is-active', isMatches);
  dom.tabBtnMatches.setAttribute('aria-selected', String(isMatches));
  dom.tabPanelMatches.hidden = !isMatches;

  dom.tabBtnReplace.classList.toggle('is-active', !isMatches);
  dom.tabBtnReplace.setAttribute('aria-selected', String(!isMatches));
  dom.tabPanelReplace.hidden = isMatches;
}

function updateSampleMeta(): void {
  const len = state.sampleText.length;
  const lines = len === 0 ? 0 : state.sampleText.split('\n').length;
  dom.sampleMeta.textContent = `${lines} ${lines === 1 ? 'line' : 'lines'} · ${len.toLocaleString()} chars`;
}

function renderGroupLegend(groupNames: (string | null)[]): void {
  dom.groupLegend.textContent = '';
  const maxShown = 5;
  const visible = groupNames.slice(0, maxShown);
  for (let i = 0; i < visible.length; i++) {
    const idx = i + 1;
    const name = visible[i];
    const chip = document.createElement('span');
    chip.className = `legend-chip ${groupColorClass(idx)}`;
    chip.textContent = name ? `$${idx} ${name}` : `$${idx}`;
    dom.groupLegend.appendChild(chip);
  }
  if (groupNames.length > maxShown) {
    const more = document.createElement('span');
    more.className = 'pane-meta';
    more.textContent = `+${groupNames.length - maxShown}`;
    dom.groupLegend.appendChild(more);
  }
}

function renderHighlightedPreview(result: EngineResult): void {
  dom.highlightedPreview.textContent = '';

  if (state.sampleText.length === 0) {
    return;
  }

  if (!result.valid || result.matches.length === 0) {
    dom.highlightedPreview.textContent = state.sampleText;
    return;
  }

  const tokens = buildPreviewTokens(state.sampleText, result.matches);
  const frag = document.createDocumentFragment();

  for (const tok of tokens) {
    if (tok.kind === 'plain') {
      frag.appendChild(document.createTextNode(tok.text));
      continue;
    }

    const matchEl = document.createElement('span');
    matchEl.className = 'hl-match';
    if (tok.isEmpty) {
      matchEl.classList.add('hl-zero');
    }
    if (state.selectedMatchIndex === tok.matchIndex) {
      matchEl.classList.add('is-selected');
    }
    matchEl.dataset.matchIndex = String(tok.matchIndex);
    matchEl.title = `Match #${tok.matchIndex + 1} [${tok.start}:${tok.end}]`;

    for (const part of tok.parts) {
      if (part.groupIndex === null) {
        matchEl.appendChild(document.createTextNode(part.text));
      } else {
        const gSpan = document.createElement('span');
        gSpan.className = `hl-group ${groupColorClass(part.groupIndex)}`;
        gSpan.textContent = part.text;
        gSpan.title = part.groupName
          ? `Match #${tok.matchIndex + 1} · $${part.groupIndex} (${part.groupName})`
          : `Match #${tok.matchIndex + 1} · $${part.groupIndex}`;
        matchEl.appendChild(gSpan);
      }
    }

    frag.appendChild(matchEl);
  }

  dom.highlightedPreview.appendChild(frag);
}

function renderMatchesTable(result: EngineResult): void {
  dom.matchesTbody.textContent = '';

  if (!result.valid) {
    dom.matchesEmpty.hidden = false;
    dom.matchesEmptyTitle.textContent = 'Invalid regular expression';
    dom.matchesEmptyDesc.textContent = result.error ?? 'Fix the syntax error above.';
    dom.matchDetail.hidden = true;
    return;
  }

  if (result.matches.length === 0) {
    dom.matchesEmpty.hidden = false;
    dom.matchesEmptyTitle.textContent = result.empty
      ? 'Enter a regex pattern'
      : 'No matches found';
    dom.matchesEmptyDesc.textContent = result.empty
      ? 'Type a regular expression or pick a preset above.'
      : 'Try adjusting the pattern, flags, or sample text.';
    dom.matchDetail.hidden = true;
    return;
  }

  dom.matchesEmpty.hidden = true;

  const frag = document.createDocumentFragment();

  for (const match of result.matches) {
    const tr = document.createElement('tr');
    tr.dataset.matchIndex = String(match.index);
    if (state.selectedMatchIndex === match.index) {
      tr.classList.add('is-selected');
    }

    const tdIdx = document.createElement('td');
    tdIdx.className = 'cell-idx';
    tdIdx.textContent = String(match.index + 1);

    const tdSpan = document.createElement('td');
    tdSpan.className = 'cell-span';
    tdSpan.textContent = `[${match.start}:${match.end}]`;

    const tdMatch = document.createElement('td');
    tdMatch.className = 'cell-match';
    tdMatch.textContent = match.text.length > 0 ? match.text : '∅ (empty)';
    tdMatch.title = match.text;

    const tdGroups = document.createElement('td');
    const groupsWrap = document.createElement('div');
    groupsWrap.className = 'cell-groups';

    if (match.groups.length === 0) {
      const none = document.createElement('span');
      none.className = 'no-groups-label';
      none.textContent = '—';
      groupsWrap.appendChild(none);
    } else {
      for (const g of match.groups) {
        const pill = document.createElement('span');
        if (g.value === null) {
          pill.className = 'group-pill group-pill-empty';
        } else {
          pill.className = `group-pill ${groupColorClass(g.index)}`;
        }
        const keySpan = document.createElement('span');
        keySpan.className = 'group-pill-key';
        keySpan.textContent = g.name ? `$${g.index}:${g.name}` : `$${g.index}`;

        const valSpan = document.createElement('span');
        valSpan.className = 'group-pill-val';
        valSpan.textContent = g.value === null ? 'unset' : g.value;
        pill.title =
          g.value === null
            ? `$${g.index}${g.name ? ` (${g.name})` : ''}: did not participate`
            : `$${g.index}${g.name ? ` (${g.name})` : ''} [${g.start}:${g.end}] = ${g.value}`;

        pill.appendChild(keySpan);
        pill.appendChild(valSpan);
        groupsWrap.appendChild(pill);
      }
    }

    tdGroups.appendChild(groupsWrap);
    tr.append(tdIdx, tdSpan, tdMatch, tdGroups);
    frag.appendChild(tr);
  }

  dom.matchesTbody.appendChild(frag);
  renderSelectedMatchDetail(result);
}

function renderSelectedMatchDetail(result: EngineResult): void {
  if (
    !result.valid ||
    state.selectedMatchIndex === null ||
    state.selectedMatchIndex < 0 ||
    state.selectedMatchIndex >= result.matches.length
  ) {
    dom.matchDetail.hidden = true;
    dom.statusSelection.textContent = '';
    return;
  }

  const match: RegexMatch = result.matches[state.selectedMatchIndex];
  dom.matchDetail.hidden = false;
  dom.detailIndex.textContent = `#${match.index + 1}`;
  dom.detailSpan.textContent = `[${match.start}:${match.end}]`;
  dom.detailFull.textContent = match.text.length > 0 ? match.text : '∅ (empty match)';
  dom.detailFull.title = match.text;
  dom.statusSelection.textContent = `Selected #${match.index + 1} [${match.start}:${match.end}]`;

  dom.detailGroups.textContent = '';
  if (match.groups.length === 0) {
    const empty = document.createElement('span');
    empty.className = 'no-groups-label';
    empty.textContent = 'No capture groups in pattern';
    dom.detailGroups.appendChild(empty);
    return;
  }

  for (const g of match.groups) {
    const card = document.createElement('div');
    card.className = 'detail-group-card';

    const head = document.createElement('div');
    head.className = 'detail-group-head';

    const tag = document.createElement('span');
    tag.className = `detail-group-tag ${
      g.value === null ? 'group-pill-empty' : groupColorClass(g.index)
    }`;
    tag.textContent = g.name ? `$${g.index} · ${g.name}` : `$${g.index}`;

    const pos = document.createElement('span');
    pos.className = 'detail-group-pos';
    pos.textContent =
      g.start !== null && g.end !== null ? `[${g.start}:${g.end}]` : 'unset';

    const val = document.createElement('div');
    val.className = 'detail-group-val';
    val.textContent = g.value === null ? '—' : g.value;
    if (g.value !== null) {
      val.title = g.value;
    }

    head.append(tag, pos);
    card.append(head, val);
    dom.detailGroups.appendChild(card);
  }
}

function selectMatch(matchIndex: number | null, scrollTarget: 'preview' | 'table' | 'none'): void {
  const result = state.lastResult;
  if (!result || !result.valid) {
    state.selectedMatchIndex = null;
    return;
  }

  state.selectedMatchIndex =
    matchIndex !== null && matchIndex >= 0 && matchIndex < result.matches.length
      ? matchIndex
      : null;

  // Update preview highlights in-place for snappy feel
  const prevSpans = dom.highlightedPreview.querySelectorAll<HTMLElement>('.hl-match.is-selected');
  for (const s of prevSpans) s.classList.remove('is-selected');

  const prevRows = dom.matchesTbody.querySelectorAll<HTMLElement>('tr.is-selected');
  for (const r of prevRows) r.classList.remove('is-selected');

  if (state.selectedMatchIndex !== null) {
    const targetSpan = dom.highlightedPreview.querySelector<HTMLElement>(
      `.hl-match[data-match-index="${state.selectedMatchIndex}"]`
    );
    if (targetSpan) {
      targetSpan.classList.add('is-selected');
      if (scrollTarget === 'preview') {
        targetSpan.scrollIntoView({ block: 'nearest', inline: 'nearest' });
      }
    }

    const targetRow = dom.matchesTbody.querySelector<HTMLElement>(
      `tr[data-match-index="${state.selectedMatchIndex}"]`
    );
    if (targetRow) {
      targetRow.classList.add('is-selected');
      if (scrollTarget === 'table') {
        targetRow.scrollIntoView({ block: 'nearest' });
      }
    }
  }

  renderSelectedMatchDetail(result);
}

function renderReplace(result: EngineResult): void {
  if (!result.valid) {
    state.lastReplaceOutput = state.sampleText;
    dom.replaceOutput.textContent = state.sampleText;
    dom.replaceMeta.textContent = 'Fix regex syntax error to preview replacements';
    dom.badgeReplace.textContent = '!';
    return;
  }

  const rep = applyReplacement(
    state.pattern,
    state.flags,
    state.sampleText,
    state.replacement
  );
  state.lastReplaceOutput = rep.output;
  dom.replaceOutput.textContent = rep.output;
  dom.replaceMeta.textContent = `${rep.replacementCount} ${
    rep.replacementCount === 1 ? 'replacement' : 'replacements'
  } · ${formatDuration(rep.durationMs)}`;
  dom.badgeReplace.textContent = String(rep.replacementCount);
}

function renderStatusBar(result: EngineResult): void {
  dom.flagsPreview.textContent = `/${result.flagsString}`;
  dom.statusFlags.textContent = `/${result.flagsString}`;

  dom.statusDot.classList.remove('is-error', 'is-empty');
  if (!result.valid) {
    dom.statusDot.classList.add('is-error');
    dom.statusStateText.textContent = 'Syntax Error';
  } else if (result.empty) {
    dom.statusDot.classList.add('is-empty');
    dom.statusStateText.textContent = 'Empty Pattern';
  } else if (result.truncated) {
    dom.statusDot.classList.add('is-empty');
    dom.statusStateText.textContent = 'Capped at 5,000';
  } else {
    dom.statusStateText.textContent = 'Valid';
  }

  const matchCount = result.matches.length;
  dom.statusMatches.textContent = `${matchCount.toLocaleString()} ${
    matchCount === 1 ? 'match' : 'matches'
  }${result.truncated ? '+' : ''}`;
  dom.badgeMatches.textContent = result.valid ? String(matchCount) : '!';

  if (result.patternGroupCount === 0) {
    dom.statusGroups.textContent = '0 capture groups';
  } else {
    dom.statusGroups.textContent = `${result.patternGroupCount} ${
      result.patternGroupCount === 1 ? 'group' : 'groups'
    } (${result.totalCapturedGroups} captured)`;
  }

  dom.statusTime.textContent = formatDuration(result.durationMs);
}

function recomputeAndRender(): void {
  const result = evaluateRegex(state.pattern, state.flags, state.sampleText);
  state.lastResult = result;

  // Keep selection in bounds if still valid
  if (
    !result.valid ||
    result.matches.length === 0 ||
    state.selectedMatchIndex === null
  ) {
    state.selectedMatchIndex = null;
  } else if (state.selectedMatchIndex >= result.matches.length) {
    state.selectedMatchIndex = result.matches.length - 1;
  }

  // Error banner
  dom.patternWrap.classList.toggle('is-invalid', !result.valid);
  if (!result.valid && result.error) {
    dom.errorBanner.hidden = false;
    dom.errorMessage.textContent = result.error;
  } else {
    dom.errorBanner.hidden = true;
    dom.errorMessage.textContent = '';
  }

  updateSampleMeta();
  renderGroupLegend(result.groupNames);
  renderHighlightedPreview(result);
  renderMatchesTable(result);
  renderReplace(result);
  renderStatusBar(result);
}

function setupSplitResize(): void {
  let dragging = false;

  dom.splitHandle.addEventListener('mousedown', (e) => {
    e.preventDefault();
    dragging = true;
    dom.splitHandle.classList.add('is-dragging');
    document.body.style.cursor = 'col-resize';
  });

  window.addEventListener('mousemove', (e) => {
    if (!dragging) return;
    const rect = dom.workspace.getBoundingClientRect();
    if (rect.width <= 0) return;
    const pct = ((e.clientX - rect.left) / rect.width) * 100;
    const clamped = Math.min(72, Math.max(28, pct));
    dom.paneLeft.style.flex = `0 0 ${clamped.toFixed(2)}%`;
  });

  window.addEventListener('mouseup', () => {
    if (!dragging) return;
    dragging = false;
    dom.splitHandle.classList.remove('is-dragging');
    document.body.style.cursor = '';
  });
}

async function copyReplaceResult(): Promise<void> {
  const text = state.lastReplaceOutput;
  let copied = false;
  if (window.regexlabAPI) {
    copied = await window.regexlabAPI.copyText(text);
  } else if (navigator.clipboard) {
    await navigator.clipboard.writeText(text);
    copied = true;
  }

  if (copied) {
    dom.btnCopyReplace.textContent = 'Copied!';
    dom.btnCopyReplace.classList.add('is-copied');
    if (copyTimer !== null) {
      window.clearTimeout(copyTimer);
    }
    copyTimer = window.setTimeout(() => {
      dom.btnCopyReplace.textContent = 'Copy Result';
      dom.btnCopyReplace.classList.remove('is-copied');
      copyTimer = null;
    }, 1600);
  }
}

function wireEvents(): void {
  dom.themeToggle.addEventListener('click', () => {
    applyTheme(state.theme === 'dark' ? 'light' : 'dark');
  });

  dom.patternInput.addEventListener('input', () => {
    state.pattern = dom.patternInput.value;
    recomputeAndRender();
  });

  dom.sampleInput.addEventListener('input', () => {
    state.sampleText = dom.sampleInput.value;
    recomputeAndRender();
  });

  dom.replaceInput.addEventListener('input', () => {
    state.replacement = dom.replaceInput.value;
    if (state.lastResult) {
      renderReplace(state.lastResult);
    }
  });

  const flagButtons: Array<[HTMLButtonElement, keyof RegexFlags]> = [
    [dom.flagI, 'i'],
    [dom.flagM, 'm'],
    [dom.flagS, 's'],
  ];
  for (const [btn, key] of flagButtons) {
    btn.addEventListener('click', () => {
      state.flags[key] = !state.flags[key];
      syncFlagButtons();
      recomputeAndRender();
    });
  }

  dom.btnResetPreset.addEventListener('click', () => {
    const preset = getPresetById(state.activePresetId ?? DEFAULT_PRESET_ID);
    loadPreset(preset);
  });

  dom.btnClearSample.addEventListener('click', () => {
    state.sampleText = '';
    dom.sampleInput.value = '';
    recomputeAndRender();
    dom.sampleInput.focus();
  });

  dom.tabBtnMatches.addEventListener('click', () => switchTab('matches'));
  dom.tabBtnReplace.addEventListener('click', () => switchTab('replace'));

  dom.matchesTbody.addEventListener('click', (e) => {
    const tr = (e.target as HTMLElement).closest<HTMLTableRowElement>('tr[data-match-index]');
    if (!tr) return;
    const idx = Number(tr.dataset.matchIndex);
    if (Number.isNaN(idx)) return;
    selectMatch(state.selectedMatchIndex === idx ? null : idx, 'preview');
  });

  dom.highlightedPreview.addEventListener('click', (e) => {
    const span = (e.target as HTMLElement).closest<HTMLElement>('.hl-match[data-match-index]');
    if (!span) return;
    const idx = Number(span.dataset.matchIndex);
    if (Number.isNaN(idx)) return;
    switchTab('matches');
    selectMatch(idx, 'table');
  });

  dom.btnDeselectMatch.addEventListener('click', () => {
    selectMatch(null, 'none');
  });

  dom.btnCopyReplace.addEventListener('click', () => {
    void copyReplaceResult();
  });

  window.addEventListener('keydown', (e) => {
    if (e.key === 'Escape' && state.selectedMatchIndex !== null) {
      selectMatch(null, 'none');
    }
  });

  setupSplitResize();
}

async function init(): Promise<void> {
  if (window.regexlabAPI && window.regexlabAPI.platform !== 'darwin') {
    document.documentElement.classList.add('platform-non-mac');
  }

  if (window.regexlabAPI) {
    try {
      const initialTheme = await window.regexlabAPI.getTheme();
      applyTheme(initialTheme, false);
    } catch {
      applyTheme('light', false);
    }
  } else {
    applyTheme('light', false);
  }

  renderPresetPills();
  wireEvents();
  loadPreset(initialPreset);
}

void init();
