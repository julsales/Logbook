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
  noteId: number;
  acceptedThreadId: number;
  pendingSend: boolean;
}): boolean {
  if (!opts.pendingSend || !opts.eventThreadId || opts.noteId <= 0) return false;
  if (opts.eventNoteId !== opts.noteId) return false;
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

export function shouldApplyChatError(opts: {
  eventNoteId: number;
  eventThreadId: number;
  noteId: number;
  acceptedThreadId: number;
  pendingSend: boolean;
}): boolean {
  if (opts.eventNoteId > 0) return opts.eventNoteId === opts.noteId;
  if (opts.eventThreadId > 0) {
    if (opts.acceptedThreadId > 0) return opts.eventThreadId === opts.acceptedThreadId;
    return opts.pendingSend;
  }
  return opts.pendingSend;
}

export function shouldApplyChatAction(opts: {
  eventNoteId: number;
  eventJobId: string;
  noteId: number;
  pendingJobId: string;
  pendingNoteId: number;
}): boolean {
  if (opts.eventNoteId !== opts.noteId) return false;
  if (opts.pendingNoteId !== opts.noteId) return false;
  if (opts.pendingJobId && opts.eventJobId && opts.eventJobId !== opts.pendingJobId) return false;
  return opts.pendingNoteId > 0;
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
