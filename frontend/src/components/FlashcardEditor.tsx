import {useCallback, useEffect, useRef, useState} from 'react';
import {ConfirmENEMFlashcards, CreateFlashcard, DeleteFlashcard, ListFlashcards, ListReviewHistory, ReorderFlashcards, UpdateFlashcard} from '../../wailsjs/go/main/App';
import {Dialog} from './Dialog';
import {areaLabel, loadDerivedQuestions, type ENEMDerivedQuestion} from './enemQuestions';
import {TrashIcon} from './TrashIcon';
import {flashcardAddTile, flashcardDeckGrid, flashcardTile, flashcardTileAction, ratingButton} from './studyClasses';
import {primaryButton, scrollArea, secondaryButton} from './classes';
import type {Flashcard, ReviewHistoryEntry} from './types';

const field = 'w-full rounded-[5px] border border-[var(--border)] bg-[var(--surface)] px-2 py-1 text-[0.8125rem] text-[var(--text)] outline-none placeholder:text-[var(--text-muted)] focus:border-[var(--warning)] focus:shadow-[0_0_0_3px_rgba(212,165,116,0.15)]';

type FlashcardEditorProps = {
  noteId: number;
  onError?: (message: string) => void;
  onStartReview?: () => void;
  onStartQuiz?: () => void;
};

type EditSelection = number | 'new' | null;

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

function truncate(text: string, max = 80): string {
  const trimmed = text.trim();
  if (trimmed.length <= max) return trimmed;
  return `${trimmed.slice(0, max - 1)}…`;
}

/** Scale preview type so short prompts read large and long fronts still fit. */
export function previewFontSize(text: string): string {
  const len = text.trim().length;
  if (len <= 28) return '1.375rem';
  if (len <= 56) return '1.125rem';
  if (len <= 96) return '0.9375rem';
  if (len <= 160) return '0.8125rem';
  return '0.6875rem';
}

