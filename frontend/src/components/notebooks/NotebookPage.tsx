import {useEffect, useId, useState} from 'react';
import {useT} from '../../i18n';
import type {Notebook} from '../../lib/notebooks';
import {colorClass, notebookNotes, notebookTitle, shortDate} from '../../lib/notebooks';
import type {NoteSummary} from '../types';
import {Icon} from '../ui/Icon';
import {Menu} from '../ui/Menu';
import {FavoriteToggle} from './FavoriteToggle';
import {NotebookIcon} from './NotebookIcon';

type NotebookPageProps = {
  notebook: Notebook;
  notes: NoteSummary[];
  /** Cards due in this notebook; undefined while it is not known. */
  dueCount?: number;
  onBack: () => void;
  onOpenNote: (id: number) => void;
  /** Creates a note in the notebook, in `section` when one is open. */
  onNewNote: (section: string) => void;
  onToggleFavorite: () => void;
  onRename: () => void;
  onDelete: () => void;
  onExport: () => void;
  /** Resolves to an error message, or to nothing when the section was made. */
  onAddSection: (name: string) => Promise<string | void>;
};

const ALL = '\u0000all';

/** One notebook: its notes, with a tab per section that filters them. */
export function NotebookPage({
  notebook,
  notes,
  dueCount,
  onBack,
  onOpenNote,
  onNewNote,
  onToggleFavorite,
  onRename,
  onDelete,
  onExport,
  onAddSection,
}: NotebookPageProps) {
  const t = useT();
  const [tab, setTab] = useState(ALL);
  const [adding, setAdding] = useState(false);
  const [sectionName, setSectionName] = useState('');
  const [sectionError, setSectionError] = useState('');
  const panelId = useId();
  const title = notebookTitle(notebook);
  const section = notebook.sections.some((entry) => entry.name === tab) ? tab : ALL;
  const rows = notebookNotes(notebook, notes, section === ALL ? undefined : section);

  useEffect(() => {
    setTab(ALL);
    setAdding(false);
  }, [notebook.name, notebook.loose]);

  async function addSection() {
    const name = sectionName.trim();
    if (!name) return;
    const error = await onAddSection(name);
    if (error) {
      setSectionError(error);
      return;
    }
    setAdding(false);
    setSectionName('');
    setSectionError('');
    setTab(name);
  }

  const summary = [
    t('common.note', {count: notebook.noteCount}),
    dueCount === undefined ? '' : t('common.cardDue', {count: dueCount}),
  ]
    .filter(Boolean)
    .join(', ');

  return (
    <div className="lb-scroll">
      <div className="lb-page">
        <button className="lb-ln" type="button" onClick={onBack}>
          <Icon name="arrowLeft" small />
          {t('library.allNotebooksBack')}
        </button>
        <header className="lb-ph">
          <div className="lb-pht">
            <h1 className="lb-h1 lb-nbh">
              <NotebookIcon notebook={notebook} size="m" />
              <span>{title}</span>
            </h1>
            <p className="lb-lbl">{summary}</p>
          </div>
          <FavoriteToggle name={title} favorite={notebook.favorite} onToggle={onToggleFavorite} />
          <button className="lb-btn p" type="button" onClick={() => onNewNote(section === ALL ? '' : section)}>
            <Icon name="plus" small />
            {t('library.newNote')}
          </button>
          <Menu label={t('library.moreActions')}>
            {(close) => (
              <>
                {notebook.loose ? null : (
                  <button
                    type="button"
                    role="menuitem"
                    onClick={() => {
                      close();
                      onRename();
                    }}
                  >
                    <Icon name="pencil" small />
                    {t('library.notebookRename')}
                  </button>
                )}
                <button
                  type="button"
                  role="menuitem"
                  onClick={() => {
                    close();
                    onExport();
                  }}
                >
                  <Icon name="upload" small />
                  {t('library.exportNotebook')}
                </button>
                {notebook.loose ? null : (
                  <button
                    type="button"
                    role="menuitem"
                    onClick={() => {
                      close();
                      onDelete();
                    }}
                  >
                    <Icon name="trash" small />
                    {t('library.deleteNotebook')}
                  </button>
                )}
              </>
            )}
          </Menu>
        </header>

        <section
          className={colorClass(notebook.loose ? 'neutral' : notebook.color)}
          aria-label={t('library.notesIn', {title})}
        >
          {notebook.loose ? null : (
            <div className="lb-dvs" role="tablist" aria-label={t('library.sections')}>
              <SectionTab
                label={t('library.allNotes')}
                selected={section === ALL}
                controls={panelId}
                onSelect={() => setTab(ALL)}
              />
              {notebook.sections.map((entry) => (
                <SectionTab
                  key={entry.name}
                  label={entry.name}
                  selected={section === entry.name}
                  controls={panelId}
                  onSelect={() => setTab(entry.name)}
                />
              ))}
              <button
                className="lb-dvt add"
                type="button"
                aria-label={t('library.newSection')}
                title={t('library.newSection')}
                aria-expanded={adding}
                onClick={() => setAdding((current) => !current)}
              >
                <Icon name="plus" small />
              </button>
            </div>
          )}
          <div
            id={panelId}
            role={notebook.loose ? undefined : 'tabpanel'}
            aria-label={notebook.loose ? undefined : t('library.notesPanel')}
          >
            {adding ? (
              <form
                className="lb-dvadd"
                onSubmit={(event) => {
                  event.preventDefault();
                  void addSection();
                }}
              >
                <label className="lb-vh" htmlFor={`${panelId}-section`}>
                  {t('library.sectionName')}
                </label>
                <input
                  className="lb-in"
                  id={`${panelId}-section`}
                  type="text"
                  placeholder={t('library.sectionName')}
                  maxLength={80}
                  autoFocus
                  value={sectionName}
                  onChange={(event) => {
                    setSectionName(event.target.value);
                    setSectionError('');
                  }}
                  onKeyDown={(event) => {
                    if (event.key === 'Escape') setAdding(false);
                  }}
                />
                <button className="lb-btn p" type="submit" disabled={!sectionName.trim()}>
                  {t('library.addSection')}
                </button>
                <button className="lb-btn g" type="button" onClick={() => setAdding(false)}>
                  {t('common.cancel')}
                </button>
                {sectionError ? (
                  <p className="lb-lbl lb-tt2 basis-full" role="alert">
                    {sectionError}
                  </p>
                ) : null}
              </form>
            ) : null}
            {rows.length === 0 ? (
              <div className={`lb-rl${notebook.loose ? '' : ' dvl'}`}>
                <p className="lb-lbl lb-rl-empty">
                  {section === ALL ? t('library.noNotesYet') : t('library.noNotesInSection', {section})}
                </p>
              </div>
            ) : (
              <ul className={`lb-rl${notebook.loose ? '' : ' dvl'}`}>
                {rows.map(({note, section: noteSection}) => (
                  <li key={note.id}>
                    <button type="button" onClick={() => onOpenNote(note.id)}>
                      <span>{note.title}</span> <span className="lb-lbl rs">{section === ALL ? noteSection : ''}</span>{' '}
                      <span className="lb-lbl">{shortDate(note.updatedAt)}</span>
                    </button>
                  </li>
                ))}
              </ul>
            )}
          </div>
        </section>
      </div>
    </div>
  );
}

type SectionTabProps = {
  label: string;
  selected: boolean;
  controls: string;
  onSelect: () => void;
};

function SectionTab({label, selected, controls, onSelect}: SectionTabProps) {
  return (
    <button
      className="lb-dvt"
      type="button"
      role="tab"
      aria-selected={selected}
      aria-controls={controls}
      onClick={onSelect}
    >
      <span>{label}</span>
    </button>
  );
}
