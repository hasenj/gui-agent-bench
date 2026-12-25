import "./styles.css";
import {
  exportFilteredCsv,
  getRowDetail,
  getRows,
  initDefaultFile,
  openCsvPath,
  pickOpenCsvFile,
  pickSaveCsvFile,
  queryTable,
  type RowDetail,
  type SortDirection,
  type TableMeta,
  type TableRow,
} from "./api";
import {
  clampColumnWidth,
  computeInitialColumnWidths,
  computeVirtualRange,
  formatRowCount,
  GUTTER_WIDTH,
  nextSortState,
  ROW_HEIGHT,
  rowOffsetY,
  scrollTopForRow,
  statusTone,
  suggestExportFilename,
} from "./state";

const THEME_KEY = "csvlens-theme";
const CACHE_MARGIN = 40;
const FETCH_CHUNK = 140;

interface AppModel {
  meta: TableMeta | null;
  colWidths: number[];
  search: string;
  filterValue: string | null;
  sortCol: number | null;
  sortDir: SortDirection | null;
  selectedIndex: number | null;
  selectedDetail: RowDetail | null;
  lastElapsedMs: number;
  rowCache: Map<number, TableRow>;
  queryEpoch: number;
  fetchSeq: number;
  inFlightRange: { start: number; end: number; epoch: number } | null;
}

const model: AppModel = {
  meta: null,
  colWidths: [],
  search: "",
  filterValue: null,
  sortCol: null,
  sortDir: null,
  selectedIndex: null,
  selectedDetail: null,
  lastElapsedMs: 0,
  rowCache: new Map(),
  queryEpoch: 0,
  fetchSeq: 0,
  inFlightRange: null,
};

let dom: {
  openBtn: HTMLButtonElement;
  exportBtn: HTMLButtonElement;
  themeBtn: HTMLButtonElement;
  themeLabel: HTMLSpanElement;
  themeIcon: HTMLSpanElement;
  searchInput: HTMLInputElement;
  searchClear: HTMLButtonElement;
  filterGroup: HTMLDivElement;
  filterLabel: HTMLLabelElement;
  filterSelect: HTMLSelectElement;
  rowCount: HTMLSpanElement;
  headerViewport: HTMLDivElement;
  headerRow: HTMLDivElement;
  bodyViewport: HTMLDivElement;
  tableSpacer: HTMLDivElement;
  emptyState: HTMLDivElement;
  inspectorMeta: HTMLSpanElement;
  inspectorCopyJson: HTMLButtonElement;
  inspectorBody: HTMLDivElement;
  statusPath: HTMLSpanElement;
  statusTiming: HTMLSpanElement;
  statusCols: HTMLSpanElement;
  toast: HTMLDivElement;
};

let searchDebounceTimer: number | null = null;
let toastTimer: number | null = null;
let renderScheduled = false;

