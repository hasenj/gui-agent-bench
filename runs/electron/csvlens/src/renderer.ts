import { buildSearchIndex, filterAndSortIndices } from './csv';
import type { CsvDataset, SortState } from './types';

const ROW_HEIGHT = 34;
const OVERSCAN = 10;
const GUTTER_WIDTH = 64;
const MIN_COL_WIDTH = 72;
const MAX_COL_WIDTH = 640;

interface AppState {
  dataset: CsvDataset | null;
  searchIndex: string[];
  filteredIndices: number[];
  searchQuery: string;
  filterValue: string;
  sort: SortState | null;
  selectedFilteredPos: number;
  columnWidths: number[];
  theme: 'light' | 'dark';
  lastFilterMs: number;
}

const state: AppState = {
  dataset: null,
  searchIndex: [],
  filteredIndices: [],
  searchQuery: '',
  filterValue: '',
  sort: null,
  selectedFilteredPos: -1,
  columnWidths: [],
  theme: 'light',
  lastFilterMs: 0,
};

// DOM references
const btnOpen = document.getElementById('btn-open') as HTMLButtonElement;
const btnExport = document.getElementById('btn-export') as HTMLButtonElement;
const btnTheme = document.getElementById('btn-theme') as HTMLButtonElement;
const themeLabel = document.getElementById('theme-label') as HTMLSpanElement;
const themeIconSun = document.getElementById('icon-sun') as unknown as SVGElement;
const themeIconMoon = document.getElementById('icon-moon') as unknown as SVGElement;
const fileMeta = document.getElementById('file-meta') as HTMLDivElement;
const searchInput = document.getElementById('search-input') as HTMLInputElement;
const btnClearSearch = document.getElementById('btn-clear-search') as HTMLButtonElement;
const filterGroup = document.getElementById('filter-group') as HTMLDivElement;
const filterLabel = document.getElementById('filter-label') as HTMLLabelElement;
const statusFilter = document.getElementById('status-filter') as HTMLSelectElement;
const rowCountEl = document.getElementById('row-count') as HTMLSpanElement;
const btnResetFilters = document.getElementById('btn-reset-filters') as HTMLButtonElement;
const statsRightEl = document.getElementById('stats-right') as HTMLDivElement;
const tableScroll = document.getElementById('table-scroll') as HTMLDivElement;
const tableHeader = document.getElementById('table-header') as HTMLDivElement;
const tableBody = document.getElementById('table-body') as HTMLDivElement;
const tableRowsLayer = document.getElementById('table-rows-layer') as HTMLDivElement;
const emptyState = document.getElementById('empty-state') as HTMLDivElement;
const detailRowBadge = document.getElementById('detail-row-badge') as HTMLSpanElement;
const detailContent = document.getElementById('detail-content') as HTMLDivElement;
const btnCopyRow = document.getElementById('btn-copy-row') as HTMLButtonElement;
const statusMessage = document.getElementById('status-message') as HTMLSpanElement;

let renderRafId = 0;
let searchDebounceId = 0;
let toastTimerId = 0;
let lastRenderedStart = -1;
let lastRenderedEnd = -1;

