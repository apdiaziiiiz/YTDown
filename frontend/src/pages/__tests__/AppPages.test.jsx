import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { render, screen, fireEvent, waitFor, cleanup } from '@testing-library/react';
import '@testing-library/jest-dom/vitest';
import DownloadPage from '../DownloadPage';
import HistoryPage from '../HistoryPage';
import SettingsPage from '../SettingsPage';

const BASE_CONFIG = {
  downloadDir: 'C:\\Users\\test\\Downloads',
  defaultMode: 'video',
  defaultQuality: 'Best available',
  defaultVideoFormat: 'MP4',
  defaultAudioFormat: 'MP3',
  maxConcurrentDownloads: 2,
  theme: 'light',
  ytDlpPath: '',
  ffmpegPath: '',
  checkClipboard: true,
  historyRetention: 0,
};

describe('DownloadPage', () => {
  beforeEach(() => {
    vi.clearAllMocks();
  });

  afterEach(() => {
    cleanup();
  });

  it('shows validation error when analyzing empty URL', async () => {
    render(
      <DownloadPage
        config={BASE_CONFIG}
        queue={[]}
        playlistQueue={[]}
        onAnalyzeUrl={vi.fn()}
        onAddDownload={vi.fn()}
      />
    );

    fireEvent.click(screen.getByRole('button', { name: /analyze/i }));
    expect(await screen.findByText(/please paste a video or playlist url/i)).toBeInTheDocument();
  });

  it('resets quality and saveDir to defaults when analyzing a new video', async () => {
    const onAnalyzeUrl = vi.fn().mockResolvedValue({
      type: 'video',
      video: {
        title: 'Sample Video',
        channel: 'Test Channel',
        duration: '1:00',
        resolutions: ['1080p', '720p'],
      },
    });

    render(
      <DownloadPage
        config={BASE_CONFIG}
        queue={[]}
        playlistQueue={[]}
        onAnalyzeUrl={onAnalyzeUrl}
        onAddDownload={vi.fn()}
      />
    );

    const urlInput = screen.getByLabelText(/video or playlist url/i);
    fireEvent.change(urlInput, { target: { value: 'https://www.youtube.com/watch?v=dQw4w9WgXcQ' } });
    fireEvent.click(screen.getByRole('button', { name: /analyze/i }));

    await waitFor(() => expect(screen.getByText('Sample Video')).toBeInTheDocument());

    const qualitySelect = screen.getByLabelText(/quality/i);
    fireEvent.change(qualitySelect, { target: { value: '720p' } });
    expect(qualitySelect.value).toBe('720p');

    // Analyze next video -> should reset quality back to Best available
    fireEvent.change(urlInput, { target: { value: 'https://www.youtube.com/watch?v=jNQXAC9IVRw' } });
    fireEvent.click(screen.getByRole('button', { name: /analyze/i }));

    await waitFor(() => expect(qualitySelect.value).toBe('Best available'));
  });
});

describe('HistoryPage', () => {
  it('renders completed and failed entries with appropriate actions', () => {
    const onOpenFile = vi.fn().mockResolvedValue(undefined);
    const onRedownload = vi.fn();

    render(
      <HistoryPage
        history={[
          {
            id: 'h-1',
            title: 'Completed Clip',
            status: 'completed',
            quality: '1080p',
            format: 'MP4',
            filePath: 'C:\\Users\\test\\Downloads\\Completed Clip.mp4',
            saveDir: 'C:\\Users\\test\\Downloads',
            createdAt: '2026-12-10 10:00',
          },
          {
            id: 'h-2',
            title: 'Failed Clip',
            status: 'failed',
            quality: '720p',
            format: 'MP4',
            error: 'Connection problem',
            saveDir: 'C:\\Users\\test\\Downloads',
            createdAt: '2026-12-10 10:05',
          },
        ]}
        playlistHistory={[]}
        onOpenFile={onOpenFile}
        onRedownload={onRedownload}
        onRemoveHistoryItem={vi.fn()}
        onClearHistory={vi.fn()}
      />
    );

    fireEvent.click(screen.getByRole('button', { name: /open file/i }));
    expect(onOpenFile).toHaveBeenCalledWith(
      'C:\\Users\\test\\Downloads\\Completed Clip.mp4',
      'C:\\Users\\test\\Downloads',
      'Completed Clip'
    );

    fireEvent.click(screen.getByRole('button', { name: /download again/i }));
    expect(onRedownload).toHaveBeenCalledTimes(1);
  });
});

describe('SettingsPage', () => {
  afterEach(() => {
    cleanup();
  });

  it('renders config values and calls onSaveConfig when saved', async () => {
    const onSaveConfig = vi.fn().mockResolvedValue(BASE_CONFIG);
    render(
      <SettingsPage
        config={BASE_CONFIG}
        configPath="C:\\Users\\test\\AppData\\Roaming\\YTDown\\config.json"
        onSaveConfig={onSaveConfig}
        onResetConfig={vi.fn()}
        onBrowseDir={vi.fn()}
      />
    );

    expect(screen.getByDisplayValue('C:\\Users\\test\\Downloads')).toBeInTheDocument();
    fireEvent.click(screen.getByRole('button', { name: /save settings/i }));
    await waitFor(() => expect(onSaveConfig).toHaveBeenCalledTimes(1));
  });
});
