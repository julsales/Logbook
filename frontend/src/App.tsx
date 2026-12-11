import {useEffect, useRef, useState} from 'react';
import {
  AttachTag,
  AvailableNotebookName,
  CreateNote,
  CreateNoteInNotebook,
  CreateNotebook,
  CreateNotebookSection,
  CreateTag,
  DetachTag,
  ExportNotebook,
  GetNote,
  ListNotes,
  ListTagsForNote,
  OllamaReady,
  OpenDefaultWorkspace,
  RenameNotebook,
  SetNotebookColor,
  UpdateNoteWithHash,
} from '../wailsjs/go/main/App';
import {AIPanel} from './components/AIPanel';
import type {AIPanelRequest} from './components/AIPanel';
import {GeneralChat} from './components/GeneralChat';
import {NoteEditor} from './components/NoteEditor';
import type {NoteTab} from './components/NoteEditor';
import type {SelectionAction} from './components/note/NoteSheet';
import {NotesDrawer} from './components/NotesDrawer';
import {FirstRun} from './components/firstrun/FirstRun';
import {ImportDialog} from './components/importing/ImportDialog';
import {useImportFlow} from './components/importing/useImportFlow';
import {NotebookDialog} from './components/notebooks/NotebookDialog';
import {NotebookPage} from './components/notebooks/NotebookPage';
import {NotebookShelf} from './components/notebooks/NotebookShelf';
import {useNotebooks} from './components/notebooks/useNotebooks';
import {MoveNoteDialog} from './components/note/MoveNoteDialog';
import {TrashPage} from './components/trash/TrashPage';
import {useLibraryActions} from './components/trash/useLibraryActions';
import {Loading, Skeleton} from './components/ui/Skeleton';
import {Toast} from './components/ui/Toast';
import type {ToastMessage, ToastText} from './components/ui/Toast';
import {Today} from './components/today/Today';
import {useDueCards} from './components/today/useDueCards';
import {useModelDownload} from './components/today/useModelDownload';
import {OllamaUpdateDialog} from './components/OllamaUpdateDialog';
import {QuizRun} from './components/quiz/QuizRun';
import type {QuizRunSource} from './components/quiz/QuizRun';
import type {QuizItemType} from './lib/quiz';
import {ReviewSession} from './components/ReviewSession';
import type {ReviewProgress} from './components/ReviewSession';
import {StudyPage} from './components/study/StudyPage';
import {dueInNotebook, totalDue, type PausedReview, type ReviewScope} from './lib/review';
import {Settings} from './components/Settings';
import {Sidebar} from './components/Sidebar';
import {Titlebar} from './components/Titlebar';
import {WorkspaceGate} from './components/WorkspaceGate';
import type {AppView, DueCard, Note, NoteSummary, Tag, Theme} from './components/types';
import {isWritableFileStatus} from './components/types';
import {fileStatusLabel, t as translate, useT} from './i18n';
import type {LanguagePreference, MessageKey, Params} from './i18n';
import {errorMessage} from './lib/errors';
import {onWailsEvent} from './lib/wailsEvents';
import {WORKSPACE_ERROR, isFirstUseWorkspaceError, workspaceErrorCode} from './lib/workspaceErrors';
import {CHAT_MODEL_INSTALL_EVENT} from './lib/chatModel';
import {emitWorkspaceOpened} from './lib/workspaceEvents';
import {
  applyLanguagePreference,
  applyTextSize,
  cachedTheme,
  initialTheme,
  loadPreferences,
  saveLanguage,
  saveTextSize,
  saveTheme,
} from './lib/preferences';
import type {TextSize} from './lib/preferences';
import type {Notebook, NotebookColor, NotePlacement} from './lib/notebooks';
import {notebookTitle, placementsByNote} from './lib/notebooks';

type ImportProgressState = {
  current: number;
  currentFile: string;
  message?: string;
  total: number;
  visible: boolean;
};

type OpenNoteTab = {
  id: number;
  title: string;
};

type SaveWaiter = {
  reject: (reason?: unknown) => void;
  resolve: (note: Note) => void;
};

type PendingSave = {
  note: Note;
  snapshot: string;
  waiters: SaveWaiter[];
};

