export default function QueueCard({ item, onCancel, onRetry, onRemove, onOpenFolder }) {
  const isDownloading = item.status === 'downloading';
  const isProcessing = item.status === 'processing';
  const isFailed = item.status === 'failed';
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
              <span className="queue-error-inline">{item.error}</span>
            </>
          ) : (
            <span className="queue-card-meta-sep">
              {' '}
              · {item.mode === 'audio' ? `Audio ${item.format}` : `${item.quality} ${item.format}`}
            </span>
          )}
        </div>

        <div>
          {isDownloading && (
            <button
              type="button"
              className="btn btn-secondary btn-sm"
              onClick={() => onCancel?.(item.id)}
            >
              Cancel
            </button>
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
            <div style={{ display: 'flex', gap: 8 }}>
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
            </div>
          )}
        </div>
      </div>

      {isDownloading && (
        <>
          <div className="progress-track">
            <div
              className="progress-fill"
              style={{ width: `${Math.min(100, Math.max(0, item.progress))}%` }}
            />
          </div>
          <div className="queue-card-bottom">
            <span>Downloading · {Math.round(item.progress)}%</span>
            <span>
              {item.speed} · {item.eta} left
            </span>
          </div>
        </>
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
