import {useSyncExternalStore} from 'react';
import {DraftFlashcards} from '../../wailsjs/go/main/App';
import {t} from '../i18n';
import {aiErrorMessage} from '../lib/errors';
import {parseFlashcardDrafts} from '../lib/flashcardDrafts';
import type {FlashcardDraft} from '../lib/flashcardDrafts';
import {beginStudyAction} from '../lib/studyBusy';

export type CardSuggestion = FlashcardDraft & {key: number};

/** Where one note's suggested flashcards stand. */
export type FlashcardGeneration = {
  running: boolean;
  /** Cards waiting for Keep or Dismiss. */
  suggestions: CardSuggestion[];
  /** What the model wrote when it could not be read as cards. */
  unread: string;
  error: string;
};

const IDLE: FlashcardGeneration = {running: false, suggestions: [], unread: '', error: ''};

// Suggesting cards takes a while and they wait for an answer, so the state
// lives here and not in the panel, which loses it when another note opens or
// the note screen closes while the model still writes.
const byNote = new Map<number, FlashcardGeneration>();
const subscribers = new Set<() => void>();
let suggestionSeq = 0;
// Bumped by reset, so a draft from before a reset is dropped.
let generation = 0;

function read(noteId: number): FlashcardGeneration {
  return byNote.get(noteId) ?? IDLE;
}

function write(noteId: number, next: FlashcardGeneration) {
  byNote.set(noteId, next);
  subscribers.forEach((notify) => notify());
}

/**
 * Asks the model for flashcards from source; the cards stay with the note
 * until they are kept or dismissed. model resolves to the model to use.
 */
export async function startFlashcardGeneration(noteId: number, model: () => Promise<string>, source: string) {
  if (read(noteId).running) return;
  const started = generation;
  const release = beginStudyAction();
  write(noteId, {...IDLE, running: true});
  try {
    const raw = await DraftFlashcards(noteId, await model(), source);
    if (started !== generation) return;
    const markdown = raw?.Markdown ?? '';
    const cards = parseFlashcardDrafts(markdown);
    write(noteId, {
      running: false,
      suggestions: cards.map((card) => ({...card, key: ++suggestionSeq})),
      unread: cards.length === 0 ? markdown : '',
      error: '',
    });
  } catch (err) {
    if (started !== generation) return;
    write(noteId, {...IDLE, error: aiErrorMessage(err, t('chat.suggestFailed'))});
  } finally {
    release();
  }
}

export function removeFlashcardSuggestion(noteId: number, key: number) {
  const current = read(noteId);
  write(noteId, {...current, suggestions: current.suggestions.filter((card) => card.key !== key)});
}

export function dismissFlashcardSuggestions(noteId: number) {
  const current = read(noteId);
  write(noteId, {...current, suggestions: []});
}

export function dismissUnreadFlashcards(noteId: number) {
  const current = read(noteId);
  write(noteId, {...current, unread: ''});
}

export function clearFlashcardGenerationError(noteId: number) {
  const current = read(noteId);
  if (current.error) write(noteId, {...current, error: ''});
}

/** Test hook: forget every suggestion between tests. */
export function resetFlashcardGeneration() {
  generation += 1;
  byNote.clear();
}

export function useFlashcardGeneration(noteId: number): FlashcardGeneration {
  return useSyncExternalStore(
    (notify) => {
      subscribers.add(notify);
      return () => subscribers.delete(notify);
    },
    () => read(noteId),
  );
}