function formatBytes(bytes: number): string {
  if (bytes < 1024) return `${bytes} B`;
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`;
  return `${(bytes / (1024 * 1024)).toFixed(2)} MB`;
}

function formatNumber(n: number): string {
  return n.toLocaleString('en-US');
}

function showToast(msg: string): void {
  statusMessage.textContent = msg;
  statusMessage.classList.add('visible');
  window.clearTimeout(toastTimerId);
  toastTimerId = window.setTimeout(() => {
    statusMessage.classList.remove('visible');
  }, 4000);
}

function getStatusBadgeClass(val: string): string | null {
  const lower = val.trim().toLowerCase();
  if (lower === 'paid' || lower === 'active' || lower === 'completed' || lower === 'approved') {
    return 'badge-success';
  }
  if (lower === 'pending' || lower === 'in progress' || lower === 'processing') {
    return 'badge-warning';
  }
  if (lower === 'overdue' || lower === 'failed' || lower === 'error' || lower === 'cancelled') {
    return 'badge-danger';
  }
  if (lower === 'refunded' || lower === 'credited') {
    return 'badge-info';
  }
  if (lower === 'draft' || lower === 'archived' || lower === 'inactive') {
    return 'badge-neutral';
  }
  return null;
}

function computeInitialColumnWidths(dataset: CsvDataset): number[] {
  const { headers, rows, numericColumns } = dataset;
  const sampleCount = Math.min(rows.length, 200);
  const widths: number[] = [];

  for (let c = 0; c < headers.length; c++) {
    let maxChars = headers[c].length + 2;
    for (let r = 0; r < sampleCount; r++) {
      const len = rows[r][c]?.length ?? 0;
      if (len > maxChars) maxChars = len;
    }
    const charPx = numericColumns[c] ? 7.6 : 7.0;
    const rawWidth = Math.round(maxChars * charPx + 26);
    const clamped = Math.max(88, Math.min(200, rawWidth));
    widths.push(clamped);
  }
  return widths;
}

function applyColumnWidthCssVars(): void {
  tableScroll.style.setProperty('--col-gutter', `${GUTTER_WIDTH}px`);
  for (let i = 0; i < state.columnWidths.length; i++) {
    tableScroll.style.setProperty(`--col-w-${i}`, `${state.columnWidths[i]}px`);
  }
}

function setTheme(theme: 'light' | 'dark'): void {
  state.theme = theme;
  document.documentElement.dataset.theme = theme;
  if (theme === 'dark') {
    themeLabel.textContent = 'Light';
    themeIconSun.style.display = 'inline';
    themeIconMoon.style.display = 'none';
  } else {
    themeLabel.textContent = 'Dark';
    themeIconSun.style.display = 'none';
    themeIconMoon.style.display = 'inline';
  }
}

function populateFilterControl(dataset: CsvDataset): void {
  if (dataset.filterColumnIndex >= 0 && dataset.filterValues.length > 0) {
    const colName = dataset.headers[dataset.filterColumnIndex];
    const labelText = colName.charAt(0).toUpperCase() + colName.slice(1);
    filterLabel.textContent = `${labelText}:`;
    statusFilter.innerHTML = '';

    const allOpt = document.createElement('option');
    allOpt.value = '';
    allOpt.textContent = `All (${dataset.filterValues.length})`;
    statusFilter.appendChild(allOpt);

    for (const val of dataset.filterValues) {
      const opt = document.createElement('option');
      opt.value = val;
      opt.textContent = val;
      statusFilter.appendChild(opt);
    }
    statusFilter.value = '';
    filterGroup.style.display = 'flex';
  } else {
    filterGroup.style.display = 'none';
    statusFilter.innerHTML = '';
  }
}

function renderTableHeader(): void {
  const dataset = state.dataset;
  tableHeader.innerHTML = '';
  if (!dataset) return;

  const gutter = document.createElement('div');
  gutter.className = 'header-cell gutter-cell';
  gutter.textContent = '#';
  tableHeader.appendChild(gutter);

  for (let c = 0; c < dataset.headers.length; c++) {
    const colName = dataset.headers[c];
    const isNumeric = dataset.numericColumns[c];
    const cell = document.createElement('div');
    cell.className = 'header-cell sortable';
    if (isNumeric) cell.classList.add('numeric');
    cell.style.width = `var(--col-w-${c})`;
    cell.dataset.colIndex = String(c);
    cell.dataset.colName = colName;

    const isSorted = state.sort?.columnIndex === c;
    if (isSorted) cell.classList.add('sorted');

    const labelSpan = document.createElement('span');
    labelSpan.className = 'header-label';
    labelSpan.textContent = colName;
    cell.appendChild(labelSpan);

    const sortSpan = document.createElement('span');
    sortSpan.className = 'sort-indicator';
    if (isSorted) {
      sortSpan.textContent = state.sort!.direction === 'asc' ? '▲' : '▼';
    } else {
      sortSpan.textContent = '⇅';
    }
    cell.appendChild(sortSpan);

    cell.addEventListener('click', (ev) => {
      if ((ev.target as HTMLElement).classList.contains('col-resizer')) return;
      toggleSort(c);
    });

    const resizer = document.createElement('div');
    resizer.className = 'col-resizer';
    resizer.title = 'Drag to resize column';
    resizer.addEventListener('mousedown', (ev) => {
      ev.preventDefault();
      ev.stopPropagation();
      startColumnResize(c, ev.clientX);
    });
    cell.appendChild(resizer);

    tableHeader.appendChild(cell);
  }
}

function startColumnResize(colIndex: number, startX: number): void {
  const startWidth = state.columnWidths[colIndex];
  document.body.classList.add('resizing-col');

  const onMove = (ev: MouseEvent): void => {
    const delta = ev.clientX - startX;
    const nextWidth = Math.max(MIN_COL_WIDTH, Math.min(MAX_COL_WIDTH, startWidth + delta));
    state.columnWidths[colIndex] = nextWidth;
    tableScroll.style.setProperty(`--col-w-${colIndex}`, `${nextWidth}px`);
  };

  const onUp = (): void => {
    document.body.classList.remove('resizing-col');
    window.removeEventListener('mousemove', onMove);
    window.removeEventListener('mouseup', onUp);
  };

  window.addEventListener('mousemove', onMove);
  window.addEventListener('mouseup', onUp);
}

function toggleSort(columnIndex: number): void {
  if (state.sort && state.sort.columnIndex === columnIndex) {
    state.sort = {
      columnIndex,
      direction: state.sort.direction === 'asc' ? 'desc' : 'asc',
    };
  } else {
    state.sort = { columnIndex, direction: 'asc' };
  }
  applyQueryAndRender(true);
}

function updateStatsBar(): void {
  const dataset = state.dataset;
  if (!dataset) {
    rowCountEl.textContent = 'No CSV loaded';
    statsRightEl.textContent = '';
    btnResetFilters.style.display = 'none';
    btnExport.disabled = true;
    return;
  }

  const total = dataset.rows.length;
  const shown = state.filteredIndices.length;
  rowCountEl.textContent = `Showing ${formatNumber(shown)} of ${formatNumber(total)} rows`;

  const hasActiveFilters =
    state.searchQuery.trim().length > 0 ||
    state.filterValue.length > 0 ||
    state.sort !== null;
  btnResetFilters.style.display = hasActiveFilters ? 'inline-flex' : 'none';
  btnExport.disabled = shown === 0;

  const sortSummary = state.sort
    ? `Sorted by ${dataset.headers[state.sort.columnIndex]} ${
        state.sort.direction === 'asc' ? '↑' : '↓'
      }`
    : 'Original order';
  statsRightEl.textContent = `${sortSummary} · ${dataset.headers.length} columns · ${state.lastFilterMs} ms`;
}

function renderVirtualRows(force = false): void {
  const dataset = state.dataset;
  if (!dataset) {
    tableRowsLayer.innerHTML = '';
    tableBody.style.height = '0px';
    emptyState.style.display = 'flex';
    return;
  }

  const count = state.filteredIndices.length;
  tableBody.style.height = `${count * ROW_HEIGHT}px`;

  if (count === 0) {
    tableRowsLayer.innerHTML = '';
    emptyState.style.display = 'flex';
    lastRenderedStart = -1;
    lastRenderedEnd = -1;
    return;
  }
  emptyState.style.display = 'none';

  const scrollTop = tableScroll.scrollTop;
  const viewportHeight = Math.max(tableScroll.clientHeight - ROW_HEIGHT, ROW_HEIGHT * 10);

  const visibleStart = Math.floor(scrollTop / ROW_HEIGHT);
  const visibleCount = Math.ceil(viewportHeight / ROW_HEIGHT);
  const start = Math.max(0, visibleStart - OVERSCAN);
  const end = Math.min(count, visibleStart + visibleCount + OVERSCAN);

  if (!force && start === lastRenderedStart && end === lastRenderedEnd) {
    return;
  }
  lastRenderedStart = start;
  lastRenderedEnd = end;

  tableRowsLayer.style.transform = `translate3d(0, ${start * ROW_HEIGHT}px, 0)`;

  const frag = document.createDocumentFragment();
  const { headers, rows, numericColumns, filterColumnIndex } = dataset;
  const colCount = headers.length;

  for (let pos = start; pos < end; pos++) {
    const rawIdx = state.filteredIndices[pos];
    const row = rows[rawIdx];

    const rowEl = document.createElement('div');
    rowEl.className = 'table-row';
    if (pos % 2 === 1) rowEl.classList.add('odd');
    if (pos === state.selectedFilteredPos) rowEl.classList.add('selected');
    rowEl.dataset.pos = String(pos);

    const gutterCell = document.createElement('div');
    gutterCell.className = 'table-cell gutter-cell';
    gutterCell.textContent = String(rawIdx + 1);
    rowEl.appendChild(gutterCell);

    for (let c = 0; c < colCount; c++) {
      const val = row[c] ?? '';
      const cellEl = document.createElement('div');
      cellEl.className = 'table-cell';
      cellEl.style.width = `var(--col-w-${c})`;

      if (numericColumns[c]) {
        cellEl.classList.add('numeric');
        cellEl.textContent = val;
      } else if (c === filterColumnIndex) {
        const badgeCls = getStatusBadgeClass(val);
        if (badgeCls) {
          const pill = document.createElement('span');
          pill.className = `status-badge ${badgeCls}`;
          pill.textContent = val;
          cellEl.appendChild(pill);
        } else {
          cellEl.textContent = val;
        }
      } else {
        cellEl.textContent = val;
      }

      rowEl.appendChild(cellEl);
    }

    frag.appendChild(rowEl);
  }

  tableRowsLayer.innerHTML = '';
  tableRowsLayer.appendChild(frag);
}

function renderDetailPane(): void {
  const dataset = state.dataset;
  if (
    !dataset ||
    state.selectedFilteredPos < 0 ||
    state.selectedFilteredPos >= state.filteredIndices.length
  ) {
    detailRowBadge.textContent = 'No selection';
    btnCopyRow.disabled = true;
    detailContent.innerHTML =
      '<div class="detail-empty">Select a row from the table to inspect all column values.</div>';
    return;
  }

  const rawIdx = state.filteredIndices[state.selectedFilteredPos];
  const row = dataset.rows[rawIdx];
  detailRowBadge.textContent = `Row #${formatNumber(rawIdx + 1)}`;
  btnCopyRow.disabled = false;

  const frag = document.createDocumentFragment();
  for (let c = 0; c < dataset.headers.length; c++) {
    const colName = dataset.headers[c];
    const val = row[c] ?? '';
    const isNumeric = dataset.numericColumns[c];

    const fieldEl = document.createElement('div');
    fieldEl.className = 'detail-field';

    const keyRow = document.createElement('div');
    keyRow.className = 'detail-key-row';

    const keyEl = document.createElement('span');
    keyEl.className = 'detail-key';
    keyEl.textContent = colName;
    keyRow.appendChild(keyEl);

    if (isNumeric) {
      const typeTag = document.createElement('span');
      typeTag.className = 'detail-type-tag';
      typeTag.textContent = 'num';
      keyRow.appendChild(typeTag);
    }
    fieldEl.appendChild(keyRow);

    const valEl = document.createElement('div');
    valEl.className = 'detail-value';
    if (isNumeric) valEl.classList.add('numeric');

    if (c === dataset.filterColumnIndex) {
      const badgeCls = getStatusBadgeClass(val);
      if (badgeCls) {
        const pill = document.createElement('span');
        pill.className = `status-badge ${badgeCls}`;
        pill.textContent = val;
        valEl.appendChild(pill);
      } else {
        valEl.textContent = val || '—';
      }
    } else if (val.length === 0) {
      valEl.classList.add('empty-val');
      valEl.textContent = '(empty)';
    } else {
      valEl.textContent = val;
    }

    fieldEl.appendChild(valEl);
    frag.appendChild(fieldEl);
  }

  detailContent.innerHTML = '';
  detailContent.appendChild(frag);
}