function App() {
  const t = useT();
  const [theme, setTheme] = useState<Theme>(cachedTheme);
  const [language, setLanguage] = useState<LanguagePreference>('auto');
  const systemLanguage = useRef('');
  const [textSize, setTextSize] = useState<TextSize>('medium');
  // The setup belongs to the first launch ever. Once it starts it stays up
  // until it ends, even though a workspace appears halfway through it.
  const [firstRun, setFirstRun] = useState(false);
  const [booted, setBooted] = useState(false);
  const [notes, setNotes] = useState<NoteSummary[]>([]);
  const [selectedNote, setSelectedNote] = useState<Note | null>(null);
  const [selectedTags, setSelectedTags] = useState<Tag[]>([]);
  const [saveState, setSaveState] = useState<'saved' | 'saving' | 'error'>('saved');
  const [workspaceState, setWorkspaceState] = useState<'checking' | 'none' | 'open' | 'error'>('checking');
  const [workspaceName, setWorkspaceName] = useState('');
  const [noteListOpen, setNoteListOpen] = useState(false);
  const [openTabs, setOpenTabs] = useState<OpenNoteTab[]>([]);
  const [searchText, setSearchText] = useState('');
  const [sourceFilter, setSourceFilter] = useState('all');
  const [importProgress, setImportProgress] = useState<ImportProgressState | null>(null);
  const [bannerError, setBannerError] = useState<string | null>(null);
  // A notice keeps its message key, not the sentence, so it follows a language change.
  const [notice, setNotice] = useState<Notice | null>(null);
  const [loadingNote, setLoadingNote] = useState(false);
  /** False until the note list was read once: until then a screen is loading, not empty. */
  const [notesLoaded, setNotesLoaded] = useState(false);
  const [appView, setAppView] = useState<AppView>('today');
  // The notebook on screen: its folder name, empty for Loose notes.
  const [openNotebook, setOpenNotebook] = useState<{name: string; loose: boolean} | null>(null);
  const [notebookDialog, setNotebookDialog] = useState<'create' | Notebook | null>(null);
  // The notes the Move to… picker is open for; `done` clears the selection they came from.
  const [moving, setMoving] = useState<{ids: number[]; done?: () => void} | null>(null);
  const [toast, setToast] = useState<ToastMessage | null>(null);
  const toastSeq = useRef(0);
  const shelf = useNotebooks(setBannerError);
  const importFlow = useImportFlow(() => void refreshNotes());
  const modelDownload = useModelDownload();
  // The review on screen. `run` changes with every start, so a new review never
  // inherits the cards of the one before.
  const [review, setReview] = useState<{
    scope: ReviewScope | null;
    first?: number;
    reviewed: number;
    queue?: DueCard[];
    run: number;
  }>({
    scope: null,
    reviewed: 0,
    run: 0,
  });
  const [pausedReview, setPausedReview] = useState<PausedReview | null>(null);
  // The note whose Flashcards tab opens with a new card, asked for on Study.
  const [newCardNoteId, setNewCardNoteId] = useState<number | null>(null);
  const [quizRun, setQuizRun] = useState<{noteId: number; source: QuizRunSource; run: number} | null>(null);
  const [ollamaReady, setOllamaReady] = useState(false);
  const [aiPanelOpen, setAiPanelOpen] = useState(false);
  const [aiRequest, setAiRequest] = useState<AIPanelRequest | null>(null);
  const aiRequestSeq = useRef(0);
  const [noteTab, setNoteTab] = useState<NoteTab>('note');
  // Counts what the AI panel saved, so the open tab reads it again.
  const [studyRevision, setStudyRevision] = useState(0);
  const [editorSelection, setEditorSelection] = useState('');
  const viewRef = useRef<HTMLDivElement>(null);
  const lastPersistedNote = useRef('');
  const saveInFlight = useRef(false);
  const pendingSaves = useRef(new Map<number, PendingSave>());
  const selectedNoteID = useRef<number | null>(null);
  const noteLoadGen = useRef(0);
  const tagLoadGen = useRef(0);
  const workspaceStateRef = useRef<'checking' | 'none' | 'open' | 'error'>('checking');
  selectedNoteID.current = selectedNote?.id ?? null;

  function transitionWorkspace(state: 'checking' | 'none' | 'open' | 'error') {
    const previous = workspaceStateRef.current;
    workspaceStateRef.current = state;
    setWorkspaceState(state);
    if (state === 'open' && previous !== 'open') emitWorkspaceOpened();
  }

  useEffect(() => {
    document.documentElement.dataset.theme = theme;
  }, [theme]);

  useEffect(() => {
    // React 18 has no `inert` prop, so the attribute is set by hand.
    viewRef.current?.toggleAttribute('inert', noteListOpen);
  }, [noteListOpen]);

  useEffect(() => {
    let active = true;
    async function boot() {
      const preferences = await loadPreferences();
      if (!active) return;
      setTheme(initialTheme(preferences));
      setLanguage(preferences.language);
      systemLanguage.current = preferences.systemLanguage;
      applyLanguagePreference(preferences.language, preferences.systemLanguage);
      setTextSize(preferences.textSize);
      const state = await bootstrapWorkspace();
      if (!active) return;
      if (!preferences.setupCompleted && state === 'none') {
        setFirstRun(true);
        if (!preferences.theme) saveTheme(initialTheme(preferences));
      }
      setBooted(true);
    }
    void boot();
    return () => {
      active = false;
    };
  }, []);

  function changeTheme(next: Theme) {
    setTheme(next);
    saveTheme(next);
  }

  function changeTextSize(size: TextSize) {
    setTextSize(size);
    saveTextSize(size);
  }

  useEffect(() => {
    applyTextSize(textSize);
  }, [textSize]);

  function changeLanguage(code: LanguagePreference) {
    setLanguage(code);
    applyLanguagePreference(code, systemLanguage.current);
    saveLanguage(code);
  }

  useEffect(() => {
    // The chip cannot download; it asks the page that can.
    function onInstallRequest() {
      setAppView('settings');
    }
    window.addEventListener(CHAT_MODEL_INSTALL_EVENT, onInstallRequest);
    return () => window.removeEventListener(CHAT_MODEL_INSTALL_EVENT, onInstallRequest);
  }, []);

  useEffect(() => {
    let active = true;

    async function refreshOllamaStatus() {
      try {
        const ready = await OllamaReady();
        if (active) setOllamaReady(Boolean(ready));
      } catch {
        if (active) setOllamaReady(false);
      }
    }

    void refreshOllamaStatus();
    const interval = window.setInterval(() => {
      void refreshOllamaStatus();
    }, 5000);
    const onFocus = () => {
      void refreshOllamaStatus();
    };
    window.addEventListener('focus', onFocus);

    return () => {
      active = false;
      window.clearInterval(interval);
      window.removeEventListener('focus', onFocus);
    };
  }, []);

  useEffect(() => {
    if (!selectedNote) {
      setAiPanelOpen(false);
      setEditorSelection('');
    }
  }, [selectedNote?.id]);

  useEffect(() => {
    const unsubscribeProgress = onWailsEvent<{current: number; currentFile: string; total: number}>(
      'import:progress',
      (payload) => {
        setImportProgress({
          current: payload.current,
          currentFile: payload.currentFile,
          total: payload.total,
          visible: true,
        });
      },
    );
    const unsubscribeDone = onWailsEvent<{imported: number}>('import:done', (payload) => {
      setBannerError(null);
      setImportProgress({
        current: payload.imported,
        currentFile: '',
        message: translate('app.imported', {count: payload.imported}),
        total: payload.imported,
        visible: false,
      });
      void refreshNotes();
    });
    const unsubscribeError = onWailsEvent<{message: string}>('import:error', (payload) => {
      setBannerError(payload.message || translate('app.importFailed'));
      setImportProgress({
        current: 0,
        currentFile: '',
        message: payload.message,
        total: 0,
        visible: false,
      });
    });

    return () => {
      unsubscribeProgress();
      unsubscribeDone();
      unsubscribeError();
    };
  }, []);

  async function bootstrapWorkspace(): Promise<'open' | 'none' | 'error'> {
    transitionWorkspace('checking');
    try {
      const ws = await OpenDefaultWorkspace();
      setWorkspaceName(
        (ws as {Name?: string; name?: string}).Name ?? (ws as {name?: string}).name ?? translate('app.workspace'),
      );
      transitionWorkspace('open');
      setBannerError(null);
      await refreshNotes(false);
      return 'open';
    } catch (err) {
      const message = errorMessage(err, translate('app.openWorkspaceFailed'));
      if (isFirstUseWorkspaceError(err)) {
        transitionWorkspace('none');
        setWorkspaceName('');
        setBannerError(null);
        return 'none';
      }
      transitionWorkspace('error');
      setBannerError(message);
      return 'error';
    }
  }

  async function refreshNotes(clearOnError = true) {
    try {
      setNotes(((await ListNotes()) ?? []).map(normalizeSummary));
      if (workspaceStateRef.current !== 'open') transitionWorkspace('open');
      void shelf.refresh();
    } catch (err) {
      if (clearOnError) {
        setNotes([]);
      }
      // The shelf settles too, so no screen waits for it forever.
      void shelf.refresh();
      const message = errorMessage(err, translate('app.loadNotesFailed'));
      if (isFirstUseWorkspaceError(err)) {
        transitionWorkspace('none');
        return;
      }
      setBannerError(message);
    } finally {
      setNotesLoaded(true);
    }
  }

  function focusAfterLeavingNoteList() {
    const title = document.querySelector<HTMLElement>(`[aria-label="${translate('common.noteTitle')}"]`);
    if (title) {
      title.focus();
      return;
    }
    const selectedTab = document.querySelector<HTMLElement>(
      `[aria-label="${translate('common.noteViews')}"] [role="tab"][aria-selected="true"]`,
    );
    if (selectedTab) {
      selectedTab.focus();
      return;
    }
    document.querySelector<HTMLElement>(`[aria-label="${translate('common.notes')}"]`)?.focus();
  }

  function moveFocusOutOfNoteList() {
    const list = document.querySelector(`[aria-label="${translate('common.noteList')}"]`);
    const active = document.activeElement;
    if (!(list && active instanceof Node && list.contains(active))) return;
    window.setTimeout(focusAfterLeavingNoteList, 0);
  }

  function closeNoteList() {
    const list = document.querySelector(`[aria-label="${translate('common.noteList')}"]`);
    const active = document.activeElement;
    const insideList = !!(list && active instanceof Node && list.contains(active));
    setNoteListOpen(false);
    if (!insideList) return;
    window.setTimeout(() => {
      document.querySelector<HTMLElement>(`[aria-label="${translate('common.notes')}"]`)?.focus();
    }, 0);
  }

  async function openNote(id: number, options?: {collapseList?: boolean}) {
    if (selectedNote && noteSignature(selectedNote) !== lastPersistedNote.current) {
      if (!isWritableFileStatus(selectedNote.fileStatus)) {
        setSaveState('error');
        setBannerError(t('app.switchBlocked', {status: fileStatusLabel(selectedNote.fileStatus)}));
        return;
      }
      try {
        await persistNoteNow(selectedNote);
      } catch (err) {
        setBannerError(errorMessage(err, t('app.saveBeforeSwitchFailed')));
        return;
      }
    }

    const loadID = ++noteLoadGen.current;
    try {
      setLoadingNote(true);
      const note = normalizeNote(await GetNote(id));
      if (loadID !== noteLoadGen.current) return;
      setSelectedTags([]);
      setSelectedNote(note);
      setOpenTabs((current) => upsertOpenTab(current, note));
      setSaveState(isWritableFileStatus(note.fileStatus) ? 'saved' : 'error');
      setLoadingNote(false);
      setAppView('notes');
      if (options?.collapseList) {
        moveFocusOutOfNoteList();
        setNoteListOpen(false);
      }
      setBannerError(
        isWritableFileStatus(note.fileStatus)
          ? null
          : t('app.noteIsStatus', {status: fileStatusLabel(note.fileStatus)}),
      );
    } catch (err) {
      if (loadID !== noteLoadGen.current) return;
      setLoadingNote(false);
      setBannerError(errorMessage(err, t('app.openNoteFailed')));
    }
  }

  async function closeNoteTab(id: number) {
    if (selectedNote?.id === id && noteSignature(selectedNote) !== lastPersistedNote.current) {
      await persistNoteNow(selectedNote);
    }

    const closingIndex = openTabs.findIndex((tab) => tab.id === id);
    const remainingTabs = openTabs.filter((tab) => tab.id !== id);
    setOpenTabs(remainingTabs);

    if (selectedNote?.id !== id) return;

    const fallback = remainingTabs[Math.max(0, closingIndex - 1)] ?? remainingTabs[0];
    if (fallback) {
      await openNote(fallback.id, {collapseList: false});
      return;
    }

    setSelectedNote(null);
    setSelectedTags([]);
    setSaveState('saved');
  }

  /** Shows the toast; its action runs once and takes the toast away. */
  function notify(text: ToastText, action?: {label: ToastText; run: () => void}) {
    toastSeq.current += 1;
    setToast({
      id: toastSeq.current,
      text,
      action: action && {
        label: action.label,
        run: () => {
          setToast(null);
          action.run();
        },
      },
    });
  }

  const library = useLibraryActions({
    notify,
    onError: setBannerError,
    refresh: () => refreshNotes(),
    flush: async (noteIds) => {
      if (!selectedNote || !noteIds.includes(selectedNote.id)) return;
      if (noteSignature(selectedNote) === lastPersistedNote.current) return;
      await persistNoteNow(selectedNote);
    },
    onTrashed: (noteIds) => {
      setOpenTabs((current) => current.filter((tab) => !noteIds.includes(tab.id)));
      if (selectedNoteID.current === null || !noteIds.includes(selectedNoteID.current)) return;
      setSelectedNote(null);
      setSelectedTags([]);
      setSaveState('saved');
      setBannerError(null);
    },
    onMoved: async (noteIds) => {
      // The open note follows its file: the path and the hash are read again.
      const openID = selectedNoteID.current;
      if (openID === null || !noteIds.includes(openID)) return;
      const moved = normalizeNote(await GetNote(openID));
      setSelectedNote((open) =>
        open && open.id === moved.id
          ? {
              ...open,
              sourcePath: moved.sourcePath,
              contentHash: moved.contentHash,
              fileStatus: moved.fileStatus,
              updatedAt: moved.updatedAt,
            }
          : open,
      );
    },
  });

  function removeSelectedNoteFromUI() {
    if (!selectedNote) return;
    const noteID = selectedNote.id;
    setOpenTabs((current) => current.filter((tab) => tab.id !== noteID));
    setNotes((current) => current.filter((note) => note.id !== noteID));
    setSelectedNote(null);
    setSelectedTags([]);
    setSaveState('saved');
    setBannerError(null);
  }

  function recoverSelectedNote(note: Note) {
    const recovered = normalizeNote(note as never);
    lastPersistedNote.current = noteSignature(recovered);
    setSelectedNote(recovered);
    setOpenTabs((current) => upsertOpenTab(current, recovered));
    setSaveState('saved');
    setBannerError(null);
  }

  async function createNote(target?: {notebook: string; section: string}) {
    try {
      const created = normalizeNote(
        target?.notebook
          ? await CreateNoteInNotebook(target.notebook, target.section, t('common.untitled'), '')
          : await CreateNote(t('common.untitled'), ''),
      );
      setSelectedNote(created);
      setAppView('notes');
      setOpenTabs((current) => upsertOpenTab(current, created));
      setSelectedTags([]);
      setSaveState('saved');
      moveFocusOutOfNoteList();
      setNoteListOpen(false);
      setBannerError(null);
      await refreshNotes();
    } catch (err) {
      setBannerError(errorMessage(err, t('app.createNoteFailed')));
    }
  }

  /** Opens the AI panel: on Study, on Chat, or on what the selection toolbar asked for. */
  function openAIPanel(action?: SelectionAction) {
    const requested: AIPanelRequest['action'] =
      action === 'ask'
        ? 'chat'
        : action === 'summarize'
          ? 'summarize-selection'
          : action === 'flashcards'
            ? 'flashcards'
            : 'study';
    aiRequestSeq.current += 1;
    setAiRequest({action: requested, nonce: aiRequestSeq.current});
    setAiPanelOpen(true);
  }

  /** Opens the AI panel and has it write a quiz of the note. */
  function openQuizGeneration(kind: 'general' | 'enem', quizType?: QuizItemType) {
    aiRequestSeq.current += 1;
    setAiRequest({action: kind === 'enem' ? 'enem-quiz' : 'quiz', quizType, nonce: aiRequestSeq.current});
    setAiPanelOpen(true);
  }

  /** A quiz runs on its own screen, like a review; leaving it goes back to the note's Quiz tab. */
  function runQuiz(noteId: number, source: QuizRunSource) {
    setAiPanelOpen(false);
    setQuizRun((current) => ({noteId, source, run: (current?.run ?? 0) + 1}));
    setAppView('quiz');
  }

  function leaveQuiz(tab: NoteTab) {
    setNoteTab(tab);
    setAppView('notes');
    setQuizRun(null);
  }

  /** The notebook the picker makes, in the colour a new notebook starts with. */
  async function createNotebookForMove(name: string): Promise<{name: string} | {error: string}> {
    try {
      const created = await CreateNotebook(name, 'petrol');
      await shelf.refresh();
      return {name: created.name};
    } catch (err) {
      return {error: errorMessage(err, t('app.createNotebookFailed'))};
    }
  }

  function startReview(scope: ReviewScope | null, first?: number, reviewed = 0, queue?: DueCard[]) {
    setReview((current) => ({scope, first, reviewed, queue, run: current.run + 1}));
    setPausedReview(null);
    setAppView('review');
    setNoteListOpen(false);
  }

  /** Leaving a review goes back to Study, which offers to continue one left midway. */
  function leaveReview(progress: ReviewProgress) {
    const midway = progress.reviewed > 0 && progress.remaining > 0;
    setPausedReview(midway ? {scope: review.scope, ...progress} : null);
    setAppView('study');
  }

  async function openFlashcards(noteId: number, withNewCard: boolean) {
    setNewCardNoteId(withNewCard ? noteId : null);
    setNoteTab('flashcards');
    await openNote(noteId, {collapseList: true});
  }

  function showNotebook(notebook: Pick<Notebook, 'name' | 'loose'>) {
    setOpenNotebook({name: notebook.name, loose: notebook.loose});
    setAppView('notebook');
    setNoteListOpen(false);
  }

  function showShelf() {
    setAppView('notebooks');
    setNoteListOpen(false);
  }

  async function saveNotebook(name: string, color: NotebookColor): Promise<string | void> {
    const editing = notebookDialog !== 'create' ? notebookDialog : null;
    try {
      if (editing) {
        if (color !== editing.color) await SetNotebookColor(editing.name, color);
        const renamed = name === editing.name ? editing : await RenameNotebook(editing.name, name);
        setOpenNotebook({name: renamed.name, loose: false});
      } else {
        const created = await CreateNotebook(name, color);
        setOpenNotebook({name: created.name, loose: false});
        setAppView('notebook');
      }
      setNotebookDialog(null);
      await refreshNotes();
    } catch (err) {
      return errorMessage(err, t('app.saveNotebookFailed'));
    }
  }

  async function deleteNotebook(notebook: Notebook) {
    if (!(await library.trashNotebook(notebook))) return;
    setOpenNotebook(null);
    setAppView((current) => (current === 'notebook' ? 'notebooks' : current));
    setNotice(null);
  }

  async function exportNotebook(notebook: Notebook) {
    try {
      const exported = await ExportNotebook(notebook.name);
      if (!exported?.folder) return;
      setNotice({
        key: 'app.exported',
        params: {count: exported.notes, notebook: notebookTitle(notebook), folder: exported.folder},
      });
    } catch (err) {
      setBannerError(errorMessage(err, t('app.exportNotebookFailed')));
    }
  }

  async function addSection(notebook: Notebook, name: string): Promise<string | void> {
    try {
      await CreateNotebookSection(notebook.name, name);
      await shelf.refresh();
    } catch (err) {
      return errorMessage(err, t('app.addSectionFailed'));
    }
  }

  async function refreshTags(noteID: number) {
    const loadID = ++tagLoadGen.current;
    try {
      const tags = ((await ListTagsForNote(noteID)) ?? []).map(normalizeTag);
      if (loadID !== tagLoadGen.current) return;
      setSelectedTags(tags);
    } catch (err) {
      if (loadID !== tagLoadGen.current) return;
      setSelectedTags([]);
      setBannerError(errorMessage(err, t('app.loadTagsFailed')));
    }
  }

  async function createTagForSelected(name: string) {
    if (!selectedNote) return;
    try {
      const tag = normalizeTag(await CreateTag(name));
      await AttachTag(selectedNote.id, tag.id);
      setSelectedTags((current) => (current.some((existing) => existing.id === tag.id) ? current : [...current, tag]));
    } catch (err) {
      setBannerError(errorMessage(err, t('app.createTagFailed')));
    }
  }

  async function detachTagFromSelected(tagID: number) {
    if (!selectedNote) return;
    try {
      await DetachTag(selectedNote.id, tagID);
      setSelectedTags((current) => current.filter((tag) => tag.id !== tagID));
    } catch (err) {
      setBannerError(errorMessage(err, t('app.removeTagFailed')));
    }
  }

  function persistNoteNow(note: Note): Promise<Note> {
    const snapshot = noteSignature(note);
    return new Promise<Note>((resolve, reject) => {
      const pending = pendingSaves.current.get(note.id);
      if (pending) {
        pending.note = note;
        pending.snapshot = snapshot;
        pending.waiters.push({resolve, reject});
      } else {
        pendingSaves.current.set(note.id, {note, snapshot, waiters: [{resolve, reject}]});
      }
      void drainSaveQueue();
    });
  }

  async function drainSaveQueue() {
    if (saveInFlight.current) return;
    saveInFlight.current = true;
    while (pendingSaves.current.size > 0) {
      const entry = pendingSaves.current.entries().next().value as [number, PendingSave] | undefined;
      if (!entry) break;
      const [noteID, request] = entry;
      pendingSaves.current.delete(noteID);
      try {
        const updated = await performSave(request.note, request.snapshot);
        const queued = pendingSaves.current.get(updated.id);
        if (queued && queued.note.contentHash === request.note.contentHash) {
          queued.note = {...queued.note, contentHash: updated.contentHash};
        }
        request.waiters.forEach(({resolve}) => resolve(updated));
      } catch (err) {
        request.waiters.forEach(({reject}) => reject(err));
      }
    }
    saveInFlight.current = false;
  }

  async function performSave(note: Note, snapshot: string): Promise<Note> {
    setSaveState('saving');
    try {
      const raw = await UpdateNoteWithHash({
        ID: note.id,
        Title: note.title,
        BodyMarkdown: note.bodyMarkdown,
        ExpectedContentHash: note.contentHash,
      });
      const outcome = String(raw.Outcome ?? 'saved');
      const updated = normalizeNote(raw.Note);
      const isCurrentNote = selectedNoteID.current === updated.id;
      const nonWritableOutcome = outcome === 'missing' || outcome === 'unreadable' || outcome === 'unsafe_path';
      if (nonWritableOutcome || !isWritableFileStatus(updated.fileStatus)) {
        const fileStatus = !isWritableFileStatus(updated.fileStatus)
          ? updated.fileStatus
          : outcome === 'unsafe_path'
            ? 'unsafe'
            : outcome;
        const message =
          fileStatus === 'missing'
            ? t('app.saveMissing')
            : t('app.saveFileStatus', {status: fileStatusLabel(fileStatus)});
        if (isCurrentNote) {
          setSelectedNote((current) => (current?.id === updated.id ? {...current, fileStatus} : current));
          setSaveState('error');
          setBannerError(message);
        }
        throw new Error(message);
      }
      const recoverySnapshot = raw.RecoverySnapshot ?? '';
      if (isCurrentNote) lastPersistedNote.current = snapshot;
      setSelectedNote((current) => {
        if (!current || current.id !== updated.id) return current;
        if (noteSignature(current) === snapshot) return updated;
        return {
          ...current,
          contentHash: updated.contentHash,
          fileStatus: updated.fileStatus,
          sourcePath: updated.sourcePath,
          updatedAt: updated.updatedAt,
        };
      });
      if (isCurrentNote) {
        setSaveState('saved');
        if (outcome === 'conflict_resolved') {
          setBannerError(t('app.conflictPreserved', {snapshot: recoverySnapshot || t('app.snapshot')}));
        } else {
          setBannerError(null);
        }
      }
      await refreshNotes();
      return updated;
    } catch (err) {
      if (selectedNoteID.current === note.id) {
        setSaveState('error');
        setBannerError(errorMessage(err, t('app.saveFailed')));
      }
      throw err;
    }
  }

  useEffect(() => {
    if (!selectedNote) {
      lastPersistedNote.current = '';
      setSaveState('saved');
      setEditorSelection('');
      return;
    }

    lastPersistedNote.current = noteSignature(selectedNote);
    setSaveState('saved');
    setEditorSelection('');
  }, [selectedNote?.id]);

  useEffect(() => {
    // Tags follow the note that is actually on screen, so a slow reply can never
    // leave the previous note's tags behind.
    if (!selectedNote) {
      setSelectedTags([]);
      return;
    }

    void refreshTags(selectedNote.id);
  }, [selectedNote?.id]);

  useEffect(() => {
    if (!selectedNote) return;

    setOpenTabs((current) => upsertOpenTab(current, selectedNote));

    const snapshot = noteSignature(selectedNote);
    if (snapshot === lastPersistedNote.current) return;
    if (!isWritableFileStatus(selectedNote.fileStatus)) {
      setSaveState('error');
      return;
    }

    setSaveState('saving');
    const draft = selectedNote;

    const timeout = window.setTimeout(async () => {
      try {
        await persistNoteNow(draft);
      } catch (err) {
        // performSave owns the visible error state.
      }
    }, 500);

    return () => window.clearTimeout(timeout);
  }, [selectedNote?.id, selectedNote?.title, selectedNote?.bodyMarkdown, selectedNote?.fileStatus]);

  // With no note open there is nothing to show under Notes, so it is Today.
  const view: AppView = appView === 'notes' && !selectedNote && !loadingNote ? 'today' : appView;
  const placements = placementsByNote(shelf.notebooks);
  const currentNotebook =
    view === 'notebook' && openNotebook
      ? shelf.notebooks.find((entry) => entry.loose === openNotebook.loose && entry.name === openNotebook.name)
      : undefined;
  // The AI panel belongs to the open note: leaving the note closes it, so it
  // never comes back later with an old request.
  useEffect(() => {
    if (view === 'notes') return;
    setAiPanelOpen(false);
    setAiRequest(null);
  }, [view]);

  const libraryLoading = workspaceState === 'checking' || (workspaceState === 'open' && !notesLoaded);
  const shelfLoading = libraryLoading || (workspaceState === 'open' && !shelf.loaded);
  const dueCounts = useDueCards(workspaceState === 'open' && (view === 'today' || view === 'notebook'), view);

  if (firstRun) {
    return (
      <FirstRun
        theme={theme}
        language={language}
        textSize={textSize}
        onThemeChange={changeTheme}
        onLanguageChange={changeLanguage}
        onTextSizeChange={changeTextSize}
        onComplete={() => {
          setFirstRun(false);
          void bootstrapWorkspace();
        }}
      />
    );
  }

  return (
    <>
      <div className="lb-app">
        <Titlebar
          activeNoteID={selectedNote?.id}
          openTabs={openTabs}
          placements={placements}
          onCloseTab={(id) => {
            void closeNoteTab(id);
          }}
          theme={theme}
          onSelectTab={(id) => {
            void openNote(id, {collapseList: true});
          }}
          onToggleTheme={() => changeTheme(theme === 'dark' ? 'light' : 'dark')}
        />

        <div className="lb-bd">
          <Sidebar
            activeView={view}
            notesOpen={noteListOpen}
            importBadge={importFlow.badge}
            importLabel={importFlow.badgeLabel}
            onToday={() => {
              setAppView('today');
              setNoteListOpen(false);
              setAiPanelOpen(false);
            }}
            onToggleNotes={() => {
              // The drawer opens over notes, notebooks and Today. From any
              // other screen it first goes back to the open note, or Today.
              if (
                view === 'chat' ||
                view === 'study' ||
                view === 'review' ||
                view === 'quiz' ||
                view === 'settings' ||
                view === 'trash'
              ) {
                setAppView('notes');
              }
              setNoteListOpen((open) => !open);
            }}
            onChat={() => {
              setAppView('chat');
              setNoteListOpen(false);
              setAiPanelOpen(false);
            }}
            onStudy={() => {
              setAppView('study');
              setNoteListOpen(false);
              setAiPanelOpen(false);
            }}
            onImports={importFlow.openDialog}
            onTrash={() => {
              setAppView('trash');
              setNoteListOpen(false);
              setAiPanelOpen(false);
            }}
            onSettings={() => {
              setAppView('settings');
              setNoteListOpen(false);
              setAiPanelOpen(false);
            }}
          />
          <main className="lb-main">
            <ErrorBanner message={bannerError} onDismiss={() => setBannerError(null)} />
            <NoticeBanner notice={notice} onDismiss={() => setNotice(null)} />
            <ImportProgress progress={importProgress} />
            {/* The screen under the open drawer is out of reach, as under a dialog. */}
            <div className="lb-view" ref={viewRef} aria-hidden={noteListOpen ? true : undefined}>
              {view === 'settings' ? (
                <Settings
                  ollamaReady={ollamaReady}
                  theme={theme}
                  workspaceLabel={
                    workspaceState === 'open'
                      ? workspaceName || t('app.workspace')
                      : workspaceState === 'checking'
                        ? t('app.openingWorkspace')
                        : t('app.noWorkspace')
                  }
                  language={language}
                  textSize={textSize}
                  onToggleTheme={() => changeTheme(theme === 'dark' ? 'light' : 'dark')}
                  onLanguageChange={changeLanguage}
                  onTextSizeChange={changeTextSize}
                />
              ) : view === 'chat' ? (
                <GeneralChat ollamaReady={ollamaReady} onOpenNote={(id) => void openNote(id, {collapseList: true})} />
              ) : view === 'study' ? (
                <StudyPage
                  notes={notes}
                  notebooks={shelf.notebooks}
                  placements={placements}
                  paused={pausedReview}
                  onStartReview={startReview}
                  onContinue={() => {
                    if (pausedReview)
                      startReview(pausedReview.scope, undefined, pausedReview.reviewed, pausedReview.queue);
                  }}
                  onNewFlashcards={(noteId) => void openFlashcards(noteId, true)}
                  onManageFlashcards={(noteId) => void openFlashcards(noteId, false)}
                  onSetInReview={shelf.setInReview}
                  onError={setBannerError}
                />
              ) : view === 'review' ? (
                <ReviewSession
                  key={review.run}
                  scope={review.scope}
                  firstReviewItemId={review.first}
                  initialReviewed={review.reviewed}
                  initialQueue={review.queue}
                  onError={setBannerError}
                  onExit={leaveReview}
                />
              ) : view === 'today' ? (
                <Today
                  loading={shelfLoading}
                  notes={notes}
                  notebooks={shelf.notebooks}
                  placements={placements}
                  dueCount={dueCounts ? totalDue(dueCounts) : undefined}
                  modelDownload={modelDownload}
                  onNewNote={() => void createNote()}
                  onImport={importFlow.openDialog}
                  onOpenNote={(id) => void openNote(id, {collapseList: true})}
                  onReview={() => startReview(null)}
                  onOpenNotebook={showNotebook}
                  onAllNotebooks={showShelf}
                  onToggleFavorite={(notebook) => void shelf.toggleFavorite(notebook)}
                  onMoveNote={(id) => setMoving({ids: [id]})}
                  onDeleteNote={(id) => void library.trashNotes([id])}
                />
              ) : view === 'trash' ? (
                <TrashPage
                  paused={noteListOpen}
                  notebooks={shelf.notebooks}
                  onChanged={() => void refreshNotes()}
                  onNotify={notify}
                  onError={setBannerError}
                />
              ) : view === 'notebooks' || (view === 'notebook' && !currentNotebook) ? (
                <NotebookShelf
                  loading={shelfLoading}
                  notebooks={shelf.notebooks}
                  onOpen={showNotebook}
                  onNew={() => setNotebookDialog('create')}
                  onToggleFavorite={(notebook) => void shelf.toggleFavorite(notebook)}
                />
              ) : view === 'notebook' && currentNotebook ? (
                <NotebookPage
                  notebook={currentNotebook}
                  notes={notes}
                  paused={noteListOpen}
                  dueCount={dueCounts ? dueInNotebook(currentNotebook, dueCounts) : undefined}
                  onBack={showShelf}
                  onOpenNote={(id) => void openNote(id, {collapseList: true})}
                  onNewNote={(section) => void createNote({notebook: currentNotebook.name, section})}
                  onToggleFavorite={() => void shelf.toggleFavorite(currentNotebook)}
                  onRename={() => setNotebookDialog(currentNotebook)}
                  onDelete={() => void deleteNotebook(currentNotebook)}
                  onExport={() => void exportNotebook(currentNotebook)}
                  onMoveNotes={(ids, done) => setMoving({ids, done})}
                  onDeleteNotes={(ids) => void library.trashNotes(ids)}
                  onAddSection={(name) => addSection(currentNotebook, name)}
                />
              ) : view === 'quiz' && quizRun ? (
                <QuizRun
                  key={quizRun.run}
                  noteId={quizRun.noteId}
                  source={quizRun.source}
                  onError={(message) => setBannerError(message)}
                  onExit={() => leaveQuiz('quiz')}
                  onOpenNote={() => leaveQuiz('note')}
                />
              ) : loadingNote ? (
                <NoteLoading />
              ) : selectedNote ? (
                <NoteEditor
                  note={selectedNote}
                  tags={selectedTags}
                  saveState={saveState}
                  onChange={setSelectedNote}
                  onCreateTag={createTagForSelected}
                  onDelete={() => void library.trashNotes([selectedNote.id])}
                  onRemove={removeSelectedNoteFromUI}
                  onDetachTag={detachTagFromSelected}
                  onRecovered={recoverSelectedNote}
                  onError={(message) => setBannerError(message)}
                  tab={noteTab}
                  onTabChange={setNoteTab}
                  placement={placements.get(selectedNote.id)}
                  studyRevision={studyRevision}
                  onStartReview={() =>
                    startReview({label: selectedNote.title || t('common.thisNote'), noteIds: [selectedNote.id]})
                  }
                  newCardRequested={newCardNoteId === selectedNote.id}
                  onNewCardOpened={() => setNewCardNoteId(null)}
                  onOpenAI={openAIPanel}
                  onGenerateQuiz={openQuizGeneration}
                  onRunQuiz={(source) => runQuiz(selectedNote.id, source)}
                  onSelectionChange={setEditorSelection}
                  onMove={() => setMoving({ids: [selectedNote.id]})}
                  onOpenNotebook={showNotebook}
                />
              ) : null}
            </div>
            <NotesDrawer
              open={noteListOpen}
              loading={shelfLoading}
              notes={notes}
              notebooks={shelf.notebooks}
              activeNoteID={view === 'notes' ? selectedNote?.id : undefined}
              searchText={searchText}
              sourceFilter={sourceFilter}
              onClose={closeNoteList}
              onCreateNote={() => void createNote()}
              onOpenNote={(id) => {
                void openNote(id, {collapseList: true});
              }}
              onSearchChange={setSearchText}
              onSourceFilterChange={setSourceFilter}
              onAllNotebooks={showShelf}
              onNewNotebook={() => {
                setNoteListOpen(false);
                setNotebookDialog('create');
              }}
              onMoveNotes={(ids, done) => setMoving({ids, done})}
              onDeleteNotes={(ids) => void library.trashNotes(ids)}
            />
            {selectedNote && view === 'notes' ? (
              <AIPanel
                noteId={selectedNote.id}
                open={aiPanelOpen}
                ollamaReady={ollamaReady}
                selection={editorSelection}
                noteBody={selectedNote.bodyMarkdown}
                request={aiRequest}
                onClose={() => setAiPanelOpen(false)}
                onSummarySaved={() => {
                  setStudyRevision((revision) => revision + 1);
                  setNoteTab('summaries');
                }}
                onFlashcardKept={() => setStudyRevision((revision) => revision + 1)}
                onQuizSaved={() => setStudyRevision((revision) => revision + 1)}
                onQuizStarted={(quiz) => runQuiz(selectedNote.id, {kind: 'started', start: quiz})}
              />
            ) : null}
            <Toast toast={toast} onDismiss={() => setToast(null)} />
          </main>
        </div>
      </div>

      {importFlow.open ? (
        <ImportDialog
          flow={importFlow}
          notebooks={shelf.notebooks}
          onOpenNotebooks={showShelf}
          onOpenNote={(id) => void openNote(id, {collapseList: true})}
        />
      ) : null}
      {notebookDialog ? (
        <NotebookDialog
          notebook={notebookDialog === 'create' ? undefined : notebookDialog}
          availableName={AvailableNotebookName}
          onSubmit={saveNotebook}
          onClose={() => setNotebookDialog(null)}
        />
      ) : null}
      {moving ? (
        <MoveNoteDialog
          notebooks={shelf.notebooks}
          count={moving.ids.length}
          placement={sharedPlacement(moving.ids, placements)}
          onMove={async (notebook, section) => {
            const failure = await library.moveNotes(moving.ids, notebook, section);
            if (failure) return failure;
            moving.done?.();
            setMoving(null);
          }}
          onCreateNotebook={createNotebookForMove}
          onClose={() => setMoving(null)}
        />
      ) : null}
      {workspaceState === 'none' && booted ? <WorkspaceGate onReady={() => void bootstrapWorkspace()} /> : null}
      <OllamaUpdateDialog />
      {workspaceState === 'error' ? (
        <div className="lb-scrim">
          <div className="lb-dlg" role="alertdialog" aria-label={t('app.workspaceError')}>
            <p className="m-0">{bannerError || t('app.openWorkspaceFailed')}</p>
            {workspaceErrorCode(bannerError ?? '') === WORKSPACE_ERROR.FILES_DIR_UNAVAILABLE ? (
              <p className="lb-lbl">{t('app.filesDirUnavailable')}</p>
            ) : null}
            <div className="lb-dlga">
              <button className="lb-btn p" type="button" onClick={() => void bootstrapWorkspace()}>
                {t('common.retry')}
              </button>
            </div>
          </div>
        </div>
      ) : null}
    </>
  );
}

