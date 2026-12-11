import '@testing-library/jest-dom/vitest';
import {act, cleanup, fireEvent, render, screen, waitFor} from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import {afterEach, beforeEach, describe, expect, it, vi} from 'vitest';
import {GeneralChat} from '../components/GeneralChat';
import {SideChat} from '../components/SideChat';
import {emitWailsEvent, resetWailsEventMock} from './wailsEventMock';

const api = vi.hoisted(() => ({
  start: vi.fn(), steer: vi.fn(), cancel: vi.fn(), running: vi.fn(), runningAction: vi.fn(), list: vi.fn(),
}));
vi.mock('../components/ModelPicker', () => ({ModelPicker: () => null}));
vi.mock('../lib/wailsEvents', async () => ({onWailsEvent: (await import('./wailsEventMock')).onWailsEvent}));
vi.mock('../../wailsjs/go/main/App', () => ({
  SelectedChatModel: () => Promise.resolve('gemma3:4b'),
  ListChatMessages: api.list, ListGeneralChatMessages: api.list,
  RunningChat: api.running, RunningGeneralChat: api.running, RunningChatAction: api.runningAction,
  StartChat: api.start, StartGeneralChat: api.start, SteerChat: api.steer, SteerGeneralChat: api.steer,
  CancelOperation: api.cancel,
  ConfirmChatStudyFlashcards: vi.fn(), ProposeChatAction: vi.fn(), StartChatAction: vi.fn(), StartChatQuiz: vi.fn(),
}));
beforeEach(() => {
  api.start.mockReset().mockResolvedValue('job-1');
  api.steer.mockReset().mockResolvedValue('job-2');
  api.cancel.mockReset().mockResolvedValue(undefined);
  api.running.mockReset().mockResolvedValue({jobId: '', message: ''});
  api.runningAction.mockReset().mockResolvedValue('');
  api.list.mockReset().mockResolvedValue([]);
});
afterEach(() => {cleanup(); resetWailsEventMock();});