function buildShell(): void {
  const root = document.getElementById("app");
  if (!root) {
    throw new Error("Missing #app container");
  }

  root.innerHTML = `
    <div class="app-shell">
      <header class="toolbar">
        <div class="brand">
          <span class="brand-mark">CSV</span>
          <span>csvlens</span>
        </div>
        <button id="btn-open" class="btn" type="button" title="Open a local CSV file (⌘O)">
          Open CSV...
        </button>
        <div class="toolbar-divider"></div>
        <div class="search-wrap">
          <span class="search-icon" aria-hidden="true">
            <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
              <circle cx="11" cy="11" r="8"></circle>
              <line x1="21" y1="21" x2="16.65" y2="16.65"></line>
            </svg>
          </span>
          <input id="search-input" class="search-input" type="text" placeholder="Search all columns... (⌘F)" autocomplete="off" spellcheck="false" />
          <button id="search-clear" class="search-clear" type="button" aria-label="Clear search">&times;</button>
        </div>
        <div id="filter-group" class="filter-group" style="display: none;">
          <label id="filter-label" class="filter-label" for="filter-select">Status:</label>
          <select id="filter-select" class="filter-select">
            <option value="">All</option>
          </select>
        </div>
        <span id="row-count" class="row-count">No file loaded</span>
        <button id="btn-export" class="btn btn-primary" type="button" disabled title="Export currently filtered and sorted rows">
          Export Filtered CSV...
        </button>
        <button id="btn-theme" class="btn btn-icon" type="button" title="Toggle Light / Dark theme">
          <span id="theme-icon" aria-hidden="true"></span>
          <span id="theme-label">Dark</span>
        </button>
      </header>

      <main class="workspace">
        <section class="table-pane">
          <div id="header-viewport" class="table-header-viewport">
            <div id="header-row" class="table-header-row"></div>
          </div>
          <div id="body-viewport" class="table-body-viewport" tabindex="0" role="grid" aria-label="CSV rows">
            <div id="table-spacer" class="table-spacer"></div>
            <div id="empty-state" class="empty-state" style="display: none;"></div>
          </div>
        </section>

        <aside class="inspector-pane" aria-label="Row Detail Inspector">
          <div class="inspector-header">
            <div class="inspector-title-group">
              <span class="inspector-title">Row Detail</span>
              <span id="inspector-meta" class="inspector-meta"></span>
            </div>
            <button id="btn-copy-json" class="btn inspector-copy-btn" type="button" disabled>
              Copy JSON
            </button>
          </div>
          <div id="inspector-body" class="inspector-body">
            <div class="inspector-empty">Select a row to inspect all column values.</div>
          </div>
        </aside>
      </main>

      <footer class="statusbar">
        <span id="status-path" class="statusbar-path">Ready</span>
        <div class="statusbar-right">
          <span id="status-cols"></span>
          <span id="status-timing"></span>
          <span>&uarr;/&darr; Navigate &middot; Click header to sort &middot; Drag edge to resize</span>
        </div>
      </footer>
    </div>
    <div id="toast" class="toast" role="status" aria-live="polite"></div>
  `;

  dom = {
    openBtn: root.querySelector("#btn-open")!,
    exportBtn: root.querySelector("#btn-export")!,
    themeBtn: root.querySelector("#btn-theme")!,
    themeLabel: root.querySelector("#theme-label")!,
    themeIcon: root.querySelector("#theme-icon")!,
    searchInput: root.querySelector("#search-input")!,
    searchClear: root.querySelector("#search-clear")!,
    filterGroup: root.querySelector("#filter-group")!,
    filterLabel: root.querySelector("#filter-label")!,
    filterSelect: root.querySelector("#filter-select")!,
    rowCount: root.querySelector("#row-count")!,
    headerViewport: root.querySelector("#header-viewport")!,
    headerRow: root.querySelector("#header-row")!,
    bodyViewport: root.querySelector("#body-viewport")!,
    tableSpacer: root.querySelector("#table-spacer")!,
    emptyState: root.querySelector("#empty-state")!,
    inspectorMeta: root.querySelector("#inspector-meta")!,
    inspectorCopyJson: root.querySelector("#btn-copy-json")!,
    inspectorBody: root.querySelector("#inspector-body")!,
    statusPath: root.querySelector("#status-path")!,
    statusTiming: root.querySelector("#status-timing")!,
    statusCols: root.querySelector("#status-cols")!,
    toast: root.querySelector("#toast")!,
  };
}

function showToast(message: string): void {
  dom.toast.textContent = message;
  dom.toast.classList.add("visible");
  if (toastTimer !== null) {
    window.clearTimeout(toastTimer);
  }
  toastTimer = window.setTimeout(() => {
    dom.toast.classList.remove("visible");
    toastTimer = null;
  }, 2600);
}

