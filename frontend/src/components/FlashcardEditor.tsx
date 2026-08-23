import {useCallback, useEffect, useState} from 'react';
import {CreateFlashcard, DeleteFlashcard, ListFlashcards, ListReviewHistory, ReorderFlashcards, UpdateFlashcard} from '../../wailsjs/go/main/App';
import {flashcardTile, ratingButton} from './studyClasses';
import {primaryButton, scrollArea, secondaryButton} from './classes';
import type {Flashcard, ReviewHistoryEntry} from './types';

const field = 'w-full rounded-[6px] border border-[var(--border)] bg-[var(--surface)] px-2.5 py-1.5 text-[0.8125rem] text-[var(--text)] outline-none placeholder:text-[var(--text-muted)] focus:border-[var(--warning)] focus:shadow-[0_0_0_3px_rgba(212,165,116,0.15)]';
type FlashcardEditorProps = {
  noteId: number;
  onError?: (message: string) => void;
  onStartReview?: () => void;
  onStartQuiz?: () => void;
};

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
  };
}

export function FlashcardEditor({noteId, onError, onStartReview, onStartQuiz}: FlashcardEditorProps) {
  const [cards, setCards] = useState<Flashcard[]>([]);
  const [history, setHistory] = useState<ReviewHistoryEntry[]>([]);
  const [loading, setLoading] = useState(true);
  const [draftFront, setDraftFront] = useState('');
  const [draftBack, setDraftBack] = useState('');
  const [editingId, setEditingId] = useState<number | null>(null);
  const [editFront, setEditFront] = useState('');
  const [editBack, setEditBack] = useState('');

  const refresh = useCallback(async () => {
    setLoading(true);
    try {
      const [listed, reviewHistory] = await Promise.all([
        ListFlashcards(noteId),
        ListReviewHistory(noteId),
      ]);
      setCards(((listed ?? []) as unknown as Record<string, unknown>[]).map(normalizeFlashcard));
      setHistory(((reviewHistory ?? []) as unknown as Record<string, unknown>[]).map(normalizeHistory));
    } catch (err) {
      onError?.(err instanceof Error ? err.message : 'Could not load flashcards.');
    } finally {
      setLoading(false);
    }
  }, [noteId, onError]);

  useEffect(() => {
    void refresh();
  }, [refresh]);

  async function addCard() {
    const front = draftFront.trim();
    const back = draftBack.trim();
    if (!front || !back) return;
    try {
      await CreateFlashcard(noteId, front, back);
      setDraftFront('');
      setDraftBack('');
      await refresh();
    } catch (err) {
      onError?.(err instanceof Error ? err.message : 'Could not create flashcard.');
    }
  }

  async function saveEdit() {
    if (editingId == null) return;
    try {
      await UpdateFlashcard(editingId, editFront.trim(), editBack.trim());
      setEditingId(null);
      await refresh();
    } catch (err) {
      onError?.(err instanceof Error ? err.message : 'Could not update flashcard.');
    }
  }

  async function removeCard(id: number) {
    try {
      await DeleteFlashcard(id);
      await refresh();
    } catch (err) {
      onError?.(err instanceof Error ? err.message : 'Could not delete flashcard.');
    }
  }

  async function moveCard(index: number, direction: -1 | 1) {
    const target = index + direction;
    if (target < 0 || target >= cards.length) return;
    const reordered = [...cards];
    const [item] = reordered.splice(index, 1);
    reordered.splice(target, 0, item);
    try {
      await ReorderFlashcards(noteId, reordered.map((card) => card.id));
      setCards(reordered);
    } catch (err) {
      onError?.(err instanceof Error ? err.message : 'Could not reorder flashcards.');
    }
  }

  if (loading) {
    return <p className="text-[0.875rem] italic text-[var(--text-secondary)]">Loading flashcards...</p>;
  }

  return (
    <div className="mx-auto flex w-full max-w-[720px] flex-col gap-4">
      {(onStartReview || onStartQuiz) ? (
        <div className="flex flex-wrap gap-2">
          {onStartReview ? <button className={secondaryButton} type="button" onClick={onStartReview}>Review due</button> : null}
          {onStartQuiz ? <button className={secondaryButton} type="button" onClick={onStartQuiz}>Start quiz</button> : null}
        </div>
      ) : null}
      <section aria-label="Flashcard list" className="grid grid-cols-1 gap-3 sm:grid-cols-2">
        {cards.length === 0 ? (
          <p className="m-0 sm:col-span-2 text-[0.875rem] italic text-[var(--text-secondary)]">No flashcards yet. Add your first card below.</p>
        ) : null}
        {cards.map((card, index) => (
          <article className={`${flashcardTile} flex min-h-0 flex-col overflow-hidden`} key={card.id}>
            {editingId === card.id ? (
              <div className="flex h-full flex-col gap-1.5">
                <input className={field} value={editFront} aria-label="Flashcard front" onChange={(e) => setEditFront(e.target.value)} />
                <textarea className={`${field} min-h-0 flex-1`} value={editBack} aria-label="Flashcard back" onChange={(e) => setEditBack(e.target.value)} />
                <div className="flex gap-1.5">
                  <button className={primaryButton} type="button" onClick={() => { void saveEdit(); }}>Save</button>
                  <button className={secondaryButton} type="button" onClick={() => setEditingId(null)}>Cancel</button>
                </div>
              </div>
            ) : (
              <>
                <div className="flex min-h-0 flex-1 flex-col gap-2">
                  <div className="min-h-0 flex-1">
                    <p className="m-0 text-[0.625rem] font-semibold uppercase tracking-[0.08em] text-[var(--warning)]">Front</p>
                    <p className="mt-1 mb-0 line-clamp-3 text-[0.875rem] leading-snug text-[var(--text)]">{card.front}</p>
                  </div>
                  <div className="min-h-0 flex-1 border-t border-[var(--border)] pt-2">
                    <p className="m-0 text-[0.625rem] font-semibold uppercase tracking-[0.08em] text-[var(--text-muted)]">Back</p>
                    <p className="mt-1 mb-0 line-clamp-3 text-[0.875rem] leading-snug text-[var(--text-secondary)]">{card.back}</p>
                  </div>
                </div>
                <div className="mt-2 flex flex-wrap gap-1.5">
                  <button className={ratingButton} type="button" onClick={() => { setEditingId(card.id); setEditFront(card.front); setEditBack(card.back); }}>Edit</button>
                  <button className={ratingButton} type="button" disabled={index === 0} onClick={() => { void moveCard(index, -1); }}>Up</button>
                  <button className={ratingButton} type="button" disabled={index === cards.length - 1} onClick={() => { void moveCard(index, 1); }}>Down</button>
                  <button className={ratingButton} type="button" onClick={() => { void removeCard(card.id); }}>Delete</button>
                </div>
              </>
            )}
          </article>
        ))}
      </section>

      <section aria-label="Add flashcard" className={`${flashcardTile} flex aspect-auto flex-col gap-1.5 sm:max-w-[calc(50%-0.375rem)]`}>
        <h3 className="m-0 text-[0.6875rem] font-semibold uppercase tracking-[0.08em] text-[var(--text-secondary)]">New card</h3>
        <input className={field} placeholder="Question or prompt" value={draftFront} onChange={(e) => setDraftFront(e.target.value)} />
        <textarea className={`${field} min-h-[72px]`} placeholder="Answer" value={draftBack} onChange={(e) => setDraftBack(e.target.value)} />
        <button className={`${primaryButton} self-start`} type="button" onClick={() => { void addCard(); }}>Add flashcard</button>
      </section>

      {history.length > 0 ? (
        <section aria-label="Review history" className="flex flex-col gap-2">
          <h3 className="m-0 text-[0.8125rem] font-semibold uppercase tracking-[0.08em] text-[var(--text-secondary)]">Review history</h3>
          <ul className={`${scrollArea} m-0 max-h-48 list-none overflow-y-auto rounded-[6px] border border-[var(--border)] p-0`}>
            {history.map((entry) => (
              <li className="border-b border-[var(--border)] px-3 py-2 text-[0.8125rem] last:border-b-0" key={entry.id}>
                <span className="font-semibold text-[var(--warning)]">{entry.result}</span>
                <span className="text-[var(--text-muted)]"> · </span>
                <span className="text-[var(--text-secondary)]">{entry.front}</span>
              </li>
            ))}
          </ul>
        </section>
      ) : null}
    </div>
  );
}
