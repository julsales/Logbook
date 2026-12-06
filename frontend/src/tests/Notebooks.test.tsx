import '@testing-library/jest-dom/vitest';
import {cleanup, render, screen, waitFor, within} from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import {afterEach, describe, expect, it, vi} from 'vitest';
import {DeleteNotebookDialog} from '../components/notebooks/DeleteNotebookDialog';
import {NotebookDialog} from '../components/notebooks/NotebookDialog';
import {NotebookPage} from '../components/notebooks/NotebookPage';
import {NotebookShelf} from '../components/notebooks/NotebookShelf';
import {joinNames, normalizeNotebook, notebookNotes, placementsByNote, shortDate, todayStrip} from '../lib/notebooks';
import {notebook, notes, shelf} from './notebookFixtures';

afterEach(cleanup);

describe('notebook model', () => {
  it('reads a shelf entry from the backend and tolerates missing lists', () => {
    expect(
      normalizeNotebook({name: 'Biology', color: 'moss', favorite: true, noteCount: 2, noteIds: null, sections: null}),
    ).toEqual({
      name: 'Biology',
      color: 'moss',
      favorite: true,
      loose: false,
      noteCount: 2,
      noteIds: [],
      sections: [],
    });
    expect(normalizeNotebook({name: 'Odd', color: 'magenta'}).color).toBe('neutral');
  });

  it('places every note in its notebook and section', () => {
    const placements = placementsByNote(shelf);
    expect(placements.get(1)).toMatchObject({notebook: 'Biology', section: 'Cells', title: 'Biology', color: 'petrol'});
    expect(placements.get(4)).toMatchObject({notebook: 'Biology', section: ''});
    expect(placements.get(9)).toMatchObject({title: 'Loose notes', loose: true});
  });

  it('keeps the shelf order for the Today strip and stops at four', () => {
    expect(todayStrip(shelf).map((entry) => entry.name)).toEqual(['Biology', 'History', 'Chemistry', 'Math']);
  });

  it('lists the notes of a notebook newest first, or one section only', () => {
    expect(notebookNotes(shelf[0], notes).map((row) => [row.note.title, row.section])).toEqual([
      ['Cell respiration', 'Cells'],
      ['Photosynthesis', 'Plants'],
      ['Mitochondria', 'Cells'],
      ['Reading plan', ''],
    ]);
    expect(notebookNotes(shelf[0], notes, 'Cells').map((row) => row.note.title)).toEqual([
      'Cell respiration',
      'Mitochondria',
    ]);
  });

  it('formats names and dates for labels', () => {
    expect(joinNames(['Biology'])).toBe('Biology');
    expect(joinNames(['Biology', 'History', 'Math'])).toBe('Biology, History and Math');
    expect(shortDate('2026-11-03T10:00:00Z', new Date(2026, 11, 5))).toBe('3 Nov');
    expect(shortDate('2025-11-03T10:00:00Z', new Date(2026, 11, 5))).toBe('3 Nov 2025');
    expect(shortDate('')).toBe('');
  });
});

describe('NotebookShelf', () => {
  it('lists every notebook with its note count, Loose notes last, and a star each', async () => {
    const user = userEvent.setup();
    const onOpen = vi.fn();
    const onNew = vi.fn();
    const onToggleFavorite = vi.fn();
    render(<NotebookShelf notebooks={shelf} onOpen={onOpen} onNew={onNew} onToggleFavorite={onToggleFavorite} />);

    expect(screen.getByRole('heading', {level: 1, name: 'Notebooks'})).toBeInTheDocument();
    const rows = within(screen.getByRole('list', {name: 'Notebooks'})).getAllByRole('listitem');
    expect(rows.map((row) => within(row).getAllByRole('button')[0])).toEqual([
      screen.getByRole('button', {name: 'Biology 4 notes'}),
      screen.getByRole('button', {name: 'History 2 notes'}),
      screen.getByRole('button', {name: 'Chemistry 0 notes'}),
      screen.getByRole('button', {name: 'Math 1 note'}),
      screen.getByRole('button', {name: 'University 1 note'}),
      screen.getByRole('button', {name: 'Loose notes 1 note'}),
    ]);
    expect(screen.getByRole('button', {name: 'Favorite History'})).toHaveAttribute('aria-pressed', 'true');
    expect(screen.getByRole('button', {name: 'Favorite Loose notes'})).toHaveAttribute('aria-pressed', 'false');

    await user.click(screen.getByRole('button', {name: 'Math 1 note'}));
    expect(onOpen).toHaveBeenCalledWith(shelf[3]);
    await user.click(screen.getByRole('button', {name: 'Favorite Loose notes'}));
    expect(onToggleFavorite).toHaveBeenCalledWith(shelf[5]);
    await user.click(screen.getByRole('button', {name: 'New notebook'}));
    expect(onNew).toHaveBeenCalled();
  });
});

