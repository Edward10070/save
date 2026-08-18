const { contextBridge, ipcRenderer } = require('electron')

contextBridge.exposeInMainWorld('riskmeshDesktop', {
  platform: () => ipcRenderer.invoke('riskmesh:platform'),
  request: (request) => ipcRenderer.invoke('riskmesh:http-request', request)
})
