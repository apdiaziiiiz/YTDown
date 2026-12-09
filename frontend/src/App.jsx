import { useCallback, useEffect, useRef, useState } from 'react';
import './App.css';
import Sidebar from './components/Sidebar';
import StatusBar from './components/StatusBar';
import WindowControls from './components/WindowControls';
import DownloadPage from './pages/DownloadPage';
import HistoryPage from './pages/HistoryPage';
import SettingsPage from './pages/SettingsPage';
import ToolsPage from './pages/ToolsPage';
import {
  getConfig,
  getConfigPath,
  saveConfig,
  resetConfig,
  selectDownloadDirectory,
  getToolStatus,
  refreshToolStatus,
  analyzeLink,
  startDownload,
  startPlaylistDownload,
  getQueue,
  getPlaylistQueue,
  movePlaylistQueueItem,
  pausePlaylist,
  resumePlaylist,
  cancelPlaylist,
  pausePlaylistItem,
  resumePlaylistItem,
  cancelPlaylistItem,
  retryPlaylistItem,
  retryPlaylistFailed,
  cancelDownload,
  pauseDownload,
  resumeDownload,
  retryDownload,
  removeQueueItem,
  getHistory,
  getPlaylistHistory,
  removeHistoryItem,
  clearHistory,
  removePlaylistHistoryItem,
  clearPlaylistHistory,
  retryPlaylistHistoryFailed,
  openFolder,
  openFile,
  checkToolUpdates,
  checkClipboardURL,
  onToolsUpdated,
  onQueueUpdated,
  onHistoryUpdated,
  onPlaylistQueueUpdated,
  onPlaylistHistoryUpdated,
  onClipboardUrl,
  windowClose,
  confirmCloseAndQuit,
} from './services/wailsBridge';

