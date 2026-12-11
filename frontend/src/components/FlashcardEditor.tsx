import {useCallback, useEffect, useRef, useState} from 'react';
import {
  CreateFlashcard,
  DeleteFlashcard,
  ListDueCardsForNotes,
  ListFlashcards,
  ListReviewHistory,
  NoteReviewChoice,
  ReorderFlashcards,
  SetNoteInReview,
  UpdateFlashcard,
} from '../../wailsjs/go/main/App';
import {t as translate, useT} from '../i18n';
import type {MessageKey} from '../i18n';
import {areaLabel} from '../ml/enemQuestions';
import {ENEMFlashcardsAction} from '../ml/ENEMFlashcardsAction';
import {FlashcardDialog} from './note/FlashcardDialog';
import type {Flashcard, ReviewHistoryEntry} from './types';
import {Icon} from './ui/Icon';
import {Loading, Skeleton} from './ui/Skeleton';

type FlashcardEditorProps = {
  noteId: number;
  /** The notebook and section of the note, shown on the deck and on each card. */
  placementLabel?: string;
  /** Changes when cards were added somewhere else, so the deck reads them again. */
  refreshKey?: unknown;
  onError?: (message: string) => void;
  onStartReview?: () => void;
  /** True when the deck should open with a new card to write. */
  newCardRequested?: boolean;
  onNewCardOpened?: () => void;
  /** Opens the AI panel, where cards are suggested. */
  onGenerate?: () => void;
};

/** Enough to count this note's backlog; beyond it the label would not help. */
const DUE_LIMIT = 500;

function normalizeFlashcard(raw: Record<string, unknown>): Flashcard {
  return {
    id: Number(raw.id ?? raw.ID ?? 0),
    noteId: Number(raw.noteId ?? raw.NoteID ?? 0),
    front: String(raw.front ?? raw.Front ?? ''),
    back: String(raw.back ?? raw.Back ?? ''),
    sortOrder: Number(raw.sortOrder ?? raw.SortOrder ?? 0),
    createdAt: String(raw.createdAt ?? raw.CreatedAt ?? ''),
    updatedAt: String(raw.updatedAt ?? raw.UpdatedAt ?? ''),
    reviewItemId: Number(raw.reviewItemId ?? raw.ReviewItemID ?? 0) || undefined,
  };
}

function normalizeHistory(raw: Record<string, unknown>): ReviewHistoryEntry {
  return {
    id: Number(raw.id ?? raw.ID ?? 0),
    reviewItemId: Number(raw.reviewItemId ?? raw.ReviewItemID ?? 0),
    flashcardId: Number(raw.flashcardId ?? raw.FlashcardID ?? 0),
    front: String(raw.front ?? raw.Front ?? ''),
    result: String(raw.result ?? raw.Result ?? ''),
    reviewedAt: String(raw.reviewedAt ?? raw.ReviewedAt ?? ''),
    area: String(raw.area ?? raw.Area ?? '') || undefined,
  };
}

/** The rating of a past review, in words; a rating this app does not know is shown as it was saved. */
function resultLabel(result: string): string {
  const known: Record<string, MessageKey> = {
    again: 'note.resultAgain',
    hard: 'note.resultHard',
    good: 'note.resultGood',
    easy: 'note.resultEasy',
  };
  return known[result] ? translate(known[result]) : result;
}

function message(err: unknown, fallback: string): string {
  return err instanceof Error && err.message ? err.message : fallback;
}

/** How many cards of this note are due; undefined when unknown. */
async function countDue(noteId: number): Promise<number | undefined> {
  try {
    return ((await ListDueCardsForNotes([noteId], DUE_LIMIT)) ?? []).length;
  } catch {
    return undefined;
  }
}

type ReviewChoice = {inReview: boolean; notebookInReview: boolean};

/** Whether the note and its notebook are in review; undefined when unknown. */
async function readReviewChoice(noteId: number): Promise<ReviewChoice | undefined> {
  try {
    return (await NoteReviewChoice(noteId)) ?? undefined;
  } catch {
    return undefined;
  }
}

/**
 * The deck of one note: each card is an index card showing its front. A card
 * opens in a dialog to edit; the dashed tile adds one.
 */
