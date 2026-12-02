import { useState } from 'react';

export default function HistoryPage({
  history,
  onOpenFile,
  onOpenFolder,
  onRemoveHistoryItem,
  onClearHistory,
  onRedownload,
}) {
  const [search, setSearch] = useState('');
  const [statusFilter, setStatusFilter] = useState('all');

  const filtered = history.filter((item) => {
    const matchesStatus = statusFilter === 'all' || item.status === statusFilter;
    const q = search.trim().toLowerCase();
    const matchesSearch =
      !q ||
      item.title.toLowerCase().includes(q) ||
      item.format.toLowerCase().includes(q) ||
      item.saveDir.toLowerCase().includes(q);
    return matchesStatus && matchesSearch;
  });

  return (
    <div className="page-container">
      <div className="page-header">
        <div>
          <h1 className="page-heading">History</h1>
          <p className="page-subheading">
            Completed and failed downloads with quick file and folder access.
          </p>
        </div>
        <button
          type="button"
          className="btn btn-secondary btn-sm"
          disabled={history.length === 0}
          onClick={onClearHistory}
        >
          Clear History
        </button>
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

      <div className="queue-list">
        {filtered.length === 0 ? (
          <div className="card empty-state">No history entries found.</div>
        ) : (
          filtered.map((item) => (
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
                    onClick={() => onOpenFile(item.filePath)}
                  >
                    Open File
                  </button>
                )}
                <button
                  type="button"
                  className="btn btn-secondary btn-sm"
                  onClick={() => onOpenFolder(item.saveDir)}
                >
                  Open Folder
                </button>
                <button
                  type="button"
                  className="btn btn-primary btn-sm"
                  onClick={() => onRedownload(item)}
                >
                  Download Again
                </button>
                <button
                  type="button"
                  className="btn btn-danger-outline btn-sm"
                  onClick={() => onRemoveHistoryItem(item.id)}
                >
                  Remove
                </button>
              </div>
            </div>
          ))
        )}
      </div>
    </div>
  );
}
