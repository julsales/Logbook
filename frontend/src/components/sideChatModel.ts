import type {QuizAttempt, QuizQuestion, QuizStart} from './types';

export type ChatMode = 'ask' | 'explain' | 'socratic';

export type ChatMessage = {
  id: number;
  threadId?: number;
  role: 'user' | 'assistant';
  body: string;
  streaming?: boolean;
};

export type ProposalState = {
  id: number;
  kind: string;
  markdown: string;
};

export type ChatEventFields = {
  threadId?: number;
  ThreadID?: number;
  messageId?: number;
  MessageID?: number;
  token?: string;
  Token?: string;
  noteId?: number;
  NoteID?: number;
  message?: string;
  Message?: string;
  jobId?: string;
  JobID?: string;
  id?: number;
  ID?: number;
  kind?: string;
  Kind?: string;
  markdown?: string;
  Markdown?: string;
  quiz?: unknown;
  Quiz?: unknown;
};

export const ACTION_SUMMARIZE = 'summarize_selection';
export const ACTION_EXPLAIN = 'explain_selection';
export const ACTION_DRAFT = 'draft_flashcards';
export const ACTION_QUIZ = 'start_quiz';

export function numberField(...values: unknown[]): number {
  for (const value of values) {
    const n = Number(value ?? 0);
    if (n) return n;
  }
  return 0;
}

export function eventThreadId(payload: ChatEventFields | null | undefined): number {
  return numberField(payload?.threadId, payload?.ThreadID);
}

export function eventMessageId(payload: ChatEventFields | null | undefined): number {
  return numberField(payload?.messageId, payload?.MessageID);
}

export function eventNoteId(payload: ChatEventFields | null | undefined): number {
  return numberField(payload?.noteId, payload?.NoteID);
}

export function eventToken(payload: ChatEventFields | null | undefined): string {
  return String(payload?.token ?? payload?.Token ?? '');
}

export function eventErrorMessage(payload: ChatEventFields | null | undefined): string {
  return String(payload?.message ?? payload?.Message ?? '').trim() || 'Chat failed.';
}

export function eventJobId(payload: ChatEventFields | null | undefined): string {
  return String(payload?.jobId ?? payload?.JobID ?? '');
}

export function shouldApplyChatStream(opts: {
  eventNoteId: number;
  eventThreadId: number;
  eventJobId?: string;
  noteId: number;
  acceptedThreadId: number;
  pendingSend: boolean;
  pendingJobIds?: string[];
}): boolean {
  if (!opts.eventThreadId || opts.noteId <= 0) return false;
  if (opts.eventNoteId !== opts.noteId) return false;
  const pendingJobs = opts.pendingJobIds ?? [];
  if (opts.eventJobId) return pendingJobs.includes(opts.eventJobId) || pendingJobs.includes('');
  if (!opts.pendingSend && pendingJobs.length === 0) return false;
  if (opts.acceptedThreadId > 0) return opts.eventThreadId === opts.acceptedThreadId;
  return true;
}

export function beginPendingSend(count: number): number {
  return count + 1;
}

export function finishPendingSend(count: number): number {
  return count > 0 ? count - 1 : 0;
}

export function hasPendingSend(count: number): boolean {
  return count > 0;
}

export function finishPendingSendJob(jobs: string[], eventJobId: string): string[] {
  if (eventJobId) return jobs.filter((id) => id !== eventJobId);
  const placeholder = jobs.lastIndexOf('');
  if (placeholder >= 0) return jobs.filter((_, index) => index !== placeholder);
  return jobs.slice(1);
}

export function shouldApplyChatError(opts: {
  eventNoteId: number;
  eventThreadId: number;
  eventJobId?: string;
  noteId: number;
  acceptedThreadId: number;
  pendingSend: boolean;
  pendingJobIds?: string[];
}): boolean {
  if (opts.eventNoteId > 0 && opts.eventNoteId !== opts.noteId) return false;
  const pendingJobs = opts.pendingJobIds ?? [];
  if (opts.eventJobId) return pendingJobs.includes(opts.eventJobId) || pendingJobs.includes('');
  if (opts.eventNoteId > 0) return opts.pendingSend || pendingJobs.length > 0;
  if (opts.eventThreadId > 0) {
    if (opts.acceptedThreadId > 0) return opts.eventThreadId === opts.acceptedThreadId;
    return opts.pendingSend || pendingJobs.length > 0;
  }
  return opts.pendingSend || pendingJobs.length > 0;
}

