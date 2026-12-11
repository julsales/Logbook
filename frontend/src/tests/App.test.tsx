import '@testing-library/jest-dom/vitest';
import {cleanup, render, screen, waitFor, within} from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import {afterEach, beforeAll, describe, expect, it, vi} from 'vitest';
import App from '../App';
import {setLanguage} from '../i18n';
import {resetQuizGeneration} from '../components/quiz/quizGeneration';
import {WORKSPACE_ERROR} from '../lib/workspaceErrors';
import noteCss from '../styles/note.css?raw';
import {emitWailsEvent, resetWailsEventMock} from './wailsEventMock';

const paths = {
  logFile: 'C:\\Users\\TestUser\\AppData\\Roaming\\Logbook\\logs\\logbook.jsonl',
  pdfImport: 'C:\\Users\\TestUser\\Downloads\\chapter.pdf',
  markdownDir: 'C:\\Users\\TestUser\\Documents\\Study notes',
  workspaceDB: 'C:\\Users\\TestUser\\AppData\\Roaming\\Logbook\\workspace.sqlite3',
  markdownImport: 'C:\\Users\\TestUser\\Documents\\mitochondria.md',
  obsidianVault: 'C:\\Users\\TestUser\\Documents\\Biology Vault',
  obsidianNote: 'C:\\Users\\TestUser\\Documents\\Biology Vault\\Biology\\mitochondria.md',
};

const mocks = vi.hoisted(() => ({
  attachTag: vi.fn(),
  createNote: vi.fn(),
  createDefaultWorkspace: vi.fn(),
  createDefaultWorkspaceWithFilesDir: vi.fn(),
  createTag: vi.fn(),
  trashNotes: vi.fn(),
  detachTag: vi.fn(),
  getNote: vi.fn(),
  importFile: vi.fn(),
  importPDFFile: vi.fn(),
  getPreferences: vi.fn(
    async (): Promise<{setupCompleted: boolean; theme: string; language: string; textSize?: string}> => ({
      setupCompleted: true,
      theme: 'dark',
      language: 'en',
    }),
  ),
  completeFirstRunSetup: vi.fn(async () => undefined),
  setThemePreference: vi.fn(async () => undefined),
  setInterfaceLanguage: vi.fn(async () => undefined),
  systemInterfaceLanguage: vi.fn(async () => ''),
  setTextSizePreference: vi.fn(async () => undefined),
  machineSummary: vi.fn(async () => ({ramGB: 16, vramGB: 8})),
  listNotes: vi.fn(),
  listNotebooks: vi.fn(async (): Promise<unknown[]> => []),
  availableNotebookName: vi.fn(async (name: string) => name),
  createNotebook: vi.fn(),
  createNoteInNotebook: vi.fn(),
  trashNotebook: vi.fn(),
  exportNotebook: vi.fn(),
  setNotebookFavorite: vi.fn(async () => undefined),
  listTagsForNote: vi.fn(),
  logFilePath: vi.fn(),
  pickObsidianImportFolder: vi.fn(),
  pickWorkspaceFilesFolder: vi.fn(),
  pickPDFImportFile: vi.fn(),
  pickTXTImportFile: vi.fn(),
  startObsidianImport: vi.fn(),
  syncBodyTags: vi.fn(),
  updateNote: vi.fn(),
  openDefaultWorkspace: vi.fn(),
  removeNoteFromWorkspace: vi.fn(),
  restoreCachedCopy: vi.fn(),
  startExport: vi.fn(async () => 'job'),
  startImport: vi.fn(async () => 'job'),
  listFlashcards: vi.fn(async () => []),
  listReviewHistory: vi.fn(async () => []),
  countDueCardsByNote: vi.fn(async () => ({})),
  listNotesOutOfReview: vi.fn(async () => []),
  listDueCards: vi.fn(async () => []),
  listDueCardsForNotes: vi.fn(async () => []),
  rateCard: vi.fn(async () => ({})),
  previewCardRatings: vi.fn(async () => []),
  createFlashcard: vi.fn(),
  updateFlashcard: vi.fn(),
  deleteFlashcard: vi.fn(),
  reorderFlashcards: vi.fn(),
  submitQuizAnswer: vi.fn(),
  completeQuiz: vi.fn(),
  startQuiz: vi.fn(async () => ({attempt: {id: 1}, questions: []})),
  listQuizzes: vi.fn(async (): Promise<unknown[]> => []),
  listQuizAttempts: vi.fn(async (): Promise<unknown[]> => []),
  startQuizAttempt: vi.fn(),
  startQuizGeneration: vi.fn(async () => 'job-quiz'),
  confirmChatFlashcards: vi.fn(),
  draftFlashcards: vi.fn(),
  draftNoteSummary: vi.fn(),
  saveNoteSummary: vi.fn(),
  deleteNoteSummary: vi.fn(),
  moveNotesToNotebook: vi.fn(),
  undoMoveNotes: vi.fn(),
  restoreFromTrash: vi.fn(),
  listTrash: vi.fn(async (): Promise<unknown[]> => []),
  deleteFromTrashForever: vi.fn(async () => 1),
  emptyTrash: vi.fn(async () => 1),
  explainSelection: vi.fn(),
  generateNoteSummary: vi.fn(),
  getNoteSummary: vi.fn(async () => ({NoteID: 0, Markdown: '', Stale: false})),
  listNoteSummaries: vi.fn(async () => [] as unknown[]),
  saveSelectionSummary: vi.fn(async () => ({ID: 2, NoteID: 41, Scope: 'selection', Markdown: '', Stale: false})),
  updateSummary: vi.fn(async () => ({ID: 1, NoteID: 41, Scope: 'note', Markdown: '', Stale: false})),
  deleteSummary: vi.fn(async () => undefined),
  listChatMessages: vi.fn(async () => []),
  ollamaReady: vi.fn(async () => false),
  proposeChatAction: vi.fn(),
  recommendedChatModel: vi.fn(async () => 'gemma3:4b'),
  selectedChatModel: vi.fn(async () => 'gemma3:4b'),
  listChatModelChoices: vi.fn(async () => [{id: 'gemma3:4b', compatible: true, recommended: true}]),
  setSelectedChatModel: vi.fn(async () => undefined),
  listDownloadableModels: vi.fn(async () => [
    {id: 'gemma3:4b', installed: false, compatible: true, recommended: true, embed: false},
    {id: 'nomic-embed-text', installed: false, compatible: true, recommended: false, embed: true},
  ]),
  startModelPull: vi.fn(async () => 'job-pull'),
  getChatPreprompt: vi.fn(async () => ''),
  setChatPreprompt: vi.fn(async () => undefined),
  startChat: vi.fn(async () => 'job-1'),
  startGeneralChat: vi.fn(async () => 'job-g1'),
  listGeneralChatMessages: vi.fn(async () => []),
  summarizeSelection: vi.fn(),
  updateNoteSummary: vi.fn(),
}));

/**
 * Renders the app and opens the notes drawer, for the tests that start by
 * picking a note from the list.
 */
async function renderWithNotesOpen() {
  render(<App />);
  await userEvent.setup().click(await screen.findByRole('button', {name: 'Notes'}));
}

beforeAll(() => {
  const rect = {bottom: 0, height: 0, left: 0, right: 0, top: 0, width: 0, x: 0, y: 0, toJSON: () => ({})};
  const rects = {length: 0, item: () => null, [Symbol.iterator]: function* () {}};
  Object.defineProperty(Range.prototype, 'getBoundingClientRect', {configurable: true, value: () => rect});
  Object.defineProperty(Range.prototype, 'getClientRects', {configurable: true, value: () => rects});
  (globalThis as any).ResizeObserver = class {
    observe() {}
    unobserve() {}
    disconnect() {}
  };
});

vi.mock('../lib/wailsEvents', async () => {
  const mock = await import('./wailsEventMock');
  return {
    onWailsEvent: mock.onWailsEvent,
  };
});

vi.mock('../../wailsjs/go/main/App', () => ({
  GetAILanguage: vi.fn().mockResolvedValue({
    selected: '',
    resolved: 'en',
    options: [
      {code: '', name: 'Auto (system language)'},
      {code: 'en', name: 'English'},
    ],
  }),
  SetAILanguage: vi.fn().mockResolvedValue(undefined),
  AttachTag: mocks.attachTag,
  CreateNote: mocks.createNote,
  CreateDefaultWorkspace: mocks.createDefaultWorkspace,
  CreateDefaultWorkspaceWithFilesDir: mocks.createDefaultWorkspaceWithFilesDir,
  CreateTag: mocks.createTag,
  TrashNotes: mocks.trashNotes,
  DetachTag: mocks.detachTag,
  GetNote: mocks.getNote,
  ImportFile: mocks.importFile,
  ImportPDFFile: mocks.importPDFFile,
  GetPreferences: mocks.getPreferences,
  CompleteFirstRunSetup: mocks.completeFirstRunSetup,
  SetThemePreference: mocks.setThemePreference,
  SetInterfaceLanguage: mocks.setInterfaceLanguage,
  SystemInterfaceLanguage: mocks.systemInterfaceLanguage,
  SetTextSizePreference: mocks.setTextSizePreference,
  MachineSummary: mocks.machineSummary,
  ListNotes: mocks.listNotes,
  ListTagsForNote: mocks.listTagsForNote,
  LogFilePath: mocks.logFilePath,
  OpenDefaultWorkspace: mocks.openDefaultWorkspace,
  PickObsidianImportFolder: mocks.pickObsidianImportFolder,
  PickPDFImportFile: mocks.pickPDFImportFile,
  PickTXTImportFile: mocks.pickTXTImportFile,
  PickWorkspaceFilesFolder: mocks.pickWorkspaceFilesFolder,
  StartObsidianImport: mocks.startObsidianImport,
  SyncBodyTags: mocks.syncBodyTags,
  StartExport: mocks.startExport,
  StartImport: mocks.startImport,
  ListNotebooks: mocks.listNotebooks,
  AvailableNotebookName: mocks.availableNotebookName,
  CreateNotebook: mocks.createNotebook,
  CreateNoteInNotebook: mocks.createNoteInNotebook,
  TrashNotebook: mocks.trashNotebook,
  ExportNotebook: mocks.exportNotebook,
  SetNotebookFavorite: mocks.setNotebookFavorite,
  ListFlashcards: mocks.listFlashcards,
  ListReviewHistory: mocks.listReviewHistory,
  CountDueCardsByNote: mocks.countDueCardsByNote,
  ListNotesOutOfReview: mocks.listNotesOutOfReview,
  ListDueCards: mocks.listDueCards,
  ListDueCardsForNotes: mocks.listDueCardsForNotes,
  RateCard: mocks.rateCard,
  PreviewCardRatings: mocks.previewCardRatings,
  CreateFlashcard: mocks.createFlashcard,
  UpdateFlashcard: mocks.updateFlashcard,
  DeleteFlashcard: mocks.deleteFlashcard,
  ReorderFlashcards: mocks.reorderFlashcards,
  SubmitQuizAnswer: mocks.submitQuizAnswer,
  CompleteQuiz: mocks.completeQuiz,
  ConfirmChatFlashcards: mocks.confirmChatFlashcards,
  StartQuiz: mocks.startQuiz,
  ListQuizzes: mocks.listQuizzes,
  ListQuizAttempts: mocks.listQuizAttempts,
  StartQuizAttempt: mocks.startQuizAttempt,
  StartQuizGeneration: mocks.startQuizGeneration,
  DraftFlashcards: mocks.draftFlashcards,
  DraftNoteSummary: mocks.draftNoteSummary,
  SaveNoteSummary: mocks.saveNoteSummary,
  SaveSelectionSummary: mocks.saveSelectionSummary,
  DeleteNoteSummary: mocks.deleteNoteSummary,
  DeleteSummary: mocks.deleteSummary,
  MoveNotesToNotebook: mocks.moveNotesToNotebook,
  UndoMoveNotes: mocks.undoMoveNotes,
  RestoreFromTrash: mocks.restoreFromTrash,
  ListTrash: mocks.listTrash,
  DeleteFromTrashForever: mocks.deleteFromTrashForever,
  EmptyTrash: mocks.emptyTrash,
  ExplainSelection: mocks.explainSelection,
  GenerateNoteSummary: mocks.generateNoteSummary,
  GetNoteSummary: mocks.getNoteSummary,
  ListNoteSummaries: mocks.listNoteSummaries,
  ListChatMessages: mocks.listChatMessages,
  RunningChat: vi.fn(async () => ({jobId: '', message: ''})),
  RunningChatAction: vi.fn(async () => ''),
  OllamaReady: mocks.ollamaReady,
  ProposeChatAction: mocks.proposeChatAction,
  RecommendedChatModel: mocks.recommendedChatModel,
  SelectedChatModel: mocks.selectedChatModel,
  ListChatModelChoices: mocks.listChatModelChoices,
  SetSelectedChatModel: mocks.setSelectedChatModel,
  ListDownloadableModels: mocks.listDownloadableModels,
  StartModelPull: mocks.startModelPull,
  GetChatPreprompt: mocks.getChatPreprompt,
  SetChatPreprompt: mocks.setChatPreprompt,
  StartChat: mocks.startChat,
  StartGeneralChat: mocks.startGeneralChat,
  ListGeneralChatMessages: mocks.listGeneralChatMessages,
  RunningGeneralChat: vi.fn(async () => ({jobId: '', message: ''})),
  SummarizeSelection: mocks.summarizeSelection,
  UpdateNoteSummary: mocks.updateNoteSummary,
  UpdateSummary: mocks.updateSummary,
  RestoreCachedCopy: mocks.restoreCachedCopy,
  RemoveNoteFromWorkspace: mocks.removeNoteFromWorkspace,
  UpdateNoteWithHash: async (req: any) => {
    const value = await mocks.updateNote(
      req.ID ?? req.id,
      req.Title ?? req.title,
      req.BodyMarkdown ?? req.bodyMarkdown,
      req.ExpectedContentHash ?? req.expectedContentHash,
    );
    return value?.Outcome ? value : {Note: value, Outcome: 'saved', RecoverySnapshot: ''};
  },
}));

afterEach(() => {
  cleanup();
  vi.clearAllMocks();
  resetWailsEventMock();
  resetQuizGeneration();
  mocks.listQuizzes.mockResolvedValue([]);
  mocks.listTrash.mockResolvedValue([]);
  mocks.startQuizGeneration.mockResolvedValue('job-quiz');
  mocks.logFilePath.mockResolvedValue(paths.logFile);
  mocks.getPreferences.mockResolvedValue({setupCompleted: true, theme: 'dark', language: 'en'});
  mocks.completeFirstRunSetup.mockResolvedValue(undefined);
  mocks.setThemePreference.mockResolvedValue(undefined);
  mocks.setInterfaceLanguage.mockResolvedValue(undefined);
  mocks.systemInterfaceLanguage.mockResolvedValue('');
  setLanguage('en');
  mocks.setTextSizePreference.mockResolvedValue(undefined);
  mocks.machineSummary.mockResolvedValue({ramGB: 16, vramGB: 8});
  mocks.listNotes.mockResolvedValue([]);
  mocks.listNotebooks.mockResolvedValue([]);
  mocks.availableNotebookName.mockImplementation(async (name: string) => name);
  mocks.setNotebookFavorite.mockResolvedValue(undefined);
  mocks.listTagsForNote.mockResolvedValue([]);
  mocks.trashNotes.mockResolvedValue({items: []});
  mocks.removeNoteFromWorkspace.mockResolvedValue(undefined);
  mocks.syncBodyTags.mockResolvedValue([]);
  mocks.openDefaultWorkspace.mockResolvedValue({
    Name: 'Test Workspace',
    Path: paths.workspaceDB,
    FilesPath: paths.markdownDir,
  });
  mocks.createTag.mockResolvedValue(undefined);
  mocks.ollamaReady.mockResolvedValue(false);
  mocks.getNoteSummary.mockResolvedValue({NoteID: 0, Markdown: '', Stale: false});
  mocks.listNoteSummaries.mockResolvedValue([]);
  mocks.recommendedChatModel.mockResolvedValue('gemma3:4b');
  mocks.selectedChatModel.mockResolvedValue('gemma3:4b');
  mocks.listChatModelChoices.mockResolvedValue([{id: 'gemma3:4b', compatible: true, recommended: true}]);
  mocks.setSelectedChatModel.mockResolvedValue(undefined);
  mocks.listDownloadableModels.mockResolvedValue([
    {id: 'gemma3:4b', installed: false, compatible: true, recommended: true, embed: false},
    {id: 'nomic-embed-text', installed: false, compatible: true, recommended: false, embed: true},
  ]);
  mocks.startModelPull.mockResolvedValue('job-pull');
  mocks.getChatPreprompt.mockResolvedValue('');
  mocks.setChatPreprompt.mockResolvedValue(undefined);
  mocks.listChatMessages.mockResolvedValue([]);
  mocks.startChat.mockResolvedValue('job-1');
  mocks.startGeneralChat.mockResolvedValue('job-g1');
  mocks.listGeneralChatMessages.mockResolvedValue([]);
  mocks.proposeChatAction.mockResolvedValue({id: 9, kind: 'draft_flashcards', markdown: 'Q: Term\nA: Def'});
});