export function FlashcardEditor({
  noteId,
  placementLabel,
  refreshKey,
  onError,
  onStartReview,
  newCardRequested = false,
  onNewCardOpened,
  onGenerate,
}: FlashcardEditorProps) {
  const t = useT();
  const [cards, setCards] = useState<Flashcard[]>([]);
  const [history, setHistory] = useState<ReviewHistoryEntry[]>([]);
  const [dueCount, setDueCount] = useState<number | undefined>(undefined);
  const [reviewChoice, setReviewChoice] = useState<ReviewChoice | undefined>(undefined);
  const [loading, setLoading] = useState(true);
  /** The card in the dialog: its id, `new`, or null when the dialog is closed. */
  const [editing, setEditing] = useState<number | 'new' | null>(null);
  const noteIdRef = useRef(noteId);
  noteIdRef.current = noteId;

  const refresh = useCallback(async () => {
    const requested = noteId;
    try {
      const [listed, reviewHistory, due, choice] = await Promise.all([
        ListFlashcards(requested),
        ListReviewHistory(requested),
        countDue(requested),
        readReviewChoice(requested),
      ]);
      if (noteIdRef.current !== requested) return;
      setCards(((listed ?? []) as unknown as Record<string, unknown>[]).map(normalizeFlashcard));
      setHistory(((reviewHistory ?? []) as unknown as Record<string, unknown>[]).map(normalizeHistory));
      setDueCount(due);
      setReviewChoice(choice);
    } catch (err) {
      if (noteIdRef.current !== requested) return;
      onError?.(message(err, translate('note.loadFlashcardsFailed')));
    } finally {
      if (noteIdRef.current === requested) setLoading(false);
    }
  }, [noteId, onError]);

  useEffect(() => {
    setCards([]);
    setHistory([]);
    setDueCount(undefined);
    setReviewChoice(undefined);
    setEditing(null);
    setLoading(true);
  }, [noteId]);

  // Asked for on Study: the dialog opens once, on the note it was asked for.
  useEffect(() => {
    if (!newCardRequested) return;
    setEditing('new');
    onNewCardOpened?.();
  }, [newCardRequested, onNewCardOpened]);

  useEffect(() => {
    void refresh();
  }, [refresh, refreshKey]);

  async function save(front: string, back: string): Promise<string | void> {
    try {
      if (editing === 'new') await CreateFlashcard(noteId, front, back);
      else if (typeof editing === 'number') await UpdateFlashcard(editing, front, back);
      setEditing(null);
      await refresh();
    } catch (err) {
      return message(err, translate('note.saveFlashcardFailed'));
    }
  }

  async function setInReview(inReview: boolean) {
    try {
      await SetNoteInReview(noteId, inReview);
      setReviewChoice((current) => current && {...current, inReview});
    } catch (err) {
      onError?.(message(err, translate('note.reviewChoiceFailed')));
    }
  }

  async function removeCard(id: number) {
    try {
      await DeleteFlashcard(id);
      if (editing === id) setEditing(null);
      await refresh();
    } catch (err) {
      onError?.(message(err, translate('note.deleteFlashcardFailed')));
    }
  }

  async function moveEditing(direction: -1 | 1) {
    const index = cards.findIndex((card) => card.id === editing);
    const target = index + direction;
    if (index < 0 || target < 0 || target >= cards.length) return;
    const reordered = [...cards];
    const [item] = reordered.splice(index, 1);
    reordered.splice(target, 0, item);
    try {
      await ReorderFlashcards(
        noteId,
        reordered.map((card) => card.id),
      );
      setCards(reordered);
    } catch (err) {
      onError?.(message(err, translate('note.reorderFailed')));
    }
  }

  const editingIndex = cards.findIndex((card) => card.id === editing);
  const editingCard = editingIndex >= 0 ? cards[editingIndex] : undefined;
  const summary = loading ? (
    <Skeleton lines={1} className="lb-skin" />
  ) : cards.length === 0 ? (
    t('note.noFlashcards')
  ) : (
    [t('common.card', {count: cards.length}), dueCount === undefined ? '' : t('note.dueCount', {count: dueCount})]
      .filter(Boolean)
      .join(', ')
  );

  return (
    <>
      <header className="lb-ph">
        <div className="lb-pht">
          <h1 className="lb-h1">{t('note.flashcardsTitle')}</h1>
          {placementLabel ? (
            <p className="lb-fctag">
              <Icon name="book" small />
              <span className="lb-vh">{t('note.attachedTo')}</span>
              <span>{placementLabel}</span>
            </p>
          ) : null}
          <p className="lb-lbl">{summary}</p>
          {reviewChoice && cards.length > 0 ? (
            <>
              <label className="lb-fcrev">
                <input
                  type="checkbox"
                  checked={reviewChoice.inReview && reviewChoice.notebookInReview}
                  disabled={!reviewChoice.notebookInReview}
                  onChange={(event) => void setInReview(event.target.checked)}
                />
                {t('note.includeInReview')}
              </label>
              {reviewChoice.notebookInReview ? null : <p className="lb-lbl">{t('note.notebookOutOfReview')}</p>}
            </>
          ) : null}
        </div>
        <div className="lb-pha">
          {onGenerate ? (
            <button
              className={`lb-btn${!loading && cards.length === 0 ? ' p' : ''}`}
              type="button"
              onClick={onGenerate}
            >
              <Icon name="sparkle" small />
              {t('note.generate')}
            </button>
          ) : null}
          {onStartReview && cards.length > 0 ? (
            <button className="lb-btn p" type="button" onClick={onStartReview}>
              <Icon name="study" small />
              {t('note.reviewDue')}
            </button>
          ) : null}
          <ENEMFlashcardsAction noteId={noteId} refreshKey={cards} onCreated={refresh} onError={onError} />
        </div>
      </header>

      {loading ? (
        <Loading label={t('note.loadingFlashcards')} className="lb-deck">
          {Array.from({length: 3}, (_, index) => (
            <div className="lb-idx lb-skidx" key={index}>
              <Skeleton lines={3} />
            </div>
          ))}
        </Loading>
      ) : (
        <ul className="lb-deck" aria-label={t('note.deck')}>
          {cards.map((card) => (
            <li className="lb-fc" key={card.id}>
              <button
                className="lb-idx"
                type="button"
                aria-label={t('note.editCard', {front: card.front})}
                onClick={() => setEditing(card.id)}
              >
                <span className="lb-hand">{t('note.front')}</span>
                <span className="lb-fcq">{card.front}</span>
                {placementLabel ? <span className="lb-fcs">{placementLabel}</span> : null}
              </button>
              <button
                className="lb-ib lb-fcx"
                type="button"
                aria-label={t('note.deleteCardNamed', {front: card.front})}
                title={t('note.deleteCard')}
                onClick={() => void removeCard(card.id)}
              >
                <Icon name="trash" small />
              </button>
            </li>
          ))}
          <li>
            <button
              className="lb-fcadd"
              type="button"
              aria-label={t('note.addFlashcard')}
              title={t('note.addFlashcard')}
              onClick={() => setEditing('new')}
            >
              <Icon name="plus" />
            </button>
          </li>
        </ul>
      )}

      {history.length > 0 ? (
        <details className="lb-hist" aria-label={t('note.reviewHistory')}>
          <summary>
            <Icon name="chevronDown" small />
            {t('note.reviewHistoryCount', {count: history.length})}
          </summary>
          <ul className="lb-histl">
            {history.map((entry) => (
              <li key={entry.id}>
                <span>{entry.front}</span>
                {entry.area ? (
                  <span className="lb-fctag">{t('ml.enemArea', {area: areaLabel(entry.area)})}</span>
                ) : null}
                <span className="lb-lbl">{resultLabel(entry.result)}</span>
              </li>
            ))}
          </ul>
        </details>
      ) : null}

      {editing !== null && (editing === 'new' || editingCard) ? (
        <FlashcardDialog
          key={editing}
          card={editingCard}
          index={editingIndex}
          total={cards.length}
          placementLabel={placementLabel}
          onSave={save}
          onMove={(direction) => void moveEditing(direction)}
          onDelete={() => {
            if (typeof editing === 'number') void removeCard(editing);
          }}
          onClose={() => setEditing(null)}
        />
      ) : null}
    </>
  );
}