export function shouldApplyChatAction(opts: {
  eventNoteId: number;
  eventJobId: string;
  pendingJobForEventNote: string | undefined;
}): boolean {
  if (opts.eventNoteId <= 0) return false;
  if (opts.pendingJobForEventNote === undefined) return false;
  if (opts.pendingJobForEventNote && opts.eventJobId && opts.eventJobId !== opts.pendingJobForEventNote) {
    return false;
  }
  return true;
}

export function mergeLoadedHistory(current: ChatMessage[], loaded: ChatMessage[]): ChatMessage[] {
  if (loaded.length === 0) return current;
  const loadedIds = new Set(loaded.map((message) => message.id));
  const leftovers = current.filter((message) => {
    if (loadedIds.has(message.id)) return false;
    return message.id < 0 || Boolean(message.streaming);
  });
  return leftovers.length === 0 ? loaded : [...loaded, ...leftovers];
}

export type HeldChatAction = {
  type: 'done' | 'error';
  payload: ChatEventFields;
};

let sendJobsByNote: Record<number, string[]> = {};
let actionJobByNote: Record<number, string> = {};
let heldActionByNote: Record<number, HeldChatAction> = {};

export function resetChatSession() {
  sendJobsByNote = {};
  actionJobByNote = {};
  heldActionByNote = {};
}

export function rememberSendJob(noteId: number, jobId: string) {
  if (noteId <= 0) return;
  sendJobsByNote[noteId] = [...(sendJobsByNote[noteId] ?? []), jobId];
}

export function bindSendJob(noteId: number, jobId: string) {
  if (noteId <= 0 || !jobId) return;
  const jobs = sendJobsByNote[noteId] ?? [];
  const idx = jobs.indexOf('');
  if (idx >= 0) {
    const next = [...jobs];
    next[idx] = jobId;
    sendJobsByNote[noteId] = next;
    return;
  }
  if (!jobs.includes(jobId)) {
    sendJobsByNote[noteId] = [...jobs, jobId];
  }
}

export function forgetSendJob(noteId: number, jobId: string) {
  const next = finishPendingSendJob(sendJobsByNote[noteId] ?? [], jobId);
  if (next.length === 0) delete sendJobsByNote[noteId];
  else sendJobsByNote[noteId] = next;
}

export function sendJobsFor(noteId: number): string[] {
  return sendJobsByNote[noteId] ?? [];
}

export function rememberActionJob(noteId: number, jobId: string) {
  if (noteId <= 0) return;
  actionJobByNote[noteId] = jobId;
}

export function forgetActionJob(noteId: number) {
  delete actionJobByNote[noteId];
}

export function actionJobFor(noteId: number): string {
  return actionJobByNote[noteId] ?? '';
}

export function hasActionJob(noteId: number): boolean {
  return Object.prototype.hasOwnProperty.call(actionJobByNote, noteId);
}

export function holdActionResult(noteId: number, type: HeldChatAction['type'], payload: ChatEventFields) {
  if (noteId <= 0) return;
  heldActionByNote[noteId] = {type, payload};
}

export function takeHeldAction(noteId: number): HeldChatAction | undefined {
  const held = heldActionByNote[noteId];
  delete heldActionByNote[noteId];
  return held;
}

export function bindThreadId(acceptedThreadId: number, eventThreadIdValue: number): number {
  if (acceptedThreadId > 0) return acceptedThreadId;
  return eventThreadIdValue > 0 ? eventThreadIdValue : acceptedThreadId;
}

