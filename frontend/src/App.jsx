import { useEffect, useState } from 'react';
import './App.css';
import Sidebar from './components/Sidebar';
import StatusBar from './components/StatusBar';
import WindowControls from './components/WindowControls';
import DownloadPage from './pages/DownloadPage';
import QueuePage from './pages/QueuePage';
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
  analyzeURL,
  startDownload,
  getQueue,
  cancelDownload,
  pauseDownload,
  resumeDownload,
  retryDownload,
  removeQueueItem,
  retryAllFailed,
  clearCompleted,
  getHistory,
  removeHistoryItem,
  clearHistory,
  openFolder,
  openFile,
  checkToolUpdates,
  checkClipboardURL,
  onToolsUpdated,
  onQueueUpdated,
  onHistoryUpdated,
  onClipboardUrl,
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
  const [history, setHistory] = useState([]);
  const [clipboardUrl, setClipboardUrl] = useState('');

  useEffect(() => {
    let active = true;

    async function init() {
      const [cfg, cfgPath, toolStatus, initialQueue, initialHistory, initialClip] =
        await Promise.all([
          getConfig(),
          getConfigPath(),
          getToolStatus(),
          getQueue(),
          getHistory(),
          checkClipboardURL(),
        ]);
      if (!active) return;
      setConfig(cfg);
      setConfigPath(cfgPath);
      setTools(toolStatus);
      setQueue(initialQueue || []);
      setHistory(initialHistory || []);
      if (cfg?.checkClipboard && initialClip) {
        setClipboardUrl(initialClip);
      }
    }

    init();
    const unsubTools = onToolsUpdated((updated) => {
      if (active && updated) setTools(updated);
    });
    const unsubQueue = onQueueUpdated((updated) => {
      if (active && Array.isArray(updated)) setQueue(updated);
    });
    const unsubHistory = onHistoryUpdated((updated) => {
      if (active && Array.isArray(updated)) setHistory(updated);
    });
    const unsubClip = onClipboardUrl((detectedUrl) => {
      if (active && detectedUrl) setClipboardUrl(detectedUrl);
    });

    return () => {
      active = false;
      if (typeof unsubTools === 'function') unsubTools();
      if (typeof unsubQueue === 'function') unsubQueue();
      if (typeof unsubHistory === 'function') unsubHistory();
      if (typeof unsubClip === 'function') unsubClip();
    };
  }, []);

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

  const handleRedownload = async (histItem) => {
    await startDownload({
      title: histItem.title,
      url: histItem.url,
      mode: histItem.quality === 'Audio' ? 'audio' : 'video',
      quality: histItem.quality,
      format: histItem.format,
      saveDir: histItem.saveDir,
    });
    setActivePage('queue');
  };

  return (
    <div className="app-shell">
      <header className="app-header">
        <div className="app-title">Video Downloader</div>
        <WindowControls />
      </header>

      <div className="app-body">
        <Sidebar
          activePage={activePage}
          onNavigate={setActivePage}
          queueCount={queue.length}
        />

        <main className="main-content">
          {activePage === 'download' && (
            <DownloadPage
              config={config}
              queue={queue}
              clipboardUrl={clipboardUrl}
              onDismissClipboard={() => setClipboardUrl('')}
              onBrowseDir={selectDownloadDirectory}
              onAnalyzeUrl={analyzeURL}
              onAddDownload={handleAddDownload}
              onPauseQueueItem={pauseDownload}
              onResumeQueueItem={resumeDownload}
              onCancelQueueItem={cancelDownload}
              onRetryQueueItem={retryDownload}
              onRemoveQueueItem={removeQueueItem}
              onOpenFolder={openFolder}
            />
          )}

          {activePage === 'queue' && (
            <QueuePage
              queue={queue}
              onPause={pauseDownload}
              onResume={resumeDownload}
              onCancel={cancelDownload}
              onRetry={retryDownload}
              onRemove={removeQueueItem}
              onRetryAllFailed={retryAllFailed}
              onClearCompleted={clearCompleted}
              onOpenFolder={openFolder}
            />
          )}

          {activePage === 'history' && (
            <HistoryPage
              history={history}
              onOpenFile={openFile}
              onOpenFolder={openFolder}
              onRemoveHistoryItem={removeHistoryItem}
              onClearHistory={clearHistory}
              onRedownload={handleRedownload}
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

      <StatusBar tools={tools} queue={queue} />
    </div>
  );
}
