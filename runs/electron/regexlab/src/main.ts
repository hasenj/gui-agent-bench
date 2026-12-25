import { app, BrowserWindow, clipboard, ipcMain, nativeTheme } from 'electron';
import { mkdirSync, writeFileSync } from 'node:fs';
import { join, resolve } from 'node:path';

interface CaptureVerification {
  initialPreset: string;
  matchCountText: string;
  highlightMatchSpans: number;
  tableRows: number;
  replacePreviewSample: string;
  invalidRegexShowsBanner: boolean;
  lightCaptured: boolean;
  darkCaptured: boolean;
}

function getCaptureOutputDir(): string | null {
  const arg = process.argv.find((a) => a.startsWith('--capture-screenshots='));
  if (!arg) return null;
  const raw = arg.slice('--capture-screenshots='.length).trim();
  return raw ? resolve(process.cwd(), raw) : null;
}

function createWindow(headless: boolean): BrowserWindow {
  const isMac = process.platform === 'darwin';
  const win = new BrowserWindow({
    width: 1320,
    height: 840,
    minWidth: 920,
    minHeight: 620,
    show: false,
    title: 'regexlab',
    backgroundColor: nativeTheme.shouldUseDarkColors ? '#0f131a' : '#f6f7f9',
    titleBarStyle: isMac ? 'hiddenInset' : 'default',
    trafficLightPosition: isMac ? { x: 16, y: 15 } : undefined,
    webPreferences: {
      preload: join(__dirname, 'preload.js'),
      contextIsolation: true,
      nodeIntegration: false,
      sandbox: true,
      backgroundThrottling: false,
    },
  });

  if (!headless) {
    win.once('ready-to-show', () => {
      win.show();
    });
  }

  const indexPath = join(__dirname, '..', 'renderer', 'src', 'index.html');
  void win.loadFile(indexPath);

  return win;
}

async function waitForPaint(win: BrowserWindow): Promise<void> {
  await win.webContents.executeJavaScript(
    'new Promise((r) => requestAnimationFrame(() => requestAnimationFrame(() => setTimeout(r, 200))))'
  );
}

async function runHeadlessCapture(win: BrowserWindow, outDir: string): Promise<void> {
  mkdirSync(outDir, { recursive: true });

  await new Promise<void>((resolveLoad) => {
    win.webContents.once('did-finish-load', () => resolveLoad());
  });
  await waitForPaint(win);

  // Verify initial state, live match count, highlights, replace output, and error banner
  const check = (await win.webContents.executeJavaScript(`(() => {
    const activePreset = document.querySelector('.preset-pill.is-active')?.textContent?.trim() || '';
    const matchCountText = document.getElementById('status-matches')?.textContent?.trim() || '';
    const highlightMatchSpans = document.querySelectorAll('#highlighted-preview .hl-match').length;
    const tableRows = document.querySelectorAll('#matches-tbody tr').length;

    // Switch briefly to Replace tab to check live replaced output
    document.getElementById('tab-btn-replace')?.click();
    const replacePreviewSample = (document.getElementById('replace-output')?.textContent || '').split('\\n')[1] || '';

    // Test invalid regex banner without crashing
    const patternInput = document.getElementById('pattern-input');
    const savedPattern = patternInput.value;
    patternInput.value = '([invalid';
    patternInput.dispatchEvent(new Event('input', { bubbles: true }));
    const errorBanner = document.getElementById('error-banner');
    const invalidRegexShowsBanner = !!errorBanner && !errorBanner.hidden && (errorBanner.textContent || '').length > 0;

    // Restore valid pattern, Matches tab, and select Match #1 for clean screenshots
    patternInput.value = savedPattern;
    patternInput.dispatchEvent(new Event('input', { bubbles: true }));
    document.getElementById('tab-btn-matches')?.click();
    document.querySelector('#matches-tbody tr[data-match-index="0"]')?.click();

    return {
      initialPreset: activePreset,
      matchCountText,
      highlightMatchSpans,
      tableRows,
      replacePreviewSample,
      invalidRegexShowsBanner,
    };
  })()`)) as Omit<CaptureVerification, 'lightCaptured' | 'darkCaptured'>;

  // Capture Light theme
  nativeTheme.themeSource = 'light';
  await win.webContents.executeJavaScript(`window.__regexlabSetTheme && window.__regexlabSetTheme('light')`);
  await waitForPaint(win);
  const lightImage = await win.webContents.capturePage();
  const lightPath = join(outDir, 'light.png');
  writeFileSync(lightPath, lightImage.toPNG());

  // Capture Dark theme
  nativeTheme.themeSource = 'dark';
  await win.webContents.executeJavaScript(`window.__regexlabSetTheme && window.__regexlabSetTheme('dark')`);
  await waitForPaint(win);
  const darkImage = await win.webContents.capturePage();
  const darkPath = join(outDir, 'dark.png');
  writeFileSync(darkPath, darkImage.toPNG());

  const result: CaptureVerification = {
    ...check,
    lightCaptured: lightImage.getSize().width > 0 && lightImage.getSize().height > 0,
    darkCaptured: darkImage.getSize().width > 0 && darkImage.getSize().height > 0,
  };

  console.log('HEADLESS_VERIFY_JSON:' + JSON.stringify(result));

  const ok =
    result.initialPreset === 'HTTP Access Logs' &&
    result.highlightMatchSpans === 8 &&
    result.tableRows === 8 &&
    result.replacePreviewSample.includes('[200] GET /api/v2/projects?limit=25') &&
    result.invalidRegexShowsBanner &&
    result.lightCaptured &&
    result.darkCaptured;

  if (!ok) {
    process.exitCode = 1;
  }
}

ipcMain.handle('clipboard:write', (_event, text: string) => {
  clipboard.writeText(text);
  return true;
});

ipcMain.handle('theme:set', (_event, mode: 'light' | 'dark') => {
  nativeTheme.themeSource = mode;
  return mode;
});

ipcMain.handle('theme:get', () => {
  return nativeTheme.shouldUseDarkColors ? 'dark' : 'light';
});

const captureDir = getCaptureOutputDir();
if (captureDir && process.platform === 'darwin' && app.dock) {
  app.dock.hide();
}

app.whenReady().then(async () => {
  const win = createWindow(Boolean(captureDir));

  if (captureDir) {
    try {
      await runHeadlessCapture(win, captureDir);
    } catch (err) {
      console.error('Headless capture failed:', err);
      process.exitCode = 1;
    } finally {
      win.destroy();
      app.quit();
    }
    return;
  }

  app.on('activate', () => {
    if (BrowserWindow.getAllWindows().length === 0) {
      createWindow(false);
    }
  });
});

app.on('window-all-closed', () => {
  if (process.platform !== 'darwin' || captureDir) {
    app.quit();
  }
});
