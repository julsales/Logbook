import {useCallback, useEffect, useRef, useState} from 'react';
import {ListDueCards, PreviewCardRatings, RateCard} from '../../wailsjs/go/main/App';
import {flashcardSurface} from './studyClasses';
import {StudyIndicators} from '../ml/StudyIndicators';
import {primaryButton, ratingAgain, ratingEasy, ratingGood, ratingHard, secondaryButton} from './classes';
import type {DueCard, ReviewRating} from './types';

type ReviewSessionProps = {
  onError?: (message: string) => void;
  onExit?: () => void;
};

type IntervalPreview = {
  rating: ReviewRating;
  label: string;
};

const RATINGS: {value: ReviewRating; label: string; className: string; key: string}[] = [
  {value: 'again', label: 'Again', className: ratingAgain, key: '1'},
  {value: 'hard', label: 'Hard', className: ratingHard, key: '2'},
  {value: 'good', label: 'Good', className: ratingGood, key: '3'},
  {value: 'easy', label: 'Easy', className: ratingEasy, key: '4'},
];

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

/** Anki-style relative interval from an absolute due timestamp. */
export function formatIntervalLabel(dueAt: string, now = Date.now()): string {
  const due = Date.parse(dueAt);
  if (Number.isNaN(due)) return '—';
  const deltaMs = Math.max(0, due - now);
  if (deltaMs < 60_000) return '<1m';
  const minutes = Math.round(deltaMs / 60_000);
  if (minutes < 60) return `${minutes}m`;
  const hours = Math.round(minutes / 60);
  if (hours < 24) return `${hours}h`;
  const days = Math.round(hours / 24);
  if (days < 30) return `${days}d`;
  const months = Math.round(days / 30);
  if (months < 12) return `${months}mo`;
  return `${Math.round(months / 12)}y`;
}

