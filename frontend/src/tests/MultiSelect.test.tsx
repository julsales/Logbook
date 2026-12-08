import '@testing-library/jest-dom/vitest';
import {cleanup, render, screen, within} from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import {useState} from 'react';
import {afterEach, describe, expect, it, vi} from 'vitest';
import {NotebookPage} from '../components/notebooks/NotebookPage';
import {NotesDrawer} from '../components/NotesDrawer';
import {Today} from '../components/today/Today';
import {placementsByNote} from '../lib/notebooks';
import {notes, shelf} from './notebookFixtures';
import css from '../styles/trash.css?raw';

afterEach(cleanup);

function renderPage(notebook = shelf[0]) {
  const handlers = {
    onBack: vi.fn(),
    onOpenNote: vi.fn(),
    onNewNote: vi.fn(),
    onToggleFavorite: vi.fn(),
    onRename: vi.fn(),
    onDelete: vi.fn(),
    onExport: vi.fn(),
    onMoveNotes: vi.fn(),
    onDeleteNotes: vi.fn(),
    onAddSection: vi.fn(async (): Promise<string | void> => undefined),
  };
  render(<NotebookPage notebook={notebook} notes={notes} {...handlers} />);
  return handlers;
}

function checked(): string[] {
  return screen
    .getAllByRole('checkbox')
    .filter((box) => (box as HTMLInputElement).checked)
    .map((box) => box.getAttribute('aria-label') ?? '');
}

async function shiftClick(user: ReturnType<typeof userEvent.setup>, element: HTMLElement) {
  await user.keyboard('{Shift>}');
  await user.click(element);
  await user.keyboard('{/Shift}');
}

