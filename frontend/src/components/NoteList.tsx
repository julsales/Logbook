import {useEffect, useRef, useState} from 'react';
import {List} from 'react-window';
import {iconButton, scrollArea} from './classes';
import type {NoteSummary} from './types';

type NoteListProps = {
  open: boolean;
  notes: NoteSummary[];
  searchText: string;
  sourceFilter: string;
  onClose: () => void;
  onCreateNote: () => void;
  onOpenNote: (id: number) => void;
  onSearchChange: (text: string) => void;
  onSourceFilterChange: (filter: string) => void;
};

const chip = 'inline-flex cursor-pointer items-center gap-1 rounded-[4px] border border-[var(--border)] bg-[var(--elevated)] px-2 py-1 text-[0.6875rem] font-semibold uppercase tracking-[0.06em] text-[var(--text-secondary)] transition hover:border-[var(--warning)]';
const chipActive = 'bg-[var(--warning)] text-[var(--ink-primary)] border-[var(--warning)]';

const SOURCE_FILTERS = [
  {value: 'all', label: 'All'},
  {value: 'manual', label: 'Manual'},
  {value: 'markdown', label: 'Markdown'},
  {value: 'obsidian', label: 'Obsidian'},
  {value: 'txt', label: 'TXT'},
];

export function NoteList({open, notes, searchText, sourceFilter, onClose, onCreateNote, onOpenNote, onSearchChange, onSourceFilterChange}: NoteListProps) {
  const [filterOpen, setFilterOpen] = useState(false);
  const asideRef = useRef<HTMLElement>(null);
  const activeFilter = SOURCE_FILTERS.find((filter) => filter.value === sourceFilter) ?? SOURCE_FILTERS[0];

  useEffect(() => {
    const aside = asideRef.current;
    if (!aside) return;
    if (open) aside.removeAttribute('inert');
    else aside.setAttribute('inert', '');
  }, [open]);

  function selectSourceFilter(value: string) {
    onSourceFilterChange(value);
    setFilterOpen(false);
  }

  return (
    <>
      <div
        className={`absolute inset-0 z-[39] transition-opacity ${open ? 'pointer-events-auto opacity-100' : 'pointer-events-none opacity-0'}`}
        style={{background: 'rgba(0,0,0,0.25)'}}
        aria-hidden="true"
        onClick={onClose}
      />
      <aside
        ref={asideRef}
        className={`absolute top-0 left-0 bottom-0 z-40 flex w-[260px] flex-col border-r border-[var(--border)] bg-[var(--bg)] shadow-[4px_0_24px_rgba(0,0,0,0.12),1px_0_4px_rgba(0,0,0,0.06)] transition-transform duration-300 ${open ? 'translate-x-0' : '-translate-x-full'}`}
        aria-label="Note list"
        aria-hidden={open ? undefined : true}
      >
        <div className="flex items-center justify-between border-b border-[var(--border)] p-4">
          <h2 className="m-0 text-[0.9375rem] font-semibold tracking-[0.01em] text-[var(--text-secondary)]">Notes</h2>
          <div className="flex items-center gap-1">
            <button
              className={iconButton}
              type="button"
              title="New note"
              aria-label="New note"
              onClick={() => { onCreateNote(); }}
            >
              +
            </button>
            <button
              className="inline-flex h-7 w-7 items-center justify-center rounded-[4px] border-0 bg-transparent text-[var(--text-muted)] transition hover:bg-[var(--elevated)] hover:text-[var(--danger)]"
              type="button"
              title="Close notes panel"
              aria-label="Close notes panel"
              onClick={onClose}
            >
              ×
            </button>
          </div>
        </div>

        <div className="px-4 py-2">
          <input
            className="w-full rounded-[6px] border border-[var(--border)] bg-[var(--surface)] py-1.5 pr-4 pl-7 text-[0.8125rem] text-[var(--text)] outline-none placeholder:italic placeholder:text-[var(--text-muted)] focus:border-[var(--warning)]"
            type="search"
            placeholder="Filter notes..."
            value={searchText}
            onChange={(event) => onSearchChange(event.target.value)}
          />
        </div>

        <div className="relative px-4 pb-2" aria-label="Note filters">
          <button
            className={`${chip} w-full justify-between`}
            type="button"
            aria-haspopup="menu"
            aria-expanded={filterOpen}
            onClick={() => setFilterOpen((current) => !current)}
          >
            <span>Filter: {activeFilter.label}</span>
            <span aria-hidden="true">⌄</span>
          </button>
          {filterOpen ? (
            <div className="absolute left-4 right-4 top-[calc(100%-0.25rem)] z-50 flex flex-col gap-0.5 rounded-[6px] border border-[var(--border)] bg-[var(--surface)] p-1 shadow-[var(--shadow-2)]" role="menu">
              {SOURCE_FILTERS.map((filter) => (
                <button
                  className={`${chip} w-full justify-between text-left ${sourceFilter === filter.value ? chipActive : ''}`}
                  key={filter.value}
                  role="menuitem"
                  type="button"
                  onClick={() => selectSourceFilter(filter.value)}
                >
                  {filter.label}
                </button>
              ))}
            </div>
          ) : null}
        </div>

        <div className="flex-1 min-h-0 overflow-hidden">
          {notes.length === 0 ? <EmptyNoteList /> : <NoteCards notes={notes} onOpenNote={onOpenNote} />}
        </div>
      </aside>
    </>
  );
}