function renderPage(overrides: Partial<Parameters<typeof NotebookPage>[0]> = {}) {
  const handlers = {
    onBack: vi.fn(),
    onOpenNote: vi.fn(),
    onNewNote: vi.fn(),
    onToggleFavorite: vi.fn(),
    onRename: vi.fn(),
    onDelete: vi.fn(),
    onExport: vi.fn(),
    onAddSection: vi.fn(async (): Promise<string | void> => undefined),
  };
  render(<NotebookPage notebook={shelf[0]} notes={notes} dueCount={3} {...handlers} {...overrides} />);
  return handlers;
}

describe('NotebookPage', () => {
  it('shows the notebook, its counts and all its notes with their section', () => {
    renderPage();

    expect(screen.getByRole('heading', {level: 1, name: 'Biology'})).toBeInTheDocument();
    expect(screen.getByText('4 notes, 3 cards due')).toBeInTheDocument();
    expect(screen.getByRole('tab', {name: 'All notes'})).toHaveAttribute('aria-selected', 'true');
    const rows = within(screen.getByRole('tabpanel')).getAllByRole('button');
    expect(rows.map((row) => row.textContent)).toEqual([
      'Cell respiration Cells 3 Nov',
      'Photosynthesis Plants 26 Oct',
      'Mitochondria Cells 20 Oct',
      'Reading plan  2 Oct',
    ]);
  });

  it('filters the notes with the section tabs', async () => {
    const user = userEvent.setup();
    const handlers = renderPage();

    await user.click(screen.getByRole('tab', {name: 'Cells'}));
    expect(screen.getByRole('tab', {name: 'Cells'})).toHaveAttribute('aria-selected', 'true');
    expect(screen.getByRole('tab', {name: 'All notes'})).toHaveAttribute('aria-selected', 'false');
    const panel = screen.getByRole('tabpanel');
    expect(
      within(panel)
        .getAllByRole('button')
        .map((row) => row.textContent),
    ).toEqual(['Cell respiration  3 Nov', 'Mitochondria  20 Oct']);

    await user.click(within(panel).getByRole('button', {name: /Mitochondria/}));
    expect(handlers.onOpenNote).toHaveBeenCalledWith(3);
  });

  it('creates a note in the notebook, or in the section that is open', async () => {
    const user = userEvent.setup();
    const handlers = renderPage();

    await user.click(screen.getByRole('button', {name: 'New note'}));
    expect(handlers.onNewNote).toHaveBeenLastCalledWith('');
    await user.click(screen.getByRole('tab', {name: 'Plants'}));
    await user.click(screen.getByRole('button', {name: 'New note'}));
    expect(handlers.onNewNote).toHaveBeenLastCalledWith('Plants');
  });

  it('keeps rename, export and delete in the three-dot menu', async () => {
    const user = userEvent.setup();
    const handlers = renderPage();
    expect(screen.queryByRole('menu')).not.toBeInTheDocument();

    const more = screen.getByRole('button', {name: 'More actions'});
    await user.click(more);
    expect(screen.getAllByRole('menuitem').map((item) => item.textContent)).toEqual([
      'Rename notebook',
      'Export notebook',
      'Delete notebook',
    ]);
    await user.keyboard('{Escape}');
    expect(screen.queryByRole('menu')).not.toBeInTheDocument();
    expect(more).toHaveFocus();

    await user.click(more);
    await user.click(screen.getByRole('menuitem', {name: 'Rename notebook'}));
    expect(handlers.onRename).toHaveBeenCalled();
    await user.click(more);
    await user.click(screen.getByRole('menuitem', {name: 'Delete notebook'}));
    expect(handlers.onDelete).toHaveBeenCalled();
    await user.click(more);
    await user.click(screen.getByRole('menuitem', {name: 'Export notebook'}));
    expect(handlers.onExport).toHaveBeenCalled();
    expect(screen.queryByRole('menu')).not.toBeInTheDocument();
  });

  it('adds a section from the plus tab and opens it', async () => {
    const user = userEvent.setup();
    const onAddSection = vi.fn(async (name: string): Promise<string | void> =>
      name === 'Cells' ? 'A section with this name already exists.' : undefined,
    );
    renderPage({onAddSection});

    await user.click(screen.getByRole('button', {name: 'New section'}));
    const field = screen.getByRole('textbox', {name: 'Section name'});
    expect(field).toHaveFocus();
    await user.type(field, 'Cells{Enter}');
    expect(await screen.findByRole('alert')).toHaveTextContent('already exists');

    await user.clear(field);
    await user.type(field, 'Genetics{Enter}');
    await waitFor(() => expect(screen.queryByRole('textbox', {name: 'Section name'})).not.toBeInTheDocument());
    expect(onAddSection).toHaveBeenLastCalledWith('Genetics');
  });

  it('goes back to the shelf and toggles the favourite from the header', async () => {
    const user = userEvent.setup();
    const handlers = renderPage();

    await user.click(screen.getByRole('button', {name: 'All notebooks'}));
    expect(handlers.onBack).toHaveBeenCalled();
    await user.click(screen.getByRole('button', {name: 'Favorite Biology'}));
    expect(handlers.onToggleFavorite).toHaveBeenCalled();
  });

  it('shows Loose notes without sections, rename or delete', async () => {
    const user = userEvent.setup();
    renderPage({notebook: shelf[5], dueCount: undefined});

    expect(screen.getByRole('heading', {level: 1, name: 'Loose notes'})).toBeInTheDocument();
    expect(screen.getByText('1 note')).toBeInTheDocument();
    expect(screen.queryByRole('tablist')).not.toBeInTheDocument();
    expect(screen.getByRole('button', {name: /Reading list/})).toBeInTheDocument();
    await user.click(screen.getByRole('button', {name: 'More actions'}));
    expect(screen.getAllByRole('menuitem').map((item) => item.textContent)).toEqual(['Export notebook']);
  });

  it('says so when a notebook or a section has no notes', async () => {
    const user = userEvent.setup();
    renderPage({notebook: notebook({name: 'Chemistry', sections: [{name: 'Organic', noteIds: []}]})});

    expect(screen.getByText('No notes here yet. New note starts one.')).toBeInTheDocument();
    await user.click(screen.getByRole('tab', {name: 'Organic'}));
    expect(screen.getByText('No notes in Organic yet.')).toBeInTheDocument();
  });
});

