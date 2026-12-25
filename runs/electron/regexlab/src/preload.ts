import { contextBridge, ipcRenderer } from 'electron';

contextBridge.exposeInMainWorld('regexlabAPI', {
  platform: process.platform,
  copyText: (text: string): Promise<boolean> =>
    ipcRenderer.invoke('clipboard:write', text),
  setTheme: (mode: 'light' | 'dark'): Promise<'light' | 'dark'> =>
    ipcRenderer.invoke('theme:set', mode),
  getTheme: (): Promise<'light' | 'dark'> =>
    ipcRenderer.invoke('theme:get'),
});
