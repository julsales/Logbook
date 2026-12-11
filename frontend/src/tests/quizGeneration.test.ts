import {act, renderHook} from '@testing-library/react';
import {afterEach, beforeEach, describe, expect, it, vi} from 'vitest';
import {
  cancelQuizGeneration,
  resetQuizGeneration,
  startQuizGeneration,
  useQuizGeneration,
} from '../components/quiz/quizGeneration';
import {emitWailsEvent, resetWailsEventMock} from './wailsEventMock';

const mocks = vi.hoisted(() => ({
  cancelOperation: vi.fn(),
  confirmQuizDraft: vi.fn(),
  dismissQuizDraft: vi.fn(),
  selectedChatModel: vi.fn(),
  startQuizGeneration: vi.fn(),
}));

vi.mock('../lib/wailsEvents', async () => {
  const mock = await import('./wailsEventMock');
  return {onWailsEvent: mock.onWailsEvent};
});

vi.mock('../../wailsjs/go/main/App', () => ({
  CancelOperation: mocks.cancelOperation,
  ConfirmQuizDraft: mocks.confirmQuizDraft,
  DismissQuizDraft: mocks.dismissQuizDraft,
  DismissQuizDraftItem: vi.fn(),
  KeepQuizDraftItem: vi.fn(),
  SelectedChatModel: mocks.selectedChatModel,
  StartQuizGeneration: mocks.startQuizGeneration,
}));

const NOTE = 41;

/** A call whose reply the test sends when it chooses. */
function deferred<T>() {
  let resolve!: (value: T) => void;
  let reject!: (reason: unknown) => void;
  const promise = new Promise<T>((done, fail) => {
    resolve = done;
    reject = fail;
  });
  return {promise, resolve, reject};
}

function draftPayload(jobId: string, quizId: number) {
  return {
    jobId,
    noteId: NOTE,
    kind: 'general',
    draft: {quizId, noteId: NOTE, title: `Quiz ${quizId}`, kind: 'general', items: []},
    rejected: 0,
  };
}

beforeEach(() => {
  mocks.selectedChatModel.mockResolvedValue('gemma3:4b');
  mocks.cancelOperation.mockResolvedValue(undefined);
  mocks.dismissQuizDraft.mockResolvedValue(undefined);
});

afterEach(() => {
  vi.clearAllMocks();
  resetWailsEventMock();
  resetQuizGeneration();
});

