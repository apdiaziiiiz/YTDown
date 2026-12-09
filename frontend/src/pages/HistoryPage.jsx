import { useMemo, useState } from 'react';

export default function HistoryPage({
  history,
  playlistHistory = [],
  onOpenFile,
  onOpenFolder,
  onRemoveHistoryItem,
  onClearHistory,
  onRedownload,
  onRemovePlaylistHistoryItem,
  onClearPlaylistHistory,
  onRetryPlaylistHistoryFailed,
  pushNotification,
}) {
  const [tab, setTab] = useState('all');
  const [search, setSearch] = useState('');
  const [statusFilter, setStatusFilter] = useState('all');
  const [expandedIds, setExpandedIds] = useState(() => new Set());

  const q = search.trim().toLowerCase();

  const filteredVideos = useMemo(
    () =>
      history.filter((item) => {
        const matchesStatus = statusFilter === 'all' || item.status === statusFilter;
        const matchesSearch =
          !q ||
          (item.title || '').toLowerCase().includes(q) ||
          (item.format || '').toLowerCase().includes(q) ||
          (item.saveDir || '').toLowerCase().includes(q);
        return matchesStatus && matchesSearch;
      }),
    [history, statusFilter, q]
  );

  const filteredPlaylists = useMemo(
    () =>
      playlistHistory.filter((pl) => {
        const matchesStatus =
          statusFilter === 'all' ||
          (statusFilter === 'completed' &&
            (pl.status === 'completed' || pl.status === 'completed_with_errors')) ||
          (statusFilter === 'failed' &&
            (pl.status === 'failed' || pl.status === 'completed_with_errors'));
        const matchesSearch =
          !q ||
          (pl.title || '').toLowerCase().includes(q) ||
          (pl.format || '').toLowerCase().includes(q) ||
          (pl.saveDir || '').toLowerCase().includes(q);
        return matchesStatus && matchesSearch;
      }),
    [playlistHistory, statusFilter, q]
  );

  const toggleExpand = (id) => {
    setExpandedIds((prev) => {
      const next = new Set(prev);
      if (next.has(id)) next.delete(id);
      else next.add(id);
      return next;
    });
  };

  return (
    <div className="page-container">
      <div className="page-header">
        <div>
          <h1 className="page-heading">History</h1>
          <p className="page-subheading">
            Completed and failed downloads for playlists and individual videos.
          </p>
        </div>
        <div style={{ display: 'flex', gap: 8, alignItems: 'center' }}>
          <div className="segmented" role="group" aria-label="History view">
            <button
              type="button"
              className={`segmented-btn${tab === 'all' ? ' active' : ''}`}
              onClick={() => setTab('all')}
            >
              All ({history.length + playlistHistory.length})
            </button>
            <button
              type="button"
              className={`segmented-btn${tab === 'playlists' ? ' active' : ''}`}
              onClick={() => setTab('playlists')}
            >
              Playlists ({playlistHistory.length})
            </button>
            <button
              type="button"
              className={`segmented-btn${tab === 'videos' ? ' active' : ''}`}
              onClick={() => setTab('videos')}
            >
              Videos ({history.length})
            </button>
          </div>
          {tab !== 'playlists' && (
            <button
              type="button"
              className="btn btn-secondary btn-sm"
              disabled={history.length === 0}
              onClick={onClearHistory}
            >
              Clear Videos
            </button>
          )}
          {tab !== 'videos' && (
            <button
              type="button"
              className="btn btn-secondary btn-sm"
              disabled={playlistHistory.length === 0}
              onClick={onClearPlaylistHistory}
            >
              Clear Playlists
            </button>
          )}
        </div>
      </div>

      <div className="toolbar">
        <div className="filter-pills">
          {['all', 'completed', 'failed'].map((status) => (
            <button
              key={status}
              type="button"
              className={`filter-pill${statusFilter === status ? ' active' : ''}`}
              onClick={() => setStatusFilter(status)}
            >
              {status.charAt(0).toUpperCase() + status.slice(1)}
            </button>
          ))}
        </div>
        <input
          type="text"
          className="text-input"
          style={{ width: 260, height: 34 }}
          placeholder="Search history..."
          value={search}
          onChange={(e) => setSearch(e.target.value)}
        />
      </div>

      {/* Playlist History */}
      {(tab === 'all' || tab === 'playlists') && (
        <div className="queue-list">
          {filteredPlaylists.length === 0 ? (
            tab === 'playlists' && (
              <div className="card empty-state">No playlist history entries found.</div>
            )
          ) : (
            filteredPlaylists.map((pl) => {
              const isExpanded = expandedIds.has(pl.id);
              const failedOrSkipped = (pl.items || []).filter(
                (it) => it.status === 'failed' || it.status === 'skipped'
              );
              const statusBadgeClass =
                pl.status === 'completed'
                  ? 'badge-success'
                  : pl.status === 'completed_with_errors'
                  ? 'badge-warning'
                  : 'badge-error';
              const statusLabel =
                pl.status === 'completed'
                  ? 'Completed'
                  : pl.status === 'completed_with_errors'
                  ? 'Completed with errors'
                  : 'Failed';

              return (
                <div key={pl.id} className="card playlist-history-card">
                  <div className="history-row">
                    <div className="history-info">
                      <div className="history-title">
                        <span className="badge badge-info" style={{ marginRight: 8 }}>
                          Playlist
                        </span>
                        {pl.title}
                      </div>
                      <div className="history-meta">
                        <span className={`badge ${statusBadgeClass}`}>{statusLabel}</span>
                        <span>
                          {pl.downloadedVideos}/{pl.totalVideos} downloaded
                        </span>
                        {pl.failedVideos > 0 && (
                          <span className="queue-error-inline">{pl.failedVideos} failed</span>
                        )}
                        {pl.skippedVideos > 0 && <span>{pl.skippedVideos} skipped</span>}
                        <span>
                          {pl.quality} · {pl.format}
                        </span>
                        <span>{pl.createdAt}</span>
                        <span>{pl.saveDir}</span>
                      </div>
                    </div>
                    <div className="history-actions">
                      {failedOrSkipped.length > 0 && (
                        <button
                          type="button"
                          className="btn btn-secondary btn-sm"
                          onClick={() => toggleExpand(pl.id)}
                        >
                          {isExpanded ? 'Hide Details' : `Details (${failedOrSkipped.length})`}
                        </button>
                      )}
                      {pl.failedVideos > 0 && (
                        <button
                          type="button"
                          className="btn btn-primary btn-sm"
                          onClick={() => onRetryPlaylistHistoryFailed?.(pl.id)}
                        >
                          Retry Failed
                        </button>
                      )}
                      <button
                        type="button"
                        className="btn btn-secondary btn-sm"
                        onClick={() => onOpenFolder(pl.saveDir)}
                      >
                        Open Folder
                      </button>
                      <button
                        type="button"
                        className="btn btn-danger-outline btn-sm"
                        onClick={() => onRemovePlaylistHistoryItem?.(pl.id)}
                      >
                        Clear
                      </button>
                    </div>
                  </div>

                  {isExpanded && failedOrSkipped.length > 0 && (
                    <div className="playlist-history-details">
                      {failedOrSkipped.map((it) => (
                        <div key={it.id} className="playlist-history-subrow">
                          <span className="playlist-entry-index">#{it.index}</span>
                          <span style={{ fontWeight: 500, flex: 1, minWidth: 0 }}>
                            {it.title}
                          </span>
                          <span
                            className={`badge ${
                              it.status === 'failed' ? 'badge-error' : 'badge-neutral'
                            }`}
                          >
                            {it.status === 'failed' ? 'Failed' : 'Skipped'}
                          </span>
                          <span style={{ fontSize: 12, color: 'var(--text-secondary)' }}>
                            {it.error || it.statusText}
                          </span>
                        </div>
                      ))}
                    </div>
                  )}
                </div>
              );
            })
          )}
        </div>
      )}

      {/* Single Video History */}
      {(tab === 'all' || tab === 'videos') && (
        <div className="queue-list">
          {filteredVideos.length === 0 ? (
            (tab === 'videos' || filteredPlaylists.length === 0) && (
              <div className="card empty-state">No history entries found.</div>
            )
          ) : (
            filteredVideos.map((item) => (
              <div key={item.id} className="card history-row">
                <div className="history-info">
                  <div className="history-title">{item.title}</div>
                  <div className="history-meta">
                    <span
                      className={`badge ${
                        item.status === 'completed' ? 'badge-success' : 'badge-error'
                      }`}
                    >
                      {item.status === 'completed' ? 'Completed' : 'Failed'}
                    </span>
                    <span>
                      {item.quality} · {item.format}
                    </span>
                    {item.fileSize && <span>{item.fileSize}</span>}
                    <span>{item.createdAt}</span>
                    <span>{item.saveDir}</span>
                  </div>
                  {item.status === 'failed' && item.error && (
                    <div className="queue-error-inline" style={{ fontSize: 12.5, marginTop: 4 }}>
                      {item.error}
                    </div>
                  )}
                </div>
                <div className="history-actions">
                  {item.status === 'completed' && item.filePath && (
                    <button
                      type="button"
                      className="btn btn-secondary btn-sm"
                      onClick={async () => {
                        try {
                          await onOpenFile(item.filePath, item.saveDir, item.title);
                        } catch (err) {
                          pushNotification?.('error', 'File Not Found', 'Video may have been deleted or moved');
                        }
                      }}
                    >
                      Open File
                    </button>
                  )}
                  {item.status === 'failed' && (
                    <button
                      type="button"
                      className="btn btn-primary btn-sm"
                      onClick={() => onRedownload(item)}
                    >
                      Download Again
                    </button>
                  )}
                  <button
                    type="button"
                    className="btn btn-danger-outline btn-sm"
                    onClick={() => onRemoveHistoryItem(item.id)}
                  >
                    Clear
                  </button>
                </div>
              </div>
            ))
          )}
        </div>
      )}
    </div>
  );
}