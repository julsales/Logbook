import '@testing-library/jest-dom/vitest';
import {act, cleanup, fireEvent, render, screen, within} from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import {useState} from 'react';
import {afterEach, describe, expect, it, vi} from 'vitest';
import {NotesDrawer} from '../components/NotesDrawer';
import {note, notebook, notes, shelf} from './notebookFixtures';
import css from '../styles/library.css?raw';

afterEach(cleanup);

type DrawerProps = Parameters<typeof NotesDrawer>[0];

/** The drawer with the search and filter state its parent keeps. */
function Harness(props: Partial<DrawerProps>) {
  const [searchText, setSearchText] = useState('');
  const [sourceFilter, setSourceFilter] = useState('all');
  return (
    <NotesDrawer
      open
      notes={notes}
      notebooks={shelf}
      searchText={searchText}
      sourceFilter={sourceFilter}
      onClose={vi.fn()}
      onCreateNote={vi.fn()}
      onOpenNote={vi.fn()}
      onSearchChange={setSearchText}
      onSourceFilterChange={setSourceFilter}
      onAllNotebooks={vi.fn()}
      onNewNotebook={vi.fn()}
      {...props}
    />
  );
}

function noteTitles(): string[] {
  return Array.from(document.querySelectorAll('.lb-tn')).map((row) => row.textContent ?? '');
}