function applyTheme(theme: "light" | "dark"): void {
  document.documentElement.setAttribute("data-theme", theme);
  localStorage.setItem(THEME_KEY, theme);
  if (theme === "dark") {
    dom.themeLabel.textContent = "Light";
    dom.themeIcon.innerHTML = `<svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="5"></circle><line x1="12" y1="1" x2="12" y2="3"></line><line x1="12" y1="21" x2="12" y2="23"></line><line x1="4.22" y1="4.22" x2="5.64" y2="5.64"></line><line x1="18.36" y1="18.36" x2="19.78" y2="19.78"></line><line x1="1" y1="12" x2="3" y2="12"></line><line x1="21" y1="12" x2="23" y2="12"></line><line x1="4.22" y1="19.78" x2="5.64" y2="18.36"></line><line x1="18.36" y1="5.64" x2="19.78" y2="4.22"></line></svg>`;
  } else {
    dom.themeLabel.textContent = "Dark";
    dom.themeIcon.innerHTML = `<svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M21 12.79A9 9 0 1 1 11.21 3 7 7 0 0 0 21 12.79z"></path></svg>`;
  }
}

function initTheme(): void {
  const saved = localStorage.getItem(THEME_KEY);
  const initial = saved === "dark" || saved === "light" ? saved : "light";
  applyTheme(initial);
}

function totalTableWidth(): number {
  let sum = GUTTER_WIDTH;
  for (const w of model.colWidths) {
    sum += w;
  }
  return sum;
}

function renderHeaders(): void {
  dom.headerRow.innerHTML = "";
  const meta = model.meta;
  if (!meta) {
    return;
  }

  dom.headerRow.style.width = `${totalTableWidth()}px`;

  const gutter = document.createElement("div");
  gutter.className = "header-cell gutter";
  gutter.style.width = `${GUTTER_WIDTH}px`;
  gutter.textContent = "#";
  dom.headerRow.appendChild(gutter);

  meta.headers.forEach((header, colIdx) => {
    const cell = document.createElement("div");
    cell.className = "header-cell";
    if (meta.numericCols[colIdx]) {
      cell.classList.add("numeric");
    }
    if (model.sortCol === colIdx) {
      cell.classList.add("sorted");
    }
    cell.style.width = `${model.colWidths[colIdx]}px`;
    cell.title = `Click to sort by ${header}`;

    const label = document.createElement("span");
    label.className = "header-label";
    label.textContent = header;

    const sortIcon = document.createElement("span");
    sortIcon.className = "sort-indicator";
    if (model.sortCol === colIdx) {
      sortIcon.textContent = model.sortDir === "asc" ? "▲" : "▼";
    } else {
      sortIcon.textContent = "↕";
    }

    if (meta.numericCols[colIdx]) {
      cell.appendChild(sortIcon);
      cell.appendChild(label);
    } else {
      cell.appendChild(label);
      cell.appendChild(sortIcon);
    }

    cell.addEventListener("click", (ev) => {
      if ((ev.target as HTMLElement).classList.contains("col-resizer")) {
        return;
      }
      const next = nextSortState(model.sortCol, model.sortDir, colIdx);
      model.sortCol = next.sortCol;
      model.sortDir = next.sortDir;
      void runQuery();
    });

    const resizer = document.createElement("div");
    resizer.className = "col-resizer";
    resizer.title = "Drag to resize column (double-click to auto-fit)";
    resizer.addEventListener("mousedown", (ev) => {
      ev.preventDefault();
      ev.stopPropagation();
      startColumnResize(colIdx, ev.clientX, resizer);
    });
    resizer.addEventListener("dblclick", (ev) => {
      ev.preventDefault();
      ev.stopPropagation();
      resetColumnWidth(colIdx);
    });
    cell.appendChild(resizer);

    dom.headerRow.appendChild(cell);
  });
}

function startColumnResize(
  colIdx: number,
  startX: number,
  handle: HTMLDivElement,
): void {
  const startWidth = model.colWidths[colIdx];
  handle.classList.add("active");
  document.body.classList.add("resizing-columns");

  const onMove = (ev: MouseEvent) => {
    const delta = ev.clientX - startX;
    model.colWidths[colIdx] = clampColumnWidth(startWidth + delta);
    applyColumnWidthsFast();
  };

  const onUp = () => {
    handle.classList.remove("active");
    document.body.classList.remove("resizing-columns");
    window.removeEventListener("mousemove", onMove);
    window.removeEventListener("mouseup", onUp);
  };

  window.addEventListener("mousemove", onMove);
  window.addEventListener("mouseup", onUp);
}

