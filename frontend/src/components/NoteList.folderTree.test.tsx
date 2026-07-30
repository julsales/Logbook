import '@testing-library/jest-dom/vitest';
import {cleanup, render, screen, within} from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import {afterEach, beforeAll, describe, expect, it, vi} from 'vitest';
import {NoteList} from './NoteList';
import type {NoteSummary} from './types';

beforeAll(() => {
  (globalThis as any).ResizeObserver = class {
    observe() {}
    unobserve() {}
    disconnect() {}
  };
});

// Vitest runs without globals, so Testing Library's automatic cleanup is not installed.
afterEach(cleanup);

const nestedVaultNotes: NoteSummary[] = [
  {
    id: 1,
    title: 'Inbox',
    preview: 'Root inbox note.',
    updatedAt: '2026-07-06T12:00:00Z',
    source: 'obsidian',
    sourcePath: 'imports/obsidian/abcdef0123456789/inbox.md',
    contentHash: 'h1',
    fileStatus: 'ok',
  },
  {
    id: 2,
    title: 'Overview',
    preview: 'Biology overview.',
    updatedAt: '2026-07-06T12:01:00Z',
    source: 'obsidian',
    sourcePath: 'imports/obsidian/abcdef0123456789/Biology/overview.md',
    contentHash: 'h2',
    fileStatus: 'ok',
  },
  {
    id: 3,
    title: 'Mitochondria',
    preview: 'ATP powers the cell.',
    updatedAt: '2026-07-06T12:02:00Z',
    source: 'obsidian',
    sourcePath: 'imports/obsidian/abcdef0123456789/Biology/Cells/mitochondria.md',
    contentHash: 'h3',
    fileStatus: 'ok',
  },
];

function renderList(notes: NoteSummary[], onOpenNote = vi.fn(), searchText = '') {
  return render(
    <div style={{height: 480, width: 320}}>
      <NoteList
        notes={notes}
        open={true}
        searchText={searchText}
        sourceFilter="all"
        onClose={() => {}}
        onCreateNote={() => {}}
        onOpenNote={onOpenNote}
        onSearchChange={() => {}}
        onSourceFilterChange={() => {}}
      />
    </div>,
  );
}

describe('NoteList folder tree', () => {
  it('shows vault-relative collapsible folders without managed import prefixes', async () => {
    const user = userEvent.setup();
    renderList(nestedVaultNotes);

    expect(screen.getByRole('button', {name: /Inbox/i})).toBeInTheDocument();
    expect(screen.queryByRole('button', {name: /Overview/i})).not.toBeInTheDocument();
    expect(screen.queryByRole('button', {name: /Mitochondria/i})).not.toBeInTheDocument();
    expect(screen.queryByText(/imports\/obsidian/i)).not.toBeInTheDocument();
    expect(screen.queryByText(/abcdef0123456789/i)).not.toBeInTheDocument();

    const biology = screen.getByRole('button', {name: 'Biology'});
    expect(biology).toHaveAttribute('aria-expanded', 'false');

    await user.click(biology);

    expect(biology).toHaveAttribute('aria-expanded', 'true');
    expect(screen.getByRole('button', {name: /Overview/i})).toBeInTheDocument();
    expect(screen.queryByRole('button', {name: /Mitochondria/i})).not.toBeInTheDocument();

    const cells = screen.getByRole('button', {name: 'Cells'});
    expect(cells).toHaveAttribute('aria-expanded', 'false');
    await user.click(cells);

    expect(cells).toHaveAttribute('aria-expanded', 'true');
    expect(screen.getByRole('button', {name: /Mitochondria/i})).toBeInTheDocument();
  });

  it('opens a nested note after expanding its folders', async () => {
    const onOpenNote = vi.fn();
    const user = userEvent.setup();
    renderList(nestedVaultNotes, onOpenNote);

    await user.click(screen.getByRole('button', {name: 'Biology'}));
    await user.click(screen.getByRole('button', {name: 'Cells'}));
    await user.click(screen.getByRole('button', {name: /Mitochondria/i}));

    expect(onOpenNote).toHaveBeenCalledWith(3);
  });

  it('keeps root notes visible while nested notes stay collapsed', () => {
    renderList(nestedVaultNotes);

    const inbox = screen.getByRole('button', {name: /Inbox/i});
    expect(within(inbox).getByText('obsidian')).toBeInTheDocument();
    expect(screen.getByRole('button', {name: 'Biology'})).toBeInTheDocument();
    expect(screen.queryByRole('button', {name: /Overview/i})).not.toBeInTheDocument();
  });

  it('lists search matches flat with their vault folder instead of hiding them in folders', () => {
    renderList([nestedVaultNotes[2]], vi.fn(), 'mito');

    const match = screen.getByRole('button', {name: /Mitochondria/i});
    expect(within(match).getByText('Biology / Cells')).toBeInTheDocument();
    expect(screen.queryByRole('button', {name: 'Biology'})).not.toBeInTheDocument();
    expect(screen.queryByText(/abcdef0123456789/i)).not.toBeInTheDocument();
  });

  it('restores the collapsed tree after a search is cleared', async () => {
    const user = userEvent.setup();
    const {rerender} = renderList(nestedVaultNotes);

    await user.click(screen.getByRole('button', {name: 'Biology'}));
    expect(screen.getByRole('button', {name: /Overview/i})).toBeInTheDocument();

    rerender(
      <div style={{height: 480, width: 320}}>
        <NoteList
          notes={[nestedVaultNotes[2]]}
          open={true}
          searchText="mito"
          sourceFilter="all"
          onClose={() => {}}
          onCreateNote={() => {}}
          onOpenNote={() => {}}
          onSearchChange={() => {}}
          onSourceFilterChange={() => {}}
        />
      </div>,
    );
    expect(screen.queryByRole('button', {name: 'Biology'})).not.toBeInTheDocument();

    rerender(
      <div style={{height: 480, width: 320}}>
        <NoteList
          notes={nestedVaultNotes}
          open={true}
          searchText=""
          sourceFilter="all"
          onClose={() => {}}
          onCreateNote={() => {}}
          onOpenNote={() => {}}
          onSearchChange={() => {}}
          onSourceFilterChange={() => {}}
        />
      </div>,
    );
    expect(screen.getByRole('button', {name: 'Biology'})).toHaveAttribute('aria-expanded', 'true');
    expect(screen.getByRole('button', {name: /Overview/i})).toBeInTheDocument();
  });
});
