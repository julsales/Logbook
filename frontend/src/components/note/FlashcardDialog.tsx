import {useId, useState} from 'react';
import type {Flashcard} from '../types';
import {Icon} from '../ui/Icon';
import {Modal} from '../ui/Modal';

type FlashcardDialogProps = {
  /** The card to edit; leave out for a new one. */
  card?: Flashcard;
  /** Where the card is in the deck, from 0, and how many cards there are. */
  index: number;
  total: number;
  /** The notebook and section of the note the card belongs to. */
  placementLabel?: string;
  /** Resolves to an error message, or to nothing when it was saved. */
  onSave: (front: string, back: string) => Promise<string | void>;
  onMove: (direction: -1 | 1) => void;
  onDelete: () => void;
  onClose: () => void;
};

/** Front and back of one flashcard. */
export function FlashcardDialog({
  card,
  index,
  total,
  placementLabel,
  onSave,
  onMove,
  onDelete,
  onClose,
}: FlashcardDialogProps) {
  const titleId = useId();
  const frontId = useId();
  const backId = useId();
  const [front, setFront] = useState(card?.front ?? '');
  const [back, setBack] = useState(card?.back ?? '');
  const [error, setError] = useState('');
  const [busy, setBusy] = useState(false);
  const complete = front.trim() !== '' && back.trim() !== '';

  async function submit() {
    if (busy || !complete) return;
    setBusy(true);
    const failure = await onSave(front.trim(), back.trim());
    setBusy(false);
    if (failure) setError(failure);
  }

  return (
    <Modal labelledBy={titleId} onClose={onClose} onSubmit={() => void submit()}>
      <div className="lb-dlgh">
        <h2 className="lb-h2" id={titleId}>
          {card ? `Card ${index + 1} of ${total}` : 'New card'}
        </h2>
        {card ? (
          <>
            <button
              className="lb-ib"
              type="button"
              aria-label="Move card up"
              title="Move card up"
              disabled={index <= 0}
              onClick={() => onMove(-1)}
            >
              <Icon name="arrowUp" small />
            </button>
            <button
              className="lb-ib"
              type="button"
              aria-label="Move card down"
              title="Move card down"
              disabled={index >= total - 1}
              onClick={() => onMove(1)}
            >
              <Icon name="arrowDown" small />
            </button>
          </>
        ) : null}
        <button className="lb-ib" type="button" aria-label="Close" title="Close" onClick={onClose}>
          <Icon name="close" small />
        </button>
      </div>
      {placementLabel ? <p className="lb-lbl">This card belongs to this note, in {placementLabel}.</p> : null}
      <div className="lb-field">
        <label htmlFor={frontId}>Front</label>
        <textarea
          className="lb-in"
          id={frontId}
          rows={3}
          placeholder="Question or prompt"
          data-autofocus
          value={front}
          onChange={(event) => setFront(event.target.value)}
        />
      </div>
      <div className="lb-field">
        <label htmlFor={backId}>Back</label>
        <textarea
          className="lb-in"
          id={backId}
          rows={3}
          placeholder="Answer"
          value={back}
          onChange={(event) => setBack(event.target.value)}
        />
      </div>
      {error ? (
        <p className="lb-alert" role="alert">
          {error}
        </p>
      ) : null}
      <div className="lb-dlga">
        <button className="lb-btn p" type="submit" disabled={busy || !complete}>
          Save
        </button>
        <button className="lb-btn g" type="button" onClick={onClose}>
          Cancel
        </button>
        {card ? (
          <button
            className="lb-ib lb-dlgx"
            type="button"
            aria-label="Delete card"
            title="Delete card"
            onClick={onDelete}
          >
            <Icon name="trash" small />
          </button>
        ) : null}
      </div>
    </Modal>
  );
}
