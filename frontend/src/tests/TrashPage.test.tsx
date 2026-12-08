import '@testing-library/jest-dom/vitest';
import {cleanup, render, screen, waitFor, within} from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import {afterEach, describe, expect, it, vi} from 'vitest';
import {TrashPage} from '../components/trash/TrashPage';
import {setLanguage} from '../i18n';
import {daysLeft, purgeLabel, restoredLabel} from '../lib/trash';
import {shelf} from './notebookFixtures';

const mocks = vi.hoisted(() => ({
  listTrash: vi.fn(),
  restoreFromTrash: vi.fn(),
  deleteFromTrashForever: vi.fn(),
  emptyTrash: vi.fn(),
}));

vi.mock('../../wailsjs/go/main/App', () => ({
  ListTrash: mocks.listTrash,
  RestoreFromTrash: mocks.restoreFromTrash,
  DeleteFromTrashForever: mocks.deleteFromTrashForever,
  EmptyTrash: mocks.emptyTrash,
}));

afterEach(() => {
  cleanup();
  vi.resetAllMocks();
});

const NOW = new Date('2026-12-06T12:00:00Z');

const chemistry = {
  id: 1,
  kind: 'notebook',
  name: 'Chemistry',
  notebook: 'Chemistry',
  section: '',
  color: 'moss',
  noteCount: 4,
  noteIds: [20, 21, 22, 23],
  trashedAt: '2026-12-05T10:00:00Z',
  purgeAt: '2027-01-04T10:00:00Z',
};
const krebs = {
  id: 2,
  kind: 'note',
  name: 'Krebs cycle',
  notebook: 'Biology',
  section: 'Cells',
  color: '',
  noteCount: 1,
  noteIds: [30],
  trashedAt: '2026-12-03T10:00:00Z',
  purgeAt: '2027-01-02T10:00:00Z',
};
const shopping = {
  id: 3,
  kind: 'note',
  name: 'Shopping',
  notebook: '',
  section: '',
  color: '',
  noteCount: 1,
  noteIds: [31],
  trashedAt: '2026-11-07T10:00:00Z',
  purgeAt: '2026-12-07T10:00:00Z',
};

function renderTrash(items: unknown[] = [chemistry, krebs, shopping]) {
  mocks.listTrash.mockResolvedValue(items);
  const handlers = {onChanged: vi.fn(), onNotify: vi.fn(), onError: vi.fn()};
  render(<TrashPage notebooks={shelf} now={NOW} {...handlers} />);
  return handlers;
}

/** What the toasts said: a toast's text may be worded only when it shows. */
function said(onNotify: ReturnType<typeof vi.fn>): string[] {
  return onNotify.mock.calls.map(([text]) => (typeof text === 'function' ? text() : text));
}

async function rows() {
  return within(await screen.findByRole('list', {name: 'Trash'})).getAllByRole('listitem');
}

describe('trash labels', () => {
  it('counts the days until an item is deleted forever', () => {
    expect(daysLeft('2027-01-04T10:00:00Z', NOW)).toBe(29);
    expect(purgeLabel('2027-01-04T10:00:00Z', NOW)).toBe('Deleted forever in 29 days');
    expect(purgeLabel('2026-12-07T10:00:00Z', NOW)).toBe('Deleted forever in 1 day');
    expect(purgeLabel('2026-12-06T09:00:00Z', NOW)).toBe('Deleted forever today');
    expect(purgeLabel('', NOW)).toBe('');
  });

  it('says where a restored item went, and its new name when it was renamed', () => {
    const base = {itemId: 1, noteIds: [], renamed: false};
    expect(restoredLabel([{...base, kind: 'note', name: 'Krebs cycle', notebook: 'Biology', section: 'Cells'}])).toBe(
      'Restored Krebs cycle to Biology › Cells',
    );
    // Its notebook is gone, so it came back to Loose notes.
    expect(restoredLabel([{...base, kind: 'note', name: 'Krebs cycle', notebook: '', section: ''}])).toBe(
      'Restored Krebs cycle to Loose notes',
    );
    expect(restoredLabel([{...base, kind: 'notebook', name: 'Biology', notebook: 'Biology', section: ''}])).toBe(
      'Restored Biology',
    );
    expect(
      restoredLabel([{...base, kind: 'notebook', name: 'Biology', notebook: 'Biology 2', section: '', renamed: true}]),
    ).toBe('Restored Biology, renamed to Biology 2');
    expect(
      restoredLabel([
        {...base, kind: 'notebook', name: 'Biology', notebook: 'Biology 2', section: '', renamed: true},
        {...base, kind: 'note', name: 'Shopping', notebook: '', section: ''},
      ]),
    ).toBe('Restored 2 items · Biology renamed to Biology 2');
  });

  it('says them in Brazilian Portuguese when the app is in Portuguese', () => {
    const base = {itemId: 1, noteIds: [], renamed: false};
    setLanguage('pt-BR');
    try {
      expect(purgeLabel('2027-01-04T10:00:00Z', NOW)).toBe('Exclusão definitiva em 29 dias');
      expect(purgeLabel('2026-12-06T09:00:00Z', NOW)).toBe('Exclusão definitiva hoje');
      expect(restoredLabel([{...base, kind: 'note', name: 'Ciclo de Krebs', notebook: '', section: ''}])).toBe(
        'Ciclo de Krebs voltou para Notas soltas',
      );
      expect(
        restoredLabel([
          {...base, kind: 'notebook', name: 'Biologia', notebook: 'Biologia 2', section: '', renamed: true},
          {...base, kind: 'note', name: 'Compras', notebook: '', section: ''},
        ]),
      ).toBe('2 itens restaurados · Biologia agora se chama Biologia 2');
    } finally {
      setLanguage('en');
    }
  });
});

