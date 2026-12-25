import { contextBridge, ipcRenderer } from 'electron';
import type { CsvDataset, CsvExportRequest, CsvExportResult, CsvLensApi } from './types';

const api: CsvLensApi = {
  loadInitialFile: (): Promise<CsvDataset | null> => ipcRenderer.invoke('csv:load-initial'),
  openFileDialog: (): Promise<CsvDataset | null> => ipcRenderer.invoke('csv:open-dialog'),
  exportFilteredCsv: (req: CsvExportRequest): Promise<CsvExportResult> =>
    ipcRenderer.invoke('csv:export', req),
};

contextBridge.exposeInMainWorld('csvlens', api);
