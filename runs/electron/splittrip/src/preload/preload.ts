import { contextBridge, ipcRenderer } from 'electron';
import type { SplittripAPI, TripData } from '../shared/types';

const api: SplittripAPI = {
  loadTrip: () => ipcRenderer.invoke('trip:load') as Promise<TripData>,
  saveTrip: (data: TripData) =>
    ipcRenderer.invoke('trip:save', data) as Promise<{ ok: boolean; path: string }>,
  resetTrip: () => ipcRenderer.invoke('trip:reset') as Promise<TripData>,
  copyText: (text: string) =>
    ipcRenderer.invoke('clipboard:write', text) as Promise<boolean>,
  getDataPath: () => ipcRenderer.invoke('trip:dataPath') as Promise<string>,
};

contextBridge.exposeInMainWorld('splittripAPI', api);
