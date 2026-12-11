import {useEffect, useRef, useState} from 'react';
import {t as translate, useT} from '../../i18n';
import {ListNotesOutOfReview, SetNoteInReview} from '../../../wailsjs/go/main/App';
import type {Notebook, NotePlacement} from '../../lib/notebooks';
import {notebookTitle} from '../../lib/notebooks';
import {countDueByNote, dueByNotebook, listDueCards, notebookNoteIds, totalDue} from '../../lib/review';
import type {PausedReview, ReviewScope} from '../../lib/review';
import {NotebookIcon} from '../notebooks/NotebookIcon';
import type {DueCard, NoteSummary} from '../types';
import {Icon} from '../ui/Icon';
import {Loading, Skeleton, SkeletonRows} from '../ui/Skeleton';
import {NotePickerDialog} from './NotePickerDialog';
import {ReviewChoice} from './ReviewChoice';

export type StudyHubProps = {
  notes: NoteSummary[];
  notebooks: Notebook[];
  placements: Map<number, NotePlacement>;
  /** The review left before its last card, if any. */
  paused?: PausedReview | null;
  /** Starts a review of everything, of a notebook or of a note, optionally from one card. */
  onStartReview: (scope: ReviewScope | null, firstReviewItemId?: number) => void;
  onContinue?: () => void;
  /** Opens the note's flashcards with a new card ready to write. */
  onNewFlashcards: (noteId: number) => void;
  onManageFlashcards: (noteId: number) => void;
  /** Puts a notebook in or out of the review. */
  onSetInReview: (notebook: Notebook, inReview: boolean) => Promise<void>;
  onError?: (message: string) => void;
};

/** The rows of To review before the rest is opened. */
const PREVIEW_CARDS = 4;

async function readLeftOutNotes(): Promise<number[]> {
  return (await ListNotesOutOfReview()) ?? [];
}

/**
 * Study: what is due and where. From here a review starts on everything, on
 * one notebook or on the note of one card; a paused review continues; and new
 * cards are written in the note they belong to.
 */
