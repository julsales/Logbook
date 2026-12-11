import '@testing-library/jest-dom/vitest';
import {cleanup, render, screen, waitFor, within} from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import {afterEach, describe, expect, it, vi} from 'vitest';
import {SummariesTab} from '../components/note/SummariesTab';

const mocks = vi.hoisted(() => ({
  deleteSummary: vi.fn(),
  listNoteSummaries: vi.fn(),
  updateSummary: vi.fn(),
}));

vi.mock('../../wailsjs/go/main/App', () => ({
  DeleteSummary: mocks.deleteSummary,
  ListNoteSummaries: mocks.listNoteSummaries,
  UpdateSummary: mocks.updateSummary,
}));

const saved = {
  ID: 10,
  NoteID: 41,
  Scope: 'note',
  Markdown: 'Cells make **ATP**.',
  SourceHash: 'h1',
  UpdatedAt: '2026-11-03T10:00:00Z',
  Stale: false,
};

const selectionSaved = {
  ID: 11,
  NoteID: 41,
  Scope: 'selection',
  Markdown: 'Selection summary about **Allies**.',
  SourceHash: 'h1',
  UpdatedAt: '2026-11-04T10:00:00Z',
  Stale: false,
};

afterEach(() => {
  cleanup();
  vi.resetAllMocks();
});

