import { app, BrowserWindow, ipcMain, Menu, Tray, nativeImage } from 'electron';
import { autoUpdater } from 'electron-updater';
import Store from 'electron-store';
import * as path from 'path';
import * as isDev from 'electron-is-dev';
import { VPNService } from './services/vpn-service';
import { WindowManager } from './services/window-manager';
import { TrayManager } from './services/tray-manager';
import { Logger } from './utils/logger';

// Initialize services
const store = new Store();
const logger = new Logger();
const vpnService = new VPNService(store, logger);
const windowManager = new WindowManager(logger);
const trayManager = new TrayManager(logger);

// Application state
let mainWindow: BrowserWindow | null = null;

// App configuration
const APP_CONFIG = {
  width: 1200,
  height: 800,
  minWidth: 800,
  minHeight: 600,
  webPreferences: {
    nodeIntegration: false,
    contextIsolation: true,
    enableRemoteModule: false,
    preload: path.join(__dirname, 'preload.js'),
  },
};

// Handle app ready
app.whenReady().then(() => {
  logger.info('Application starting...');
  
  // Create main window
  mainWindow = windowManager.createMainWindow(APP_CONFIG);
  
  // Create system tray
  trayManager.createTray(mainWindow);
  
  // Setup IPC handlers
  setupIpcHandlers();
  
  // Setup menu
  setupMenu();
  
  // Setup auto updater
  if (!isDev) {
    autoUpdater.checkForUpdatesAndNotify();
  }
  
  // Handle VPN service events
  vpnService.on('status-changed', (status) => {
    mainWindow?.webContents.send('vpn-status-changed', status);
    trayManager.updateTrayIcon(status);
  });
  
  vpnService.on('stats-updated', (stats) => {
    mainWindow?.webContents.send('vpn-stats-updated', stats);
  });
  
  logger.info('Application started successfully');
});

// Handle all windows closed
app.on('window-all-closed', () => {
  if (process.platform !== 'darwin') {
    app.quit();
  }
});

// Handle app activate (macOS)
app.on('activate', () => {
  if (BrowserWindow.getAllWindows().length === 0) {
    mainWindow = windowManager.createMainWindow(APP_CONFIG);
  }
});

// Handle app before quit
app.on('before-quit', async () => {
  logger.info('Application shutting down...');
  
  // Disconnect VPN if connected
  if (await vpnService.isConnected()) {
    await vpnService.disconnect();
  }
  
  // Cleanup services
  trayManager.destroy();
  logger.info('Application shutdown complete');
});

// Setup IPC handlers
function setupIpcHandlers() {
  // VPN connection handlers
  ipcMain.handle('vpn:connect', async (_, config) => {
    try {
      return await vpnService.connect(config);
    } catch (error) {
      logger.error('VPN connection failed:', error);
      throw error;
    }
  });
  
  ipcMain.handle('vpn:disconnect', async () => {
    try {
      return await vpnService.disconnect();
    } catch (error) {
      logger.error('VPN disconnection failed:', error);
      throw error;
    }
  });
  
  ipcMain.handle('vpn:get-status', async () => {
    return await vpnService.getStatus();
  });
  
  ipcMain.handle('vpn:get-stats', async () => {
    return await vpnService.getStats();
  });
  
  ipcMain.handle('vpn:get-servers', async () => {
    return await vpnService.getServers();
  });
  
  // Configuration handlers
  ipcMain.handle('config:get', (_, key) => {
    return store.get(key);
  });
  
  ipcMain.handle('config:set', (_, key, value) => {
    store.set(key, value);
  });
  
  ipcMain.handle('config:delete', (_, key) => {
    store.delete(key);
  });
  
  // Application handlers
  ipcMain.handle('app:get-version', () => {
    return app.getVersion();
  });
  
  ipcMain.handle('app:quit', () => {
    app.quit();
  });
  
  ipcMain.handle('app:minimize-to-tray', () => {
    mainWindow?.hide();
  });
  
  // Window handlers
  ipcMain.handle('window:minimize', () => {
    mainWindow?.minimize();
  });
  
  ipcMain.handle('window:maximize', () => {
    if (mainWindow?.isMaximized()) {
      mainWindow.unmaximize();
    } else {
      mainWindow?.maximize();
    }
  });
  
  ipcMain.handle('window:close', () => {
    mainWindow?.close();
  });
}

