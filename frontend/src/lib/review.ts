import {CountDueCardsByNote, ListDueCards, ListDueCardsForNotes} from '../../wailsjs/go/main/App';
import type {DueCard} from '../components/types';
import type {Notebook} from './notebooks';
import {t} from '../i18n';
import {notebookTitle} from './notebooks';

/** What a review covers: the cards of these notes. No scope is every due card. */
export type ReviewScope = {
  /** The notebook or note, as the reader knows it. */
  label: string;
  noteIds: number[];
};

/** A review left before its last card, so Study can offer to continue it. */
export type PausedReview = {
  scope: ReviewScope | null;
  reviewed: number;
  remaining: number;
  /** The cards left, in order, so Continue resumes them instead of loading the due cards again. */
  queue: DueCard[];
};

/** Enough for a session and for counting a backlog; beyond it a count would not help. */
export const DUE_LIMIT = 500;

export function normalizeDueCard(raw: Record<string, unknown>): DueCard {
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

/** The due cards of a scope, oldest due first. */
export async function listDueCards(scope: ReviewScope | null = null, limit = DUE_LIMIT): Promise<DueCard[]> {
  const due = scope ? await ListDueCardsForNotes(scope.noteIds, limit) : await ListDueCards(limit);
  return ((due ?? []) as unknown as Record<string, unknown>[]).map(normalizeDueCard);
}

/** How many cards are due in each note, however many there are. Notes with none are absent. */
export async function countDueByNote(): Promise<Record<number, number>> {
  return (await CountDueCardsByNote()) ?? {};
}

/** The sum of the counts of every note. */
export function totalDue(counts: Record<number, number>): number {
  return Object.values(counts).reduce((sum, count) => sum + count, 0);
}

/** Every note of a notebook, in or out of a section. */
export function notebookNoteIds(notebook: Pick<Notebook, 'noteIds' | 'sections'>): number[] {
  return [...notebook.noteIds, ...notebook.sections.flatMap((section) => section.noteIds)];
}

export function notebookScope(notebook: Notebook): ReviewScope {
  return {label: notebookTitle(notebook), noteIds: notebookNoteIds(notebook)};
}

/** How many due cards the notes of a notebook hold. */
export function dueInNotebook(
  notebook: Pick<Notebook, 'noteIds' | 'sections'>,
  counts: Record<number, number>,
): number {
  return notebookNoteIds(notebook).reduce((sum, noteId) => sum + (counts[noteId] ?? 0), 0);
}

export type NotebookDue = {
  notebook: Notebook;
  count: number;
};

/** The notebooks that hold due cards, in shelf order, with how many each holds. */
export function dueByNotebook(notebooks: Notebook[], counts: Record<number, number>): NotebookDue[] {
  return notebooks
    .map((notebook) => ({notebook, count: dueInNotebook(notebook, counts)}))
    .filter((entry) => entry.count > 0);
}

/** Puts one card at the head of a queue; the rest keep their order. */
export function startWith(cards: DueCard[], reviewItemId: number | undefined): DueCard[] {
  const first = cards.find((card) => card.reviewItemId === reviewItemId);
  if (!first) return cards;
  return [first, ...cards.filter((card) => card !== first)];
}

/** Anki-style relative interval from an absolute due timestamp. */
export function formatIntervalLabel(dueAt: string, now = Date.now()): string {
  const due = Date.parse(dueAt);
  if (Number.isNaN(due)) return '—';
  const deltaMs = Math.max(0, due - now);
  if (deltaMs < 60_000) return t('study.intervalLessThanMinute');
  const minutes = Math.round(deltaMs / 60_000);
  if (minutes < 60) return t('study.intervalMinutes', {count: minutes});
  const hours = Math.round(minutes / 60);
  if (hours < 24) return t('study.intervalHours', {count: hours});
  const days = Math.round(hours / 24);
  if (days < 30) return t('study.intervalDays', {count: days});
  const months = Math.round(days / 30);
  if (months < 12) return t('study.intervalMonths', {count: months});
  return t('study.intervalYears', {count: Math.round(months / 12)});
}