function ErrorBanner({message, onDismiss}: {message: string | null; onDismiss: () => void}) {
  const t = useT();
  if (!message) return null;

  return (
    <div className="lb-banner bad" role="alert">
      <span>{message}</span>
      <button className="lb-btn g" type="button" aria-label={t('app.dismissError')} onClick={onDismiss}>
        {t('common.dismiss')}
      </button>
    </div>
  );
}

type Notice = {key: MessageKey; params?: Params};

function NoticeBanner({notice, onDismiss}: {notice: Notice | null; onDismiss: () => void}) {
  const t = useT();
  if (!notice) return null;

  return (
    <div className="lb-banner" role="status">
      <span>{t(notice.key, notice.params)}</span>
      <button className="lb-btn g" type="button" aria-label={t('app.dismissMessage')} onClick={onDismiss}>
        {t('common.dismiss')}
      </button>
    </div>
  );
}

function ImportProgress({progress}: {progress: ImportProgressState | null}) {
  const t = useT();
  const current = progress?.current ?? 0;
  const total = progress?.total ?? 0;
  const ratio = total > 0 ? Math.min(100, Math.round((current / total) * 100)) : 0;

  return (
    <div className={`lb-banner py-3 ${progress?.visible ? '' : 'hidden'}`} aria-live="polite">
      <span className="!flex-none whitespace-nowrap">{progress?.message ?? t('app.importing', {current, total})}</span>
      <div className="lb-progt">
        <span className="lb-progv" style={{width: `${ratio}%`}} />
      </div>
      <span className="lb-lbl max-w-[220px] truncate">{progress?.currentFile ?? ''}</span>
    </div>
  );
}