mocks.logFilePath.mockResolvedValue(paths.logFile);
mocks.listNotes.mockResolvedValue([]);
mocks.listTagsForNote.mockResolvedValue([]);
mocks.openDefaultWorkspace.mockResolvedValue({
  Name: 'Test Workspace',
  Path: paths.workspaceDB,
  FilesPath: paths.markdownDir,
});
mocks.ollamaReady.mockResolvedValue(false);
mocks.getNoteSummary.mockResolvedValue({NoteID: 0, Markdown: '', Stale: false});
mocks.recommendedChatModel.mockResolvedValue('gemma3:4b');
mocks.selectedChatModel.mockResolvedValue('gemma3:4b');
mocks.listChatModelChoices.mockResolvedValue([{id: 'gemma3:4b', compatible: true, recommended: true}]);

async function replaceMarkdownEditorText(user: ReturnType<typeof userEvent.setup>, text: string) {
  const editor = screen.getByRole('textbox', {name: 'Markdown note editor'});
  await user.click(editor);
  await user.keyboard('{Control>}a{/Control}');
  await user.keyboard(text);
  await user.tab();
}

describe('Logbook app shell', () => {
  it('clears stale notes when a normal refresh fails', async () => {
    mocks.listNotes
      .mockResolvedValueOnce([
        {id: 41, title: 'Stale note', preview: 'Old content', updatedAt: '2026-07-06T12:00:00Z', source: 'manual'},
      ])
      .mockRejectedValueOnce(new Error('database unavailable'));

    await renderWithNotesOpen();
    expect(await screen.findByRole('button', {name: /Stale note/i})).toBeInTheDocument();

    emitWailsEvent('import:done', {imported: 0});

    expect(await screen.findByText('No notes yet')).toBeInTheDocument();
  });

  it('does not reopen a workspace from a stale notes refresh', async () => {
    let resolveStaleRefresh!: (notes: unknown[]) => void;
    const staleRefresh = new Promise<unknown[]>((resolve) => {
      resolveStaleRefresh = resolve;
    });
    mocks.listNotes
      .mockResolvedValueOnce([])
      .mockReturnValueOnce(staleRefresh)
      .mockRejectedValueOnce(new Error('workspace is not open'));

    await renderWithNotesOpen();
    await waitFor(() => expect(mocks.listNotes).toHaveBeenCalledTimes(1));

    emitWailsEvent('import:done', {imported: 1});
    emitWailsEvent('import:done', {imported: 0});
    expect(await screen.findByRole('dialog', {name: 'No workspace open'})).toBeInTheDocument();

    resolveStaleRefresh([
      {id: 99, title: 'Late note', preview: 'Late', updatedAt: '2026-07-06T12:00:00Z', source: 'manual'},
    ]);

    await waitFor(() => expect(screen.getByRole('dialog', {name: 'No workspace open'})).toBeInTheDocument());
  });

  it('recovers a missing note without leaving stale error state', async () => {
    mocks.openDefaultWorkspace.mockResolvedValue({
      Name: 'Test Workspace',
      Path: paths.workspaceDB,
      FilesPath: paths.markdownDir,
    });
    mocks.listNotes.mockResolvedValue([
      {id: 41, title: 'Mitochondria', preview: 'cached body', updatedAt: '2026-07-06T12:00:00Z', source: 'manual'},
    ]);
    mocks.getNote.mockResolvedValue({
      ID: 41,
      Title: 'Mitochondria',
      BodyMarkdown: 'cached body',
      ContentHash: 'cached-hash',
      FileStatus: 'missing',
      Source: 'manual',
      SourcePath: '41-mitochondria.md',
    });
    mocks.restoreCachedCopy.mockResolvedValue({
      ID: 41,
      Title: 'Mitochondria',
      BodyMarkdown: 'cached body',
      ContentHash: 'cached-hash',
      FileStatus: 'ok',
      Source: 'manual',
      SourcePath: '41-mitochondria.md',
    });
    const user = userEvent.setup();

    await renderWithNotesOpen();
    await user.click(await screen.findByRole('button', {name: /Mitochondria/i}));

    expect(screen.getByRole('region', {name: 'Note recovery'})).toBeInTheDocument();
    expect(screen.getAllByText(/Note is missing/i)).toHaveLength(2);

    await user.click(screen.getByRole('button', {name: 'Restore cached copy'}));

    await waitFor(() => {
      expect(mocks.restoreCachedCopy).toHaveBeenCalledWith(41);
      expect(screen.queryByRole('region', {name: 'Note recovery'})).not.toBeInTheDocument();
      expect(screen.queryByText(/Note is missing/i)).not.toBeInTheDocument();
      expect(screen.getByText('Saved')).toBeInTheDocument();
    });
  });

  it('removes a missing note once and closes its tab', async () => {
    mocks.openDefaultWorkspace.mockResolvedValue({
      Name: 'Test Workspace',
      Path: paths.workspaceDB,
      FilesPath: paths.markdownDir,
    });
    mocks.listNotes.mockResolvedValue([
      {id: 41, title: 'Mitochondria', preview: 'cached body', updatedAt: '2026-07-06T12:00:00Z', source: 'manual'},
    ]);
    mocks.getNote.mockResolvedValue({
      ID: 41,
      Title: 'Mitochondria',
      BodyMarkdown: 'cached body',
      FileStatus: 'missing',
      Source: 'manual',
      SourcePath: '41-mitochondria.md',
    });
    const user = userEvent.setup();

    await renderWithNotesOpen();
    await user.click(await screen.findByRole('button', {name: /Mitochondria/i}));
    await user.click(screen.getByRole('button', {name: 'Remove from workspace'}));

    await waitFor(() => {
      expect(mocks.removeNoteFromWorkspace).toHaveBeenCalledWith(41);
      expect(mocks.trashNotes).not.toHaveBeenCalled();
      expect(screen.queryByRole('tab', {name: 'Mitochondria'})).not.toBeInTheDocument();
    });
  });

  it('opens the import dialog from the sidebar without importing anything yet', async () => {
    const user = userEvent.setup();

    render(<App />);
    const importButton = within(screen.getByRole('navigation', {name: 'Main'})).getByRole('button', {name: 'Import'});
    await user.click(importButton);

    const dialog = screen.getByRole('dialog', {name: 'Import'});
    expect(within(dialog).getByRole('button', {name: /Obsidian vault or folder/})).toHaveFocus();
    expect(within(dialog).getByRole('button', {name: /TXT or Markdown/})).toBeInTheDocument();
    expect(within(dialog).getByRole('button', {name: /PDF/})).toBeInTheDocument();
    expect(mocks.startImport).not.toHaveBeenCalled();
    expect(mocks.pickObsidianImportFolder).not.toHaveBeenCalled();

    await user.keyboard('{Escape}');
    expect(screen.queryByRole('dialog', {name: 'Import'})).not.toBeInTheDocument();
    expect(importButton).toHaveFocus();
  });

  it('renders the empty shell without placeholder or fake notes', async () => {
    mocks.openDefaultWorkspace.mockRejectedValueOnce(new Error('workspace is not open'));
    render(<App />);
    expect(await screen.findByRole('dialog', {name: 'No workspace open'})).toBeInTheDocument();

    expect(screen.getByRole('banner')).toHaveTextContent('Logbook');
    expect(screen.getByRole('tablist', {name: 'Workspace tabs'})).toBeInTheDocument();
    expect(screen.queryByRole('tab', {name: 'Library'})).not.toBeInTheDocument();
    expect(screen.queryByPlaceholderText('Search notes, tags, or text...')).not.toBeInTheDocument();
    const rail = screen.getByRole('navigation', {name: 'Main'});
    expect(within(rail).getByRole('button', {name: 'Today'})).toHaveAttribute('aria-current', 'page');
    for (const name of ['Notes', 'Chat', 'Study', 'Import', 'Settings']) {
      expect(within(rail).getByRole('button', {name})).not.toHaveAttribute('aria-current');
    }
    expect(screen.queryByRole('button', {name: 'Exports'})).not.toBeInTheDocument();
    expect(screen.queryByRole('complementary', {name: 'Note list'})).not.toBeInTheDocument();
    expect(screen.getByRole('heading', {name: 'What are you studying?'})).toBeInTheDocument();
    expect(screen.queryByText('Mitochondria & Cellular Respiration')).not.toBeInTheDocument();
    expect(screen.queryByRole('textbox', {name: 'Markdown editor'})).not.toBeInTheDocument();
    expect(screen.queryByText(/Please enter your name/i)).not.toBeInTheDocument();
  });

  it('shows recovery guidance when the saved workspace folder is unavailable', async () => {
    mocks.openDefaultWorkspace.mockRejectedValueOnce(
      new Error(`${WORKSPACE_ERROR.FILES_DIR_UNAVAILABLE}: Access is denied.`),
    );

    render(<App />);

    expect(await screen.findByRole('alertdialog', {name: 'Workspace error'})).toBeInTheDocument();
    expect(screen.getByText(/Markdown folder is missing or inaccessible/i)).toBeInTheDocument();
    expect(screen.queryByRole('dialog', {name: 'No workspace open'})).not.toBeInTheDocument();
  });

  it('shows the animated welcome and then the setup on the first launch ever', async () => {
    mocks.getPreferences.mockResolvedValue({setupCompleted: false, theme: '', language: ''});
    mocks.openDefaultWorkspace.mockRejectedValueOnce(new Error(WORKSPACE_ERROR.NOT_CONFIGURED));
    const user = userEvent.setup();

    render(<App />);

    expect(await screen.findByRole('heading', {name: 'Welcome to Logbook'})).toBeInTheDocument();
    // Only the welcome is on screen: no shell behind it, no setup form yet.
    expect(screen.queryByRole('navigation', {name: 'Main'})).not.toBeInTheDocument();
    expect(screen.queryByRole('button', {name: 'Create new workspace'})).not.toBeInTheDocument();
    // The first run opens on Light paper.
    await waitFor(() => expect(document.documentElement.dataset.theme).toBe('light'));

    await user.click(screen.getByRole('button', {name: 'Next'}));

    expect(screen.getByRole('navigation', {name: 'Setup steps'})).toBeInTheDocument();
    expect(screen.getByRole('button', {name: 'Create new workspace'})).toBeInTheDocument();
    expect(screen.getByRole('button', {name: 'Open existing workspace'})).toBeInTheDocument();
    expect(screen.getByRole('button', {name: 'Import notes'})).toBeInTheDocument();
  });

  it('applies the saved note text size, and a new choice in Settings at once', async () => {
    mocks.getPreferences.mockResolvedValue({setupCompleted: true, theme: 'dark', language: 'en', textSize: 'large'});
    const user = userEvent.setup();

    render(<App />);

    await waitFor(() => expect(document.documentElement.dataset.textSize).toBe('large'));

    await user.click(await screen.findByRole('button', {name: 'Settings'}));
    const sizes = within(screen.getByRole('radiogroup', {name: 'Text size'}));
    expect(sizes.getByRole('radio', {name: 'Large'})).toBeChecked();
    await user.click(sizes.getByRole('radio', {name: 'Small'}));

    await waitFor(() => expect(document.documentElement.dataset.textSize).toBe('small'));
    expect(mocks.setTextSizePreference).toHaveBeenLastCalledWith('small');
  });

  it('never shows the setup again once it was completed, even with no workspace', async () => {
    mocks.getPreferences.mockResolvedValue({setupCompleted: true, theme: 'dark', language: 'en'});
    mocks.openDefaultWorkspace.mockRejectedValueOnce(new Error(WORKSPACE_ERROR.NOT_CONFIGURED));

    render(<App />);

    expect(await screen.findByRole('dialog', {name: 'No workspace open'})).toBeInTheDocument();
    expect(screen.queryByRole('heading', {name: 'Welcome to Logbook'})).not.toBeInTheDocument();
    expect(screen.queryByRole('navigation', {name: 'Setup steps'})).not.toBeInTheDocument();
  });

  it('skips the setup when a workspace already opens, whatever the saved flag says', async () => {
    mocks.getPreferences.mockResolvedValue({setupCompleted: false, theme: '', language: ''});

    render(<App />);

    expect(await screen.findByRole('navigation', {name: 'Main'})).toBeInTheDocument();
    await waitFor(() => expect(mocks.listNotes).toHaveBeenCalled());
    expect(screen.queryByRole('heading', {name: 'Welcome to Logbook'})).not.toBeInTheDocument();
  });

  it('does not fall back into the setup when the preferences cannot be read', async () => {
    mocks.getPreferences.mockRejectedValue(new Error('preferences path is not available'));
    mocks.openDefaultWorkspace.mockRejectedValueOnce(new Error(WORKSPACE_ERROR.NOT_CONFIGURED));

    render(<App />);

    expect(await screen.findByRole('dialog', {name: 'No workspace open'})).toBeInTheDocument();
    expect(screen.queryByRole('heading', {name: 'Welcome to Logbook'})).not.toBeInTheDocument();
  });

  it('finishes the first run by creating the workspace, saving the flag and opening the app', async () => {
    mocks.getPreferences.mockResolvedValue({setupCompleted: false, theme: '', language: ''});
    mocks.openDefaultWorkspace.mockRejectedValueOnce(new Error('workspace is not open'));
    mocks.createDefaultWorkspace.mockResolvedValue({
      Name: 'Biology',
      Path: paths.workspaceDB,
      FilesPath: paths.markdownDir,
    });
    const user = userEvent.setup();
    render(<App />);

    await user.click(await screen.findByRole('button', {name: 'Next'}));
    await user.click(screen.getByRole('button', {name: 'Create new workspace'}));
    await user.type(screen.getByLabelText('Workspace name'), 'Biology');
    await user.click(screen.getByRole('button', {name: 'Continue'}));
    await user.click(screen.getByRole('button', {name: 'Continue'}));
    await user.click(await screen.findByRole('button', {name: 'Skip for now'}));
    await user.click(screen.getByRole('radio', {name: 'Dark desk'}));
    expect(document.documentElement.dataset.theme).toBe('dark');
    expect(mocks.setThemePreference).toHaveBeenLastCalledWith('dark');
    await user.click(screen.getByRole('button', {name: 'Continue'}));

    expect(screen.getByRole('heading', {name: 'Your workspace is ready'})).toBeInTheDocument();
    expect(mocks.createDefaultWorkspace).not.toHaveBeenCalled();
    await user.click(screen.getByRole('button', {name: 'Open workspace'}));

    expect(mocks.createDefaultWorkspace).toHaveBeenCalledWith('Biology');
    await waitFor(() => expect(mocks.completeFirstRunSetup).toHaveBeenCalledTimes(1));
    expect(await screen.findByRole('navigation', {name: 'Main'})).toBeInTheDocument();
    expect(screen.queryByRole('navigation', {name: 'Setup steps'})).not.toBeInTheDocument();
    expect(screen.queryByRole('dialog', {name: 'No workspace open'})).not.toBeInTheDocument();
  });

  it('reopens the default workspace from the no-workspace dialog', async () => {
    mocks.openDefaultWorkspace.mockRejectedValueOnce(new Error('workspace is not open'));
    const user = userEvent.setup();
    render(<App />);
    const dialog = await screen.findByRole('dialog', {name: 'No workspace open'});
    expect(within(dialog).getByText('Logbook stores the workspace in app data automatically.')).toBeInTheDocument();
    expect(screen.queryByLabelText('Workspace database path')).not.toBeInTheDocument();

    await user.click(within(dialog).getByRole('button', {name: 'Open existing workspace'}));

    await waitFor(() => expect(screen.queryByRole('dialog', {name: 'No workspace open'})).not.toBeInTheDocument());
    expect(mocks.openDefaultWorkspace).toHaveBeenCalledTimes(3);
  });

  it('shows string workspace errors returned by Wails', async () => {
    mocks.openDefaultWorkspace.mockRejectedValueOnce(new Error('workspace is not open'));
    mocks.createDefaultWorkspace.mockRejectedValue('create workspace directory: permission denied');
    const user = userEvent.setup();
    render(<App />);

    await screen.findByRole('dialog', {name: 'No workspace open'});

    await user.click(screen.getByRole('button', {name: 'Create workspace'}));

    expect(await screen.findByText('create workspace directory: permission denied')).toBeInTheDocument();
    expect(mocks.createDefaultWorkspace).toHaveBeenCalledWith('My study notes');
    expect(screen.queryByText('Workspace action failed.')).not.toBeInTheDocument();
  });

  it('creates the first workspace with a Markdown folder chosen from the native picker', async () => {
    mocks.getPreferences.mockResolvedValue({setupCompleted: false, theme: '', language: ''});
    mocks.openDefaultWorkspace.mockRejectedValueOnce(new Error('workspace is not open'));
    mocks.pickWorkspaceFilesFolder.mockResolvedValue(paths.markdownDir);
    mocks.createDefaultWorkspaceWithFilesDir.mockResolvedValue({
      Name: 'My study notes',
      Path: paths.workspaceDB,
      FilesPath: paths.markdownDir,
    });
    const user = userEvent.setup();
    render(<App />);

    await user.click(await screen.findByRole('button', {name: 'Next'}));
    await user.click(screen.getByRole('button', {name: 'Create new workspace'}));
    await user.click(screen.getByRole('button', {name: 'Choose folder'}));
    expect(await screen.findByText(`Markdown files go to ${paths.markdownDir}`)).toBeInTheDocument();
    await user.click(screen.getByRole('button', {name: 'Continue'}));
    await user.click(screen.getByRole('button', {name: 'Continue'}));
    await user.click(await screen.findByRole('button', {name: 'Skip for now'}));
    await user.click(screen.getByRole('button', {name: 'Continue'}));
    await user.click(screen.getByRole('button', {name: 'Open workspace'}));

    expect(mocks.pickWorkspaceFilesFolder).toHaveBeenCalledTimes(1);
    expect(mocks.createDefaultWorkspaceWithFilesDir).toHaveBeenCalledWith('My study notes', paths.markdownDir);
    await waitFor(() => expect(screen.queryByRole('navigation', {name: 'Setup steps'})).not.toBeInTheDocument());
  });

  it('loads notes from the backend and renders them in the note list', async () => {
    mocks.listNotes.mockResolvedValue([
      {
        id: 41,
        title: 'Mitochondria',
        preview: 'ATP powers the cell.',
        updatedAt: '2026-07-06T12:00:00Z',
        source: 'manual',
        sourcePath: '',
      },
    ]);

    await renderWithNotesOpen();

    expect(await screen.findByRole('button', {name: /Mitochondria/i})).toBeInTheDocument();
    expect(screen.queryByText('No notes yet')).not.toBeInTheDocument();
  });

  it('groups the notes of the drawer under their notebooks and sections', async () => {
    mocks.listNotes.mockResolvedValue([
      {
        id: 41,
        title: 'Mitochondria',
        preview: 'ATP powers the cell.',
        updatedAt: '2026-07-06T12:00:00Z',
        source: 'obsidian',
        sourcePath: 'Biology/Cells/mitochondria.md',
      },
      {
        id: 42,
        title: 'Bonds',
        preview: 'Covalent bonds.',
        updatedAt: '2026-07-06T12:01:00Z',
        source: 'obsidian',
        sourcePath: 'Chemistry/bonds.md',
      },
      {
        id: 43,
        title: 'Reading list',
        preview: 'Root notes.',
        updatedAt: '2026-07-06T12:02:00Z',
        source: 'manual',
        sourcePath: '43-notes.md',
      },
    ]);
    mocks.listNotebooks.mockResolvedValue([
      {
        name: 'Biology',
        color: 'petrol',
        favorite: true,
        loose: false,
        noteCount: 1,
        noteIds: [],
        sections: [{name: 'Cells', noteIds: [41]}],
      },
      {name: 'Chemistry', color: 'coral', favorite: false, loose: false, noteCount: 1, noteIds: [42], sections: []},
      {name: '', color: 'neutral', favorite: false, loose: true, noteCount: 1, noteIds: [43], sections: []},
    ]);
    const user = userEvent.setup();

    await renderWithNotesOpen();

    const drawer = await screen.findByRole('complementary', {name: 'Note list'});
    const biology = await within(drawer).findByRole('button', {name: 'Biology'});
    // The first notebook with notes starts open; the others are closed.
    expect(biology).toHaveAttribute('aria-expanded', 'true');
    expect(
      within(within(drawer).getByRole('group', {name: 'Cells'})).getByRole('button', {name: 'Mitochondria'}),
    ).toBeInTheDocument();
    expect(within(drawer).queryByRole('button', {name: 'Bonds'})).not.toBeInTheDocument();

    await user.click(within(drawer).getByRole('button', {name: 'Chemistry'}));
    expect(within(drawer).getByRole('button', {name: 'Bonds'})).toBeInTheDocument();
    await user.click(within(drawer).getByRole('button', {name: 'Loose notes'}));
    expect(within(drawer).getByRole('button', {name: 'Reading list'})).toBeInTheDocument();

    await user.click(biology);
    expect(within(drawer).queryByRole('button', {name: 'Mitochondria'})).not.toBeInTheDocument();
    // The tree has no counters.
    expect(drawer).not.toHaveTextContent(/\d/);
  });

  it('renders the note as Markdown instead of a raw textarea', async () => {
    mocks.listNotes.mockResolvedValue([
      {
        id: 41,
        title: 'Mitochondria',
        preview: 'ATP powers the cell.',
        updatedAt: '2026-07-06T12:00:00Z',
        source: 'manual',
      },
    ]);
    mocks.getNote.mockResolvedValue({
      ID: 41,
      Title: 'Mitochondria',
      BodyMarkdown: 'The **mitochondrion** powers the cell.',
      Source: 'manual',
      SourcePath: '41-mitochondria.md',
      CreatedAt: '2026-07-06T12:00:00Z',
      UpdatedAt: '2026-07-06T12:00:00Z',
    });
    const user = userEvent.setup();

    await renderWithNotesOpen();
    await user.click(await screen.findByRole('button', {name: /Mitochondria/i}));

    expect(mocks.getNote).toHaveBeenCalledWith(41);
    expect(screen.getByRole('tab', {name: 'Mitochondria'})).toBeInTheDocument();
    expect(screen.queryByRole('button', {name: 'Back'})).not.toBeInTheDocument();
    expect(await screen.findByRole('textbox', {name: 'Note title'})).toHaveValue('Mitochondria');
    expect(screen.getByText(/^6 Jul/)).toHaveAttribute('datetime', '2026-07-06T12:00:00Z');
    expect(screen.getByRole('textbox', {name: 'Markdown note editor'})).toHaveTextContent(
      'The **mitochondrion** powers the cell.',
    );
    expect(screen.getByTestId('live-markdown-editor')).toBeInTheDocument();
    expect(screen.queryByRole('button', {name: 'Edit markdown'})).not.toBeInTheDocument();
  });

  it('uses a live-preview Markdown editor instead of exposing separate block editors', async () => {
    mocks.listNotes.mockResolvedValue([
      {
        id: 41,
        title: 'Mitochondria',
        preview: 'ATP powers the cell.',
        updatedAt: '2026-07-06T12:00:00Z',
        source: 'manual',
      },
    ]);
    mocks.getNote.mockResolvedValue({
      ID: 41,
      Title: 'Mitochondria',
      BodyMarkdown: 'The **mitochondrion** powers the cell.\nSecond **line** stays rendered.',
      Source: 'manual',
      SourcePath: '41-mitochondria.md',
      CreatedAt: '2026-07-06T12:00:00Z',
      UpdatedAt: '2026-07-06T12:00:00Z',
    });
    mocks.updateNote.mockResolvedValue({
      ID: 41,
      Title: 'Mitochondria',
      BodyMarkdown: 'The **mitochondrion** produces ATP.\nSecond **line** stays rendered.',
      Source: 'manual',
      SourcePath: '41-mitochondria.md',
      CreatedAt: '2026-07-06T12:00:00Z',
      UpdatedAt: '2026-07-06T12:00:01Z',
    });
    const user = userEvent.setup();

    await renderWithNotesOpen();
    await user.click(await screen.findByRole('button', {name: /Mitochondria/i}));

    const editor = screen.getByRole('textbox', {name: 'Markdown note editor'});
    expect(editor).toHaveTextContent('The **mitochondrion** powers the cell.');
    expect(editor).toHaveTextContent('Second **line** stays rendered.');
    expect(screen.queryByTestId('line-editor-0')).not.toBeInTheDocument();
    expect(screen.queryByTestId('block-editor-0')).not.toBeInTheDocument();
  });

  it('keeps opened notes as separate tabs and switches between them', async () => {
    mocks.listNotes.mockResolvedValue([
      {
        id: 41,
        title: 'Mitochondria',
        preview: 'ATP powers the cell.',
        updatedAt: '2026-07-06T12:00:00Z',
        source: 'manual',
      },
      {
        id: 42,
        title: 'Plasma Membrane',
        preview: 'A phospholipid bilayer.',
        updatedAt: '2026-07-06T12:01:00Z',
        source: 'manual',
      },
    ]);
    mocks.getNote.mockImplementation((id: number) =>
      Promise.resolve(
        id === 42
          ? {
              ID: 42,
              Title: 'Plasma Membrane',
              BodyMarkdown: 'A phospholipid bilayer.',
              Source: 'manual',
              SourcePath: '42-plasma-membrane.md',
              CreatedAt: '2026-07-06T12:01:00Z',
              UpdatedAt: '2026-07-06T12:01:00Z',
            }
          : {
              ID: 41,
              Title: 'Mitochondria',
              BodyMarkdown: 'ATP powers the cell.',
              Source: 'manual',
              SourcePath: '41-mitochondria.md',
              CreatedAt: '2026-07-06T12:00:00Z',
              UpdatedAt: '2026-07-06T12:00:00Z',
            },
      ),
    );
    const user = userEvent.setup();

    await renderWithNotesOpen();
    await user.click(await screen.findByRole('button', {name: /Mitochondria/i}));
    expect(screen.getByRole('tab', {name: 'Mitochondria'})).toHaveAttribute('aria-selected', 'true');

    await user.click(screen.getByRole('button', {name: 'Notes'}));
    await user.click(screen.getByRole('button', {name: /Plasma Membrane/i}));

    expect(screen.getByRole('tab', {name: 'Mitochondria'})).toHaveAttribute('aria-selected', 'false');
    expect(screen.getByRole('tab', {name: 'Plasma Membrane'})).toHaveAttribute('aria-selected', 'true');
    expect(await screen.findByRole('textbox', {name: 'Note title'})).toHaveValue('Plasma Membrane');

    await user.click(screen.getByRole('tab', {name: 'Mitochondria'}));

    expect(await screen.findByRole('textbox', {name: 'Note title'})).toHaveValue('Mitochondria');
    expect(screen.getByRole('tab', {name: 'Mitochondria'})).toHaveAttribute('aria-selected', 'true');
    expect(screen.getByRole('tab', {name: 'Plasma Membrane'})).toHaveAttribute('aria-selected', 'false');

    await user.click(screen.getByRole('button', {name: 'Close Plasma Membrane'}));

    expect(screen.queryByRole('tab', {name: 'Plasma Membrane'})).not.toBeInTheDocument();
    expect(screen.getByRole('tab', {name: 'Mitochondria'})).toHaveAttribute('aria-selected', 'true');

    await user.click(screen.getByRole('button', {name: 'Close Mitochondria'}));

    expect(screen.queryByRole('tab', {name: 'Mitochondria'})).not.toBeInTheDocument();
    expect(await screen.findByRole('heading', {name: 'Today'})).toBeInTheDocument();
  });

  it('does not keep the previous note tags when switching notes from the workspace tabs', async () => {
    mocks.listNotes.mockResolvedValue([
      {
        id: 41,
        title: '2 Guerra mundial',
        preview: 'Allies and Axis.',
        updatedAt: '2026-07-06T12:00:00Z',
        source: 'manual',
      },
      {
        id: 42,
        title: 'Fotossintese',
        preview: 'Chlorophyll captures light.',
        updatedAt: '2026-07-06T12:01:00Z',
        source: 'manual',
      },
    ]);
    mocks.getNote.mockImplementation((id: number) =>
      Promise.resolve(
        id === 42
          ? {
              ID: 42,
              Title: 'Fotossintese',
              BodyMarkdown: 'Chlorophyll captures light.',
              Source: 'manual',
              SourcePath: '42-fotossintese.md',
              CreatedAt: '2026-07-06T12:01:00Z',
              UpdatedAt: '2026-07-06T12:01:00Z',
            }
          : {
              ID: 41,
              Title: '2 Guerra mundial',
              BodyMarkdown: 'Allies and Axis.',
              Source: 'manual',
              SourcePath: '41-2-guerra-mundial.md',
              CreatedAt: '2026-07-06T12:00:00Z',
              UpdatedAt: '2026-07-06T12:00:00Z',
            },
      ),
    );
    let resolveFotossinteseTags: (tags: unknown) => void = () => {};
    mocks.listTagsForNote.mockImplementation((id: number) =>
      id === 42
        ? new Promise((resolve) => {
            resolveFotossinteseTags = resolve;
          })
        : Promise.resolve([{ID: 7, Name: 'historia', CreatedAt: '2026-07-06T12:00:00Z'}]),
    );
    const user = userEvent.setup();

    await renderWithNotesOpen();
    await user.click(await screen.findByRole('button', {name: /2 Guerra mundial/i}));
    expect(await screen.findByText('historia')).toBeInTheDocument();

    await user.click(screen.getByRole('button', {name: 'Notes'}));
    await user.click(await screen.findByRole('button', {name: /Fotossintese/i}));
    expect(await screen.findByRole('textbox', {name: 'Note title'})).toHaveValue('Fotossintese');

    await user.click(screen.getByRole('tab', {name: '2 Guerra mundial'}));
    expect(await screen.findByText('historia')).toBeInTheDocument();

    await user.click(screen.getByRole('tab', {name: 'Fotossintese'}));
    expect(await screen.findByRole('textbox', {name: 'Note title'})).toHaveValue('Fotossintese');
    expect(screen.queryByText('historia')).not.toBeInTheDocument();

    resolveFotossinteseTags([{ID: 9, Name: 'biologia', CreatedAt: '2026-07-06T12:01:00Z'}]);
    expect(await screen.findByText('biologia')).toBeInTheDocument();
  });

  it('shows a tags area with a plus button and creates a tag from typed input', async () => {
    mocks.listNotes.mockResolvedValue([
      {
        id: 41,
        title: 'Mitochondria',
        preview: 'ATP powers the cell.',
        updatedAt: '2026-07-06T12:00:00Z',
        source: 'manual',
      },
    ]);
    mocks.getNote.mockResolvedValue({
      ID: 41,
      Title: 'Mitochondria',
      BodyMarkdown: 'ATP powers the cell.',
      Source: 'manual',
      SourcePath: '41-mitochondria.md',
      CreatedAt: '2026-07-06T12:00:00Z',
      UpdatedAt: '2026-07-06T12:00:00Z',
    });
    mocks.createTag.mockResolvedValue({ID: 5, Name: 'biology', CreatedAt: '2026-07-06T12:00:00Z'});
    const user = userEvent.setup();

    await renderWithNotesOpen();
    await user.click(await screen.findByRole('button', {name: /Mitochondria/i}));
    await user.click(await screen.findByRole('button', {name: 'Add tag'}));
    await user.type(screen.getByPlaceholderText('Type a tag'), 'biology');
    await user.click(screen.getByRole('button', {name: 'Create tag'}));

    expect(mocks.createTag).toHaveBeenCalledWith('biology');
    expect(mocks.attachTag).toHaveBeenCalledWith(41, 5);
    expect(await screen.findByText('biology')).toBeInTheDocument();
  });

  it('limits new tag names to 24 characters', async () => {
    const longTag = 'neuroanatomy-and-cell-biology';
    const limitedTag = longTag.slice(0, 24);
    mocks.listNotes.mockResolvedValue([
      {
        id: 41,
        title: 'Mitochondria',
        preview: 'ATP powers the cell.',
        updatedAt: '2026-07-06T12:00:00Z',
        source: 'manual',
      },
    ]);
    mocks.getNote.mockResolvedValue({
      ID: 41,
      Title: 'Mitochondria',
      BodyMarkdown: 'ATP powers the cell.',
      Source: 'manual',
      SourcePath: '41-mitochondria.md',
      CreatedAt: '2026-07-06T12:00:00Z',
      UpdatedAt: '2026-07-06T12:00:00Z',
    });
    mocks.createTag.mockResolvedValue({ID: 5, Name: limitedTag, CreatedAt: '2026-07-06T12:00:00Z'});
    const user = userEvent.setup();

    await renderWithNotesOpen();
    await user.click(await screen.findByRole('button', {name: /Mitochondria/i}));
    await user.click(await screen.findByRole('button', {name: 'Add tag'}));
    const tagInput = screen.getByPlaceholderText('Type a tag');
    await user.type(tagInput, longTag);
    await user.click(screen.getByRole('button', {name: 'Create tag'}));

    expect(tagInput).toHaveAttribute('maxlength', '24');
    expect(mocks.createTag).toHaveBeenCalledWith(limitedTag);
    expect(await screen.findByText(limitedTag)).toBeInTheDocument();
  });

  it('lets a new empty note start editing from its first line', async () => {
    mocks.createNote.mockResolvedValue({
      ID: 99,
      Title: 'Untitled',
      BodyMarkdown: '',
      Source: 'manual',
      SourcePath: '99-untitled.md',
      CreatedAt: '2026-07-06T12:00:00Z',
      UpdatedAt: '2026-07-06T12:00:00Z',
    });
    mocks.updateNote.mockResolvedValue({
      ID: 99,
      Title: 'Untitled',
      BodyMarkdown: 'Fresh **note**',
      Source: 'manual',
      SourcePath: '99-untitled.md',
      CreatedAt: '2026-07-06T12:00:00Z',
      UpdatedAt: '2026-07-06T12:00:01Z',
    });
    const user = userEvent.setup();

    await renderWithNotesOpen();
    await user.click(
      within(screen.getByRole('complementary', {name: 'Note list'})).getByRole('button', {name: 'New note'}),
    );
    await replaceMarkdownEditorText(user, 'Fresh **note**');

    await waitFor(() => {
      expect(mocks.updateNote).toHaveBeenCalledWith(99, 'Untitled', 'Fresh **note**', '');
    });
    expect(screen.queryByRole('complementary', {name: 'Note list'})).not.toBeInTheDocument();
  });

  it('autosaves note edits without showing a save button', async () => {
    mocks.listNotes.mockResolvedValue([
      {
        id: 41,
        title: 'Mitochondria',
        preview: 'ATP powers the cell.',
        updatedAt: '2026-07-06T12:00:00Z',
        source: 'manual',
      },
    ]);
    mocks.getNote.mockResolvedValue({
      ID: 41,
      Title: 'Mitochondria',
      BodyMarkdown: 'ATP powers the cell.',
      Source: 'manual',
      SourcePath: '41-mitochondria.md',
      CreatedAt: '2026-07-06T12:00:00Z',
      UpdatedAt: '2026-07-06T12:00:00Z',
    });
    mocks.updateNote.mockResolvedValue({
      ID: 41,
      Title: 'Mitochondria',
      BodyMarkdown: 'ATP stores energy.',
      Source: 'manual',
      SourcePath: '41-mitochondria.md',
      CreatedAt: '2026-07-06T12:00:00Z',
      UpdatedAt: '2026-07-06T12:00:01Z',
    });
    const user = userEvent.setup();

    await renderWithNotesOpen();
    await user.click(await screen.findByRole('button', {name: /Mitochondria/i}));
    await replaceMarkdownEditorText(user, 'ATP stores energy.');

    expect(screen.queryByRole('button', {name: 'Save note'})).not.toBeInTheDocument();

    await waitFor(() => {
      expect(mocks.updateNote).toHaveBeenCalledWith(41, 'Mitochondria', 'ATP stores energy.', '');
    });
  });

  it('uses the opened content hash and reports an LWW recovery snapshot', async () => {
    mocks.listNotes.mockResolvedValue([
      {id: 41, title: 'Mitochondria', preview: 'ATP', updatedAt: '2026-07-06T12:00:00Z', source: 'manual'},
    ]);
    mocks.getNote.mockResolvedValue({
      ID: 41,
      Title: 'Mitochondria',
      BodyMarkdown: 'external edit',
      ContentHash: 'external-hash',
      FileStatus: 'ok',
      Source: 'manual',
      SourcePath: '41-mitochondria.md',
    });
    mocks.updateNote.mockResolvedValue({
      Note: {
        ID: 41,
        Title: 'Mitochondria',
        BodyMarkdown: 'latest draft',
        ContentHash: 'latest-hash',
        FileStatus: 'ok',
        Source: 'manual',
        SourcePath: '41-mitochondria.md',
      },
      Outcome: 'conflict_resolved',
      RecoverySnapshot: '.logbook/snapshots/41.md',
    });
    const user = userEvent.setup();

    await renderWithNotesOpen();
    await user.click(await screen.findByRole('button', {name: /Mitochondria/i}));
    await replaceMarkdownEditorText(user, 'latest draft');

    await waitFor(() => {
      expect(mocks.updateNote).toHaveBeenCalledWith(41, 'Mitochondria', 'latest draft', 'external-hash');
      expect(screen.getByText(/external edit was preserved/i)).toHaveTextContent('.logbook/snapshots/41.md');
    });
  });

  it('keeps advancing the content hash while typing through consecutive saves', async () => {
    mocks.listNotes.mockResolvedValue([
      {id: 41, title: 'Mitochondria', preview: 'opened body', updatedAt: '2026-07-06T12:00:00Z', source: 'manual'},
    ]);
    mocks.getNote.mockResolvedValue({
      ID: 41,
      Title: 'Mitochondria',
      BodyMarkdown: 'opened body',
      ContentHash: 'hash-0',
      FileStatus: 'ok',
      Source: 'manual',
      SourcePath: '41-mitochondria.md',
    });

    let resolveFirstSave!: (value: unknown) => void;
    let resolveSecondSave!: (value: unknown) => void;
    mocks.updateNote
      .mockImplementationOnce(
        () =>
          new Promise((resolve) => {
            resolveFirstSave = resolve;
          }),
      )
      .mockImplementationOnce(
        () =>
          new Promise((resolve) => {
            resolveSecondSave = resolve;
          }),
      )
      .mockImplementationOnce((_id, _title, bodyMarkdown, expectedContentHash) =>
        Promise.resolve({
          Note: {
            ID: 41,
            Title: 'Mitochondria',
            BodyMarkdown: bodyMarkdown,
            ContentHash: 'hash-3',
            FileStatus: 'ok',
            Source: 'manual',
            SourcePath: '41-mitochondria.md',
          },
          Outcome: expectedContentHash === 'hash-2' ? 'saved' : 'conflict_resolved',
          RecoverySnapshot: expectedContentHash === 'hash-2' ? '' : '.logbook/snapshots/41-false-conflict.md',
        }),
      );
    const user = userEvent.setup();

    await renderWithNotesOpen();
    await user.click(await screen.findByRole('button', {name: /Mitochondria/i}));

    await replaceMarkdownEditorText(user, 'draft one');
    await waitFor(() => {
      expect(mocks.updateNote).toHaveBeenNthCalledWith(1, 41, 'Mitochondria', 'draft one', 'hash-0');
    });

    await replaceMarkdownEditorText(user, 'draft two');
    await new Promise((resolve) => window.setTimeout(resolve, 600));
    resolveFirstSave({
      Note: {
        ID: 41,
        Title: 'Mitochondria',
        BodyMarkdown: 'draft one',
        ContentHash: 'hash-1',
        FileStatus: 'ok',
        Source: 'manual',
        SourcePath: '41-mitochondria.md',
      },
      Outcome: 'saved',
      RecoverySnapshot: '',
    });
    await waitFor(() => {
      expect(mocks.updateNote).toHaveBeenNthCalledWith(2, 41, 'Mitochondria', 'draft two', 'hash-1');
    });

    await replaceMarkdownEditorText(user, 'draft three');
    await new Promise((resolve) => window.setTimeout(resolve, 600));
    resolveSecondSave({
      Note: {
        ID: 41,
        Title: 'Mitochondria',
        BodyMarkdown: 'draft two',
        ContentHash: 'hash-2',
        FileStatus: 'ok',
        Source: 'manual',
        SourcePath: '41-mitochondria.md',
      },
      Outcome: 'saved',
      RecoverySnapshot: '',
    });

    await waitFor(() => {
      expect(mocks.updateNote).toHaveBeenNthCalledWith(3, 41, 'Mitochondria', 'draft three', 'hash-2');
    });
    expect(screen.queryByText(/external edit was preserved/i)).not.toBeInTheDocument();
  });

  it('keeps the draft and blocks navigation when the note file is missing', async () => {
    mocks.listNotes.mockResolvedValue([
      {id: 41, title: 'Mitochondria', preview: 'opened body', updatedAt: '2026-07-06T12:00:00Z', source: 'manual'},
      {id: 42, title: 'Cell Membrane', preview: 'lipids', updatedAt: '2026-07-06T12:00:00Z', source: 'manual'},
    ]);
    mocks.getNote.mockResolvedValue({
      ID: 41,
      Title: 'Mitochondria',
      BodyMarkdown: 'opened body',
      ContentHash: 'opened-hash',
      FileStatus: 'ok',
      Source: 'manual',
      SourcePath: '41-mitochondria.md',
    });
    mocks.updateNote.mockResolvedValue({
      Note: {
        ID: 41,
        Title: 'Mitochondria',
        BodyMarkdown: 'opened body',
        ContentHash: 'opened-hash',
        FileStatus: 'ok',
        Source: 'manual',
        SourcePath: '41-mitochondria.md',
      },
      Outcome: 'missing',
      RecoverySnapshot: '',
    });
    const user = userEvent.setup();

    await renderWithNotesOpen();
    await user.click(await screen.findByRole('button', {name: /Mitochondria/i}));
    await replaceMarkdownEditorText(user, 'unsaved draft');

    await waitFor(() => expect(mocks.updateNote).toHaveBeenCalled());
    await waitFor(() => {
      expect(screen.getByText(/Save failed/)).toBeInTheDocument();
      expect(screen.getByText(/note file is missing/i)).toBeInTheDocument();
    });
    expect(screen.getByRole('textbox', {name: 'Markdown note editor'})).toHaveTextContent('unsaved draft');
    expect(mocks.syncBodyTags).not.toHaveBeenCalled();

    await user.click(screen.getByRole('button', {name: 'Notes'}));
    await user.click(screen.getByRole('button', {name: /Cell Membrane/i}));
    // The switch is refused, so the drawer stays open over the unsaved note.
    await user.click(screen.getByRole('button', {name: 'Close notes panel'}));

    expect(mocks.updateNote).toHaveBeenCalledTimes(1);
    expect(mocks.getNote).toHaveBeenCalledTimes(1);
    expect(screen.getByRole('textbox', {name: 'Markdown note editor'})).toHaveTextContent('unsaved draft');
  });

  it('serializes saves and keeps only the latest pending draft', async () => {
    mocks.listNotes.mockResolvedValue([
      {id: 41, title: 'Mitochondria', preview: 'ATP', updatedAt: '2026-07-06T12:00:00Z', source: 'manual'},
    ]);
    mocks.getNote.mockResolvedValue({
      ID: 41,
      Title: 'Mitochondria',
      BodyMarkdown: 'opened',
      ContentHash: 'hash-1',
      FileStatus: 'ok',
      Source: 'manual',
      SourcePath: '41-mitochondria.md',
    });
    let resolveFirst!: (value: unknown) => void;
    const firstSave = new Promise((resolve) => {
      resolveFirst = resolve;
    });
    mocks.updateNote
      .mockImplementationOnce(() => firstSave)
      .mockResolvedValueOnce({
        ID: 41,
        Title: 'Mitochondria',
        BodyMarkdown: 'second draft',
        ContentHash: 'hash-3',
        FileStatus: 'ok',
        Source: 'manual',
        SourcePath: '41-mitochondria.md',
      });
    const user = userEvent.setup();

    await renderWithNotesOpen();
    await user.click(await screen.findByRole('button', {name: /Mitochondria/i}));
    await replaceMarkdownEditorText(user, 'first draft');
    await waitFor(() => expect(mocks.updateNote).toHaveBeenCalledTimes(1));
    await replaceMarkdownEditorText(user, 'second draft');
    await new Promise((resolve) => window.setTimeout(resolve, 600));
    expect(mocks.updateNote).toHaveBeenCalledTimes(1);

    resolveFirst({
      ID: 41,
      Title: 'Mitochondria',
      BodyMarkdown: 'first draft',
      ContentHash: 'hash-2',
      FileStatus: 'ok',
      Source: 'manual',
      SourcePath: '41-mitochondria.md',
    });
    await waitFor(() => {
      expect(mocks.updateNote).toHaveBeenNthCalledWith(2, 41, 'Mitochondria', 'second draft', 'hash-2');
    });
  });

  it('accepts Markdown heading commands in the live editor', async () => {
    mocks.listNotes.mockResolvedValue([
      {
        id: 41,
        title: 'Mitochondria',
        preview: 'ATP powers the cell.',
        updatedAt: '2026-07-06T12:00:00Z',
        source: 'manual',
      },
    ]);
    mocks.getNote.mockResolvedValue({
      ID: 41,
      Title: 'Mitochondria',
      BodyMarkdown: 'ATP powers the cell.',
      Source: 'manual',
      SourcePath: '41-mitochondria.md',
      CreatedAt: '2026-07-06T12:00:00Z',
      UpdatedAt: '2026-07-06T12:00:00Z',
    });
    mocks.updateNote.mockResolvedValue({
      ID: 41,
      Title: 'Mitochondria',
      BodyMarkdown: '## Cell Notes',
      Source: 'manual',
      SourcePath: '41-mitochondria.md',
      CreatedAt: '2026-07-06T12:00:00Z',
      UpdatedAt: '2026-07-06T12:00:01Z',
    });
    const user = userEvent.setup();

    await renderWithNotesOpen();
    await user.click(await screen.findByRole('button', {name: /Mitochondria/i}));
    await replaceMarkdownEditorText(user, '## Cell Notes');

    await waitFor(() => {
      expect(mocks.updateNote).toHaveBeenCalledWith(41, 'Mitochondria', '## Cell Notes', '');
    });
  });

  it('renders level-one through level-three headings while keeping their Markdown source editable', async () => {
    mocks.listNotes.mockResolvedValue([
      {
        id: 41,
        title: 'Mitochondria',
        preview: 'ATP powers the cell.',
        updatedAt: '2026-07-06T12:00:00Z',
        source: 'manual',
      },
    ]);
    mocks.getNote.mockResolvedValue({
      ID: 41,
      Title: 'Mitochondria',
      BodyMarkdown: '',
      Source: 'manual',
      SourcePath: '41-mitochondria.md',
    });
    const user = userEvent.setup();

    await renderWithNotesOpen();
    await user.click(await screen.findByRole('button', {name: /Mitochondria/i}));
    await replaceMarkdownEditorText(user, '# Biology\n## Cell Notes\n### Energy');

    const editor = screen.getByTestId('live-markdown-editor');
    const headingOne = editor.querySelector('.cm-md-heading-1');
    const headingTwo = editor.querySelector('.cm-md-heading-2');
    const headingThree = editor.querySelector('.cm-md-heading-3');
    expect(headingOne).toBeInTheDocument();
    expect(headingTwo).toBeInTheDocument();
    expect(headingThree).toBeInTheDocument();
    expect(getComputedStyle(headingOne!).fontSize).toBe('2rem');
    expect(getComputedStyle(headingTwo!).fontSize).toBe('1.5rem');
    expect(getComputedStyle(headingThree!).fontSize).toBe('1.125rem');
    expect(getComputedStyle(headingOne!).fontWeight).toBe('600');
    expect(getComputedStyle(headingTwo!).fontWeight).toBe('600');
    expect(getComputedStyle(headingThree!).fontWeight).toBe('600');
    expect(screen.getByRole('textbox', {name: 'Markdown note editor'})).toHaveTextContent(
      '# Biology## Cell Notes### Energy',
    );
  });

  it('renders the complete text between single asterisks as emphasis', async () => {
    mocks.listNotes.mockResolvedValue([
      {
        id: 41,
        title: 'Mitochondria',
        preview: 'ATP powers the cell.',
        updatedAt: '2026-07-06T12:00:00Z',
        source: 'manual',
      },
    ]);
    mocks.getNote.mockResolvedValue({
      ID: 41,
      Title: 'Mitochondria',
      BodyMarkdown: '',
      Source: 'manual',
      SourcePath: '41-mitochondria.md',
    });
    const user = userEvent.setup();

    await renderWithNotesOpen();
    await user.click(await screen.findByRole('button', {name: /Mitochondria/i}));
    await replaceMarkdownEditorText(user, '*ola*\nplain *mundo* text');

    const editor = screen.getByTestId('live-markdown-editor');
    const emphasized = Array.from(editor.querySelectorAll('.cm-md-emphasis'));
    expect(emphasized.map((element) => element.textContent)).toEqual(['ola', 'mundo']);
    expect(screen.getByRole('textbox', {name: 'Markdown note editor'})).toHaveTextContent('*ola*plain *mundo* text');
  });

  it('diagnoses live preview support for CommonMark, GFM, and Obsidian Markdown', async () => {
    const diagnosticMarkdown = [
      '# Diagnostics',
      '',
      '## Heading Two',
      '**bold** and *italic* and ~~strike~~ and `inline code`',
      '[Logbook](https://example.com) and ![diagram](diagram.png)',
      '- bullet item',
      '1. ordered item',
      '- [x] reviewed task',
      '> quote line',
      '> [!NOTE] Remember this callout',
      '---',
      '| Term | Meaning |',
      '| --- | --- |',
      '| ATP | Energy |',
      '```js',
      'const answer = 42',
      '```',
      '[[Cell Biology]] ![[diagram.png]] #biology/cells',
    ].join('\n');
    mocks.listNotes.mockResolvedValue([
      {
        id: 41,
        title: 'Diagnostics',
        preview: 'Markdown diagnostics.',
        updatedAt: '2026-07-06T12:00:00Z',
        source: 'manual',
      },
    ]);
    mocks.getNote.mockResolvedValue({
      ID: 41,
      Title: 'Diagnostics',
      BodyMarkdown: diagnosticMarkdown,
      Source: 'manual',
      SourcePath: '41-diagnostics.md',
      CreatedAt: '2026-07-06T12:00:00Z',
      UpdatedAt: '2026-07-06T12:00:00Z',
    });
    mocks.listTagsForNote.mockResolvedValue([]);
    mocks.createTag.mockImplementation((name: string) =>
      Promise.resolve({ID: Math.random(), Name: name, CreatedAt: '2026-07-06T12:00:00Z'}),
    );
    const user = userEvent.setup();

    await renderWithNotesOpen();
    await user.click(await screen.findByRole('button', {name: /Diagnostics/i}));

    await waitFor(() => {
      const editor = screen.getByTestId('live-markdown-editor');
      expect(editor.querySelector('.cm-md-heading-2')).toBeInTheDocument();
      expect(editor.querySelector('.cm-md-strong')).toBeInTheDocument();
      expect(editor.querySelector('.cm-md-emphasis')).toBeInTheDocument();
      expect(editor.querySelector('.cm-md-strikethrough')).toBeInTheDocument();
      expect(editor.querySelector('.cm-md-inline-code')).toBeInTheDocument();
      expect(editor.querySelector('.cm-md-link-text')).toBeInTheDocument();
      expect(editor.querySelector('.cm-md-image')).toBeInTheDocument();
      expect(editor.querySelector('.cm-md-list')).toBeInTheDocument();
      expect(editor.querySelector('.cm-md-task')).toBeInTheDocument();
      expect(editor.querySelector('.cm-md-blockquote')).toBeInTheDocument();
      expect(editor.querySelector('.cm-md-callout')).toBeInTheDocument();
      expect(editor.querySelector('.cm-md-hr')).toBeInTheDocument();
      expect(editor.querySelector('.cm-md-table')).toBeInTheDocument();
      expect(editor.querySelector('.cm-md-code-block')).toBeInTheDocument();
      expect(editor.querySelector('.cm-md-wikilink')).toBeInTheDocument();
      expect(editor.querySelector('.cm-md-embed')).toBeInTheDocument();
    });

    expect(screen.queryByText('biology/cells')).not.toBeInTheDocument();
  });

  it('does not turn body hashtags into tags on autosave', async () => {
    mocks.listNotes.mockResolvedValue([
      {
        id: 41,
        title: 'Cell Notes',
        preview: 'ATP powers the cell.',
        updatedAt: '2026-07-06T12:00:00Z',
        source: 'manual',
      },
    ]);
    mocks.getNote.mockResolvedValue({
      ID: 41,
      Title: 'Cell Notes',
      BodyMarkdown: 'ATP powers #biology cells.',
      Source: 'manual',
      SourcePath: '41-cells.md',
      CreatedAt: '2026-07-06T12:00:00Z',
      UpdatedAt: '2026-07-06T12:00:00Z',
    });
    mocks.updateNote.mockResolvedValue({
      ID: 41,
      Title: 'Cell Notes',
      BodyMarkdown: 'ATP powers #biology cells.',
      Source: 'manual',
      SourcePath: '41-cells.md',
      CreatedAt: '2026-07-06T12:00:00Z',
      UpdatedAt: '2026-07-06T12:00:01Z',
    });
    mocks.listTagsForNote.mockResolvedValue([]);
    const user = userEvent.setup();

    await renderWithNotesOpen();
    await user.click(await screen.findByRole('button', {name: /Cell Notes/i}));

    expect(screen.queryByText('biology')).not.toBeInTheDocument();

    await replaceMarkdownEditorText(user, 'ATP powers #biology cells. #chemistry');

    await waitFor(() => {
      expect(mocks.updateNote).toHaveBeenCalledWith(41, 'Cell Notes', 'ATP powers #biology cells. #chemistry', '');
    });
    expect(mocks.syncBodyTags).not.toHaveBeenCalled();
    expect(screen.queryByText('biology')).not.toBeInTheDocument();
    expect(screen.queryByText('chemistry')).not.toBeInTheDocument();
  });

  it('imports a Markdown file during the first run and lists it when the app opens', async () => {
    mocks.getPreferences.mockResolvedValue({setupCompleted: false, theme: '', language: ''});
    mocks.openDefaultWorkspace.mockRejectedValueOnce(new Error('workspace is not open'));
    mocks.createDefaultWorkspace.mockResolvedValue({
      Name: 'My study notes',
      Path: paths.workspaceDB,
      FilesPath: paths.markdownDir,
    });
    mocks.importFile.mockResolvedValue({
      ID: 41,
      Title: 'Mitochondria',
      BodyMarkdown: '# Mitochondria\n\nATP powers the cell.',
      Source: 'markdown',
      SourcePath: '41-mitochondria.md',
      CreatedAt: '2026-07-06T12:00:00Z',
      UpdatedAt: '2026-07-06T12:00:00Z',
    });
    mocks.pickTXTImportFile.mockResolvedValue(paths.markdownImport);
    mocks.listNotes.mockResolvedValue([
      {
        id: 41,
        title: 'Mitochondria',
        preview: 'ATP powers the cell.',
        updatedAt: '2026-07-06T12:00:00Z',
        source: 'markdown',
      },
    ]);
    const user = userEvent.setup();

    render(<App />);
    await user.click(await screen.findByRole('button', {name: 'Next'}));
    await user.click(screen.getByRole('button', {name: 'Import notes'}));
    await user.click(screen.getByRole('radio', {name: /TXT or Markdown/}));
    await user.click(screen.getByRole('button', {name: 'Choose file'}));
    expect(await screen.findByRole('heading', {name: 'Import file'})).toBeInTheDocument();
    expect(screen.getByText('mitochondria.md')).toBeInTheDocument();
    await user.click(screen.getByRole('button', {name: 'Continue'}));

    expect(await screen.findByRole('heading', {name: 'Set up local AI'})).toBeInTheDocument();
    expect(mocks.createDefaultWorkspace).toHaveBeenCalledWith('My study notes');
    expect(mocks.importFile).toHaveBeenCalledWith(paths.markdownImport);

    await user.click(await screen.findByRole('button', {name: 'Skip for now'}));
    await user.click(screen.getByRole('button', {name: 'Continue'}));
    await user.click(screen.getByRole('button', {name: 'Open workspace'}));

    // The workspace already exists from the import, so it is not created twice.
    expect(mocks.createDefaultWorkspace).toHaveBeenCalledTimes(1);
    expect(await screen.findByRole('button', {name: 'Keep writing Mitochondria'})).toBeInTheDocument();
  });

  it('starts an Obsidian vault import in the first run and shows its progress once the app opens', async () => {
    mocks.getPreferences.mockResolvedValue({setupCompleted: false, theme: '', language: ''});
    mocks.openDefaultWorkspace.mockRejectedValueOnce(new Error('workspace is not open'));
    mocks.createDefaultWorkspace.mockResolvedValue({
      Name: 'My study notes',
      Path: paths.workspaceDB,
      FilesPath: paths.markdownDir,
    });
    mocks.listNotes.mockResolvedValue([]);
    mocks.startObsidianImport.mockResolvedValue(undefined);
    mocks.pickObsidianImportFolder.mockResolvedValue(paths.obsidianVault);
    const user = userEvent.setup();

    render(<App />);
    await user.click(await screen.findByRole('button', {name: 'Next'}));
    await user.click(screen.getByRole('button', {name: 'Import notes'}));
    await user.click(screen.getByRole('button', {name: 'Choose folder'}));
    await user.click(await screen.findByRole('button', {name: 'Continue'}));

    await waitFor(() => expect(mocks.startObsidianImport).toHaveBeenCalledWith(paths.obsidianVault));

    emitWailsEvent('import:progress', {
      current: 1,
      currentFile: paths.obsidianNote,
      total: 2,
    });

    await user.click(await screen.findByRole('button', {name: 'Skip for now'}));
    await user.click(screen.getByRole('button', {name: 'Continue'}));
    await user.click(screen.getByRole('button', {name: 'Open workspace'}));

    expect(await screen.findByText('Importing 1 / 2')).toBeInTheDocument();
    expect(screen.getByText(/mitochondria\.md/i)).toBeInTheDocument();
  });

  it('moves a note to the trash without asking, closes its tab, and Undo restores it', async () => {
    mocks.listNotes.mockResolvedValue([
      {
        id: 41,
        title: 'Mitochondria',
        preview: 'ATP powers the cell.',
        updatedAt: '2026-07-06T12:00:00Z',
        source: 'manual',
      },
    ]);
    mocks.getNote.mockResolvedValue({
      ID: 41,
      Title: 'Mitochondria',
      BodyMarkdown: 'ATP powers the cell.',
      Source: 'manual',
      SourcePath: '41-mitochondria.md',
      CreatedAt: '2026-07-06T12:00:00Z',
      UpdatedAt: '2026-07-06T12:00:00Z',
    });
    mocks.trashNotes.mockResolvedValue({items: [{id: 7, kind: 'note', name: 'Mitochondria', noteIds: [41]}]});
    const user = userEvent.setup();

    await renderWithNotesOpen();
    await user.click(await screen.findByRole('button', {name: /Mitochondria/i}));
    expect(screen.getByRole('tab', {name: 'Mitochondria'})).toBeInTheDocument();

    await user.click(screen.getByRole('button', {name: 'More actions'}));
    await user.click(screen.getByRole('menuitem', {name: 'Delete note'}));

    // Drive: nothing asks first, because the toast can undo it.
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
    await waitFor(() => expect(mocks.trashNotes).toHaveBeenCalledWith([41]));
    await waitFor(() => {
      expect(screen.queryByRole('tab', {name: 'Mitochondria'})).not.toBeInTheDocument();
    });
    expect(await screen.findByRole('heading', {name: 'Today'})).toBeInTheDocument();

    const toast = screen.getByRole('region', {name: 'Notifications'});
    expect(await within(toast).findByText('Note moved to trash')).toBeInTheDocument();
    mocks.restoreFromTrash.mockResolvedValue([
      {itemId: 7, kind: 'note', name: 'Mitochondria', notebook: '', section: '', noteIds: [41], renamed: false},
    ]);
    await user.click(within(toast).getByRole('button', {name: 'Undo'}));

    await waitFor(() => expect(mocks.restoreFromTrash).toHaveBeenCalledWith([7]));
    expect(await within(toast).findByText('Restored Mitochondria to Loose notes')).toBeInTheDocument();
    expect(within(toast).queryByRole('button', {name: 'Undo'})).not.toBeInTheDocument();
  });

  it('filters notes by search text and source type from a filter menu', async () => {
    mocks.listNotes.mockResolvedValue([
      {
        id: 41,
        title: 'Mitochondria',
        preview: 'ATP powers the cell.',
        updatedAt: '2026-07-06T12:00:00Z',
        source: 'manual',
      },
      {
        id: 42,
        title: 'Plasma Membrane',
        preview: 'A phospholipid bilayer.',
        updatedAt: '2026-07-06T12:01:00Z',
        source: 'markdown',
      },
    ]);
    const user = userEvent.setup();

    await renderWithNotesOpen();
    expect(await screen.findByRole('button', {name: /Mitochondria/i})).toBeInTheDocument();
    expect(screen.getByRole('button', {name: /Plasma Membrane/i})).toBeInTheDocument();

    await user.type(screen.getByPlaceholderText('Filter notes...'), 'mit');
    expect(screen.getByRole('button', {name: /Mitochondria/i})).toBeInTheDocument();
    expect(screen.queryByRole('button', {name: /Plasma Membrane/i})).not.toBeInTheDocument();

    await user.clear(screen.getByPlaceholderText('Filter notes...'));
    await user.click(screen.getByRole('button', {name: 'Filter by source'}));
    await user.click(screen.getByRole('menuitemradio', {name: 'Markdown'}));

    expect(screen.queryByRole('button', {name: /Mitochondria/i})).not.toBeInTheDocument();
    expect(screen.getByRole('button', {name: /Plasma Membrane/i})).toBeInTheDocument();
  });

  it('handles null note list response without crashing', async () => {
    mocks.listNotes.mockResolvedValue(null);
    mocks.listTagsForNote.mockResolvedValue(null);

    await renderWithNotesOpen();

    await waitFor(() => {
      expect(screen.getByText('No notes yet')).toBeInTheDocument();
    });
  });

  it('opens and closes the AI study panel from Study with AI', async () => {
    mocks.listNotes.mockResolvedValue([
      {
        id: 41,
        title: 'Mitochondria',
        preview: 'ATP powers the cell.',
        updatedAt: '2026-07-06T12:00:00Z',
        source: 'manual',
      },
    ]);
    mocks.getNote.mockResolvedValue({
      ID: 41,
      Title: 'Mitochondria',
      BodyMarkdown: 'ATP powers the cell.',
      Source: 'manual',
      SourcePath: '41-mitochondria.md',
      CreatedAt: '2026-07-06T12:00:00Z',
      UpdatedAt: '2026-07-06T12:00:00Z',
    });
    const user = userEvent.setup();

    await renderWithNotesOpen();
    await user.click(await screen.findByRole('button', {name: /Mitochondria/i}));
    expect(screen.queryByRole('complementary', {name: 'Study with AI'})).not.toBeInTheDocument();

    await user.click(screen.getByRole('button', {name: 'Study with AI'}));
    expect(screen.getByRole('complementary', {name: 'Study with AI'})).toBeInTheDocument();
    expect(screen.getByText(/local ai is not ready/i)).toBeInTheDocument();
    // The panel lies over the note: the sheet is still there, not pushed aside.
    expect(screen.getByRole('article', {name: 'Note content'})).toBeInTheDocument();

    await user.click(screen.getByRole('button', {name: 'Close AI panel'}));
    expect(screen.queryByRole('complementary', {name: 'Study with AI'})).not.toBeInTheDocument();
    expect(screen.getByRole('button', {name: 'Study with AI'})).toHaveFocus();
  });

  it('runs a quiz on its own screen and comes back to the Quiz tab', async () => {
    mocks.listNotes.mockResolvedValue([
      {id: 41, title: 'Mitochondria', preview: 'ATP.', updatedAt: '2026-07-06T12:00:00Z', source: 'manual'},
    ]);
    mocks.getNote.mockResolvedValue({
      ID: 41,
      Title: 'Mitochondria',
      BodyMarkdown: 'ATP powers the cell.',
      Source: 'manual',
    });
    mocks.listQuizzes.mockResolvedValue([
      {id: 5, noteId: 41, title: 'Cells', kind: 'general', itemCount: 1, multipleChoiceCount: 1, typedCount: 0},
    ]);
    mocks.startQuizAttempt.mockResolvedValue({
      attempt: {id: 12, quizId: 5, noteId: 41},
      questions: [{id: 31, type: 'multiple_choice', prompt: 'What powers the cell?', alternatives: ['ATP', 'DNA']}],
    });
    const user = userEvent.setup();

    await renderWithNotesOpen();
    await user.click(await screen.findByRole('button', {name: /Mitochondria/i}));
    await user.click(screen.getByRole('tab', {name: 'Quiz'}));
    await user.click(await screen.findByRole('button', {name: 'Start quiz: Cells'}));

    expect(await screen.findByText('What powers the cell?')).toBeInTheDocument();
    expect(mocks.startQuizAttempt).toHaveBeenCalledWith(5);
    expect(screen.queryByRole('tab', {name: 'Quiz'})).not.toBeInTheDocument();

    await user.click(screen.getByRole('button', {name: 'Exit'}));
    expect(await screen.findByRole('tab', {name: 'Quiz', selected: true})).toBeInTheDocument();
    expect(await screen.findByRole('button', {name: 'Start quiz: Cells'})).toBeInTheDocument();
  });

  it('opens the AI panel to write a quiz from Create quiz', async () => {
    mocks.listNotes.mockResolvedValue([
      {id: 41, title: 'Mitochondria', preview: 'ATP.', updatedAt: '2026-07-06T12:00:00Z', source: 'manual'},
    ]);
    mocks.getNote.mockResolvedValue({
      ID: 41,
      Title: 'Mitochondria',
      BodyMarkdown: 'ATP powers the cell.',
      Source: 'manual',
    });
    mocks.ollamaReady.mockResolvedValue(true);
    const user = userEvent.setup();

    await renderWithNotesOpen();
    await user.click(await screen.findByRole('button', {name: /Mitochondria/i}));
    await user.click(screen.getByRole('tab', {name: 'Quiz'}));
    await user.click(await screen.findByRole('button', {name: 'Create quiz'}));
    await user.click(
      within(screen.getByRole('dialog', {name: 'Create quiz'})).getByRole('button', {name: 'Create quiz'}),
    );

    const panel = await screen.findByRole('complementary', {name: 'Study with AI'});
    expect(await within(panel).findByText('Writing a quiz…')).toBeInTheDocument();
    expect(mocks.startQuizGeneration).toHaveBeenCalledWith(expect.objectContaining({noteId: 41, kind: 'general'}));
  });

  it('opens the note chat from the Chat tab of the AI panel', async () => {
    mocks.listNotes.mockResolvedValue([
      {
        id: 41,
        title: 'Mitochondria',
        preview: 'ATP powers the cell.',
        updatedAt: '2026-07-06T12:00:00Z',
        source: 'manual',
      },
    ]);
    mocks.getNote.mockResolvedValue({
      ID: 41,
      Title: 'Mitochondria',
      BodyMarkdown: 'ATP powers the cell.',
      Source: 'manual',
      SourcePath: '41-mitochondria.md',
      CreatedAt: '2026-07-06T12:00:00Z',
      UpdatedAt: '2026-07-06T12:00:00Z',
    });
    const user = userEvent.setup();

    await renderWithNotesOpen();
    await user.click(await screen.findByRole('button', {name: /Mitochondria/i}));
    await user.click(screen.getByRole('button', {name: 'Study with AI'}));
    const panel = screen.getByRole('complementary', {name: 'Study with AI'});
    await user.click(within(panel).getByRole('tab', {name: 'Chat'}));

    expect(within(panel).getByRole('tab', {name: 'Chat', selected: true})).toBeInTheDocument();
    expect(within(panel).getByLabelText('Chat messages')).toBeInTheDocument();
    expect(mocks.listChatMessages).toHaveBeenCalledWith(41);
  });

  it('wraps the note editor chrome so Study with AI does not overflow', async () => {
    mocks.listNotes.mockResolvedValue([
      {
        id: 41,
        title: 'Mitochondria',
        preview: 'ATP powers the cell.',
        updatedAt: '2026-07-06T12:00:00Z',
        source: 'manual',
      },
    ]);
    mocks.getNote.mockResolvedValue({
      ID: 41,
      Title: 'Mitochondria',
      BodyMarkdown: 'ATP powers the cell.',
      Source: 'manual',
      SourcePath: '41-mitochondria.md',
      CreatedAt: '2026-07-06T12:00:00Z',
      UpdatedAt: '2026-07-06T12:00:00Z',
    });

    await renderWithNotesOpen();
    await userEvent.setup().click(await screen.findByRole('button', {name: /Mitochondria/i}));
    const editor = screen.getByLabelText('Note editor');
    const header = editor.querySelector('header');
    expect(header).toHaveClass('lb-nh');
    const rule = /\.lb-nh \{[^}]*\}/.exec(noteCss)?.[0] ?? '';
    expect(rule).toMatch(/flex-wrap: wrap/);
  });

  it('switches the chat model in the chat, not in the title bar', async () => {
    mocks.listChatModelChoices.mockResolvedValue([
      {id: 'gemma3:4b', compatible: true, recommended: true},
      {id: 'qwen3:4b', compatible: true, recommended: false},
    ]);
    const user = userEvent.setup();
    render(<App />);

    await screen.findByRole('heading', {name: 'Today'});
    expect(screen.queryByRole('button', {name: /^Chat model/})).not.toBeInTheDocument();
    expect(screen.queryByLabelText(/^Local AI (running|on standby)$/)).not.toBeInTheDocument();

    await user.click(screen.getByRole('button', {name: 'Chat'}));
    const chip = await screen.findByRole('button', {name: /^Chat model/});
    expect(chip).toHaveTextContent('gemma3:4b');

    await user.click(chip);
    await user.click(screen.getByRole('option', {name: /qwen3:4b/i}));
    await waitFor(() => {
      expect(mocks.setSelectedChatModel).toHaveBeenCalledWith('qwen3:4b');
    });
    expect(screen.getByRole('button', {name: /^Chat model/})).toHaveTextContent('qwen3:4b');
  });

  it('translates the whole interface from Settings, at once, and remembers the choice', async () => {
    const user = userEvent.setup();
    render(<App />);

    await user.click(await screen.findByRole('button', {name: 'Settings'}));
    await user.selectOptions(await screen.findByRole('combobox', {name: 'Language'}), 'pt-BR');

    expect(await screen.findByRole('heading', {name: 'Configurações'})).toBeInTheDocument();
    expect(screen.getByRole('button', {name: 'Hoje'})).toBeInTheDocument();
    expect(screen.getByRole('button', {name: 'Estudar'})).toBeInTheDocument();
    expect(screen.queryByRole('button', {name: 'Study'})).not.toBeInTheDocument();
    expect(document.documentElement.lang).toBe('pt-BR');
    expect(mocks.setInterfaceLanguage).toHaveBeenCalledWith('pt-BR');

    await user.selectOptions(screen.getByRole('combobox', {name: 'Idioma'}), 'en');
    expect(await screen.findByRole('heading', {name: 'Settings'})).toBeInTheDocument();
    expect(mocks.setInterfaceLanguage).toHaveBeenLastCalledWith('en');
  });

  it('opens in Portuguese on a computer set to Portuguese when the language is left on Auto', async () => {
    mocks.getPreferences.mockResolvedValue({setupCompleted: true, theme: 'dark', language: ''});
    mocks.systemInterfaceLanguage.mockResolvedValue('pt-BR');
    render(<App />);

    expect(await screen.findByRole('button', {name: 'Hoje'})).toBeInTheDocument();
    await userEvent.setup().click(screen.getByRole('button', {name: 'Configurações'}));
    expect(await screen.findByRole('combobox', {name: 'Idioma'})).toHaveValue('auto');
  });

  it('keeps English on a Portuguese computer when English was picked', async () => {
    mocks.getPreferences.mockResolvedValue({setupCompleted: true, theme: 'dark', language: 'en'});
    mocks.systemInterfaceLanguage.mockResolvedValue('pt-BR');
    render(<App />);

    expect(await screen.findByRole('button', {name: 'Today'})).toBeInTheDocument();
  });

  it('opens Settings from the sidebar as the wireframe settings page', async () => {
    const user = userEvent.setup();
    render(<App />);

    await user.click(await screen.findByRole('button', {name: 'Settings'}));

    expect(await screen.findByRole('heading', {name: 'Settings'})).toBeInTheDocument();
    expect(screen.getByRole('navigation', {name: 'Settings sections'})).toBeInTheDocument();
    expect(screen.getByRole('heading', {name: 'Personalization'})).toBeInTheDocument();
    await user.click(screen.getByRole('button', {name: 'AI and Chat'}));
    expect(await screen.findByText('Active Model')).toBeInTheDocument();
    expect(screen.getByRole('button', {name: 'Download gemma3:4b for chat'})).toBeEnabled();
    await user.click(screen.getByRole('button', {name: 'More models (1)'}));
    expect(screen.getByRole('button', {name: 'Install nomic-embed-text'})).toBeEnabled();
    expect(screen.queryByRole('combobox', {name: /chat model/i})).not.toBeInTheDocument();
    expect(screen.queryByRole('radiogroup', {name: /^Chat model/})).not.toBeInTheDocument();
    // The chips are in the chats; Settings has its own model list.
    expect(screen.queryByRole('button', {name: /^Chat model/})).not.toBeInTheDocument();
  });

  it('opens the general chat page from the Chat nav control', async () => {
    const user = userEvent.setup();
    render(<App />);

    await user.click(await screen.findByRole('button', {name: 'Chat'}));

    expect(await screen.findByLabelText('General chat')).toBeInTheDocument();
    expect(
      screen.getByText(
        'Ask anything about your study material. Citations show which notes and references informed each answer.',
      ),
    ).toBeInTheDocument();
    expect(screen.getByPlaceholderText('Search across your library…')).toBeInTheDocument();
    expect(mocks.listGeneralChatMessages).toHaveBeenCalled();
  });

  it('keeps the note side chat after visiting general chat', async () => {
    mocks.listNotes.mockResolvedValue([
      {
        id: 41,
        title: 'Mitochondria',
        preview: 'ATP powers the cell.',
        updatedAt: '2026-07-06T12:00:00Z',
        source: 'manual',
      },
    ]);
    mocks.getNote.mockResolvedValue({
      ID: 41,
      Title: 'Mitochondria',
      BodyMarkdown: 'ATP powers the cell.',
      Source: 'manual',
      SourcePath: '41-mitochondria.md',
      CreatedAt: '2026-07-06T12:00:00Z',
      UpdatedAt: '2026-07-06T12:00:00Z',
    });
    const user = userEvent.setup();
    await renderWithNotesOpen();

    await user.click(await screen.findByRole('button', {name: /Mitochondria/i}));
    await user.click(screen.getByRole('button', {name: 'Chat'}));
    expect(await screen.findByLabelText('General chat')).toBeInTheDocument();

    // Notes leaves the chat for the open note, with the drawer over it.
    await user.click(screen.getByRole('button', {name: 'Notes'}));
    await user.click(await screen.findByRole('button', {name: 'Mitochondria'}));
    await user.click(await screen.findByRole('button', {name: 'Study with AI'}));
    const panel = screen.getByRole('complementary', {name: 'Study with AI'});
    await user.click(within(panel).getByRole('tab', {name: 'Chat'}));

    expect(within(panel).getByRole('tab', {name: 'Chat', selected: true})).toBeInTheDocument();
    expect(within(panel).getByLabelText('Chat message')).toBeInTheDocument();
  });

  it('automatically collapses the note list when selecting or opening a note', async () => {
    mocks.listNotes.mockResolvedValue([
      {
        id: 41,
        title: 'Mitochondria',
        preview: 'ATP powers the cell.',
        updatedAt: '2026-07-06T12:00:00Z',
        source: 'manual',
      },
    ]);
    mocks.getNote.mockResolvedValue({
      ID: 41,
      Title: 'Mitochondria',
      BodyMarkdown: 'ATP powers the cell.',
      Source: 'manual',
      SourcePath: '41-mitochondria.md',
      CreatedAt: '2026-07-06T12:00:00Z',
      UpdatedAt: '2026-07-06T12:00:00Z',
    });
    const user = userEvent.setup();

    await renderWithNotesOpen();
    expect(screen.getByRole('complementary', {name: 'Note list'})).toBeInTheDocument();
    expect(screen.getByRole('button', {name: 'Notes'})).toHaveAttribute('aria-expanded', 'true');

    await user.click(await screen.findByRole('button', {name: /Mitochondria/i}));

    expect(mocks.getNote).toHaveBeenCalledWith(41);
    await waitFor(() => {
      expect(screen.queryByRole('complementary', {name: 'Note list'})).not.toBeInTheDocument();
      expect(screen.getByRole('button', {name: 'Notes'})).toHaveAttribute('aria-expanded', 'false');
      expect(screen.getByLabelText('Note title')).toHaveFocus();
    });
  });

  it('moves focus to the Notes control when the list is closed from inside', async () => {
    mocks.listNotes.mockResolvedValue([
      {
        id: 41,
        title: 'Mitochondria',
        preview: 'ATP powers the cell.',
        updatedAt: '2026-07-06T12:00:00Z',
        source: 'manual',
      },
    ]);
    const user = userEvent.setup();
    await renderWithNotesOpen();
    await user.click(await screen.findByRole('button', {name: 'Close notes panel'}));
    await waitFor(() => {
      expect(screen.getByRole('button', {name: 'Notes'})).toHaveFocus();
    });
  });

  it('focuses the open study tab when a note is created away from the editor', async () => {
    mocks.listNotes.mockResolvedValue([
      {
        id: 41,
        title: 'Mitochondria',
        preview: 'ATP powers the cell.',
        updatedAt: '2026-07-06T12:00:00Z',
        source: 'manual',
      },
    ]);
    mocks.getNote.mockResolvedValue({
      ID: 41,
      Title: 'Mitochondria',
      BodyMarkdown: 'ATP powers the cell.',
      Source: 'manual',
      SourcePath: '41-mitochondria.md',
      CreatedAt: '2026-07-06T12:00:00Z',
      UpdatedAt: '2026-07-06T12:00:00Z',
    });
    mocks.createNote.mockResolvedValue({
      ID: 42,
      Title: 'Untitled',
      BodyMarkdown: '',
      Source: 'manual',
      SourcePath: '42-untitled.md',
      CreatedAt: '2026-07-06T12:00:00Z',
      UpdatedAt: '2026-07-06T12:00:00Z',
    });
    const user = userEvent.setup();
    await renderWithNotesOpen();
    await user.click(await screen.findByRole('button', {name: /Mitochondria/i}));
    await user.click(await screen.findByRole('tab', {name: 'Flashcards'}));
    await user.click(screen.getByRole('button', {name: 'Notes'}));
    await user.click(await screen.findByRole('button', {name: 'New note'}));
    await waitFor(() => {
      expect(screen.getByRole('tab', {name: 'Flashcards', selected: true})).toHaveFocus();
    });
    expect(screen.queryByRole('textbox', {name: 'Note title'})).not.toBeInTheDocument();
  });

  it('keeps note deletion in the three-dot menu, with an icon', async () => {
    mocks.listNotes.mockResolvedValue([
      {
        id: 41,
        title: 'Mitochondria',
        preview: 'ATP powers the cell.',
        updatedAt: '2026-07-06T12:00:00Z',
        source: 'manual',
      },
    ]);
    mocks.getNote.mockResolvedValue({
      ID: 41,
      Title: 'Mitochondria',
      BodyMarkdown: 'ATP powers the cell.',
      Source: 'manual',
      SourcePath: '41-mitochondria.md',
      CreatedAt: '2026-07-06T12:00:00Z',
      UpdatedAt: '2026-07-06T12:00:00Z',
    });
    const user = userEvent.setup();
    await renderWithNotesOpen();
    await user.click(await screen.findByRole('button', {name: /Mitochondria/i}));

    expect(screen.queryByRole('button', {name: 'Delete note'})).not.toBeInTheDocument();
    await user.click(screen.getByRole('button', {name: 'More actions'}));
    const deleteItem = screen.getByRole('menuitem', {name: 'Delete note'});
    expect(deleteItem.querySelector('svg')).toBeInTheDocument();
  });

  describe('Today and notebooks', () => {
    const biology = {
      name: 'Biology',
      color: 'petrol',
      favorite: false,
      loose: false,
      noteCount: 1,
      noteIds: [],
      sections: [{name: 'Cells', noteIds: [41]}],
    };
    const loose = {name: '', color: 'neutral', favorite: false, loose: true, noteCount: 1, noteIds: [42], sections: []};

    function withShelf() {
      mocks.listNotes.mockResolvedValue([
        {
          id: 41,
          title: 'Mitochondria',
          preview: 'ATP powers the cell.',
          updatedAt: '2026-07-06T12:00:00Z',
          source: 'manual',
          sourcePath: 'Biology/Cells/41-mitochondria.md',
        },
        {
          id: 42,
          title: 'Reading list',
          preview: 'Books.',
          updatedAt: '2026-07-05T12:00:00Z',
          source: 'manual',
          sourcePath: '42-reading-list.md',
        },
      ]);
      mocks.listNotebooks.mockResolvedValue([biology, loose]);
      mocks.countDueCardsByNote.mockResolvedValue({41: 2, 42: 1});
    }

    it('opens on Today, which has its own place in the rail', async () => {
      withShelf();
      const user = userEvent.setup();
      render(<App />);

      expect(await screen.findByRole('heading', {level: 1, name: 'Today'})).toBeInTheDocument();
      const rail = screen.getByRole('navigation', {name: 'Main'});
      expect(
        within(rail)
          .getAllByRole('button')
          .map((button) => button.getAttribute('aria-label')),
      ).toEqual(['Expand menu', 'Today', 'Notes', 'Chat', 'Study', 'Import', 'Trash', 'Settings']);
      expect(within(rail).getByRole('button', {name: 'Today'})).toHaveAttribute('aria-current', 'page');
      expect(await screen.findByRole('button', {name: 'Review 3 cards due Start'})).toBeInTheDocument();
      expect(await screen.findByRole('button', {name: /^Mitochondria Notebook: Biology/})).toBeInTheDocument();

      await user.click(within(rail).getByRole('button', {name: 'Settings'}));
      expect(within(rail).getByRole('button', {name: 'Today'})).not.toHaveAttribute('aria-current');
      await user.click(within(rail).getByRole('button', {name: 'Today'}));
      expect(await screen.findByRole('heading', {level: 1, name: 'Today'})).toBeInTheDocument();
    });

    it('counts every due card on Today and in the notebook, beyond what a review lists', async () => {
      withShelf();
      mocks.countDueCardsByNote.mockResolvedValue({41: 700, 42: 30});
      const user = userEvent.setup();
      render(<App />);

      expect(await screen.findByRole('button', {name: 'Review 730 cards due Start'})).toBeInTheDocument();
      await user.click(await screen.findByRole('button', {name: 'Biology'}));
      expect(await screen.findByText('1 note, 700 cards due')).toBeInTheDocument();
    });

    it('opens a notebook from Today and starts a note in the open section', async () => {
      withShelf();
      mocks.createNoteInNotebook.mockResolvedValue({
        ID: 50,
        Title: 'Untitled',
        BodyMarkdown: '',
        Source: 'manual',
        SourcePath: 'Biology/Cells/50-untitled.md',
      });
      const user = userEvent.setup();
      render(<App />);

      await user.click(await screen.findByRole('button', {name: 'Biology'}));
      expect(await screen.findByRole('heading', {level: 1, name: 'Biology'})).toBeInTheDocument();
      expect(await screen.findByText('1 note, 2 cards due')).toBeInTheDocument();
      expect(
        within(screen.getByRole('navigation', {name: 'Main'})).getByRole('button', {name: 'Notes'}),
      ).toHaveAttribute('aria-current', 'page');

      await user.click(screen.getByRole('tab', {name: 'Cells'}));
      await user.click(screen.getByRole('button', {name: 'New note'}));
      expect(mocks.createNoteInNotebook).toHaveBeenCalledWith('Biology', 'Cells', 'Untitled', '');
      expect(await screen.findByRole('tab', {name: 'Untitled'})).toHaveAttribute('aria-selected', 'true');
      expect(mocks.createNote).not.toHaveBeenCalled();
    });

    it('creates a notebook from the shelf and opens it', async () => {
      withShelf();
      mocks.createNotebook.mockResolvedValue({
        name: 'Chemistry',
        color: 'moss',
        favorite: false,
        loose: false,
        noteCount: 0,
        noteIds: [],
        sections: [],
      });
      const user = userEvent.setup();
      render(<App />);

      await user.click(await screen.findByRole('button', {name: 'All notebooks'}));
      expect(await screen.findByRole('heading', {level: 1, name: 'Notebooks'})).toBeInTheDocument();
      await user.click(screen.getByRole('button', {name: 'New notebook'}));
      const dialog = screen.getByRole('dialog', {name: 'New notebook'});
      await user.type(within(dialog).getByRole('textbox', {name: 'Name'}), 'Chemistry');
      await user.click(within(dialog).getByRole('radio', {name: 'Moss'}));
      mocks.listNotebooks.mockResolvedValue([
        biology,
        {name: 'Chemistry', color: 'moss', favorite: false, loose: false, noteCount: 0, noteIds: [], sections: []},
        loose,
      ]);
      await user.click(within(dialog).getByRole('button', {name: 'Create notebook'}));

      expect(mocks.createNotebook).toHaveBeenCalledWith('Chemistry', 'moss');
      expect(await screen.findByRole('heading', {level: 1, name: 'Chemistry'})).toBeInTheDocument();
      expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
    });

    it('moves a notebook to the trash without asking, and Undo restores it', async () => {
      withShelf();
      mocks.trashNotebook.mockResolvedValue({id: 1, kind: 'notebook', name: 'Biology', noteCount: 1, noteIds: [41]});
      mocks.restoreFromTrash.mockResolvedValue([
        {itemId: 1, kind: 'notebook', name: 'Biology', notebook: 'Biology 2', noteIds: [41], renamed: true},
      ]);
      const user = userEvent.setup();
      render(<App />);

      await user.click(await screen.findByRole('button', {name: 'Biology'}));
      await user.click(await screen.findByRole('button', {name: 'More actions'}));
      await user.click(screen.getByRole('menuitem', {name: 'Delete notebook'}));

      expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
      await waitFor(() => expect(mocks.trashNotebook).toHaveBeenCalledWith('Biology'));
      expect(await screen.findByRole('heading', {level: 1, name: 'Notebooks'})).toBeInTheDocument();
      const toast = screen.getByRole('region', {name: 'Notifications'});
      expect(await within(toast).findByText('Notebook moved to trash')).toBeInTheDocument();

      await user.click(within(toast).getByRole('button', {name: 'Undo'}));

      await waitFor(() => expect(mocks.restoreFromTrash).toHaveBeenCalledWith([1]));
      expect(await within(toast).findByText('Restored Biology, renamed to Biology 2')).toBeInTheDocument();
    });

    it('deletes the notes selected in a notebook as one action with one Undo', async () => {
      withShelf();
      mocks.trashNotes.mockResolvedValue({
        items: [
          {id: 11, kind: 'note', name: 'Mitochondria', noteIds: [41]},
          {id: 12, kind: 'note', name: 'Reading list', noteIds: [42]},
        ],
      });
      mocks.restoreFromTrash.mockResolvedValue([
        {itemId: 11, kind: 'note', name: 'Mitochondria', notebook: '', section: '', noteIds: [41]},
        {itemId: 12, kind: 'note', name: 'Reading list', notebook: '', section: '', noteIds: [42]},
      ]);
      mocks.listNotebooks.mockResolvedValue([{...loose, noteCount: 2, noteIds: [41, 42]}]);
      const user = userEvent.setup();
      render(<App />);

      await user.click(await screen.findByRole('button', {name: 'All notebooks'}));
      await user.click(await screen.findByRole('button', {name: /^Loose notes/}));
      await user.click(await screen.findByRole('checkbox', {name: 'Select Mitochondria'}));
      const bar = screen.getByRole('toolbar', {name: 'Selection'});
      await user.click(within(bar).getByRole('button', {name: 'Select all'}));
      expect(bar).toHaveTextContent('2 selected');
      await user.click(within(bar).getByRole('button', {name: 'Delete'}));

      expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
      await waitFor(() => expect(mocks.trashNotes).toHaveBeenCalledWith([41, 42]));
      expect(mocks.trashNotes).toHaveBeenCalledTimes(1);
      const toast = screen.getByRole('region', {name: 'Notifications'});
      expect(await within(toast).findByText('2 notes moved to trash')).toBeInTheDocument();
      expect(screen.queryByRole('toolbar', {name: 'Selection'})).not.toBeInTheDocument();

      await user.click(within(toast).getByRole('button', {name: 'Undo'}));
      await waitFor(() => expect(mocks.restoreFromTrash).toHaveBeenCalledWith([11, 12]));
      expect(await within(toast).findByText('Restored 2 items')).toBeInTheDocument();
    });

    it('opens the Trash from the rail, and a restore there reads the library again', async () => {
      withShelf();
      mocks.listTrash.mockResolvedValue([
        {
          id: 3,
          kind: 'note',
          name: 'Krebs cycle',
          notebook: 'Biology',
          section: 'Cells',
          noteCount: 1,
          noteIds: [50],
          trashedAt: '2026-12-01T10:00:00Z',
          purgeAt: '2026-12-31T10:00:00Z',
        },
      ]);
      mocks.restoreFromTrash.mockResolvedValue([
        {itemId: 3, kind: 'note', name: 'Krebs cycle', notebook: 'Biology', section: 'Cells', noteIds: [50]},
      ]);
      const user = userEvent.setup();
      render(<App />);

      await user.click(await screen.findByRole('button', {name: 'Trash'}));
      expect(await screen.findByRole('heading', {level: 1, name: 'Trash'})).toBeInTheDocument();
      expect(screen.getByRole('button', {name: 'Trash'})).toHaveAttribute('aria-current', 'page');
      const listed = mocks.listNotes.mock.calls.length;

      mocks.listTrash.mockResolvedValue([]);
      await user.click(await screen.findByRole('button', {name: 'Restore Krebs cycle'}));

      await waitFor(() => expect(mocks.restoreFromTrash).toHaveBeenCalledWith([3]));
      expect(await screen.findByText('Restored Krebs cycle to Biology › Cells')).toBeInTheDocument();
      expect(await screen.findByText('Trash is empty')).toBeInTheDocument();
      await waitFor(() => expect(mocks.listNotes.mock.calls.length).toBeGreaterThan(listed));
    });

    it('translates a notice already on screen when the language changes', async () => {
      withShelf();
      mocks.exportNotebook.mockResolvedValue({folder: '/home/ana/Exports/Biology', notes: 2});
      const user = userEvent.setup();
      render(<App />);

      await user.click(await screen.findByRole('button', {name: 'Biology'}));
      await user.click(await screen.findByRole('button', {name: 'More actions'}));
      await user.click(screen.getByRole('menuitem', {name: 'Export notebook'}));
      expect(
        await screen.findByText('Exported 2 notes from Biology to /home/ana/Exports/Biology.'),
      ).toBeInTheDocument();

      await user.click(screen.getByRole('button', {name: 'Settings'}));
      await user.selectOptions(await screen.findByRole('combobox', {name: 'Language'}), 'pt-BR');

      expect(
        await screen.findByText('2 notas exportadas de Biology para /home/ana/Exports/Biology.'),
      ).toBeInTheDocument();
      expect(screen.queryByText(/^Exported 2 notes/)).not.toBeInTheDocument();
    });

    it('translates a toast and its Undo already on screen when the language changes', async () => {
      withShelf();
      mocks.trashNotebook.mockResolvedValue({id: 1, kind: 'notebook', name: 'Biology', noteCount: 1, noteIds: [41]});
      const user = userEvent.setup();
      render(<App />);

      await user.click(await screen.findByRole('button', {name: 'Biology'}));
      await user.click(await screen.findByRole('button', {name: 'More actions'}));
      await user.click(screen.getByRole('menuitem', {name: 'Delete notebook'}));
      const toast = screen.getByRole('region', {name: 'Notifications'});
      expect(await within(toast).findByText('Notebook moved to trash')).toBeInTheDocument();

      await user.click(screen.getByRole('button', {name: 'Settings'}));
      await user.selectOptions(await screen.findByRole('combobox', {name: 'Language'}), 'pt-BR');

      const translated = screen.getByRole('region', {name: 'Notificações'});
      expect(await within(translated).findByText('Caderno movido para a lixeira')).toBeInTheDocument();
      expect(within(translated).getByRole('button', {name: 'Desfazer'})).toBeInTheDocument();
    });

    it('marks a favourite from Today and reads the shelf again', async () => {
      withShelf();
      const user = userEvent.setup();
      render(<App />);

      const star = await screen.findByRole('button', {name: 'Favorite Biology'});
      expect(star).toHaveAttribute('aria-pressed', 'false');
      mocks.listNotebooks.mockResolvedValue([{...biology, favorite: true}, loose]);
      await user.click(star);

      expect(mocks.setNotebookFavorite).toHaveBeenCalledWith('Biology', true);
      await waitFor(() =>
        expect(screen.getByRole('button', {name: 'Favorite Biology'})).toHaveAttribute('aria-pressed', 'true'),
      );
    });

    it('opens the drawer over Today and closes it when a note is picked', async () => {
      withShelf();
      mocks.getNote.mockResolvedValue({
        ID: 41,
        Title: 'Mitochondria',
        BodyMarkdown: 'ATP',
        Source: 'manual',
        SourcePath: 'Biology/Cells/41-mitochondria.md',
      });
      const user = userEvent.setup();
      render(<App />);
      await screen.findByRole('heading', {level: 1, name: 'Today'});

      const notesButton = screen.getByRole('button', {name: 'Notes'});
      await user.click(notesButton);
      const drawer = screen.getByRole('complementary', {name: 'Note list'});
      expect(notesButton).toHaveAttribute('aria-expanded', 'true');
      // Today stays behind the drawer, out of reach.
      expect(screen.queryByRole('heading', {level: 1, name: 'Today'})).not.toBeInTheDocument();
      expect(document.querySelector('.lb-view')).toHaveAttribute('inert');

      await user.click(within(drawer).getByRole('button', {name: 'Mitochondria'}));
      await waitFor(() => expect(screen.queryByRole('complementary', {name: 'Note list'})).not.toBeInTheDocument());
      expect(await screen.findByRole('textbox', {name: 'Note title'})).toHaveValue('Mitochondria');
      expect(document.querySelector('.lb-view')).not.toHaveAttribute('inert');
    });

    async function openMitochondria(user: ReturnType<typeof userEvent.setup>) {
      mocks.getNote.mockResolvedValue({
        ID: 41,
        Title: 'Mitochondria',
        BodyMarkdown: 'ATP',
        Source: 'manual',
        SourcePath: 'Biology/Cells/41-mitochondria.md',
        ContentHash: 'h1',
      });
      render(<App />);
      await screen.findByRole('heading', {level: 1, name: 'Today'});
      await user.click(screen.getByRole('button', {name: 'Notes'}));
      await user.click(
        within(screen.getByRole('complementary', {name: 'Note list'})).getByRole('button', {name: 'Mitochondria'}),
      );
      await screen.findByRole('textbox', {name: 'Note title'});
    }

    it('shows the path to the open note and moves it to another notebook', async () => {
      withShelf();
      const batch = {
        moves: [{noteId: 41, fromNotebook: 'Biology', fromSection: 'Cells', toNotebook: '', toSection: ''}],
      };
      mocks.moveNotesToNotebook.mockResolvedValue(batch);
      mocks.undoMoveNotes.mockResolvedValue({moves: []});
      const user = userEvent.setup();
      await openMitochondria(user);

      const crumb = screen.getByRole('navigation', {name: 'Notebook'});
      expect(within(crumb).getByRole('button', {name: 'Biology'})).toBeInTheDocument();
      expect(within(crumb).getByRole('button', {name: 'Cells'})).toBeInTheDocument();

      await user.click(screen.getByRole('button', {name: 'More actions'}));
      await user.click(screen.getByRole('menuitem', {name: 'Move to…'}));
      const dialog = screen.getByRole('dialog', {name: 'Move note'});
      expect(within(dialog).getByRole('radio', {name: /^Cells/})).toBeChecked();
      await user.click(within(dialog).getByRole('radio', {name: 'Loose notes'}));
      mocks.getNote.mockResolvedValue({
        ID: 41,
        Title: 'Mitochondria',
        BodyMarkdown: 'ATP',
        Source: 'manual',
        SourcePath: '41-mitochondria.md',
        ContentHash: 'h1',
      });
      mocks.listNotebooks.mockResolvedValue([
        {...biology, noteCount: 0, sections: [{name: 'Cells', noteIds: []}]},
        {...loose, noteCount: 2, noteIds: [42, 41]},
      ]);
      await user.click(within(dialog).getByRole('button', {name: 'Move'}));

      await waitFor(() => expect(mocks.moveNotesToNotebook).toHaveBeenCalledWith([41], '', ''));
      await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument());
      expect(
        await within(screen.getByRole('navigation', {name: 'Notebook'})).findByRole('button', {name: 'Loose notes'}),
      ).toBeInTheDocument();
      // Moving the file is not an edit: the note is not saved again.
      expect(mocks.updateNote).not.toHaveBeenCalled();

      const toast = screen.getByRole('region', {name: 'Notifications'});
      expect(await within(toast).findByText('Moved to Loose notes')).toBeInTheDocument();
      await user.click(within(toast).getByRole('button', {name: 'Undo'}));
      await waitFor(() => expect(mocks.undoMoveNotes).toHaveBeenCalledWith(batch));
      expect(await within(toast).findByText('Move undone')).toBeInTheDocument();
    });

    it('opens the notebook from the path above the sheet', async () => {
      withShelf();
      const user = userEvent.setup();
      await openMitochondria(user);

      await user.click(
        within(screen.getByRole('navigation', {name: 'Notebook'})).getByRole('button', {name: 'Biology'}),
      );

      expect(await screen.findByRole('heading', {level: 1, name: 'Biology'})).toBeInTheDocument();
    });

    it('keeps a generated summary as a draft and opens Summaries once it is saved', async () => {
      withShelf();
      mocks.ollamaReady.mockResolvedValue(true);
      mocks.draftNoteSummary.mockResolvedValue({NoteID: 41, Markdown: 'Cells make ATP.', SourceHash: 'h1'});
      mocks.saveNoteSummary.mockResolvedValue({NoteID: 41, Markdown: 'Cells make ATP.', SourceHash: 'h1'});
      const user = userEvent.setup();
      await openMitochondria(user);

      await user.click(screen.getByRole('tab', {name: 'Summaries'}));
      expect(await screen.findByText(/No summaries yet/)).toBeInTheDocument();
      await user.click(screen.getByRole('button', {name: 'Generate'}));

      const panel = screen.getByRole('complementary', {name: 'Study with AI'});
      await user.click(await within(panel).findByRole('button', {name: 'Summarize note'}));
      const draft = await within(panel).findByRole('region', {name: 'Summary'});
      expect(screen.getByText(/No summaries yet/)).toBeInTheDocument();

      mocks.listNoteSummaries.mockResolvedValue([
        {
          ID: 1,
          NoteID: 41,
          Scope: 'note',
          Markdown: 'Cells make ATP.',
          SourceHash: 'h1',
          UpdatedAt: '2026-11-03T10:00:00Z',
          Stale: false,
        },
      ]);
      await user.click(within(draft).getByRole('button', {name: 'Save'}));

      await waitFor(() => expect(mocks.saveNoteSummary).toHaveBeenCalledWith(41, 'Cells make ATP.', 'h1'));
      expect(await screen.findByRole('article', {name: 'Whole note'})).toHaveTextContent('Cells make ATP.');
      expect(screen.getByRole('tab', {name: 'Summaries', selected: true})).toBeInTheDocument();
    });

    it('adds a kept flashcard to the deck that is open under the panel', async () => {
      withShelf();
      mocks.ollamaReady.mockResolvedValue(true);
      mocks.draftFlashcards.mockResolvedValue({ID: 3, Markdown: 'Q: What makes ATP?\nA: Mitochondria'});
      mocks.createFlashcard.mockResolvedValue({id: 7});
      const user = userEvent.setup();
      await openMitochondria(user);

      await user.click(screen.getByRole('tab', {name: 'Flashcards'}));
      await user.click(await screen.findByRole('button', {name: 'Generate'}));
      const panel = screen.getByRole('complementary', {name: 'Study with AI'});
      await user.click(await within(panel).findByRole('button', {name: 'Generate flashcards'}));
      const suggestion = await within(panel).findByRole('group', {name: 'Suggested card: What makes ATP?'});
      expect(mocks.createFlashcard).not.toHaveBeenCalled();
      expect(screen.queryByRole('button', {name: 'Edit card: What makes ATP?'})).not.toBeInTheDocument();

      mocks.listFlashcards.mockResolvedValue([
        {id: 7, noteId: 41, front: 'What makes ATP?', back: 'Mitochondria', sortOrder: 0},
      ] as never);
      await user.click(within(suggestion).getByRole('button', {name: 'Keep'}));

      await waitFor(() => expect(mocks.createFlashcard).toHaveBeenCalledWith(41, 'What makes ATP?', 'Mitochondria'));
      const card = await screen.findByRole('button', {name: 'Edit card: What makes ATP?'});
      expect(card).toHaveTextContent('Biology · Cells');
    });

    it('closes the AI panel when the note is left, and does not bring it back', async () => {
      withShelf();
      const user = userEvent.setup();
      await openMitochondria(user);

      await user.click(screen.getByRole('button', {name: 'Study with AI'}));
      expect(screen.getByRole('complementary', {name: 'Study with AI'})).toBeInTheDocument();

      await user.click(screen.getByRole('button', {name: 'Study'}));
      await waitFor(() => expect(screen.queryByRole('complementary', {name: 'Study with AI'})).not.toBeInTheDocument());

      await user.click(screen.getByRole('tab', {name: 'Mitochondria'}));
      await screen.findByRole('textbox', {name: 'Note title'});
      expect(screen.queryByRole('complementary', {name: 'Study with AI'})).not.toBeInTheDocument();
    });

    describe('Study and review', () => {
      const due = [
        {reviewItemId: 1, flashcardId: 1, noteId: 41, front: 'What makes ATP?', back: 'Mitochondria'},
        {reviewItemId: 2, flashcardId: 2, noteId: 41, front: 'Where is the Krebs cycle?', back: 'The matrix'},
        {reviewItemId: 3, flashcardId: 3, noteId: 42, front: 'Which book is first?', back: 'The cell'},
      ];

      async function openStudy(user: ReturnType<typeof userEvent.setup>) {
        withShelf();
        mocks.listDueCards.mockResolvedValue(due as never);
        mocks.countDueCardsByNote.mockResolvedValue({41: 2, 42: 1});
        render(<App />);
        await screen.findByRole('heading', {level: 1, name: 'Today'});
        await user.click(screen.getByRole('button', {name: 'Study'}));
        await screen.findByRole('heading', {level: 1, name: 'Study'});
      }

      it('opens Study from the rail before any review', async () => {
        const user = userEvent.setup();
        await openStudy(user);

        expect(screen.getByRole('button', {name: 'Study'})).toHaveAttribute('aria-current', 'page');
        expect(await screen.findByRole('button', {name: /What makes ATP\?/})).toBeInTheDocument();
        expect(screen.queryByRole('button', {name: /Show answer/})).not.toBeInTheDocument();
        expect(mocks.rateCard).not.toHaveBeenCalled();
      });

      it('starts the review from Study and comes back to it on Exit', async () => {
        const user = userEvent.setup();
        await openStudy(user);
        await screen.findByRole('button', {name: /What makes ATP\?/});

        await user.click(screen.getByRole('button', {name: 'Start review'}));
        expect(await screen.findByRole('region', {name: 'Front of the card'})).toHaveTextContent('What makes ATP?');
        expect(screen.getByRole('button', {name: 'Study'})).toHaveAttribute('aria-current', 'page');

        await user.click(screen.getByRole('button', {name: 'Exit'}));
        expect(await screen.findByRole('heading', {level: 1, name: 'Study'})).toBeInTheDocument();
        expect(screen.getByText('No session is paused.')).toBeInTheDocument();
      });

      it('offers to continue a review left midway, with what was already done', async () => {
        const user = userEvent.setup();
        await openStudy(user);
        await screen.findByRole('button', {name: /What makes ATP\?/});
        await user.click(screen.getByRole('button', {name: 'Start review'}));
        await user.click(await screen.findByRole('button', {name: /Show answer/}));
        await user.click(screen.getByRole('button', {name: /Next card/}));
        await screen.findByText('1 done, 2 left');
        mocks.listDueCards.mockResolvedValue(due.slice(1) as never);
        mocks.countDueCardsByNote.mockResolvedValue({41: 1, 42: 1});

        await user.click(screen.getByRole('button', {name: 'Exit'}));
        expect(await screen.findByText(/Last session: 1 of 3 done\./)).toBeInTheDocument();

        await user.click(screen.getByRole('button', {name: 'Continue'}));
        expect(await screen.findByText('1 done, 2 left')).toBeInTheDocument();
        expect(screen.getByRole('region', {name: 'Front of the card'})).toHaveTextContent('Where is the Krebs cycle?');
      });

      it('continues a paused review from its own queue, with the card rated Again still in it', async () => {
        const user = userEvent.setup();
        await openStudy(user);
        await screen.findByRole('button', {name: /What makes ATP\?/});
        await user.click(screen.getByRole('button', {name: 'Start review'}));
        await user.click(await screen.findByRole('button', {name: /Show answer/}));
        await user.click(screen.getByRole('button', {name: /Next card/}));
        await screen.findByText('1 done, 2 left');
        await user.click(screen.getByRole('button', {name: /Show answer/}));
        await user.click(screen.getByRole('button', {name: /Again/}));
        await screen.findByText('1 done, 2 left');
        // While paused, the Again card is not due and another card becomes due.
        const newlyDue = {reviewItemId: 4, flashcardId: 4, noteId: 42, front: 'A card due during the pause', back: 'B'};
        mocks.listDueCards.mockResolvedValue([due[2], newlyDue] as never);

        await user.click(screen.getByRole('button', {name: 'Exit'}));
        expect(await screen.findByText(/Last session: 1 of 3 done\./)).toBeInTheDocument();
        await user.click(screen.getByRole('button', {name: 'Continue'}));

        expect(await screen.findByText('1 done, 2 left')).toBeInTheDocument();
        expect(screen.getByRole('region', {name: 'Front of the card'})).toHaveTextContent('Which book is first?');
        await user.click(screen.getByRole('button', {name: /Show answer/}));
        await user.click(screen.getByRole('button', {name: /Next card/}));
        expect(await screen.findByText('2 done, 1 left')).toBeInTheDocument();
        expect(screen.getByRole('region', {name: 'Front of the card'})).toHaveTextContent('Where is the Krebs cycle?');
        expect(screen.queryByText('A card due during the pause')).not.toBeInTheDocument();
      });

      it('reviews one notebook when its tag is picked', async () => {
        const user = userEvent.setup();
        await openStudy(user);
        mocks.listDueCardsForNotes.mockResolvedValue(due.slice(0, 2) as never);

        await user.click(await screen.findByRole('button', {name: 'Review Biology, 2 cards due'}));

        expect(await screen.findByRole('heading', {level: 1, name: 'Review: Biology'})).toBeInTheDocument();
        expect(mocks.listDueCardsForNotes).toHaveBeenCalledWith([41], 500);
        expect(await screen.findByText('0 done, 2 left')).toBeInTheDocument();
      });

      it('reviews the note of a card picked in To review, starting with that card', async () => {
        const user = userEvent.setup();
        await openStudy(user);
        mocks.listDueCardsForNotes.mockResolvedValue(due.slice(0, 2) as never);

        await user.click(await screen.findByRole('button', {name: /Where is the Krebs cycle\?/}));

        expect(await screen.findByRole('heading', {level: 1, name: 'Review: Mitochondria'})).toBeInTheDocument();
        expect(mocks.listDueCardsForNotes).toHaveBeenCalledWith([41], 500);
        expect(await screen.findByRole('region', {name: 'Front of the card'})).toHaveTextContent(
          'Where is the Krebs cycle?',
        );
      });

      it('writes a new card in the note picked on Study', async () => {
        mocks.getNote.mockResolvedValue({
          ID: 41,
          Title: 'Mitochondria',
          BodyMarkdown: 'ATP',
          Source: 'manual',
          SourcePath: 'Biology/Cells/41-mitochondria.md',
          ContentHash: 'h1',
        });
        const user = userEvent.setup();
        await openStudy(user);

        await user.click(screen.getByRole('button', {name: 'New flashcards'}));
        const picker = screen.getByRole('dialog', {name: 'New flashcards'});
        expect(within(picker).getByRole('combobox', {name: 'Note'})).toHaveValue('41');
        await user.click(within(picker).getByRole('button', {name: 'Write a card'}));

        expect(await screen.findByRole('tab', {name: 'Flashcards', selected: true})).toBeInTheDocument();
        expect(await screen.findByRole('dialog', {name: 'New card'})).toBeInTheDocument();
        expect(mocks.getNote).toHaveBeenCalledWith(41);
      });

      it('scopes Review due on a note to that note', async () => {
        mocks.listFlashcards.mockResolvedValue([
          {id: 1, noteId: 41, front: 'What makes ATP?', back: 'Mitochondria'},
        ] as never);
        mocks.listDueCardsForNotes.mockResolvedValue(due.slice(0, 1) as never);
        const user = userEvent.setup();
        withShelf();
        await openMitochondria(user);

        await user.click(screen.getByRole('tab', {name: 'Flashcards'}));
        await user.click(await screen.findByRole('button', {name: /Review due/}));

        expect(await screen.findByRole('heading', {level: 1, name: 'Review: Mitochondria'})).toBeInTheDocument();
        expect(mocks.listDueCardsForNotes).toHaveBeenCalledWith([41], 500);
      });
    });
  });
});