function selectRowAt(filteredPos: number, ensureVisible = false): void {
  const count = state.filteredIndices.length;
  if (count === 0) {
    state.selectedFilteredPos = -1;
    renderDetailPane();
    return;
  }

  const clamped = Math.max(0, Math.min(count - 1, filteredPos));
  state.selectedFilteredPos = clamped;

  if (ensureVisible) {
    const rowTop = clamped * ROW_HEIGHT;
    const rowBottom = rowTop + ROW_HEIGHT;
    const viewTop = tableScroll.scrollTop;
    const viewHeight = Math.max(tableScroll.clientHeight - ROW_HEIGHT, ROW_HEIGHT);
    const viewBottom = viewTop + viewHeight;

    if (rowTop < viewTop) {
      tableScroll.scrollTop = rowTop;
    } else if (rowBottom > viewBottom) {
      tableScroll.scrollTop = rowBottom - viewHeight;
    }
  }

  renderVirtualRows(true);
  renderDetailPane();
}

function applyQueryAndRender(resetScroll: boolean): void {
  const dataset = state.dataset;
  if (!dataset) return;

  const t0 = performance.now();
  state.filteredIndices = filterAndSortIndices(dataset.rows, state.searchIndex, {
    query: state.searchQuery,
    filterColumnIndex: dataset.filterColumnIndex,
    filterValue: state.filterValue,
    sort: state.sort,
    numericColumns: dataset.numericColumns,
  });
  state.lastFilterMs = Math.max(1, Math.round(performance.now() - t0));

  if (resetScroll) {
    tableScroll.scrollTop = 0;
  }
  state.selectedFilteredPos = state.filteredIndices.length > 0 ? 0 : -1;

  renderTableHeader();
  updateStatsBar();
  renderVirtualRows(true);
  renderDetailPane();
}

