import { useState } from 'react';

function ToolCard({ tool, description }) {
  return (
    <div className="card">
      <div className="tool-card-header">
        <div>
          <div className="tool-name">{tool?.name}</div>
          <div className="settings-hint">{description}</div>
        </div>
        <span className={`badge ${tool?.available ? 'badge-success' : 'badge-error'}`}>
          <span className={`status-dot ${tool?.available ? 'ok' : 'missing'}`} />
          {tool?.available ? 'Available' : 'Missing'}
        </span>
      </div>

      <div className="tool-detail-row">
        <span className="tool-detail-key">Version</span>
        <span className="tool-detail-val">{tool?.version || '—'}</span>
      </div>
      <div className="tool-detail-row">
        <span className="tool-detail-key">Executable Path</span>
        <span className="tool-detail-val">{tool?.path || 'Not found'}</span>
      </div>
      {tool?.error && (
        <div className="tool-detail-row">
          <span className="tool-detail-key">Details</span>
          <span className="tool-detail-val" style={{ color: 'var(--accent-red)' }}>
            {tool.error}
          </span>
        </div>
      )}
    </div>
  );
}

export default function ToolsPage({
  tools,
  onRefreshTools,
  onCheckUpdates,
  onNavigateSettings,
}) {
  const [refreshing, setRefreshing] = useState(false);
  const [checkingUpdate, setCheckingUpdate] = useState(false);
  const [updateInfo, setUpdateInfo] = useState(null);

  const handleRefresh = async () => {
    setRefreshing(true);
    try {
      await onRefreshTools();
    } catch (err) {
      setUpdateInfo({ name: 'Tools', error: err?.message || 'Failed to refresh tool status.' });
    } finally {
      setRefreshing(false);
    }
  };

  const handleCheckUpdates = async () => {
    setCheckingUpdate(true);
    try {
      const info = await onCheckUpdates?.();
      setUpdateInfo(info);
    } catch (err) {
      setUpdateInfo({ name: 'yt-dlp', error: err?.message || 'Failed to check for updates.' });
    } finally {
      setCheckingUpdate(false);
    }
  };

  const anyMissing = !tools?.ytDlp?.available || !tools?.ffmpeg?.available;

  return (
    <div className="page-container">
      <div className="page-header">
        <div>
          <h1 className="page-heading">External Tools</h1>
          <p className="page-subheading">
            Inspect availability, resolved executable paths, and check for yt-dlp updates.
          </p>
        </div>
        <div style={{ display: 'flex', gap: 8 }}>
          <button
            type="button"
            className="btn btn-secondary btn-sm"
            disabled={checkingUpdate || !tools?.ytDlp?.available}
            onClick={handleCheckUpdates}
          >
            {checkingUpdate && <span className="spinner" />}
            {checkingUpdate ? 'Checking Updates...' : 'Check for Updates'}
          </button>
          <button
            type="button"
            className="btn btn-primary btn-sm"
            disabled={refreshing}
            onClick={handleRefresh}
          >
            {refreshing && <span className="spinner" />}
            {refreshing ? 'Checking...' : 'Refresh Status'}
          </button>
        </div>
      </div>

      {updateInfo && (
        <div className={`toast${updateInfo.error ? ' error' : ''}`}>
          {updateInfo.error
            ? updateInfo.error
            : updateInfo.updateAvailable
            ? `Newer yt-dlp version available: ${updateInfo.latestVersion} (current: ${updateInfo.currentVersion}). Run "winget upgrade yt-dlp" to update.`
            : `yt-dlp is up to date (${updateInfo.currentVersion || updateInfo.latestVersion}).`}
        </div>
      )}

      <div className="tools-grid">
        <ToolCard
          tool={tools?.ytDlp}
          description="Core media extractor and downloader engine"
        />
        <ToolCard
          tool={tools?.ffmpeg}
          description="Audio/video stream merging and format conversion"
        />
      </div>

      {anyMissing && (
        <div className="card">
          <div style={{ fontWeight: 600, marginBottom: 6 }}>Tool Not Detected</div>
          <p className="settings-hint" style={{ margin: '0 0 12px' }}>
            Make sure the missing binary is installed and available on your system PATH, or
            specify a custom executable path in Settings.
          </p>
          <button type="button" className="btn btn-secondary btn-sm" onClick={onNavigateSettings}>
            Open Settings
          </button>
        </div>
      )}
    </div>
  );
}
