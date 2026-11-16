import {describe, expect, it} from 'vitest';
import {
  ACTION_DRAFT,
  ACTION_EXPLAIN,
  ACTION_SUMMARIZE,
  actionSelectionArg,
  actionSelectionError,
  applyChatToken,
  beginPendingSend,
  bindSendJob,
  bindThreadId,
  finishPendingSend,
  finishPendingSendJob,
  forgetSendJob,
  hasPendingSend,
  holdActionResult,
  mergeLoadedHistory,
  normalizeMessages,
  normalizeQuizStart,
  rememberActionJob,
  rememberSendJob,
  resetChatSession,
  sendJobsFor,
  shouldApplyChatAction,
  shouldApplyChatError,
  shouldApplyChatStream,
  takeHeldAction,
  threadIdFromMessages,
} from '../../components/sideChatModel';

describe('shouldApplyChatStream', () => {
  const pendingThisNote = {
    eventNoteId: 42,
    eventThreadId: 20,
    noteId: 42,
    acceptedThreadId: 20,
    pendingSend: true,
  };

  it('ignores tokens from another thread after a thread is bound', () => {
    expect(shouldApplyChatStream({...pendingThisNote, eventThreadId: 10})).toBe(false);
    expect(shouldApplyChatStream(pendingThisNote)).toBe(true);
  });

  it('accepts the first thread only while a send is pending for this note', () => {
    expect(shouldApplyChatStream({...pendingThisNote, acceptedThreadId: 0})).toBe(true);
    expect(shouldApplyChatStream({...pendingThisNote, acceptedThreadId: 0, pendingSend: false})).toBe(false);
  });

  it('rejects another note\'s tokens while a send is pending after a note switch', () => {
    expect(shouldApplyChatStream({
      eventNoteId: 41,
      eventThreadId: 10,
      noteId: 42,
      acceptedThreadId: 0,
      pendingSend: true,
    })).toBe(false);
    expect(shouldApplyChatStream({
      eventNoteId: 42,
      eventThreadId: 20,
      noteId: 42,
      acceptedThreadId: 0,
      pendingSend: true,
    })).toBe(true);
  });

  it('rejects tokens that omit noteId even while a send is pending', () => {
    expect(shouldApplyChatStream({
      eventNoteId: 0,
      eventThreadId: 20,
      noteId: 42,
      acceptedThreadId: 0,
      pendingSend: true,
    })).toBe(false);
  });

  it('accepts a matching job id and rejects a different in-flight job', () => {
    expect(shouldApplyChatStream({
      eventNoteId: 42,
      eventThreadId: 20,
      eventJobId: 'job-b',
      noteId: 42,
      acceptedThreadId: 0,
      pendingSend: true,
      pendingJobIds: ['job-a', 'job-b'],
    })).toBe(true);
    expect(shouldApplyChatStream({
      eventNoteId: 42,
      eventThreadId: 20,
      eventJobId: 'job-a',
      noteId: 42,
      acceptedThreadId: 0,
      pendingSend: true,
      pendingJobIds: ['job-b'],
    })).toBe(false);
    expect(shouldApplyChatStream({
      eventNoteId: 42,
      eventThreadId: 20,
      eventJobId: 'job-a',
      noteId: 42,
      acceptedThreadId: 0,
      pendingSend: true,
      pendingJobIds: [''],
    })).toBe(true);
  });
});

describe('shouldApplyChatError', () => {
  it('scopes errors to a pending send on the open note', () => {
    expect(shouldApplyChatError({
      eventNoteId: 41,
      eventThreadId: 0,
      noteId: 42,
      acceptedThreadId: 0,
      pendingSend: true,
    })).toBe(false);
    expect(shouldApplyChatError({
      eventNoteId: 42,
      eventThreadId: 0,
      noteId: 42,
      acceptedThreadId: 0,
      pendingSend: false,
    })).toBe(false);
    expect(shouldApplyChatError({
      eventNoteId: 42,
      eventThreadId: 0,
      eventJobId: 'job-b',
      noteId: 42,
      acceptedThreadId: 0,
      pendingSend: true,
      pendingJobIds: ['job-b'],
    })).toBe(true);
  });

  it('does not apply another job\'s error to a still-streaming send', () => {
    expect(shouldApplyChatError({
      eventNoteId: 42,
      eventThreadId: 0,
      eventJobId: 'job-a',
      noteId: 42,
      acceptedThreadId: 0,
      pendingSend: true,
      pendingJobIds: ['job-b'],
    })).toBe(false);
  });

  it('ignores thread-scoped errors after switching notes', () => {
    expect(shouldApplyChatError({
      eventNoteId: 0,
      eventThreadId: 10,
      noteId: 42,
      acceptedThreadId: 20,
      pendingSend: false,
    })).toBe(false);
  });
});

describe('shouldApplyChatAction', () => {
  it('ignores action results from another note or job', () => {
    expect(shouldApplyChatAction({
      eventNoteId: 41,
      eventJobId: 'job-a',
      pendingJobForEventNote: undefined,
    })).toBe(false);
    expect(shouldApplyChatAction({
      eventNoteId: 42,
      eventJobId: 'job-a',
      pendingJobForEventNote: 'job-b',
    })).toBe(false);
    expect(shouldApplyChatAction({
      eventNoteId: 42,
      eventJobId: 'job-b',
      pendingJobForEventNote: 'job-b',
    })).toBe(true);
    expect(shouldApplyChatAction({
      eventNoteId: 42,
      eventJobId: 'job-b',
      pendingJobForEventNote: '',
    })).toBe(true);
  });
});

