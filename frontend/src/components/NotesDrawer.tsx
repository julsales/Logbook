import {useEffect, useMemo, useRef, useState} from 'react';
import {useT} from '../i18n';
import type {MessageKey} from '../i18n';
import type {Notebook} from '../lib/notebooks';
import {colorClass, notebookTitle} from '../lib/notebooks';
import {usePresence} from '../lib/usePresence';
import {NotebookIcon} from './notebooks/NotebookIcon';
import type {NoteSummary} from './types';
import {Icon} from './ui/Icon';
import {Menu} from './ui/Menu';
import {Loading, SkeletonRows} from './ui/Skeleton';

type NotesDrawerProps = {
  open: boolean;
  /** True while the notes are still being read. */
  loading?: boolean;
  /** Every note of the workspace; the drawer applies the search and filter. */
  notes: NoteSummary[];
  notebooks: Notebook[];
  activeNoteID?: number;
  searchText: string;
  sourceFilter: string;
  onClose: () => void;
  onCreateNote: () => void;
  onOpenNote: (id: number) => void;
  onSearchChange: (text: string) => void;
  onSourceFilterChange: (filter: string) => void;
  onAllNotebooks: () => void;
  onNewNotebook: () => void;
};

const SOURCE_FILTERS: {value: string; label: MessageKey}[] = [
  {value: 'all', label: 'library.sourceAll'},
  {value: 'manual', label: 'library.sourceManual'},
  {value: 'markdown', label: 'library.sourceMarkdown'},
  {value: 'obsidian', label: 'library.sourceObsidian'},
  {value: 'txt', label: 'library.sourceTxt'},
  {value: 'pdf', label: 'library.sourcePdf'},
];

type TreeSection = {name: string; notes: NoteSummary[]};
type TreeNotebook = {key: string; notebook: Notebook; notes: NoteSummary[]; sections: TreeSection[]; count: number};

const LOOSE_KEY = '\u0000loose';

function matches(note: NoteSummary, query: string, sourceFilter: string): boolean {
  if (sourceFilter !== 'all' && note.source !== sourceFilter) return false;
  if (!query) return true;
  return note.title.toLowerCase().includes(query) || note.preview.toLowerCase().includes(query);
}

/** Groups the notes that pass the filter under their notebook and section. */
function buildTree(notebooks: Notebook[], notes: NoteSummary[], query: string, sourceFilter: string): TreeNotebook[] {
  const byId = new Map(notes.filter((note) => matches(note, query, sourceFilter)).map((note) => [note.id, note]));
  const pick = (ids: number[]) =>
    ids
      .map((id) => byId.get(id))
      .filter((note): note is NoteSummary => note !== undefined)
      .sort((a, b) => a.title.localeCompare(b.title));
  const placed = new Set<number>();
  const tree = notebooks.map((notebook) => {
    const rootNotes = pick(notebook.noteIds);
    const sections = notebook.sections.map((section) => ({name: section.name, notes: pick(section.noteIds)}));
    for (const note of rootNotes) placed.add(note.id);
    for (const section of sections) for (const note of section.notes) placed.add(note.id);
    return {
      key: notebook.loose ? LOOSE_KEY : notebook.name,
      notebook,
      notes: rootNotes,
      sections,
      count: rootNotes.length + sections.reduce((total, section) => total + section.notes.length, 0),
    };
  });
  // A note the shelf does not know yet (it was just created) is a loose note.
  const unplaced = [...byId.values()].filter((note) => !placed.has(note.id));
  if (unplaced.length > 0) {
    let loose = tree.find((entry) => entry.notebook.loose);
    if (!loose) {
      loose = {
        key: LOOSE_KEY,
        notebook: {name: '', color: 'neutral', favorite: false, loose: true, noteCount: 0, noteIds: [], sections: []},
        notes: [],
        sections: [],
        count: 0,
      };
      tree.push(loose);
    }
    loose.notes = [...loose.notes, ...unplaced].sort((a, b) => a.title.localeCompare(b.title));
    loose.count += unplaced.length;
  }
  return tree;
}

