/* Wails bridge with safe fallback for standalone Vite browser preview */
import {
  GetConfig as GoGetConfig,
  GetConfigPath as GoGetConfigPath,
  SaveConfig as GoSaveConfig,
  ResetConfig as GoResetConfig,
  SelectDownloadDirectory as GoSelectDownloadDirectory,
  GetToolStatus as GoGetToolStatus,
  RefreshToolStatus as GoRefreshToolStatus,
  OpenFolder as GoOpenFolder,
} from '../../wailsjs/go/main/App';
import { EventsOn } from '../../wailsjs/runtime/runtime';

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
  ytDlp: { name: 'yt-dlp', available: true, version: '[version]', path: 'yt-dlp' },
  ffmpeg: { name: 'FFmpeg', available: true, version: '[version]', path: 'ffmpeg' },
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

export async function openFolder(path) {
  if (hasWails()) return GoOpenFolder(path);
}

export function onToolsUpdated(callback) {
  if (typeof window !== 'undefined' && window.runtime?.EventsOn) {
    return EventsOn('tools:updated', callback);
  }
  return () => {};
}
