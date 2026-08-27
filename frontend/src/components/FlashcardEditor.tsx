import {useCallback, useEffect, useState} from 'react';
import {CreateFlashcard, DeleteFlashcard, ListFlashcards, ListReviewHistory, ReorderFlashcards, UpdateFlashcard} from '../../wailsjs/go/main/App';
import {flashcardAddTile, flashcardTile, ratingButton} from './studyClasses';
import {primaryButton, scrollArea, secondaryButton} from './classes';
import type {Flashcard, ReviewHistoryEntry} from './types';

const field = 'w-full rounded-[5px] border border-[var(--border)] bg-[var(--surface)] px-2 py-1 text-[0.75rem] text-[var(--text)] outline-none placeholder:text-[var(--text-muted)] focus:border-[var(--warning)] focus:shadow-[0_0_0_3px_rgba(212,165,116,0.15)]';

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
  };
}

function truncate(text: string, max = 80): string {
  const trimmed = text.trim();
  if (trimmed.length <= max) return trimmed;
  return `${trimmed.slice(0, max - 1)}…`;
}

export function FlashcardEditor({noteId, onError, onStartReview, onStartQuiz}: FlashcardEditorProps) {
  const [cards, setCards] = useState<Flashcard[]>([]);
  const [history, setHistory] = useState<ReviewHistoryEntry[]>([]);
  const [loading, setLoading] = useState(true);
  const [editOpen, setEditOpen] = useState(false);
  const [selection, setSelection] = useState<EditSelection>(null);
  const [draftFront, setDraftFront] = useState('');
  const [draftBack, setDraftBack] = useState('');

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

  async function removeSelected() {
    if (typeof selection !== 'number') return;
    try {
      await DeleteFlashcard(selection);
      await refresh();
      closeEditPanel();
    } catch (err) {
      onError?.(err instanceof Error ? err.message : 'Could not delete flashcard.');
    }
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

  if (loading) {
    return <p className="text-[0.875rem] italic text-[var(--text-secondary)]">Loading flashcards...</p>;
  }

  return (
    <div className="mx-auto flex w-full max-w-[420px] flex-col gap-4">
      <div className="flex flex-wrap items-center gap-2">
        {onStartReview ? <button className={secondaryButton} type="button" onClick={onStartReview}>Review due</button> : null}
        {onStartQuiz ? <button className={secondaryButton} type="button" onClick={onStartQuiz}>Start quiz</button> : null}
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
          {editOpen ? 'Done editing' : 'Edit cards'}
        </button>
      </div>

      <section aria-label="Flashcard deck" className="grid grid-cols-2 gap-2.5">
        {cards.map((card) => (
          <article
            aria-label={`Flashcard: ${card.front}`}
            className={`${flashcardTile} flex min-h-0 flex-col overflow-hidden`}
            key={card.id}
          >
            <p className="m-0 text-[0.5625rem] font-semibold uppercase tracking-[0.08em] text-[var(--warning)]">Front</p>
            <p className="mt-1 mb-0 line-clamp-6 flex-1 text-[0.8125rem] leading-snug text-[var(--text)]">{card.front}</p>
          </article>
        ))}
        <button
          aria-label="Add flashcard"
          className={flashcardAddTile}
          type="button"
          onClick={() => openEditPanel('new')}
        >
          <span aria-hidden className="text-[1.75rem] font-light leading-none text-[var(--text-muted)]">+</span>
        </button>
      </section>

      {cards.length === 0 ? (
        <p className="m-0 text-center text-[0.8125rem] italic text-[var(--text-secondary)]">
          No flashcards yet. Tap + to add your first card.
        </p>
      ) : null}

      {editOpen ? (
        <section aria-label="Edit flashcards" className={`${flashcardTile} aspect-auto flex max-h-[min(420px,60vh)] flex-col gap-3 p-3`}>
          <div className="flex min-h-0 flex-1 gap-3">
            <ul className={`${scrollArea} m-0 w-[38%] shrink-0 list-none overflow-y-auto rounded-[6px] border border-[var(--border)] p-1`}>
              {cards.map((card, index) => (
                <li key={card.id}>
                  <button
                    className={`${ratingButton} mb-1 w-full truncate px-2 py-1 text-left normal-case tracking-normal ${selection === card.id ? 'border-[var(--warning)] text-[var(--warning)]' : ''}`}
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
                  className={`${ratingButton} w-full px-2 py-1 text-left normal-case tracking-normal ${selection === 'new' ? 'border-[var(--warning)] text-[var(--warning)]' : ''}`}
                  type="button"
                  aria-current={selection === 'new' ? 'true' : undefined}
                  onClick={() => openEditPanel('new')}
                >
                  + New card
                </button>
              </li>
            </ul>

            <div className="flex min-h-0 min-w-0 flex-1 flex-col gap-2">
              <label className="flex flex-col gap-1">
                <span className="text-[0.5625rem] font-semibold uppercase tracking-[0.08em] text-[var(--warning)]">Front</span>
                <textarea
                  className={`${field} min-h-[72px] flex-1 resize-none`}
                  placeholder="Question or prompt"
                  value={draftFront}
                  aria-label="Flashcard front"
                  onChange={(e) => setDraftFront(e.target.value)}
                />
              </label>
              <label className="flex flex-col gap-1">
                <span className="text-[0.5625rem] font-semibold uppercase tracking-[0.08em] text-[var(--text-muted)]">Back</span>
                <textarea
                  className={`${field} min-h-[72px] flex-1 resize-none`}
                  placeholder="Answer"
                  value={draftBack}
                  aria-label="Flashcard back"
                  onChange={(e) => setDraftBack(e.target.value)}
                />
              </label>
            </div>
          </div>

          <div className="flex flex-wrap gap-2">
            <button className={primaryButton} type="button" onClick={() => { void saveDraft(); }}>
              {selection === 'new' ? 'Add card' : 'Save'}
            </button>
            {typeof selection === 'number' ? (
              <>
                <button className={secondaryButton} type="button" disabled={cards.findIndex((c) => c.id === selection) <= 0} onClick={() => { void moveSelected(-1); }}>Move up</button>
                <button className={secondaryButton} type="button" disabled={cards.findIndex((c) => c.id === selection) >= cards.length - 1} onClick={() => { void moveSelected(1); }}>Move down</button>
                <button className={secondaryButton} type="button" onClick={() => { void removeSelected(); }}>Delete</button>
              </>
            ) : null}
          </div>
        </section>
      ) : null}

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
