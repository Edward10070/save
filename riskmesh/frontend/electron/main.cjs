const { app, BrowserWindow, ipcMain, shell } = require('electron')
const path = require('node:path')

let mainWindow

async function requestHTTP(_event, request = {}) {
  const target = new URL(String(request.url || ''))
  if (!['http:', 'https:'].includes(target.protocol) || target.username || target.password) {
    throw new Error('only http(s) URLs without credentials are allowed')
  }

  const response = await fetch(target, {
    method: request.method || 'GET',
    headers: request.headers || {},
    body: request.body || undefined
  })
  return {
    status: response.status,
    ok: response.ok,
    body: await response.text()
  }
}

function createWindow() {
  mainWindow = new BrowserWindow({
    width: 1440,
    height: 920,
    minWidth: 980,
    minHeight: 680,
    backgroundColor: '#f4f7fb',
    title: 'RiskMesh IM',
    webPreferences: {
      preload: path.join(__dirname, 'preload.cjs'),
      contextIsolation: true,
      nodeIntegration: false,
      sandbox: true
    }
  })

  mainWindow.loadFile(path.join(__dirname, '..', 'src', 'index.html'))
  mainWindow.webContents.setWindowOpenHandler(({ url }) => {
    void shell.openExternal(url)
    return { action: 'deny' }
  })
}

app.whenReady().then(() => {
  ipcMain.handle('riskmesh:platform', () => process.platform)
  ipcMain.handle('riskmesh:http-request', requestHTTP)

  createWindow()
  app.on('activate', () => {
    if (BrowserWindow.getAllWindows().length === 0) createWindow()
  })
})

app.on('window-all-closed', () => {
  if (process.platform !== 'darwin') app.quit()
})
