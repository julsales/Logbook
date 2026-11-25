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

  it('explains when indexing waits for the embedding model', async () => {
    mocks.getRAGStatus.mockResolvedValue({IndexedNotes: 0, PendingSources: 2});
    render(<KnowledgeIndexStatus />);
    await screen.findByText('0 notes indexed for search');

    act(() => emitWailsEvent('rag:sync', {Status: 'error'}));
    expect(screen.getByText('Indexing is waiting for the embedding model.')).toBeInTheDocument();
  });

  it('starts a rebuild from the Reindex button', async () => {
    mocks.getRAGStatus.mockResolvedValue({IndexedNotes: 2, PendingSources: 0});
    mocks.reindexKnowledge.mockResolvedValue(undefined);
    const user = userEvent.setup();
    render(<KnowledgeIndexStatus />);
    await screen.findByText('2 notes indexed for search');

    await user.click(screen.getByRole('button', {name: 'Reindex'}));

    await waitFor(() => expect(mocks.reindexKnowledge).toHaveBeenCalledTimes(1));
  });

  it('reports a failed rebuild start', async () => {
    mocks.getRAGStatus.mockResolvedValue({IndexedNotes: 2, PendingSources: 0});
    mocks.reindexKnowledge.mockRejectedValue(new Error('workspace not open'));
    const user = userEvent.setup();
    render(<KnowledgeIndexStatus />);
    await screen.findByText('2 notes indexed for search');

    await user.click(screen.getByRole('button', {name: 'Reindex'}));

    expect(await screen.findByRole('alert')).toHaveTextContent('Could not start reindexing.');
  });
});
