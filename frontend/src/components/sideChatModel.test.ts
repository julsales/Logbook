import {describe, expect, it} from 'vitest';
import {
  ACTION_DRAFT,
  ACTION_EXPLAIN,
  ACTION_SUMMARIZE,
  actionSelectionArg,
  actionSelectionError,
  applyChatToken,
  beginPendingSend,
  bindThreadId,
  finishPendingSend,
  hasPendingSend,
  normalizeMessages,
  normalizeQuizStart,
  shouldApplyChatAction,
  shouldApplyChatError,
  shouldApplyChatStream,
  threadIdFromMessages,
} from './sideChatModel';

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
});

describe('shouldApplyChatError', () => {
  it('scopes errors to the open note when noteId is present', () => {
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
    })).toBe(true);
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
      noteId: 42,
      pendingJobId: 'job-a',
      pendingNoteId: 42,
    })).toBe(false);
    expect(shouldApplyChatAction({
      eventNoteId: 42,
      eventJobId: 'job-a',
      noteId: 42,
      pendingJobId: 'job-b',
      pendingNoteId: 42,
    })).toBe(false);
    expect(shouldApplyChatAction({
      eventNoteId: 42,
      eventJobId: 'job-b',
      noteId: 42,
      pendingJobId: 'job-b',
      pendingNoteId: 42,
    })).toBe(true);
    expect(shouldApplyChatAction({
      eventNoteId: 42,
      eventJobId: 'job-b',
      noteId: 42,
      pendingJobId: '',
      pendingNoteId: 42,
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
