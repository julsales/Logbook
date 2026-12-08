import '@testing-library/jest-dom/vitest';
import {act, cleanup, render, screen, waitFor, within} from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import {afterEach, beforeEach, describe, expect, it, vi} from 'vitest';
import {Sidebar} from '../components/Sidebar';
import {ImportDialog} from '../components/importing/ImportDialog';
import {baseName, useImportFlow} from '../components/importing/useImportFlow';
import {shelf} from './notebookFixtures';
import {emitWailsEvent, resetWailsEventMock} from './wailsEventMock';

const mocks = vi.hoisted(() => ({
  cancelOperation: vi.fn(async () => undefined),
  folderImportResult: vi.fn(),
  importFileToNotebook: vi.fn(),
  importPDFToNotebook: vi.fn(),
  inspectPDFImport: vi.fn(),
  pickObsidianImportFolder: vi.fn(),
  pickPDFImportFile: vi.fn(),
  pickTXTImportFile: vi.fn(),
  scanImportFolder: vi.fn(),
  startFolderImport: vi.fn(),
}));

vi.mock('../lib/wailsEvents', async () => {
  const mock = await import('./wailsEventMock');
  return {onWailsEvent: mock.onWailsEvent};
});

vi.mock('../../wailsjs/go/main/App', () => ({
  CancelOperation: mocks.cancelOperation,
  FolderImportResult: mocks.folderImportResult,
  ImportFileToNotebook: mocks.importFileToNotebook,
  ImportPDFToNotebook: mocks.importPDFToNotebook,
  InspectPDFImport: mocks.inspectPDFImport,
  PickObsidianImportFolder: mocks.pickObsidianImportFolder,
  PickPDFImportFile: mocks.pickPDFImportFile,
  PickTXTImportFile: mocks.pickTXTImportFile,
  ScanImportFolder: mocks.scanImportFolder,
  StartFolderImport: mocks.startFolderImport,
}));

const vault = '/home/student/University';

const plan = {
  name: 'University',
  notes: 12,
  folders: 5,
  looseNotes: 2,
  single: {folder: 'University', name: 'University 2'},
  perFolder: [
    {folder: 'Biology', name: 'Biology 2'},
    {folder: 'History', name: 'History 2'},
    {folder: 'Math', name: 'Math'},
  ],
};

const outcome = {
  status: 'done',
  name: 'University',
  imported: 10,
  total: 12,
  notebooks: ['Biology 2', 'History 2', 'Math'],
  looseNotes: 2,
  skipped: [
    {path: 'Broken.md', reason: "Couldn't be read"},
    {path: 'Drawing.canvas', reason: 'Not a note'},
  ],
  skippedCount: 2,
};

const handlers = {onImported: vi.fn(), onOpenNotebooks: vi.fn(), onOpenNote: vi.fn()};

/** The rail's Import button and the dialog, wired as the app wires them. */
function Harness() {
  const flow = useImportFlow(handlers.onImported);
  return (
    <>
      <Sidebar importBadge={flow.badge} importLabel={flow.badgeLabel} onImports={flow.openDialog} />
      {flow.open ? (
        <ImportDialog
          flow={flow}
          notebooks={shelf}
          onOpenNotebooks={handlers.onOpenNotebooks}
          onOpenNote={handlers.onOpenNote}
        />
      ) : null}
    </>
  );
}

function importButton(name: string | RegExp = 'Import') {
  return within(screen.getByRole('navigation', {name: 'Main'})).getByRole('button', {name});
}

async function openDialog(user: ReturnType<typeof userEvent.setup>) {
  render(<Harness />);
  await user.click(importButton());
  return screen.getByRole('dialog', {name: 'Import'});
}

