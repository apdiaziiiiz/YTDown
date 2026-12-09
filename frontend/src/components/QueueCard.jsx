import { memo } from 'react';
import StageStepper from './StageStepper';

function QueueCard({
  item,
  onPause,
  onResume,
  onCancel,
  onRetry,
  onRemove,
  onOpenFolder,
}) {
  const isDownloading = item.status === 'downloading';
  const isPaused = item.status === 'paused';
  const isProcessing = item.status === 'processing';
  const isFailed = item.status === 'failed' || item.status === 'cancelled';
  const isCompleted = item.status === 'completed';
  const isWaiting = item.status === 'waiting';

  return (
    <div className="card queue-card">
      <div className="queue-card-top">
        <div className="queue-card-title">
          <span>{item.title}</span>
          {isFailed ? (
            <>
              <span className="queue-card-meta-sep"> · </span>
              <span className="queue-error-inline">
                {item.failedStage ? `Failed at ${item.failedStage}: ` : ''}
                {item.error}
              </span>
            </>
          ) : (
            <span className="queue-card-meta-sep">
              {' '}
              · {item.mode === 'audio' ? `Audio ${item.format}` : `${item.quality} ${item.format}`}
            </span>
          )}
        </div>

        <div style={{ display: 'flex', gap: 8, alignItems: 'center' }}>
          {isDownloading && (
            <>
              <button
                type="button"
                className="btn btn-secondary btn-sm"
                onClick={() => onPause?.(item.id)}
              >
                Pause
              </button>
              <button
                type="button"
                className="btn btn-secondary btn-sm"
                onClick={() => onCancel?.(item.id)}
              >
                Cancel
              </button>
            </>
          )}
          {isPaused && (
            <>
              <button
                type="button"
                className="btn btn-primary btn-sm"
                onClick={() => onResume?.(item.id)}
              >
                Resume
              </button>
              <button
                type="button"
                className="btn btn-secondary btn-sm"
                onClick={() => onCancel?.(item.id)}
              >
                Cancel
              </button>
            </>
          )}
          {isProcessing && (
            <span className="queue-processing-text">
              {item.statusText || 'Processing... merging with FFmpeg'}
            </span>
          )}
          {isFailed && (
            <button
              type="button"
              className="btn btn-primary btn-sm"
              onClick={() => onRetry?.(item.id)}
            >
              Retry
            </button>
          )}
          {isWaiting && (
            <button
              type="button"
              className="btn btn-secondary btn-sm"
              onClick={() => onCancel?.(item.id)}
            >
              Cancel
            </button>
          )}
          {isCompleted && (
            <>
              <button
                type="button"
                className="btn btn-secondary btn-sm"
                onClick={() => onOpenFolder?.(item.saveDir)}
              >
                Open Folder
              </button>
              <button
                type="button"
                className="btn btn-secondary btn-sm"
                onClick={() => onRemove?.(item.id)}
              >
                Dismiss
              </button>
            </>
          )}
        </div>
      </div>

      {(isDownloading || isPaused || isProcessing) && (
        <>
          <StageStepper stages={item.stages} />
          <div className="progress-track">
            <div
              className="progress-fill"
              style={{
                width: `${Math.min(100, Math.max(0, item.progress))}%`,
                opacity: isPaused ? 0.5 : 1,
              }}
            />
          </div>
          <div className="queue-card-bottom">
            <span>
              {isPaused
                ? 'Paused'
                : item.currentStage || (isProcessing ? 'Processing' : 'Downloading')}{' '}
              · {Math.round(item.progress)}% overall
            </span>
            <span>
              {isPaused
                ? 'Ready to resume'
                : isProcessing
                ? item.statusText || 'Processing...'
                : `${item.speed || '—'} · ${item.eta || '--:--'} left`}
            </span>
          </div>
        </>
      )}

      {isFailed && item.stages && item.stages.length > 0 && (
        <StageStepper stages={item.stages} />
      )}

      {isWaiting && (
        <div className="queue-card-bottom">
          <span>Waiting in queue...</span>
          <span>{item.saveDir}</span>
        </div>
      )}

      {isCompleted && (
        <div className="queue-card-bottom">
          <span>Completed</span>
          <span>{item.saveDir}</span>
        </div>
      )}
    </div>
  );
}

export default memo(QueueCard);