describe('NotebookDialog', () => {
  it('creates a notebook from a name and one of the six cover colours', async () => {
    const user = userEvent.setup();
    const onSubmit = vi.fn(async (): Promise<string | void> => undefined);
    render(<NotebookDialog availableName={async (name) => name} onSubmit={onSubmit} onClose={vi.fn()} />);

    const dialog = screen.getByRole('dialog', {name: 'New notebook'});
    const name = within(dialog).getByRole('textbox', {name: 'Name'});
    expect(name).toHaveFocus();
    expect(within(dialog).getByRole('button', {name: 'Create notebook'})).toBeDisabled();
    expect(
      within(dialog)
        .getAllByRole('radio')
        .map((radio) => radio.getAttribute('aria-label')),
    ).toEqual(['Petrol', 'Coral', 'Plum', 'Moss', 'Kraft', 'Slate']);
    expect(within(dialog).getByRole('radio', {name: 'Petrol'})).toBeChecked();

    // The icon in the heading follows the chosen cover.
    const icon = dialog.querySelector('.lb-dlgh .lb-bk');
    expect(icon).toHaveClass('lb-n1');
    await user.click(within(dialog).getByRole('radio', {name: 'Moss'}));
    expect(icon).toHaveClass('lb-n4');

    await user.type(name, '  Organic chemistry ');
    await user.click(within(dialog).getByRole('button', {name: 'Create notebook'}));
    expect(onSubmit).toHaveBeenCalledWith('Organic chemistry', 'moss');
  });

  it('warns before creating a notebook whose name is taken', async () => {
    const user = userEvent.setup();
    const availableName = vi.fn(async (name: string) => (name === 'Biology' ? 'Biology 2' : name));
    render(<NotebookDialog availableName={availableName} onSubmit={vi.fn(async () => undefined)} onClose={vi.fn()} />);

    await user.type(screen.getByRole('textbox', {name: 'Name'}), 'Biology');
    expect(
      await screen.findByText('You already have a Biology notebook, so this one will be called Biology 2.'),
    ).toBeInTheDocument();
    await user.type(screen.getByRole('textbox', {name: 'Name'}), ' notes');
    await waitFor(() => expect(screen.queryByText(/You already have/)).not.toBeInTheDocument());
  });

  it('renames a notebook, shows a refusal, and closes with Esc', async () => {
    const user = userEvent.setup();
    const onClose = vi.fn();
    const onSubmit = vi.fn(async (): Promise<string | void> => 'a notebook with this name already exists');
    render(
      <NotebookDialog
        notebook={shelf[1]}
        availableName={vi.fn(async (name: string) => name)}
        onSubmit={onSubmit}
        onClose={onClose}
      />,
    );

    const dialog = screen.getByRole('dialog', {name: 'Rename notebook'});
    const name = within(dialog).getByRole('textbox', {name: 'Name'});
    expect(name).toHaveValue('History');
    expect(within(dialog).getByRole('radio', {name: 'Coral'})).toBeChecked();
    await user.clear(name);
    await user.type(name, 'Biology{Enter}');
    expect(onSubmit).toHaveBeenCalledWith('Biology', 'coral');
    expect(await within(dialog).findByText('a notebook with this name already exists')).toBeInTheDocument();
    expect(name).toHaveAttribute('aria-invalid', 'true');

    await user.keyboard('{Escape}');
    expect(onClose).toHaveBeenCalled();
  });
});

describe('DeleteNotebookDialog', () => {
  it('says the notebook goes to the trash and deletes only after the confirmation', async () => {
    const user = userEvent.setup();
    const onConfirm = vi.fn(async (): Promise<string | void> => undefined);
    const onClose = vi.fn();
    render(<DeleteNotebookDialog notebook={shelf[0]} onConfirm={onConfirm} onClose={onClose} />);

    const dialog = screen.getByRole('dialog', {name: 'Delete Biology?'});
    expect(dialog).toHaveTextContent('It goes to the trash with its 4 notes. You can restore it for 30 days.');
    // Cancel has the focus, so Enter cannot delete by accident.
    expect(within(dialog).getByRole('button', {name: 'Cancel'})).toHaveFocus();
    expect(onConfirm).not.toHaveBeenCalled();

    await user.click(within(dialog).getByRole('button', {name: 'Cancel'}));
    expect(onClose).toHaveBeenCalled();
    expect(onConfirm).not.toHaveBeenCalled();

    await user.click(within(dialog).getByRole('button', {name: 'Delete notebook'}));
    expect(onConfirm).toHaveBeenCalledTimes(1);
  });
});