export function StudyHub({
  notes,
  notebooks,
  placements,
  paused = null,
  onStartReview,
  onContinue,
  onNewFlashcards,
  onManageFlashcards,
  onSetInReview,
  onError,
}: StudyHubProps) {
  const t = useT();
  /** Undefined until the due cards are read, and when the read fails. */
  const [cards, setCards] = useState<DueCard[] | undefined>(undefined);
  /** How many cards are due in each note: the list above stops at its limit, this does not. */
  const [counts, setCounts] = useState<Record<number, number> | undefined>(undefined);
  const [failed, setFailed] = useState(false);
  const [picking, setPicking] = useState<'new' | 'manage' | null>(null);
  /** The notes left out one by one. Undefined until read, and when the read fails. */
  const [leftOutNotes, setLeftOutNotes] = useState<Set<number> | undefined>(undefined);
  /** Bumped when the choice of what to review changes, to read the cards again. */
  const [choice, setChoice] = useState(0);
  /** True when To review lists every card, not only the first ones. */
  const [listOpen, setListOpen] = useState(false);
  const onErrorRef = useRef(onError);
  onErrorRef.current = onError;

  useEffect(() => {
    let active = true;
    readLeftOutNotes()
      .then((ids) => {
        if (active) setLeftOutNotes(new Set(ids));
      })
      .catch((err) => {
        if (!active) return;
        // Unknown is not "none": no note is shown as ticked.
        setLeftOutNotes(undefined);
        onErrorRef.current?.(err instanceof Error && err.message ? err.message : translate('study.loadChoiceFailed'));
      });
    Promise.all([listDueCards(), countDueByNote()])
      .then(([list, byNote]) => {
        if (!active) return;
        setCards(list);
        setCounts(byNote);
        setFailed(false);
      })
      .catch((err) => {
        if (active) {
          // Cards read before a change of choice may be out of review now.
          setCards(undefined);
          setCounts(undefined);
          setFailed(true);
          onErrorRef.current?.(err instanceof Error && err.message ? err.message : translate('study.loadDueFailed'));
        }
      });
    return () => {
      active = false;
    };
  }, [choice]);

  async function setNotebookInReview(notebook: Notebook, inReview: boolean) {
    await onSetInReview(notebook, inReview);
    setChoice((current) => current + 1);
  }

  async function setNotesInReview(noteIds: number[], inReview: boolean) {
    try {
      for (const noteId of noteIds) await SetNoteInReview(noteId, inReview);
    } catch (err) {
      onErrorRef.current?.(err instanceof Error && err.message ? err.message : translate('note.reviewChoiceFailed'));
    }
    setChoice((current) => current + 1);
  }

  const loading = cards === undefined && !failed;
  const due = counts ? totalDue(counts) : undefined;
  const withDue = counts ? dueByNotebook(notebooks, counts) : [];
  const titles = new Map(notes.map((note) => [note.id, note.title]));
  const noNotes = notes.length === 0;
  const needsNote = noNotes ? t('study.writeNoteFirst') : undefined;
  // A note inside a notebook that is out is not counted a second time.
  const notebooksOut = notebooks.filter((notebook) => notebook.outOfReview).length;
  const notesOut = notebooks
    .filter((notebook) => !notebook.outOfReview)
    .flatMap(notebookNoteIds)
    .filter((id) => leftOutNotes?.has(id)).length;
  const outParts = [
    notebooksOut > 0 ? t('study.notebookCount', {count: notebooksOut}) : '',
    notesOut > 0 ? t('common.note', {count: notesOut}) : '',
  ].filter(Boolean);

  return (
    <div className="lb-scroll">
      <div className="lb-page">
        <header className="lb-ph">
          <div className="lb-pht">
            <p className="lb-eyebrow">{t('study.eyebrow')}</p>
            <h1 className="lb-h1">{t('study.title')}</h1>
            <p className="lb-lbl">{t('study.lead')}</p>
          </div>
          <button
            className="lb-btn"
            type="button"
            disabled={noNotes}
            title={needsNote}
            onClick={() => setPicking('new')}
          >
            <Icon name="plus" small />
            {t('study.newFlashcards')}
          </button>
          <button
            className="lb-btn"
            type="button"
            disabled={noNotes}
            title={needsNote}
            onClick={() => setPicking('manage')}
          >
            <Icon name="study" small />
            {t('study.manageFlashcards')}
          </button>
          <button className="lb-btn p" type="button" disabled={!due} onClick={() => onStartReview(null)}>
            <Icon name="repeat" small />
            {t('study.startReview')}
          </button>
        </header>

        <section className="lb-stsum" aria-label={t('study.reviewSummary')}>
          <div className="lb-stc">
            <p className="lb-lbl" id="study-due">
              {t('study.cardsDue')}
            </p>
            <output className="lb-stn" aria-labelledby="study-due">
              {due ?? '–'}
            </output>
            {outParts.length > 0 ? <p className="lb-lbl">{t('study.leftOut', {parts: outParts.join(', ')})}</p> : null}
            {paused && onContinue ? (
              <p className="lb-lbl">
                {t('study.lastSession', {
                  scope: paused.scope ? ` (${paused.scope.label})` : '',
                  reviewed: paused.reviewed,
                  total: paused.reviewed + paused.remaining,
                })}
                <button className="lb-stln" type="button" onClick={onContinue}>
                  {t('study.continue')}
                </button>
              </p>
            ) : (
              <p className="lb-lbl">{due === 0 ? t('study.nothingToReview') : t('study.noSessionPaused')}</p>
            )}
          </div>
          <div className="lb-stc">
            <p className="lb-lbl" id="study-notebooks">
              {t('study.notebooksAvailable')}
            </p>
            {withDue.length > 0 ? (
              <ul className="lb-stg" aria-labelledby="study-notebooks">
                {withDue.map(({notebook, count}) => {
                  const title = notebookTitle(notebook);
                  return (
                    <li key={notebook.loose ? '\u0000loose' : notebook.name}>
                      <button
                        className="lb-sttag"
                        type="button"
                        aria-label={t('study.reviewNotebook', {title, cards: t('common.card', {count})})}
                        onClick={() =>
                          // Only the notes in the queue: a note left out stays out.
                          onStartReview({label: title, noteIds: notebookNoteIds(notebook).filter((id) => counts?.[id])})
                        }
                      >
                        <NotebookIcon notebook={notebook} />
                        {title}
                        <span className="lb-stcount">{count}</span>
                      </button>
                    </li>
                  );
                })}
              </ul>
            ) : loading ? (
              <Skeleton lines={2} />
            ) : (
              <p className="lb-lbl">{cards === undefined ? t('study.cardsNotRead') : t('study.notebookAppears')}</p>
            )}
          </div>
        </section>

        <ReviewChoice
          notebooks={notebooks}
          notes={notes}
          leftOutNotes={leftOutNotes}
          onNotebook={(notebook, inReview) => void setNotebookInReview(notebook, inReview)}
          onNotes={(noteIds, inReview) => void setNotesInReview(noteIds, inReview)}
        />

        <section className="lb-stl" aria-labelledby="study-list">
          <div className="lb-stlh">
            <h2 id="study-list">{t('study.toReview')}</h2>
            {due !== undefined ? <span className="lb-lbl">{t('common.card', {count: due})}</span> : null}
          </div>
          {cards && cards.length > 0 ? (
            <ul id="study-cards" className={listOpen ? 'lb-stall' : undefined}>
              {cards.slice(0, listOpen ? undefined : PREVIEW_CARDS).map((card) => {
                const placement = placements.get(card.noteId);
                const noteTitle = titles.get(card.noteId) ?? t('study.thisNote');
                return (
                  <li key={card.reviewItemId}>
                    <button
                      className="lb-strow"
                      type="button"
                      title={t('study.reviewCardsOf', {note: noteTitle})}
                      onClick={() => onStartReview({label: noteTitle, noteIds: [card.noteId]}, card.reviewItemId)}
                    >
                      <Icon name="study" small />
                      <span className="lb-stt">{card.front}</span>
                      <span className="lb-lbl">
                        {placement ? [placement.title, placement.section].filter(Boolean).join(' · ') : noteTitle}
                      </span>
                    </button>
                  </li>
                );
              })}
            </ul>
          ) : loading ? (
            <Loading label={t('study.readingCards')}>
              <SkeletonRows rows={4} detail />
            </Loading>
          ) : (
            <p className="lb-lbl lb-stempty">{cards === undefined ? t('study.cardsNotRead') : t('study.noCardDue')}</p>
          )}
          {cards && listOpen && due !== undefined && due > cards.length ? (
            <p className="lb-lbl lb-stmore">
              {t('study.andMore', {cards: t('common.moreCard', {count: due - cards.length})})}
            </p>
          ) : null}
          {cards && cards.length > PREVIEW_CARDS ? (
            <button
              className="lb-strow lb-sttog"
              type="button"
              aria-expanded={listOpen}
              aria-controls="study-cards"
              onClick={() => setListOpen((open) => !open)}
            >
              <Icon name="chevronDown" small />
              {listOpen
                ? t('study.showFewer')
                : t('study.showMore', {cards: t('common.moreCard', {count: (due ?? cards.length) - PREVIEW_CARDS})})}
            </button>
          ) : null}
        </section>
      </div>

      {picking ? (
        <NotePickerDialog
          title={picking === 'new' ? t('study.newFlashcards') : t('study.manageFlashcards')}
          hint={picking === 'new' ? t('study.pickNewHint') : t('study.pickManageHint')}
          action={picking === 'new' ? t('study.writeCard') : t('study.openFlashcards')}
          notes={notes}
          placements={placements}
          onPick={(noteId) => {
            const open = picking === 'new' ? onNewFlashcards : onManageFlashcards;
            setPicking(null);
            open(noteId);
          }}
          onClose={() => setPicking(null)}
        />
      ) : null}
    </div>
  );
}