describe.each(['side', 'general'] as const)('%s chat generation', (kind) => {
  function setup() {
    const view = kind === 'side' ? <SideChat noteId={41} open ollamaReady /> : <GeneralChat ollamaReady />;
    const rendered = render(view);
    return {...rendered, input: screen.getByRole('textbox'), user: userEvent.setup()};
  }
  function done(jobId: string, messageId = 2) {
    act(() => emitWailsEvent(kind === 'side' ? 'chat:done' : 'generalchat:done', {noteId: 41, jobId, messageId}));
  }
  function error(jobId: string, message = 'Late failure') {
    act(() => emitWailsEvent(kind === 'side' ? 'chat:error' : 'generalchat:error', {noteId: 41, jobId, message}));
  }
  it('shows typing dots and a text placeholder until the first words arrive', async () => {
    const {input, user} = setup();
    await user.type(input, 'Explain ATP{Enter}');

    const status = await screen.findByText('Generating response…');
    const bubble = status.closest('.lb-m') as HTMLElement;
    // Said once, as a status; the dots and the bars are decoration.
    expect(status).toHaveAttribute('role', 'status');
    expect(screen.getAllByText('Generating response…')).toHaveLength(1);
    expect(bubble.querySelector('.lb-dots')).toHaveAttribute('aria-hidden', 'true');
    expect(bubble.querySelector('.lb-sk')).toHaveAttribute('aria-hidden', 'true');
    expect(bubble.querySelectorAll('.lb-skl').length).toBeGreaterThan(1);

    act(() =>
      emitWailsEvent(kind === 'side' ? 'chat:token' : 'generalchat:token', {noteId: 41, messageId: 2, token: 'ATP is'}),
    );

    // The reply is on screen: the placeholder goes, the dots and Stop stay.
    expect(await screen.findByText('ATP is')).toBeInTheDocument();
    expect(bubble.querySelector('.lb-sk')).not.toBeInTheDocument();
    expect(bubble.querySelector('.lb-dots')).toBeInTheDocument();
    expect(screen.getByRole('button', {name: 'Stop generating'})).toBeInTheDocument();

    done('job-1');
    await waitFor(() => expect(screen.queryByText('Generating response…')).not.toBeInTheDocument());
    expect(document.querySelector('.lb-dots')).not.toBeInTheDocument();
  });
  it('keeps an unknown old completion separate while the next start is pending', async () => {
    let resolve!: (id: string) => void;
    api.start.mockReturnValueOnce(new Promise<string>((r) => {resolve = r;}));
    const {input, user} = setup();
    await user.type(input, 'New question{Enter}');
    done('unknown-old');
    expect(screen.getByText('Generating response…')).toBeInTheDocument();
    expect(screen.getByText('New question')).toBeInTheDocument();
    await user.click(screen.getByRole('button', {name: 'Stop generating'}));
    await act(async () => resolve('new-job'));
    expect(api.cancel).toHaveBeenCalledExactlyOnceWith('new-job');
  });
  it('ignores late errors from replaced and unknown runs', async () => {
    let resolve!: (id: string) => void;
    api.steer.mockReturnValueOnce(new Promise<string>((r) => {resolve = r;}));
    const {input, user} = setup();
    await user.type(input, 'First{Enter}');
    await user.type(input, 'Second{Enter}');
    error('job-1');
    error('unknown-job');
    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
    expect(screen.getByText('Generating response…')).toBeInTheDocument();
    await act(async () => resolve('job-2'));
    expect(screen.getByText('Second')).toBeInTheDocument();
    done('job-2');
    done('job-1');
    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
  });
  it('defers early errors until their job id is confirmed', async () => {
    let resolve!: (id: string) => void;
    api.start.mockReturnValueOnce(new Promise<string>((r) => {resolve = r;}));
    const {input, user} = setup();
    await user.type(input, 'First{Enter}');
    error('job-fast');
    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
    expect(screen.getByText('Generating response…')).toBeInTheDocument();
    await act(async () => resolve('job-fast'));
    expect(screen.getByRole('alert')).toHaveTextContent('Late failure');
    expect(screen.queryByText('First')).not.toBeInTheDocument();
  });
  it('does not associate id-less terminal events with an active job', async () => {
    const {input, user} = setup();
    await user.type(input, 'First{Enter}');
    done(''); error('');
    expect(screen.getByText('Generating response…')).toBeInTheDocument();
    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
  });
  it('ignores repeated Enter and IME composition, and sends cancellation only once', async () => {
    const {input, user} = setup();
    await user.type(input, 'First');
    fireEvent.keyDown(input, {key: 'Enter', isComposing: true});
    fireEvent.keyDown(input, {key: 'Enter', repeat: true});
    expect(api.start).not.toHaveBeenCalled();
    fireEvent.keyDown(input, {key: 'Enter'});
    await waitFor(() => expect(api.start).toHaveBeenCalledTimes(1));
    const stop = screen.getByRole('button', {name: 'Stop generating'});
    fireEvent.click(stop); fireEvent.click(stop);
    await waitFor(() => expect(api.cancel).toHaveBeenCalledTimes(1));
  });
  it('shows generation before the first token and stops the active job', async () => {
    const {input, user} = setup();
    await user.type(input, 'Explain ATP{Enter}');
    expect(await screen.findByText('Generating response…')).toBeInTheDocument();
    await user.click(screen.getByRole('button', {name: 'Stop generating'}));
    expect(api.cancel).toHaveBeenCalledExactlyOnceWith('job-1');
    expect(screen.getByText('Stopping…')).toBeInTheDocument();
    act(() => emitWailsEvent('operation:done', {jobId: 'job-1', status: 'canceled'}));
    await waitFor(() => expect(screen.queryByRole('button', {name: 'Stop generating'})).not.toBeInTheDocument());
    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
    expect(input).toHaveValue('Explain ATP');
    expect(screen.getByText(/Reply stopped/)).toBeInTheDocument();
  });
  it('returns the question to the composer when a stopped job reports an error', async () => {
    const {input, user} = setup();
    await user.type(input, 'Explain ATP{Enter}');
    await screen.findByText('Generating response…');
    await user.click(screen.getByRole('button', {name: 'Stop generating'}));
    error('job-1', 'context canceled');
    await waitFor(() => expect(input).toHaveValue('Explain ATP'));
    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
  });
  it('keeps a known job running when the chat unmounts', async () => {
    const {input, user, unmount} = setup();
    await user.type(input, 'Explain ATP{Enter}');
    await screen.findByText('Generating response…');
    await waitFor(() => expect(api.start).toHaveBeenCalled());
    await act(async () => {});
    unmount();
    await act(async () => {});
    expect(api.cancel).not.toHaveBeenCalled();
  });
  it('blocks rapid duplicate sends until the job is known and remembers an early Stop', async () => {
    let resolve!: (id: string) => void;
    api.start.mockReturnValueOnce(new Promise<string>((r) => {resolve = r;}));
    const {input, user} = setup();
    await user.type(input, 'First{Enter}');
    await user.type(input, 'Second');
    fireEvent.keyDown(input, {key: 'Enter'});
    fireEvent.keyDown(input, {key: 'Enter', repeat: true});
    expect(api.start).toHaveBeenCalledTimes(1);
    expect(api.steer).not.toHaveBeenCalled();
    await user.click(screen.getByRole('button', {name: 'Stop generating'}));
    expect(api.cancel).not.toHaveBeenCalled();
    await act(async () => resolve('job-late'));
    await waitFor(() => expect(api.cancel).toHaveBeenCalledExactlyOnceWith('job-late'));
  });
  it('preserves steering and ignores completion of the superseded job', async () => {
    const {input, user} = setup();
    await user.type(input, 'Explain ATP{Enter}');
    await user.type(input, 'Make it shorter{Enter}');
    expect(api.start).toHaveBeenCalledTimes(1);
    expect(api.steer).toHaveBeenCalledTimes(1);
    done('job-1');
    expect(screen.getByText('Generating response…')).toBeInTheDocument();
    done('job-2', 4);
    await waitFor(() => expect(screen.queryByText('Generating response…')).not.toBeInTheDocument());
  });
  it('does not let a repeated known completion end a pending start', async () => {
    let resolve!: (id: string) => void;
    const {input, user} = setup();
    await user.type(input, 'First{Enter}');
    done('job-1');
    await waitFor(() => expect(screen.queryByText('Generating response…')).not.toBeInTheDocument());
    api.start.mockReturnValueOnce(new Promise<string>((r) => {resolve = r;}));
    await user.type(input, 'Second{Enter}');
    done('job-1');
    expect(screen.getByText('Generating response…')).toBeInTheDocument();
    await act(async () => resolve('job-next'));
    expect(screen.getByText('Second')).toBeInTheDocument();
    done('job-next');
    expect(screen.queryByText('Generating response…')).not.toBeInTheDocument();
  });
  it('keeps three successive runs separate when their terminals arrive out of order', async () => {
    api.steer.mockResolvedValueOnce('job-2').mockResolvedValueOnce('job-3');
    const {input, user} = setup();
    await user.type(input, 'First{Enter}');
    await user.type(input, 'Second{Enter}');
    await user.type(input, 'Third{Enter}');
    done('job-2'); error('job-1');
    expect(screen.getByText('Third')).toBeInTheDocument();
    expect(screen.getByText('Generating response…')).toBeInTheDocument();
    await user.click(screen.getByRole('button', {name: 'Stop generating'}));
    expect(api.cancel).toHaveBeenCalledExactlyOnceWith('job-3');
    done('job-3');
    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
  });
  it('cancels a start resolved after unmount only once', async () => {
    let resolve!: (id: string) => void;
    api.start.mockReturnValueOnce(new Promise<string>((r) => {resolve = r;}));
    const {input, user, unmount} = setup();
    await user.type(input, 'First{Enter}');
    await user.click(screen.getByRole('button', {name: 'Stop generating'}));
    unmount();
    await act(async () => resolve('job-after-unmount'));
    expect(api.cancel).toHaveBeenCalledExactlyOnceWith('job-after-unmount');
  });
  it('does not revive generation when completion precedes the start response', async () => {
    let resolve!: (id: string) => void;
    api.start.mockReturnValueOnce(new Promise<string>((r) => {resolve = r;}));
    const {input, user} = setup();
    await user.type(input, 'Explain ATP{Enter}');
    done('job-fast');
    await act(async () => resolve('job-fast'));
    expect(screen.queryByText('Generating response…')).not.toBeInTheDocument();
    expect(screen.queryByRole('button', {name: 'Stop generating'})).not.toBeInTheDocument();
  });
  it('recovers after an initial send failure', async () => {
    api.start.mockRejectedValueOnce(new Error('Unavailable'));
    const {input, user} = setup();
    await user.type(input, 'First{Enter}');
    expect(await screen.findByRole('alert')).toHaveTextContent('Unavailable');
    expect(screen.queryByText('Generating response…')).not.toBeInTheDocument();
    await user.type(input, 'Retry{Enter}');
    expect(api.start).toHaveBeenCalledTimes(2);
    expect(screen.getByText('Generating response…')).toBeInTheDocument();
  });
  it('does not reload over a new message when an old completion is repeated', async () => {
    api.start.mockResolvedValueOnce('job-1').mockResolvedValueOnce('job-next');
    const {input,user}=setup();
    await user.type(input,'First{Enter}');done('job-1');
    await waitFor(()=>expect(screen.queryByText('Generating response…')).not.toBeInTheDocument());
    await user.type(input,'Second{Enter}');await act(async()=>done('job-1'));
    expect(screen.getByText('Generating response…')).toBeInTheDocument();
    await waitFor(()=>expect(screen.getByText('Second')).toBeInTheDocument());
  });
  it('allows retry when cancellation fails', async () => {
    api.cancel.mockRejectedValueOnce(new Error('IPC failed'));
    const {input, user} = setup();
    await user.type(input, 'First{Enter}');
    await user.click(screen.getByRole('button', {name: 'Stop generating'}));
    expect(await screen.findByRole('alert')).toHaveTextContent('Could not stop generation');
    await user.click(screen.getByRole('button', {name: 'Stop generating'}));
    await waitFor(() => expect(api.cancel).toHaveBeenCalledTimes(2));
  });
  it('clears a cancellation failure when that run finishes', async () => {
    api.cancel.mockRejectedValueOnce(new Error('IPC failed'));
    const {input, user} = setup();
    await user.type(input, 'First{Enter}');
    await user.click(screen.getByRole('button', {name: 'Stop generating'}));
    expect(await screen.findByRole('alert')).toHaveTextContent('Could not stop generation');
    done('job-1');
    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
  });
  it('does not cancel an already completed job when early Stop is reconciled', async () => {
    let resolve!: (id: string) => void;
    api.start.mockReturnValueOnce(new Promise<string>((r) => {resolve = r;}));
    const {input, user} = setup();
    await user.type(input, 'First{Enter}');
    done('job-fast');
    await user.click(screen.getByRole('button', {name: 'Stop generating'}));
    await act(async () => resolve('job-fast'));
    expect(api.cancel).not.toHaveBeenCalled();
    expect(screen.queryByText('Stopping…')).not.toBeInTheDocument();
  });
  it('does not show a delayed cancellation failure in a newer run', async () => {
    let reject!: (error: Error) => void;
    api.cancel.mockReturnValueOnce(new Promise<void>((_, r) => {reject = r;}));
    const {input, user} = setup();
    await user.type(input, 'First{Enter}');
    await user.click(screen.getByRole('button', {name: 'Stop generating'}));
    done('job-1');
    await user.type(input, 'Second{Enter}');
    await act(async () => reject(new Error('Old cancellation failed')));
    expect(screen.getByText('Generating response…')).toBeInTheDocument();
    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
  });
});