describe('pending send count', () => {
  it('stays pending until every in-flight send finishes', () => {
    const afterTwo = beginPendingSend(beginPendingSend(0));
    expect(hasPendingSend(afterTwo)).toBe(true);
    const afterFirstDone = finishPendingSend(afterTwo);
    expect(hasPendingSend(afterFirstDone)).toBe(true);
    expect(hasPendingSend(finishPendingSend(afterFirstDone))).toBe(false);
    expect(finishPendingSend(0)).toBe(0);
  });
});

describe('chat session jobs', () => {
  it('keeps send jobs per note and drops only the finished job', () => {
    resetChatSession();
    rememberSendJob(41, 'job-a');
    rememberSendJob(41, 'job-b');
    rememberSendJob(42, 'job-c');
    expect(sendJobsFor(41)).toEqual(['job-a', 'job-b']);
    forgetSendJob(41, 'job-a');
    expect(sendJobsFor(41)).toEqual(['job-b']);
    expect(sendJobsFor(42)).toEqual(['job-c']);
    expect(finishPendingSendJob(['job-a', 'job-b'], 'job-a')).toEqual(['job-b']);
    bindSendJob(41, 'job-d');
    expect(sendJobsFor(41)).toEqual(['job-b', 'job-d']);
    resetChatSession();
    rememberSendJob(41, '');
    rememberSendJob(41, '');
    bindSendJob(41, 'job-a');
    forgetSendJob(41, '');
    expect(sendJobsFor(41)).toEqual(['job-a']);
    resetChatSession();
  });

  it('holds an action result until the note is opened again', () => {
    resetChatSession();
    rememberActionJob(41, 'job-1');
    holdActionResult(41, 'done', {jobId: 'job-1', kind: 'draft_flashcards', markdown: 'Q: Held'});
    expect(takeHeldAction(42)).toBeUndefined();
    expect(takeHeldAction(41)?.payload.markdown).toBe('Q: Held');
    expect(takeHeldAction(41)).toBeUndefined();
    resetChatSession();
  });
});

describe('mergeLoadedHistory', () => {
  it('keeps optimistic and streaming rows that are not in the loaded snapshot', () => {
    const current = [
      {id: -1, role: 'user' as const, body: 'New question'},
      {id: 9, role: 'assistant' as const, body: 'Streaming', streaming: true},
    ];
    const loaded = [{id: 1, role: 'user' as const, body: 'Old question'}];
    expect(mergeLoadedHistory(current, loaded)).toEqual([
      {id: 1, role: 'user', body: 'Old question'},
      {id: -1, role: 'user', body: 'New question'},
      {id: 9, role: 'assistant', body: 'Streaming', streaming: true},
    ]);
    expect(mergeLoadedHistory(current, [])).toEqual(current);
  });
});

describe('bindThreadId', () => {
  it('keeps an already accepted thread', () => {
    expect(bindThreadId(20, 10)).toBe(20);
    expect(bindThreadId(0, 10)).toBe(10);
  });
});

describe('message helpers', () => {
  it('appends tokens onto a streaming assistant bubble', () => {
    const next = applyChatToken([{id: 2, role: 'assistant', body: 'Hello ', streaming: true}], 2, 'world');
    expect(next[0].body).toBe('Hello world');
  });

  it('does not append tokens onto a loaded complete message', () => {
    const loaded = [{id: 2, role: 'assistant' as const, body: 'Hello world'}];
    expect(applyChatToken(loaded, 2, ' extra')).toEqual(loaded);
  });

  it('reads thread ids from loaded messages', () => {
    const messages = normalizeMessages([
      {id: 1, threadId: 9, role: 'user', body: 'Hi'},
      {id: 2, threadId: 9, role: 'assistant', body: 'Hello'},
    ]);
    expect(threadIdFromMessages(messages)).toBe(9);
  });
});

describe('actionSelectionError', () => {
  it('requires selection for summarize and explain, body or selection for drafts', () => {
    expect(actionSelectionError(ACTION_SUMMARIZE, '', 'body')).toMatch(/select text/i);
    expect(actionSelectionError(ACTION_EXPLAIN, 'ATP', 'body')).toBe('');
    expect(actionSelectionError(ACTION_DRAFT, '', '')).toMatch(/draft flashcards/i);
    expect(actionSelectionError(ACTION_DRAFT, '', 'body')).toBe('');
  });
});

describe('actionSelectionArg', () => {
  it('uses note body for drafts when selection is empty', () => {
    expect(actionSelectionArg(ACTION_DRAFT, '', 'body')).toBe('body');
    expect(actionSelectionArg(ACTION_DRAFT, 'sel', 'body')).toBe('sel');
    expect(actionSelectionArg(ACTION_SUMMARIZE, '', 'body')).toBe('');
  });
});

describe('normalizeQuizStart', () => {
  it('requires an attempt id and questions', () => {
    expect(normalizeQuizStart({attempt: {id: 7, noteId: 41}, questions: [{id: 1, prompt: 'Q', answer: 'A'}]})).toEqual({
      attempt: {id: 7, noteId: 41, score: 0, total: 0, completedAt: ''},
      questions: [{id: 1, attemptId: 0, prompt: 'Q', answer: 'A', userAnswer: '', correct: false, sortOrder: 0}],
    });
    expect(normalizeQuizStart({attempt: {id: 7}, questions: []})).toBeNull();
  });
});
