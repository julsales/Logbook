import {useId, useState} from 'react';
import {useT} from '../../i18n';
import type {Notebook, NotePlacement} from '../../lib/notebooks';
import {notebookTitle} from '../../lib/notebooks';
import {Icon} from '../ui/Icon';
import {Modal} from '../ui/Modal';

type MoveNoteDialogProps = {
  notebooks: Notebook[];
  /** Where the note is now. */
  placement?: NotePlacement;
  /** Resolves to an error message, or to nothing when the note moved. */
  onMove: (notebook: string, section: string) => Promise<string | void>;
  onClose: () => void;
};

/** Picks the notebook and the section a note moves to. */
export function MoveNoteDialog({notebooks, placement, onMove, onClose}: MoveNoteDialogProps) {
  const t = useT();
  const titleId = useId();
  const notebookId = useId();
  const sectionId = useId();
  const [notebook, setNotebook] = useState(placement?.notebook ?? '');
  const [section, setSection] = useState(placement?.section ?? '');
  const [error, setError] = useState('');
  const [busy, setBusy] = useState(false);

  const sections = notebooks.find((entry) => !entry.loose && entry.name === notebook)?.sections ?? [];
  const unchanged = notebook === (placement?.notebook ?? '') && section === (placement?.section ?? '');

  async function submit() {
    if (busy || unchanged) return;
    setBusy(true);
    const failure = await onMove(notebook, section);
    setBusy(false);
    if (failure) setError(failure);
  }

  return (
    <Modal labelledBy={titleId} onClose={onClose} onSubmit={() => void submit()}>
      <div className="lb-dlgh">
        <h2 className="lb-h2" id={titleId}>
          {t('library.moveNote')}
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
      <div className="lb-pick2">
        <div className="lb-field">
          <label htmlFor={notebookId}>{t('library.notebook')}</label>
          <select
            className="lb-in"
            id={notebookId}
            data-autofocus
            value={notebook}
            onChange={(event) => {
              setNotebook(event.target.value);
              setSection('');
              setError('');
            }}
          >
            {notebooks.map((entry) => (
              <option key={entry.loose ? '' : entry.name} value={entry.loose ? '' : entry.name}>
                {notebookTitle(entry)}
              </option>
            ))}
          </select>
        </div>
        <div className="lb-field">
          <label htmlFor={sectionId}>{t('library.section')}</label>
          <select
            className="lb-in"
            id={sectionId}
            value={section}
            disabled={sections.length === 0}
            onChange={(event) => {
              setSection(event.target.value);
              setError('');
            }}
          >
            <option value="">{t('library.noSection')}</option>
            {sections.map((entry) => (
              <option key={entry.name} value={entry.name}>
                {entry.name}
              </option>
            ))}
          </select>
        </div>
      </div>
      <p className="lb-lbl" aria-live="polite">
        {error ? error : notebook === '' ? t('library.moveLooseHint') : t('library.moveFolderHint')}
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