describe('Summaries tab', () => {
  it('shows a sheet of text placeholders until the summaries are read', async () => {
    let resolve!: (value: (typeof saved)[]) => void;
    mocks.listNoteSummaries.mockReturnValue(new Promise((r) => (resolve = r)));

    render(<SummariesTab noteId={41} />);

    const status = screen.getByRole('status');
    expect(status).toHaveTextContent('Loading summaries…');
    expect(status).toHaveClass('lb-sheet');
    expect(status.querySelector('.lb-sk')).toHaveAttribute('aria-hidden', 'true');
    expect(screen.queryByText(/No summaries yet/)).not.toBeInTheDocument();

    resolve([saved]);

    expect(await screen.findByRole('article', {name: 'Whole note'})).toBeInTheDocument();
    expect(screen.queryByText('Loading summaries…')).not.toBeInTheDocument();
  });

  it('shows the saved summary as a dated ruled sheet', async () => {
    mocks.listNoteSummaries.mockResolvedValue([saved]);

    render(<SummariesTab noteId={41} onGenerate={() => {}} />);

    const sheet = await screen.findByRole('article', {name: 'Whole note'});
    expect(sheet).toHaveClass('lb-sheet', 'sum');
    expect(within(sheet).getByText(/^3 Nov/)).toHaveClass('lb-hand');
    expect(within(sheet).getByText('ATP').tagName).toBe('STRONG');
    expect(screen.getByText('1 saved')).toBeInTheDocument();
    expect(screen.queryByText('The note changed after this summary.')).not.toBeInTheDocument();
    expect(screen.getByRole('button', {name: 'Generate'})).not.toHaveClass('p');
  });

  it('lists multiple saved summaries, including selection summaries, and edits/deletes each one independently', async () => {
    mocks.listNoteSummaries.mockResolvedValue([selectionSaved, saved]);
    mocks.updateSummary.mockResolvedValue({...selectionSaved, Markdown: 'Updated selection.'});
    mocks.deleteSummary.mockResolvedValue(undefined);
    const user = userEvent.setup();

    render(<SummariesTab noteId={41} />);

    expect(await screen.findByText('2 saved')).toBeInTheDocument();
    const selectionSheet = screen.getByRole('article', {name: 'Selection summary'});
    const noteSheet = screen.getByRole('article', {name: 'Whole note'});
    expect(selectionSheet).toHaveTextContent('Selection summary about Allies.');
    expect(noteSheet).toHaveTextContent('Cells make ATP.');

    await user.click(within(selectionSheet).getByRole('button', {name: 'Edit summary'}));
    const box = within(selectionSheet).getByRole('textbox', {name: 'Summary text'});
    await user.clear(box);
    await user.type(box, 'Updated selection.');
    await user.click(within(selectionSheet).getByRole('button', {name: 'Save'}));

    await waitFor(() => expect(mocks.updateSummary).toHaveBeenCalledWith(11, 'Updated selection.'));
    expect(await within(selectionSheet).findByText('Updated selection.')).toBeInTheDocument();
    expect(noteSheet).toHaveTextContent('Cells make ATP.');

    await user.click(within(noteSheet).getByRole('button', {name: 'Delete summary'}));
    await user.click(
      within(screen.getByRole('dialog', {name: 'Delete this summary?'})).getByRole('button', {
        name: 'Delete summary',
      }),
    );

    await waitFor(() => expect(mocks.deleteSummary).toHaveBeenCalledWith(10));
    expect(screen.queryByRole('article', {name: 'Whole note'})).not.toBeInTheDocument();
    expect(screen.getByRole('article', {name: 'Selection summary'})).toBeInTheDocument();
    expect(screen.getByText('1 saved')).toBeInTheDocument();
  });

  it('says the note changed when the summary is older than the note, without replacing it', async () => {
    mocks.listNoteSummaries.mockResolvedValue([{...saved, Stale: true}]);

    render(<SummariesTab noteId={41} />);

    expect(await screen.findByText('The note changed after this summary.')).toBeInTheDocument();
    expect(screen.getByRole('article', {name: 'Whole note'})).toHaveTextContent('Cells make ATP.');
  });

  it('has an empty state whose Generate opens the AI panel', async () => {
    mocks.listNoteSummaries.mockResolvedValue([]);
    const onGenerate = vi.fn();
    const user = userEvent.setup();

    render(<SummariesTab noteId={41} onGenerate={onGenerate} />);

    expect(await screen.findByText('No summaries yet. Generate one and save it to keep it here.')).toBeInTheDocument();
    expect(screen.queryByRole('article')).not.toBeInTheDocument();
    const generate = screen.getByRole('button', {name: 'Generate'});
    expect(generate).toHaveClass('p');
    await user.click(generate);
    expect(onGenerate).toHaveBeenCalledTimes(1);
  });

  it('edits the summary in place and saves it', async () => {
    mocks.listNoteSummaries.mockResolvedValue([saved]);
    mocks.updateSummary.mockResolvedValue({...saved, Markdown: 'My own summary.'});
    const user = userEvent.setup();

    render(<SummariesTab noteId={41} />);
    await user.click(await screen.findByRole('button', {name: 'Edit summary'}));

    const box = screen.getByRole('textbox', {name: 'Summary text'});
    expect(box).toHaveFocus();
    expect(box).toHaveValue('Cells make **ATP**.');
    await user.clear(box);
    expect(screen.getByRole('button', {name: 'Save'})).toBeDisabled();
    await user.type(box, 'My own summary.');
    await user.click(screen.getByRole('button', {name: 'Save'}));

    await waitFor(() => expect(mocks.updateSummary).toHaveBeenCalledWith(10, 'My own summary.'));
    expect(await screen.findByText('My own summary.')).toBeInTheDocument();
    expect(screen.queryByRole('textbox', {name: 'Summary text'})).not.toBeInTheDocument();
  });

  it('leaves the edit with Esc without saving', async () => {
    mocks.listNoteSummaries.mockResolvedValue([saved]);
    const user = userEvent.setup();

    render(<SummariesTab noteId={41} />);
    await user.click(await screen.findByRole('button', {name: 'Edit summary'}));
    await user.type(screen.getByRole('textbox', {name: 'Summary text'}), ' more');
    await user.keyboard('{Escape}');

    expect(screen.queryByRole('textbox', {name: 'Summary text'})).not.toBeInTheDocument();
    expect(mocks.updateSummary).not.toHaveBeenCalled();
    expect(screen.getByRole('article', {name: 'Whole note'})).toHaveTextContent('Cells make ATP.');
  });

  it('deletes the summary only after a confirmation', async () => {
    mocks.listNoteSummaries.mockResolvedValue([saved]);
    mocks.deleteSummary.mockResolvedValue(undefined);
    const user = userEvent.setup();

    render(<SummariesTab noteId={41} />);
    await user.click(await screen.findByRole('button', {name: 'Delete summary'}));

    const dialog = screen.getByRole('dialog', {name: 'Delete this summary?'});
    expect(mocks.deleteSummary).not.toHaveBeenCalled();
    await user.keyboard('{Escape}');
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
    expect(dialog).not.toBeInTheDocument();

    await user.click(screen.getByRole('button', {name: 'Delete summary'}));
    await user.click(
      within(screen.getByRole('dialog', {name: 'Delete this summary?'})).getByRole('button', {
        name: 'Delete summary',
      }),
    );

    await waitFor(() => expect(mocks.deleteSummary).toHaveBeenCalledWith(10));
    expect(await screen.findByText(/No summaries yet/)).toBeInTheDocument();
  });

  it('keeps the confirmation open with the reason when the delete fails', async () => {
    mocks.listNoteSummaries.mockResolvedValue([saved]);
    mocks.deleteSummary.mockRejectedValue(new Error('The workspace is closed.'));
    const user = userEvent.setup();

    render(<SummariesTab noteId={41} />);
    await user.click(await screen.findByRole('button', {name: 'Delete summary'}));
    const dialog = screen.getByRole('dialog', {name: 'Delete this summary?'});
    await user.click(within(dialog).getByRole('button', {name: 'Delete summary'}));

    expect(await within(dialog).findByRole('alert')).toHaveTextContent('The workspace is closed.');
    expect(screen.getByRole('article', {name: 'Whole note'})).toBeInTheDocument();
  });

  it('reads the summaries again when one was saved from the AI panel', async () => {
    mocks.listNoteSummaries.mockResolvedValueOnce([]).mockResolvedValue([saved]);

    const {rerender} = render(<SummariesTab noteId={41} revision={0} />);
    await screen.findByText(/No summaries yet/);

    rerender(<SummariesTab noteId={41} revision={1} />);

    expect(await screen.findByRole('article', {name: 'Whole note'})).toBeInTheDocument();
    expect(mocks.listNoteSummaries).toHaveBeenCalledTimes(2);
  });

  it('reports a summary that cannot be loaded and shows the empty state', async () => {
    mocks.listNoteSummaries.mockRejectedValue(new Error('Database is locked.'));
    const onError = vi.fn();

    render(<SummariesTab noteId={41} onError={onError} />);

    await waitFor(() => expect(onError).toHaveBeenCalledWith('Database is locked.'));
    expect(screen.getByText(/No summaries yet/)).toBeInTheDocument();
  });

  it('does not render a script link from the summary text', async () => {
    mocks.listNoteSummaries.mockResolvedValue([{...saved, Markdown: '[pwn](javascript:alert(1))'}]);

    render(<SummariesTab noteId={41} />);

    const sheet = await screen.findByRole('article', {name: 'Whole note'});
    expect(sheet.innerHTML).not.toMatch(/javascript:/i);
  });
});
