import {useId, useState} from 'react';
import type {Notebook} from '../../lib/notebooks';
import {useT} from '../../i18n';
import {Icon} from '../ui/Icon';
import {Modal} from '../ui/Modal';

type DeleteNotebookDialogProps = {
  notebook: Notebook;
  /** Resolves to an error message, or to nothing when it worked. */
  onConfirm: () => Promise<string | void>;
  onClose: () => void;
};

/** Asks before a notebook is deleted, and says what happens to its notes. */
export function DeleteNotebookDialog({notebook, onConfirm, onClose}: DeleteNotebookDialogProps) {
  const t = useT();
  const titleId = useId();
  const [error, setError] = useState('');
  const [busy, setBusy] = useState(false);

  async function confirm() {
    setBusy(true);
    const failure = await onConfirm();
    setBusy(false);
    if (failure) setError(failure);
  }

  return (
    <Modal labelledBy={titleId} onClose={onClose}>
      <div className="lb-dlgh">
        <h2 className="lb-h2" id={titleId}>
          {t('library.deleteNotebookTitle', {name: notebook.name})}
        </h2>
      </div>
      <p className="lb-lbl">
        {notebook.noteCount === 0 ? t('library.deleteEmpty') : t('library.deleteMoves', {count: notebook.noteCount})}
      </p>
      {error ? (
        <p className="lb-alert" role="alert">
          {error}
        </p>
      ) : null}
      <div className="lb-dlga">
        <button className="lb-btn p" type="button" disabled={busy} onClick={() => void confirm()}>
          <Icon name="trash" small />
          {t('library.deleteNotebook')}
        </button>
        <button className="lb-btn g" type="button" data-autofocus onClick={onClose}>
          {t('common.cancel')}
        </button>
      </div>
    </Modal>
  );
}
