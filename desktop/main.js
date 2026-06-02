// Electron main process for Katha.
//
// Strategy: spawn the native `katha-server` binary (which serves the React SPA and the /api routes
// on http://127.0.0.1:8765), wait for /actuator/health to report UP, then show a BrowserWindow
// pointing at that URL. The renderer talks to the backend over HTTP/SSE exactly as it does in a
// browser, so no frontend changes are needed. On quit, the backend child is terminated.

const { app, BrowserWindow, shell, dialog } = require("electron");
const { spawn } = require("node:child_process");
const http = require("node:http");
const path = require("node:path");
const fs = require("node:fs");

const HOST = "127.0.0.1";
const PORT = 8765;
const BASE_URL = process.env.KATHA_BACKEND_URL || `http://${HOST}:${PORT}`;
const HEALTH_URL = `${BASE_URL}/actuator/health`;
const HEALTH_TIMEOUT_MS = 30_000;
// In dev we may attach to a backend started by hand (mvnw spring-boot:run) instead of spawning one.
const SKIP_SPAWN = process.env.KATHA_SKIP_SPAWN === "1" || process.env.KATHA_SKIP_SPAWN === "true";

let backend = null; // ChildProcess
let mainWindow = null;
const windowStateFile = () => path.join(app.getPath("userData"), "window-state.json");

/** Absolute path to the bundled (packaged) or built (dev) native server binary. */
function resolveBackendPath() {
  if (app.isPackaged) {
    return path.join(process.resourcesPath, "katha-server");
  }
  return path.join(__dirname, "..", "katha-server", "target", "katha-server");
}

function startBackend() {
  if (SKIP_SPAWN) {
    console.log(`[katha] KATHA_SKIP_SPAWN set — attaching to existing backend at ${BASE_URL}`);
    return;
  }
  const bin = resolveBackendPath();
  if (!fs.existsSync(bin)) {
    throw new Error(
      `Backend binary not found at ${bin}. Build it first: ` +
        `cd katha-server && ./mvnw -Pnative native:compile`
    );
  }
  try {
    fs.chmodSync(bin, 0o755); // defensive: ensure it's executable after copy/unpack
  } catch (e) {
    console.warn(`[katha] chmod failed (continuing): ${e.message}`);
  }
  console.log(`[katha] spawning backend: ${bin}`);
  backend = spawn(bin, [], { stdio: ["ignore", "pipe", "pipe"] });
  backend.stdout.on("data", (d) => process.stdout.write(`[backend] ${d}`));
  backend.stderr.on("data", (d) => process.stderr.write(`[backend] ${d}`));
  backend.on("exit", (code, signal) => {
    console.log(`[katha] backend exited (code=${code}, signal=${signal})`);
    backend = null;
    // If the backend dies unexpectedly while the app is running, there's nothing to show — quit.
    if (!app.isQuitting) {
      app.quit();
    }
  });
}

function stopBackend() {
  if (!backend) return;
  const child = backend;
  backend = null;
  child.kill("SIGTERM");
  // Hard-kill if it doesn't exit promptly.
  setTimeout(() => {
    try {
      child.kill("SIGKILL");
    } catch (_) {
      /* already gone */
    }
  }, 3_000);
}

/** Resolve once the backend reports healthy, or reject after HEALTH_TIMEOUT_MS. */
function waitForHealth() {
  const deadline = Date.now() + HEALTH_TIMEOUT_MS;
  return new Promise((resolve, reject) => {
    const probe = () => {
      const req = http.get(HEALTH_URL, (res) => {
        let body = "";
        res.on("data", (c) => (body += c));
        res.on("end", () => {
          if (res.statusCode === 200 && body.includes('"status":"UP"')) {
            resolve();
          } else {
            retry();
          }
        });
      });
      req.on("error", retry);
      req.setTimeout(2_000, () => req.destroy());
    };
    const retry = () => {
      if (Date.now() > deadline) {
        reject(new Error(`backend did not become healthy within ${HEALTH_TIMEOUT_MS / 1000}s`));
      } else {
        setTimeout(probe, 300);
      }
    };
    probe();
  });
}

function loadWindowState() {
  try {
    const s = JSON.parse(fs.readFileSync(windowStateFile(), "utf8"));
    if (Number.isFinite(s.width) && Number.isFinite(s.height)) return s;
  } catch (_) {
    /* no saved state */
  }
  return { width: 1280, height: 920 };
}

function saveWindowState() {
  if (!mainWindow || mainWindow.isDestroyed()) return;
  const b = mainWindow.getBounds();
  try {
    fs.mkdirSync(path.dirname(windowStateFile()), { recursive: true });
    fs.writeFileSync(windowStateFile(), JSON.stringify(b));
  } catch (e) {
    console.warn(`[katha] could not save window state: ${e.message}`);
  }
}

/** Route external (non-localhost) links to the system browser; keep app navigation in-window. */
function isInternal(url) {
  try {
    const u = new URL(url);
    return u.hostname === HOST || u.hostname === "localhost";
  } catch (_) {
    return false;
  }
}

function createWindow() {
  const state = loadWindowState();
  mainWindow = new BrowserWindow({
    width: state.width,
    height: state.height,
    x: state.x,
    y: state.y,
    show: false,
    title: "Katha",
    backgroundColor: "#ffffff",
    webPreferences: {
      contextIsolation: true,
      nodeIntegration: false,
      sandbox: true,
    },
  });

  if (state.x === undefined || state.y === undefined) mainWindow.center();

  mainWindow.once("ready-to-show", () => mainWindow.show());
  ["resize", "move", "close"].forEach((ev) => mainWindow.on(ev, saveWindowState));
  mainWindow.on("closed", () => (mainWindow = null));

  // Open target=_blank / window.open external URLs in the default browser.
  mainWindow.webContents.setWindowOpenHandler(({ url }) => {
    if (!isInternal(url)) shell.openExternal(url);
    return { action: "deny" };
  });
  // Open in-page navigations to external sites in the default browser too.
  mainWindow.webContents.on("will-navigate", (event, url) => {
    if (!isInternal(url)) {
      event.preventDefault();
      shell.openExternal(url);
    }
  });

  mainWindow.loadURL(BASE_URL);
}

async function boot() {
  try {
    startBackend();
    await waitForHealth();
    createWindow();
  } catch (err) {
    dialog.showErrorBox("Katha failed to start", String(err && err.message ? err.message : err));
    app.exit(1);
  }
}

// Single-instance lock: a second launch focuses the existing window instead of starting a rival
// backend that would collide on port 8765.
if (!app.requestSingleInstanceLock()) {
  app.quit();
} else {
  app.on("second-instance", () => {
    if (mainWindow) {
      if (mainWindow.isMinimized()) mainWindow.restore();
      mainWindow.focus();
    }
  });

  app.whenReady().then(boot);

  app.on("activate", () => {
    if (BrowserWindow.getAllWindows().length === 0 && !app.isQuitting) createWindow();
  });

  app.on("window-all-closed", () => app.quit());

  app.on("before-quit", () => {
    app.isQuitting = true;
    stopBackend();
  });
}
