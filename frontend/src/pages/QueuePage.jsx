import { useState } from 'react';
import QueueCard from '../components/QueueCard';
import PlaylistQueueCard from '../components/PlaylistQueueCard';

const FILTERS = [
  { id: 'active', label: 'Active' },
  { id: 'completed', label: 'Completed' },
  { id: 'failed', label: 'Failed' },
];

const ACTIVE_ITEM_STATUSES = new Set(['waiting', 'downloading', 'processing', 'paused']);
const ACTIVE_PLAYLIST_STATUSES = new Set(['waiting', 'downloading', 'paused']);
const COMPLETED_PLAYLIST_STATUSES = new Set(['completed', 'completed_with_errors', 'cancelled']);

function matchesItemFilter(item, filter) {
  if (filter === 'active') return ACTIVE_ITEM_STATUSES.has(item.status);
  if (filter === 'completed') return item.status === 'completed';
  if (filter === 'failed') return item.status === 'failed' || item.status === 'cancelled';
  return false;
}

function matchesPlaylistFilter(pl, filter) {
  if (filter === 'active') return ACTIVE_PLAYLIST_STATUSES.has(pl.status);
  if (filter === 'completed') return COMPLETED_PLAYLIST_STATUSES.has(pl.status);
  if (filter === 'failed') return pl.status === 'failed';
  return false;
}

export default function QueuePage({
  queue = [],
  playlistQueue = [],
  onPause,
  onResume,
  onCancel,
  onRetry,
  onRemove,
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
  onOpenFolder,
}) {
  const [filter, setFilter] = useState('active');

  const counts = {
    active:
      queue.filter((item) => matchesItemFilter(item, 'active')).length +
      playlistQueue.filter((pl) => matchesPlaylistFilter(pl, 'active')).length,
    completed:
      queue.filter((item) => matchesItemFilter(item, 'completed')).length +
      playlistQueue.filter((pl) => matchesPlaylistFilter(pl, 'completed')).length,
    failed:
      queue.filter((item) => matchesItemFilter(item, 'failed')).length +
      playlistQueue.filter((pl) => matchesPlaylistFilter(pl, 'failed')).length,
  };

  const filteredPlaylists = playlistQueue.filter((pl) => matchesPlaylistFilter(pl, filter));
  const filteredItems = queue.filter((item) => matchesItemFilter(item, filter));
  const hasCompleted = counts.completed > 0;

  const handleClearCompleted = () => {
    onClearCompleted?.();
    onClearCompletedPlaylists?.();
  };

  const emptyMessages = {
    active: 'No active downloads.',
    completed: 'No completed downloads.',
    failed: 'No failed downloads.',
  };

  return (
    <div className="page-container">
      <div className="page-header">
        <div>
          <h1 className="page-heading">Queue</h1>
          <p className="page-subheading">Monitor and control your downloads.</p>
        </div>
      </div>

      <div className="toolbar">
        <div className="filter-pills" role="group" aria-label="Download status filters">
          {FILTERS.map((f) => (
            <button
              key={f.id}
              type="button"
              className={`filter-pill${filter === f.id ? ' active' : ''}`}
              onClick={() => setFilter(f.id)}
            >
              {f.label} ({counts[f.id]})
            </button>
          ))}
        </div>

        <button
          type="button"
          className="btn btn-secondary btn-sm"
          disabled={!hasCompleted}
          onClick={handleClearCompleted}
        >
          Clear Completed
        </button>
      </div>

      <div className="queue-list">
        {filteredPlaylists.length === 0 && filteredItems.length === 0 ? (
          <div className="card empty-state">{emptyMessages[filter]}</div>
        ) : (
          <>
            {filteredPlaylists.map((pl, idx) => (
              <PlaylistQueueCard
                key={pl.id}
                playlist={pl}
                isFirst={idx === 0}
                isLast={idx === filteredPlaylists.length - 1}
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

            {filteredItems.map((item) => (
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
            ))}
          </>
        )}
      </div>
    </div>
  );
}