/** Where the notes are, when they all are in the same notebook and section. */
function sharedPlacement(noteIds: number[], placements: Map<number, NotePlacement>): NotePlacement | undefined {
  const first = placements.get(noteIds[0]);
  if (!first) return undefined;
  const same = noteIds.every((id) => {
    const placement = placements.get(id);
    return placement?.notebook === first.notebook && placement.section === first.section;
  });
  return same ? first : undefined;
}

/** The sheet of a note that is being read from disk: a title and lines on the rules. */
function NoteLoading() {
  const t = useT();
  return (
    <div className="lb-nb">
      <Loading label={t('app.openingNote')} className="lb-sheet holes">
        <Skeleton title lines={7} ruled />
      </Loading>
    </div>
  );
}

export default App;

function normalizeSummary(summary: {
  ID?: number;
  Title?: string;
  Preview?: string;
  UpdatedAt?: string;
  Source?: string;
  SourcePath?: string;
  ContentHash?: string;
  FileStatus?: string;
  id?: number;
  title?: string;
  preview?: string;
  updatedAt?: string;
  source?: string;
  sourcePath?: string;
  contentHash?: string;
  fileStatus?: string;
}): NoteSummary {
  return {
    id: summary.ID ?? summary.id ?? 0,
    title: summary.Title ?? summary.title ?? translate('common.untitled'),
    preview: summary.Preview ?? summary.preview ?? translate('common.emptyNote'),
    updatedAt: summary.UpdatedAt ?? summary.updatedAt ?? '',
    source: summary.Source ?? summary.source ?? 'manual',
    sourcePath: summary.SourcePath ?? summary.sourcePath ?? '',
    contentHash: summary.ContentHash ?? summary.contentHash ?? '',
    fileStatus: summary.FileStatus ?? summary.fileStatus ?? 'ok',
  };
}

