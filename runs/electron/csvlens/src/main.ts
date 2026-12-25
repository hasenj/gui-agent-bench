import { app, BrowserWindow, dialog, ipcMain, Menu } from 'electron';
import fs from 'node:fs';
import path from 'node:path';
import { performance } from 'node:perf_hooks';
import {
  detectFilterColumn,
  detectNumericColumns,
  parseCsv,
  serializeCsv,
} from './csv';
import type { CsvDataset, CsvExportRequest, CsvExportResult } from './types';

interface StoredDataset {
  filePath: string;
  headers: string[];
  rows: string[][];
}

let mainWindow: BrowserWindow | null = null;
let currentDataset: StoredDataset | null = null;

function getCaptureDirFromArgv(argv: string[]): string | null {
  for (const arg of argv) {
    if (arg.startsWith('--capture-screenshots=')) {
      return arg.slice('--capture-screenshots='.length).trim() || null;
    }
  }
  return null;
}

function getCliCsvPath(argv: string[]): string | null {
  const startIdx = app.isPackaged ? 1 : 2;
  for (let i = startIdx; i < argv.length; i++) {
    const arg = argv[i];
    if (!arg || arg.startsWith('-')) continue;
    const resolved = path.resolve(process.cwd(), arg);
    if (fs.existsSync(resolved) && fs.statSync(resolved).isFile()) {
      return resolved;
    }
  }
  return null;
}

function resolveDefaultFixturePath(): string | null {
  const candidates = [
    path.resolve(app.getAppPath(), '../../../fixtures/sample_50k.csv'),
    path.resolve(process.cwd(), '../../../fixtures/sample_50k.csv'),
    path.resolve(process.cwd(), 'fixtures/sample_50k.csv'),
    path.resolve(
      path.dirname(process.execPath),
      '../../../../../../../fixtures/sample_50k.csv',
    ),
    path.resolve(
      path.dirname(process.execPath),
      '../../../../../../fixtures/sample_50k.csv',
    ),
  ];

  for (const candidate of candidates) {
    try {
      if (fs.existsSync(candidate) && fs.statSync(candidate).isFile()) {
        return candidate;
      }
    } catch {
      // Ignore unreadable candidate path
    }
  }
  return null;
}

async function loadCsvFromDisk(filePath: string): Promise<CsvDataset> {
  const t0 = performance.now();
  const [stat, content] = await Promise.all([
    fs.promises.stat(filePath),
    fs.promises.readFile(filePath, 'utf8'),
  ]);
  const { headers, rows } = parseCsv(content);
  const numericColumns = detectNumericColumns(headers, rows);
  const { columnIndex: filterColumnIndex, values: filterValues } = detectFilterColumn(
    headers,
    rows,
    numericColumns,
  );
  const parseMs = Math.round(performance.now() - t0);

  currentDataset = { filePath, headers, rows };
  const fileName = path.basename(filePath);
  if (mainWindow && !mainWindow.isDestroyed()) {
    mainWindow.setTitle(`csvlens — ${fileName}`);
  }

  return {
    filePath,
    fileName,
    fileSizeBytes: stat.size,
    headers,
    rows,
    numericColumns,
    filterColumnIndex,
    filterValues,
    parseMs,
  };
}

function registerIpcHandlers(): void {
  ipcMain.handle('csv:load-initial', async (): Promise<CsvDataset | null> => {
    const cliPath = getCliCsvPath(process.argv);
    const targetPath = cliPath ?? resolveDefaultFixturePath();
    if (!targetPath) return null;
    return loadCsvFromDisk(targetPath);
  });

  ipcMain.handle('csv:open-dialog', async (): Promise<CsvDataset | null> => {
    const owner = mainWindow ?? undefined;
    const res = await dialog.showOpenDialog(owner as BrowserWindow, {
      title: 'Open CSV File',
      properties: ['openFile'],
      filters: [
        { name: 'CSV Files', extensions: ['csv', 'tsv', 'txt'] },
        { name: 'All Files', extensions: ['*'] },
      ],
    });
    if (res.canceled || res.filePaths.length === 0) {
      return null;
    }
    return loadCsvFromDisk(res.filePaths[0]);
  });

  ipcMain.handle(
    'csv:export',
    async (_event, req: CsvExportRequest): Promise<CsvExportResult> => {
      if (!currentDataset) {
        return { canceled: true };
      }
      const owner = mainWindow ?? undefined;
      const res = await dialog.showSaveDialog(owner as BrowserWindow, {
        title: 'Export Filtered CSV',
        defaultPath: req.defaultFileName || 'filtered.csv',
        filters: [{ name: 'CSV Files', extensions: ['csv'] }],
      });
      if (res.canceled || !res.filePath) {
        return { canceled: true };
      }

      const csvText = serializeCsv(
        currentDataset.headers,
        currentDataset.rows,
        req.rowIndices,
      );
      await fs.promises.writeFile(res.filePath, csvText, 'utf8');
      return {
        canceled: false,
        filePath: res.filePath,
        rowCount: req.rowIndices.length,
      };
    },
  );
}