describe('note rows of a notebook', () => {
  it('give every note a checkbox and a three-dot menu with Move to… and Delete', async () => {
    const user = userEvent.setup();
    const handlers = renderPage();

    const rows = within(screen.getByRole('tabpanel')).getAllByRole('listitem');
    expect(rows).toHaveLength(4);
    for (const row of rows) {
      expect(within(row).getByRole('checkbox')).not.toBeChecked();
      expect(within(row).getByRole('button', {name: 'Note actions'})).toBeInTheDocument();
    }
    const menuButton = within(rows[2]).getByRole('button', {name: 'Note actions'});
    // Every row has the same menu, so the button says which note it is about.
    expect(menuButton).toHaveAccessibleDescription('Mitochondria');

    await user.click(menuButton);
    expect(screen.getAllByRole('menuitem').map((item) => item.textContent)).toEqual(['Move to…', 'Delete']);
    await user.click(screen.getByRole('menuitem', {name: 'Move to…'}));
    expect(handlers.onMoveNotes).toHaveBeenCalledWith([3], expect.any(Function));

    await user.click(menuButton);
    await user.click(screen.getByRole('menuitem', {name: 'Delete'}));
    // No confirmation: the note goes to the trash and the toast can undo it.
    expect(handlers.onDeleteNotes).toHaveBeenCalledWith([3]);
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
  });

  it('shows the selection bar once a row is selected, with the count', async () => {
    const user = userEvent.setup();
    const handlers = renderPage();
    expect(screen.queryByRole('toolbar', {name: 'Selection'})).not.toBeInTheDocument();
    expect(screen.getByRole('list')).toHaveAttribute('data-selecting', 'false');

    await user.click(screen.getByRole('checkbox', {name: 'Select Photosynthesis'}));

    const bar = screen.getByRole('toolbar', {name: 'Selection'});
    expect(bar).toHaveTextContent('1 selected');
    // Every checkbox stays in view while a selection is open.
    expect(screen.getByRole('list')).toHaveAttribute('data-selecting', 'true');
    // Selecting a note does not open it.
    expect(handlers.onOpenNote).not.toHaveBeenCalled();

    await user.click(screen.getByRole('checkbox', {name: 'Select Photosynthesis'}));
    expect(screen.queryByRole('toolbar', {name: 'Selection'})).not.toBeInTheDocument();
  });

  it('selects the rows in between with Shift-click, in the order they are listed', async () => {
    const user = userEvent.setup();
    renderPage();

    // Listed newest first: Cell respiration, Photosynthesis, Mitochondria, Reading plan.
    await user.click(screen.getByRole('checkbox', {name: 'Select Photosynthesis'}));
    await shiftClick(user, screen.getByRole('checkbox', {name: 'Select Reading plan'}));

    expect(checked()).toEqual(['Select Photosynthesis', 'Select Mitochondria', 'Select Reading plan']);
    expect(screen.getByRole('toolbar', {name: 'Selection'})).toHaveTextContent('3 selected');

    // A range also runs upwards from the last row clicked without Shift.
    await user.click(screen.getByRole('checkbox', {name: 'Select Reading plan'}));
    await user.click(screen.getByRole('checkbox', {name: 'Select Mitochondria'}));
    await user.click(screen.getByRole('checkbox', {name: 'Select Photosynthesis'}));
    expect(checked()).toEqual([]);
    await user.click(screen.getByRole('checkbox', {name: 'Select Mitochondria'}));
    await shiftClick(user, screen.getByRole('checkbox', {name: 'Select Cell respiration'}));
    expect(checked()).toEqual(['Select Cell respiration', 'Select Photosynthesis', 'Select Mitochondria']);
  });

  it('selects every row with Select all, and Esc clears the selection', async () => {
    const user = userEvent.setup();
    renderPage();

    await user.click(screen.getByRole('checkbox', {name: 'Select Mitochondria'}));
    await user.click(screen.getByRole('button', {name: 'Select all'}));
    expect(checked()).toHaveLength(4);
    expect(screen.getByRole('toolbar', {name: 'Selection'})).toHaveTextContent('4 selected');
    // Nothing more to select.
    expect(screen.queryByRole('button', {name: 'Select all'})).not.toBeInTheDocument();

    await user.keyboard('{Escape}');
    expect(checked()).toEqual([]);
    expect(screen.queryByRole('toolbar', {name: 'Selection'})).not.toBeInTheDocument();

    await user.click(screen.getByRole('checkbox', {name: 'Select Mitochondria'}));
    await user.keyboard('{Control>}a{/Control}');
    expect(checked()).toHaveLength(4);
    await user.click(screen.getByRole('button', {name: 'Clear selection'}));
    expect(checked()).toEqual([]);
  });

  it('lets Esc close an open menu before it clears the selection', async () => {
    const user = userEvent.setup();
    renderPage();

    await user.click(screen.getByRole('checkbox', {name: 'Select Mitochondria'}));
    await user.click(screen.getAllByRole('button', {name: 'Note actions'})[0]);
    await user.keyboard('{Escape}');
    expect(screen.queryByRole('menu')).not.toBeInTheDocument();
    expect(checked()).toEqual(['Select Mitochondria']);
  });

  it('moves or deletes the whole selection as one action', async () => {
    const user = userEvent.setup();
    const handlers = renderPage();

    await user.click(screen.getByRole('checkbox', {name: 'Select Cell respiration'}));
    await user.click(screen.getByRole('checkbox', {name: 'Select Mitochondria'}));
    const bar = screen.getByRole('toolbar', {name: 'Selection'});
    await user.click(within(bar).getByRole('button', {name: 'Move to…'}));
    expect(handlers.onMoveNotes).toHaveBeenCalledTimes(1);
    expect(handlers.onMoveNotes).toHaveBeenCalledWith([1, 3], expect.any(Function));
    // The selection stays until the move is done; then the page is told to clear it.
    expect(checked()).toHaveLength(2);

    await user.click(within(bar).getByRole('button', {name: 'Delete'}));
    expect(handlers.onDeleteNotes).toHaveBeenCalledTimes(1);
    expect(handlers.onDeleteNotes).toHaveBeenCalledWith([1, 3]);
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
    expect(screen.queryByRole('toolbar', {name: 'Selection'})).not.toBeInTheDocument();
  });

  it('keeps only the rows of the open section in a selection', async () => {
    const user = userEvent.setup();
    const handlers = renderPage();

    await user.click(screen.getByRole('checkbox', {name: 'Select Photosynthesis'}));
    await user.click(screen.getByRole('checkbox', {name: 'Select Mitochondria'}));
    await user.click(screen.getByRole('tab', {name: 'Cells'}));

    expect(screen.getByRole('toolbar', {name: 'Selection'})).toHaveTextContent('1 selected');
    await user.click(screen.getByRole('button', {name: 'Delete'}));
    expect(handlers.onDeleteNotes).toHaveBeenCalledWith([3]);
  });

  it('works the same in Loose notes', async () => {
    const user = userEvent.setup();
    const handlers = renderPage(shelf[5]);

    await user.click(screen.getByRole('checkbox', {name: 'Select Reading list'}));
    await user.click(within(screen.getByRole('toolbar', {name: 'Selection'})).getByRole('button', {name: 'Delete'}));
    expect(handlers.onDeleteNotes).toHaveBeenCalledWith([9]);
    await user.click(screen.getByRole('button', {name: 'Note actions'}));
    await user.click(screen.getByRole('menuitem', {name: 'Move to…'}));
    expect(handlers.onMoveNotes).toHaveBeenCalledWith([9], expect.any(Function));
  });
});

