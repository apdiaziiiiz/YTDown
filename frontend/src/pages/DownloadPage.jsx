import { useEffect, useState } from 'react';
import QueueCard from '../components/QueueCard';

const VIDEO_QUALITIES = ['Best available', '1080p', '720p', '480p', '360p'];
const VIDEO_FORMATS = ['MP4', 'MKV', 'WEBM'];
const AUDIO_FORMATS = ['MP3', 'M4A', 'WAV', 'FLAC'];

export default function DownloadPage({
  config,
  queue,
  onBrowseDir,
  onAddDownload,
  onCancelQueueItem,
  onRetryQueueItem,
  onRemoveQueueItem,
  onOpenFolder,
}) {
  const [url, setUrl] = useState('https://example.com/watch?v=[VIDEO-ID]');
  const [analyzing, setAnalyzing] = useState(false);
  const [videoInfo, setVideoInfo] = useState({
    title: '[Video title appears here]',
    channel: '[Channel name]',
    duration: '12:34',
    resolutions: ['1080p', '720p', '480p', '360p'],
    hasAudioStreams: true,
    thumbnail: '',
  });

  const [mode, setMode] = useState(config?.defaultMode || 'video');
  const [quality, setQuality] = useState(config?.defaultQuality || 'Best available');
  const [format, setFormat] = useState(config?.defaultVideoFormat || 'MP4');
  const [saveDir, setSaveDir] = useState(config?.downloadDir || 'C:\\Users\\[you]\\Downloads');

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

  const handleAnalyze = (e) => {
    e.preventDefault();
    if (!url.trim()) return;
    setAnalyzing(true);
    setTimeout(() => {
      setVideoInfo({
        title:
          url.includes('[VIDEO-ID]')
            ? '[Video title appears here]'
            : `Analyzed Media (${url.replace(/^https?:\/\//, '').slice(0, 32)})`,
        channel: url.includes('[VIDEO-ID]') ? '[Channel name]' : 'Detected Channel',
        duration: '12:34',
        resolutions: ['1080p', '720p', '480p', '360p'],
        hasAudioStreams: true,
        thumbnail: '',
      });
      setAnalyzing(false);
    }, 300);
  };

  const handleDownload = () => {
    onAddDownload({
      title: videoInfo.title === '[Video title appears here]' ? 'New Video Download' : videoInfo.title,
      url,
      mode,
      quality: mode === 'audio' ? 'Audio' : quality,
      format,
      saveDir,
    });
  };

  const handlePickFolder = async () => {
    const picked = await onBrowseDir();
    if (picked) setSaveDir(picked);
  };

  const formatOptions = mode === 'audio' ? AUDIO_FORMATS : VIDEO_FORMATS;

  return (
    <div className="page-container">
      {/* URL Input Row */}
      <form className="url-row" onSubmit={handleAnalyze}>
        <input
          type="text"
          className="text-input url-input"
          value={url}
          onChange={(e) => setUrl(e.target.value)}
          placeholder="Paste video URL..."
          aria-label="Video URL"
        />
        <button type="submit" className="btn btn-primary analyze-btn" disabled={analyzing}>
          {analyzing ? 'Analyzing...' : 'Analyze'}
        </button>
      </form>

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
              {VIDEO_QUALITIES.map((q) => (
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
            <div className="card empty-state">No downloads in queue.</div>
          ) : (
            queue.map((item) => (
              <QueueCard
                key={item.id}
                item={item}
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