function EmptyNoteList() {
  return (
    <div className="flex min-h-[220px] flex-col items-center justify-center gap-2 rounded-[6px] border border-dashed border-[var(--border)] p-6 text-center text-[var(--text-muted)]">
      <strong className="text-sm text-[var(--text-secondary)]">No notes yet</strong>
      <span className="max-w-[220px] text-[0.8125rem] leading-snug">Create a note or import an Obsidian vault to populate this workspace.</span>
    </div>
  );
}

const ROW_HEIGHT = 72;

function NoteCards({notes, onOpenNote}: Pick<NoteListProps, 'notes' | 'onOpenNote'>) {
  const rows = notes.map((note) => ({folder: folderName(note.sourcePath), note}));

  return (
    <List<NoteRowProps>
      rowComponent={NoteRow}
      rowCount={rows.length}
      rowHeight={ROW_HEIGHT}
      rowProps={{rows, onOpenNote}}
      style={{height: '100%', width: '100%', overflowX: 'hidden'}}
      className={scrollArea}
    />
  );
}

type NoteRowProps = {rows: {folder: string; note: NoteSummary}[]; onOpenNote: (id: number) => void};

function NoteRow({index, style, rows, onOpenNote}: NoteRowProps & {index: number; style: React.CSSProperties}) {
  const {folder, note} = rows[index];
  return (
    <div style={style} className="box-border px-2">
      <button
        className="group mb-1.5 w-full overflow-hidden rounded-[4px] border border-transparent bg-transparent px-2.5 py-2 text-left text-[var(--text)] transition hover:border-[var(--border)] hover:bg-[var(--surface)] hover:shadow-[var(--shadow-1)]"
        type="button"
        onClick={() => onOpenNote(note.id)}
      >
        <span className="flex min-w-0 items-center gap-1.5">
          <span className="h-1.5 w-1.5 shrink-0 rounded-full bg-[var(--text-muted)] opacity-50 transition group-hover:bg-[var(--warning)] group-hover:opacity-100" aria-hidden="true" />
          <span className="block min-w-0 flex-1 overflow-hidden text-ellipsis whitespace-nowrap text-[0.8125rem] font-semibold leading-snug">{note.title}</span>
        </span>
        <span className="mt-0.5 block overflow-hidden text-ellipsis whitespace-nowrap pl-3 text-[0.7rem] leading-snug text-[var(--text-secondary)]">{note.preview}</span>
        <span className="mt-1 flex min-w-0 gap-1 pl-3 text-[0.625rem] font-semibold uppercase tracking-[0.06em] text-[var(--text-muted)]">
          {folder ? (
            <>
              <span className="min-w-0 overflow-hidden text-ellipsis whitespace-nowrap">{folder}</span>
              <span className="shrink-0">·</span>
            </>
          ) : null}
          <span className="shrink-0">{note.source}</span>
        </span>
      </button>
    </div>
  );
}

function folderName(path: string): string {
  const parts = path.replace(/\\/g, '/').split('/');
  if (parts.length <= 1) return '';
  return parts.slice(0, -1).join(' / ');
}