/** The notes drawer: the notebooks as a tree that opens and closes. */
export function NotesDrawer({
  open,
  loading = false,
  notes,
  notebooks,
  activeNoteID,
  searchText,
  sourceFilter,
  onClose,
  onCreateNote,
  onOpenNote,
  onSearchChange,
  onSourceFilterChange,
  onAllNotebooks,
  onNewNotebook,
}: NotesDrawerProps) {
  const t = useT();
  const [toggled, setToggled] = useState<Record<string, boolean>>({});
  const query = searchText.trim().toLowerCase();
  const filtering = query !== '' || sourceFilter !== 'all';
  const tree = useMemo(() => buildTree(notebooks, notes, query, sourceFilter), [notebooks, notes, query, sourceFilter]);
  const visible = filtering ? tree.filter((entry) => entry.count > 0) : tree.filter(showWhenIdle);
  const activeKey = tree.find(
    (entry) =>
      entry.notes.some((note) => note.id === activeNoteID) ||
      entry.sections.some((section) => section.notes.some((note) => note.id === activeNoteID)),
  )?.key;
  const firstWithNotes = visible.find((entry) => entry.count > 0)?.key;
  const presence = usePresence<HTMLElement>(open);
  const onCloseRef = useRef(onClose);
  onCloseRef.current = onClose;

  // Esc closes the drawer from anywhere: focus stays on the rail button that
  // opened it. A dialog or menu on top takes the key first.
  useEffect(() => {
    if (!open) return;
    function onKeyDown(event: KeyboardEvent) {
      if (event.key !== 'Escape' || event.defaultPrevented) return;
      if (document.querySelector('[aria-modal="true"]')) return;
      onCloseRef.current();
    }
    document.addEventListener('keydown', onKeyDown);
    return () => document.removeEventListener('keydown', onKeyDown);
  }, [open]);

  function isExpanded(key: string): boolean {
    if (filtering) return true;
    if (key in toggled) return toggled[key];
    return key === (activeKey ?? firstWithNotes);
  }

  // The drawer slides out before it leaves the page; see usePresence.
  if (!presence.mounted) return null;
  const state = presence.closing ? 'closing' : 'open';

  return (
    <>
      <div
        className="lb-dscrim"
        data-state={state}
        aria-hidden="true"
        onClick={presence.closing ? undefined : onClose}
      />
      <aside
        className="lb-drawer"
        aria-label={t('common.noteList')}
        data-state={state}
        aria-hidden={presence.closing ? true : undefined}
        // On its way out it takes no click, key or focus.
        {...(presence.closing ? {inert: ''} : {})}
        ref={presence.ref}
      >
        <div className="lb-dh">
          <h2>{t('library.drawerNotes')}</h2>
          <button
            className="lb-ib"
            type="button"
            title={t('library.newNote')}
            aria-label={t('library.newNote')}
            onClick={onCreateNote}
          >
            <Icon name="plus" small />
          </button>
          <button
            className="lb-ib"
            type="button"
            title={t('common.close')}
            aria-label={t('library.closeNotesPanel')}
            onClick={onClose}
          >
            <Icon name="close" small />
          </button>
        </div>

        <div className="lb-dtools">
          <label className="lb-srch">
            <span className="lb-vh">{t('library.filterNotes')}</span>
            <Icon name="search" small />
            <input
              className="lb-in"
              type="search"
              placeholder={t('library.filterNotesPlaceholder')}
              value={searchText}
              onChange={(event) => onSearchChange(event.target.value)}
            />
          </label>
          <Menu label={t('library.filterBySource')} icon="filter" active={sourceFilter !== 'all'}>
            {(close) =>
              SOURCE_FILTERS.map((filter) => (
                <button
                  key={filter.value}
                  type="button"
                  role="menuitemradio"
                  aria-checked={sourceFilter === filter.value}
                  onClick={() => {
                    onSourceFilterChange(filter.value);
                    close();
                  }}
                >
                  {t(filter.label)}
                </button>
              ))
            }
          </Menu>
        </div>

        <div className="lb-dlist">
          {loading ? (
            <Loading label={t('library.loadingDrawer')}>
              <SkeletonRows rows={6} />
            </Loading>
          ) : notes.length === 0 ? (
            <p className="lb-lbl lb-dempty">
              <strong className="lb-tt2">{t('library.noNotesTitle')}</strong>
              <br />
              {t('library.noNotesLead')}
            </p>
          ) : visible.length === 0 ? (
            <p className="lb-lbl lb-dempty">{t('library.noNotesMatch')}</p>
          ) : (
            visible.map((entry) => (
              <NotebookGroup
                key={entry.key}
                entry={entry}
                expanded={isExpanded(entry.key)}
                activeNoteID={activeNoteID}
                onToggle={() => setToggled((current) => ({...current, [entry.key]: !isExpanded(entry.key)}))}
                onOpenNote={onOpenNote}
              />
            ))
          )}
        </div>

        <div className="lb-dfoot">
          <button className="lb-ln" type="button" onClick={onAllNotebooks}>
            {t('library.allNotebooks')}
          </button>
          <button
            className="lb-ib"
            type="button"
            title={t('library.newNotebook')}
            aria-label={t('library.newNotebook')}
            onClick={onNewNotebook}
          >
            <Icon name="plus" small />
          </button>
        </div>
      </aside>
    </>
  );
}