describe('note rows of the drawer', () => {
  function Drawer(props: Partial<Parameters<typeof NotesDrawer>[0]>) {
    const [searchText, setSearchText] = useState('');
    return (
      <NotesDrawer
        open
        notes={notes}
        notebooks={shelf}
        searchText={searchText}
        sourceFilter="all"
        onClose={vi.fn()}
        onCreateNote={vi.fn()}
        onOpenNote={vi.fn()}
        onSearchChange={setSearchText}
        onSourceFilterChange={vi.fn()}
        onAllNotebooks={vi.fn()}
        onNewNotebook={vi.fn()}
        {...props}
      />
    );
  }

  it('have the three-dot menu and the checkbox, and one action for the selection', async () => {
    const user = userEvent.setup();
    const onMoveNotes = vi.fn();
    const onDeleteNotes = vi.fn();
    const onClose = vi.fn();
    render(<Drawer onMoveNotes={onMoveNotes} onDeleteNotes={onDeleteNotes} onClose={onClose} />);
    const drawer = screen.getByRole('complementary', {name: 'Note list'});

    // Biology is open: Reading plan, then Cells (Cell respiration, Mitochondria), then Plants.
    await user.click(within(drawer).getByRole('checkbox', {name: 'Select Reading plan'}));
    await shiftClick(user, within(drawer).getByRole('checkbox', {name: 'Select Mitochondria'}));
    const bar = within(drawer).getByRole('toolbar', {name: 'Selection'});
    expect(bar).toHaveTextContent('3 selected');

    // Esc clears the selection first and leaves the drawer open.
    await user.keyboard('{Escape}');
    expect(onClose).not.toHaveBeenCalled();
    expect(within(drawer).queryByRole('toolbar', {name: 'Selection'})).not.toBeInTheDocument();
    await user.keyboard('{Escape}');
    expect(onClose).toHaveBeenCalledTimes(1);

    await user.click(within(drawer).getByRole('checkbox', {name: 'Select Reading plan'}));
    await user.click(within(drawer).getByRole('checkbox', {name: 'Select Photosynthesis'}));
    await user.click(
      within(within(drawer).getByRole('toolbar', {name: 'Selection'})).getByRole('button', {name: 'Move to…'}),
    );
    expect(onMoveNotes).toHaveBeenCalledWith([4, 2], expect.any(Function));

    await user.click(
      within(within(drawer).getByRole('toolbar', {name: 'Selection'})).getByRole('button', {name: 'Delete'}),
    );
    expect(onDeleteNotes).toHaveBeenCalledWith([4, 2]);
    expect(within(drawer).queryByRole('toolbar', {name: 'Selection'})).not.toBeInTheDocument();

    const menus = within(drawer).getAllByRole('button', {name: 'Note actions'});
    expect(menus[0]).toHaveAccessibleDescription('Reading plan');
    await user.click(menus[0]);
    await user.click(screen.getByRole('menuitem', {name: 'Delete'}));
    expect(onDeleteNotes).toHaveBeenLastCalledWith([4]);
  });
});

