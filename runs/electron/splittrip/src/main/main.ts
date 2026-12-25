import { app, BrowserWindow, clipboard, ipcMain } from 'electron';
import fs from 'node:fs/promises';
import path from 'node:path';
import type { TripData } from '../shared/types';
import { TripStorage } from './storage';

const isHeadlessVerify = process.env.SPLITTRIP_HEADLESS_VERIFY === '1';

if (isHeadlessVerify && process.platform === 'darwin') {
  app.dock?.hide();
}

let mainWindow: BrowserWindow | null = null;
let storage: TripStorage;

function resolveDataPath(): string {
  if (process.env.SPLITTRIP_DATA_PATH) {
    return path.resolve(process.env.SPLITTRIP_DATA_PATH);
  }
  return path.join(app.getPath('userData'), 'splittrip-data.json');
}

function registerIpcHandlers(): void {
  ipcMain.handle('trip:load', async () => {
    return storage.load();
  });

  ipcMain.handle('trip:save', async (_event, data: TripData) => {
    await storage.save(data);
    return { ok: true, path: storage.getPath() };
  });

  ipcMain.handle('trip:reset', async () => {
    return storage.reset();
  });

  ipcMain.handle('clipboard:write', (_event, text: string) => {
    clipboard.writeText(text);
    return true;
  });

  ipcMain.handle('trip:dataPath', () => {
    return storage.getPath();
  });
}

function createWindow(show: boolean): BrowserWindow {
  const win = new BrowserWindow({
    width: 1260,
    height: 880,
    minWidth: 960,
    minHeight: 700,
    show,
    paintWhenInitiallyHidden: true,
    title: 'splittrip — Kyoto Weekend',
    backgroundColor: '#F7F4EE',
    webPreferences: {
      preload: path.join(__dirname, '../preload/preload.js'),
      contextIsolation: true,
      nodeIntegration: false,
      sandbox: true,
    },
  });

  void win.loadFile(path.join(__dirname, '../renderer/index.html'));
  return win;
}

function sleep(ms: number): Promise<void> {
  return new Promise((resolve) => setTimeout(resolve, ms));
}