export function FlashcardEditor({noteId, onError, onStartReview, onStartQuiz}: FlashcardEditorProps) {
  const [cards, setCards] = useState<Flashcard[]>([]);
  const [history, setHistory] = useState<ReviewHistoryEntry[]>([]);
  const [loading, setLoading] = useState(true);
  const [editOpen, setEditOpen] = useState(false);
  const [selection, setSelection] = useState<EditSelection>(null);
  const [draftFront, setDraftFront] = useState('');
  const [draftBack, setDraftBack] = useState('');
  const [enemPending, setEnemPending] = useState<ENEMDerivedQuestion[]>([]);
  const [enemDialogOpen, setEnemDialogOpen] = useState(false);
  const [enemChosen, setEnemChosen] = useState<Set<number>>(new Set());
  const [enemSaving, setEnemSaving] = useState(false);
  const noteIdRef = useRef(noteId);
  noteIdRef.current = noteId;

  const refresh = useCallback(async () => {
    const requestedNoteId = noteId;
    setLoading(true);
    try {
      const [listed, reviewHistory, derived] = await Promise.all([
        ListFlashcards(requestedNoteId),
        ListReviewHistory(requestedNoteId),
        loadDerivedQuestions(requestedNoteId),
      ]);
      if (noteIdRef.current !== requestedNoteId) return;
      setCards(((listed ?? []) as unknown as Record<string, unknown>[]).map(normalizeFlashcard));
      setHistory(((reviewHistory ?? []) as unknown as Record<string, unknown>[]).map(normalizeHistory));
      // AI-generated cards need confirmation: only questions not yet turned into cards are offered.
      setEnemPending(derived.filter((question) => !question.flashcardId));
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
    setEditOpen(false);
    setSelection(null);
    setDraftFront('');
    setDraftBack('');
    setEnemPending([]);
    setEnemDialogOpen(false);
    setEnemChosen(new Set());
    void refresh();
  }, [refresh]);

  function openENEMDialog() {
    setEnemChosen(new Set(enemPending.map((question) => question.id)));
    setEnemDialogOpen(true);
  }

  function toggleENEM(id: number) {
    setEnemChosen((chosen) => {
      const next = new Set(chosen);
      if (next.has(id)) next.delete(id);
      else next.add(id);
      return next;
    });
  }

  async function confirmENEMFlashcards() {
    const ids = enemPending.map((question) => question.id).filter((id) => enemChosen.has(id));
    if (ids.length === 0) return;
    setEnemSaving(true);
    try {
      await ConfirmENEMFlashcards(noteId, ids);
      setEnemDialogOpen(false);
      await refresh();
    } catch (err) {
      onError?.(err instanceof Error ? err.message : 'Could not create flashcards.');
    } finally {
      setEnemSaving(false);
    }
  }

  function openEditPanel(next: EditSelection) {
    setEditOpen(true);
    setSelection(next);
    if (next === 'new') {
      setDraftFront('');
      setDraftBack('');
      return;
    }
    if (next == null) {
      setDraftFront('');
      setDraftBack('');
      return;
    }
    const card = cards.find((item) => item.id === next);
    setDraftFront(card?.front ?? '');
    setDraftBack(card?.back ?? '');
  }

  function closeEditPanel() {
    setEditOpen(false);
    setSelection(null);
    setDraftFront('');
    setDraftBack('');
  }

  async function saveDraft() {
    const front = draftFront.trim();
    const back = draftBack.trim();
    if (!front || !back) return;
    try {
      if (selection === 'new') {
        await CreateFlashcard(noteId, front, back);
      } else if (typeof selection === 'number') {
        await UpdateFlashcard(selection, front, back);
      } else {
        return;
      }
      await refresh();
      closeEditPanel();
    } catch (err) {
      onError?.(err instanceof Error ? err.message : 'Could not save flashcard.');
    }
  }

  async function removeCard(id: number) {
    try {
      await DeleteFlashcard(id);
      if (selection === id) {
        closeEditPanel();
      }
      await refresh();
    } catch (err) {
      onError?.(err instanceof Error ? err.message : 'Could not delete flashcard.');
    }
  }

  async function removeSelected() {
    if (typeof selection !== 'number') return;
    await removeCard(selection);
  }

  async function moveSelected(direction: -1 | 1) {
    if (typeof selection !== 'number') return;
    const index = cards.findIndex((card) => card.id === selection);
    const target = index + direction;
    if (index < 0 || target < 0 || target >= cards.length) return;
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

  const selectedIndex = typeof selection === 'number'
    ? cards.findIndex((card) => card.id === selection)
    : -1;

  if (loading) {
    return <p className="text-[0.875rem] italic text-[var(--text-secondary)]">Loading flashcards...</p>;
  }

  return (
    <div className="flex w-full flex-col gap-4" aria-label="Flashcard manager">
      <header className="flex flex-wrap items-center justify-between gap-3">
        <div className="flex flex-wrap items-center gap-2">
          {onStartReview ? <button className={secondaryButton} type="button" onClick={onStartReview}>Review due</button> : null}
          {onStartQuiz ? <button className={secondaryButton} type="button" onClick={onStartQuiz}>Start quiz</button> : null}
          {enemPending.length > 0 ? <button className={secondaryButton} type="button" onClick={openENEMDialog}>From ENEM questions ({enemPending.length})</button> : null}
        </div>
        <button
          className={editOpen ? primaryButton : secondaryButton}
          type="button"
          aria-expanded={editOpen}
          onClick={() => {
            if (editOpen) {
              closeEditPanel();
              return;
            }
            openEditPanel(cards[0]?.id ?? 'new');
          }}
        >
          {editOpen ? 'Done' : 'Edit cards'}
        </button>
      </header>

      <section aria-label="Flashcard deck" className={flashcardDeckGrid}>
        {cards.map((card) => (
          <article
            aria-label={`Flashcard: ${card.front}`}
            className={`${flashcardTile} group relative flex min-h-0 flex-col overflow-hidden`}
            key={card.id}
          >
            <div className="absolute top-1.5 right-1.5 z-10 flex gap-0.5 opacity-100 sm:opacity-0 sm:group-hover:opacity-100 sm:group-focus-within:opacity-100">
              <button
                className={flashcardTileAction}
                type="button"
                aria-label={`Edit ${card.front}`}
                onClick={() => openEditPanel(card.id)}
              >
                Edit
              </button>
              <button
                className={`${flashcardTileAction} inline-flex h-6 w-6 items-center justify-center p-0 hover:border-[var(--danger)] hover:text-[var(--danger)]`}
                type="button"
                aria-label={`Delete ${card.front}`}
                title={`Delete ${card.front}`}
                onClick={() => { void removeCard(card.id); }}
              >
                <TrashIcon className="h-3 w-3" />
              </button>
            </div>
            <p className="pointer-events-none absolute top-2 left-3 m-0 text-[0.5625rem] font-semibold uppercase tracking-[0.08em] text-[var(--warning)]">Front</p>
            <p
              className="m-0 flex flex-1 items-center justify-center overflow-hidden px-2 text-center font-medium leading-snug break-words text-[var(--text)]"
              style={{fontSize: previewFontSize(card.front)}}
            >
              {card.front}
            </p>
          </article>
        ))}
        <button
          aria-label="Add flashcard"
          className={flashcardAddTile}
          type="button"
          onClick={() => openEditPanel('new')}
        >
          <span aria-hidden className="text-[2rem] font-light leading-none text-[var(--text-muted)]">+</span>
        </button>
      </section>

      {cards.length === 0 ? (
        <p className="m-0 text-center text-[0.8125rem] italic text-[var(--text-secondary)]">
          No flashcards yet. Tap + to add your first card.
        </p>
      ) : null}

      {editOpen ? (
        <section
          aria-label="Edit flashcards"
          className="flex max-h-[min(480px,65vh)] w-full flex-col overflow-hidden rounded-[10px] border border-[var(--border)] bg-[var(--surface)] shadow-[var(--shadow-1)]"
        >
          <div className="flex items-center justify-between gap-3 border-b border-[var(--border)] px-4 py-2.5">
            <p className="m-0 text-[0.8125rem] font-semibold text-[var(--text)]">
              {selection === 'new'
                ? 'New card'
                : selectedIndex >= 0
                  ? `Card ${selectedIndex + 1} of ${cards.length}`
                  : 'Edit card'}
            </p>
            <div className="flex shrink-0 items-center gap-1.5">
              {typeof selection === 'number' ? (
                <>
                  <button
                    className={ratingButton}
                    type="button"
                    aria-label="Move card up"
                    disabled={selectedIndex <= 0}
                    onClick={() => { void moveSelected(-1); }}
                  >
                    Up
                  </button>
                  <button
                    className={ratingButton}
                    type="button"
                    aria-label="Move card down"
                    disabled={selectedIndex >= cards.length - 1}
                    onClick={() => { void moveSelected(1); }}
                  >
                    Down
                  </button>
                  <button
                    className={`${ratingButton} inline-flex h-6 w-6 items-center justify-center p-0 hover:border-[var(--danger)] hover:text-[var(--danger)]`}
                    type="button"
                    aria-label="Delete flashcard"
                    title="Delete flashcard"
                    onClick={() => { void removeSelected(); }}
                  >
                    <TrashIcon className="h-3 w-3" />
                  </button>
                </>
              ) : null}
              <button className={primaryButton} type="button" onClick={() => { void saveDraft(); }}>
                {selection === 'new' ? 'Add' : 'Save'}
              </button>
            </div>
          </div>

          <div className="flex min-h-0 flex-1 gap-4 p-4">
            <ul className={`${scrollArea} m-0 w-[min(12rem,28%)] shrink-0 list-none overflow-y-auto rounded-[6px] border border-[var(--border)] p-1.5`}>
              {cards.map((card, index) => (
                <li key={card.id}>
                  <button
                    className={`${ratingButton} mb-1 w-full truncate px-2 py-1.5 text-left normal-case tracking-normal ${selection === card.id ? 'border-[var(--warning)] text-[var(--warning)]' : ''}`}
                    type="button"
                    aria-current={selection === card.id ? 'true' : undefined}
                    onClick={() => openEditPanel(card.id)}
                  >
                    {index + 1}. {truncate(card.front, 28) || 'Untitled'}
                  </button>
                </li>
              ))}
              <li>
                <button
                  className={`${ratingButton} w-full px-2 py-1.5 text-left normal-case tracking-normal ${selection === 'new' ? 'border-[var(--warning)] text-[var(--warning)]' : ''}`}
                  type="button"
                  aria-current={selection === 'new' ? 'true' : undefined}
                  onClick={() => openEditPanel('new')}
                >
                  + New card
                </button>
              </li>
            </ul>

            <div className="flex min-h-0 min-w-0 flex-1 flex-col gap-3">
              <label className="flex min-h-0 flex-1 flex-col gap-1.5">
                <span className="text-[0.5625rem] font-semibold uppercase tracking-[0.08em] text-[var(--warning)]">Front</span>
                <textarea
                  className={`${field} min-h-[88px] flex-1 resize-none`}
                  placeholder="Question or prompt"
                  value={draftFront}
                  aria-label="Flashcard front"
                  onChange={(e) => setDraftFront(e.target.value)}
                />
              </label>
              <label className="flex min-h-0 flex-1 flex-col gap-1.5">
                <span className="text-[0.5625rem] font-semibold uppercase tracking-[0.08em] text-[var(--text-muted)]">Back</span>
                <textarea
                  className={`${field} min-h-[88px] flex-1 resize-none`}
                  placeholder="Answer"
                  value={draftBack}
                  aria-label="Flashcard back"
                  onChange={(e) => setDraftBack(e.target.value)}
                />
              </label>
            </div>
          </div>
        </section>
      ) : null}

      {history.length > 0 ? (
        <details className="group flex flex-col gap-2" aria-label="Review history">
          <summary className="cursor-pointer select-none text-[0.8125rem] font-semibold uppercase tracking-[0.08em] text-[var(--text-secondary)] transition hover:text-[var(--text)]">
            Review history ({history.length})
          </summary>
          <ul className={`${scrollArea} m-0 max-h-48 list-none overflow-y-auto rounded-[6px] border border-[var(--border)] p-0`}>
            {history.map((entry) => (
              <li className="border-b border-[var(--border)] px-3 py-2 text-[0.8125rem] last:border-b-0" key={entry.id}>
                <span className="font-semibold text-[var(--warning)]">{entry.result}</span>
                <span className="text-[var(--text-muted)]"> · </span>
                {entry.area ? <span className="mr-1 rounded-[3px] border border-[var(--border)] px-1 text-[0.625rem] font-semibold uppercase tracking-[0.04em] text-[var(--text-muted)]">ENEM {areaLabel(entry.area)}</span> : null}
                <span className="text-[var(--text-secondary)]">{entry.front}</span>
              </li>
            ))}
          </ul>
        </details>
      ) : null}

      <Dialog title="Create flashcards from ENEM questions" open={enemDialogOpen} onClose={() => setEnemDialogOpen(false)}>
        <p className="m-0 mb-3 text-[0.8125rem] text-[var(--text-secondary)]">These questions were derived from ENEM by a local model. Cards are only saved after you confirm, and each keeps its ENEM area for review history.</p>
        <ul className={`${scrollArea} m-0 mb-4 max-h-72 list-none overflow-y-auto p-0`}>
          {enemPending.map((question) => (
            <li className="border-b border-[var(--border)] py-2 last:border-b-0" key={question.id}>
              <label className="flex cursor-pointer items-start gap-2 text-[0.8125rem]">
                <input className="mt-1" type="checkbox" checked={enemChosen.has(question.id)} onChange={() => toggleENEM(question.id)} />
                <span className="flex min-w-0 flex-col gap-0.5">
                  <span className="text-[var(--text)]">{question.question}</span>
                  <span className="text-[var(--text-secondary)]">{question.answer}</span>
                  <span className="text-[0.625rem] font-semibold uppercase tracking-[0.04em] text-[var(--text-muted)]">ENEM {areaLabel(question.area)}</span>
                </span>
              </label>
            </li>
          ))}
        </ul>
        <div className="flex justify-end gap-2">
          <button className={secondaryButton} type="button" onClick={() => setEnemDialogOpen(false)}>Cancel</button>
          <button className={primaryButton} type="button" disabled={enemSaving || enemChosen.size === 0} onClick={() => { void confirmENEMFlashcards(); }}>
            {enemSaving ? 'Creating…' : `Create ${enemChosen.size} flashcard${enemChosen.size === 1 ? '' : 's'}`}
          </button>
        </div>
      </Dialog>
    </div>
  );
}