export function applyChatToken(messages: ChatMessage[], messageId: number, token: string): ChatMessage[] {
  const index = messages.findIndex((message) => message.id === messageId);
  if (index >= 0) {
    if (!messages[index].streaming) {
      return messages;
    }
    const next = [...messages];
    next[index] = {
      ...next[index],
      body: next[index].body + token,
      streaming: true,
    };
    return next;
  }
  return [...messages, {id: messageId, role: 'assistant', body: token, streaming: true}];
}

export function applyChatDone(messages: ChatMessage[], messageId: number): ChatMessage[] {
  return messages.map((message) => (
    message.id === messageId ? {...message, streaming: false} : message
  ));
}

export function threadIdFromMessages(messages: ChatMessage[]): number {
  for (const message of messages) {
    if (message.threadId) return message.threadId;
  }
  return 0;
}

export function normalizeMessages(raw: unknown): ChatMessage[] {
  if (!Array.isArray(raw)) return [];
  return raw.map((item) => {
    const record = item as Record<string, unknown>;
    const role = String(record.Role ?? record.role ?? '');
    return {
      id: Number(record.ID ?? record.id ?? 0),
      threadId: Number(record.ThreadID ?? record.threadId ?? 0) || undefined,
      role: role === 'assistant' ? 'assistant' : 'user',
      body: String(record.Body ?? record.body ?? ''),
    };
  });
}

export function normalizeProposal(raw: ChatEventFields | Record<string, unknown> | null | undefined): ProposalState | null {
  if (!raw) return null;
  const record = raw as ChatEventFields;
  const kind = String(record.kind ?? record.Kind ?? '');
  const markdown = String(record.markdown ?? record.Markdown ?? '');
  const id = numberField(record.id, record.ID);
  if (!id && !kind && !markdown) return null;
  return {id, kind, markdown};
}

function normalizeQuestion(raw: Record<string, unknown>): QuizQuestion {
  return {
    id: Number(raw.id ?? raw.ID ?? 0),
    attemptId: Number(raw.attemptId ?? raw.AttemptID ?? 0),
    prompt: String(raw.prompt ?? raw.Prompt ?? ''),
    answer: String(raw.answer ?? raw.Answer ?? ''),
    userAnswer: String(raw.userAnswer ?? raw.UserAnswer ?? ''),
    correct: Boolean(raw.correct ?? raw.Correct ?? false),
    sortOrder: Number(raw.sortOrder ?? raw.SortOrder ?? 0),
  };
}

function normalizeAttempt(raw: Record<string, unknown>): QuizAttempt {
  return {
    id: Number(raw.id ?? raw.ID ?? 0),
    noteId: Number(raw.noteId ?? raw.NoteID ?? 0),
    score: Number(raw.score ?? raw.Score ?? 0),
    total: Number(raw.total ?? raw.Total ?? 0),
    completedAt: String(raw.completedAt ?? raw.CompletedAt ?? ''),
  };
}

export function normalizeQuizStart(raw: unknown): QuizStart | null {
  if (!raw || typeof raw !== 'object') return null;
  const started = raw as Record<string, unknown>;
  const attempt = normalizeAttempt((started.attempt ?? started.Attempt ?? {}) as Record<string, unknown>);
  const questions = ((started.questions ?? started.Questions ?? []) as Record<string, unknown>[]).map(normalizeQuestion);
  if (!attempt.id || questions.length === 0) return null;
  return {attempt, questions};
}

export function actionSelectionError(kind: string, selection: string, noteBody: string): string {
  const trimmedSelection = selection.trim();
  if (kind === ACTION_DRAFT && !trimmedSelection && !noteBody.trim()) {
    return 'Select text in the note, or add note body, to draft flashcards.';
  }
  if ((kind === ACTION_SUMMARIZE || kind === ACTION_EXPLAIN) && !trimmedSelection) {
    return 'Select text in the note to use selection actions.';
  }
  return '';
}

export function actionSelectionArg(kind: string, selection: string, noteBody = ''): string {
  if (kind === ACTION_QUIZ) return '';
  const trimmed = selection.trim();
  if (kind === ACTION_DRAFT) return trimmed || noteBody.trim();
  return trimmed;
}