describe('TrashPage', () => {
  it('shows row placeholders while the trash is read', () => {
    mocks.listTrash.mockReturnValue(new Promise(() => {}));
    render(<TrashPage notebooks={shelf} onChanged={vi.fn()} onNotify={vi.fn()} onError={vi.fn()} />);

    expect(screen.getByRole('status')).toHaveTextContent('Loading the trash…');
    expect(screen.queryByText('Trash is empty')).not.toBeInTheDocument();
  });

  it('says so when the trash is empty, and offers nothing to empty', async () => {
    renderTrash([]);

    expect(await screen.findByText('Trash is empty')).toBeInTheDocument();
    expect(screen.queryByRole('button', {name: 'Empty trash'})).not.toBeInTheDocument();
  });

  it('lists each item with its kind, where it was, when it was deleted and when it goes forever', async () => {
    renderTrash();

    const [notebookRow, noteRow, looseRow] = await rows();
    expect(notebookRow).toHaveTextContent('Chemistry Notebook, 4 notes');
    expect(notebookRow).toHaveTextContent('Deleted 5 Dec · Deleted forever in 29 days');
    // A notebook is one row in its own colour; a note takes the colour of its notebook.
    expect(notebookRow).toHaveClass('lb-n4');
    expect(notebookRow.querySelector('.lb-bk')).toHaveClass('lb-n4');
    expect(noteRow).toHaveTextContent('Krebs cycle Note, from Biology › Cells');
    expect(noteRow).toHaveTextContent('Deleted 3 Dec · Deleted forever in 27 days');
    expect(noteRow).toHaveClass('lb-n1');
    expect(looseRow).toHaveTextContent('Shopping Note, from Loose notes');
    expect(looseRow).toHaveTextContent('Deleted 7 Nov · Deleted forever in 1 day');
    expect(looseRow).toHaveClass('lb-n0');
    for (const row of [notebookRow, noteRow, looseRow]) {
      expect(within(row).getByRole('button', {name: /^Restore /})).toBeInTheDocument();
      expect(within(row).getByRole('button', {name: /^Delete .* forever$/})).toBeInTheDocument();
    }
  });

  it('restores a row at once and says where it went', async () => {
    const user = userEvent.setup();
    const handlers = renderTrash();
    mocks.restoreFromTrash.mockResolvedValue([
      {itemId: 2, kind: 'note', name: 'Krebs cycle', notebook: 'Biology', section: 'Cells', noteIds: [30]},
    ]);

    await user.click(await screen.findByRole('button', {name: 'Restore Krebs cycle'}));

    expect(mocks.restoreFromTrash).toHaveBeenCalledWith([2]);
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
    await waitFor(() => expect(said(handlers.onNotify)).toContain('Restored Krebs cycle to Biology › Cells'));
    await waitFor(() => expect(handlers.onChanged).toHaveBeenCalled());
    expect(mocks.listTrash).toHaveBeenCalledTimes(2);
  });

  it('says the new name of a notebook that came back renamed', async () => {
    const user = userEvent.setup();
    const handlers = renderTrash();
    mocks.restoreFromTrash.mockResolvedValue([
      {itemId: 1, kind: 'notebook', name: 'Chemistry', notebook: 'Chemistry 2', noteIds: [20], renamed: true},
    ]);

    await user.click(await screen.findByRole('button', {name: 'Restore Chemistry'}));

    await waitFor(() => expect(said(handlers.onNotify)).toContain('Restored Chemistry, renamed to Chemistry 2'));
  });

  it('deletes a row forever only after the confirmation', async () => {
    const user = userEvent.setup();
    const handlers = renderTrash();
    mocks.deleteFromTrashForever.mockResolvedValue(1);

    await user.click(await screen.findByRole('button', {name: 'Delete Chemistry forever'}));
    const dialog = screen.getByRole('dialog', {name: 'Delete Chemistry forever?'});
    expect(dialog).toHaveTextContent('The notebook and its 4 notes are deleted');
    expect(dialog).toHaveTextContent("This can't be undone.");
    // Cancel has the focus, so Enter cannot delete by accident.
    expect(within(dialog).getByRole('button', {name: 'Cancel'})).toHaveFocus();
    await user.click(within(dialog).getByRole('button', {name: 'Cancel'}));
    expect(mocks.deleteFromTrashForever).not.toHaveBeenCalled();

    await user.click(screen.getByRole('button', {name: 'Delete Chemistry forever'}));
    await user.click(
      within(screen.getByRole('dialog', {name: 'Delete Chemistry forever?'})).getByRole('button', {
        name: 'Delete forever',
      }),
    );

    expect(mocks.deleteFromTrashForever).toHaveBeenCalledWith([1]);
    await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument());
    expect(said(handlers.onNotify)).toContain('Deleted forever');
    expect(handlers.onChanged).toHaveBeenCalled();
  });

  it('keeps the confirmation open with the reason when deleting forever fails', async () => {
    const user = userEvent.setup();
    renderTrash();
    mocks.deleteFromTrashForever.mockRejectedValue(new Error('The file is locked.'));

    await user.click(await screen.findByRole('button', {name: 'Delete Krebs cycle forever'}));
    const dialog = screen.getByRole('dialog', {name: 'Delete Krebs cycle forever?'});
    await user.click(within(dialog).getByRole('button', {name: 'Delete forever'}));

    expect(await within(dialog).findByRole('alert')).toHaveTextContent('The file is locked.');
  });

  it('empties the trash only after the confirmation', async () => {
    const user = userEvent.setup();
    const handlers = renderTrash();
    mocks.emptyTrash.mockResolvedValue(3);

    await user.click(await screen.findByRole('button', {name: 'Empty trash'}));
    const dialog = screen.getByRole('dialog', {name: 'Empty trash?'});
    expect(dialog).toHaveTextContent("All 3 items in the trash are deleted forever. This can't be undone.");
    await user.keyboard('{Escape}');
    expect(mocks.emptyTrash).not.toHaveBeenCalled();

    await user.click(screen.getByRole('button', {name: 'Empty trash'}));
    mocks.listTrash.mockResolvedValue([]);
    await user.click(
      within(screen.getByRole('dialog', {name: 'Empty trash?'})).getByRole('button', {name: 'Empty trash'}),
    );

    expect(mocks.emptyTrash).toHaveBeenCalledTimes(1);
    expect(await screen.findByText('Trash is empty')).toBeInTheDocument();
    expect(said(handlers.onNotify)).toContain('Trash emptied');
  });

  it('selects rows, with Shift for a range, and restores or deletes the selection as one action', async () => {
    const user = userEvent.setup();
    const handlers = renderTrash();
    mocks.restoreFromTrash.mockResolvedValue([
      {itemId: 1, kind: 'notebook', name: 'Chemistry', notebook: 'Chemistry', noteIds: [20]},
      {itemId: 2, kind: 'note', name: 'Krebs cycle', notebook: 'Biology', section: 'Cells', noteIds: [30]},
      {itemId: 3, kind: 'note', name: 'Shopping', notebook: '', section: '', noteIds: [31]},
    ]);
    await rows();
    expect(screen.queryByRole('toolbar', {name: 'Selection'})).not.toBeInTheDocument();

    await user.click(screen.getByRole('checkbox', {name: 'Select Chemistry'}));
    await user.keyboard('{Shift>}');
    await user.click(screen.getByRole('checkbox', {name: 'Select Shopping'}));
    await user.keyboard('{/Shift}');

    const bar = screen.getByRole('toolbar', {name: 'Selection'});
    expect(bar).toHaveTextContent('3 selected');
    expect(screen.getByRole('checkbox', {name: 'Select Krebs cycle'})).toBeChecked();

    await user.click(within(bar).getByRole('button', {name: 'Delete forever'}));
    const dialog = screen.getByRole('dialog', {name: 'Delete 3 items forever?'});
    await user.click(within(dialog).getByRole('button', {name: 'Cancel'}));
    expect(mocks.deleteFromTrashForever).not.toHaveBeenCalled();

    await user.click(within(bar).getByRole('button', {name: 'Restore'}));
    expect(mocks.restoreFromTrash).toHaveBeenCalledWith([1, 2, 3]);
    await waitFor(() => expect(said(handlers.onNotify)).toContain('Restored 3 items'));
  });
});
