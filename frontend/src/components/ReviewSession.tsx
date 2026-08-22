import {useCallback, useEffect, useState} from 'react';
import {ListDueCards, RateCard} from '../../wailsjs/go/main/App';
import {flashcardSurface, ratingAgain, ratingButton} from './studyClasses';
import {primaryButton, secondaryButton} from './classes';
import type {DueCard} from './types';

type ReviewSessionProps = {
  onError?: (message: string) => void;
};

function normalizeDueCard(raw: Record<string, unknown>): DueCard {
  return {
    reviewItemId: Number(raw.reviewItemId ?? raw.ReviewItemID ?? 0),
    flashcardId: Number(raw.flashcardId ?? raw.FlashcardID ?? 0),
    noteId: Number(raw.noteId ?? raw.NoteID ?? 0),
    front: String(raw.front ?? raw.Front ?? ''),
    back: String(raw.back ?? raw.Back ?? ''),
    dueAt: String(raw.dueAt ?? raw.DueAt ?? ''),
    state: String(raw.state ?? raw.State ?? ''),
  };
}

export function ReviewSession({onError}: ReviewSessionProps) {
  const [queue, setQueue] = useState<DueCard[]>([]);
  const [current, setCurrent] = useState<DueCard | null>(null);
  const [revealed, setRevealed] = useState(false);
  const [loading, setLoading] = useState(true);
  const [rating, setRating] = useState(false);

  const loadQueue = useCallback(async () => {
    setLoading(true);
    try {
      const due = await ListDueCards(20);
      const normalized = (due as unknown as Record<string, unknown>[]).map(normalizeDueCard);
      setQueue(normalized);
      setCurrent(normalized[0] ?? null);
      setRevealed(false);
    } catch (err) {
      onError?.(err instanceof Error ? err.message : 'Could not load due cards.');
    } finally {
      setLoading(false);
    }
  }, [onError]);

  useEffect(() => {
    void loadQueue();
  }, [loadQueue]);

  async function submitRating(ratingValue: 'again' | 'hard' | 'good' | 'easy') {
    if (!current || rating) return;
    setRating(true);
    try {
      await RateCard(current.reviewItemId, ratingValue);
      const remaining = queue.filter((card) => card.reviewItemId !== current.reviewItemId);
      setQueue(remaining);
      setCurrent(remaining[0] ?? null);
      setRevealed(false);
      if (remaining.length === 0) {
        const refreshed = await ListDueCards(20);
        const normalized = (refreshed as unknown as Record<string, unknown>[]).map(normalizeDueCard);
        setQueue(normalized);
        setCurrent(normalized[0] ?? null);
      }
    } catch (err) {
      onError?.(err instanceof Error ? err.message : 'Could not save review.');
    } finally {
      setRating(false);
    }
  }

  if (loading) {
    return <p className="flex flex-1 items-center justify-center text-[0.875rem] italic text-[var(--text-secondary)]">Loading due cards...</p>;
  }

  if (!current) {
    return (
      <div className="flex flex-1 flex-col items-center justify-center gap-3 px-8 text-center">
        <p className="m-0 text-[1rem] text-[var(--text)]">No cards due right now.</p>
        <button className={secondaryButton} type="button" onClick={() => { void loadQueue(); }}>Refresh queue</button>
      </div>
    );
  }

  return (
    <div className="flex flex-1 flex-col items-center justify-center px-6 py-10">
      <div className={`${flashcardSurface} w-full max-w-[640px]`}>
        <p className="m-0 text-[0.75rem] font-semibold uppercase tracking-[0.08em] text-[var(--warning)]">
          {current.state} · {queue.length} due
        </p>
        <p className="mt-4 mb-6 font-serif text-[1.5rem] leading-snug text-[var(--text)]">{current.front}</p>
        {revealed ? (
          <>
            <p className="m-0 text-[0.75rem] font-semibold uppercase tracking-[0.08em] text-[var(--text-muted)]">Answer</p>
            <p className="mt-2 mb-6 text-[1rem] leading-relaxed text-[var(--text-secondary)]">{current.back}</p>
            <div className="grid grid-cols-2 gap-2 sm:grid-cols-4">
              <button className={ratingAgain} disabled={rating} type="button" onClick={() => { void submitRating('again'); }}>Again</button>
              <button className={ratingButton} disabled={rating} type="button" onClick={() => { void submitRating('hard'); }}>Hard</button>
              <button className={ratingButton} disabled={rating} type="button" onClick={() => { void submitRating('good'); }}>Good</button>
              <button className={ratingButton} disabled={rating} type="button" onClick={() => { void submitRating('easy'); }}>Easy</button>
            </div>
          </>
        ) : (
          <button className={primaryButton} type="button" onClick={() => setRevealed(true)}>Show answer</button>
        )}
      </div>
    </div>
  );
}
