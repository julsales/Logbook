import {useEffect, useId, useMemo, useRef, useState} from 'react';
import type {Notebook} from '../lib/notebooks';
import {colorClass, notebookTitle} from '../lib/notebooks';
import {usePresence} from '../lib/usePresence';
import type {Selection} from '../lib/useSelection';
import {useSelection} from '../lib/useSelection';
import {NoteActionsMenu} from './note/NoteActionsMenu';
import {NotebookIcon} from './notebooks/NotebookIcon';
import type {NoteSummary} from './types';
import {Icon} from './ui/Icon';
import {Menu} from './ui/Menu';
import {RowCheckbox, SelectionBar} from './ui/SelectionBar';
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
  /** Opens the Move to… picker for these notes; `done` is called once they moved. */
  onMoveNotes?: (noteIds: number[], done: () => void) => void;
  /** Moves these notes to the trash as one action. */
  onDeleteNotes?: (noteIds: number[]) => void;
};

/** What a row needs to be selected, moved and deleted. */
type RowActions = {
  selection: Selection;
  onMove: (noteIds: number[]) => void;
  onDelete: (noteIds: number[]) => void;
};

/** The notes of the tree in the order they are listed, for a Shift-click range. */
function listedNoteIds(tree: TreeNotebook[], expanded: (key: string) => boolean): number[] {
  return tree
    .filter((entry) => expanded(entry.key))
    .flatMap((entry) => [...entry.notes, ...entry.sections.flatMap((section) => section.notes)])
    .map((note) => note.id);
}

const SOURCE_FILTERS = [
  {value: 'all', label: 'All sources'},
  {value: 'manual', label: 'Written here'},
  {value: 'markdown', label: 'Markdown'},
  {value: 'obsidian', label: 'Folder or Obsidian'},
  {value: 'txt', label: 'TXT'},
  {value: 'pdf', label: 'PDF'},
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
  onMoveNotes,
  onDeleteNotes,
}: NotesDrawerProps) {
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

  const selection = useSelection(open ? listedNoteIds(visible, isExpanded) : []);
  const actions: RowActions | undefined =
    onMoveNotes && onDeleteNotes
      ? {
          selection,
          onMove: (noteIds) => onMoveNotes(noteIds, selection.clear),
          onDelete: (noteIds) => {
            onDeleteNotes(noteIds);
            selection.clear();
          },
        }
      : undefined;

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
        aria-label="Note list"
        data-state={state}
        aria-hidden={presence.closing ? true : undefined}
        // On its way out it takes no click, key or focus.
        {...(presence.closing ? {inert: ''} : {})}
        ref={presence.ref}
      >
        <div className="lb-dh">
          <h2>Notes</h2>
          <button className="lb-ib" type="button" title="New note" aria-label="New note" onClick={onCreateNote}>
            <Icon name="plus" small />
          </button>
          <button className="lb-ib" type="button" title="Close" aria-label="Close notes panel" onClick={onClose}>
            <Icon name="close" small />
          </button>
        </div>

        <div className="lb-dtools">
          <label className="lb-srch">
            <span className="lb-vh">Filter notes</span>
            <Icon name="search" small />
            <input
              className="lb-in"
              type="search"
              placeholder="Filter notes..."
              value={searchText}
              onChange={(event) => onSearchChange(event.target.value)}
            />
          </label>
          <Menu label="Filter by source" icon="filter" active={sourceFilter !== 'all'}>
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
                  {filter.label}
                </button>
              ))
            }
          </Menu>
        </div>

        <div className="lb-dlist" data-selecting={selection.count > 0}>
          {loading ? (
            <Loading label="Loading notes…">
              <SkeletonRows rows={6} />
            </Loading>
          ) : notes.length === 0 ? (
            <p className="lb-lbl lb-dempty">
              <strong className="lb-tt2">No notes yet</strong>
              <br />
              Create a note or import what you already have.
            </p>
          ) : visible.length === 0 ? (
            <p className="lb-lbl lb-dempty">No notes match this filter.</p>
          ) : (
            visible.map((entry) => (
              <NotebookGroup
                key={entry.key}
                entry={entry}
                expanded={isExpanded(entry.key)}
                activeNoteID={activeNoteID}
                onToggle={() => setToggled((current) => ({...current, [entry.key]: !isExpanded(entry.key)}))}
                onOpenNote={onOpenNote}
                actions={actions}
              />
            ))
          )}
        </div>

        {actions ? (
          <SelectionBar selection={selection}>
            <button className="lb-btn" type="button" onClick={() => actions.onMove(selection.ids)}>
              <Icon name="folder" small />
              Move to…
            </button>
            <button className="lb-btn" type="button" onClick={() => actions.onDelete(selection.ids)}>
              <Icon name="trash" small />
              Delete
            </button>
          </SelectionBar>
        ) : null}

        <div className="lb-dfoot">
          <button className="lb-ln" type="button" onClick={onAllNotebooks}>
            All notebooks
          </button>
          <button
            className="lb-ib"
            type="button"
            title="New notebook"
            aria-label="New notebook"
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
  actions?: RowActions;
};

function NotebookGroup({entry, expanded, activeNoteID, onToggle, onOpenNote, actions}: NotebookGroupProps) {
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
          {entry.count === 0 ? <p className="lb-tsec">No notes yet</p> : null}
          <NoteRows notes={entry.notes} activeNoteID={activeNoteID} onOpenNote={onOpenNote} actions={actions} />
          {entry.sections
            .filter((section) => section.notes.length > 0)
            .map((section) => (
              <div key={section.name} role="group" aria-label={section.name}>
                <p className="lb-tsec">{section.name}</p>
                <NoteRows
                  notes={section.notes}
                  nested
                  activeNoteID={activeNoteID}
                  onOpenNote={onOpenNote}
                  actions={actions}
                />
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
  actions?: RowActions;
};

function NoteRows({notes, nested = false, activeNoteID, onOpenNote, actions}: NoteRowsProps) {
  const [limit, setLimit] = useState(ROWS_STEP);
  const activeIndex = notes.findIndex((note) => note.id === activeNoteID);
  const shown = Math.max(limit, activeIndex + 1);
  return (
    <>
      {notes.slice(0, shown).map((note) => (
        <NoteRow
          key={note.id}
          note={note}
          nested={nested}
          active={note.id === activeNoteID}
          onOpenNote={onOpenNote}
          actions={actions}
        />
      ))}
      {notes.length > shown ? (
        <button className={`lb-tn${nested ? ' d2' : ''}`} type="button" onClick={() => setLimit(shown + ROWS_STEP)}>
          <span className="lb-lbl">Show {Math.min(ROWS_STEP, notes.length - shown)} more</span>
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
  actions?: RowActions;
};

function NoteRow({note, active, nested = false, onOpenNote, actions}: NoteRowProps) {
  const titleId = useId();
  const open = (
    <button
      className={`lb-tn${nested ? ' d2' : ''}`}
      type="button"
      aria-current={active ? 'true' : undefined}
      onClick={() => onOpenNote(note.id)}
    >
      <span id={titleId}>{note.title}</span>
    </button>
  );
  if (!actions) return open;
  const selected = actions.selection.has(note.id);
  return (
    <div className={`lb-tr${nested ? ' d2' : ''}`} data-selected={selected}>
      <RowCheckbox
        name={note.title}
        checked={selected}
        onToggle={(range) => actions.selection.toggle(note.id, range)}
      />
      {open}
      <NoteActionsMenu
        describedBy={titleId}
        onMove={() => actions.onMove([note.id])}
        onDelete={() => actions.onDelete([note.id])}
      />
    </div>
  );
}
