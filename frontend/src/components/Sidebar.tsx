type SidebarProps = {
  activeView?: 'notes' | 'review' | 'quiz' | 'chat' | 'settings';
  notesOpen?: boolean;
  onToggleNotes?: () => void;
  onChat?: () => void;
  onStudy?: () => void;
  onImports?: () => void;
  onSettings?: () => void;
};

const navItem = 'group relative flex h-10 w-10 items-center justify-center rounded-[6px] border-0 bg-transparent text-[var(--text-secondary)] transition hover:bg-[var(--elevated)] hover:text-[var(--text)]';
const navItemActive = `${navItem} bg-[var(--elevated)] text-[var(--text)]`;
const tooltip = 'pointer-events-none absolute left-[calc(100%+8px)] top-1/2 z-50 -translate-y-1/2 rounded-[4px] border border-[var(--border)] bg-[var(--surface)] px-2 py-1 text-xs font-medium text-[var(--text)] opacity-0 shadow-[var(--shadow-1)] transition group-hover:opacity-100';

export function Sidebar({activeView = 'notes', notesOpen = false, onToggleNotes, onChat, onStudy, onImports, onSettings}: SidebarProps) {
  const studyActive = activeView === 'review' || activeView === 'quiz';
  const secondaryItems = [
    {label: 'Imports', icon: '↧', onClick: onImports},
  ];

  return (
    <nav className="flex w-14 shrink-0 flex-col items-center gap-1 border-r border-[var(--border)] bg-[var(--surface)] px-1.5 py-2" aria-label="Primary">
      <button
        className={activeView === 'notes' ? navItemActive : navItem}
        type="button"
        aria-label="Notes"
        aria-expanded={activeView === 'notes' ? notesOpen : undefined}
        aria-current={activeView === 'notes' ? 'page' : undefined}
        title="Notes"
        onClick={onToggleNotes}
      >
        <svg aria-hidden="true" className="h-5 w-5" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round">
          <path d="M14 3H7a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h10a2 2 0 0 0 2-2V8z" />
          <path d="M14 3v5h5" />
          <path d="M8 13h8" />
          <path d="M8 17h5" />
        </svg>
        <span className={tooltip}>Notes</span>
      </button>
      <button
        className={activeView === 'chat' ? navItemActive : navItem}
        type="button"
        aria-label="Chat"
        aria-current={activeView === 'chat' ? 'page' : undefined}
        title="Chat"
        onClick={onChat}
      >
        <svg aria-hidden="true" className="h-5 w-5" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round">
          <path d="M21 15a2 2 0 0 1-2 2H8l-4 4V5a2 2 0 0 1 2-2h13a2 2 0 0 1 2 2z" />
        </svg>
        <span className={tooltip}>Chat</span>
      </button>
      <button
        className={studyActive ? navItemActive : navItem}
        type="button"
        aria-label="Study"
        aria-current={studyActive ? 'page' : undefined}
        title="Study"
        onClick={onStudy}
      >
        <svg aria-hidden="true" className="h-5 w-5" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round">
          <rect x="2" y="4" width="14" height="16" rx="2" />
          <path d="M16 8h4a2 2 0 0 1 2 2v10a2 2 0 0 1-2 2H6" />
          <path d="M6 12h6" />
          <path d="M6 16h4" />
        </svg>
        <span className={tooltip}>Study</span>
      </button>
      {secondaryItems.map((item) => (
        <button className={navItem} type="button" aria-label={item.label} title={item.label} key={item.label} onClick={item.onClick}>
          <span aria-hidden="true" className="text-[1.15rem] leading-none">{item.icon}</span>
          <span className={tooltip}>{item.label}</span>
        </button>
      ))}
      <div className="flex-1" />
      <button
        className={activeView === 'settings' ? navItemActive : navItem}
        type="button"
        aria-label="Settings"
        aria-current={activeView === 'settings' ? 'page' : undefined}
        title="Settings"
        onClick={onSettings}
      >
        <span aria-hidden="true" className="text-[1.15rem] leading-none">⚙</span>
        <span className={tooltip}>Settings</span>
      </button>
    </nav>
  );
}