it('keeps a late-starting job running after switching notes without reviving its indicator', async () => {
  let resolve!: (id: string) => void;
  api.start.mockReturnValueOnce(new Promise<string>((r) => {resolve = r;}));
  const user = userEvent.setup();
  const {rerender} = render(<SideChat noteId={41} open ollamaReady />);
  await user.type(screen.getByRole('textbox'), 'First{Enter}');
  rerender(<SideChat noteId={42} open ollamaReady />);
  await act(async () => resolve('job-old-note'));
  expect(api.cancel).not.toHaveBeenCalled();
  expect(screen.queryByText('Generating response…')).not.toBeInTheDocument();
});

it('ignores a rejected start after leaving and returning to the same note', async () => {
  let reject!: (error: Error) => void;
  api.start.mockReturnValueOnce(new Promise<string>((_, r) => {reject = r;}));
  const user = userEvent.setup();
  const {rerender} = render(<SideChat noteId={41} open ollamaReady />);
  await user.type(screen.getByRole('textbox'), 'First{Enter}');
  rerender(<SideChat noteId={42} open ollamaReady />);
  rerender(<SideChat noteId={41} open ollamaReady />);
  await user.type(screen.getByRole('textbox'), 'New question{Enter}');
  await act(async () => reject(new Error('Old note failed')));
  expect(screen.queryByRole('alert')).not.toBeInTheDocument();
  expect(screen.getByText('New question')).toBeInTheDocument();
  expect(screen.getByText('Generating response…')).toBeInTheDocument();
});