export function ReviewSession({onError, onExit}: ReviewSessionProps) {
  const [queue, setQueue] = useState<DueCard[]>([]);
  const [current, setCurrent] = useState<DueCard | null>(null);
  const [revealed, setRevealed] = useState(false);
  const [loading, setLoading] = useState(true);
  const [reviewed, setReviewed] = useState(0);
  const [ratingInFlight, setRatingInFlight] = useState(false);
  const [intervals, setIntervals] = useState<Partial<Record<ReviewRating, string>>>({});
  const preloadRef = useRef<DueCard[]>([]);
  const revealedRef = useRef(false);
  const ratingInFlightRef = useRef(false);

  revealedRef.current = revealed;

  const loadQueue = useCallback(async () => {
    setLoading(true);
    try {
      const due = await ListDueCards(20);
      const normalized = ((due ?? []) as unknown as Record<string, unknown>[]).map(normalizeDueCard);
      setQueue(normalized);
      setCurrent(normalized[0] ?? null);
      setRevealed(false);
      setIntervals({});
    } catch (err) {
      onError?.(err instanceof Error ? err.message : 'Could not load due cards.');
    } finally {
      setLoading(false);
    }
  }, [onError]);

  useEffect(() => {
    void loadQueue();
  }, [loadQueue]);

  useEffect(() => {
    if (!current) {
      setIntervals({});
      return;
    }
    let cancelled = false;
    void PreviewCardRatings(current.reviewItemId)
      .then((previews) => {
        if (cancelled) return;
        const next: Partial<Record<ReviewRating, string>> = {};
        for (const preview of (previews ?? []) as unknown as IntervalPreview[]) {
          const rating = String(preview.rating ?? (preview as unknown as {Rating?: string}).Rating ?? '') as ReviewRating;
          const dueAt = String((preview as unknown as {dueAt?: string; DueAt?: string}).dueAt
            ?? (preview as unknown as {DueAt?: string}).DueAt
            ?? '');
          if (rating) next[rating] = formatIntervalLabel(dueAt);
        }
        setIntervals(next);
      })
      .catch(() => {
        if (!cancelled) setIntervals({});
      });
    return () => {
      cancelled = true;
    };
  }, [current?.reviewItemId]);

  async function submitRating(ratingValue: ReviewRating) {
    if (!current || ratingInFlightRef.current) return;
    const rated = current;
    ratingInFlightRef.current = true;
    setRatingInFlight(true);
    try {
      await RateCard(rated.reviewItemId, ratingValue);
      const remaining = queue.filter((card) => card.reviewItemId !== rated.reviewItemId);
      const nextCard = remaining[0] ?? preloadRef.current[0] ?? null;

      setQueue(remaining);
      setCurrent(nextCard);
      setRevealed(false);
      setIntervals({});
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
      ratingInFlightRef.current = false;
      setRatingInFlight(false);
    }
  }

  useEffect(() => {
    function onKeyDown(event: KeyboardEvent) {
      if (event.target instanceof HTMLInputElement || event.target instanceof HTMLTextAreaElement) return;
      if (!current || ratingInFlightRef.current) return;

      if (!revealedRef.current && (event.key === ' ' || event.key === 'Enter')) {
        event.preventDefault();
        setRevealed(true);
        return;
      }
      if (!revealedRef.current) return;

      const keyed = RATINGS.find((item) => item.key === event.key)?.value;
      if (keyed) {
        event.preventDefault();
        void submitRating(keyed);
        return;
      }
      if (event.key === ' ' || event.key === 'Enter') {
        event.preventDefault();
        void submitRating('good');
      }
    }
    window.addEventListener('keydown', onKeyDown);
    return () => window.removeEventListener('keydown', onKeyDown);
    // submitRating closes over current/queue; rebind when the active card changes.
  }, [current, queue]);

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
        <StudyIndicators />
      </div>
    );
  }

  if (!current && reviewed > 0) {
    return (
      <div className="flex flex-1 flex-col items-center justify-center gap-3 px-8 text-center">
        <p className="m-0 font-serif text-[1.5rem] font-semibold text-[var(--text)]">Session complete</p>
        <p className="m-0 text-[0.8125rem] text-[var(--text-secondary)]">Reviewed {reviewed} card{reviewed === 1 ? '' : 's'}</p>
        {onExit ? <button className={primaryButton} type="button" onClick={onExit}>Done</button> : null}
        <StudyIndicators />
      </div>
    );
  }

  if (!current) return null;

  const remaining = Math.max(queue.length - 1, 0) + 1;

  return (
    <div className="flex flex-1 flex-col px-6 py-6">
      <div className="mb-4 flex items-center justify-between gap-3">
        <p className="m-0 text-[0.75rem] font-semibold uppercase tracking-[0.08em] text-[var(--text-muted)]">
          {reviewed} done · {remaining} left
        </p>
        {onExit ? <button className={secondaryButton} type="button" onClick={onExit}>Exit</button> : null}
      </div>

      <div className="flex flex-1 flex-col items-center justify-center">
        <div className={`${flashcardSurface} flex w-full max-w-[520px] min-h-[280px] flex-col px-6 py-7`}>
          <p className="m-0 text-[0.6875rem] font-semibold uppercase tracking-[0.08em] text-[var(--text-muted)]">Front</p>
          <p className="mt-3 mb-0 font-serif text-[1.375rem] leading-snug text-[var(--text)]">{current.front}</p>

          {revealed ? (
            <>
              <div className="my-5 border-t border-[var(--border)]" />
              <p className="m-0 text-[0.6875rem] font-semibold uppercase tracking-[0.08em] text-[var(--warning)]">Back</p>
              <p className="mt-3 mb-0 font-serif text-[1.25rem] leading-snug text-[var(--text-secondary)]">{current.back}</p>
            </>
          ) : (
            <p className="mt-auto mb-0 pt-10 text-[0.8125rem] italic text-[var(--text-muted)]">Press Space to show the answer</p>
          )}
        </div>

        <div className="mt-5 w-full max-w-[520px]">
          {revealed ? (
            <div className="grid grid-cols-2 gap-2 sm:grid-cols-4" role="group" aria-label="Rate card">
              {RATINGS.map((item) => (
                <button
                  key={item.value}
                  className={`${item.className} flex flex-col items-center gap-1 py-3`}
                  type="button"
                  disabled={ratingInFlight}
                  onClick={() => { void submitRating(item.value); }}
                >
                  <span className="text-[0.6875rem] font-normal text-[var(--text-muted)]">{intervals[item.value] ?? '…'}</span>
                  <span>{item.label}</span>
                </button>
              ))}
            </div>
          ) : (
            <button className={`${primaryButton} w-full py-3`} type="button" onClick={() => setRevealed(true)}>
              Show answer
            </button>
          )}
        </div>
      </div>
    </div>
  );
}