function resetColumnWidth(colIdx: number): void {
  const meta = model.meta;
  if (!meta) return;
  const sample = Array.from(model.rowCache.values()).slice(0, 40);
  const computed = computeInitialColumnWidths(
    meta.headers,
    meta.numericCols,
    sample.length > 0 ? sample : meta.initialRows,
  );
  model.colWidths[colIdx] = computed[colIdx];
  applyColumnWidthsFast();
}

function applyColumnWidthsFast(): void {
  const totalWidth = totalTableWidth();
  dom.headerRow.style.width = `${totalWidth}px`;
  dom.tableSpacer.style.width = `${totalWidth}px`;

  const headerCells = dom.headerRow.children;
  for (let i = 0; i < model.colWidths.length; i++) {
    const cell = headerCells[i + 1] as HTMLElement | undefined;
    if (cell) {
      cell.style.width = `${model.colWidths[i]}px`;
    }
  }

  const rowNodes = dom.tableSpacer.children;
  for (let r = 0; r < rowNodes.length; r++) {
    const rowEl = rowNodes[r] as HTMLElement;
    rowEl.style.width = `${totalWidth}px`;
    for (let i = 0; i < model.colWidths.length; i++) {
      const cell = rowEl.children[i + 1] as HTMLElement | undefined;
      if (cell) {
        cell.style.width = `${model.colWidths[i]}px`;
      }
    }
  }
}

function updateToolbarMetadata(): void {
  const meta = model.meta;
  if (!meta) {
    dom.rowCount.textContent = "No file loaded";
    dom.exportBtn.disabled = true;
    dom.filterGroup.style.display = "none";
    dom.statusPath.textContent = "Ready — open a CSV file to begin";
    dom.statusCols.textContent = "";
    dom.statusTiming.textContent = "";
    return;
  }

  dom.rowCount.textContent = formatRowCount(meta.filteredRows, meta.totalRows);
  dom.exportBtn.disabled = meta.filteredRows === 0;
  dom.statusPath.textContent = meta.filePath;
  dom.statusPath.title = meta.filePath;
  dom.statusCols.textContent = `${meta.headers.length} columns`;
  dom.statusTiming.textContent = `${model.lastElapsedMs} ms`;
}

function populateFilterDropdown(meta: TableMeta): void {
  if (meta.filterCol !== null && meta.filterColName && meta.filterValues.length > 0) {
    dom.filterGroup.style.display = "inline-flex";
    dom.filterLabel.textContent = `${meta.filterColName}:`;
    dom.filterSelect.innerHTML = "";
    const allOpt = document.createElement("option");
    allOpt.value = "";
    allOpt.textContent = "All";
    dom.filterSelect.appendChild(allOpt);
    for (const val of meta.filterValues) {
      const opt = document.createElement("option");
      opt.value = val;
      opt.textContent = val;
      dom.filterSelect.appendChild(opt);
    }
    dom.filterSelect.value = "";
  } else {
    dom.filterGroup.style.display = "none";
  }
}

function scheduleRender(): void {
  if (renderScheduled) return;
  renderScheduled = true;
  window.requestAnimationFrame(() => {
    renderScheduled = false;
    renderVisibleRows();
  });
}

