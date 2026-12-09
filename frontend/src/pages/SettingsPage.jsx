import { useEffect, useState } from 'react';

export default function SettingsPage({
  config,
  configPath,
  onSaveConfig,
  onResetConfig,
  onBrowseDir,
}) {
  const [form, setForm] = useState(config);
  const [saving, setSaving] = useState(false);
  const [notice, setNotice] = useState(null);

  useEffect(() => {
    setForm(config);
  }, [config]);

  const updateField = (key, value) => {
    setForm((prev) => ({ ...prev, [key]: value }));
  };

  const handleBrowse = async () => {
    const picked = await onBrowseDir();
    if (picked) {
      updateField('downloadDir', picked);
    }
  };

  const handleSave = async (e) => {
    e.preventDefault();
    setSaving(true);
    setNotice(null);
    try {
      await onSaveConfig({
        ...form,
        maxConcurrentDownloads: Math.min(5, Math.max(1, Number(form.maxConcurrentDownloads) || 2)),
        historyRetention: form.historyRetention !== undefined && form.historyRetention !== '' ? Number(form.historyRetention) : 0,
      });
      setNotice({ type: 'success', text: 'Settings saved and tool paths verified.' });
    } catch (err) {
      setNotice({ type: 'error', text: String(err) });
    } finally {
      setSaving(false);
    }
  };

  const handleReset = async () => {
    setSaving(true);
    setNotice(null);
    try {
      await onResetConfig();
      setNotice({ type: 'success', text: 'Settings restored to defaults.' });
    } catch (err) {
      setNotice({ type: 'error', text: String(err) });
    } finally {
      setSaving(false);
    }
  };

  if (!form) return null;

  return (
    <div className="page-container">
      <div className="page-header">
        <div>
          <h1 className="page-heading">Settings</h1>
          <p className="page-subheading">
            Configure default download options, appearance, and external tool paths.
          </p>
        </div>
      </div>

      {notice && (
        <div className={`toast${notice.type === 'error' ? ' error' : ''}`}>
          {notice.text}
        </div>
      )}

      <form className="card" onSubmit={handleSave}>
        <div className="settings-grid">
          <div className="settings-field full">
            <label className="settings-label" htmlFor="cfg-download-dir">
              Default Download Directory
            </label>
            <div className="save-to-wrap">
              <input
                id="cfg-download-dir"
                type="text"
                className="text-input"
                value={form.downloadDir || ''}
                onChange={(e) => updateField('downloadDir', e.target.value)}
              />
              <button type="button" className="btn btn-secondary" onClick={handleBrowse}>
                Browse
              </button>
            </div>
          </div>

          <div className="settings-field">
            <label className="settings-label" htmlFor="cfg-mode">
              Default Mode
            </label>
            <select
              id="cfg-mode"
              className="select-input"
              value={form.defaultMode || 'video'}
              onChange={(e) => updateField('defaultMode', e.target.value)}
            >
              <option value="video">Video</option>
              <option value="audio">Audio only</option>
            </select>
          </div>

          <div className="settings-field">
            <label className="settings-label" htmlFor="cfg-quality">
              Default Quality
            </label>
            <select
              id="cfg-quality"
              className="select-input"
              value={form.defaultQuality || 'Best available'}
              onChange={(e) => updateField('defaultQuality', e.target.value)}
            >
              <option value="Best available">Best available</option>
              <option value="1080p">1080p</option>
              <option value="720p">720p</option>
              <option value="480p">480p</option>
              <option value="360p">360p</option>
            </select>
          </div>

          <div className="settings-field">
            <label className="settings-label" htmlFor="cfg-vfmt">
              Default Video Format
            </label>
            <select
              id="cfg-vfmt"
              className="select-input"
              value={form.defaultVideoFormat || 'MP4'}
              onChange={(e) => updateField('defaultVideoFormat', e.target.value)}
            >
              <option value="MP4">MP4</option>
              <option value="MKV">MKV</option>
              <option value="WEBM">WEBM</option>
            </select>
          </div>

          <div className="settings-field">
            <label className="settings-label" htmlFor="cfg-afmt">
              Default Audio Format
            </label>
            <select
              id="cfg-afmt"
              className="select-input"
              value={form.defaultAudioFormat || 'MP3'}
              onChange={(e) => updateField('defaultAudioFormat', e.target.value)}
            >
              <option value="MP3">MP3</option>
              <option value="M4A">M4A</option>
              <option value="WAV">WAV</option>
              <option value="FLAC">FLAC</option>
            </select>
          </div>

          <div className="settings-field">
            <label className="settings-label" htmlFor="cfg-concurrent">
              Max Simultaneous Downloads (1–5)
            </label>
            <input
              id="cfg-concurrent"
              type="number"
              min="1"
              max="5"
              className="text-input"
              value={form.maxConcurrentDownloads ?? 2}
              onChange={(e) => updateField('maxConcurrentDownloads', e.target.value)}
            />
          </div>

          <div className="settings-field">
            <label className="settings-label" htmlFor="cfg-theme">
              Appearance Theme
            </label>
            <select
              id="cfg-theme"
              className="select-input"
              value={form.theme || 'light'}
              onChange={(e) => updateField('theme', e.target.value)}
            >
              <option value="light">Light</option>
              <option value="dark">Dark</option>
            </select>
          </div>

          <div className="settings-field">
            <label className="settings-label" htmlFor="cfg-ytdlp">
              Custom yt-dlp Path (optional)
            </label>
            <input
              id="cfg-ytdlp"
              type="text"
              className="text-input"
              placeholder="Leave empty to auto-detect from PATH"
              value={form.ytDlpPath || ''}
              onChange={(e) => updateField('ytDlpPath', e.target.value)}
            />
          </div>

          <div className="settings-field">
            <label className="settings-label" htmlFor="cfg-ffmpeg">
              Custom FFmpeg Path (optional)
            </label>
            <input
              id="cfg-ffmpeg"
              type="text"
              className="text-input"
              placeholder="Leave empty to auto-detect from PATH"
              value={form.ffmpegPath || ''}
              onChange={(e) => updateField('ffmpegPath', e.target.value)}
            />
          </div>

          <div className="settings-field full">
            <label className="checkbox-row">
              <input
                type="checkbox"
                checked={Boolean(form.checkClipboard)}
                onChange={(e) => updateField('checkClipboard', e.target.checked)}
              />
              <span className="settings-label">Detect supported video URLs from clipboard</span>
            </label>
          </div>

           <div className="settings-field">
            <label className="settings-label" htmlFor="cfg-history-retention">
              History Save Duration
            </label>
            <select
              id="cfg-history-retention"
              className="select-input"
              value={form.historyRetention !== undefined && form.historyRetention !== '' ? form.historyRetention : '0'}
              onChange={(e) => updateField('historyRetention', e.target.value)}
            >
              <option value="0">This session only</option>
              <option value="1">1 day</option>
              <option value="2">2 days</option>
              <option value="3">3 days</option>
              <option value="4">4 days</option>
              <option value="5">5 days</option>
              <option value="6">6 days</option>
              <option value="7">7 days</option>
            </select>
           </div>
        </div>

        <div
          style={{
            marginTop: 18,
            paddingTop: 14,
            borderTop: '1px solid var(--border-color)',
            display: 'flex',
            alignItems: 'center',
            justifyContent: 'space-between',
            gap: 12,
            flexWrap: 'wrap',
          }}
        >
          <span className="settings-hint">
            {configPath ? `Config file: ${configPath}` : 'Persisted via Go backend'}
          </span>
          <div style={{ display: 'flex', gap: 10 }}>
            <button
              type="button"
              className="btn btn-secondary"
              disabled={saving}
              onClick={handleReset}
            >
              Reset to Defaults
            </button>
            <button type="submit" className="btn btn-primary" disabled={saving}>
              {saving ? 'Saving...' : 'Save Settings'}
            </button>
          </div>
        </div>
      </form>
    </div>
  );
}