function buildAppMenu(): void {
  const isMac = process.platform === 'darwin';
  const template: Electron.MenuItemConstructorOptions[] = [
    ...(isMac
      ? [
          {
            label: app.name,
            submenu: [
              { role: 'about' as const },
              { type: 'separator' as const },
              { role: 'hide' as const },
              { role: 'hideOthers' as const },
              { role: 'unhide' as const },
              { type: 'separator' as const },
              { role: 'quit' as const },
            ],
          },
        ]
      : []),
    {
      label: 'File',
      submenu: [
        {
          label: 'Open CSV...',
          accelerator: 'CmdOrCtrl+O',
          click: () => {
            mainWindow?.webContents.executeJavaScript(
              'document.getElementById("btn-open")?.click()',
            );
          },
        },
        {
          label: 'Export Filtered CSV...',
          accelerator: 'CmdOrCtrl+E',
          click: () => {
            mainWindow?.webContents.executeJavaScript(
              'document.getElementById("btn-export")?.click()',
            );
          },
        },
        { type: 'separator' },
        isMac ? { role: 'close' } : { role: 'quit' },
      ],
    },
    {
      label: 'Edit',
      submenu: [
        { role: 'undo' },
        { role: 'redo' },
        { type: 'separator' },
        { role: 'cut' },
        { role: 'copy' },
        { role: 'paste' },
        { role: 'selectAll' },
      ],
    },
    {
      label: 'View',
      submenu: [
        { role: 'reload' },
        { role: 'toggleDevTools' },
        { type: 'separator' },
        { role: 'resetZoom' },
        { role: 'zoomIn' },
        { role: 'zoomOut' },
        { type: 'separator' },
        { role: 'togglefullscreen' },
      ],
    },
  ];
  Menu.setApplicationMenu(Menu.buildFromTemplate(template));
}

async function captureFreshFrame(win: BrowserWindow): Promise<Electron.NativeImage> {
  return new Promise((resolve) => {
    let settled = false;
    const onPaint = (_event: Electron.Event, _dirty: Electron.Rectangle, image: Electron.NativeImage) => {
      if (settled) return;
      settled = true;
      clearTimeout(fallbackTimer);
      win.webContents.removeListener('paint', onPaint);
      resolve(image);
    };
    const fallbackTimer = setTimeout(async () => {
      if (settled) return;
      settled = true;
      win.webContents.removeListener('paint', onPaint);
      resolve(await win.webContents.capturePage());
    }, 1000);

    win.webContents.on('paint', onPaint);
    win.webContents.invalidate();
  });
}