function ensureRowsLoaded(startIndex: number, endIndex: number): void {
  const meta = model.meta;
  if (!meta || meta.filteredRows === 0) return;

  let missingStart = -1;
  let missingEnd = -1;
  for (let i = startIndex; i < endIndex; i++) {
    if (!model.rowCache.has(i)) {
      if (missingStart === -1) missingStart = i;
      missingEnd = i + 1;
    }
  }
  if (missingStart === -1) return;

  const fetchStart = Math.max(0, missingStart - CACHE_MARGIN);
  const fetchCount = Math.max(FETCH_CHUNK, missingEnd - fetchStart + CACHE_MARGIN);
  const fetchEnd = Math.min(meta.filteredRows, fetchStart + fetchCount);

  if (
    model.inFlightRange &&
    model.inFlightRange.epoch === model.queryEpoch &&
    model.inFlightRange.start <= missingStart &&
    model.inFlightRange.end >= missingEnd
  ) {
    return;
  }

  const epoch = model.queryEpoch;
  const seq = ++model.fetchSeq;
  model.inFlightRange = { start: fetchStart, end: fetchEnd, epoch };

  void getRows(fetchStart, fetchEnd - fetchStart)
    .then((slice) => {
      if (epoch !== model.queryEpoch) return;
      if (seq === model.fetchSeq) {
        model.inFlightRange = null;
      }
      for (const row of slice.rows) {
        model.rowCache.set(row.filteredIndex, row);
      }
      // Keep cache bounded (~2,500 rows max)
      if (model.rowCache.size > 2500) {
        const keepMin = Math.max(0, startIndex - 600);
        const keepMax = endIndex + 600;
        for (const key of model.rowCache.keys()) {
          if (key < keepMin || key > keepMax) {
            model.rowCache.delete(key);
          }
        }
      }
      scheduleRender();
    })
    .catch((err) => {
      if (seq === model.fetchSeq) {
        model.inFlightRange = null;
      }
      showToast(`Failed to load rows: ${String(err)}`);
    });
}

function renderVisibleRows(): void {
  const meta = model.meta;
  if (!meta) {
    dom.tableSpacer.style.height = "0px";
    dom.tableSpacer.innerHTML = "";
    dom.emptyState.style.display = "flex";
    dom.emptyState.innerHTML = `
      <div class="empty-state-title">No CSV File Loaded</div>
      <div class="empty-state-sub">Click <strong>Open CSV...</strong> to inspect any local CSV file.</div>
    `;
    return;
  }

  if (meta.filteredRows === 0) {
    dom.tableSpacer.style.height = "0px";
    dom.tableSpacer.innerHTML = "";
    dom.emptyState.style.display = "flex";
    dom.emptyState.innerHTML = `
      <div class="empty-state-title">No Matching Rows</div>
      <div class="empty-state-sub">Try adjusting your search query or status filter.</div>
    `;
    return;
  }

  dom.emptyState.style.display = "none";

  const scrollTop = dom.bodyViewport.scrollTop;
  const viewportHeight = dom.bodyViewport.clientHeight || 600;
  const range = computeVirtualRange(
    scrollTop,
    viewportHeight,
    meta.filteredRows,
    ROW_HEIGHT,
    12,
  );

  const width = totalTableWidth();
  dom.tableSpacer.style.height = `${range.totalHeight}px`;
  dom.tableSpacer.style.width = `${width}px`;

  ensureRowsLoaded(range.startIndex, range.endIndex);

  const frag = document.createDocumentFragment();
  for (let idx = range.startIndex; idx < range.endIndex; idx++) {
    const row = model.rowCache.get(idx);
    const rowEl = document.createElement("div");
    rowEl.className = "table-row";
    if (idx % 2 === 1) rowEl.classList.add("alt");
    if (model.selectedIndex === idx) rowEl.classList.add("selected");
    rowEl.style.transform = `translateY(${rowOffsetY(idx, ROW_HEIGHT, range.scale)}px)`;
    rowEl.style.width = `${width}px`;
    rowEl.dataset.index = String(idx);
    rowEl.setAttribute("role", "row");

    const gutter = document.createElement("div");
    gutter.className = "table-cell gutter";
    gutter.style.width = `${GUTTER_WIDTH}px`;
    gutter.textContent = row ? String(row.originalRow) : String(idx + 1);
    rowEl.appendChild(gutter);

    if (row) {
      for (let colIdx = 0; colIdx < meta.headers.length; colIdx++) {
        const cell = document.createElement("div");
        cell.className = "table-cell";
        if (meta.numericCols[colIdx]) {
          cell.classList.add("numeric");
        }
        cell.style.width = `${model.colWidths[colIdx]}px`;

        const value = row.cells[colIdx] ?? "";
        if (meta.filterCol === colIdx && value.trim().length > 0) {
          const pill = document.createElement("span");
          pill.className = `status-pill ${statusTone(value)}`;
          pill.textContent = value;
          cell.appendChild(pill);
        } else {
          const span = document.createElement("span");
          span.className = "table-cell-text";
          span.textContent = value;
          cell.appendChild(span);
        }
        rowEl.appendChild(cell);
      }
    } else {
      for (let colIdx = 0; colIdx < meta.headers.length; colIdx++) {
        const cell = document.createElement("div");
        cell.className = "table-cell";
        cell.style.width = `${model.colWidths[colIdx]}px`;
        rowEl.appendChild(cell);
      }
    }

    frag.appendChild(rowEl);
  }

  dom.tableSpacer.replaceChildren(frag);
}