async function runHeadlessVerification(): Promise<void> {
  const screenshotDir = process.env.SPLITTRIP_SCREENSHOT_DIR
    ? path.resolve(process.env.SPLITTRIP_SCREENSHOT_DIR)
    : null;

  const win = createWindow(false);

  try {
    await new Promise<void>((resolve, reject) => {
      win.webContents.once('did-finish-load', () => resolve());
      win.webContents.once('did-fail-load', (_e, code, desc) =>
        reject(new Error(`Failed to load renderer: ${code} ${desc}`))
      );
    });

    // Wait for renderer async loadTrip() and initial paint
    await win.webContents.executeJavaScript(`
      new Promise((resolve, reject) => {
        const start = Date.now();
        function check() {
          const rows = document.querySelectorAll('[data-testid="expense-row"]');
          if (rows.length >= 6) {
            requestAnimationFrame(() => requestAnimationFrame(() => resolve(true)));
          } else if (Date.now() - start > 5000) {
            reject(new Error('Timed out waiting for seeded expenses to render'));
          } else {
            setTimeout(check, 30);
          }
        }
        check();
      })
    `);
    await sleep(180);

    // Ensure light mode and capture light screenshot
    const lightMeta = (await win.webContents.executeJavaScript(`
      (() => {
        if (document.documentElement.dataset.theme !== 'light') {
          document.getElementById('theme-toggle')?.click();
        }
        return {
          theme: document.documentElement.dataset.theme,
          totalText: document.getElementById('kpi-total')?.textContent?.trim(),
          expenseCount: document.querySelectorAll('[data-testid="expense-row"]').length,
          participantCount: document.querySelectorAll('[data-testid="participant-chip"]').length,
          transferCount: document.querySelectorAll('[data-testid="transfer-row"]').length,
        };
      })()
    `)) as {
      theme: string;
      totalText: string;
      expenseCount: number;
      participantCount: number;
      transferCount: number;
    };

    await sleep(150);

    let lightPath: string | null = null;
    let darkPath: string | null = null;

    if (screenshotDir) {
      await fs.mkdir(screenshotDir, { recursive: true });
      const lightImg = await win.webContents.capturePage();
      const lightSize = lightImg.getSize();
      if (lightSize.width === 0 || lightSize.height === 0) {
        throw new Error('Captured light screenshot has zero dimensions');
      }
      lightPath = path.join(screenshotDir, 'light.png');
      await fs.writeFile(lightPath, lightImg.toPNG());
    }

    // Switch to dark mode via actual UI toggle button and capture dark screenshot
    await win.webContents.executeJavaScript(`
      new Promise((resolve) => {
        document.getElementById('theme-toggle')?.click();
        requestAnimationFrame(() => requestAnimationFrame(() => resolve(true)));
      })
    `);
    await sleep(200);

    const darkTheme = (await win.webContents.executeJavaScript(
      `document.documentElement.dataset.theme`
    )) as string;

    if (darkTheme !== 'dark') {
      throw new Error(`Expected dark theme after toggle, got ${darkTheme}`);
    }

    if (screenshotDir) {
      const darkImg = await win.webContents.capturePage();
      const darkSize = darkImg.getSize();
      if (darkSize.width === 0 || darkSize.height === 0) {
        throw new Error('Captured dark screenshot has zero dimensions');
      }
      darkPath = path.join(screenshotDir, 'dark.png');
      await fs.writeFile(darkPath, darkImg.toPNG());
    }

    // Live interaction check: Add an expense through the modal and verify math + persistence
    const afterAdd = (await win.webContents.executeJavaScript(`
      (async () => {
        document.getElementById('add-expense-btn')?.click();
        await new Promise((r) => requestAnimationFrame(r));

        const desc = document.getElementById('expense-desc');
        const amount = document.getElementById('expense-amount');
        const category = document.getElementById('expense-category');
        const payer = document.getElementById('expense-payer');
        desc.value = 'Kamo River Coffee';
        desc.dispatchEvent(new Event('input', { bubbles: true }));
        amount.value = '2400';
        amount.dispatchEvent(new Event('input', { bubbles: true }));
        category.value = 'Food';
        category.dispatchEvent(new Event('change', { bubbles: true }));
        payer.value = 'p_alex';
        payer.dispatchEvent(new Event('change', { bubbles: true }));

        document.getElementById('expense-form')?.requestSubmit();
        await new Promise((r) => setTimeout(r, 150));

        const transfers = Array.from(document.querySelectorAll('[data-testid="transfer-row"]'))
          .map((el) => el.textContent?.replace(/\\s+/g, ' ').trim());

        return {
          totalText: document.getElementById('kpi-total')?.textContent?.trim(),
          expenseCount: document.querySelectorAll('[data-testid="expense-row"]').length,
          transfers,
        };
      })()
    `)) as {
      totalText: string;
      expenseCount: number;
      transfers: string[];
    };

    // Verify JSON persisted to disk
    const persistedRaw = await fs.readFile(storage.getPath(), 'utf8');
    const persisted = JSON.parse(persistedRaw) as TripData;

    if (lightMeta.expenseCount !== 6 || lightMeta.participantCount !== 4) {
      throw new Error(`Unexpected seeded counts: ${JSON.stringify(lightMeta)}`);
    }
    if (afterAdd.expenseCount !== 7 || afterAdd.totalText !== '¥112,400') {
      throw new Error(`Add-expense verification failed: ${JSON.stringify(afterAdd)}`);
    }
    if (persisted.expenses.length !== 7) {
      throw new Error(`Persistence verification failed: ${persisted.expenses.length} expenses`);
    }

    const report = {
      ok: true,
      lightMeta,
      darkTheme,
      afterAdd,
      persistedExpenseCount: persisted.expenses.length,
      screenshots: [lightPath, darkPath].filter(Boolean),
    };
    process.stdout.write(JSON.stringify(report, null, 2) + '\n');
    win.destroy();
    app.exit(0);
  } catch (err) {
    console.error('Headless verification failed:', err);
    win.destroy();
    app.exit(1);
  }
}

void app.whenReady().then(() => {
  storage = new TripStorage(resolveDataPath());
  registerIpcHandlers();

  if (isHeadlessVerify) {
    void runHeadlessVerification();
    return;
  }

  mainWindow = createWindow(true);

  app.on('activate', () => {
    if (BrowserWindow.getAllWindows().length === 0) {
      mainWindow = createWindow(true);
    }
  });
});

app.on('window-all-closed', () => {
  if (process.platform !== 'darwin' || isHeadlessVerify) {
    app.quit();
  }
});
