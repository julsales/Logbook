import {useState} from 'react';
import {Icon} from './ui/Icon';
import type {IconName} from './ui/Icon';

type SidebarProps = {
  activeView?: 'notes' | 'review' | 'quiz' | 'chat' | 'settings';
  notesOpen?: boolean;
  onToggleNotes?: () => void;
  onChat?: () => void;
  onStudy?: () => void;
  onImports?: () => void;
  onSettings?: () => void;
};

type RailItem = {
  label: string;
  icon: IconName;
  current: boolean;
  expanded?: boolean;
  bottom?: boolean;
  onClick?: () => void;
};

/** The left rail: icons only, or icons with labels when expanded. */
export function Sidebar({
  activeView = 'notes',
  notesOpen = false,
  onToggleNotes,
  onChat,
  onStudy,
  onImports,
  onSettings,
}: SidebarProps) {
  const [expanded, setExpanded] = useState(false);
  const items: RailItem[] = [
    {
      label: 'Notes',
      icon: 'note',
      current: activeView === 'notes',
      expanded: activeView === 'notes' ? notesOpen : undefined,
      onClick: onToggleNotes,
    },
    {label: 'Chat', icon: 'chat', current: activeView === 'chat', onClick: onChat},
    {label: 'Study', icon: 'study', current: activeView === 'review' || activeView === 'quiz', onClick: onStudy},
    {label: 'Import', icon: 'download', current: false, onClick: onImports},
    {label: 'Settings', icon: 'settings', current: activeView === 'settings', bottom: true, onClick: onSettings},
  ];

  return (
    <nav className="lb-rail" aria-label="Main" data-expanded={expanded}>
      <button
        className="lb-rb lb-rtg"
        type="button"
        aria-label={expanded ? 'Collapse menu' : 'Expand menu'}
        aria-expanded={expanded}
        title={expanded ? 'Collapse menu' : 'Expand menu'}
        onClick={() => setExpanded((open) => !open)}
      >
        <Icon name="chevronRight" />
      </button>
      {items.map((item) => (
        <button
          className={`lb-rb${item.bottom ? ' sp' : ''}`}
          type="button"
          key={item.label}
          aria-label={item.label}
          aria-expanded={item.expanded}
          aria-current={item.current ? 'page' : undefined}
          title={item.label}
          onClick={item.onClick}
        >
          <Icon name={item.icon} />
          <span className="lb-rbl" aria-hidden="true">
            {item.label}
          </span>
        </button>
      ))}
    </nav>
  );
}