/** Opens the dialog and goes as far as the running folder import. */
async function startFolderImport(user: ReturnType<typeof userEvent.setup>) {
  mocks.pickObsidianImportFolder.mockResolvedValue(vault);
  mocks.scanImportFolder.mockResolvedValue(plan);
  mocks.startFolderImport.mockResolvedValue('job-1');
  await openDialog(user);
  await user.click(screen.getByRole('button', {name: /Obsidian vault or folder/}));
  await user.click(await screen.findByRole('button', {name: 'Import 12 notes'}));
  return screen.findByRole('dialog', {name: 'Importing University'});
}

beforeEach(() => {
  mocks.cancelOperation.mockResolvedValue(undefined);
});

afterEach(() => {
  cleanup();
  vi.clearAllMocks();
  resetWailsEventMock();
});

describe('import dialog', () => {
  it('starts with the three sources and says the originals are copied (Import)', async () => {
    const user = userEvent.setup();
    const dialog = await openDialog(user);

    expect(
      within(dialog)
        .getAllByRole('button')
        .map((button) => button.textContent),
    ).toEqual([
      '',
      'Obsidian vault or folder Its folders can become notebooks.',
      'TXT or Markdown One file becomes one note.',
      "PDF One file becomes one note. Scanned pages can't be read.",
    ]);
    expect(within(dialog).getByRole('button', {name: /Obsidian vault or folder/})).toHaveFocus();
    expect(dialog).toHaveTextContent('Logbook makes a copy. Your originals are never changed.');

    await user.click(within(dialog).getByRole('button', {name: 'Close'}));
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
    expect(importButton()).toHaveFocus();
  });

  it('stays on the sources when the system picker is cancelled', async () => {
    const user = userEvent.setup();
    mocks.pickObsidianImportFolder.mockResolvedValue('');
    await openDialog(user);

    await user.click(screen.getByRole('button', {name: /Obsidian vault or folder/}));
    expect(screen.getByRole('dialog', {name: 'Import'})).toBeInTheDocument();
    expect(mocks.scanImportFolder).not.toHaveBeenCalled();
  });

  it('reads the folder before asking, and can be cancelled meanwhile (Import-Scanning)', async () => {
    const user = userEvent.setup();
    let finishScan: (value: unknown) => void = () => {};
    mocks.pickObsidianImportFolder.mockResolvedValue(vault);
    mocks.scanImportFolder.mockReturnValue(new Promise((resolve) => (finishScan = resolve)));
    await openDialog(user);
    await user.click(screen.getByRole('button', {name: /Obsidian vault or folder/}));

    const dialog = await screen.findByRole('dialog', {name: 'Reading University'});
    expect(within(dialog).getByRole('progressbar', {name: 'Reading'})).not.toHaveAttribute('aria-valuenow');
    expect(mocks.scanImportFolder).toHaveBeenCalledWith(vault);

    await user.click(within(dialog).getByRole('button', {name: 'Cancel'}));
    expect(screen.getByRole('dialog', {name: 'Import'})).toBeInTheDocument();
    // A scan that answers after the cancel is ignored.
    await act(async () => finishScan(plan));
    expect(screen.getByRole('dialog', {name: 'Import'})).toBeInTheDocument();
  });

  it('confirms a folder with a notebook per folder by default (Import-Folder)', async () => {
    const user = userEvent.setup();
    mocks.pickObsidianImportFolder.mockResolvedValue(vault);
    mocks.scanImportFolder.mockResolvedValue(plan);
    await openDialog(user);
    await user.click(screen.getByRole('button', {name: /Obsidian vault or folder/}));

    const dialog = await screen.findByRole('dialog', {name: 'Import folder'});
    expect(dialog).toHaveTextContent('University');
    expect(dialog).toHaveTextContent('12 Markdown notes in 5 folders');
    expect(within(dialog).getByRole('radio', {name: 'A notebook per folder'})).toBeChecked();
    expect(dialog).toHaveTextContent('Biology, History and Math become notebooks. Their subfolders become sections.');
    expect(dialog).toHaveTextContent(
      'You already have notebooks with these names, so the new ones are called Biology 2 and History 2.',
    );
    expect(dialog).toHaveTextContent('2 notes at the top of the folder go to Loose notes.');

    await user.click(within(dialog).getByRole('radio', {name: 'One notebook'}));
    expect(dialog).toHaveTextContent('Everything goes into one notebook. Its folders become sections.');
    expect(dialog).toHaveTextContent('You already have a University notebook, so the new one is called University 2.');
    expect(dialog).not.toHaveTextContent('go to Loose notes');

    mocks.startFolderImport.mockResolvedValue('job-1');
    await user.click(within(dialog).getByRole('button', {name: 'Import 12 notes'}));
    expect(mocks.startFolderImport).toHaveBeenCalledWith(vault, 'single');
  });

  it('offers one notebook only when the folder has no subfolders', async () => {
    const user = userEvent.setup();
    mocks.pickObsidianImportFolder.mockResolvedValue('/home/student/Biology');
    mocks.scanImportFolder.mockResolvedValue({
      name: 'Biology',
      notes: 1,
      folders: 0,
      looseNotes: 1,
      single: {folder: 'Biology', name: 'Biology'},
      perFolder: [],
    });
    mocks.startFolderImport.mockResolvedValue('job-1');
    await openDialog(user);
    await user.click(screen.getByRole('button', {name: /Obsidian vault or folder/}));

    const dialog = await screen.findByRole('dialog', {name: 'Import folder'});
    expect(within(dialog).queryByRole('radiogroup')).not.toBeInTheDocument();
    expect(dialog).not.toHaveTextContent('You already have');
    await user.click(within(dialog).getByRole('button', {name: 'Import 1 note'}));
    expect(mocks.startFolderImport).toHaveBeenCalledWith('/home/student/Biology', 'single');
  });

  it('says a folder has nothing to import and offers another one (Import-Folder-Empty)', async () => {
    const user = userEvent.setup();
    mocks.pickObsidianImportFolder.mockResolvedValue('/home/student/Photos');
    mocks.scanImportFolder.mockResolvedValue({...plan, name: 'Photos', notes: 0, perFolder: []});
    await openDialog(user);
    await user.click(screen.getByRole('button', {name: /Obsidian vault or folder/}));

    const dialog = await screen.findByRole('dialog', {name: 'Import folder'});
    expect(dialog).toHaveTextContent('No Markdown notes in this folder');
    expect(within(dialog).queryByRole('button', {name: /^Import /})).not.toBeInTheDocument();
    await user.click(within(dialog).getByRole('button', {name: 'Choose another folder'}));
    expect(mocks.pickObsidianImportFolder).toHaveBeenCalledTimes(2);
    await user.click(await screen.findByRole('button', {name: 'Back'}));
    expect(screen.getByRole('dialog', {name: 'Import'})).toBeInTheDocument();
  });

  it('imports one file into the chosen notebook (Import-File, Import-Note-Done)', async () => {
    const user = userEvent.setup();
    mocks.pickTXTImportFile.mockResolvedValue('C:\\Users\\Student\\Reading list.md');
    mocks.importFileToNotebook.mockResolvedValue({ID: 41, Title: 'Reading List'});
    await openDialog(user);
    await user.click(screen.getByRole('button', {name: /TXT or Markdown/}));

    const dialog = await screen.findByRole('dialog', {name: 'Import TXT or Markdown'});
    expect(dialog).toHaveTextContent('Reading list.md');
    expect(dialog).toHaveTextContent('Markdown file');
    const select = within(dialog).getByRole('combobox', {name: 'Notebook'});
    expect(
      within(select)
        .getAllByRole('option')
        .map((option) => option.textContent),
    ).toEqual(['Loose notes', 'Biology', 'Chemistry', 'History', 'Math', 'University']);
    expect(select).toHaveValue('');
    await user.selectOptions(select, 'History');
    await user.click(within(dialog).getByRole('button', {name: 'Import note'}));

    expect(mocks.importFileToNotebook).toHaveBeenCalledWith('C:\\Users\\Student\\Reading list.md', 'History');
    const done = await screen.findByRole('dialog', {name: 'Imported Reading List'});
    expect(done).toHaveTextContent("It's in History.");
    expect(handlers.onImported).toHaveBeenCalled();
    await user.click(within(done).getByRole('button', {name: 'Open note'}));
    expect(handlers.onOpenNote).toHaveBeenCalledWith(41);
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
  });

  it('checks a PDF and warns about pages without text (Import-PDF)', async () => {
    const user = userEvent.setup();
    mocks.pickPDFImportFile.mockResolvedValue('/home/student/Cell biology.pdf');
    mocks.inspectPDFImport.mockResolvedValue({pages: 12, pagesWithText: 9});
    mocks.importPDFToNotebook.mockResolvedValue({ID: 7, Title: 'Cell Biology'});
    await openDialog(user);
    await user.click(screen.getByRole('button', {name: /^PDF/}));

    const dialog = await screen.findByRole('dialog', {name: 'Import PDF'});
    expect(dialog).toHaveTextContent('Cell biology.pdf');
    expect(dialog).toHaveTextContent('9 of 12 pages have text');
    expect(dialog).toHaveTextContent("Pages without text can't be read, so they are left out.");
    await user.click(within(dialog).getByRole('button', {name: 'Import note'}));

    expect(mocks.importPDFToNotebook).toHaveBeenCalledWith('/home/student/Cell biology.pdf', '');
    expect(await screen.findByRole('dialog', {name: 'Imported Cell Biology'})).toHaveTextContent(
      "It's in Loose notes.",
    );
  });

  it('stops at a scanned PDF and offers another one (Import-PDF-Empty)', async () => {
    const user = userEvent.setup();
    mocks.pickPDFImportFile.mockResolvedValue('/home/student/Scan 2019.pdf');
    mocks.inspectPDFImport.mockResolvedValue({pages: 30, pagesWithText: 0});
    await openDialog(user);
    await user.click(screen.getByRole('button', {name: /^PDF/}));

    const dialog = await screen.findByRole('dialog', {name: 'Import PDF'});
    expect(dialog).toHaveTextContent('No text found in 30 pages');
    expect(dialog).toHaveTextContent('This PDF looks scanned, so Logbook has no text to import from it.');
    expect(within(dialog).queryByRole('button', {name: 'Import note'})).not.toBeInTheDocument();
    expect(within(dialog).getByRole('button', {name: 'Choose another PDF'})).toHaveFocus();
  });

  it('shows the count while a folder imports (Import-Progress)', async () => {
    const user = userEvent.setup();
    const dialog = await startFolderImport(user);

    act(() => emitWailsEvent('operation:progress', {JobID: 'other-job', Current: 9, Total: 9}));
    act(() => emitWailsEvent('operation:progress', {JobID: 'job-1', Current: 3, Total: 12}));
    expect(dialog).toHaveTextContent('3 of 12 notes');
    expect(within(dialog).getByRole('progressbar', {name: 'Import progress'})).toHaveAttribute('aria-valuenow', '25');
    expect(dialog).toHaveTextContent('Stopping keeps the notes already imported.');
    expect(within(dialog).getByRole('button', {name: 'Continue in background'})).toHaveFocus();
  });

  it('lists the new notebooks and the skipped files at the end (Import-Done)', async () => {
    const user = userEvent.setup();
    await startFolderImport(user);
    mocks.folderImportResult.mockResolvedValue(outcome);
    act(() => emitWailsEvent('operation:done', {JobID: 'job-1', Status: 'success', Terminal: true}));

    const dialog = await screen.findByRole('dialog', {name: 'Imported 10 notes'});
    expect(mocks.folderImportResult).toHaveBeenCalledWith('job-1');
    expect(dialog).toHaveTextContent('New notebooks: Biology 2, History 2 and Math. 2 notes went to Loose notes.');
    const skipped = within(dialog).getByRole('button', {name: '2 files skipped'});
    expect(skipped).toHaveAttribute('aria-expanded', 'true');
    expect(
      within(dialog)
        .getAllByRole('listitem')
        .map((item) => item.textContent),
    ).toEqual(["Broken.mdCouldn't be read", 'Drawing.canvasNot a note']);
    await user.click(skipped);
    expect(within(dialog).queryByRole('listitem')).not.toBeInTheDocument();
    expect(handlers.onImported).toHaveBeenCalled();

    await user.click(within(dialog).getByRole('button', {name: 'Open notebooks'}));
    expect(handlers.onOpenNotebooks).toHaveBeenCalled();
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
  });

  it('still shows the result when the import ends before the job id comes back', async () => {
    const user = userEvent.setup();
    mocks.pickObsidianImportFolder.mockResolvedValue(vault);
    mocks.scanImportFolder.mockResolvedValue(plan);
    mocks.folderImportResult.mockResolvedValue(outcome);
    mocks.startFolderImport.mockImplementation(async () => {
      emitWailsEvent('operation:done', {JobID: 'job-1', Status: 'success', Terminal: true});
      return 'job-1';
    });
    await openDialog(user);
    await user.click(screen.getByRole('button', {name: /Obsidian vault or folder/}));
    await user.click(await screen.findByRole('button', {name: 'Import 12 notes'}));

    const dialog = await screen.findByRole('dialog', {name: 'Imported 10 notes'});
    expect(mocks.folderImportResult).toHaveBeenCalledWith('job-1');
    expect(dialog).toHaveTextContent('New notebooks: Biology 2, History 2 and Math.');
  });

  it('keeps what was imported when the import is stopped (Import-Stopped)', async () => {
    const user = userEvent.setup();
    const dialog = await startFolderImport(user);

    await user.click(within(dialog).getByRole('button', {name: 'Stop import'}));
    expect(mocks.cancelOperation).toHaveBeenCalledWith('job-1');
    expect(dialog).toHaveTextContent('Stopping…');
    expect(within(dialog).getByRole('button', {name: 'Stop import'})).toBeDisabled();

    mocks.folderImportResult.mockResolvedValue({
      ...outcome,
      status: 'stopped',
      imported: 4,
      skipped: [],
      skippedCount: 0,
    });
    act(() => emitWailsEvent('operation:done', {JobID: 'job-1', Status: 'canceled', Terminal: true}));
    const stopped = await screen.findByRole('dialog', {name: 'Import stopped'});
    expect(stopped).toHaveTextContent(
      '4 notes imported, 8 not imported. The imported notes stay in your notebooks. Your originals were not changed.',
    );
    await user.click(within(stopped).getByRole('button', {name: 'Done'}));
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
  });

  it('says nothing was imported when the folder cannot be read (Import-Failed)', async () => {
    const user = userEvent.setup();
    await startFolderImport(user);
    mocks.folderImportResult.mockResolvedValue({
      ...outcome,
      status: 'failed',
      imported: 0,
      notebooks: [],
      skipped: [],
      skippedCount: 0,
    });
    act(() => emitWailsEvent('operation:done', {JobID: 'job-1', Status: 'error', Terminal: true}));

    const dialog = await screen.findByRole('dialog', {name: 'Nothing imported'});
    expect(dialog).toHaveTextContent(
      "Logbook couldn't read University, so nothing was copied. Check that the folder is still there, then try again.",
    );
    mocks.pickObsidianImportFolder.mockResolvedValue('');
    await user.click(within(dialog).getByRole('button', {name: 'Try again'}));
    expect(mocks.pickObsidianImportFolder).toHaveBeenCalledTimes(2);
  });

  it('shows why a single file could not be imported', async () => {
    const user = userEvent.setup();
    mocks.pickTXTImportFile.mockResolvedValue('/home/student/huge.md');
    mocks.importFileToNotebook.mockRejectedValue(new Error('import source exceeds 2097152 byte limit'));
    await openDialog(user);
    await user.click(screen.getByRole('button', {name: /TXT or Markdown/}));
    await user.click(await screen.findByRole('button', {name: 'Import note'}));

    const dialog = await screen.findByRole('dialog', {name: 'Nothing imported'});
    expect(dialog).toHaveTextContent("Logbook couldn't read huge.md");
    expect(dialog).toHaveTextContent('import source exceeds 2097152 byte limit');
  });

  it('goes on in the background with a badge that reopens the progress (Home-Importing)', async () => {
    const user = userEvent.setup();
    const dialog = await startFolderImport(user);
    act(() => emitWailsEvent('operation:progress', {JobID: 'job-1', Current: 3, Total: 12}));

    await user.click(within(dialog).getByRole('button', {name: 'Continue in background'}));
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
    const button = importButton('Import running, 3 of 12 notes');
    expect(button.querySelector('.lb-rbadge')).toBeInTheDocument();
    expect(mocks.cancelOperation).not.toHaveBeenCalled();

    act(() => emitWailsEvent('operation:progress', {JobID: 'job-1', Current: 7, Total: 12}));
    await user.click(importButton('Import running, 7 of 12 notes'));
    expect(screen.getByRole('dialog', {name: 'Importing University'})).toHaveTextContent('7 of 12 notes');
    expect(importButton().querySelector('.lb-rbadge')).not.toBeInTheDocument();
  });

  it('keeps the badge after a background import ends, until the result is opened (Home-Imported)', async () => {
    const user = userEvent.setup();
    const dialog = await startFolderImport(user);
    await user.click(within(dialog).getByRole('button', {name: 'Continue in background'}));
    mocks.folderImportResult.mockResolvedValue(outcome);
    act(() => emitWailsEvent('operation:done', {JobID: 'job-1', Status: 'success', Terminal: true}));

    const button = await waitFor(() => importButton('Import finished, see the result'));
    expect(button.querySelector('.lb-rbadge.ok')).toBeInTheDocument();
    expect(handlers.onImported).toHaveBeenCalled();

    await user.click(button);
    expect(screen.getByRole('dialog', {name: 'Imported 10 notes'})).toHaveTextContent('2 files skipped');
    expect(importButton().querySelector('.lb-rbadge')).not.toBeInTheDocument();

    // Once the result was seen, Import starts from the sources again.
    await user.keyboard('{Escape}');
    await user.click(importButton());
    expect(screen.getByRole('dialog', {name: 'Import'})).toBeInTheDocument();
  });

  it('closing with Esc during an import does not stop it', async () => {
    const user = userEvent.setup();
    await startFolderImport(user);

    await user.keyboard('{Escape}');
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
    expect(mocks.cancelOperation).not.toHaveBeenCalled();
    expect(importButton(/Import running/)).toBeInTheDocument();
  });

  it('keeps focus inside the dialog', async () => {
    const user = userEvent.setup();
    const dialog = await openDialog(user);

    for (let step = 0; step < 6; step += 1) {
      await user.tab();
      expect(dialog).toContainElement(document.activeElement as HTMLElement);
    }
    await user.tab({shift: true});
    expect(dialog).toContainElement(document.activeElement as HTMLElement);
  });
});

describe('baseName', () => {
  it('reads the last part of Unix and Windows paths', () => {
    expect(baseName('/home/student/University')).toBe('University');
    expect(baseName('C:\\Users\\Student\\Reading list.md')).toBe('Reading list.md');
    expect(baseName('/home/student/University/')).toBe('University');
  });
});
