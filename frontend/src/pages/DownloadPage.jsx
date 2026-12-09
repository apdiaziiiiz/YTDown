import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import QueueCard from '../components/QueueCard';
import PlaylistQueueCard from '../components/PlaylistQueueCard';

const DEFAULT_QUALITIES = ['Best available', '2160p', '1440p', '1080p', '720p', '480p', '360p'];
const VIDEO_FORMATS = ['MP4', 'MKV', 'WEBM'];
const AUDIO_FORMATS = ['MP3', 'M4A', 'WAV', 'FLAC'];
const ACTIVE_ITEM_STATUSES = new Set(['waiting', 'downloading', 'processing', 'paused']);
const ACTIVE_PLAYLIST_STATUSES = new Set(['waiting', 'downloading', 'paused']);
const EMPTY_VIDEO_INFO = {
  title: '',
  channel: '',
  duration: '',
  resolutions: [],
  hasAudioStreams: true,
  thumbnail: '',
  analyzed: false,
};

function sanitizeFolderName(name) {
return (name || 'Playlist')
    .replace(/[<>:"/\\|?*\x00-\x1f]/g, '_')
    .replace(/[. ]+$/, '')
    .trim() || 'Playlist';
}

export default function DownloadPage({
  config,
  queue,
  playlistQueue = [],
  clipboardUrl,
  onDismissClipboard,
  onBrowseDir,
  onAnalyzeUrl,
  onAddDownload,
  onAddPlaylistDownload,
  onPauseQueueItem,
  onResumeQueueItem,
  onCancelQueueItem,
  onRetryQueueItem,
  onRemoveQueueItem,
  onMovePlaylistQueueItem,
  onPausePlaylist,
  onResumePlaylist,
  onCancelPlaylist,
  onRetryPlaylistFailed,
  onPausePlaylistItem,
  onResumePlaylistItem,
  onCancelPlaylistItem,
  onRetryPlaylistItem,
  onOpenFolder,
}) {
  const [url, setUrl] = useState('');
  const [analyzedUrl, setAnalyzedUrl] = useState('');
  const [analyzing, setAnalyzing] = useState(false);
  const [errorMsg, setErrorMsg] = useState('');
  const [analysisError, setAnalysisError] = useState('');
  const [showErrorDetails, setShowErrorDetails] = useState(false);
  const [infoMsg, setInfoMsg] = useState('');

  const [analysisType, setAnalysisType] = useState('video'); // 'video' | 'playlist'
  const [videoInfo, setVideoInfo] = useState(EMPTY_VIDEO_INFO);

  const [playlistInfo, setPlaylistInfo] = useState(null);
  const [selectedIds, setSelectedIds] = useState(() => new Set());
  const [itemQualities, setItemQualities] = useState({});

  const prevQueueStatusesRef = useRef({});
  const prevPlaylistStatusesRef = useRef({});
  const analyzeRequestIdRef = useRef(0);
  const configInitializedRef = useRef(false);
  const lastDefaultDirRef = useRef('');

  const clearAnalyzedState = useCallback((clearUrl = false) => {
    setAnalysisType('video');
    setVideoInfo(EMPTY_VIDEO_INFO);
    setPlaylistInfo(null);
    setSelectedIds(new Set());
    setItemQualities({});
    setAnalyzedUrl('');
    setAnalysisError('');
    setShowErrorDetails(false);
    if (clearUrl) {
      setUrl('');
    }
  }, []);

  const [mode, setMode] = useState(config?.defaultMode || 'video');
  const [quality, setQuality] = useState(config?.defaultQuality || 'Best available');
  const [format, setFormat] = useState(config?.defaultVideoFormat || 'MP4');
  const [saveDir, setSaveDir] = useState(config?.downloadDir || '');

  useEffect(() => {
    if (!config) return;
    if (!configInitializedRef.current) {
      configInitializedRef.current = true;
      const nextMode = config.defaultMode || 'video';
      setMode(nextMode);
      setQuality(config.defaultQuality || 'Best available');
      setFormat(
        nextMode === 'audio'
          ? config.defaultAudioFormat || 'MP3'
          : config.defaultVideoFormat || 'MP4'
      );
      setSaveDir(config.downloadDir || '');
      lastDefaultDirRef.current = config.downloadDir || '';
      return;
    }
    const nextDir = config.downloadDir || '';
    if (nextDir !== lastDefaultDirRef.current) {
      setSaveDir((prev) => (!prev || prev === lastDefaultDirRef.current ? nextDir : prev));
      lastDefaultDirRef.current = nextDir;
    }
  }, [config]);

  useEffect(() => {
    const nextStatuses = {};
    let finishedAnalyzedVideo = false;

    for (const item of queue) {
      nextStatuses[item.id] = item.status;
      const prevStatus = prevQueueStatusesRef.current[item.id];
      if (
        item.status === 'completed' &&
        prevStatus !== 'completed' &&
        analysisType === 'video' &&
        videoInfo.analyzed &&
        analyzedUrl &&
        item.url === analyzedUrl
      ) {
        finishedAnalyzedVideo = true;
      }
    }

    prevQueueStatusesRef.current = nextStatuses;
    if (finishedAnalyzedVideo) {
      clearAnalyzedState(true);
    }
  }, [queue, analysisType, videoInfo.analyzed, analyzedUrl, clearAnalyzedState]);

  useEffect(() => {
    const nextStatuses = {};
    let finishedAnalyzedPlaylist = false;

    for (const pl of playlistQueue) {
      nextStatuses[pl.id] = pl.status;
      const prevStatus = prevPlaylistStatusesRef.current[pl.id];
      const isFinished = pl.status === 'completed' || pl.status === 'completed_with_errors';
      const wasFinished = prevStatus === 'completed' || prevStatus === 'completed_with_errors';

      if (
        isFinished &&
        !wasFinished &&
        analysisType === 'playlist' &&
        playlistInfo &&
        ((analyzedUrl && pl.url === analyzedUrl) ||
          (playlistInfo.id && pl.playlistId === playlistInfo.id))
      ) {
        finishedAnalyzedPlaylist = true;
      }
    }

    prevPlaylistStatusesRef.current = nextStatuses;
    if (finishedAnalyzedPlaylist) {
      clearAnalyzedState(true);
    }
  }, [playlistQueue, analysisType, playlistInfo, analyzedUrl, clearAnalyzedState]);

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
      setErrorMsg('Please paste a video or playlist URL first.');
      return;
    }
    const reqId = ++analyzeRequestIdRef.current;
    setErrorMsg('');
    setAnalysisError('');
    setShowErrorDetails(false);
    setInfoMsg('');
    setAnalyzing(true);
    try {
      const result = await onAnalyzeUrl(trimmed);
      if (reqId !== analyzeRequestIdRef.current) return;
      if (result?.type === 'playlist' && result.playlist) {
        const pl = result.playlist;
        setAnalysisType('playlist');
        setPlaylistInfo(pl);
        setAnalyzedUrl(trimmed);
        const availIds = new Set(
          (pl.entries || []).filter((e) => e.available).map((e) => e.index)
        );
        setSelectedIds(availIds);
        setItemQualities({});
      } else {
        const vid = result?.video || result;
        const rawResolutions = vid.resolutions || [];
        const validQualities = ['Best available', ...rawResolutions.filter((r) => r !== 'Best available')];
        setAnalysisType('video');
        setPlaylistInfo(null);
        setAnalyzedUrl(trimmed);
        setVideoInfo({
          ...vid,
          resolutions: rawResolutions.length ? rawResolutions : ['Best available'],
          analyzed: true,
        });
        setQuality((prev) => (validQualities.includes(prev) ? prev : 'Best available'));
      }
    } catch (err) {
      if (reqId !== analyzeRequestIdRef.current) return;
      clearAnalyzedState(false);
      setAnalysisError(String(err));
    } finally {
      if (reqId === analyzeRequestIdRef.current) {
        setAnalyzing(false);
      }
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

  const handleDownloadSingle = async () => {
    if (!url.trim()) {
      setErrorMsg('Please paste a video URL before starting a download.');
      return;
    }
    setErrorMsg('');
    setInfoMsg('');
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

  const handleDownloadPlaylist = async (downloadAll = false) => {
    if (!playlistInfo) return;
    setErrorMsg('');
    setInfoMsg('');
    const entriesToDownload = downloadAll
      ? playlistInfo.entries || []
      : (playlistInfo.entries || []).filter((e) => selectedIds.has(e.index));

    const availableCount = entriesToDownload.filter((e) => e.available).length;
    if (availableCount === 0) {
      setErrorMsg('Please select at least one available video to download.');
      return;
    }

    try {
      await onAddPlaylistDownload({
        playlistId: playlistInfo.id,
        url: playlistInfo.url || url.trim(),
        title: playlistInfo.title,
        thumbnail: playlistInfo.thumbnail,
        mode,
        quality: mode === 'audio' ? 'Audio' : quality,
        format,
        saveDir,
        entries: entriesToDownload,
      });
      setInfoMsg(`Added "${playlistInfo.title}" (${availableCount} videos) to the playlist queue.`);
    } catch (err) {
      setErrorMsg(String(err));
    }
  };

  const handleDownloadIndividualFromPlaylist = async (entry) => {
    if (!entry.available || !entry.url) return;
    setErrorMsg('');
    setInfoMsg('');
    const chosenQuality = itemQualities[entry.index] || (mode === 'audio' ? 'Audio' : quality);
    const itemMode = chosenQuality === 'Audio' ? 'audio' : mode;
    const itemFormat =
      itemMode === 'audio'
        ? AUDIO_FORMATS.includes(format)
          ? format
          : config?.defaultAudioFormat || 'MP3'
        : VIDEO_FORMATS.includes(format)
          ? format
          : config?.defaultVideoFormat || 'MP4';

    try {
      await onAddDownload({
        title: `${entry.title}-${entry.index}`,
        url: entry.url,
        mode: itemMode,
        quality: itemMode === 'audio' ? 'Audio' : chosenQuality,
        format: itemFormat,
        saveDir,
        playlistTitle: playlistInfo?.title || '',
        playlistIndex: entry.index,
      });
      setInfoMsg(`Queued "${entry.title}" (${itemMode === 'audio' ? 'Audio' : chosenQuality}).`);
    } catch (err) {
      setErrorMsg(String(err));
    }
  };

  const toggleSelectEntry = (idx) => {
    setSelectedIds((prev) => {
      const next = new Set(prev);
      if (next.has(idx)) {
        next.delete(idx);
      } else {
        next.add(idx);
      }
      return next;
    });
  };

  const selectAllAvailable = () => {
    if (!playlistInfo) return;
    setSelectedIds(
      new Set((playlistInfo.entries || []).filter((e) => e.available).map((e) => e.index))
    );
  };

  const deselectAll = () => {
    setSelectedIds(new Set());
  };

  const handlePickFolder = async () => {
    const picked = await onBrowseDir();
    if (picked) setSaveDir(picked);
  };

  const formatOptions = mode === 'audio' ? AUDIO_FORMATS : VIDEO_FORMATS;
  const qualityOptions =
    analysisType === 'video' && videoInfo.analyzed
      ? ['Best available', ...videoInfo.resolutions.filter((r) => r !== 'Best available')]
      : DEFAULT_QUALITIES;

  const availableEntries = (playlistInfo?.entries || []).filter((e) => e.available);
  const selectedAvailableCount = availableEntries.filter((e) => selectedIds.has(e.index)).length;
  const playlistSubfolder = playlistInfo
    ? `${saveDir || config?.downloadDir || ''}${saveDir?.endsWith('\\') || saveDir?.endsWith('/') ? '' : '\\'}${sanitizeFolderName(playlistInfo.title)}`
    : '';

  const activePlaylists = useMemo(
    () => playlistQueue.filter((pl) => ACTIVE_PLAYLIST_STATUSES.has(pl.status)),
    [playlistQueue]
  );
  const activeQueue = useMemo(
    () => queue.filter((item) => ACTIVE_ITEM_STATUSES.has(item.status)),
    [queue]
  );

  return (
    <div className="page-container">
      {/* URL Input Row */}
      <form className="url-row" onSubmit={handleAnalyze}>
        <input
          type="text"
          className="text-input url-input"
          value={url}
          onChange={(e) => {
            const nextUrl = e.target.value;
            setUrl(nextUrl);
            if (analyzedUrl && nextUrl.trim() !== analyzedUrl) {
              clearAnalyzedState(false);
            } else if (analysisError) {
              setAnalysisError('');
              setShowErrorDetails(false);
            }
          }}
          placeholder="Paste a video link..."
          aria-label="Video or Playlist URL"
        />
        <button type="submit" className="btn btn-primary analyze-btn" disabled={analyzing}>
          {analyzing && <span className="spinner" />}
          Analyze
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
      {infoMsg && <div className="toast success">{infoMsg}</div>}

      {/* Video Info Card (Empty / Analyzing / Loaded / Error) */}
      {(analyzing || analysisError || analysisType === 'video') && (
        <div className="card video-info-card">
          {analyzing ? (
            <>
              <div className="video-thumb skeleton-thumb" aria-label="Analyzing video" />
              <div className="video-meta video-meta-centered">
                <p className="analyzing-status-text">Reading video information...</p>
                <div className="skeleton-line skeleton-line-lg" />
                <div className="skeleton-line skeleton-line-sm" />
              </div>
            </>
          ) : analysisError ? (
            <>
              <div className="video-thumb error-thumb" aria-label="Link analysis error">
                <svg width="28" height="28" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.9">
                  <circle cx="12" cy="12" r="9" />
                  <line x1="12" y1="8" x2="12" y2="12.5" strokeLinecap="round" />
                  <circle cx="12" cy="16" r="1" fill="currentColor" stroke="none" />
                </svg>
              </div>
              <div className="video-meta">
                <h2 className="video-error-title">Could not read this link</h2>
                <p className="video-error-desc">
                  This site or link isn&apos;t supported. Check the URL and try again.
                </p>
                <button
                  type="button"
                  className="video-error-details-toggle"
                  onClick={() => setShowErrorDetails((prev) => !prev)}
                >
                  {showErrorDetails ? 'Hide details' : 'Show details'}
                </button>
                {showErrorDetails && (
                  <pre className="video-error-details">{analysisError}</pre>
                )}
              </div>
            </>
          ) : videoInfo.analyzed ? (
            <>
              <div className="video-thumb" aria-label="Video thumbnail preview">
                {videoInfo.thumbnail ? (
                  <img src={videoInfo.thumbnail} alt={videoInfo.title} />
                ) : (
                  <svg width="26" height="26" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.75">
                    <polygon points="8 5 19 12 8 19 8 5" strokeLinejoin="round" />
                  </svg>
                )}
              </div>
              <div className="video-meta">
                <h2 className="video-title">{videoInfo.title}</h2>
                <p className="video-subtitle">
                  {videoInfo.channel || 'Unknown channel'}
                  {videoInfo.duration ? ` · ${videoInfo.duration}` : ''}
                </p>
                <div className="quality-pills-row" role="list" aria-label="Available qualities">
                  {videoInfo.resolutions.map((res, idx) => {
                    const isActive =
                      mode === 'video' &&
                      (quality === res || (quality === 'Best available' && idx === 0));
                  return (
                      <button
                        key={res}
                        type="button"
                        className={`quality-pill${isActive ? ' active' : ''}`}
                        onClick={() => {
                          setMode('video');
                          setQuality(res);
                        }}
                      >
                        {res}
                      </button>
                    );
                  })}
                </div>
                <p className="video-formats-note">Only qualities found are listed.</p>
              </div>
            </>
          ) : (
            <>
              <div className="video-thumb" aria-label="Video thumbnail placeholder">
                <svg width="26" height="26" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.75">
                  <polygon points="8 5 19 12 8 19 8 5" strokeLinejoin="round" />
                </svg>
              </div>
              <div className="video-meta video-meta-centered">
                <h2 className="video-title">Paste a link to begin</h2>
                <p className="video-subtitle">Supports YouTube and many other sites.</p>
              </div>
            </>
          )}
        </div>
      )}

      {/* Playlist Header Card */}
      {!analyzing && !analysisError && analysisType === 'playlist' && playlistInfo && (
        <div className="card video-info-card">
          <div className="video-thumb" aria-label="Playlist thumbnail preview">
            {playlistInfo.thumbnail ? (
              <img src={playlistInfo.thumbnail} alt={playlistInfo.title} />
            ) : (
              <svg width="36" height="36" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.75">
                <line x1="8" y1="6" x2="21" y2="6" />
                <line x1="8" y1="12" x2="21" y2="12" />
                <line x1="8" y1="18" x2="21" y2="18" />
                <circle cx="4" cy="6" r="1" fill="currentColor" />
                <circle cx="4" cy="12" r="1" fill="currentColor" />
                <circle cx="4" cy="18" r="1" fill="currentColor" />
              </svg>
            )}
          </div>
          <div className="video-meta">
            <div style={{ display: 'flex', alignItems: 'center', gap: 8, marginBottom: 4 }}>
              <span className="badge badge-info">Playlist</span>
              <span className="badge badge-neutral">{playlistInfo.totalVideos} videos</span>
              <span className="badge badge-success">{selectedAvailableCount} selected</span>
            </div>
            <h2 className="video-title">{playlistInfo.title}</h2>
            <p className="video-subtitle">
              {playlistInfo.channel} · {availableEntries.length} available
              {playlistInfo.totalVideos > availableEntries.length
                ? ` · ${playlistInfo.totalVideos - availableEntries.length} unavailable`
                : ''}
            </p>
            <div style={{ display: 'flex', gap: 8, marginTop: 8 }}>
              <button type="button" className="btn btn-secondary btn-sm" onClick={selectAllAvailable}>
                Select All
              </button>
              <button type="button" className="btn btn-secondary btn-sm" onClick={deselectAll}>
                Deselect All
              </button>
            </div>
          </div>
        </div>
      )}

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

          {analysisType === 'playlist' && playlistInfo ? (
            <div style={{ display: 'flex', gap: 8 }}>
              <button
                type="button"
                className="btn btn-success"
                disabled={selectedAvailableCount === 0}
                onClick={() => handleDownloadPlaylist(false)}
              >
                Download Selected ({selectedAvailableCount})
              </button>
              <button
                type="button"
                className="btn btn-primary"
                disabled={availableEntries.length === 0}
                onClick={() => handleDownloadPlaylist(true)}
              >
                Download Entire Playlist
              </button>
            </div>
          ) : (
            <button type="button" className="btn btn-success" onClick={handleDownloadSingle}>
              Download
            </button>
          )}
        </div>

        {analysisType === 'playlist' && playlistInfo && (
          <div className="playlist-folder-hint">
            Playlist folder: <code>{playlistSubfolder}</code> · Files named as{' '}
            <code>Title-1.{format.toLowerCase()}</code>
          </div>
        )}
      </div>

      {/* Playlist Video Selection List */}
      {!analyzing && !analysisError && analysisType === 'playlist' && playlistInfo && (
        <div className="card playlist-preview-card">
          <div className="playlist-preview-toolbar">
            <span style={{ fontWeight: 600, fontSize: 14 }}>
              Playlist Videos ({playlistInfo.totalVideos})
            </span>
            <span style={{ fontSize: 12.5, color: 'var(--text-secondary)' }}>
              {selectedAvailableCount} of {availableEntries.length} available videos selected
            </span>
          </div>
          <div className="playlist-preview-list">
            {(playlistInfo.entries || []).map((entry) => {
              const checked = selectedIds.has(entry.index);
              const perVideoQuality =
                itemQualities[entry.index] || (mode === 'audio' ? 'Audio' : quality);
            return (
                <div
                  key={`${entry.index}-${entry.id || entry.title}`}
                  className={`playlist-entry-row${!entry.available ? ' unavailable' : ''}`}
                >
                  <input
                    type="checkbox"
                    checked={checked}
                    disabled={!entry.available}
                    onChange={() => toggleSelectEntry(entry.index)}
                    aria-label={`Select ${entry.title}`}
                  />
                  <span className="playlist-entry-index">#{entry.index}</span>
                  <div className="playlist-entry-thumb">
                    {entry.thumbnail ? (
                      <img src={entry.thumbnail} alt={entry.title} loading="lazy" />
                    ) : (
                      <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.75">
                        <polygon points="10 8 16 12 10 16 10 8" fill="currentColor" stroke="none" />
                      </svg>
                    )}
                  </div>
                  <div className="playlist-entry-info">
                    <div className="playlist-entry-title" title={entry.title}>
                      {entry.title}
                    </div>
                    <div className="playlist-entry-meta">
                      {entry.channel && <span>{entry.channel}</span>}
                      {entry.channel && <span>·</span>}
                      <span>{entry.duration || '--:--'}</span>
                    </div>
                  </div>
                  <span
                    className={`badge ${
                      entry.available ? 'badge-success' : 'badge-error'
                    }`}
                  >
                    {entry.available
                      ? 'Available'
                      : entry.status.charAt(0).toUpperCase() + entry.status.slice(1)}
                  </span>
                  {entry.available && (
                    <div className="playlist-entry-actions">
                      <select
                        className="select-input select-sm"
                        value={perVideoQuality}
                        onChange={(e) =>
                          setItemQualities((prev) => ({
                            ...prev,
                            [entry.index]: e.target.value,
                          }))
                        }
                        aria-label={`Quality for ${entry.title}`}
                      >
                        {[...DEFAULT_QUALITIES, 'Audio'].map((q) => (
                          <option key={q} value={q}>
                            {q}
                          </option>
                        ))}
                      </select>
                      <button
                        type="button"
                        className="btn btn-secondary btn-xs"
                        onClick={() => handleDownloadIndividualFromPlaylist(entry)}
                      >
                        Download
                      </button>
                    </div>
                  )}
                </div>
              );
            })}
          </div>
        </div>
      )}

      {/* Active Playlist Downloads (if any) */}
      {activePlaylists.length > 0 && (
        <div>
          <h3 className="section-title">Active Playlists ({activePlaylists.length})</h3>
          <div className="queue-list" style={{ marginTop: 10 }}>
            {activePlaylists.map((pl, idx) => (
              <PlaylistQueueCard
                key={pl.id}
                playlist={pl}
                isFirst={idx === 0}
                isLast={idx === activePlaylists.length - 1}
                onMoveUp={(id) => onMovePlaylistQueueItem?.(id, 'up')}
                onMoveDown={(id) => onMovePlaylistQueueItem?.(id, 'down')}
                onPausePlaylist={onPausePlaylist}
                onResumePlaylist={onResumePlaylist}
                onCancelPlaylist={onCancelPlaylist}
                onRetryPlaylistFailed={onRetryPlaylistFailed}
                onPauseItem={onPausePlaylistItem}
                onResumeItem={onResumePlaylistItem}
                onCancelItem={onCancelPlaylistItem}
                onRetryItem={onRetryPlaylistItem}
                onOpenFolder={onOpenFolder}
              />
            ))}
          </div>
        </div>
      )}

      {/* Active Individual Downloads (if any) */}
      {activeQueue.length > 0 && (
        <div>
          <h3 className="section-title">Active Downloads ({activeQueue.length})</h3>
          <div className="queue-list" style={{ marginTop: 10 }}>
            {activeQueue.map((item) => (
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
            ))}
          </div>
        </div>
      )}
    </div>
  );
}
