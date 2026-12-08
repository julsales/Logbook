import {useId, useState} from 'react';
import type {Notebook} from '../../lib/notebooks';
import {countLabel} from '../../lib/notebooks';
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
          Delete {notebook.name}?
        </h2>
      </div>
      <p className="lb-lbl">
        {notebook.noteCount === 0
          ? 'This notebook has no notes. Only its empty folder is removed.'
          : `Its ${countLabel(notebook.noteCount, 'note')} ${notebook.noteCount === 1 ? 'moves' : 'move'} to Loose notes. No note is deleted.`}
      </p>
      {error ? (
        <p className="lb-alert" role="alert">
          {error}
        </p>
      ) : null}
      <div className="lb-dlga">
        <button className="lb-btn p" type="button" disabled={busy} onClick={() => void confirm()}>
          <Icon name="trash" small />
          Delete notebook
        </button>
        <button className="lb-btn g" type="button" data-autofocus onClick={onClose}>
          Cancel
        </button>
      </div>
    </Modal>
  );
}
