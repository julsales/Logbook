import {useEffect, useRef, useState} from 'react';
import {StudyIndicators} from '../../ml/StudyIndicators';
import type {Notebook, NotePlacement} from '../../lib/notebooks';
import {countLabel, notebookTitle} from '../../lib/notebooks';
import {countDueByNote, dueByNotebook, listDueCards, notebookScope, totalDue} from '../../lib/review';
import type {PausedReview, ReviewScope} from '../../lib/review';
import {NotebookIcon} from '../notebooks/NotebookIcon';
import type {DueCard, NoteSummary} from '../types';
import {Icon} from '../ui/Icon';
import {Loading, Skeleton, SkeletonRows} from '../ui/Skeleton';
import {NotePickerDialog} from './NotePickerDialog';

type StudyHubProps = {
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
  onError?: (message: string) => void;
};

/** The rows of To review; the rest are counted under the list. */
const LISTED_CARDS = 12;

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
  onError,
}: StudyHubProps) {
  /** Undefined until the due cards are read, and when the read fails. */
  const [cards, setCards] = useState<DueCard[] | undefined>(undefined);
  /** How many cards are due in each note: the list above stops at its limit, this does not. */
  const [counts, setCounts] = useState<Record<number, number> | undefined>(undefined);
  const [failed, setFailed] = useState(false);
  const [picking, setPicking] = useState<'new' | 'manage' | null>(null);
  const onErrorRef = useRef(onError);
  onErrorRef.current = onError;

  useEffect(() => {
    let active = true;
    Promise.all([listDueCards(), countDueByNote()])
      .then(([list, byNote]) => {
        if (!active) return;
        setCards(list);
        setCounts(byNote);
      })
      .catch((err) => {
        if (active) {
          setFailed(true);
          onErrorRef.current?.(err instanceof Error && err.message ? err.message : 'Could not load due cards.');
        }
      });
    return () => {
      active = false;
    };
  }, []);

  const loading = cards === undefined && !failed;
  const due = counts ? totalDue(counts) : undefined;
  const withDue = counts ? dueByNotebook(notebooks, counts) : [];
  const titles = new Map(notes.map((note) => [note.id, note.title]));
  const noNotes = notes.length === 0;
  const needsNote = noNotes ? 'Write a note first: cards belong to a note.' : undefined;

  return (
    <div className="lb-scroll">
      <div className="lb-page">
        <header className="lb-ph">
          <div className="lb-pht">
            <p className="lb-eyebrow">Practice and continuity</p>
            <h1 className="lb-h1">Study</h1>
            <p className="lb-lbl">Review each card at the right moment.</p>
          </div>
          <button
            className="lb-btn"
            type="button"
            disabled={noNotes}
            title={needsNote}
            onClick={() => setPicking('new')}
          >
            <Icon name="plus" small />
            New flashcards
          </button>
          <button
            className="lb-btn"
            type="button"
            disabled={noNotes}
            title={needsNote}
            onClick={() => setPicking('manage')}
          >
            <Icon name="study" small />
            Manage flashcards
          </button>
          <button className="lb-btn p" type="button" disabled={!due} onClick={() => onStartReview(null)}>
            <Icon name="repeat" small />
            Start review
          </button>
        </header>

        <section className="lb-stsum" aria-label="Review summary">
          <div className="lb-stc">
            <p className="lb-lbl" id="study-due">
              Cards due
            </p>
            <output className="lb-stn" aria-labelledby="study-due">
              {due ?? '–'}
            </output>
            {paused && onContinue ? (
              <p className="lb-lbl">
                Last session{paused.scope ? ` (${paused.scope.label})` : ''}: {paused.reviewed} of{' '}
                {paused.reviewed + paused.remaining} done.{' '}
                <button className="lb-stln" type="button" onClick={onContinue}>
                  Continue
                </button>
              </p>
            ) : (
              <p className="lb-lbl">{due === 0 ? 'Nothing to review right now.' : 'No session is paused.'}</p>
            )}
          </div>
          <div className="lb-stc">
            <p className="lb-lbl" id="study-notebooks">
              Notebooks available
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
                        aria-label={`Review ${title}, ${countLabel(count, 'card')} due`}
                        onClick={() => onStartReview(notebookScope(notebook))}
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
              <p className="lb-lbl">
                {cards === undefined
                  ? 'Your cards could not be read.'
                  : 'A notebook shows up here when one of its cards is due.'}
              </p>
            )}
          </div>
        </section>

        <section className="lb-stl" aria-labelledby="study-list">
          <div className="lb-stlh">
            <h2 id="study-list">To review</h2>
            {due !== undefined ? <span className="lb-lbl">{countLabel(due, 'card')}</span> : null}
          </div>
          {cards && cards.length > 0 ? (
            <ul>
              {cards.slice(0, LISTED_CARDS).map((card) => {
                const placement = placements.get(card.noteId);
                const noteTitle = titles.get(card.noteId) ?? 'this note';
                return (
                  <li key={card.reviewItemId}>
                    <button
                      className="lb-strow"
                      type="button"
                      title={`Review the cards of ${noteTitle}`}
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
            <Loading label="Reading your cards…">
              <SkeletonRows rows={4} detail />
            </Loading>
          ) : (
            <p className="lb-lbl lb-stempty">
              {cards === undefined
                ? 'Your cards could not be read.'
                : 'No card is due. Cards come back here when their time comes.'}
            </p>
          )}
          {cards && due !== undefined && due > LISTED_CARDS ? (
            <p className="lb-lbl lb-stmore">
              And {countLabel(due - LISTED_CARDS, 'more card')}. Start review goes through all of them.
            </p>
          ) : null}
        </section>

        <StudyIndicators />
      </div>

      {picking ? (
        <NotePickerDialog
          title={picking === 'new' ? 'New flashcards' : 'Manage flashcards'}
          hint={
            picking === 'new'
              ? 'Cards belong to a note. The note opens on its Flashcards tab with a new card.'
              : 'The note opens on its Flashcards tab, where its cards are edited.'
          }
          action={picking === 'new' ? 'Write a card' : 'Open flashcards'}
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