async function selectRow(filteredIndex: number | null, scrollIntoView = false): Promise<void> {
  const meta = model.meta;
  if (!meta || meta.filteredRows === 0 || filteredIndex === null) {
    model.selectedIndex = null;
    model.selectedDetail = null;
    renderInspector();
    scheduleRender();
    return;
  }

  const clamped = Math.max(0, Math.min(meta.filteredRows - 1, filteredIndex));
  model.selectedIndex = clamped;

  if (scrollIntoView) {
    const targetTop = scrollTopForRow(
      clamped,
      dom.bodyViewport.scrollTop,
      dom.bodyViewport.clientHeight,
      meta.filteredRows,
      ROW_HEIGHT,
    );
    if (targetTop !== dom.bodyViewport.scrollTop) {
      dom.bodyViewport.scrollTop = targetTop;
    }
  }

  scheduleRender();

  const epoch = model.queryEpoch;
  try {
    const detail = await getRowDetail(clamped);
    if (epoch !== model.queryEpoch || model.selectedIndex !== clamped) return;
    model.selectedDetail = detail;
    renderInspector();
  } catch (err) {
    showToast(`Failed to inspect row: ${String(err)}`);
  }
}

function renderInspector(): void {
  const detail = model.selectedDetail;
  const meta = model.meta;

  if (!detail || !meta) {
    dom.inspectorMeta.textContent = "";
    dom.inspectorCopyJson.disabled = true;
    dom.inspectorBody.innerHTML = `<div class="inspector-empty">Select a row to inspect all column values.</div>`;
    return;
  }

  dom.inspectorMeta.textContent = `Row ${(detail.filteredIndex + 1).toLocaleString()} · Line #${detail.originalRow.toLocaleString()}`;
  dom.inspectorCopyJson.disabled = false;

  const frag = document.createDocumentFragment();
  for (const field of detail.fields) {
    const card = document.createElement("div");
    card.className = "field-card";

    const top = document.createElement("div");
    top.className = "field-card-top";

    const name = document.createElement("span");
    name.className = "field-name";
    name.textContent = field.column;

    const copyBtn = document.createElement("button");
    copyBtn.type = "button";
    copyBtn.className = "field-copy";
    copyBtn.textContent = "Copy";
    copyBtn.addEventListener("click", () => {
      void copyText(field.value, `Copied ${field.column}`);
    });

    top.appendChild(name);
    top.appendChild(copyBtn);
    card.appendChild(top);

    const valEl = document.createElement("div");
    valEl.className = "field-value";
    if (field.isNumeric) valEl.classList.add("numeric");

    if (field.value.length === 0) {
      valEl.classList.add("empty");
      valEl.textContent = "(empty)";
    } else if (
      meta.filterColName &&
      field.column === meta.filterColName
    ) {
      const pill = document.createElement("span");
      pill.className = `status-pill ${statusTone(field.value)}`;
      pill.textContent = field.value;
      valEl.appendChild(pill);
    } else {
      valEl.textContent = field.value;
    }

    card.appendChild(valEl);
    frag.appendChild(card);
  }

  dom.inspectorBody.replaceChildren(frag);
}