function loadDatasetIntoUi(dataset: CsvDataset): void {
  state.dataset = dataset;
  state.searchIndex = buildSearchIndex(dataset.rows);
  state.searchQuery = '';
  state.filterValue = '';
  state.sort = null;
  searchInput.value = '';
  btnClearSearch.style.display = 'none';

  state.columnWidths = computeInitialColumnWidths(dataset);
  applyColumnWidthCssVars();
  populateFilterControl(dataset);

  fileMeta.innerHTML = `<span class="file-name">${escapeHtml(dataset.fileName)}</span><span class="file-size">${formatBytes(dataset.fileSizeBytes)} · loaded in ${dataset.parseMs} ms</span>`;

  applyQueryAndRender(true);
}

function escapeHtml(text: string): string {
  return text
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;');
}

function resetAllFilters(): void {
  state.searchQuery = '';
  state.filterValue = '';
  state.sort = null;
  searchInput.value = '';
  btnClearSearch.style.display = 'none';
  statusFilter.value = '';
  applyQueryAndRender(true);
}

// Event Listeners
tableScroll.addEventListener('scroll', () => {
  if (renderRafId) return;
  renderRafId = window.requestAnimationFrame(() => {
    renderRafId = 0;
    renderVirtualRows(false);
  });
});

window.addEventListener('resize', () => {
  renderVirtualRows(true);
});

