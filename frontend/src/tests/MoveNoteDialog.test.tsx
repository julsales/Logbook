import '@testing-library/jest-dom/vitest';
import {cleanup, render, screen, waitFor, within} from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import {useState} from 'react';
import {afterEach, describe, expect, it, vi} from 'vitest';
import {MoveNoteDialog} from '../components/note/MoveNoteDialog';
import type {Notebook} from '../lib/notebooks';
import {notebook, shelf} from './notebookFixtures';

afterEach(cleanup);

type DialogProps = Parameters<typeof MoveNoteDialog>[0];

function renderDialog(props: Partial<DialogProps> = {}) {
  const handlers = {
    onMove: vi.fn(async (): Promise<string | void> => undefined),
    onClose: vi.fn(),
  };
  render(<MoveNoteDialog notebooks={shelf} {...handlers} {...props} />);
  return handlers;
}

describe('Move to… picker', () => {
  it('shows the notebook › section tree, with Loose notes, and where the note is now', () => {
    renderDialog({placement: {notebook: 'Biology', section: 'Cells'}});

    const dialog = screen.getByRole('dialog', {name: 'Move note'});
    const tree = within(dialog).getByRole('radiogroup', {name: 'Move to'});
    expect(
      within(tree)
        .getAllByRole('radio')
        .map((radio) => radio.closest('label')?.textContent),
    ).toEqual([
      'Biology',
      'CellsCurrent location',
      'Plants',
      'History',
      'Chemistry',
      'Math',
      'University',
      'Loose notes',
    ]);
    const current = within(tree).getByRole('radio', {name: /^Cells/});
    expect(current).toBeChecked();
    expect(current).toHaveFocus();
    // Nothing moves to where it already is.
    expect(within(dialog).getByRole('button', {name: 'Move'})).toBeDisabled();
  });

  it('moves to the section picked, and to a notebook without a section', async () => {
    const user = userEvent.setup();
    const handlers = renderDialog({placement: {notebook: 'Biology', section: 'Cells'}});

    await user.click(screen.getByRole('radio', {name: 'Plants'}));
    expect(screen.getByText('The note file moves to Biology › Plants.')).toBeInTheDocument();
    await user.click(screen.getByRole('button', {name: 'Move'}));
    await waitFor(() => expect(handlers.onMove).toHaveBeenLastCalledWith('Biology', 'Plants'));

    await user.click(screen.getByRole('radio', {name: 'History'}));
    await user.click(screen.getByRole('button', {name: 'Move'}));
    await waitFor(() => expect(handlers.onMove).toHaveBeenLastCalledWith('History', ''));

    await user.click(screen.getByRole('radio', {name: 'Loose notes'}));
    await user.click(screen.getByRole('button', {name: 'Move'}));
    await waitFor(() => expect(handlers.onMove).toHaveBeenLastCalledWith('', ''));
  });

  it('walks the tree with the arrow keys and moves with Enter', async () => {
    const user = userEvent.setup();
    const handlers = renderDialog({placement: {notebook: 'Biology', section: 'Cells'}});

    await user.keyboard('{ArrowDown}');
    expect(screen.getByRole('radio', {name: 'Plants'})).toBeChecked();
    await user.keyboard('{Enter}');

    await waitFor(() => expect(handlers.onMove).toHaveBeenCalledWith('Biology', 'Plants'));
  });

  it('says how many notes move, and waits for a destination when they come from different places', async () => {
    const user = userEvent.setup();
    const handlers = renderDialog({count: 3});

    const dialog = screen.getByRole('dialog', {name: 'Move 3 notes'});
    expect(within(dialog).getByText('Pick a notebook or a section.')).toBeInTheDocument();
    expect(within(dialog).getByRole('button', {name: 'Move'})).toBeDisabled();
    expect(within(dialog).queryByText('Current location')).not.toBeInTheDocument();

    await user.click(within(dialog).getByRole('radio', {name: 'Math'}));
    expect(within(dialog).getByText('The note files move to Math.')).toBeInTheDocument();
    await user.click(within(dialog).getByRole('button', {name: 'Move'}));
    await waitFor(() => expect(handlers.onMove).toHaveBeenCalledWith('Math', ''));
  });

  it('makes a notebook inline and picks it as the destination', async () => {
    const user = userEvent.setup();
    const onMove = vi.fn(async (): Promise<string | void> => undefined);
    const onCreateNotebook = vi.fn();

    function Harness() {
      const [notebooks, setNotebooks] = useState<Notebook[]>(shelf);
      return (
        <MoveNoteDialog
          notebooks={notebooks}
          placement={{notebook: '', section: ''}}
          onMove={onMove}
          onCreateNotebook={async (name) => {
            onCreateNotebook(name);
            setNotebooks((current) => [notebook({name}), ...current]);
            return {name};
          }}
          onClose={vi.fn()}
        />
      );
    }
    render(<Harness />);

    await user.click(screen.getByRole('button', {name: 'New notebook'}));
    const name = screen.getByRole('textbox', {name: 'Notebook name'});
    expect(name).toHaveFocus();
    expect(screen.getByRole('button', {name: 'Create'})).toBeDisabled();
    // Enter in the field makes the notebook; it does not send the move.
    await user.type(name, 'Physics{Enter}');

    expect(onCreateNotebook).toHaveBeenCalledWith('Physics');
    expect(onMove).not.toHaveBeenCalled();
    expect(await screen.findByRole('radio', {name: 'Physics'})).toBeChecked();
    expect(screen.queryByRole('textbox', {name: 'Notebook name'})).not.toBeInTheDocument();

    await user.click(screen.getByRole('button', {name: 'Move'}));
    await waitFor(() => expect(onMove).toHaveBeenCalledWith('Physics', ''));
  });

  it('keeps the name field open with the reason when the notebook cannot be made', async () => {
    const user = userEvent.setup();
    const handlers = renderDialog({
      onCreateNotebook: async () => ({error: 'A notebook named Biology already exists.'}),
    });

    await user.click(screen.getByRole('button', {name: 'New notebook'}));
    await user.type(screen.getByRole('textbox', {name: 'Notebook name'}), 'Biology');
    await user.click(screen.getByRole('button', {name: 'Create'}));

    expect(await screen.findByText('A notebook named Biology already exists.')).toBeInTheDocument();
    expect(screen.getByRole('textbox', {name: 'Notebook name'})).toBeInTheDocument();

    // Esc leaves the field first; the dialog stays.
    await user.click(screen.getByRole('textbox', {name: 'Notebook name'}));
    await user.keyboard('{Escape}');
    expect(screen.queryByRole('textbox', {name: 'Notebook name'})).not.toBeInTheDocument();
    expect(handlers.onClose).not.toHaveBeenCalled();
  });

  it('stays open with the reason when the move fails, and Esc closes it', async () => {
    const user = userEvent.setup();
    const handlers = renderDialog({
      placement: {notebook: 'Biology', section: 'Cells'},
      onMove: vi.fn(async () => 'A note with that file name is open elsewhere.'),
    });

    await user.click(screen.getByRole('radio', {name: 'History'}));
    await user.click(screen.getByRole('button', {name: 'Move'}));
    expect(await screen.findByText('A note with that file name is open elsewhere.')).toBeInTheDocument();

    await user.keyboard('{Escape}');
    expect(handlers.onClose).toHaveBeenCalled();
  });
});