describe('quiz generation requests', () => {
  it('cancels the job that starts after Stop was pressed', async () => {
    const started = deferred<string>();
    mocks.startQuizGeneration.mockReturnValueOnce(started.promise);
    const state = renderHook(() => useQuizGeneration(NOTE));

    let request!: Promise<void>;
    act(() => {
      request = startQuizGeneration(NOTE, 'general');
    });
    await vi.waitFor(() => expect(mocks.startQuizGeneration).toHaveBeenCalled());
    act(() => cancelQuizGeneration(NOTE));
    expect(state.result.current.job).toBe('');

    await act(async () => {
      started.resolve('late-job');
      await request;
    });

    expect(mocks.cancelOperation).toHaveBeenCalledWith('late-job');
    expect(state.result.current.job).toBe('');
    act(() => emitWailsEvent('quiz:generation:done', draftPayload('late-job', 1)));
    expect(state.result.current.draft).toBeNull();
  });

  it('does not start the job when Stop came before the model was chosen', async () => {
    const model = deferred<string>();
    mocks.selectedChatModel.mockReturnValueOnce(model.promise);
    const state = renderHook(() => useQuizGeneration(NOTE));

    let request!: Promise<void>;
    act(() => {
      request = startQuizGeneration(NOTE, 'general');
    });
    act(() => cancelQuizGeneration(NOTE));
    await act(async () => {
      model.resolve('gemma3:4b');
      await request;
    });

    expect(mocks.startQuizGeneration).not.toHaveBeenCalled();
    expect(state.result.current.job).toBe('');
  });

  it('lets a stopped request neither take over nor fail the one that replaced it', async () => {
    const first = deferred<string>();
    const second = deferred<string>();
    mocks.startQuizGeneration.mockReturnValueOnce(first.promise).mockReturnValueOnce(second.promise);
    const state = renderHook(() => useQuizGeneration(NOTE));

    let older!: Promise<void>;
    let newer!: Promise<void>;
    act(() => {
      older = startQuizGeneration(NOTE, 'general');
    });
    await vi.waitFor(() => expect(mocks.startQuizGeneration).toHaveBeenCalledTimes(1));
    act(() => cancelQuizGeneration(NOTE));
    act(() => {
      newer = startQuizGeneration(NOTE, 'general');
    });
    await vi.waitFor(() => expect(mocks.startQuizGeneration).toHaveBeenCalledTimes(2));

    // The older request answers first: it must not become the running job.
    await act(async () => {
      first.resolve('old-job');
      await older;
    });
    expect(mocks.cancelOperation).toHaveBeenCalledWith('old-job');
    expect(state.result.current.job).toBe('starting');

    await act(async () => {
      second.resolve('new-job');
      await newer;
    });
    expect(state.result.current.job).toBe('new-job');

    // Nothing the stopped job reports reaches the new one.
    act(() => emitWailsEvent('quiz:generation:done', draftPayload('old-job', 1)));
    act(() => emitWailsEvent('quiz:generation:error', {jobId: 'old-job', noteId: NOTE, message: 'boom'}));
    expect(state.result.current.job).toBe('new-job');
    expect(state.result.current.draft).toBeNull();
    expect(state.result.current.error).toBe('');

    act(() => emitWailsEvent('quiz:generation:done', draftPayload('new-job', 2)));
    expect(state.result.current.draft?.quizId).toBe(2);
  });

  it('does not show the error of a stopped request that failed late', async () => {
    const first = deferred<string>();
    const second = deferred<string>();
    mocks.startQuizGeneration.mockReturnValueOnce(first.promise).mockReturnValueOnce(second.promise);
    const state = renderHook(() => useQuizGeneration(NOTE));

    let older!: Promise<void>;
    act(() => {
      older = startQuizGeneration(NOTE, 'general');
    });
    await vi.waitFor(() => expect(mocks.startQuizGeneration).toHaveBeenCalledTimes(1));
    act(() => cancelQuizGeneration(NOTE));
    act(() => {
      void startQuizGeneration(NOTE, 'general');
    });
    await vi.waitFor(() => expect(mocks.startQuizGeneration).toHaveBeenCalledTimes(2));

    await act(async () => {
      first.reject(new Error('model offline'));
      await older;
    });

    expect(state.result.current.error).toBe('');
    expect(state.result.current.job).toBe('starting');
    expect(mocks.cancelOperation).not.toHaveBeenCalled();
  });

  it('tracks operation:progress only for ENEM jobs and ignores other jobs', async () => {
    mocks.startQuizGeneration.mockResolvedValueOnce('job-general').mockResolvedValueOnce('job-enem');
    const state = renderHook(() => useQuizGeneration(NOTE));

    await act(async () => {
      await startQuizGeneration(NOTE, 'general');
    });
    expect(state.result.current.progress).toBeNull();
    act(() =>
      emitWailsEvent('operation:progress', {
        JobID: 'job-general',
        Current: 1,
        Total: 4,
        DisplayLabel: 'deriving ENEM questions',
      }),
    );
    expect(state.result.current.progress).toBeNull();

    act(() => cancelQuizGeneration(NOTE));

    await act(async () => {
      await startQuizGeneration(NOTE, 'enem');
    });
    expect(state.result.current.progress?.phase).toBe('starting');
    act(() =>
      emitWailsEvent('operation:progress', {
        JobID: 'other-job',
        Current: 2,
        Total: 4,
        DisplayLabel: 'deriving ENEM questions',
      }),
    );
    expect(state.result.current.progress?.phase).toBe('starting');

    act(() =>
      emitWailsEvent('operation:progress', {
        JobID: 'job-enem',
        Current: 2,
        Total: 4,
        DisplayLabel: 'deriving ENEM questions',
      }),
    );
    expect(state.result.current.progress?.phase).toBe('deriving');
    expect(state.result.current.progress?.current).toBe(2);

    act(() => cancelQuizGeneration(NOTE));
    expect(state.result.current.progress).toBeNull();
  });
});