/** With no filter, every notebook shows; Loose notes only when it has notes. */
function showWhenIdle(entry: TreeNotebook): boolean {
  return !entry.notebook.loose || entry.count > 0;
}

type NotebookGroupProps = {
  entry: TreeNotebook;
  expanded: boolean;
  activeNoteID?: number;
  onToggle: () => void;
  onOpenNote: (id: number) => void;
};

function NotebookGroup({entry, expanded, activeNoteID, onToggle, onOpenNote}: NotebookGroupProps) {
  const t = useT();
  const {notebook} = entry;
  return (
    <div className={`lb-nbd ${colorClass(notebook.loose ? 'neutral' : notebook.color)}`}>
      <button type="button" aria-expanded={expanded} onClick={onToggle}>
        <Icon name="chevronDown" small />
        <NotebookIcon notebook={notebook} />
        <span className="ct">{notebookTitle(notebook)}</span>
      </button>
      {expanded ? (
        <div role="group" aria-label={notebookTitle(notebook)}>
          {entry.count === 0 ? <p className="lb-tsec">{t('library.noNotesTitle')}</p> : null}
          <NoteRows notes={entry.notes} activeNoteID={activeNoteID} onOpenNote={onOpenNote} />
          {entry.sections
            .filter((section) => section.notes.length > 0)
            .map((section) => (
              <div key={section.name} role="group" aria-label={section.name}>
                <p className="lb-tsec">{section.name}</p>
                <NoteRows notes={section.notes} nested activeNoteID={activeNoteID} onOpenNote={onOpenNote} />
              </div>
            ))}
        </div>
      ) : null}
    </div>
  );
}

/** A long list shows its first rows, so a huge notebook never mounts whole. */
const ROWS_STEP = 200;

type NoteRowsProps = {
  notes: NoteSummary[];
  nested?: boolean;
  activeNoteID?: number;
  onOpenNote: (id: number) => void;
};

function NoteRows({notes, nested = false, activeNoteID, onOpenNote}: NoteRowsProps) {
  const t = useT();
  const [limit, setLimit] = useState(ROWS_STEP);
  const activeIndex = notes.findIndex((note) => note.id === activeNoteID);
  const shown = Math.max(limit, activeIndex + 1);
  return (
    <>
      {notes.slice(0, shown).map((note) => (
        <NoteRow key={note.id} note={note} nested={nested} active={note.id === activeNoteID} onOpenNote={onOpenNote} />
      ))}
      {notes.length > shown ? (
        <button className={`lb-tn${nested ? ' d2' : ''}`} type="button" onClick={() => setLimit(shown + ROWS_STEP)}>
          <span className="lb-lbl">{t('library.showMore', {count: Math.min(ROWS_STEP, notes.length - shown)})}</span>
        </button>
      ) : null}
    </>
  );
}

type NoteRowProps = {
  note: NoteSummary;
  active: boolean;
  nested?: boolean;
  onOpenNote: (id: number) => void;
};

function NoteRow({note, active, nested = false, onOpenNote}: NoteRowProps) {
  return (
    <button
      className={`lb-tn${nested ? ' d2' : ''}`}
      type="button"
      aria-current={active ? 'true' : undefined}
      onClick={() => onOpenNote(note.id)}
    >
      <span>{note.title}</span>
    </button>
  );
}