export default function App() {
  const [activePage, setActivePage] = useState('download');
  const [config, setConfig] = useState(null);
  const [configPath, setConfigPath] = useState('');
  const [tools, setTools] = useState({
    ytDlp: { name: 'yt-dlp', available: false, version: '', path: '' },
    ffmpeg: { name: 'FFmpeg', available: false, version: '', path: '' },
  });
  const [queue, setQueue] = useState([]);
  const [playlistQueue, setPlaylistQueue] = useState([]);
  const [history, setHistory] = useState([]);
  const [playlistHistory, setPlaylistHistory] = useState([]);
  const [clipboardUrl, setClipboardUrl] = useState('');
  const [notifications, setNotifications] = useState([]);
  const [showCloseModal, setShowCloseModal] = useState(false);
  const [closingApp, setClosingApp] = useState(false);
  const prevStatusesRef = useRef({});
  const notifTimersRef = useRef(new Set());

  const pushNotification = useCallback((type, title, message) => {
    const id = `n-${Date.now()}-${Math.random().toString(36).slice(2, 6)}`;
    setNotifications((prev) => [...prev.slice(-2), { id, type, title, message }]);
    const timer = setTimeout(() => {
      notifTimersRef.current.delete(timer);
      setNotifications((prev) => prev.filter((n) => n.id !== id));
    }, 5000);
    notifTimersRef.current.add(timer);
  }, []);

  useEffect(() => {
    let active = true;
    let toolsEventSeen = false;
    let queueEventSeen = false;
    let historyEventSeen = false;
    let plQueueEventSeen = false;
    let plHistoryEventSeen = false;

    const unsubTools = onToolsUpdated((updated) => {
      if (active && updated) {
        toolsEventSeen = true;
        setTools(updated);
      }
    });
    const unsubQueue = onQueueUpdated((updated) => {
      if (active && Array.isArray(updated)) {
        queueEventSeen = true;
        const nextStatuses = {};
        updated.forEach((item) => {
          const prevStatus = prevStatusesRef.current[item.id];
          if (prevStatus && prevStatus !== item.status) {
            if (item.status === 'completed') {
              pushNotification('success', 'Download completed', item.title);
            } else if (item.status === 'failed') {
              pushNotification('error', 'Download failed', `${item.title}: ${item.error || 'Error'}`);
            }
          }
          nextStatuses[item.id] = item.status;
        });
        prevStatusesRef.current = nextStatuses;
        setQueue(updated);
      }
    });
    const unsubHistory = onHistoryUpdated((updated) => {
      if (active && Array.isArray(updated)) {
        historyEventSeen = true;
        setHistory(updated);
      }
    });
    const unsubPlQueue = onPlaylistQueueUpdated((updated) => {
      if (active && Array.isArray(updated)) {
        plQueueEventSeen = true;
        setPlaylistQueue(updated);
      }
    });
    const unsubPlHistory = onPlaylistHistoryUpdated((updated) => {
      if (active && Array.isArray(updated)) {
        plHistoryEventSeen = true;
        setPlaylistHistory(updated);
      }
    });
    const unsubClip = onClipboardUrl((detectedUrl) => {
      if (active && detectedUrl) setClipboardUrl(detectedUrl);
    });

    async function init() {
      try {
        const [cfg, cfgPath, toolStatus, initialQueue, initialPlQueue, initialHistory, initialPlHistory, initialClip] =
          await Promise.all([
            getConfig(),
            getConfigPath(),
            getToolStatus(),
            getQueue(),
            getPlaylistQueue(),
            getHistory(),
            getPlaylistHistory(),
            checkClipboardURL(),
          ]);
        if (!active) return;
        setConfig(cfg);
        setConfigPath(cfgPath);
        if (!toolsEventSeen && toolStatus) setTools(toolStatus);
        if (!queueEventSeen) {
          const qList = initialQueue || [];
          const seeded = {};
          qList.forEach((item) => {
            seeded[item.id] = item.status;
          });
          prevStatusesRef.current = seeded;
          setQueue(qList);
        }
        if (!plQueueEventSeen) setPlaylistQueue(initialPlQueue || []);
        if (!historyEventSeen) setHistory(initialHistory || []);
        if (!plHistoryEventSeen) setPlaylistHistory(initialPlHistory || []);
        if (cfg?.checkClipboard && initialClip) {
          setClipboardUrl(initialClip);
        }
      } catch (err) {
        if (active) {
          pushNotification('error', 'Initialization error', err?.message || 'Failed to load initial state');
        }
      }
    }

    init();

    return () => {
      active = false;
      notifTimersRef.current.forEach((t) => clearTimeout(t));
      notifTimersRef.current.clear();
      if (typeof unsubTools === 'function') unsubTools();
      if (typeof unsubQueue === 'function') unsubQueue();
      if (typeof unsubHistory === 'function') unsubHistory();
      if (typeof unsubPlQueue === 'function') unsubPlQueue();
      if (typeof unsubPlHistory === 'function') unsubPlHistory();
      if (typeof unsubClip === 'function') unsubClip();
    };
  }, [pushNotification]);

  useEffect(() => {
    const theme = config?.theme || 'light';
    document.documentElement.setAttribute('data-theme', theme);
  }, [config?.theme]);

  const handleSaveConfig = async (nextCfg) => {
    const saved = await saveConfig(nextCfg);
    setConfig(saved);
    const refreshedTools = await getToolStatus();
    setTools(refreshedTools);
    return saved;
  };

  const handleResetConfig = async () => {
    const saved = await resetConfig();
    setConfig(saved);
    const refreshedTools = await getToolStatus();
    setTools(refreshedTools);
    return saved;
  };

  const handleRefreshTools = async () => {
    const updated = await refreshToolStatus();
    setTools(updated);
    return updated;
  };

  const handleAddDownload = async (payload) => {
    await startDownload(payload);
  };

  const handleAddPlaylistDownload = async (payload) => {
    await startPlaylistDownload(payload);
  };

  const handleRetryPlaylistHistoryFailed = async (histId) => {
    try {
      await retryPlaylistHistoryFailed(histId);
      setActivePage('download');
    } catch (err) {
      pushNotification('error', 'Retry failed', err?.message || 'Could not retry failed playlist items');
    }
  };

  const handleRedownload = async (histItem) => {
    try {
      await startDownload({
        title: histItem.title,
        url: histItem.url,
        mode: histItem.mode || (histItem.quality === 'Audio' ? 'audio' : 'video'),
        quality: histItem.quality,
        format: histItem.format,
        saveDir: histItem.saveDir,
      });
      setActivePage('download');
    } catch (err) {
      pushNotification('error', 'Re-download failed', err?.message || 'Could not start download');
    }
  };

  const activeDownloadCount =
    queue.filter((q) => q.status === 'downloading' || q.status === 'processing').length +
    playlistQueue.filter((pl) => pl.status === 'downloading').length;

  const handleCloseRequest = () => {
    if (activeDownloadCount > 0) {
      setShowCloseModal(true);
    } else {
      windowClose();
    }
  };

  const handleConfirmClose = async () => {
    setClosingApp(true);
    try {
      await confirmCloseAndQuit();
    } catch (err) {
      setClosingApp(false);
      pushNotification('error', 'Close failed', err?.message || 'Could not close application');
    }
  };

  const handleOpenFolder = useCallback(async (path) => {
    try {
      await openFolder(path);
    } catch (err) {
      pushNotification('error', 'Folder Not Found', err?.message || 'The download folder may have been deleted or moved.');
    }
  }, [pushNotification]);

  return (
    <div className="app-shell">
      <header className="app-header">
        <div className="app-title">Video Downloader</div>
        <WindowControls onClose={handleCloseRequest} />
      </header>

      <div className="app-body">
        <Sidebar
          activePage={activePage}
          onNavigate={setActivePage}
        />

        <main className="main-content">
          <div style={{ display: activePage === 'download' ? 'block' : 'none' }}>
            <DownloadPage
              config={config}
              queue={queue}
              playlistQueue={playlistQueue}
              clipboardUrl={clipboardUrl}
              onDismissClipboard={() => setClipboardUrl('')}
              onBrowseDir={selectDownloadDirectory}
              onAnalyzeUrl={analyzeLink}
              onAddDownload={handleAddDownload}
              onAddPlaylistDownload={handleAddPlaylistDownload}
              onPauseQueueItem={pauseDownload}
              onResumeQueueItem={resumeDownload}
              onCancelQueueItem={cancelDownload}
              onRetryQueueItem={retryDownload}
              onRemoveQueueItem={removeQueueItem}
              onMovePlaylistQueueItem={movePlaylistQueueItem}
              onPausePlaylist={pausePlaylist}
              onResumePlaylist={resumePlaylist}
              onCancelPlaylist={cancelPlaylist}
              onRetryPlaylistFailed={retryPlaylistFailed}
              onPausePlaylistItem={pausePlaylistItem}
              onResumePlaylistItem={resumePlaylistItem}
              onCancelPlaylistItem={cancelPlaylistItem}
              onRetryPlaylistItem={retryPlaylistItem}
              onOpenFolder={handleOpenFolder}
            />
          </div>

          {activePage === 'history' && (
            <HistoryPage
              history={history}
              playlistHistory={playlistHistory}
              onOpenFile={openFile}
              onOpenFolder={handleOpenFolder}
              onRemoveHistoryItem={removeHistoryItem}
              onClearHistory={clearHistory}
              onRedownload={handleRedownload}
              onRemovePlaylistHistoryItem={removePlaylistHistoryItem}
              onClearPlaylistHistory={clearPlaylistHistory}
              onRetryPlaylistHistoryFailed={handleRetryPlaylistHistoryFailed}
              pushNotification={pushNotification}
            />
          )}

          {activePage === 'settings' && (
            <SettingsPage
              config={config}
              configPath={configPath}
              onSaveConfig={handleSaveConfig}
              onResetConfig={handleResetConfig}
              onBrowseDir={selectDownloadDirectory}
            />
          )}

          {activePage === 'tools' && (
            <ToolsPage
              tools={tools}
              onRefreshTools={handleRefreshTools}
              onCheckUpdates={checkToolUpdates}
              onNavigateSettings={() => setActivePage('settings')}
            />
          )}
        </main>
      </div>

      {notifications.length > 0 && (
        <div className="notifications-stack" aria-live="polite">
          {notifications.map((n) => (
            <div
              key={n.id}
              className={`notification-card${n.type === 'error' ? ' error' : ''}`}
            >
              <div>
                <div style={{ fontWeight: 600 }}>{n.title}</div>
                <div style={{ color: 'var(--text-secondary)', fontSize: 12 }}>{n.message}</div>
              </div>
              <button
                type="button"
                className="notification-close"
                aria-label="Dismiss notification"
                onClick={() =>
                  setNotifications((prev) => prev.filter((item) => item.id !== n.id))
                }
              >
                ×
              </button>
            </div>
          ))}
        </div>
      )}

      {showCloseModal && (
        <div className="modal-backdrop" role="dialog" aria-modal="true" aria-labelledby="close-modal-title">
          <div className="modal-card">
            <h2 id="close-modal-title" className="modal-title">
              Active Downloads in Progress
            </h2>
            <p className="modal-body">
              You have {activeDownloadCount} active download{activeDownloadCount > 1 ? 's' : ''} running.
              Closing now will stop the download{activeDownloadCount > 1 ? 's' : ''}, delete temporary
              files from your download folder, and save {activeDownloadCount > 1 ? 'them' : 'it'} as failed
              in History.
            </p>
            <div className="modal-actions">
              <button
                type="button"
                className="btn btn-secondary"
                disabled={closingApp}
                onClick={() => setShowCloseModal(false)}
              >
                Keep Downloading
              </button>
              <button
                type="button"
                className="btn btn-danger"
                disabled={closingApp}
                onClick={handleConfirmClose}
              >
                {closingApp ? 'Stopping...' : 'Stop & Close App'}
              </button>
            </div>
          </div>
        </div>
      )}

      <StatusBar tools={tools} queue={queue} playlistQueue={playlistQueue} />
    </div>
  );
}
