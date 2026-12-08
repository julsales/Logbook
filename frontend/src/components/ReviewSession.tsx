import {useCallback, useEffect, useId, useRef, useState} from 'react';
import {PreviewCardRatings, RateCard} from '../../wailsjs/go/main/App';
import {formatIntervalLabel, listDueCards, startWith} from '../lib/review';
import type {ReviewScope} from '../lib/review';
import {t as translate, useT} from '../i18n';
import type {MessageKey} from '../i18n';
import {Icon} from './ui/Icon';
import type {IconName} from './ui/Icon';
import {Loading, Skeleton} from './ui/Skeleton';
import type {DueCard, ReviewRating} from './types';

export {formatIntervalLabel};

export type ReviewProgress = {
  reviewed: number;
  remaining: number;
  /** The cards left, in order, with the ones rated Again back in. */
  queue: DueCard[];
};

type ReviewSessionProps = {
  /** The notebook or note under review; leave out to review every due card. */
  scope?: ReviewScope | null;
  /** The card to open the session with, when the reader picked one. */
  firstReviewItemId?: number;
  /** Cards already done in a session that is being continued. */
  initialReviewed?: number;
  /** The cards left in a session that is being continued; they are not loaded again. */
  initialQueue?: DueCard[];
  onError?: (message: string) => void;
  onExit?: (progress: ReviewProgress) => void;
};

type RatingOption = {value: ReviewRating; label: MessageKey; tone: string; key: string; icon: IconName};

const AGAIN: RatingOption = {value: 'again', label: 'study.again', tone: 'a', key: '1', icon: 'undo'};

/** The ratings that only mark the card; Next saves the one that is marked. */
const MARKS: RatingOption[] = [
  {value: 'hard', label: 'study.hard', tone: 'h', key: '2', icon: 'alert'},
  {value: 'good', label: 'study.good', tone: 'g', key: '3', icon: 'check'},
  {value: 'easy', label: 'study.easy', tone: 'e', key: '4', icon: 'bolt'},
];

/** Text this long gets the smaller hand of the deck cards, so it fits the card. */
const LONG_TEXT = 160;

function readPreviews(previews: unknown): Partial<Record<ReviewRating, string>> {
  const labels: Partial<Record<ReviewRating, string>> = {};
  for (const preview of (previews ?? []) as Record<string, unknown>[]) {
    const rating = String(preview.rating ?? preview.Rating ?? '') as ReviewRating;
    if (rating) labels[rating] = formatIntervalLabel(String(preview.dueAt ?? preview.DueAt ?? ''));
  }
  return labels;
}

/**
 * A flashcard review: the front, a flip, a rating and Next. Good comes marked,
 * so Next works at once. Only Again brings a card back: it turns to its front
 * and returns at the end of the session.
 */
