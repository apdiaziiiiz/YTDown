import { useEffect, useState } from 'react';
import QueueCard from '../components/QueueCard';

const DEFAULT_QUALITIES = ['Best available', '1080p', '720p', '480p', '360p'];
const VIDEO_FORMATS = ['MP4', 'MKV', 'WEBM'];
const AUDIO_FORMATS = ['MP3', 'M4A', 'WAV', 'FLAC'];

export default function DownloadPage({
  config,
  queue,
  clipboardUrl,
  onDismissClipboard,
  onBrowseDir,
  onAnalyzeUrl,
  onAddDownload,
  onPauseQueueItem,
  onResumeQueueItem,
  onCancelQueueItem,
  onRetryQueueItem,
  onRemoveQueueItem,
  onOpenFolder,
}) {
  const [url, setUrl] = useState('');
  const [analyzing, setAnalyzing] = useState(false);
  const [errorMsg, setErrorMsg] = useState('');
  const [videoInfo, setVideoInfo] = useState({
    title: 'Paste a video URL above and click Analyze',
    channel: 'Ready to inspect streams',
    duration: '--:--',
    resolutions: ['1080p', '720p', '480p', '360p'],
    hasAudioStreams: true,
    thumbnail: '',
    analyzed: false,
  });

  const [mode, setMode] = useState(config?.defaultMode || 'video');
  const [quality, setQuality] = useState(config?.defaultQuality || 'Best available');
  const [format, setFormat] = useState(config?.defaultVideoFormat || 'MP4');
  const [saveDir, setSaveDir] = useState(config?.downloadDir || '');

  useEffect(() => {
    if (config) {
      setMode(config.defaultMode || 'video');
      setQuality(config.defaultQuality || 'Best available');
      setFormat(
        (config.defaultMode || 'video') === 'audio'
          ? config.defaultAudioFormat || 'MP3'
          : config.defaultVideoFormat || 'MP4'
      );
      setSaveDir(config.downloadDir || '');
    }
  }, [config]);

  const handleModeChange = (nextMode) => {
    setMode(nextMode);
    if (nextMode === 'audio') {
      setFormat(config?.defaultAudioFormat || 'MP3');
    } else {
      setFormat(config?.defaultVideoFormat || 'MP4');
    }
  };

  const handleAnalyzeUrl = async (targetUrl) => {
    const trimmed = (targetUrl || '').trim();
    if (!trimmed) {
      setErrorMsg('Please paste a video URL first.');
      return;
    }
    setErrorMsg('');
    setAnalyzing(true);
    try {
      const info = await onAnalyzeUrl(trimmed);
      setVideoInfo({
        ...info,
        resolutions: info.resolutions?.length ? info.resolutions : ['Best available'],
        analyzed: true,
      });
    } catch (err) {
      setErrorMsg(String(err));
    } finally {
      setAnalyzing(false);
    }
  };

  const handleAnalyze = async (e) => {
    e.preventDefault();
    await handleAnalyzeUrl(url);
  };

  const handleUseClipboard = async () => {
    if (!clipboardUrl) return;
    setUrl(clipboardUrl);
    onDismissClipboard?.();
    await handleAnalyzeUrl(clipboardUrl);
  };

  const handleDownload = async () => {
    if (!url.trim()) {
      setErrorMsg('Please paste a video URL before starting a download.');
      return;
    }
    setErrorMsg('');
    try {
      await onAddDownload({
        title: videoInfo.analyzed ? videoInfo.title : url.trim(),
        url: url.trim(),
        mode,
        quality: mode === 'audio' ? 'Audio' : quality,
        format,
        saveDir,
      });
    } catch (err) {
      setErrorMsg(String(err));
    }
  };

  const handlePickFolder = async () => {
    const picked = await onBrowseDir();
    if (picked) setSaveDir(picked);
  };

  const formatOptions = mode === 'audio' ? AUDIO_FORMATS : VIDEO_FORMATS;
  const qualityOptions = videoInfo.analyzed
    ? ['Best available', ...videoInfo.resolutions.filter((r) => r !== 'Best available')]
    : DEFAULT_QUALITIES;

  return (
    <div className="page-container">
      {/* URL Input Row */}
      <form className="url-row" onSubmit={handleAnalyze}>
        <input
          type="text"
          className="text-input url-input"
          value={url}
          onChange={(e) => setUrl(e.target.value)}
          placeholder="https://www.youtube.com/watch?v=..."
          aria-label="Video URL"
        />
        <button type="submit" className="btn btn-primary analyze-btn" disabled={analyzing}>
          {analyzing && <span className="spinner" />}
          {analyzing ? 'Analyzing...' : 'Analyze'}
        </button>
      </form>

      {clipboardUrl && clipboardUrl !== url.trim() && (
        <div
          className="card"
          style={{
            display: 'flex',
            alignItems: 'center',
            justifyContent: 'space-between',
            gap: 12,
            padding: '10px 14px',
          }}
        >
          <div style={{ minWidth: 0, overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
            <span style={{ fontWeight: 600, marginRight: 8 }}>Clipboard URL detected:</span>
            <span style={{ color: 'var(--text-secondary)' }}>{clipboardUrl}</span>
          </div>
          <div style={{ display: 'flex', gap: 8, flexShrink: 0 }}>
            <button type="button" className="btn btn-primary btn-sm" onClick={handleUseClipboard}>
              Paste &amp; Analyze
            </button>
            <button type="button" className="btn btn-secondary btn-sm" onClick={onDismissClipboard}>
              Dismiss
            </button>
          </div>
        </div>
      )}

      {errorMsg && <div className="toast error">{errorMsg}</div>}

      {/* Video Info Card */}
      <div className="card video-info-card">
        <div className="video-thumb" aria-label="Video thumbnail preview">
          {videoInfo.thumbnail ? (
            <img src={videoInfo.thumbnail} alt={videoInfo.title} />
          ) : (
            <svg width="36" height="36" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.75">
              <circle cx="12" cy="12" r="10" />
              <polygon points="10 8 16 12 10 16 10 8" fill="currentColor" stroke="none" />
            </svg>
          )}
        </div>
        <div className="video-meta">
          <h2 className="video-title">{videoInfo.title}</h2>
          <p className="video-subtitle">
            {videoInfo.channel} · {videoInfo.duration}
          </p>
          <p className="video-formats">
            Detected: {videoInfo.resolutions.join(', ')}
            {videoInfo.hasAudioStreams ? ' · audio streams available' : ''}
          </p>
        </div>
      </div>

      {/* Download Options Card */}
      <div className="card">
        <div className="options-row">
          <div className="option-group">
            <span className="option-label">Mode</span>
            <div className="segmented" role="group" aria-label="Download mode">
              <button
                type="button"
                className={`segmented-btn${mode === 'video' ? ' active' : ''}`}
                onClick={() => handleModeChange('video')}
              >
                Video
              </button>
              <button
                type="button"
                className={`segmented-btn${mode === 'audio' ? ' active' : ''}`}
                onClick={() => handleModeChange('audio')}
              >
                Audio only
              </button>
            </div>
          </div>

          <div className="option-group">
            <label className="option-label" htmlFor="dl-quality">
              Quality
            </label>
            <select
              id="dl-quality"
              className="select-input"
              value={quality}
              onChange={(e) => setQuality(e.target.value)}
              disabled={mode === 'audio'}
            >
              {qualityOptions.map((q) => (
                <option key={q} value={q}>
                  {q}
                </option>
              ))}
            </select>
          </div>

          <div className="option-group">
            <label className="option-label" htmlFor="dl-format">
              Format
            </label>
            <select
              id="dl-format"
              className="select-input"
              value={format}
              onChange={(e) => setFormat(e.target.value)}
            >
              {formatOptions.map((fmt) => (
                <option key={fmt} value={fmt}>
                  {fmt}
                </option>
              ))}
            </select>
          </div>

          <div className="option-group grow">
            <label className="option-label" htmlFor="dl-save-to">
              Save to
            </label>
            <div className="save-to-wrap">
              <input
                id="dl-save-to"
                type="text"
                className="text-input"
                value={saveDir}
                onChange={(e) => setSaveDir(e.target.value)}
              />
              <button
                type="button"
                className="btn btn-secondary"
                onClick={handlePickFolder}
                title="Browse download folder"
              >
                Browse
              </button>
            </div>
          </div>

          <button type="button" className="btn btn-success" onClick={handleDownload}>
            Download
          </button>
        </div>
      </div>

      {/* Queue Section */}
      <div>
        <h3 className="section-title">Queue</h3>
        <div className="queue-list" style={{ marginTop: 10 }}>
          {queue.length === 0 ? (
            <div className="card empty-state">
              No downloads in queue. Paste a URL above and click Download to begin.
            </div>
          ) : (
            queue.map((item) => (
              <QueueCard
                key={item.id}
                item={item}
                onPause={onPauseQueueItem}
                onResume={onResumeQueueItem}
                onCancel={onCancelQueueItem}
                onRetry={onRetryQueueItem}
                onRemove={onRemoveQueueItem}
                onOpenFolder={onOpenFolder}
              />
            ))
          )}
        </div>
      </div>
    </div>
  );
}