function normalizeNote(note: {
  ID?: number;
  Title?: string;
  BodyMarkdown?: string;
  Source?: string;
  SourcePath?: string;
  ContentHash?: string;
  FileStatus?: string;
  CreatedAt?: string;
  UpdatedAt?: string;
  id?: number;
  title?: string;
  bodyMarkdown?: string;
  source?: string;
  sourcePath?: string;
  contentHash?: string;
  fileStatus?: string;
  createdAt?: string;
  updatedAt?: string;
}): Note {
  return {
    id: note.ID ?? note.id ?? 0,
    title: note.Title ?? note.title ?? translate('common.untitled'),
    bodyMarkdown: note.BodyMarkdown ?? note.bodyMarkdown ?? '',
    source: note.Source ?? note.source ?? 'manual',
    sourcePath: note.SourcePath ?? note.sourcePath ?? '',
    contentHash: note.ContentHash ?? note.contentHash ?? '',
    fileStatus: note.FileStatus ?? note.fileStatus ?? 'ok',
    createdAt: note.CreatedAt ?? note.createdAt ?? '',
    updatedAt: note.UpdatedAt ?? note.updatedAt ?? '',
  };
}

function normalizeTag(tag: {
  ID?: number;
  Name?: string;
  CreatedAt?: string;
  id?: number;
  name?: string;
  createdAt?: string;
}): Tag {
  return {
    id: tag.ID ?? tag.id ?? 0,
    name: tag.Name ?? tag.name ?? '',
    createdAt: tag.CreatedAt ?? tag.createdAt ?? '',
  };
}

function noteSignature(note: Pick<Note, 'id' | 'title' | 'bodyMarkdown'>): string {
  return `${note.id}\n${note.title}\n${note.bodyMarkdown}`;
}

function upsertOpenTab(current: OpenNoteTab[], note: Pick<Note, 'id' | 'title'>): OpenNoteTab[] {
  const title = note.title || translate('common.untitled');
  const existing = current.find((tab) => tab.id === note.id);
  if (existing) {
    if (existing.title === title) return current;
    return current.map((tab) => (tab.id === note.id ? {...tab, title} : tab));
  }
  return [...current, {id: note.id, title}];
}