// Leaving a chat does not stop its reply, so a chat opened again shows the
// reply still being generated, lets Stop cancel it and shows it when it ends.
describe.each(['side', 'general'] as const)('%s chat opened again while a reply generates', (kind) => {
  function open() {
    return render(kind === 'side' ? <SideChat noteId={41} open ollamaReady /> : <GeneralChat ollamaReady />);
  }
  function done(jobId: string, messageId = 2) {
    act(() => emitWailsEvent(kind === 'side' ? 'chat:done' : 'generalchat:done', {noteId: 41, jobId, messageId}));
  }
  const persisted = [
    {ID: 1, Role: 'user', Body: 'Explain ATP'},
    {ID: 2, Role: 'assistant', Body: 'ATP stores energy.'},
  ];

  it('shows the question and the generating reply, and Stop cancels its job', async () => {
    api.running.mockResolvedValue({jobId: 'job-bg', message: 'Explain ATP'});
    open();
    expect(await screen.findByText('Generating response…')).toBeInTheDocument();
    expect(screen.getByText('Explain ATP')).toBeInTheDocument();
    if (kind === 'side') expect(api.running).toHaveBeenCalledWith(41);
    await userEvent.setup().click(screen.getByRole('button', {name: 'Stop generating'}));
    expect(api.cancel).toHaveBeenCalledExactlyOnceWith('job-bg');
  });
  it('shows the reply when it finishes, without reopening the chat', async () => {
    api.running.mockResolvedValue({jobId: 'job-bg', message: 'Explain ATP'});
    open();
    await screen.findByText('Generating response…');
    api.list.mockResolvedValue(persisted);
    done('job-bg');
    expect(await screen.findByText('ATP stores energy.')).toBeInTheDocument();
    expect(screen.queryByText('Generating response…')).not.toBeInTheDocument();
    expect(screen.getAllByText('Explain ATP')).toHaveLength(1);
  });
  it('steers the resumed reply instead of starting a second one', async () => {
    api.running.mockResolvedValue({jobId: 'job-bg', message: 'Explain ATP'});
    open();
    await screen.findByText('Generating response…');
    await userEvent.setup().type(screen.getByRole('textbox'), 'Shorter{Enter}');
    expect(api.start).not.toHaveBeenCalled();
    await waitFor(() => expect(api.steer).toHaveBeenCalledTimes(1));
    expect(api.steer.mock.calls[0]).toContain('job-bg');
  });
  it('does not resume a reply that ended while the chat was loading', async () => {
    let resolveList!: (messages: unknown[]) => void;
    api.running.mockResolvedValue({jobId: 'job-bg', message: 'Explain ATP'});
    api.list.mockReturnValueOnce(new Promise((r) => {resolveList = r;})).mockResolvedValue(persisted);
    open();
    await waitFor(() => expect(api.list).toHaveBeenCalledTimes(1));
    done('job-bg');
    await act(async () => resolveList([]));
    expect(await screen.findByText('ATP stores energy.')).toBeInTheDocument();
    expect(screen.queryByText('Generating response…')).not.toBeInTheDocument();
  });
  it('shows nothing generating when no reply is running', async () => {
    open();
    await waitFor(() => expect(api.running).toHaveBeenCalled());
    await act(async () => {});
    expect(screen.queryByText('Generating response…')).not.toBeInTheDocument();
  });
});

