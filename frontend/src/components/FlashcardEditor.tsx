import {useCallback, useEffect, useRef, useState} from 'react';
import {
  CreateFlashcard,
  DeleteFlashcard,
  ListDueCards,
  ListFlashcards,
  ListReviewHistory,
  ReorderFlashcards,
  UpdateFlashcard,
} from '../../wailsjs/go/main/App';
import {countLabel} from '../lib/notebooks';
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

function message(err: unknown, fallback: string): string {
  return err instanceof Error && err.message ? err.message : fallback;
}

/** How many of the due cards belong to this note; undefined when unknown. */
async function countDue(noteId: number): Promise<number | undefined> {
  try {
    const due = ((await ListDueCards(DUE_LIMIT)) ?? []) as unknown as {noteId?: number; NoteID?: number}[];
    return due.filter((card) => Number(card.noteId ?? card.NoteID ?? 0) === noteId).length;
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
  const [cards, setCards] = useState<Flashcard[]>([]);
  const [history, setHistory] = useState<ReviewHistoryEntry[]>([]);
  const [dueCount, setDueCount] = useState<number | undefined>(undefined);
  const [loading, setLoading] = useState(true);
  /** The card in the dialog: its id, `new`, or null when the dialog is closed. */
  const [editing, setEditing] = useState<number | 'new' | null>(null);
  const noteIdRef = useRef(noteId);
  noteIdRef.current = noteId;

  const refresh = useCallback(async () => {
    const requested = noteId;
    try {
      const [listed, reviewHistory, due] = await Promise.all([
        ListFlashcards(requested),
        ListReviewHistory(requested),
        countDue(requested),
      ]);
      if (noteIdRef.current !== requested) return;
      setCards(((listed ?? []) as unknown as Record<string, unknown>[]).map(normalizeFlashcard));
      setHistory(((reviewHistory ?? []) as unknown as Record<string, unknown>[]).map(normalizeHistory));
      setDueCount(due);
    } catch (err) {
      if (noteIdRef.current !== requested) return;
      onError?.(message(err, 'Could not load flashcards.'));
    } finally {
      if (noteIdRef.current === requested) setLoading(false);
    }
  }, [noteId, onError]);

  useEffect(() => {
    setCards([]);
    setHistory([]);
    setDueCount(undefined);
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
      return message(err, 'Could not save the flashcard.');
    }
  }

  async function removeCard(id: number) {
    try {
      await DeleteFlashcard(id);
      if (editing === id) setEditing(null);
      await refresh();
    } catch (err) {
      onError?.(message(err, 'Could not delete the flashcard.'));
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
      onError?.(message(err, 'Could not reorder the flashcards.'));
    }
  }

  const editingIndex = cards.findIndex((card) => card.id === editing);
  const editingCard = editingIndex >= 0 ? cards[editingIndex] : undefined;
  const summary = loading ? (
    <Skeleton lines={1} className="lb-skin" />
  ) : cards.length === 0 ? (
    'No flashcards yet. Add one, or generate some from this note.'
  ) : (
    [countLabel(cards.length, 'card'), dueCount === undefined ? '' : `${dueCount} due`].filter(Boolean).join(', ')
  );

  return (
    <>
      <header className="lb-ph">
        <div className="lb-pht">
          <h1 className="lb-h1">Flashcards</h1>
          {placementLabel ? (
            <p className="lb-fctag">
              <Icon name="book" small />
              <span className="lb-vh">Attached to </span>
              <span>{placementLabel}</span>
            </p>
          ) : null}
          <p className="lb-lbl">{summary}</p>
        </div>
        <ENEMFlashcardsAction noteId={noteId} refreshKey={cards} onCreated={refresh} onError={onError} />
        {onGenerate ? (
          <button className={`lb-btn${!loading && cards.length === 0 ? ' p' : ''}`} type="button" onClick={onGenerate}>
            <Icon name="sparkle" small />
            Generate
          </button>
        ) : null}
        {onStartReview && cards.length > 0 ? (
          <button className="lb-btn p" type="button" onClick={onStartReview}>
            <Icon name="study" small />
            Review due
          </button>
        ) : null}
      </header>

      {loading ? (
        <Loading label="Loading flashcards…" className="lb-deck">
          {Array.from({length: 3}, (_, index) => (
            <div className="lb-idx lb-skidx" key={index}>
              <Skeleton lines={3} />
            </div>
          ))}
        </Loading>
      ) : (
        <ul className="lb-deck" aria-label="Flashcard deck">
          {cards.map((card) => (
            <li className="lb-fc" key={card.id}>
              <button
                className="lb-idx"
                type="button"
                aria-label={`Edit card: ${card.front}`}
                onClick={() => setEditing(card.id)}
              >
                <span className="lb-hand">Front</span>
                <span className="lb-fcq">{card.front}</span>
                {placementLabel ? <span className="lb-fcs">{placementLabel}</span> : null}
              </button>
              <button
                className="lb-ib lb-fcx"
                type="button"
                aria-label={`Delete card: ${card.front}`}
                title="Delete card"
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
              aria-label="Add flashcard"
              title="Add flashcard"
              onClick={() => setEditing('new')}
            >
              <Icon name="plus" />
            </button>
          </li>
        </ul>
      )}

      {history.length > 0 ? (
        <details className="lb-hist" aria-label="Review history">
          <summary>
            <Icon name="chevronDown" small />
            Review history ({history.length})
          </summary>
          <ul className="lb-histl">
            {history.map((entry) => (
              <li key={entry.id}>
                <span>{entry.front}</span>
                {entry.area ? <span className="lb-fctag">ENEM {areaLabel(entry.area)}</span> : null}
                <span className="lb-lbl">{entry.result}</span>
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
