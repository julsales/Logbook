import {useId, useState} from 'react';
import {useT} from '../../i18n';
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
  const t = useT();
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
          {card ? t('note.cardOf', {index: index + 1, total}) : t('note.newCard')}
        </h2>
        {card ? (
          <>
            <button
              className="lb-ib"
              type="button"
              aria-label={t('note.moveCardUp')}
              title={t('note.moveCardUp')}
              disabled={index <= 0}
              onClick={() => onMove(-1)}
            >
              <Icon name="arrowUp" small />
            </button>
            <button
              className="lb-ib"
              type="button"
              aria-label={t('note.moveCardDown')}
              title={t('note.moveCardDown')}
              disabled={index >= total - 1}
              onClick={() => onMove(1)}
            >
              <Icon name="arrowDown" small />
            </button>
          </>
        ) : null}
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
      {placementLabel ? <p className="lb-lbl">{t('note.cardBelongsTo', {place: placementLabel})}</p> : null}
      <div className="lb-field">
        <label htmlFor={frontId}>{t('note.front')}</label>
        <textarea
          className="lb-in"
          id={frontId}
          rows={3}
          placeholder={t('note.frontPlaceholder')}
          data-autofocus
          value={front}
          onChange={(event) => setFront(event.target.value)}
        />
      </div>
      <div className="lb-field">
        <label htmlFor={backId}>{t('note.back')}</label>
        <textarea
          className="lb-in"
          id={backId}
          rows={3}
          placeholder={t('note.backPlaceholder')}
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
          {t('common.save')}
        </button>
        <button className="lb-btn g" type="button" onClick={onClose}>
          {t('common.cancel')}
        </button>
        {card ? (
          <button
            className="lb-ib lb-dlgx"
            type="button"
            aria-label={t('note.deleteCard')}
            title={t('note.deleteCard')}
            onClick={onDelete}
          >
            <Icon name="trash" small />
          </button>
        ) : null}
      </div>
    </Modal>
  );
}
