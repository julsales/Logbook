import '@testing-library/jest-dom/vitest';
import {act, cleanup, render, screen, waitFor} from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import {afterEach, describe, expect, it, vi} from 'vitest';
import {KnowledgeIndexStatus} from '../components/KnowledgeIndexStatus';
import {emitWailsEvent, resetWailsEventMock} from './wailsEventMock';

const mocks = vi.hoisted(() => ({
  getRAGStatus: vi.fn(),
  reindexKnowledge: vi.fn(),
}));

vi.mock('../lib/wailsEvents', async () => {
  const mock = await import('./wailsEventMock');
  return {onWailsEvent: mock.onWailsEvent};
});

vi.mock('../../wailsjs/go/main/App', () => ({
  GetRAGStatus: mocks.getRAGStatus,
  ReindexKnowledge: mocks.reindexKnowledge,
}));

afterEach(() => {
  cleanup();
  vi.clearAllMocks();
  resetWailsEventMock();
});

describe('KnowledgeIndexStatus', () => {
  it('shows how many notes are indexed', async () => {
    mocks.getRAGStatus.mockResolvedValue({IndexedNotes: 3, PendingSources: 0});
    render(<KnowledgeIndexStatus />);

    expect(await screen.findByText('3 notes indexed for search')).toBeInTheDocument();
  });

  it('shows progress while indexing and refreshes the count when it ends', async () => {
    mocks.getRAGStatus.mockResolvedValue({IndexedNotes: 1, PendingSources: 0});
    render(<KnowledgeIndexStatus />);
    await screen.findByText('1 note indexed for search');

    act(() => emitWailsEvent('rag:sync', {Status: 'running', Done: 1, Total: 4}));
    expect(screen.getByText('Indexing notes… 1/4')).toBeInTheDocument();

    mocks.getRAGStatus.mockResolvedValue({IndexedNotes: 5, PendingSources: 0});
    act(() => emitWailsEvent('rag:sync', {Status: 'idle'}));
    expect(await screen.findByText('5 notes indexed for search')).toBeInTheDocument();
  });

  it('exposes the progress of an automatic pass to assistive technology', async () => {
    mocks.getRAGStatus.mockResolvedValue({IndexedNotes: 1, PendingSources: 0});
    render(<KnowledgeIndexStatus />);
    await screen.findByText('1 note indexed for search');
    expect(screen.queryByRole('progressbar')).not.toBeInTheDocument();

    act(() => emitWailsEvent('rag:sync', {Status: 'running', Done: 1, Total: 4}));

    const bar = screen.getByRole('progressbar', {name: 'Indexing notes'});
    expect(bar).toHaveAttribute('value', '1');
    expect(bar).toHaveAttribute('max', '4');

    act(() => emitWailsEvent('rag:sync', {Status: 'idle'}));
    await waitFor(() => expect(screen.queryByRole('progressbar')).not.toBeInTheDocument());
  });

  it('picks up a pass already running when the component mounts', async () => {
    mocks.getRAGStatus.mockResolvedValue({
      IndexedNotes: 1,
      PendingSources: 3,
      Sync: {Status: 'running', Done: 2, Total: 5},
    });
    render(<KnowledgeIndexStatus />);

    expect(await screen.findByText('Indexing notes… 2/5')).toBeInTheDocument();
    expect(screen.getByRole('progressbar', {name: 'Indexing notes'})).toHaveAttribute('value', '2');
    expect(screen.getByRole('button', {name: 'Rebuild index'})).toBeDisabled();
  });

  it('picks up a wait for the embedding model already reported at mount', async () => {
    mocks.getRAGStatus.mockResolvedValue({
      IndexedNotes: 0,
      PendingSources: 2,
      Sync: {Status: 'error'},
    });
    render(<KnowledgeIndexStatus />);

    expect(await screen.findByText('Indexing is waiting for the embedding model.')).toBeInTheDocument();
  });

  it('explains when indexing waits for the embedding model', async () => {
    mocks.getRAGStatus.mockResolvedValue({IndexedNotes: 0, PendingSources: 2});
    render(<KnowledgeIndexStatus />);
    await screen.findByText('0 notes indexed for search');

    act(() => emitWailsEvent('rag:sync', {Status: 'error'}));
    expect(screen.getByText('Indexing is waiting for the embedding model.')).toBeInTheDocument();
  });

  it('starts a rebuild from the Rebuild index fallback button', async () => {
    mocks.getRAGStatus.mockResolvedValue({IndexedNotes: 2, PendingSources: 0});
    mocks.reindexKnowledge.mockResolvedValue(undefined);
    const user = userEvent.setup();
    render(<KnowledgeIndexStatus />);
    await screen.findByText('2 notes indexed for search');

    await user.click(screen.getByRole('button', {name: 'Rebuild index'}));

    await waitFor(() => expect(mocks.reindexKnowledge).toHaveBeenCalledTimes(1));
  });

  it('reports a failed rebuild start', async () => {
    mocks.getRAGStatus.mockResolvedValue({IndexedNotes: 2, PendingSources: 0});
    mocks.reindexKnowledge.mockRejectedValue(new Error('workspace not open'));
    const user = userEvent.setup();
    render(<KnowledgeIndexStatus />);
    await screen.findByText('2 notes indexed for search');

    await user.click(screen.getByRole('button', {name: 'Rebuild index'}));

    expect(await screen.findByRole('alert')).toHaveTextContent('Could not start rebuilding the index.');
  });
  it('ignores a slow status reply that is older than the last sync event', async () => {
    let answerMount: (value: unknown) => void = () => {};
    mocks.getRAGStatus.mockImplementationOnce(
      () =>
        new Promise((resolve) => {
          answerMount = resolve;
        }),
    );
    mocks.getRAGStatus.mockResolvedValue({IndexedNotes: 6, PendingSources: 0, Sync: {Status: 'idle'}});
    render(<KnowledgeIndexStatus />);

    act(() => emitWailsEvent('rag:sync', {Status: 'running', Done: 1, Total: 2}));
    act(() => emitWailsEvent('rag:sync', {Status: 'idle'}));
    expect(await screen.findByText('6 notes indexed for search')).toBeInTheDocument();

    // The mount request was answered while the pass was still running.
    await act(async () =>
      answerMount({IndexedNotes: 5, PendingSources: 1, Sync: {Status: 'running', Done: 1, Total: 2}}),
    );

    expect(screen.getByText('6 notes indexed for search')).toBeInTheDocument();
    expect(screen.getByRole('button', {name: 'Rebuild index'})).toBeEnabled();
  });
});
