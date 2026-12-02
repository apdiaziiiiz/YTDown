import { useState } from 'react';
import QueueCard from '../components/QueueCard';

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
  onPause,
  onResume,
  onCancel,
  onRetry,
  onRemove,
  onRetryAllFailed,
  onClearCompleted,
  onOpenFolder,
}) {
  const [filter, setFilter] = useState('all');

  const filtered = queue.filter((item) => (filter === 'all' ? true : item.status === filter));
  const hasFailed = queue.some((item) => item.status === 'failed');
  const hasCompleted = queue.some((item) => item.status === 'completed');

  return (
    <div className="page-container">
      <div className="page-header">
        <div>
          <h1 className="page-heading">Queue</h1>
          <p className="page-subheading">
            Manage active, processing, waiting, and failed download jobs.
          </p>
        </div>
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
  );
}
