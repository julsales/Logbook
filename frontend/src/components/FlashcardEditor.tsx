import {useCallback, useEffect, useRef, useState} from 'react';
import {CreateFlashcard, DeleteFlashcard, ListFlashcards, ListReviewHistory, ReorderFlashcards, UpdateFlashcard} from '../../wailsjs/go/main/App';
import {flashcardSurface, ratingButton} from './studyClasses';
import {primaryButton, scrollArea, secondaryButton} from './classes';
import type {Flashcard, ReviewHistoryEntry} from './types';

const field = 'w-full rounded-[6px] border border-[var(--border)] bg-[var(--surface)] px-3 py-2 text-sm text-[var(--text)] outline-none placeholder:text-[var(--text-muted)] focus:border-[var(--warning)] focus:shadow-[0_0_0_3px_rgba(212,165,116,0.15)]';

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
  const noteIdRef = useRef(noteId);
  noteIdRef.current = noteId;

  const refresh = useCallback(async () => {
    const requestedNoteId = noteId;
    setLoading(true);
    try {
      const [listed, reviewHistory] = await Promise.all([
        ListFlashcards(requestedNoteId),
        ListReviewHistory(requestedNoteId),
      ]);
      if (noteIdRef.current !== requestedNoteId) return;
      setCards((listed as unknown as Record<string, unknown>[]).map(normalizeFlashcard));
      setHistory((reviewHistory as unknown as Record<string, unknown>[]).map(normalizeHistory));
    } catch (err) {
      if (noteIdRef.current !== requestedNoteId) return;
      onError?.(err instanceof Error ? err.message : 'Could not load flashcards.');
    } finally {
      if (noteIdRef.current === requestedNoteId) setLoading(false);
    }
  }, [noteId, onError]);

  useEffect(() => {
    setCards([]);
    setHistory([]);
    setEditingId(null);
    setEditFront('');
    setEditBack('');
    setDraftFront('');
    setDraftBack('');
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
    <div className="mx-auto flex w-full max-w-[720px] flex-col gap-6">
      {(onStartReview || onStartQuiz) ? (
        <div className="flex flex-wrap gap-2">
          {onStartReview ? <button className={secondaryButton} type="button" onClick={onStartReview}>Review due</button> : null}
          {onStartQuiz ? <button className={secondaryButton} type="button" onClick={onStartQuiz}>Start quiz</button> : null}
        </div>
      ) : null}
      <section aria-label="Flashcard list" className="flex flex-col gap-3">
        {cards.length === 0 ? (
          <p className="m-0 text-[0.875rem] italic text-[var(--text-secondary)]">No flashcards yet. Add your first card below.</p>
        ) : null}
        {cards.map((card, index) => (
          <article className={flashcardSurface} key={card.id}>
            {editingId === card.id ? (
              <div className="flex flex-col gap-2">
                <input className={field} value={editFront} aria-label="Flashcard front" onChange={(e) => setEditFront(e.target.value)} />
                <textarea className={`${field} min-h-[96px]`} value={editBack} aria-label="Flashcard back" onChange={(e) => setEditBack(e.target.value)} />
                <div className="flex gap-2">
                  <button className={primaryButton} type="button" onClick={() => { void saveEdit(); }}>Save</button>
                  <button className={secondaryButton} type="button" onClick={() => setEditingId(null)}>Cancel</button>
                </div>
              </div>
            ) : (
              <>
                <p className="m-0 text-[0.75rem] font-semibold uppercase tracking-[0.08em] text-[var(--warning)]">Front</p>
                <p className="mt-1 mb-3 text-[0.9375rem] text-[var(--text)]">{card.front}</p>
                <p className="m-0 text-[0.75rem] font-semibold uppercase tracking-[0.08em] text-[var(--text-muted)]">Back</p>
                <p className="mt-1 mb-3 text-[0.9375rem] text-[var(--text-secondary)]">{card.back}</p>
                <div className="flex flex-wrap gap-2">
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

      <section aria-label="Add flashcard" className={`${flashcardSurface} flex flex-col gap-2`}>
        <h3 className="m-0 text-[0.8125rem] font-semibold uppercase tracking-[0.08em] text-[var(--text-secondary)]">New card</h3>
        <input className={field} placeholder="Question or prompt" value={draftFront} onChange={(e) => setDraftFront(e.target.value)} />
        <textarea className={`${field} min-h-[96px]`} placeholder="Answer" value={draftBack} onChange={(e) => setDraftBack(e.target.value)} />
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