tableRowsLayer.addEventListener('click', (ev) => {
  const rowEl = (ev.target as HTMLElement).closest('.table-row') as HTMLElement | null;
  if (!rowEl || rowEl.dataset.pos === undefined) return;
  selectRowAt(Number(rowEl.dataset.pos), false);
});

searchInput.addEventListener('input', () => {
  const val = searchInput.value;
  btnClearSearch.style.display = val.length > 0 ? 'flex' : 'none';
  window.clearTimeout(searchDebounceId);
  searchDebounceId = window.setTimeout(() => {
    state.searchQuery = val;
    applyQueryAndRender(true);
  }, 35);
});

btnClearSearch.addEventListener('click', () => {
  searchInput.value = '';
  btnClearSearch.style.display = 'none';
  state.searchQuery = '';
  applyQueryAndRender(true);
  searchInput.focus();
});

statusFilter.addEventListener('change', () => {
  state.filterValue = statusFilter.value;
  applyQueryAndRender(true);
});

btnResetFilters.addEventListener('click', () => {
  resetAllFilters();
});

btnOpen.addEventListener('click', async () => {
  try {
    const dataset = await window.csvlens.openFileDialog();
    if (dataset) {
      loadDatasetIntoUi(dataset);
      showToast(`Loaded ${formatNumber(dataset.rows.length)} rows from ${dataset.fileName}`);
    }
  } catch (err) {
    showToast(`Failed to open CSV: ${(err as Error).message}`);
  }
});

