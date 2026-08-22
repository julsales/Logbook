type SidebarProps = {
  activeView?: 'notes' | 'review';
  onToggleNotes?: () => void;
  onReview?: () => void;
  onImports?: () => void;
};

const navItem = 'group relative flex h-10 w-10 items-center justify-center rounded-[6px] border-0 bg-transparent text-[var(--text-secondary)] transition hover:bg-[var(--elevated)] hover:text-[var(--text)]';
const navItemActive = `${navItem} bg-[var(--elevated)] text-[var(--text)]`;
const tooltip = 'pointer-events-none absolute left-[calc(100%+8px)] top-1/2 z-50 -translate-y-1/2 rounded-[4px] border border-[var(--border)] bg-[var(--surface)] px-2 py-1 text-xs font-medium text-[var(--text)] opacity-0 shadow-[var(--shadow-1)] transition group-hover:opacity-100';

export function Sidebar({activeView = 'notes', onToggleNotes, onReview, onImports}: SidebarProps) {
  const secondaryItems = [
    {label: 'Imports', icon: '↧', onClick: onImports},
  ];

  return (
    <nav className="flex w-14 shrink-0 flex-col items-center gap-1 border-r border-[var(--border)] bg-[var(--surface)] px-1.5 py-2" aria-label="Primary">
      <button
        className={activeView === 'notes' ? navItemActive : navItem}
        type="button"
        aria-label="Notes"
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
        className={activeView === 'review' ? navItemActive : navItem}
        type="button"
        aria-label="Review"
        title="Review"
        onClick={onReview}
      >
        <svg aria-hidden="true" className="h-5 w-5" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round">
          <rect x="3" y="5" width="18" height="14" rx="2" />
          <path d="M7 9h10" />
          <path d="M7 13h6" />
        </svg>
        <span className={tooltip}>Review</span>
      </button>
      {secondaryItems.map((item) => (
        <button className={navItem} type="button" aria-label={item.label} title={item.label} key={item.label} onClick={item.onClick}>
          <span aria-hidden="true" className="text-[1.15rem] leading-none">{item.icon}</span>
          <span className={tooltip}>{item.label}</span>
        </button>
      ))}
      <div className="flex-1" />
      <button className={navItem} type="button" aria-label="Settings" title="Settings">
        <span aria-hidden="true" className="text-[1.15rem] leading-none">⚙</span>
        <span className={tooltip}>Settings</span>
      </button>
    </nav>
  );
}
