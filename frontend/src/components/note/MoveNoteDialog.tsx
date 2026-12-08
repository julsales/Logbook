import {useId, useState} from 'react';
import {useT} from '../../i18n';
import type {Notebook, NotePlacement} from '../../lib/notebooks';
import {notebookTitle} from '../../lib/notebooks';
import {placeLabel} from '../../lib/trash';
import {NotebookIcon} from '../notebooks/NotebookIcon';
import {Icon} from '../ui/Icon';
import {Modal} from '../ui/Modal';

type MoveNoteDialogProps = {
  notebooks: Notebook[];
  /** How many notes move; the title says so when it is more than one. */
  count?: number;
  /** Where the notes are now, when they are all in one place. */
  placement?: Pick<NotePlacement, 'notebook' | 'section'>;
  /** Resolves to an error message, or to nothing when the notes moved. */
  onMove: (notebook: string, section: string) => Promise<string | void>;
  /** Makes a notebook; resolves to its name, or to an error message. */
  onCreateNotebook?: (name: string) => Promise<{name: string} | {error: string}>;
  onClose: () => void;
};

type Destination = {notebook: string; section: string};

const SEPARATOR = '\u0000';

function key(destination: Destination): string {
  return `${destination.notebook}${SEPARATOR}${destination.section}`;
}

/** The notebook › section tree, where the notes of a move are sent. */
export function MoveNoteDialog({
  notebooks,
  count = 1,
  placement,
  onMove,
  onCreateNotebook,
  onClose,
}: MoveNoteDialogProps) {
  const t = useT();
  const titleId = useId();
  const groupName = useId();
  const nameId = useId();
  const current = placement ? key(placement) : undefined;
  const [picked, setPicked] = useState<Destination | undefined>(
    placement ? {notebook: placement.notebook, section: placement.section} : undefined,
  );
  const [creating, setCreating] = useState(false);
  const [newName, setNewName] = useState('');
  const [error, setError] = useState('');
  const [busy, setBusy] = useState(false);

  const pickedKey = picked ? key(picked) : undefined;
  const unchanged = pickedKey === undefined || pickedKey === current;
  const focusKey =
    current ?? (notebooks[0] ? key({notebook: notebooks[0].loose ? '' : notebooks[0].name, section: ''}) : '');

  async function submit() {
    if (busy || unchanged || !picked) return;
    setBusy(true);
    const failure = await onMove(picked.notebook, picked.section);
    setBusy(false);
    if (failure) setError(failure);
  }

  async function createNotebook() {
    const name = newName.trim();
    if (!name || busy || !onCreateNotebook) return;
    setBusy(true);
    const result = await onCreateNotebook(name);
    setBusy(false);
    if ('error' in result) {
      setError(result.error);
      return;
    }
    setPicked({notebook: result.name, section: ''});
    setCreating(false);
    setNewName('');
    setError('');
  }

  function row(destination: Destination, label: string, notebook?: Notebook) {
    const value = key(destination);
    return (
      <label className={`lb-mvr${notebook ? '' : ' sub'}`} key={value}>
        <input
          className="lb-vh"
          type="radio"
          name={groupName}
          value={value}
          checked={pickedKey === value}
          data-autofocus={value === focusKey ? true : undefined}
          onChange={() => {
            setPicked(destination);
            setError('');
          }}
        />
        <span>
          {notebook ? <NotebookIcon notebook={notebook} /> : null}
          <span className="lb-mvn">{label}</span>
          {value === current ? <span className="lb-lbl">{t('library.currentLocation')}</span> : null}
          <Icon name="check" small />
        </span>
      </label>
    );
  }

  return (
    <Modal labelledBy={titleId} onClose={onClose} onSubmit={() => void submit()}>
      <div className="lb-dlgh">
        <h2 className="lb-h2" id={titleId}>
          {t('library.moveNote', {count})}
        </h2>
        <button
          className="lb-ib"
          type="button"
          aria-label={t('common.close')}
          title={t('common.close')}
          onClick={onClose}
        >
          <Icon name="close" small />
        </button>
      </div>
      <div className="lb-mv">
        <div className="lb-mvt" role="radiogroup" aria-label={t('library.moveToLabel')}>
          {notebooks.map((notebook) => {
            const name = notebook.loose ? '' : notebook.name;
            return [
              row({notebook: name, section: ''}, notebookTitle(notebook), notebook),
              ...notebook.sections.map((section) => row({notebook: name, section: section.name}, section.name)),
            ];
          })}
        </div>
        {onCreateNotebook ? (
          creating ? (
            <div className="lb-mvnew">
              <label className="lb-vh" htmlFor={nameId}>
                {t('library.notebookName')}
              </label>
              <input
                className="lb-in"
                id={nameId}
                type="text"
                placeholder={t('library.notebookName')}
                maxLength={80}
                autoFocus
                value={newName}
                onChange={(event) => {
                  setNewName(event.target.value);
                  setError('');
                }}
                onKeyDown={(event) => {
                  // Enter makes the notebook, not the move; Esc leaves only this field.
                  if (event.key === 'Enter') {
                    event.preventDefault();
                    void createNotebook();
                  }
                  if (event.key === 'Escape') {
                    event.stopPropagation();
                    setCreating(false);
                  }
                }}
              />
              <button
                className="lb-btn"
                type="button"
                disabled={busy || !newName.trim()}
                onClick={() => void createNotebook()}
              >
                {t('library.create')}
              </button>
              <button
                className="lb-ib"
                type="button"
                aria-label={t('library.cancelNewNotebook')}
                title={t('library.cancelNewNotebook')}
                onClick={() => setCreating(false)}
              >
                <Icon name="close" small />
              </button>
            </div>
          ) : (
            <button className="lb-ln" type="button" onClick={() => setCreating(true)}>
              <Icon name="plus" small />
              {t('library.newNotebook')}
            </button>
          )
        ) : null}
      </div>
      <p className={error ? 'lb-alert' : 'lb-lbl'} aria-live="polite">
        {error ||
          (picked
            ? t('library.moveFilesTo', {count, place: placeLabel(picked.notebook, picked.section)})
            : t('library.movePick'))}
      </p>
      <div className="lb-dlga">
        <button className="lb-btn p" type="submit" disabled={busy || unchanged}>
          {t('library.move')}
        </button>
        <button className="lb-btn g" type="button" onClick={onClose}>
          {t('common.cancel')}
        </button>
      </div>
    </Modal>
  );
}
