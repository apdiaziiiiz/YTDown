import { useEffect, useState } from 'react';
import {
  windowMinimise,
  windowToggleMaximise,
  windowIsMaximised,
  windowClose,
} from '../services/wailsBridge';

export default function WindowControls({ onClose }) {
  const [maximized, setMaximized] = useState(false);

  const syncMaximized = async () => {
    const state = await windowIsMaximised();
    setMaximized(Boolean(state));
  };

  useEffect(() => {
    syncMaximized();
    window.addEventListener('resize', syncMaximized);
    return () => window.removeEventListener('resize', syncMaximized);
  }, []);

  const handleToggleMaximise = async () => {
    windowToggleMaximise();
    setTimeout(syncMaximized, 60);
  };

  return (
    <div className="window-controls" aria-label="Window controls">
      <button
        type="button"
        className="win-btn"
        onClick={windowMinimise}
        title="Minimize"
        aria-label="Minimize window"
      >
        <svg width="10" height="10" viewBox="0 0 10 10" fill="none">
          <line x1="1" y1="5" x2="9" y2="5" stroke="currentColor" strokeWidth="1.2" />
        </svg>
      </button>

      <button
        type="button"
        className="win-btn"
        onClick={handleToggleMaximise}
        title={maximized ? 'Restore' : 'Maximize'}
        aria-label={maximized ? 'Restore window' : 'Maximize window'}
      >
        {maximized ? (
          <svg width="10" height="10" viewBox="0 0 10 10" fill="none">
            <rect x="1.5" y="3" width="5.5" height="5.5" stroke="currentColor" strokeWidth="1.1" />
            <path d="M3.5 3V1.5H8.5V6.5H7" stroke="currentColor" strokeWidth="1.1" />
          </svg>
        ) : (
          <svg width="10" height="10" viewBox="0 0 10 10" fill="none">
            <rect x="1.5" y="1.5" width="7" height="7" stroke="currentColor" strokeWidth="1.1" />
          </svg>
        )}
      </button>

      <button
        type="button"
        className="win-btn win-btn-close"
        onClick={() => (onClose ? onClose() : windowClose())}
        title="Close"
        aria-label="Close window"
      >
        <svg width="10" height="10" viewBox="0 0 10 10" fill="none">
          <line x1="1.5" y1="1.5" x2="8.5" y2="8.5" stroke="currentColor" strokeWidth="1.2" />
          <line x1="8.5" y1="1.5" x2="1.5" y2="8.5" stroke="currentColor" strokeWidth="1.2" />
        </svg>
      </button>
    </div>
  );
}
