import '@testing-library/jest-dom/vitest';
import {act, cleanup, fireEvent, render, screen, waitFor} from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import {afterEach, beforeEach, describe, expect, it, vi} from 'vitest';
import {GeneralChat} from '../components/GeneralChat';
import {SideChat} from '../components/SideChat';
import {emitWailsEvent, resetWailsEventMock} from './wailsEventMock';

const api = vi.hoisted(() => ({start: vi.fn(), steer: vi.fn(), cancel: vi.fn()}));
vi.mock('../components/ModelPicker', () => ({ModelPicker: () => null}));
vi.mock('../lib/wailsEvents', async () => ({onWailsEvent: (await import('./wailsEventMock')).onWailsEvent}));
vi.mock('../../wailsjs/go/main/App', () => ({
  SelectedChatModel: () => Promise.resolve('gemma3:4b'),
  ListChatMessages: () => Promise.resolve([]), ListGeneralChatMessages: () => Promise.resolve([]),
  StartChat: api.start, StartGeneralChat: api.start, SteerChat: api.steer, SteerGeneralChat: api.steer,
  CancelOperation: api.cancel,
  ConfirmChatStudyFlashcards: vi.fn(), ProposeChatAction: vi.fn(), StartChatAction: vi.fn(), StartChatQuiz: vi.fn(),
}));
beforeEach(() => {
  api.start.mockReset().mockResolvedValue('job-1');
  api.steer.mockReset().mockResolvedValue('job-2');
  api.cancel.mockReset().mockResolvedValue(undefined);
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
});

it('cancels a late-starting job after switching notes without reviving its indicator', async () => {
  let resolve!: (id: string) => void;
  api.start.mockReturnValueOnce(new Promise<string>((r) => {resolve = r;}));
  const user = userEvent.setup();
  const {rerender} = render(<SideChat noteId={41} open ollamaReady />);
  await user.type(screen.getByRole('textbox'), 'First{Enter}');
  rerender(<SideChat noteId={42} open ollamaReady />);
  await act(async () => resolve('job-old-note'));
  await waitFor(() => expect(api.cancel).toHaveBeenCalledWith('job-old-note'));
  expect(screen.queryByText('Generating response…')).not.toBeInTheDocument();
});
