import {useSyncExternalStore} from 'react';
import {
  CancelOperation,
  ConfirmQuizDraft,
  DismissQuizDraft,
  DismissQuizDraftItem,
  KeepQuizDraftItem,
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
export const QUIZ_OPERATION_PROGRESS_EVENT = 'operation:progress';

type DonePayload = {jobId?: string; noteId?: number; kind?: string; draft?: unknown; rejected?: number};
type ErrorPayload = {jobId?: string; noteId?: number; kind?: string; message?: string};
type ProgressPayload = {
  JobID?: string;
  jobId?: string;
  Current?: number;
  current?: number;
  Total?: number;
  total?: number;
  DisplayLabel?: string;
  displayLabel?: string;
};

export type EnemGenerationPhase = 'starting' | 'deriving' | 'checking';

/** Live stage and time estimate for an ENEM quiz generation job. */
export type QuizProgress = {
  phase: EnemGenerationPhase;
  current: number;
  total: number;
  /** Timestamp (ms) when the current phase started. */
  phaseStartedAt: number;
  /** Timestamp (ms) when the first checked item finished (excludes judge model load). */
  steadyStartedAt: number;
  /** Estimated remaining seconds from observed checking pace, or null until measurable. */
  etaSeconds: number | null;
};

/** Where one note's generated quiz stands. */
export type QuizGeneration = {
  /** The running job; empty when nothing is being written. */
  job: string;
  kind: QuizKind;
  /** Live stage and time estimate while an ENEM quiz is being written; null otherwise. */
  progress: QuizProgress | null;
  /** The suggested quiz waiting for Start quiz or Dismiss. */
  draft: QuizDraft | null;
  /** Saved quiz id accumulating individually kept questions from this draft, or 0. */
  keptQuizId: number;
  /** Questions the model returned that did not pass validation. */
  rejected: number;
  error: string;
};

const STARTING = 'starting';
/** A general quiz is written with this many questions of the chosen type. */
const QUESTIONS_PER_QUIZ = 8;
const IDLE: QuizGeneration = {
  job: '',
  kind: 'general',
  progress: null,
  draft: null,
  keptQuizId: 0,
  rejected: 0,
  error: '',
};

function initialProgress(kind: QuizKind, now = Date.now()): QuizProgress | null {
  if (kind !== 'enem') return null;
  return {phase: 'starting', current: 0, total: 0, phaseStartedAt: now, steadyStartedAt: 0, etaSeconds: null};
}

function parseEnemPhase(label: string): 'deriving' | 'checking' | null {
  if (label === 'deriving ENEM questions') return 'deriving';
  if (label === 'checking ENEM questions') return 'checking';
  return null;
}

function advanceEnemProgress(
  prev: QuizProgress | null,
  phase: 'deriving' | 'checking',
  current: number,
  total: number,
  now: number,
): QuizProgress {
  if (phase === 'deriving') {
    const phaseStartedAt = prev?.phase === 'deriving' ? prev.phaseStartedAt : now;
    return {phase, current, total, phaseStartedAt, steadyStartedAt: 0, etaSeconds: null};
  }
  // Checking phase: item 1 includes unloading the generator and loading the judge,
  // so steady-state pacing starts once item 1 completes.
  if (prev?.phase !== 'checking') {
    return {
      phase,
      current,
      total,
      phaseStartedAt: now,
      steadyStartedAt: current === 1 ? now : 0,
      etaSeconds: null,
    };
  }
  const phaseStartedAt = prev.phaseStartedAt || now;
  const steadyStartedAt = prev.steadyStartedAt || (current === 1 ? now : 0);
  let etaSeconds: number | null = prev.etaSeconds;
  if (total > 0 && current >= total) {
    etaSeconds = 0;
  } else if (total > 0 && current >= 2 && prev.steadyStartedAt > 0 && now > prev.steadyStartedAt) {
    const perItemMs = (now - prev.steadyStartedAt) / (current - 1);
    etaSeconds = Math.max(1, Math.round((perItemMs * (total - current)) / 1000));
  } else if (total > 0 && current >= 1 && now > phaseStartedAt) {
    const perItemMs = (now - phaseStartedAt) / current;
    etaSeconds = Math.max(1, Math.round((perItemMs * (total - current)) / 1000));
  }
  return {phase, current, total, phaseStartedAt, steadyStartedAt, etaSeconds};
}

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
  const offProgress = onWailsEvent<ProgressPayload>(QUIZ_OPERATION_PROGRESS_EVENT, (payload) => {
    const jobId = String(payload?.JobID ?? payload?.jobId ?? '');
    if (!jobId) return;
    const phase = parseEnemPhase(String(payload?.DisplayLabel ?? payload?.displayLabel ?? ''));
    if (!phase) return;
    const currentCount = Math.max(0, Number(payload?.Current ?? payload?.current ?? 0));
    const totalCount = Math.max(0, Number(payload?.Total ?? payload?.total ?? 0));
    const now = Date.now();
    for (const [noteId, current] of byNote.entries()) {
      if (current.kind !== 'enem' || !matches(current, jobId)) continue;
      write(noteId, {
        ...current,
        progress: advanceEnemProgress(current.progress, phase, currentCount, totalCount, now),
      });
    }
  });
  const offDone = onWailsEvent<DonePayload>(QUIZ_GENERATION_DONE_EVENT, (payload) => {
    const noteId = Number(payload?.noteId ?? 0);
    const current = read(noteId);
    if (!matches(current, payload?.jobId)) return;
    write(noteId, {
      ...current,
      job: '',
      progress: null,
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
    write(noteId, {
      ...current,
      job: '',
      progress: null,
      error: canceled ? '' : payload?.message || t('quiz.writeQuizFailed'),
    });
  });
  stopListening = () => {
    offProgress();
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
  write(noteId, {...IDLE, kind, job: STARTING, progress: initialProgress(kind)});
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
    const latest = read(noteId);
    write(noteId, {...IDLE, kind, job, progress: latest.progress ?? initialProgress(kind)});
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
  write(noteId, {...current, job: '', progress: null});
}

/** Saves the suggested quiz (or merges remaining items into the already-kept quiz); resolves to it, or throws. */
export async function confirmQuizDraft(noteId: number): Promise<QuizSummary> {
  const current = read(noteId);
  const draft = current.draft;
  if (!draft) throw new Error(t('quiz.noSuggestedQuiz'));
  if (current.keptQuizId === 0) {
    const saved = normalizeQuizSummary(await ConfirmQuizDraft(draft.quizId));
    write(noteId, IDLE);
    return saved;
  }
  let targetId = current.keptQuizId;
  let saved: QuizSummary | null = null;
  for (const item of draft.items) {
    saved = normalizeQuizSummary(await KeepQuizDraftItem(draft.quizId, item.id, targetId));
    targetId = saved.id;
  }
  write(noteId, IDLE);
  if (!saved) throw new Error(t('quiz.noSuggestedQuiz'));
  return saved;
}

/** Keeps one question from the draft in the note's quiz (creating it on the first keep). */
export async function keepQuizDraftItem(noteId: number, itemId: number): Promise<QuizSummary> {
  const current = read(noteId);
  const draft = current.draft;
  if (!draft) throw new Error(t('quiz.noSuggestedQuiz'));
  const saved = normalizeQuizSummary(await KeepQuizDraftItem(draft.quizId, itemId, current.keptQuizId));
  const remaining = draft.items.filter((item) => item.id !== itemId);
  if (remaining.length === 0) {
    write(noteId, IDLE);
  } else {
    write(noteId, {...current, draft: {...draft, items: remaining}, keptQuizId: saved.id, error: ''});
  }
  return saved;
}

/** Removes one question from the draft without saving it. */
export async function dismissQuizDraftItem(noteId: number, itemId: number): Promise<void> {
  const current = read(noteId);
  const draft = current.draft;
  if (!draft) return;
  await DismissQuizDraftItem(draft.quizId, itemId);
  const remaining = draft.items.filter((item) => item.id !== itemId);
  if (remaining.length === 0) {
    write(noteId, IDLE);
  } else {
    write(noteId, {...current, draft: {...draft, items: remaining}, error: ''});
  }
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
