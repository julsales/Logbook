import {useSyncExternalStore} from 'react';
import {
  CancelOperation,
  ConfirmQuizDraft,
  DismissQuizDraft,
  SelectedChatModel,
  StartQuizGeneration,
} from '../../../wailsjs/go/main/App';
import {quizgen} from '../../../wailsjs/go/models';
import {errorMessage, normalizeQuizDraft, normalizeQuizSummary} from '../../lib/quiz';
import type {QuizDraft, QuizItemType, QuizKind, QuizSummary} from '../../lib/quiz';
import {onWailsEvent} from '../../lib/wailsEvents';
import {t} from '../../i18n';

export const QUIZ_GENERATION_DONE_EVENT = 'quiz:generation:done';
export const QUIZ_GENERATION_ERROR_EVENT = 'quiz:generation:error';

type DonePayload = {jobId?: string; noteId?: number; kind?: string; draft?: unknown; rejected?: number};
type ErrorPayload = {jobId?: string; noteId?: number; kind?: string; message?: string};

/** Where one note's generated quiz stands. */
export type QuizGeneration = {
  /** The running job; empty when nothing is being written. */
  job: string;
  kind: QuizKind;
  /** The suggested quiz waiting for Start quiz or Dismiss. */
  draft: QuizDraft | null;
  /** Questions the model returned that did not pass validation. */
  rejected: number;
  error: string;
};

const STARTING = 'starting';
/** A general quiz is written with this many questions of the chosen type. */
const QUESTIONS_PER_QUIZ = 8;
const IDLE: QuizGeneration = {job: '', kind: 'general', draft: null, rejected: 0, error: ''};

// Writing a quiz takes a while and its draft waits for an answer, so the
// state lives here and not in the panel, which closes and opens meanwhile.
const byNote = new Map<number, QuizGeneration>();
const subscribers = new Set<() => void>();
let stopListening: (() => void) | null = null;
// Each start is a request of its own: Stop clears the one still starting, and
// the job it gets later is canceled and ignored, not taken for a newer one.
let lastRequest = 0;
const starting = new Map<number, number>();
const abandoned = new Set<string>();

function read(noteId: number): QuizGeneration {
  return byNote.get(noteId) ?? IDLE;
}

function write(noteId: number, next: QuizGeneration) {
  byNote.set(noteId, next);
  subscribers.forEach((notify) => notify());
}

/** The event of the job in flight; one still starting has no id to compare yet. */
function matches(current: QuizGeneration, jobId?: string): boolean {
  if (jobId && abandoned.has(jobId)) return false;
  return current.job !== '' && (current.job === STARTING || current.job === jobId);
}

function listen() {
  if (stopListening) return;
  const offDone = onWailsEvent<DonePayload>(QUIZ_GENERATION_DONE_EVENT, (payload) => {
    const noteId = Number(payload?.noteId ?? 0);
    const current = read(noteId);
    if (!matches(current, payload?.jobId)) return;
    write(noteId, {
      ...current,
      job: '',
      draft: normalizeQuizDraft(payload.draft),
      rejected: Number(payload.rejected ?? 0),
      error: '',
    });
  });
  const offError = onWailsEvent<ErrorPayload>(QUIZ_GENERATION_ERROR_EVENT, (payload) => {
    const noteId = Number(payload?.noteId ?? 0);
    const current = read(noteId);
    if (!matches(current, payload?.jobId)) return;
    const canceled = payload?.message === 'canceled';
    write(noteId, {...current, job: '', error: canceled ? '' : payload?.message || t('quiz.writeQuizFailed')});
  });
  stopListening = () => {
    offDone();
    offError();
  };
}

/** Asks the model for a quiz of this note, or of the selected text; the draft arrives by event. */
export async function startQuizGeneration(
  noteId: number,
  kind: QuizKind,
  type: QuizItemType = 'multiple_choice',
  selection = '',
) {
  const current = read(noteId);
  if (current.job) return;
  listen();
  // A draft that was never answered is replaced, so it is deleted first.
  if (current.draft) void Promise.resolve(DismissQuizDraft(current.draft.quizId)).catch(() => {});
  const request = ++lastRequest;
  const stopped = () => starting.get(noteId) !== request;
  starting.set(noteId, request);
  write(noteId, {...IDLE, kind, job: STARTING});
  try {
    const modelId = await SelectedChatModel();
    if (stopped()) return;
    const job = await StartQuizGeneration(
      quizgen.Request.createFrom({
        noteId,
        modelId,
        kind,
        multipleChoice: type === 'multiple_choice' ? QUESTIONS_PER_QUIZ : 0,
        typed: type === 'typed' ? QUESTIONS_PER_QUIZ : 0,
        selection,
      }),
    );
    if (stopped()) {
      if (job) abandon(job);
      return;
    }
    if (!job) throw new Error(t('quiz.startWritingFailed'));
    starting.delete(noteId);
    write(noteId, {...IDLE, kind, job});
  } catch (err) {
    if (stopped()) return;
    starting.delete(noteId);
    write(noteId, {...IDLE, kind, error: errorMessage(err, t('quiz.startWritingFailed'))});
  }
}

/** A job nobody waits for any more: stop it and ignore what it reports. */
function abandon(job: string) {
  abandoned.add(job);
  void Promise.resolve(CancelOperation(job)).catch(() => {});
}

export function cancelQuizGeneration(noteId: number) {
  const current = read(noteId);
  if (!current.job) return;
  if (current.job === STARTING) starting.delete(noteId);
  else void Promise.resolve(CancelOperation(current.job)).catch(() => {});
  write(noteId, {...current, job: ''});
}

/** Saves the suggested quiz; resolves to it, or throws with the reason. */
export async function confirmQuizDraft(noteId: number): Promise<QuizSummary> {
  const draft = read(noteId).draft;
  if (!draft) throw new Error(t('quiz.noSuggestedQuiz'));
  const saved = normalizeQuizSummary(await ConfirmQuizDraft(draft.quizId));
  write(noteId, IDLE);
  return saved;
}

/** Deletes the suggested quiz. */
export async function dismissQuizDraft(noteId: number) {
  const current = read(noteId);
  if (!current.draft) {
    write(noteId, IDLE);
    return;
  }
  try {
    await DismissQuizDraft(current.draft.quizId);
    write(noteId, IDLE);
  } catch (err) {
    write(noteId, {...current, error: errorMessage(err, t('quiz.dismissFailed'))});
  }
}

export function clearQuizGenerationError(noteId: number) {
  const current = read(noteId);
  if (current.error) write(noteId, {...current, error: ''});
}

/** Test hook: forget every generation between tests. */
export function resetQuizGeneration() {
  stopListening?.();
  stopListening = null;
  byNote.clear();
  starting.clear();
  abandoned.clear();
}

export function isAnyQuizGenerating(): boolean {
  for (const state of byNote.values()) {
    if (state.job !== '') return true;
  }
  return false;
}

export function useAnyQuizGeneration(): boolean {
  return useSyncExternalStore(
    (notify) => {
      subscribers.add(notify);
      return () => subscribers.delete(notify);
    },
    () => isAnyQuizGenerating(),
  );
}

export function useQuizGeneration(noteId: number): QuizGeneration {
  return useSyncExternalStore(
    (notify) => {
      subscribers.add(notify);
      return () => subscribers.delete(notify);
    },
    () => read(noteId),
  );
}