async function copyText(text: string, label: string): Promise<void> {
  try {
    await navigator.clipboard.writeText(text);
    showToast(label);
  } catch {
    showToast("Clipboard unavailable");
  }
}

async function applyLoadedMeta(meta: TableMeta): Promise<void> {
  model.queryEpoch += 1;
  model.inFlightRange = null;
  model.meta = meta;
  model.search = "";
  model.filterValue = null;
  model.sortCol = null;
  model.sortDir = null;
  model.lastElapsedMs = meta.loadMs;
  model.colWidths = computeInitialColumnWidths(
    meta.headers,
    meta.numericCols,
    meta.initialRows,
  );
  model.rowCache.clear();
  for (const row of meta.initialRows) {
    model.rowCache.set(row.filteredIndex, row);
  }

  dom.searchInput.value = "";
  dom.searchClear.classList.remove("visible");
  dom.bodyViewport.scrollTop = 0;
  dom.bodyViewport.scrollLeft = 0;
  dom.headerViewport.scrollLeft = 0;

  populateFilterDropdown(meta);
  renderHeaders();
  updateToolbarMetadata();
  renderVisibleRows();

  if (meta.filteredRows > 0) {
    await selectRow(0, false);
  } else {
    await selectRow(null, false);
  }
}

async function runQuery(): Promise<void> {
  const meta = model.meta;
  if (!meta) return;

  const epoch = ++model.queryEpoch;
  model.inFlightRange = null;

  try {
    const res = await queryTable({
      search: model.search,
      filterValue: model.filterValue,
      sortCol: model.sortCol,
      sortDir: model.sortDir,
      initialLimit: FETCH_CHUNK,
    });
    if (epoch !== model.queryEpoch) return;

    meta.totalRows = res.totalRows;
    meta.filteredRows = res.filteredRows;
    model.lastElapsedMs = res.elapsedMs;
    model.rowCache.clear();
    for (const row of res.initialRows) {
      model.rowCache.set(row.filteredIndex, row);
    }

    dom.bodyViewport.scrollTop = 0;
    renderHeaders();
    updateToolbarMetadata();
    renderVisibleRows();

    if (res.filteredRows > 0) {
      await selectRow(0, false);
    } else {
      await selectRow(null, false);
    }
  } catch (err) {
    showToast(`Query failed: ${String(err)}`);
  }
}

async function handleOpenCsv(): Promise<void> {
  try {
    const path = await pickOpenCsvFile();
    if (!path) return;
    const meta = await openCsvPath(path);
    await applyLoadedMeta(meta);
    showToast(`Loaded ${meta.fileName} (${meta.totalRows.toLocaleString()} rows)`);
  } catch (err) {
    showToast(`Failed to open CSV: ${String(err)}`);
  }
}

async function handleExportCsv(): Promise<void> {
  const meta = model.meta;
  if (!meta || meta.filteredRows === 0) return;

  try {
    const dest = await pickSaveCsvFile(suggestExportFilename(meta.fileName));
    if (!dest) return;
    const result = await exportFilteredCsv(dest);
    showToast(`Exported ${result.rowsWritten.toLocaleString()} rows`);
  } catch (err) {
    showToast(`Export failed: ${String(err)}`);
  }
}