btnExport.addEventListener('click', async () => {
  const dataset = state.dataset;
  if (!dataset || state.filteredIndices.length === 0) return;

  const baseName = dataset.fileName.replace(/\.csv$/i, '');
  const defaultFileName = `${baseName}_filtered.csv`;
  try {
    const res = await window.csvlens.exportFilteredCsv({
      rowIndices: state.filteredIndices,
      defaultFileName,
    });
    if (!res.canceled && res.filePath) {
      const outName = res.filePath.split(/[/\\]/).pop() ?? res.filePath;
      showToast(`Exported ${formatNumber(res.rowCount ?? 0)} rows to ${outName}`);
    }
  } catch (err) {
    showToast(`Export failed: ${(err as Error).message}`);
  }
});

btnTheme.addEventListener('click', () => {
  setTheme(state.theme === 'light' ? 'dark' : 'light');
});

btnCopyRow.addEventListener('click', async () => {
  const dataset = state.dataset;
  if (!dataset || state.selectedFilteredPos < 0) return;
  const rawIdx = state.filteredIndices[state.selectedFilteredPos];
  const row = dataset.rows[rawIdx];
  const obj: Record<string, string> = {};
  for (let c = 0; c < dataset.headers.length; c++) {
    obj[dataset.headers[c]] = row[c] ?? '';
  }
  try {
    await navigator.clipboard.writeText(JSON.stringify(obj, null, 2));
    showToast(`Copied Row #${formatNumber(rawIdx + 1)} as JSON`);
  } catch {
    showToast('Clipboard unavailable');
  }
});

window.addEventListener('keydown', (ev) => {
  if ((ev.metaKey || ev.ctrlKey) && ev.key.toLowerCase() === 'f') {
    ev.preventDefault();
    searchInput.focus();
    searchInput.select();
    return;
  }

  const active = document.activeElement;
  if (active === searchInput || active === statusFilter) {
    if (ev.key === 'Escape' && active === searchInput) {
      searchInput.blur();
    } else if (ev.key === 'ArrowDown' && active === searchInput) {
      ev.preventDefault();
      searchInput.blur();
      selectRowAt(Math.max(0, state.selectedFilteredPos), true);
    }
    return;
  }

  if (state.filteredIndices.length === 0) return;

  const pageStep = Math.max(1, Math.floor((tableScroll.clientHeight - ROW_HEIGHT) / ROW_HEIGHT));
  if (ev.key === 'ArrowDown') {
    ev.preventDefault();
    selectRowAt(state.selectedFilteredPos + 1, true);
  } else if (ev.key === 'ArrowUp') {
    ev.preventDefault();
    selectRowAt(state.selectedFilteredPos - 1, true);
  } else if (ev.key === 'PageDown') {
    ev.preventDefault();
    selectRowAt(state.selectedFilteredPos + pageStep, true);
  } else if (ev.key === 'PageUp') {
    ev.preventDefault();
    selectRowAt(state.selectedFilteredPos - pageStep, true);
  } else if (ev.key === 'Home') {
    ev.preventDefault();
    selectRowAt(0, true);
  } else if (ev.key === 'End') {
    ev.preventDefault();
    selectRowAt(state.filteredIndices.length - 1, true);
  }
});

// Expose read-only inspection hooks for headless verification
window.__csvlensDebug = {
  getState: () => {
    const firstRawIdx = state.filteredIndices[0];
    return {
      totalRows: state.dataset?.rows.length ?? 0,
      filteredRows: state.filteredIndices.length,
      renderedRows: tableRowsLayer.children.length,
      selectedFilteredPos: state.selectedFilteredPos,
      theme: state.theme,
      sort: state.sort,
      searchQuery: state.searchQuery,
      filterValue: state.filterValue,
      firstVisibleRow:
        state.dataset && firstRawIdx !== undefined ? state.dataset.rows[firstRawIdx] : null,
      detailFieldCount: detailContent.querySelectorAll('.detail-field').length,
    };
  },
  resetFilters: resetAllFilters,
};

async function init(): Promise<void> {
  setTheme('light');
  try {
    const dataset = await window.csvlens.loadInitialFile();
    if (dataset) {
      loadDatasetIntoUi(dataset);
    } else {
      updateStatsBar();
      renderVirtualRows(true);
      renderDetailPane();
    }
  } catch (err) {
    showToast(`Error loading CSV: ${(err as Error).message}`);
  }
  window.__csvlensReady = true;
}

init();
