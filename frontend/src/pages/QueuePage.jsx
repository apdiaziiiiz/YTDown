import { useState } from 'react';
import QueueCard from '../components/QueueCard';
import PlaylistQueueCard from '../components/PlaylistQueueCard';

const FILTERS = [
  { id: 'all', label: 'All' },
  { id: 'downloading', label: 'Downloading' },
  { id: 'processing', label: 'Processing' },
  { id: 'paused', label: 'Paused' },
  { id: 'waiting', label: 'Waiting' },
  { id: 'completed', label: 'Completed' },
  { id: 'failed', label: 'Failed' },
];

export default function QueuePage({
  queue,
  playlistQueue = [],
  onPause,
  onResume,
  onCancel,
  onRetry,
  onRemove,
  onRetryAllFailed,
  onClearCompleted,
  onMovePlaylistQueueItem,
  onPausePlaylist,
  onResumePlaylist,
  onCancelPlaylist,
  onRetryPlaylistFailed,
  onPausePlaylistItem,
  onResumePlaylistItem,
  onCancelPlaylistItem,
  onRetryPlaylistItem,
  onClearCompletedPlaylists,
  onClearPlaylistQueue,
  onOpenFolder,
}) {
  const [tab, setTab] = useState(playlistQueue.length > 0 && queue.length === 0 ? 'playlists' : 'all');
  const [filter, setFilter] = useState('all');

  const filtered = queue.filter((item) => (filter === 'all' ? true : item.status === filter));
  const hasFailed = queue.some((item) => item.status === 'failed');
  const hasCompleted = queue.some((item) => item.status === 'completed');
  const hasCompletedPlaylists = playlistQueue.some(
    (pl) =>
      pl.status === 'completed' ||
      pl.status === 'completed_with_errors' ||
      pl.status === 'cancelled'
  );

  return (
    <div className="page-container">
      <div className="page-header">
        <div>
          <h1 className="page-heading">Queue</h1>
          <p className="page-subheading">
            Manage queued playlists and individual video download jobs.
          </p>
        </div>
        <div style={{ display: 'flex', gap: 8, alignItems: 'center' }}>
          <div className="segmented" role="group" aria-label="Queue view">
            <button
              type="button"
              className={`segmented-btn${tab === 'all' ? ' active' : ''}`}
              onClick={() => setTab('all')}
            >
              All ({queue.length + playlistQueue.length})
            </button>
            <button
              type="button"
              className={`segmented-btn${tab === 'playlists' ? ' active' : ''}`}
              onClick={() => setTab('playlists')}
            >
              Playlists ({playlistQueue.length})
            </button>
            <button
              type="button"
              className={`segmented-btn${tab === 'videos' ? ' active' : ''}`}
              onClick={() => setTab('videos')}
            >
              Videos ({queue.length})
            </button>
          </div>
        </div>
      </div>

      {/* Playlist Queue Section */}
      {(tab === 'all' || tab === 'playlists') && (
        <div style={{ display: 'flex', flexDirection: 'column', gap: 10 }}>
          <div className="toolbar">
            <h3 className="section-title" style={{ margin: 0 }}>
              Playlist Queue ({playlistQueue.length})
            </h3>
            <div style={{ display: 'flex', gap: 8 }}>
              <button
                type="button"
                className="btn btn-secondary btn-sm"
                disabled={!hasCompletedPlaylists}
                onClick={onClearCompletedPlaylists}
              >
                Clear Completed Playlists
              </button>
              <button
                type="button"
                className="btn btn-danger-outline btn-sm"
                disabled={playlistQueue.length === 0}
                onClick={onClearPlaylistQueue}
              >
                Clear Playlist Queue
              </button>
            </div>
          </div>

          {playlistQueue.length === 0 ? (
            tab === 'playlists' && (
              <div className="card empty-state">
                No playlists in queue. Paste a playlist URL on the Download page to begin.
              </div>
            )
          ) : (
            <div className="queue-list">
              {playlistQueue.map((pl, idx) => (
                <PlaylistQueueCard
                  key={pl.id}
                  playlist={pl}
                  isFirst={idx === 0}
                  isLast={idx === playlistQueue.length - 1}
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
          )}
        </div>
      )}

      {/* Individual Videos Queue Section */}
      {(tab === 'all' || tab === 'videos') && (
        <div style={{ display: 'flex', flexDirection: 'column', gap: 10 }}>
          <div className="toolbar">
            <h3 className="section-title" style={{ margin: 0 }}>
              Individual Videos ({queue.length})
            </h3>
            <div style={{ display: 'flex', gap: 8 }}>
              <button
                type="button"
                className="btn btn-secondary btn-sm"
                disabled={!hasFailed}
                onClick={onRetryAllFailed}
              >
                Retry Failed
              </button>
              <button
                type="button"
                className="btn btn-secondary btn-sm"
                disabled={!hasCompleted}
                onClick={onClearCompleted}
              >
                Clear Completed
              </button>
            </div>
          </div>

          <div className="toolbar">
            <div className="filter-pills">
              {FILTERS.map((f) => {
                const count =
                  f.id === 'all' ? queue.length : queue.filter((q) => q.status === f.id).length;
                return (
                  <button
                    key={f.id}
                    type="button"
                    className={`filter-pill${filter === f.id ? ' active' : ''}`}
                    onClick={() => setFilter(f.id)}
                  >
                    {f.label} ({count})
                  </button>
                );
              })}
            </div>
          </div>

          <div className="queue-list">
            {filtered.length === 0 ? (
              <div className="card empty-state">No downloads match the selected filter.</div>
            ) : (
              filtered.map((item) => (
                <QueueCard
                  key={item.id}
                  item={item}
                  onPause={onPause}
                  onResume={onResume}
                  onCancel={onCancel}
                  onRetry={onRetry}
                  onRemove={onRemove}
                  onOpenFolder={onOpenFolder}
                />
              ))
            )}
          </div>
        </div>
      )}
    </div>
  );
}