describe('a notebook page under the open drawer', () => {
  function PageWithDrawer() {
    const [open, setOpen] = useState(false);
    return (
      <>
        <NotebookPage
          notebook={shelf[0]}
          notes={notes}
          paused={open}
          onBack={vi.fn()}
          onOpenNote={vi.fn()}
          onNewNote={vi.fn()}
          onToggleFavorite={vi.fn()}
          onRename={vi.fn()}
          onDelete={vi.fn()}
          onExport={vi.fn()}
          onMoveNotes={vi.fn()}
          onDeleteNotes={vi.fn()}
          onAddSection={vi.fn(async (): Promise<string | void> => undefined)}
        />
        <button type="button" onClick={() => setOpen(true)}>
          Open drawer
        </button>
        <NotesDrawer
          open={open}
          notes={notes}
          notebooks={shelf}
          searchText=""
          sourceFilter="all"
          onClose={() => setOpen(false)}
          onCreateNote={vi.fn()}
          onOpenNote={vi.fn()}
          onSearchChange={vi.fn()}
          onSourceFilterChange={vi.fn()}
          onAllNotebooks={vi.fn()}
          onNewNotebook={vi.fn()}
          onMoveNotes={vi.fn()}
          onDeleteNotes={vi.fn()}
        />
      </>
    );
  }

  it('leaves Ctrl+A and Esc to the drawer list once both have a selection', async () => {
    const user = userEvent.setup();
    render(<PageWithDrawer />);
    const page = within(screen.getByRole('tabpanel'));

    await user.click(page.getByRole('checkbox', {name: 'Select Mitochondria'}));
    await user.click(screen.getByRole('button', {name: 'Open drawer'}));
    const drawer = within(screen.getByRole('complementary', {name: 'Note list'}));
    await user.click(drawer.getByRole('checkbox', {name: 'Select Reading plan'}));
    expect(drawer.getByRole('toolbar', {name: 'Selection'})).toHaveTextContent('1 selected');

    await user.keyboard('{Control>}a{/Control}');
    expect(drawer.getByRole('toolbar', {name: 'Selection'})).not.toHaveTextContent('1 selected');
    expect(page.getAllByRole('checkbox').filter((box) => (box as HTMLInputElement).checked)).toHaveLength(1);

    await user.keyboard('{Escape}');
    expect(drawer.queryByRole('toolbar', {name: 'Selection'})).not.toBeInTheDocument();
    // The page's own selection waited underneath.
    expect(page.getByRole('checkbox', {name: 'Select Mitochondria'})).toBeChecked();
  });
});

describe('recent notes on Today', () => {
  it('have the three-dot menu with Move to… and Delete', async () => {
    const user = userEvent.setup();
    const onMoveNote = vi.fn();
    const onDeleteNote = vi.fn();
    render(
      <Today
        notes={notes}
        notebooks={shelf}
        placements={placementsByNote(shelf)}
        onNewNote={vi.fn()}
        onImport={vi.fn()}
        onOpenNote={vi.fn()}
        onReview={vi.fn()}
        onOpenNotebook={vi.fn()}
        onAllNotebooks={vi.fn()}
        onToggleFavorite={vi.fn()}
        onMoveNote={onMoveNote}
        onDeleteNote={onDeleteNote}
      />,
    );
    const cards = within(screen.getByRole('region', {name: 'Recent notes'})).getAllByRole('listitem');
    expect(cards).toHaveLength(4);

    const menu = within(cards[1]).getByRole('button', {name: 'Note actions'});
    expect(menu).toHaveAccessibleDescription('French Revolution');
    await user.click(menu);
    await user.click(screen.getByRole('menuitem', {name: 'Move to…'}));
    expect(onMoveNote).toHaveBeenCalledWith(5);
    await user.click(menu);
    await user.click(screen.getByRole('menuitem', {name: 'Delete'}));
    expect(onDeleteNote).toHaveBeenCalledWith(5);
  });
});

describe('row checkbox', () => {
  it('shows under the pointer or the focus, on every row once one is selected, and always without hover', () => {
    const shown = css.match(/([^{}]+)\{\s*opacity: 1;\s*\}/g) ?? [];
    const selectors = shown.join('\n');
    expect(selectors).toMatch(/:hover > \.lb-ck/);
    expect(selectors).toMatch(/:focus-within > \.lb-ck/);
    expect(selectors).toMatch(/\[data-selecting='true'\] \.lb-ck/);
    expect(css).toMatch(/@media \(hover: none\) \{\s*\.lb-ck,/);
  });
});
