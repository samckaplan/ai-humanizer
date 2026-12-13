'use strict';
const { app, BrowserWindow, Menu, dialog, shell } = require('electron');
const { spawn } = require('node:child_process');
const fs = require('node:fs');
const path = require('node:path');
const { allowedNavigation, allowedPermission } = require('./policy.cjs');

app.setName('Humanizer');
const hidden = process.env.HUMANIZER_HEADLESS === '1';
const profile = path.resolve(process.env.HUMANIZER_DESKTOP_DATA_DIR || path.join(app.getPath('appData'), 'Humanizer Desktop'));
app.setPath('userData', profile);
if (hidden) {
  app.setActivationPolicy('prohibited');
  app.commandLine.appendSwitch('disable-gpu');
}
let win, child, origin, stopping = false, stopped = false, ready = false;
const serviceDir = path.join(profile, 'service');
const delay = ms => new Promise(resolve => setTimeout(resolve, ms));

const ollamaHelp = 'https://docs.ollama.com/faq#how-do-i-disable-ollamas-cloud-features';

async function startBackend() {
  fs.mkdirSync(serviceDir, { recursive: true, mode: 0o700 });
  const backend = process.env.HUMANIZER_BACKEND_EXECUTABLE || path.join(process.resourcesPath, 'backend', 'humanizer-server');
  const args = ['--serve', '--no-browser', '--exit-on-stdin-close', '--data-dir', serviceDir, '--idle-exit', '0'];
  let failed;
  child = spawn(backend, args, { stdio: ['pipe', 'ignore', 'ignore'], env: { ...process.env, HUMANIZER_DESKTOP: '1' } });
  child.once('error', () => { failed = new Error('Bundled Humanizer service could not start. Reinstall the app.'); });
  child.once('exit', code => {
    if (!ready) { if (code !== 0) failed = new Error('Humanizer service stopped during startup.'); }
    else if (!stopping) app.quit();
  });
  for (let i = 0; i < 150; i++) {
    if (stopping) throw new Error('Startup cancelled.');
    if (failed) throw failed;
    try {
      const info = JSON.parse(fs.readFileSync(path.join(serviceDir, 'instance.json'), 'utf8'));
      if (Number.isInteger(info.port) && info.port > 0 && info.port < 65536) {
        const base = `http://127.0.0.1:${info.port}`;
        const response = await fetch(base + '/app/ping', { signal: AbortSignal.timeout(500) });
        if (response.ok) {
          const info = await response.json();
          if (info.pid === child.pid && info.ollama_only === true) { origin = base; return; }
        }
      }
    } catch { /* Wait for the owned service to bind loopback. */ }
    await delay(100);
  }
  throw new Error('Humanizer service did not become ready. Check service/logs in the app data folder.');
}

function createWindow() {
  win = new BrowserWindow({
    title: 'Humanizer', width: 1120, height: 780, minWidth: 800, minHeight: 600,
    show: false, backgroundColor: '#f5f3ed', autoHideMenuBar: true,
    webPreferences: { nodeIntegration: false, contextIsolation: true, sandbox: true, offscreen: hidden, backgroundThrottling: !hidden },
  });
  const session = win.webContents.session;
  session.setPermissionRequestHandler((contents, permission, callback, details) => callback(
    contents === win?.webContents && allowedPermission(permission, details.requestingUrl, origin, details.isMainFrame)));
  session.setPermissionCheckHandler((contents, permission, requestingOrigin, details) =>
    contents === win?.webContents && allowedPermission(permission, details.requestingUrl || requestingOrigin, origin, details.isMainFrame));
  win.webContents.setWindowOpenHandler(({ url }) => {
    if (url === ollamaHelp) shell.openExternal(ollamaHelp).catch(() => {});
    return { action: 'deny' };
  });
  win.webContents.on('will-navigate', (event, url) => { if (!allowedNavigation(url, origin)) event.preventDefault(); });
  win.webContents.on('will-attach-webview', event => event.preventDefault());
  win.once('ready-to-show', () => { if (!hidden) win.show(); });
  win.on('closed', () => { win = null; });
  win.webContents.on('render-process-gone', () => { if (!stopping) app.quit(); });
  return win.loadURL(origin + '/');
}

async function stopBackend() {
  child?.stdin?.end();
  if (origin) await fetch(origin + '/app/quit', { method: 'POST', headers: { 'X-Humanizer': '1' }, signal: AbortSignal.timeout(2000) }).catch(() => {});
  if (child && child.exitCode === null && !child.signalCode) {
    await Promise.race([new Promise(resolve => child.once('exit', resolve)), delay(10000)]);
    if (child.exitCode === null && !child.signalCode) child.kill('SIGTERM');
  }
}

if (!app.requestSingleInstanceLock()) app.quit();
else {
  const reveal = () => { if (win) { if (win.isMinimized()) win.restore(); if (!hidden) { win.show(); win.focus(); } } };
  app.on('open-url', (event, url) => {
    event.preventDefault();
    if (typeof url === 'string' && url.startsWith('humanizer://')) reveal();
  });
  app.on('second-instance', reveal);
  app.on('activate', reveal);
  app.on('window-all-closed', () => app.quit());
  app.on('before-quit', event => {
    if (stopped) return;
    event.preventDefault();
    if (stopping) return;
    stopping = true;
    stopBackend().finally(() => { stopped = true; app.quit(); });
  });
  for (const signal of ['SIGTERM', 'SIGINT']) process.on(signal, () => app.quit());
  app.whenReady().then(async () => {
    Menu.setApplicationMenu(Menu.buildFromTemplate([
      { label: 'Humanizer', submenu: [{ role: 'about' }, { type: 'separator' }, { role: 'hide' }, { role: 'hideOthers' }, { role: 'unhide' }, { type: 'separator' }, { role: 'quit' }] },
      { role: 'editMenu' }, { role: 'viewMenu' }, { role: 'windowMenu' },
    ]));
    await startBackend();
    await createWindow();
    ready = true;
  }).catch(error => {
    if (!stopping && !hidden) dialog.showErrorBox('Humanizer could not open', error.message);
    console.error(error.message);
    app.quit();
  });
}