describe('NotesDrawer', () => {
  it('renders nothing while it is closed', () => {
    render(<Harness open={false} />);
    expect(screen.queryByRole('complementary')).not.toBeInTheDocument();
  });

  it('shows row placeholders while the notes are read, not the empty message', () => {
    render(<Harness loading notes={[]} notebooks={[]} />);

    const status = screen.getByRole('status');
    expect(status).toHaveTextContent('Loading notes…');
    expect(status.querySelectorAll('.lb-skr')).toHaveLength(6);
    expect(screen.queryByText('No notes yet')).not.toBeInTheDocument();
  });

  it('shows the notebooks as a tree, with the open note and its notebook expanded', () => {
    render(<Harness activeNoteID={2} />);
    const drawer = screen.getByRole('complementary', {name: 'Note list'});

    const groups = ['Biology', 'History', 'Chemistry', 'Math', 'University', 'Loose notes'];
    for (const name of groups) {
      expect(within(drawer).getByRole('button', {name})).toHaveAttribute(
        'aria-expanded',
        name === 'Biology' ? 'true' : 'false',
      );
    }
    // Notes directly in the notebook come first, then each section.
    expect(noteTitles()).toEqual(['Reading plan', 'Cell respiration', 'Mitochondria', 'Photosynthesis']);
    expect(
      within(within(drawer).getByRole('group', {name: 'Plants'})).getByRole('button', {name: 'Photosynthesis'}),
    ).toHaveAttribute('aria-current', 'true');
    expect(within(drawer).getByRole('button', {name: 'Reading plan'})).not.toHaveAttribute('aria-current');
  });

  it('opens and closes a notebook, and shows no counters', async () => {
    const user = userEvent.setup();
    render(<Harness />);
    const drawer = screen.getByRole('complementary', {name: 'Note list'});

    await user.click(within(drawer).getByRole('button', {name: 'History'}));
    expect(within(drawer).getByRole('button', {name: 'French Revolution'})).toBeInTheDocument();
    await user.click(within(drawer).getByRole('button', {name: 'Biology'}));
    expect(within(drawer).queryByRole('button', {name: 'Reading plan'})).not.toBeInTheDocument();
    await user.click(within(drawer).getByRole('button', {name: 'Chemistry'}));
    expect(
      within(within(drawer).getByRole('group', {name: 'Chemistry'})).getByText('No notes yet'),
    ).toBeInTheDocument();
    expect(drawer).not.toHaveTextContent(/\d/);
  });

  it('picks a note and reports it, so the app can close the drawer', async () => {
    const user = userEvent.setup();
    const onOpenNote = vi.fn();
    render(<Harness onOpenNote={onOpenNote} />);

    await user.click(screen.getByRole('button', {name: 'Mitochondria'}));
    expect(onOpenNote).toHaveBeenCalledWith(3);
  });

  it('searches titles and previews, opening every notebook that matches', async () => {
    const user = userEvent.setup();
    render(<Harness />);

    await user.type(screen.getByRole('searchbox', {name: 'Filter notes'}), 're');
    expect(noteTitles()).toEqual([
      'Reading plan',
      'Cell respiration',
      'French Revolution',
      'Treaty of Versailles',
      'Reading list',
    ]);
    expect(screen.queryByRole('button', {name: 'Chemistry'})).not.toBeInTheDocument();
    expect(screen.getByRole('button', {name: 'History'})).toHaveAttribute('aria-expanded', 'true');

    await user.clear(screen.getByRole('searchbox', {name: 'Filter notes'}));
    await user.type(screen.getByRole('searchbox', {name: 'Filter notes'}), 'about course');
    expect(noteTitles()).toEqual(['Course plan']);

    await user.clear(screen.getByRole('searchbox', {name: 'Filter notes'}));
    await user.type(screen.getByRole('searchbox', {name: 'Filter notes'}), 'zzz');
    expect(screen.getByText('No notes match this filter.')).toBeInTheDocument();
  });

  it('keeps the source filter behind an icon', async () => {
    const user = userEvent.setup();
    render(<Harness />);
    expect(screen.queryByRole('menu')).not.toBeInTheDocument();

    const filter = screen.getByRole('button', {name: 'Filter by source'});
    await user.click(filter);
    expect(screen.getAllByRole('menuitemradio').map((item) => item.textContent)).toEqual([
      'All sources',
      'Written here',
      'Markdown',
      'Folder or Obsidian',
      'TXT',
      'PDF',
    ]);
    expect(screen.getByRole('menuitemradio', {name: 'All sources'})).toBeChecked();

    await user.click(screen.getByRole('menuitemradio', {name: 'Folder or Obsidian'}));
    expect(screen.queryByRole('menu')).not.toBeInTheDocument();
    expect(noteTitles()).toEqual(['French Revolution', 'Treaty of Versailles']);
    expect(filter).toHaveAttribute('data-active', 'true');
  });

  it('closes with Esc and from the close button, and offers new note and notebooks', async () => {
    const user = userEvent.setup();
    const handlers = {onClose: vi.fn(), onCreateNote: vi.fn(), onAllNotebooks: vi.fn(), onNewNotebook: vi.fn()};
    render(<Harness {...handlers} />);

    await user.click(screen.getByRole('button', {name: 'New note'}));
    expect(handlers.onCreateNote).toHaveBeenCalled();
    await user.click(screen.getByRole('button', {name: 'All notebooks'}));
    expect(handlers.onAllNotebooks).toHaveBeenCalled();
    await user.click(screen.getByRole('button', {name: 'New notebook'}));
    expect(handlers.onNewNotebook).toHaveBeenCalled();
    await user.click(screen.getByRole('button', {name: 'Close notes panel'}));
    expect(handlers.onClose).toHaveBeenCalledTimes(1);
    screen.getByRole('searchbox', {name: 'Filter notes'}).focus();
    await user.keyboard('{Escape}');
    expect(handlers.onClose).toHaveBeenCalledTimes(2);
  });

  it('closes on Escape while focus is still on the button that opened it', async () => {
    const user = userEvent.setup();
    const onClose = vi.fn();
    render(
      <>
        <button type="button">Notes</button>
        <Harness onClose={onClose} />
      </>,
    );

    screen.getByRole('button', {name: 'Notes'}).focus();
    await user.keyboard('{Escape}');
    expect(onClose).toHaveBeenCalledTimes(1);
  });

  it('leaves Escape to its own filter menu and to a dialog on top', async () => {
    const user = userEvent.setup();
    const onClose = vi.fn();
    const {rerender} = render(<Harness onClose={onClose} />);

    await user.click(screen.getByRole('button', {name: 'Filter by source'}));
    await user.keyboard('{Escape}');
    expect(screen.queryByRole('menu')).not.toBeInTheDocument();
    expect(onClose).not.toHaveBeenCalled();

    rerender(
      <>
        <div role="dialog" aria-modal="true" aria-label="On top" />
        <Harness onClose={onClose} />
      </>,
    );
    await user.keyboard('{Escape}');
    expect(onClose).not.toHaveBeenCalled();
  });

  it('walks the filter menu with the arrow keys', async () => {
    const user = userEvent.setup();
    render(<Harness />);

    await user.click(screen.getByRole('button', {name: 'Filter by source'}));
    const rows = screen.getAllByRole('menuitemradio');
    await user.keyboard('{ArrowDown}');
    expect(rows[0]).toHaveFocus();
    await user.keyboard('{ArrowDown}');
    expect(rows[1]).toHaveFocus();
    await user.keyboard('{End}');
    expect(rows[rows.length - 1]).toHaveFocus();
    await user.keyboard('{ArrowDown}');
    expect(rows[0]).toHaveFocus();
    await user.keyboard('{ArrowUp}');
    expect(rows[rows.length - 1]).toHaveFocus();
  });

  it('lists a note the shelf does not know yet under Loose notes', () => {
    render(<Harness notes={[note(77, 'Just created', '2026-11-04T10:00:00Z')]} notebooks={[]} />);

    expect(screen.getByRole('button', {name: 'Loose notes'})).toHaveAttribute('aria-expanded', 'true');
    expect(screen.getByRole('button', {name: 'Just created'})).toBeInTheDocument();
  });

  it('says so when the workspace has no notes', () => {
    render(<Harness notes={[]} notebooks={[]} />);
    expect(screen.getByText('No notes yet')).toBeInTheDocument();
  });

  it('does not mount every row of a very large notebook', async () => {
    const user = userEvent.setup();
    const many = Array.from({length: 2000}, (_, index) =>
      note(index + 1, `Note ${String(index + 1).padStart(4, '0')}`, '2026-01-01T00:00:00Z'),
    );
    const big = notebook({name: 'Vault', noteIds: many.map((entry) => entry.id)});
    render(<Harness notes={many} notebooks={[big]} />);

    expect(noteTitles().length).toBeLessThan(250);
    await user.click(screen.getByRole('button', {name: 'Show 200 more'}));
    expect(screen.getByRole('button', {name: 'Note 0400'})).toBeInTheDocument();
    expect(noteTitles().length).toBeLessThan(450);
  });
});