it('shows a reply still generating after switching notes and back', async () => {
  api.running.mockImplementation(async (noteId: number) =>
    noteId === 41 ? {jobId: 'job-1', message: 'First'} : {jobId: '', message: ''},
  );
  const user = userEvent.setup();
  const {rerender} = render(<SideChat noteId={41} open ollamaReady />);
  await screen.findByText('Generating response…');
  rerender(<SideChat noteId={42} open ollamaReady />);
  await waitFor(() => expect(api.running).toHaveBeenCalledWith(42));
  await act(async () => {});
  expect(screen.queryByText('Generating response…')).not.toBeInTheDocument();
  rerender(<SideChat noteId={41} open={false} ollamaReady />);
  rerender(<SideChat noteId={41} open ollamaReady />);
  expect(await screen.findByText('Generating response…')).toBeInTheDocument();
  await user.click(screen.getByRole('button', {name: 'Stop generating'}));
  expect(api.cancel).toHaveBeenCalledExactlyOnceWith('job-1');
});

it('shows a flashcard draft still generating when the note chat opens again', async () => {
  api.runningAction.mockResolvedValue('action-bg');
  render(<SideChat noteId={41} open ollamaReady noteBody="Note body" />);
  expect(await screen.findByText('Generating flashcards…')).toBeInTheDocument();
  expect(api.runningAction).toHaveBeenCalledWith(41);
  expect(screen.getByRole('button', {name: 'Generate flashcards'})).toBeDisabled();
  act(() =>
    emitWailsEvent('chat:action:done', {
      noteId: 41,
      jobId: 'action-bg',
      proposal: {id: 9, candidate: {kind: 'flashcards', items: [{front: 'Term', back: 'Definition'}]}},
    }),
  );
  expect(await screen.findByText('Term')).toBeInTheDocument();
  expect(screen.queryByText('Generating flashcards…')).not.toBeInTheDocument();
});
