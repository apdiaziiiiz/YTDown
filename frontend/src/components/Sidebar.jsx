const NAV_ITEMS = [
  { id: 'download', label: 'Download' },
  { id: 'queue', label: 'Queue' },
  { id: 'history', label: 'History' },
  { id: 'settings', label: 'Settings' },
  { id: 'tools', label: 'Tools' },
];

export default function Sidebar({ activePage, onNavigate, queueCount }) {
  return (
    <aside className="sidebar" aria-label="Primary navigation">
      {NAV_ITEMS.map((item) => {
        const isActive = activePage === item.id;
        return (
          <button
            key={item.id}
            type="button"
            className={`nav-item${isActive ? ' active' : ''}`}
            onClick={() => onNavigate(item.id)}
          >
            <span>{item.label}</span>
            {item.id === 'queue' && queueCount > 0 && (
              <span className="nav-badge">{queueCount}</span>
            )}
          </button>
        );
      })}
    </aside>
  );
}