export function ReviewSession({
  scope = null,
  firstReviewItemId,
  initialReviewed = 0,
  initialQueue,
  onError,
  onExit,
}: ReviewSessionProps) {
  const t = useT();
  const resumedRef = useRef(initialQueue);
  const [queue, setQueue] = useState<DueCard[]>(initialQueue ?? []);
  const [flipped, setFlipped] = useState(false);
  const [rating, setRating] = useState<ReviewRating>('good');
  const [loading, setLoading] = useState(!initialQueue);
  const [reviewed, setReviewed] = useState(initialReviewed);
  const [saving, setSaving] = useState(false);
  const [intervals, setIntervals] = useState<Partial<Record<ReviewRating, string>>>({});
  // Counts every rating saved, so the intervals of a card that came back are read again.
  const [turn, setTurn] = useState(0);
  // Counts the changes of card, so every card after the first slides in.
  const [advances, setAdvances] = useState(0);
  const savingRef = useRef(false);
  const actedRef = useRef(false);
  const showRef = useRef<HTMLButtonElement>(null);
  const nextRef = useRef<HTMLButtonElement>(null);
  const ratingName = useId();
  const onErrorRef = useRef(onError);
  onErrorRef.current = onError;

  const current = queue[0] ?? null;
  const currentId = current?.reviewItemId;

  useEffect(() => {
    if (resumedRef.current) return;
    let active = true;
    setLoading(true);
    listDueCards(scope)
      .then((cards) => {
        if (active) setQueue(startWith(cards, firstReviewItemId));
      })
      .catch((err) => {
        if (active) onErrorRef.current?.(err instanceof Error ? err.message : translate('study.loadDueFailed'));
      })
      .finally(() => {
        if (active) setLoading(false);
      });
    return () => {
      active = false;
    };
  }, [scope, firstReviewItemId]);

  useEffect(() => {
    setIntervals({});
    if (!currentId) return;
    let active = true;
    Promise.resolve(PreviewCardRatings(currentId))
      .then((previews) => {
        if (active) setIntervals(readPreviews(previews));
      })
      .catch(() => {});
    return () => {
      active = false;
    };
  }, [currentId, turn]);

  // Focus follows the step, so Space and Enter act on the control in view.
  useEffect(() => {
    if (!actedRef.current) return;
    (flipped ? nextRef : showRef).current?.focus();
  }, [flipped, currentId, turn]);

  const flip = useCallback(() => {
    actedRef.current = true;
    setFlipped(true);
  }, []);

  const rate = useCallback(
    async (value: ReviewRating) => {
      const card = queue[0];
      if (!card || savingRef.current) return;
      actedRef.current = true;
      savingRef.current = true;
      setSaving(true);
      try {
        await RateCard(card.reviewItemId, value);
        const rest = queue.slice(1);
        setQueue(value === 'again' ? [...rest, card] : rest);
        if (value !== 'again') setReviewed((count) => count + 1);
        if (rest.length > 0) setAdvances((count) => count + 1);
        setTurn((count) => count + 1);
        setFlipped(false);
        setRating('good');
      } catch (err) {
        onErrorRef.current?.(err instanceof Error ? err.message : translate('study.saveReviewFailed'));
      } finally {
        savingRef.current = false;
        setSaving(false);
      }
    },
    [queue],
  );

  useEffect(() => {
    function onKeyDown(event: KeyboardEvent) {
      if (event.defaultPrevented || event.ctrlKey || event.metaKey || event.altKey) return;
      if (!current || savingRef.current) return;
      const target = event.target instanceof HTMLElement ? event.target : null;
      if (target?.isContentEditable || target?.closest('textarea, select, input:not([type="radio"])')) return;

      const activates = event.key === ' ' || event.key === 'Enter';
      // A focused button answers Space and Enter itself, and a radio answers Space.
      const ownKey =
        activates && Boolean(target?.closest('button, a[href]') || (event.key === ' ' && target?.closest('input')));

      if (!flipped) {
        if (!activates || ownKey) return;
        event.preventDefault();
        flip();
        return;
      }
      if (event.key === AGAIN.key) {
        event.preventDefault();
        void rate('again');
        return;
      }
      const mark = MARKS.find((option) => option.key === event.key);
      if (mark) {
        event.preventDefault();
        setRating(mark.value);
        return;
      }
      if (activates && !ownKey) {
        event.preventDefault();
        void rate(rating);
      }
    }
    window.addEventListener('keydown', onKeyDown);
    return () => window.removeEventListener('keydown', onKeyDown);
  }, [current, flipped, rating, flip, rate]);

  function exit() {
    onExit?.({reviewed, remaining: queue.length, queue});
  }

  if (loading) {
    return (
      <div className="lb-focus fdone">
        <Loading label={t('study.loadingDue')} className="lb-skc card">
          <Skeleton title lines={3} />
        </Loading>
      </div>
    );
  }

  if (!current) {
    const finished = reviewed > 0;
    return (
      <div className="lb-focus fdone">
        <h1 className="lb-h1">{finished ? t('study.sessionComplete') : t('study.noCardsNow')}</h1>
        <p className="lb-lbl">
          {finished
            ? t('study.reviewedCards', {cards: t('common.card', {count: reviewed})})
            : scope
              ? t('study.nothingIn', {scope: scope.label})
              : t('study.cardsComeBack')}
        </p>
        {onExit ? (
          <button className="lb-btn p" type="button" onClick={exit}>
            {finished ? t('study.done') : t('study.backToStudy')}
          </button>
        ) : null}
      </div>
    );
  }

  const last = queue.length === 1;
  const long = Math.max(current.front.length, current.back.length) > LONG_TEXT;

  return (
    <div className="lb-focus">
      <h1 className="lb-vh">{t('study.reviewHeading', {scope: scope ? `: ${scope.label}` : ''})}</h1>
      <div className="lb-fh">
        {onExit ? (
          <button className="lb-btn g" type="button" onClick={exit}>
            <Icon name="close" small />
            {t('study.exit')}
          </button>
        ) : (
          <span />
        )}
        <p className="lb-lbl" aria-live="polite">
          {t('study.progress', {reviewed, left: queue.length})}
        </p>
      </div>

      {/* A click on the card turns it, as Show answer does for the keyboard. */}
      <div
        className={`lb-flip${advances > 0 ? ' in' : ''}${long ? ' long' : ''}`}
        key={current.reviewItemId}
        data-flipped={flipped}
        onClick={flipped ? undefined : flip}
      >
        <div className="lb-flipi">
          <section className="lb-rcard ff" aria-label={t('study.frontOfCard')} aria-hidden={flipped ? true : undefined}>
            <p className="lb-hand">{t('study.front')}</p>
            <p className="lb-rq">{current.front}</p>
          </section>
          <section className="lb-rcard fb" aria-label={t('study.backOfCard')} aria-hidden={flipped ? undefined : true}>
            <p className="lb-hand">{t('study.back')}</p>
            <p className="lb-rq">{current.back}</p>
          </section>
        </div>
      </div>

      <div className="lb-ract">
        {flipped ? (
          <div className="lb-rback">
            <div className="lb-rates" role="group" aria-label={t('study.rateCard')}>
              <button
                className={`lb-rate ${AGAIN.tone}`}
                type="button"
                disabled={saving}
                onClick={() => void rate('again')}
              >
                <Icon name={AGAIN.icon} small />
                {t(AGAIN.label)} <kbd className="lb-kbd">{AGAIN.key}</kbd>
                <RatingInterval label={intervals.again} />
              </button>
              {MARKS.map((option) => (
                <label className={`lb-rate ${option.tone}`} key={option.value}>
                  <input
                    className="lb-vh"
                    type="radio"
                    name={ratingName}
                    checked={rating === option.value}
                    disabled={saving}
                    onChange={() => setRating(option.value)}
                  />
                  <Icon name={option.icon} small />
                  {t(option.label)} <kbd className="lb-kbd">{option.key}</kbd>
                  <RatingInterval label={intervals[option.value]} />
                </label>
              ))}
            </div>
            <button
              ref={nextRef}
              className="lb-btn p lb-rnx"
              type="button"
              disabled={saving}
              onClick={() => void rate(rating)}
            >
              {last ? t('study.finish') : t('study.nextCard')}
              <Icon name={last ? 'check' : 'arrowRight'} small />
            </button>
          </div>
        ) : (
          <button ref={showRef} className="lb-btn p lb-rshow" type="button" onClick={flip}>
            {t('study.showAnswer')} <kbd className="lb-kbd">{t('study.space')}</kbd>
          </button>
        )}
      </div>
    </div>
  );
}

/** When the card comes back with this rating; empty until the schedule answers. */
function RatingInterval({label}: {label?: string}) {
  const t = useT();
  return (
    <span className="lb-lbl">
      {label ? <span className="lb-vh">{t('study.backIn')}</span> : null}
      {label ?? ''}
    </span>
  );
}