async function runHeadlessVerification(win: BrowserWindow, outDir: string): Promise<void> {
  const resolvedOut = path.resolve(process.cwd(), outDir);
  fs.mkdirSync(resolvedOut, { recursive: true });

  // Wait for renderer to load all 50,000 rows and settle initial render
  await win.webContents.executeJavaScript(`
    new Promise((resolve, reject) => {
      const deadline = Date.now() + 15000;
      const poll = () => {
        if (window.__csvlensReady) {
          setTimeout(resolve, 150);
        } else if (Date.now() > deadline) {
          reject(new Error('Timed out waiting for csvlens renderer ready'));
        } else {
          setTimeout(poll, 30);
        }
      };
      poll();
    })
  `);

  // Verify initial 50,000-row virtualized load
  const initial = await win.webContents.executeJavaScript(
    'window.__csvlensDebug.getState()',
  );

  // Verify interactive search, categorical filter, and numeric sort
  const interactionReport = await win.webContents.executeJavaScript(`
    (async () => {
      const waitPaint = () => new Promise(r => setTimeout(r, 100));

      const searchEl = document.getElementById('search-input');
      searchEl.value = 'Osaka';
      searchEl.dispatchEvent(new Event('input', { bubbles: true }));
      await waitPaint();
      const afterSearch = window.__csvlensDebug.getState();

      const filterEl = document.getElementById('status-filter');
      filterEl.value = 'Paid';
      filterEl.dispatchEvent(new Event('change', { bubbles: true }));
      await waitPaint();
      const afterFilter = window.__csvlensDebug.getState();

      // Click amount_usd header to sort asc then desc
      const amountHeader = Array.from(document.querySelectorAll('.header-cell'))
        .find(el => el.dataset.colName === 'amount_usd');
      amountHeader.click();
      await waitPaint();
      const afterSortAsc = window.__csvlensDebug.getState();

      amountHeader.click();
      await waitPaint();
      const afterSortDesc = window.__csvlensDebug.getState();

      // Reset to clean full 50,000-row view for screenshots
      window.__csvlensDebug.resetFilters();
      await waitPaint();
      const afterReset = window.__csvlensDebug.getState();

      return { afterSearch, afterFilter, afterSortAsc, afterSortDesc, afterReset };
    })()
  `);

  // Drain a fresh paint frame after reset, then capture Light theme screenshot
  await new Promise((r) => setTimeout(r, 200));
  const lightImage = await captureFreshFrame(win);
  const lightPath = path.join(resolvedOut, 'light.png');
  fs.writeFileSync(lightPath, lightImage.toPNG());

  // Switch to Dark theme and capture fresh paint frame
  await win.webContents.executeJavaScript(`
    (async () => {
      document.getElementById('btn-theme').click();
      await new Promise(r => setTimeout(r, 200));
      return document.documentElement.dataset.theme;
    })()
  `);

  const darkImage = await captureFreshFrame(win);
  const darkPath = path.join(resolvedOut, 'dark.png');
  fs.writeFileSync(darkPath, darkImage.toPNG());

  const lightBmp = lightImage.toBitmap();
  const darkBmp = darkImage.toBitmap();
  const lightLuma = lightBmp.length >= 3 ? lightBmp[0] + lightBmp[1] + lightBmp[2] : 0;
  const darkLuma = darkBmp.length >= 3 ? darkBmp[0] + darkBmp[1] + darkBmp[2] : 999;

  const report = {
    ok:
      initial.totalRows === 50000 &&
      initial.renderedRows > 0 &&
      initial.renderedRows < 100 &&
      initial.detailFieldCount === 8 &&
      interactionReport.afterSearch.filteredRows > 0 &&
      interactionReport.afterSearch.filteredRows < 50000 &&
      interactionReport.afterFilter.filteredRows > 0 &&
      interactionReport.afterFilter.filteredRows < interactionReport.afterSearch.filteredRows &&
      interactionReport.afterSortAsc.sort?.direction === 'asc' &&
      interactionReport.afterSortDesc.sort?.direction === 'desc' &&
      interactionReport.afterReset.filteredRows === 50000 &&
      !lightImage.isEmpty() &&
      !darkImage.isEmpty() &&
      lightLuma > 550 &&
      darkLuma < 150,
    initial,
    interactionReport,
    screenshotSizes: {
      light: lightImage.getSize(),
      dark: darkImage.getSize(),
    },
    lumaCheck: { lightLuma, darkLuma },
    screenshots: [lightPath, darkPath],
  };

  console.log(JSON.stringify(report, null, 2));
  app.exit(report.ok ? 0 : 1);
}

function createMainWindow(headless: boolean, onHeadlessReady?: (win: BrowserWindow) => void): BrowserWindow {
  const win = new BrowserWindow({
    width: 1360,
    height: 860,
    minWidth: 960,
    minHeight: 600,
    show: !headless,
    paintWhenInitiallyHidden: headless,
    title: 'csvlens',
    backgroundColor: '#f8fafc',
    webPreferences: {
      preload: path.join(__dirname, 'preload.js'),
      contextIsolation: true,
      nodeIntegration: false,
      sandbox: false,
      offscreen: headless,
      backgroundThrottling: !headless,
    },
  });

  if (headless) {
    win.webContents.setFrameRate(60);
    win.webContents.once('did-finish-load', () => {
      onHeadlessReady?.(win);
    });
    win.webContents.on('did-fail-load', (_ev, code, desc) => {
      console.error('did-fail-load:', code, desc);
      app.exit(1);
    });
  }

  win.loadFile(path.join(__dirname, 'index.html'));
  win.on('closed', () => {
    if (mainWindow === win) {
      mainWindow = null;
    }
  });

  return win;
}

const captureDir = getCaptureDirFromArgv(process.argv);
if (captureDir && process.platform === 'darwin') {
  app.dock?.hide();
}

app.whenReady().then(async () => {
  registerIpcHandlers();
  if (!captureDir) {
    buildAppMenu();
  }

  mainWindow = createMainWindow(Boolean(captureDir), (win) => {
    if (!captureDir) return;
    runHeadlessVerification(win, captureDir).catch((err) => {
      console.error('Headless verification failed:', err);
      app.exit(1);
    });
  });

  app.on('activate', () => {
    if (!captureDir && BrowserWindow.getAllWindows().length === 0) {
      mainWindow = createMainWindow(false);
    }
  });
});

app.on('window-all-closed', () => {
  if (process.platform !== 'darwin' || captureDir) {
    app.quit();
  }
});
