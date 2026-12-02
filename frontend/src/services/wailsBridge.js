/* Wails bridge with safe fallback for standalone Vite browser preview */
import {
  GetConfig as GoGetConfig,
  GetConfigPath as GoGetConfigPath,
  SaveConfig as GoSaveConfig,
  ResetConfig as GoResetConfig,
  SelectDownloadDirectory as GoSelectDownloadDirectory,
  GetToolStatus as GoGetToolStatus,
  RefreshToolStatus as GoRefreshToolStatus,
  AnalyzeURL as GoAnalyzeURL,
  StartDownload as GoStartDownload,
  GetQueue as GoGetQueue,
  CancelDownload as GoCancelDownload,
  PauseDownload as GoPauseDownload,
  ResumeDownload as GoResumeDownload,
  RetryDownload as GoRetryDownload,
  RemoveQueueItem as GoRemoveQueueItem,
  RetryAllFailed as GoRetryAllFailed,
  ClearCompleted as GoClearCompleted,
  GetHistory as GoGetHistory,
  RemoveHistoryItem as GoRemoveHistoryItem,
  ClearHistory as GoClearHistory,
  OpenFolder as GoOpenFolder,
  OpenFile as GoOpenFile,
  CheckToolUpdates as GoCheckToolUpdates,
  CheckClipboardURL as GoCheckClipboardURL,
  ConfirmCloseAndQuit as GoConfirmCloseAndQuit,
} from '../../wailsjs/go/main/App';
import {
  EventsOn,
  WindowMinimise,
  WindowToggleMaximise,
  WindowIsMaximised,
  Quit,
} from '../../wailsjs/runtime/runtime';

const hasWails = () => typeof window !== 'undefined' && Boolean(window.go?.main?.App);

const FALLBACK_CONFIG = {
  downloadDir: 'C:\\Users\\[you]\\Downloads',
  defaultMode: 'video',
  defaultQuality: 'Best available',
  defaultVideoFormat: 'MP4',
  defaultAudioFormat: 'MP3',
  maxConcurrentDownloads: 2,
  theme: 'light',
  ytDlpPath: '',
  ffmpegPath: '',
  checkClipboard: true,
};

const FALLBACK_TOOLS = {
  ytDlp: { name: 'yt-dlp', available: false, version: '', path: '' },
  ffmpeg: { name: 'FFmpeg', available: false, version: '', path: '' },
};

export async function getConfig() {
  if (hasWails()) return GoGetConfig();
  return { ...FALLBACK_CONFIG };
}

export async function getConfigPath() {
  if (hasWails()) return GoGetConfigPath();
  return '';
}

export async function saveConfig(cfg) {
  if (hasWails()) return GoSaveConfig(cfg);
  return { ...cfg };
}

export async function resetConfig() {
  if (hasWails()) return GoResetConfig();
  return { ...FALLBACK_CONFIG };
}

export async function selectDownloadDirectory() {
  if (hasWails()) return GoSelectDownloadDirectory();
  return '';
}

export async function getToolStatus() {
  if (hasWails()) return GoGetToolStatus();
  return { ...FALLBACK_TOOLS };
}

export async function refreshToolStatus() {
  if (hasWails()) return GoRefreshToolStatus();
  return { ...FALLBACK_TOOLS };
}

export async function analyzeURL(url) {
  if (hasWails()) return GoAnalyzeURL(url);
  throw new Error('Wails backend is not running');
}

export async function startDownload(req) {
  if (hasWails()) return GoStartDownload(req);
  throw new Error('Wails backend is not running');
}

export async function getQueue() {
  if (hasWails()) return GoGetQueue();
  return [];
}

export async function cancelDownload(id) {
  if (hasWails()) return GoCancelDownload(id);
}

export async function pauseDownload(id) {
  if (hasWails()) return GoPauseDownload(id);
}

export async function resumeDownload(id) {
  if (hasWails()) return GoResumeDownload(id);
}

export async function checkToolUpdates() {
  if (hasWails()) return GoCheckToolUpdates();
  return null;
}

export async function checkClipboardURL() {
  if (hasWails()) return GoCheckClipboardURL();
  return '';
}

export function onClipboardUrl(callback) {
  if (typeof window !== 'undefined' && window.runtime?.EventsOn) {
    return EventsOn('clipboard:url', callback);
  }
  return () => {};
}

export async function retryDownload(id) {
  if (hasWails()) return GoRetryDownload(id);
}

export async function removeQueueItem(id) {
  if (hasWails()) return GoRemoveQueueItem(id);
}

export async function retryAllFailed() {
  if (hasWails()) return GoRetryAllFailed();
}

export async function clearCompleted() {
  if (hasWails()) return GoClearCompleted();
}

export async function getHistory() {
  if (hasWails()) return GoGetHistory();
  return [];
}

export async function removeHistoryItem(id) {
  if (hasWails()) return GoRemoveHistoryItem(id);
}

export async function clearHistory() {
  if (hasWails()) return GoClearHistory();
}

export async function openFolder(path) {
  if (hasWails()) return GoOpenFolder(path);
}

export async function openFile(path) {
  if (hasWails()) return GoOpenFile(path);
}

export function onToolsUpdated(callback) {
  if (typeof window !== 'undefined' && window.runtime?.EventsOn) {
    return EventsOn('tools:updated', callback);
  }
  return () => {};
}

export function onQueueUpdated(callback) {
  if (typeof window !== 'undefined' && window.runtime?.EventsOn) {
    return EventsOn('queue:updated', callback);
  }
  return () => {};
}

export function onHistoryUpdated(callback) {
  if (typeof window !== 'undefined' && window.runtime?.EventsOn) {
    return EventsOn('history:updated', callback);
  }
  return () => {};
}

export function windowMinimise() {
  if (typeof window !== 'undefined' && window.runtime?.WindowMinimise) {
    WindowMinimise();
  }
}

export function windowToggleMaximise() {
  if (typeof window !== 'undefined' && window.runtime?.WindowToggleMaximise) {
    WindowToggleMaximise();
  }
}

export async function windowIsMaximised() {
  if (typeof window !== 'undefined' && window.runtime?.WindowIsMaximised) {
    return WindowIsMaximised();
  }
  return false;
}

export function windowClose() {
  if (typeof window !== 'undefined' && window.runtime?.Quit) {
    Quit();
  }
}

export async function confirmCloseAndQuit() {
  if (hasWails()) return GoConfirmCloseAndQuit();
}
