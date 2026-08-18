# RiskMesh IM Desktop / Browser

Electron desktop and browser client for the one-to-one IM module.

## Run

```powershell
npm install
npm run dev
```

The same client also runs in a normal browser. IndexedDB, `fetch`, and
WebSocket are used as browser-native fallbacks when Electron's preload bridge
is absent:

```powershell
npm run web
# open http://127.0.0.1:5173
```

The v2 client starts on a real account login screen. Registering creates a
NORMAL user through user-service; after login the client loads
friends and conversations, restores cached IndexedDB history, and opens the
WebSocket for the selected conversation. The Friends dialog searches users,
adds a friend, and opens a direct conversation.

Backend endpoints are build-time configuration. Copy `.env.example` to `.env`
and set the values for the target environment before packaging or starting:

```powershell
Copy-Item .env.example .env
npm run configure
```

The UI never displays or edits endpoint configuration. The renderer uses
browser WebSocket and IndexedDB APIs only. Electron exposes no Node.js APIs to
the renderer; the preload bridge is limited to the HTTP request capability.

## Architecture

```text
Electron main process
  ├─ BrowserWindow
  └─ secure preload bridge (connection config)

Renderer
  ├─ IM UI: conversation list / messages / details
  ├─ HTTP: conversation and history APIs
  ├─ WebSocket: send, receive, read, retract
  └─ IndexedDB: conversations / messages / read cursors / settings
```

`src/app.js` is only the composition root. It creates the modules and wires
their callbacks. The business modules do not construct transport URLs or open
IndexedDB transactions directly. The existing prototype DOM and CSS remain
the presentation contract, so the same renderer works in Electron and in a
normal browser.

The local database is cache-aside. Conversation metadata and bounded message
bucket arrays are stored separately, with 32 messages per bucket. Versions 1
and 2 are lazily folded into the partitioned cache. Server history replaces the
current conversation cache when available; when the service is offline, cached
messages remain readable and the UI shows the connection state.
