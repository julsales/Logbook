import {useCallback, useEffect, useRef, useState} from 'react';
import {ListDueCards, RateCard} from '../../wailsjs/go/main/App';
import {flashcardSurface, ratingAgain, ratingButton} from './studyClasses';
import {primaryButton, secondaryButton} from './classes';
import type {DueCard, ReviewRating} from './types';

type ReviewSessionProps = {
  onError?: (message: string) => void;
  onExit?: () => void;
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

const RATINGS: {value: ReviewRating; label: string; className: string}[] = [
  {value: 'again', label: 'Again', className: ratingAgain},
  {value: 'hard', label: 'Hard', className: ratingButton},
  {value: 'good', label: 'Good', className: ratingButton},
  {value: 'easy', label: 'Easy', className: ratingButton},
];

export function ReviewSession({onError, onExit}: ReviewSessionProps) {
  const [queue, setQueue] = useState<DueCard[]>([]);
  const [current, setCurrent] = useState<DueCard | null>(null);
  const [revealed, setRevealed] = useState(false);
  const [loading, setLoading] = useState(true);
  const [reviewed, setReviewed] = useState(0);
  const [ratingInFlight, setRatingInFlight] = useState(false);
  const preloadRef = useRef<DueCard[]>([]);

  const loadQueue = useCallback(async () => {
    setLoading(true);
    try {
      const due = await ListDueCards(20);
      const normalized = ((due ?? []) as unknown as Record<string, unknown>[]).map(normalizeDueCard);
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

  async function submitRating(ratingValue: ReviewRating) {
    if (!current || ratingInFlight) return;
    const rated = current;
    setRatingInFlight(true);
    try {
      await RateCard(rated.reviewItemId, ratingValue);
      const remaining = queue.filter((card) => card.reviewItemId !== rated.reviewItemId);
      const nextCard = remaining[0] ?? preloadRef.current[0] ?? null;

      setQueue(remaining);
      setCurrent(nextCard);
      setRevealed(false);
      setReviewed((count) => count + 1);

      void ListDueCards(20)
        .then((due) => {
          const normalized = ((due ?? []) as unknown as Record<string, unknown>[]).map(normalizeDueCard);
          preloadRef.current = normalized.filter((card) => card.reviewItemId !== rated.reviewItemId);
          if (!nextCard && preloadRef.current.length > 0) {
            setCurrent(preloadRef.current[0]);
            setQueue(preloadRef.current.slice(1));
            preloadRef.current = [];
          }
        })
        .catch(() => {});
    } catch (err) {
      onError?.(err instanceof Error ? err.message : 'Could not save review.');
    } finally {
      setRatingInFlight(false);
    }
  }

  if (loading) {
    return <p className="flex flex-1 items-center justify-center text-[0.875rem] italic text-[var(--text-secondary)]">Loading due cards...</p>;
  }

  if (!current && reviewed === 0) {
    return (
      <div className="flex flex-1 flex-col items-center justify-center gap-3 px-8 text-center">
        <p className="m-0 text-[1rem] text-[var(--text)]">No cards due right now.</p>
        <div className="flex gap-2">
          <button className={secondaryButton} type="button" onClick={() => { void loadQueue(); }}>Refresh queue</button>
          {onExit ? <button className={secondaryButton} type="button" onClick={onExit}>Back to notes</button> : null}
        </div>
      </div>
    );
  }

  if (!current && reviewed > 0) {
    return (
      <div className="flex flex-1 flex-col items-center justify-center gap-3 px-8 text-center">
        <p className="m-0 font-serif text-[1.5rem] font-semibold text-[var(--text)]">Session complete</p>
        <p className="m-0 text-[0.8125rem] text-[var(--text-secondary)]">Reviewed {reviewed} card{reviewed === 1 ? '' : 's'}</p>
        {onExit ? <button className={primaryButton} type="button" onClick={onExit}>Done</button> : null}
      </div>
    );
  }

  if (!current) return null;

  return (
    <div className="flex flex-1 flex-col items-center justify-center px-6 py-10">
      <div className={`${flashcardSurface} w-full max-w-[640px]`}>
        <div className="mb-4 flex items-center justify-between">
          <p className="m-0 text-[0.75rem] font-semibold uppercase tracking-[0.08em] text-[var(--warning)]">
            {current.state} · {reviewed} reviewed · {queue.length} remaining
          </p>
          {onExit ? <button className={secondaryButton} type="button" onClick={onExit}>Exit</button> : null}
        </div>
        <p className="m-0 text-[0.75rem] font-semibold uppercase tracking-[0.08em] text-[var(--text-muted)]">
          {revealed ? 'Answer' : 'Question'}
        </p>
        <p className="mt-4 mb-6 font-serif text-[1.5rem] leading-snug text-[var(--text)]">{revealed ? current.back : current.front}</p>
        {revealed ? (
          <div className="grid grid-cols-2 gap-2 sm:grid-cols-4" role="group" aria-label="Rate card">
            {RATINGS.map((item) => (
              <button
                key={item.value}
                className={item.className}
                type="button"
                disabled={ratingInFlight}
                onClick={() => { void submitRating(item.value); }}
              >
                {item.label}
              </button>
            ))}
          </div>
        ) : (
          <button className={primaryButton} type="button" onClick={() => setRevealed(true)}>Reveal answer</button>
        )}
      </div>
    </div>
  );
}
