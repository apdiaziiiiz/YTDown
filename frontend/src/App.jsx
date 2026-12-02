import { useEffect, useState } from 'react';
import './App.css';
import Sidebar from './components/Sidebar';
import StatusBar from './components/StatusBar';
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
  openFolder,
  onToolsUpdated,
} from './services/wailsBridge';

const INITIAL_QUEUE = [
  {
    id: 'q-1',
    title: '[Video title 1]',
    url: 'https://example.com/watch?v=1',
    mode: 'video',
    quality: '1080p',
    format: 'MP4',
    saveDir: '',
    status: 'downloading',
    progress: 64,
    speed: '8.4 MB/s',
    eta: '00:42',
    statusText: '',
    error: '',
  },
  {
    id: 'q-2',
    title: '[Video title 2]',
    url: 'https://example.com/watch?v=2',
    mode: 'audio',
    quality: 'Audio',
    format: 'MP3',
    saveDir: '',
    status: 'processing',
    progress: 100,
    speed: '',
    eta: '',
    statusText: 'Processing... merging with FFmpeg',
    error: '',
  },
  {
    id: 'q-3',
    title: '[Video title 3]',
    url: 'https://example.com/watch?v=3',
    mode: 'video',
    quality: '720p',
    format: 'MP4',
    saveDir: '',
    status: 'failed',
    progress: 0,
    speed: '',
    eta: '',
    statusText: '',
    error: 'Connection problem. Check your internet.',
  },
];

const INITIAL_HISTORY = [
  {
    id: 'h-1',
    title: 'Sample Documentary — 4K HDR',
    url: 'https://example.com/watch?v=sample1',
    format: 'MP4',
    quality: '1080p',
    fileSize: '248 MB',
    saveDir: '',
    status: 'completed',
    createdAt: 'Today, 17:40',
  },
  {
    id: 'h-2',
    title: 'Lo-Fi Study Session Mix',
    url: 'https://example.com/watch?v=sample2',
    format: 'MP3',
    quality: 'Audio',
    fileSize: '42 MB',
    saveDir: '',
    status: 'completed',
    createdAt: 'Yesterday, 21:15',
  },
];

export default function App() {
  const [activePage, setActivePage] = useState('download');
  const [config, setConfig] = useState(null);
  const [configPath, setConfigPath] = useState('');
  const [tools, setTools] = useState({
    ytDlp: { name: 'yt-dlp', available: false, version: '', path: '' },
    ffmpeg: { name: 'FFmpeg', available: false, version: '', path: '' },
  });
  const [queue, setQueue] = useState(INITIAL_QUEUE);
  const [history, setHistory] = useState(INITIAL_HISTORY);

  useEffect(() => {
    let active = true;

    async function init() {
      const [cfg, cfgPath, toolStatus] = await Promise.all([
        getConfig(),
        getConfigPath(),
        getToolStatus(),
      ]);
      if (!active) return;
      setConfig(cfg);
      setConfigPath(cfgPath);
      setTools(toolStatus);
      setQueue((prev) =>
        prev.map((q) => (q.saveDir ? q : { ...q, saveDir: cfg.downloadDir }))
      );
      setHistory((prev) =>
        prev.map((h) => (h.saveDir ? h : { ...h, saveDir: cfg.downloadDir }))
      );
    }

    init();
    const unsub = onToolsUpdated((updated) => {
      if (active && updated) setTools(updated);
    });

    return () => {
      active = false;
      if (typeof unsub === 'function') unsub();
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

  const handleAddDownload = (payload) => {
    const newItem = {
      id: `q-${Date.now()}`,
      title: payload.title,
      url: payload.url,
      mode: payload.mode,
      quality: payload.quality,
      format: payload.format,
      saveDir: payload.saveDir || config?.downloadDir || '',
      status: 'waiting',
      progress: 0,
      speed: '',
      eta: '',
      statusText: '',
      error: '',
    };
    setQueue((prev) => [newItem, ...prev]);
  };

  const handleCancelQueueItem = (id) => {
    setQueue((prev) => prev.filter((item) => item.id !== id));
  };

  const handleRetryQueueItem = (id) => {
    setQueue((prev) =>
      prev.map((item) =>
        item.id === id
          ? {
              ...item,
              status: 'downloading',
              progress: 12,
              speed: '5.2 MB/s',
              eta: '01:05',
              error: '',
            }
          : item
      )
    );
  };

  const handleRemoveQueueItem = (id) => {
    setQueue((prev) => prev.filter((item) => item.id !== id));
  };

  const handleRetryAllFailed = () => {
    setQueue((prev) =>
      prev.map((item) =>
        item.status === 'failed'
          ? { ...item, status: 'waiting', error: '', progress: 0 }
          : item
      )
    );
  };

  const handleClearCompleted = () => {
    setQueue((prev) => prev.filter((item) => item.status !== 'completed'));
  };

  const handleRedownload = (histItem) => {
    handleAddDownload({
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
              onBrowseDir={selectDownloadDirectory}
              onAddDownload={handleAddDownload}
              onCancelQueueItem={handleCancelQueueItem}
              onRetryQueueItem={handleRetryQueueItem}
              onRemoveQueueItem={handleRemoveQueueItem}
              onOpenFolder={openFolder}
            />
          )}

          {activePage === 'queue' && (
            <QueuePage
              queue={queue}
              onCancel={handleCancelQueueItem}
              onRetry={handleRetryQueueItem}
              onRemove={handleRemoveQueueItem}
              onRetryAllFailed={handleRetryAllFailed}
              onClearCompleted={handleClearCompleted}
              onOpenFolder={openFolder}
            />
          )}

          {activePage === 'history' && (
            <HistoryPage
              history={history}
              onOpenFolder={openFolder}
              onRemoveHistoryItem={(id) =>
                setHistory((prev) => prev.filter((item) => item.id !== id))
              }
              onClearHistory={() => setHistory([])}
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
              onNavigateSettings={() => setActivePage('settings')}
            />
          )}
        </main>
      </div>

      <StatusBar tools={tools} queue={queue} />
    </div>
  );
}
