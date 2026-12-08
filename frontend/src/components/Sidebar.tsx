import {useState} from 'react';
import {useT} from '../i18n';
import {Icon} from './ui/Icon';
import type {IconName} from './ui/Icon';
import type {AppView} from './types';

type SidebarProps = {
  activeView?: AppView;
  notesOpen?: boolean;
  /** A dot while an import runs, a check when it ended and nobody looked. */
  importBadge?: 'none' | 'running' | 'finished';
  /** The Import button's name; it carries the count while the badge shows. */
  importLabel?: string;
  onToday?: () => void;
  onToggleNotes?: () => void;
  onChat?: () => void;
  onStudy?: () => void;
  onImports?: () => void;
  onTrash?: () => void;
  onSettings?: () => void;
};

type RailItem = {
  label: string;
  /** The accessible name, when it says more than the label. */
  name?: string;
  icon: IconName;
  badge?: 'none' | 'running' | 'finished';
  current: boolean;
  expanded?: boolean;
  bottom?: boolean;
  onClick?: () => void;
};

/** The left rail: icons only, or icons with labels when expanded. */
export function Sidebar({
  activeView = 'today',
  notesOpen = false,
  importBadge = 'none',
  importLabel,
  onToday,
  onToggleNotes,
  onChat,
  onStudy,
  onImports,
  onTrash,
  onSettings,
}: SidebarProps) {
  const t = useT();
  const [expanded, setExpanded] = useState(false);
  const inNotes = activeView === 'notes' || activeView === 'notebooks' || activeView === 'notebook';
  const items: RailItem[] = [
    {label: t('shell.today'), icon: 'home', current: activeView === 'today', onClick: onToday},
    {label: t('shell.notes'), icon: 'note', current: inNotes, expanded: notesOpen, onClick: onToggleNotes},
    {label: t('shell.chat'), icon: 'chat', current: activeView === 'chat', onClick: onChat},
    {
      label: t('shell.study'),
      icon: 'study',
      current: activeView === 'study' || activeView === 'review' || activeView === 'quiz',
      onClick: onStudy,
    },
    {
      label: t('shell.import'),
      name: importLabel ?? t('shell.import'),
      icon: 'download',
      current: false,
      badge: importBadge,
      onClick: onImports,
    },
    // Trash and Settings sit at the end of the rail; the first of them takes the gap.
    {label: t('shell.trash'), icon: 'trash', current: activeView === 'trash', bottom: true, onClick: onTrash},
    {label: t('shell.settings'), icon: 'settings', current: activeView === 'settings', onClick: onSettings},
  ];

  return (
    <nav className="lb-rail" aria-label={t('shell.railMain')} data-expanded={expanded}>
      <button
        className="lb-rb lb-rtg"
        type="button"
        aria-label={expanded ? t('shell.collapseMenu') : t('shell.expandMenu')}
        aria-expanded={expanded}
        title={expanded ? t('shell.collapseMenu') : t('shell.expandMenu')}
        onClick={() => setExpanded((open) => !open)}
      >
        <Icon name="chevronRight" />
      </button>
      {items.map((item) => (
        <button
          className={`lb-rb${item.bottom ? ' sp' : ''}`}
          type="button"
          key={item.label}
          aria-label={item.name ?? item.label}
          aria-expanded={item.expanded}
          aria-current={item.current ? 'page' : undefined}
          title={item.name ?? item.label}
          onClick={item.onClick}
        >
          <Icon name={item.icon} />
          <span className="lb-rbl" aria-hidden="true">
            {item.label}
          </span>
          {item.badge === 'running' ? <span className="lb-rbadge" aria-hidden="true" /> : null}
          {item.badge === 'finished' ? (
            <span className="lb-rbadge ok" aria-hidden="true">
              <Icon name="check" small />
            </span>
          ) : null}
        </button>
      ))}
    </nav>
  );
}
