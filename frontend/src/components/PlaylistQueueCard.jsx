import { memo, useEffect, useRef, useState } from 'react';
import StageStepper from './StageStepper';

const STATUS_BADGE = {
  downloading: { label: 'Downloading', cls: 'badge-info' },
  waiting: { label: 'Waiting in queue', cls: 'badge-neutral' },
  paused: { label: 'Paused', cls: 'badge-warning' },
  completed: { label: 'Completed', cls: 'badge-success' },
  completed_with_errors: { label: 'Completed with errors', cls: 'badge-warning' },
  failed: { label: 'Failed', cls: 'badge-error' },
  cancelled: { label: 'Cancelled', cls: 'badge-neutral' },
};

function PlaylistQueueCard({
  playlist,
  isFirst,
  isLast,
  onMoveUp,
  onMoveDown,
  onPausePlaylist,
  onResumePlaylist,
  onCancelPlaylist,
  onRetryPlaylistFailed,
  onPauseItem,
  onResumeItem,
  onCancelItem,
  onRetryItem,
  onOpenFolder,
}) {
  const isActive = playlist.status === 'downloading' || playlist.status === 'paused';
  const [expanded, setExpanded] = useState(isActive);
  const prevActiveRef = useRef(isActive);

  useEffect(() => {
    if (isActive && !prevActiveRef.current) {
      setExpanded(true);
    }
    prevActiveRef.current = isActive;
  }, [isActive]);

  const badge = STATUS_BADGE[playlist.status] || {
    label: playlist.status,
    cls: 'badge-neutral',
  };
  const isDownloading = playlist.status === 'downloading';
  const isWaiting = playlist.status === 'waiting';
  const isPaused = playlist.status === 'paused';
  const isFinished =
    playlist.status === 'completed' ||
    playlist.status === 'completed_with_errors' ||
    playlist.status === 'failed' ||
    playlist.status === 'cancelled';

  return (
    <div className="card playlist-queue-card">
      <div className="playlist-queue-header">
        <div className="playlist-queue-thumb">
          {playlist.thumbnail ? (
            <img src={playlist.thumbnail} alt={playlist.title} />
          ) : (
            <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.75">
              <line x1="8" y1="6" x2="21" y2="6" />
              <line x1="8" y1="12" x2="21" y2="12" />
              <line x1="8" y1="18" x2="21" y2="18" />
              <circle cx="4" cy="6" r="1" fill="currentColor" />
              <circle cx="4" cy="12" r="1" fill="currentColor" />
              <circle cx="4" cy="18" r="1" fill="currentColor" />
            </svg>
          )}
        </div>

        <div className="playlist-queue-info">
          <div className="playlist-queue-title-row">
            <span className="playlist-queue-title">{playlist.title}</span>
            <span className={`badge ${badge.cls}`}>{badge.label}</span>
          </div>
          <div className="playlist-queue-meta">
            <span>
              {playlist.mode === 'audio'
                ? `Audio ${playlist.format}`
                : `${playlist.quality} ${playlist.format}`}
            </span>
            <span>·</span>
            <span>
              {playlist.completedVideos}/{playlist.totalVideos} downloaded
            </span>
            {playlist.failedVideos > 0 && (
              <>
                <span>·</span>
                <span className="queue-error-inline">{playlist.failedVideos} failed</span>
              </>
            )}
            {playlist.skippedVideos > 0 && (
              <>
                <span>·</span>
                <span>{playlist.skippedVideos} skipped</span>
              </>
            )}
          </div>
          <div className="playlist-queue-path" title={playlist.saveDir}>
            {playlist.saveDir}
          </div>
        </div>

        <div className="playlist-queue-actions">
          {!isFinished && (
            <>
              <button
                type="button"
                className="btn btn-secondary btn-sm"
                disabled={isFirst}
                onClick={() => onMoveUp?.(playlist.id)}
                title="Move up in queue"
              >
                ↑
              </button>
              <button
                type="button"
                className="btn btn-secondary btn-sm"
                disabled={isLast}
                onClick={() => onMoveDown?.(playlist.id)}
                title="Move down in queue"
              >
                ↓
              </button>
            </>
          )}

          {(isDownloading || isWaiting) && (
            <button
              type="button"
              className="btn btn-secondary btn-sm"
              onClick={() => onPausePlaylist?.(playlist.id)}
            >
              Pause
            </button>
          )}
          {isPaused && (
            <button
              type="button"
              className="btn btn-primary btn-sm"
              onClick={() => onResumePlaylist?.(playlist.id)}
            >
              Resume
            </button>
          )}
          {playlist.failedVideos > 0 && (
            <button
              type="button"
              className="btn btn-primary btn-sm"
              onClick={() => onRetryPlaylistFailed?.(playlist.id)}
            >
              Retry Failed
            </button>
          )}
          {(playlist.status === 'completed' || playlist.status === 'completed_with_errors') && (
            <button
              type="button"
              className="btn btn-secondary btn-sm"
              onClick={() => onOpenFolder?.(playlist.saveDir)}
            >
              Open Folder
            </button>
          )}
          <button
            type="button"
            className={isFinished ? 'btn btn-secondary btn-sm' : 'btn btn-danger-outline btn-sm'}
            onClick={() => onCancelPlaylist?.(playlist.id)}
          >
            {isFinished ? 'Remove' : 'Cancel'}
          </button>
        </div>
      </div>

      <div className="progress-track">
        <div
          className="progress-fill"
          style={{
            width: `${Math.min(100, Math.max(0, playlist.progress || 0))}%`,
            opacity: isPaused ? 0.5 : 1,
          }}
        />
      </div>

      <div className="queue-card-bottom">
        <span>Overall progress: {Math.round(playlist.progress || 0)}%</span>
        <button
          type="button"
          className="btn-link"
          onClick={() => setExpanded((prev) => !prev)}
        >
          {expanded
            ? `Hide videos (${playlist.items?.length || 0})`
            : `Show videos (${playlist.items?.length || 0})`}
        </button>
      </div>

      {expanded && playlist.items && playlist.items.length > 0 && (
        <div className="playlist-items-list">
          {playlist.items.map((item) => {
            const itemDownloading = item.status === 'downloading';
            const itemPaused = item.status === 'paused';
            const itemProcessing = item.status === 'processing';
            const itemFailed = item.status === 'failed';
            const itemWaiting = item.status === 'waiting';
            const itemCompleted = item.status === 'completed';
            const itemSkipped = item.status === 'skipped';
            const itemCancelled = item.status === 'cancelled';

            return (
              <div key={item.id} className="playlist-item-row">
                <div className="playlist-item-index">#{item.index}</div>
                <div className="playlist-item-main">
                  <div className="playlist-item-top">
                    <span className="playlist-item-title" title={item.title}>
                      {item.title}
                    </span>
                    <div className="playlist-item-controls">
                      {itemDownloading && (
                        <>
                          <button
                            type="button"
                            className="btn btn-secondary btn-xs"
                            onClick={() => onPauseItem?.(playlist.id, item.id)}
                          >
                            Pause
                          </button>
                          <button
                            type="button"
                            className="btn btn-secondary btn-xs"
                            onClick={() => onCancelItem?.(playlist.id, item.id)}
                          >
                            Cancel
                          </button>
                        </>
                      )}
                      {itemPaused && (
                        <>
                          <button
                            type="button"
                            className="btn btn-primary btn-xs"
                            onClick={() => onResumeItem?.(playlist.id, item.id)}
                          >
                            Resume
                          </button>
                          <button
                            type="button"
                            className="btn btn-secondary btn-xs"
                            onClick={() => onCancelItem?.(playlist.id, item.id)}
                          >
                            Cancel
                          </button>
                        </>
                      )}
                      {itemWaiting && (
                        <button
                          type="button"
                          className="btn btn-secondary btn-xs"
                          onClick={() => onCancelItem?.(playlist.id, item.id)}
                        >
                          Cancel
                        </button>
                      )}
                      {(itemFailed || itemCancelled) && (
                        <button
                          type="button"
                          className="btn btn-primary btn-xs"
                          onClick={() => onRetryItem?.(playlist.id, item.id)}
                        >
                          Retry
                        </button>
                      )}
                      {itemCompleted && <span className="badge badge-success">Done</span>}
                      {itemSkipped && (
                        <span className="badge badge-neutral" title={item.statusText}>
                          {item.statusText || 'Skipped'}
                        </span>
                      )}
                      {itemProcessing && (
                        <span className="queue-processing-text" style={{ fontSize: 12 }}>
                          {item.statusText || 'Processing...'}
                        </span>
                      )}
                    </div>
                  </div>

                  {(itemDownloading || itemPaused || itemProcessing) && (
                    <div className="playlist-item-progress-wrap">
                      <StageStepper stages={item.stages} compact />
                      <div className="progress-track" style={{ height: 5 }}>
                        <div
                          className="progress-fill"
                          style={{
                            width: `${Math.min(100, Math.max(0, item.progress || 0))}%`,
                            opacity: itemPaused ? 0.5 : 1,
                          }}
                        />
                      </div>
                      <div className="playlist-item-sub">
                        <span>
                          {itemPaused
                            ? 'Paused'
                            : item.currentStage || (itemProcessing ? 'Processing' : 'Downloading')}{' '}
                          · {Math.round(item.progress || 0)}% overall
                        </span>
                        <span>
                          {itemPaused
                            ? 'Ready to resume'
                            : itemProcessing
                            ? item.statusText || 'Processing...'
                            : `${item.speed || '—'} · ${item.eta || '--:--'} left`}
                        </span>
                      </div>
                    </div>
                  )}

                  {itemFailed && (
                    <>
                      {item.stages && item.stages.length > 0 && (
                        <StageStepper stages={item.stages} compact />
                      )}
                      {item.error && (
                        <div className="queue-error-inline" style={{ fontSize: 12, marginTop: 2 }}>
                          {item.failedStage ? `Failed at ${item.failedStage}: ` : ''}
                          {item.error}
                        </div>
                      )}
                    </>
                  )}
                </div>
              </div>
            );
          })}
        </div>
      )}
    </div>
  );
}

export default memo(PlaylistQueueCard);