function bindEvents(): void {
  dom.openBtn.addEventListener("click", () => void handleOpenCsv());
  dom.exportBtn.addEventListener("click", () => void handleExportCsv());

  dom.themeBtn.addEventListener("click", () => {
    const current = document.documentElement.getAttribute("data-theme");
    applyTheme(current === "dark" ? "light" : "dark");
  });

  dom.searchInput.addEventListener("input", () => {
    const val = dom.searchInput.value;
    model.search = val;
    dom.searchClear.classList.toggle("visible", val.length > 0);
    if (searchDebounceTimer !== null) {
      window.clearTimeout(searchDebounceTimer);
    }
    searchDebounceTimer = window.setTimeout(() => {
      searchDebounceTimer = null;
      void runQuery();
    }, 35);
  });

  dom.searchClear.addEventListener("click", () => {
    dom.searchInput.value = "";
    dom.searchClear.classList.remove("visible");
    model.search = "";
    void runQuery();
    dom.searchInput.focus();
  });

  dom.filterSelect.addEventListener("change", () => {
    const val = dom.filterSelect.value;
    model.filterValue = val.length > 0 ? val : null;
    void runQuery();
  });

  dom.bodyViewport.addEventListener("scroll", () => {
    dom.headerViewport.scrollLeft = dom.bodyViewport.scrollLeft;
    scheduleRender();
  });

  dom.tableSpacer.addEventListener("click", (ev) => {
    const rowEl = (ev.target as HTMLElement).closest<HTMLElement>(".table-row");
    if (!rowEl || !rowEl.dataset.index) return;
    const idx = Number.parseInt(rowEl.dataset.index, 10);
    if (!Number.isNaN(idx)) {
      dom.bodyViewport.focus({ preventScroll: true });
      void selectRow(idx, false);
    }
  });

  dom.inspectorCopyJson.addEventListener("click", () => {
    const detail = model.selectedDetail;
    if (!detail) return;
    const obj: Record<string, string> = {};
    for (const f of detail.fields) {
      obj[f.column] = f.value;
    }
    void copyText(JSON.stringify(obj, null, 2), "Copied row as JSON");
  });

  window.addEventListener("resize", () => scheduleRender());

  window.addEventListener("keydown", (ev) => {
    const metaOrCtrl = ev.metaKey || ev.ctrlKey;
    if (metaOrCtrl && ev.key.toLowerCase() === "f") {
      ev.preventDefault();
      dom.searchInput.focus();
      dom.searchInput.select();
      return;
    }
    if (metaOrCtrl && ev.key.toLowerCase() === "o") {
      ev.preventDefault();
      void handleOpenCsv();
      return;
    }

    const active = document.activeElement;
    if (
      active instanceof HTMLInputElement ||
      active instanceof HTMLSelectElement ||
      active instanceof HTMLTextAreaElement
    ) {
      if (ev.key === "Escape" && active === dom.searchInput && dom.searchInput.value) {
        dom.searchInput.value = "";
        dom.searchClear.classList.remove("visible");
        model.search = "";
        void runQuery();
      }
      return;
    }

    const meta = model.meta;
    if (!meta || meta.filteredRows === 0) return;

    const current = model.selectedIndex ?? -1;
    const pageStep = Math.max(1, Math.floor(dom.bodyViewport.clientHeight / ROW_HEIGHT) - 1);

    if (ev.key === "ArrowDown") {
      ev.preventDefault();
      void selectRow(current < 0 ? 0 : current + 1, true);
    } else if (ev.key === "ArrowUp") {
      ev.preventDefault();
      void selectRow(current <= 0 ? 0 : current - 1, true);
    } else if (ev.key === "PageDown") {
      ev.preventDefault();
      void selectRow(current < 0 ? 0 : current + pageStep, true);
    } else if (ev.key === "PageUp") {
      ev.preventDefault();
      void selectRow(current <= 0 ? 0 : current - pageStep, true);
    } else if (ev.key === "Home") {
      ev.preventDefault();
      void selectRow(0, true);
    } else if (ev.key === "End") {
      ev.preventDefault();
      void selectRow(meta.filteredRows - 1, true);
    }
  });
}

async function bootstrap(): Promise<void> {
  buildShell();
  initTheme();
  bindEvents();
  updateToolbarMetadata();
  renderVisibleRows();

  try {
    const initial = await initDefaultFile();
    if (initial) {
      await applyLoadedMeta(initial);
    }
  } catch (err) {
    showToast(`Startup load failed: ${String(err)}`);
  }
}

void bootstrap();