describe('NotesDrawer opening and closing', () => {
  /** Answers prefers-reduced-motion the way the person's system would. */
  function setReducedMotion(reduce: boolean) {
    vi.stubGlobal('matchMedia', (query: string) => ({
      matches: reduce && query.includes('prefers-reduced-motion: reduce'),
      media: query,
      addEventListener: vi.fn(),
      removeEventListener: vi.fn(),
    }));
  }

  afterEach(() => {
    vi.unstubAllGlobals();
    vi.useRealTimers();
  });

  it('slides out before it leaves the page', () => {
    setReducedMotion(false);
    const {rerender} = render(<Harness />);
    const drawer = document.querySelector('.lb-drawer')!;
    expect(drawer).toHaveAttribute('data-state', 'open');

    rerender(<Harness open={false} />);
    // Still drawn, on its way out, and out of reach of the keyboard and a screen reader.
    expect(drawer).toBeInTheDocument();
    expect(drawer).toHaveAttribute('data-state', 'closing');
    expect(drawer).toHaveAttribute('inert');
    expect(screen.queryByRole('complementary', {name: 'Note list'})).not.toBeInTheDocument();
    expect(document.querySelector('.lb-dscrim')).toHaveAttribute('data-state', 'closing');

    fireEvent.animationEnd(drawer);
    expect(document.querySelector('.lb-drawer')).not.toBeInTheDocument();
    expect(document.querySelector('.lb-dscrim')).not.toBeInTheDocument();
  });

  it('leaves even when the browser reports no end of the animation', () => {
    vi.useFakeTimers();
    setReducedMotion(false);
    const {rerender} = render(<Harness />);
    rerender(<Harness open={false} />);
    expect(document.querySelector('.lb-drawer')).toBeInTheDocument();
    act(() => {
      vi.advanceTimersByTime(500);
    });
    expect(document.querySelector('.lb-drawer')).not.toBeInTheDocument();
  });

  it('opens again at once when it is reopened while sliding out', () => {
    setReducedMotion(false);
    const {rerender} = render(<Harness />);
    rerender(<Harness open={false} />);
    rerender(<Harness />);
    const drawer = document.querySelector('.lb-drawer')!;
    expect(drawer).toHaveAttribute('data-state', 'open');
    expect(drawer).not.toHaveAttribute('inert');
  });

  it('is gone at once under prefers-reduced-motion', () => {
    setReducedMotion(true);
    const {rerender} = render(<Harness />);
    rerender(<Harness open={false} />);
    expect(document.querySelector('.lb-drawer')).not.toBeInTheDocument();
    expect(document.querySelector('.lb-dscrim')).not.toBeInTheDocument();
  });

  it('slides in the stylesheet, and not under prefers-reduced-motion', () => {
    const start = css.indexOf('@media (prefers-reduced-motion: reduce)');
    const reduced = css.slice(start, css.indexOf('\n  }\n', start));
    const moving = css.replace(reduced, '');
    expect(moving).toMatch(/\.lb-drawer\[data-state='open'\] \{[^}]*animation: lb-drawer-in var\(--t-drawer\)/);
    expect(moving).toMatch(/\.lb-drawer\[data-state='closing'\] \{\s*animation: lb-drawer-out var\(--t-drawer\)/);
    expect(css).toMatch(/@keyframes lb-drawer-in \{\s*from \{\s*transform: translateX\(-100%\)/);
    for (const selector of [".lb-drawer[data-state='open']", ".lb-drawer[data-state='closing']", '.lb-dscrim']) {
      expect(reduced, selector).toContain(selector);
    }
    expect(reduced).toMatch(/\.lb-drawer\[data-state='closing'\] \{\s*animation: none/);
  });
});