// Setup application menu
function setupMenu() {
  const template: Electron.MenuItemConstructorOptions[] = [
    {
      label: 'VPN Client',
      submenu: [
        {
          label: 'About VPN Client',
          role: 'about',
        },
        { type: 'separator' },
        {
          label: 'Check for Updates...',
          click: () => {
            autoUpdater.checkForUpdatesAndNotify();
          },
        },
        { type: 'separator' },
        {
          label: 'Quit VPN Client',
          accelerator: process.platform === 'darwin' ? 'Cmd+Q' : 'Ctrl+Q',
          click: () => {
            app.quit();
          },
        },
      ],
    },
    {
      label: 'Edit',
      submenu: [
        { label: 'Undo', accelerator: 'CmdOrCtrl+Z', role: 'undo' },
        { label: 'Redo', accelerator: 'Shift+CmdOrCtrl+Z', role: 'redo' },
        { type: 'separator' },
        { label: 'Cut', accelerator: 'CmdOrCtrl+X', role: 'cut' },
        { label: 'Copy', accelerator: 'CmdOrCtrl+C', role: 'copy' },
        { label: 'Paste', accelerator: 'CmdOrCtrl+V', role: 'paste' },
        { label: 'Select All', accelerator: 'CmdOrCtrl+A', role: 'selectAll' },
      ],
    },
    {
      label: 'View',
      submenu: [
        { label: 'Reload', accelerator: 'CmdOrCtrl+R', role: 'reload' },
        { label: 'Force Reload', accelerator: 'CmdOrCtrl+Shift+R', role: 'forceReload' },
        { label: 'Toggle Developer Tools', accelerator: 'F12', role: 'toggleDevTools' },
        { type: 'separator' },
        { label: 'Actual Size', accelerator: 'CmdOrCtrl+0', role: 'resetZoom' },
        { label: 'Zoom In', accelerator: 'CmdOrCtrl+Plus', role: 'zoomIn' },
        { label: 'Zoom Out', accelerator: 'CmdOrCtrl+-', role: 'zoomOut' },
        { type: 'separator' },
        { label: 'Toggle Fullscreen', accelerator: 'F11', role: 'togglefullscreen' },
      ],
    },
    {
      label: 'Window',
      submenu: [
        { label: 'Minimize', accelerator: 'CmdOrCtrl+M', role: 'minimize' },
        { label: 'Close', accelerator: 'CmdOrCtrl+W', role: 'close' },
      ],
    },
  ];
  
  const menu = Menu.buildFromTemplate(template);
  Menu.setApplicationMenu(menu);
}

// Auto updater events
autoUpdater.on('checking-for-update', () => {
  logger.info('Checking for update...');
});

autoUpdater.on('update-available', (info) => {
  logger.info('Update available:', info);
  mainWindow?.webContents.send('update-available', info);
});

autoUpdater.on('update-not-available', (info) => {
  logger.info('Update not available:', info);
});

autoUpdater.on('error', (err) => {
  logger.error('Update error:', err);
});

autoUpdater.on('download-progress', (progressObj) => {
  mainWindow?.webContents.send('download-progress', progressObj);
});

autoUpdater.on('update-downloaded', (info) => {
  logger.info('Update downloaded:', info);
  mainWindow?.webContents.send('update-downloaded', info);
});

// Security: Prevent new window creation
app.on('web-contents-created', (event, contents) => {
  contents.on('new-window', (event, navigationUrl) => {
    event.preventDefault();
    logger.warn('Prevented new window creation:', navigationUrl);
  });
});

// Handle certificate errors (for development)
app.on('certificate-error', (event, webContents, url, error, certificate, callback) => {
  if (isDev) {
    // Ignore certificate errors in development
    event.preventDefault();
    callback(true);
  } else {
    // Use default behavior in production
    callback(false);
  }
});

export { mainWindow, vpnService, store, logger };
