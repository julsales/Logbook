import {useEffect, useRef, useState} from 'react';
import {AttachTag, CreateNote, CreateTag, DeleteNote, DetachTag, GetNote, ListNotes, ListTagsForNote, OllamaReady, OpenDefaultWorkspace, StartImport, UpdateNoteWithHash} from '../wailsjs/go/main/App';
import {AIPanel} from './components/AIPanel';
import {GeneralChat} from './components/GeneralChat';
import {NoteEditor} from './components/NoteEditor';
import {NoteList} from './components/NoteList';
import {FirstRun} from './components/firstrun/FirstRun';
import {OllamaUpdateDialog} from './components/OllamaUpdateDialog';
import {QuizPanel} from './components/QuizPanel';
import {ReviewSession} from './components/ReviewSession';
import {Settings} from './components/Settings';
import {Sidebar} from './components/Sidebar';
import {Titlebar} from './components/Titlebar';
import {WorkspaceGate} from './components/WorkspaceGate';
import type {AppView, Note, NoteSummary, Tag, Theme} from './components/types';
import {isWritableFileStatus} from './components/types';
import {onWailsEvent} from './lib/wailsEvents';
import {WORKSPACE_ERROR, isFirstUseWorkspaceError, workspaceErrorCode} from './lib/workspaceErrors';
import {CHAT_MODEL_INSTALL_EVENT} from './lib/chatModel';
import {emitWorkspaceOpened} from './lib/workspaceEvents';
import {cachedTheme, initialTheme, loadPreferences, saveLanguage, saveTheme} from './lib/preferences';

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
  const [theme, setTheme] = useState<Theme>(cachedTheme);
  const [language, setLanguage] = useState('en');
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
  const [noteListOpen, setNoteListOpen] = useState(true);
  const [openTabs, setOpenTabs] = useState<OpenNoteTab[]>([]);
  const [searchText, setSearchText] = useState('');
  const [sourceFilter, setSourceFilter] = useState('all');
  const [importProgress, setImportProgress] = useState<ImportProgressState | null>(null);
  const [bannerError, setBannerError] = useState<string | null>(null);
  const [loadingNote, setLoadingNote] = useState(false);
  const [appView, setAppView] = useState<AppView>('notes');
  const [quizNoteId, setQuizNoteId] = useState<number | null>(null);
  const [quizStart, setQuizStart] = useState<unknown>(null);
  const [ollamaReady, setOllamaReady] = useState(false);
  const [aiPanelOpen, setAiPanelOpen] = useState(false);
  const [aiPanelTab, setAiPanelTab] = useState<'study' | 'chat'>('study');
  const [editorSelection, setEditorSelection] = useState('');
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
    let active = true;
    async function boot() {
      const preferences = await loadPreferences();
      if (!active) return;
      setTheme(initialTheme(preferences));
      setLanguage(preferences.language);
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

  function changeLanguage(code: string) {
    setLanguage(code);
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
    const interval = window.setInterval(() => { void refreshOllamaStatus(); }, 5000);
    const onFocus = () => { void refreshOllamaStatus(); };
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
    const unsubscribeProgress = onWailsEvent<{current: number; currentFile: string; total: number}>('import:progress', (payload) => {
      setImportProgress({
        current: payload.current,
        currentFile: payload.currentFile,
        total: payload.total,
        visible: true,
      });
    });
    const unsubscribeDone = onWailsEvent<{imported: number}>('import:done', (payload) => {
      setBannerError(null);
      setImportProgress({
        current: payload.imported,
        currentFile: '',
        message: `Imported ${payload.imported} notes`,
        total: payload.imported,
        visible: false,
      });
      void refreshNotes();
    });
    const unsubscribeError = onWailsEvent<{message: string}>('import:error', (payload) => {
      setBannerError(payload.message || 'Import failed.');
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
      setWorkspaceName((ws as {Name?: string; name?: string}).Name ?? (ws as {name?: string}).name ?? 'Workspace');
      transitionWorkspace('open');
      setBannerError(null);
      await refreshNotes(false);
      return 'open';
    } catch (err) {
      const message = errorMessage(err, 'Could not open workspace.');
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
    } catch (err) {
      if (clearOnError) {
        setNotes([]);
      }
      const message = errorMessage(err, 'Could not load notes.');
      if (isFirstUseWorkspaceError(err)) {
        transitionWorkspace('none');
        return;
      }
      setBannerError(message);
    }
  }

  function focusAfterLeavingNoteList() {
    const title = document.querySelector<HTMLElement>('[aria-label="Note title"]');
    if (title) {
      title.focus();
      return;
    }
    const selectedTab = document.querySelector<HTMLElement>('[aria-label="Note views"] [role="tab"][aria-selected="true"]');
    if (selectedTab) {
      selectedTab.focus();
      return;
    }
    document.querySelector<HTMLElement>('[aria-label="Notes"]')?.focus();
  }

  function moveFocusOutOfNoteList() {
    const list = document.querySelector('[aria-label="Note list"]');
    const active = document.activeElement;
    if (!(list && active instanceof Node && list.contains(active))) return;
    window.setTimeout(focusAfterLeavingNoteList, 0);
  }

  function closeNoteList() {
    const list = document.querySelector('[aria-label="Note list"]');
    const active = document.activeElement;
    const insideList = !!(list && active instanceof Node && list.contains(active));
    setNoteListOpen(false);
    if (!insideList) return;
    window.setTimeout(() => {
      document.querySelector<HTMLElement>('[aria-label="Notes"]')?.focus();
    }, 0);
  }

  async function openNote(id: number, options?: {collapseList?: boolean}) {
    if (selectedNote && noteSignature(selectedNote) !== lastPersistedNote.current) {
      if (!isWritableFileStatus(selectedNote.fileStatus)) {
        setSaveState('error');
        setBannerError(`Could not switch notes: the current note file is ${selectedNote.fileStatus.replaceAll('_', ' ')}.`);
        return;
      }
      try {
        await persistNoteNow(selectedNote);
      } catch (err) {
        setBannerError(errorMessage(err, 'Could not save the previous note before switching.'));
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
      if (options?.collapseList) {
        moveFocusOutOfNoteList();
        setNoteListOpen(false);
      }
      setBannerError(isWritableFileStatus(note.fileStatus) ? null : `Note is ${note.fileStatus.replaceAll('_', ' ')}.`);
    } catch (err) {
      if (loadID !== noteLoadGen.current) return;
      setLoadingNote(false);
      setBannerError(errorMessage(err, 'Could not open note.'));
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
    setNoteListOpen(true);
  }

  async function deleteSelectedNote() {
    if (!selectedNote) return;
    const noteID = selectedNote.id;
    try {
      await DeleteNote(noteID);
      setOpenTabs((current) => current.filter((tab) => tab.id !== noteID));
      setSelectedNote(null);
      setSelectedTags([]);
      setSaveState('saved');
      setNoteListOpen(true);
      setBannerError(null);
      await refreshNotes();
    } catch (err) {
      setBannerError(errorMessage(err, 'Could not delete note.'));
    }
  }

  function removeSelectedNoteFromUI() {
    if (!selectedNote) return;
    const noteID = selectedNote.id;
    setOpenTabs((current) => current.filter((tab) => tab.id !== noteID));
    setNotes((current) => current.filter((note) => note.id !== noteID));
    setSelectedNote(null);
    setSelectedTags([]);
    setSaveState('saved');
    setNoteListOpen(true);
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

  async function createNote() {
    try {
      const created = normalizeNote(await CreateNote('Untitled', ''));
      setSelectedNote(created);
      setOpenTabs((current) => upsertOpenTab(current, created));
      setSelectedTags([]);
      setSaveState('saved');
      moveFocusOutOfNoteList();
      setNoteListOpen(false);
      setBannerError(null);
      await refreshNotes();
    } catch (err) {
      setBannerError(errorMessage(err, 'Could not create note. Open or create a workspace first.'));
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
      setBannerError(errorMessage(err, 'Could not load tags.'));
    }
  }

  async function createTagForSelected(name: string) {
    if (!selectedNote) return;
    try {
      const tag = normalizeTag(await CreateTag(name));
      await AttachTag(selectedNote.id, tag.id);
      setSelectedTags((current) => (current.some((existing) => existing.id === tag.id) ? current : [...current, tag]));
    } catch (err) {
      setBannerError(errorMessage(err, 'Could not create tag.'));
    }
  }

  async function detachTagFromSelected(tagID: number) {
    if (!selectedNote) return;
    try {
      await DetachTag(selectedNote.id, tagID);
      setSelectedTags((current) => current.filter((tag) => tag.id !== tagID));
    } catch (err) {
      setBannerError(errorMessage(err, 'Could not remove tag.'));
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
          : outcome === 'unsafe_path' ? 'unsafe' : outcome;
        const message = fileStatus === 'missing'
          ? 'Could not save: the note file is missing from the workspace.'
          : `Could not save: the note file is ${fileStatus.replaceAll('_', ' ')}.`;
        if (isCurrentNote) {
          setSelectedNote((current) => current?.id === updated.id
            ? {...current, fileStatus}
            : current);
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
          setBannerError(`An external edit was preserved as recovery snapshot ${recoverySnapshot || 'snapshot'}; your latest draft was saved.`);
        } else {
          setBannerError(null);
        }
      }
      await refreshNotes();
      return updated;
    } catch (err) {
      if (selectedNoteID.current === note.id) {
        setSaveState('error');
        setBannerError(errorMessage(err, 'Could not save note.'));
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

  const filteredNotes = notes.filter((note) => {
    if (sourceFilter !== 'all' && note.source !== sourceFilter) return false;
    if (searchText.trim() === '') return true;
    const query = searchText.toLowerCase();
    return note.title.toLowerCase().includes(query) || note.preview.toLowerCase().includes(query);
  });

  if (firstRun) {
    return (
      <FirstRun
        theme={theme}
        language={language}
        onThemeChange={changeTheme}
        onLanguageChange={changeLanguage}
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
          onCloseTab={(id) => { void closeNoteTab(id); }}
          theme={theme}
          ollamaReady={ollamaReady}
          onSelectTab={(id) => { void openNote(id, {collapseList: true}); }}
          onToggleTheme={() => changeTheme(theme === 'dark' ? 'light' : 'dark')}
        />

        <div className="lb-bd">
          <Sidebar
            activeView={appView}
            notesOpen={noteListOpen}
            onToggleNotes={() => {
              setAppView('notes');
              setNoteListOpen((open) => !open);
            }}
            onChat={() => {
              setAppView('chat');
              setNoteListOpen(false);
              setAiPanelOpen(false);
            }}
            onStudy={() => {
              setAppView('review');
              setNoteListOpen(false);
            }}
            onImports={() => { void StartImport('obsidian').catch((err) => setBannerError(errorMessage(err, 'Import failed.'))); }}
            onSettings={() => {
              setAppView('settings');
              setNoteListOpen(false);
              setAiPanelOpen(false);
            }}
          />
          <main className="lb-main">
            <ErrorBanner message={bannerError} onDismiss={() => setBannerError(null)} />
            <ImportProgress progress={importProgress} />
            {appView === 'settings' ? (
              <Settings
                ollamaReady={ollamaReady}
                theme={theme}
                workspaceLabel={workspaceState === 'open' ? workspaceName || 'Workspace' : workspaceState === 'checking' ? 'Opening workspace…' : 'No workspace open'}
                language={language}
                onToggleTheme={() => changeTheme(theme === 'dark' ? 'light' : 'dark')}
                onLanguageChange={changeLanguage}
              />
            ) : appView === 'chat' ? (
              <GeneralChat ollamaReady={ollamaReady} />
            ) : appView === 'review' ? (
              <ReviewSession
                onError={(message) => setBannerError(message)}
                onExit={() => setAppView('notes')}
              />
            ) : appView === 'quiz' && quizNoteId ? (
              <QuizPanel
                noteId={quizNoteId}
                initialQuiz={quizStart}
                onError={(message) => setBannerError(message)}
                onExit={() => {
                  setAppView('notes');
                  setQuizNoteId(null);
                  setQuizStart(null);
                }}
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
                onDelete={() => { void deleteSelectedNote(); }}
                onRemove={removeSelectedNoteFromUI}
                onDetachTag={detachTagFromSelected}
                onRecovered={recoverSelectedNote}
                onError={(message) => setBannerError(message)}
                onStartReview={() => setAppView('review')}
                onStartQuiz={() => {
                  setQuizNoteId(selectedNote.id);
                  setAppView('quiz');
                }}
                onOpenAI={() => {
                  setAiPanelTab('study');
                  setAiPanelOpen(true);
                }}
                onOpenChat={() => {
                  setAiPanelTab('chat');
                  setAiPanelOpen(true);
                }}
                onSelectionChange={setEditorSelection}
              />
            ) : (
              <EmptyReader />
            )}
            {appView === 'notes' ? (
            <NoteList
              open={noteListOpen}
              notes={filteredNotes}
              searchText={searchText}
              sourceFilter={sourceFilter}
              onClose={closeNoteList}
              onCreateNote={createNote}
              onOpenNote={(id) => { void openNote(id, {collapseList: true}); }}
              onSearchChange={setSearchText}
              onSourceFilterChange={setSourceFilter}
            />
            ) : null}
            {selectedNote && appView === 'notes' ? (
              <AIPanel
                noteId={selectedNote.id}
                open={aiPanelOpen}
                ollamaReady={ollamaReady}
                selection={editorSelection}
                noteBody={selectedNote.bodyMarkdown}
                initialTab={aiPanelTab}
                onClose={() => setAiPanelOpen(false)}
                onQuizStarted={(quiz) => {
                  setAiPanelOpen(false);
                  setQuizStart(quiz ?? null);
                  setQuizNoteId(selectedNote.id);
                  setAppView('quiz');
                }}
              />
            ) : null}
          </main>
        </div>
      </div>

      {workspaceState === 'none' && booted ? <WorkspaceGate onReady={() => void bootstrapWorkspace()} /> : null}
      <OllamaUpdateDialog />
      {workspaceState === 'error' ? (
        <div className="lb-scrim">
          <div className="lb-dlg" role="alertdialog" aria-label="Workspace error">
            <p className="m-0">{bannerError || 'Could not open workspace.'}</p>
            {workspaceErrorCode(bannerError ?? '') === WORKSPACE_ERROR.FILES_DIR_UNAVAILABLE ? (
              <p className="lb-lbl">
                Your workspace database exists, but its Markdown folder is missing or inaccessible. Choose a folder or
                restore access, then retry.
              </p>
            ) : null}
            <div className="lb-dlga">
              <button className="lb-btn p" type="button" onClick={() => void bootstrapWorkspace()}>
                Retry
              </button>
            </div>
          </div>
        </div>
      ) : null}
    </>
  );
}

function ErrorBanner({message, onDismiss}: {message: string | null; onDismiss: () => void}) {
  if (!message) return null;

  return (
    <div className="lb-banner bad" role="alert">
      <span>{message}</span>
      <button className="lb-btn g" type="button" aria-label="Dismiss error" onClick={onDismiss}>
        Dismiss
      </button>
    </div>
  );
}

function ImportProgress({progress}: {progress: ImportProgressState | null}) {
  const current = progress?.current ?? 0;
  const total = progress?.total ?? 0;
  const ratio = total > 0 ? Math.min(100, Math.round((current / total) * 100)) : 0;

  return (
    <div className={`lb-banner py-3 ${progress?.visible ? '' : 'hidden'}`} aria-live="polite">
      <span className="!flex-none whitespace-nowrap">{progress?.message ?? `Importing ${current} / ${total}`}</span>
      <div className="lb-progt">
        <span className="lb-progv" style={{width: `${ratio}%`}} />
      </div>
      <span className="lb-lbl max-w-[220px] truncate">{progress?.currentFile ?? ''}</span>
    </div>
  );
}

function errorMessage(err: unknown, fallback: string): string {
  if (err instanceof Error && err.message.trim()) return err.message;
  if (typeof err === 'string' && err.trim()) return err;
  return fallback;
}

function EmptyReader() {
  return (
    <div className="flex flex-1 flex-col items-center justify-end gap-4 px-8 pb-8 text-center text-[var(--text-muted)] sm:justify-center sm:pb-0">
      <div className="text-5xl leading-none opacity-25">◇</div>
      <p className="m-0 text-[0.9375rem] italic">Pick a subject, then click a note to read.</p>
    </div>
  );
}

function NoteLoading() {
  return (
    <div className="flex flex-1 flex-col items-center justify-center gap-3 text-[var(--text-muted)]">
      <div className="h-6 w-6 animate-spin rounded-full border-2 border-[var(--border)] border-t-[var(--warning)]" />
      <p className="m-0 text-[0.8125rem] italic">Opening note...</p>
    </div>
  );
}

export default App;

function normalizeSummary(summary: {ID?: number; Title?: string; Preview?: string; UpdatedAt?: string; Source?: string; SourcePath?: string; ContentHash?: string; FileStatus?: string; id?: number; title?: string; preview?: string; updatedAt?: string; source?: string; sourcePath?: string; contentHash?: string; fileStatus?: string}): NoteSummary {
  return {
    id: summary.ID ?? summary.id ?? 0,
    title: summary.Title ?? summary.title ?? 'Untitled',
    preview: summary.Preview ?? summary.preview ?? 'Empty note',
    updatedAt: summary.UpdatedAt ?? summary.updatedAt ?? '',
    source: summary.Source ?? summary.source ?? 'manual',
    sourcePath: summary.SourcePath ?? summary.sourcePath ?? '',
    contentHash: summary.ContentHash ?? summary.contentHash ?? '',
    fileStatus: summary.FileStatus ?? summary.fileStatus ?? 'ok',
  };
}

function normalizeNote(note: {ID?: number; Title?: string; BodyMarkdown?: string; Source?: string; SourcePath?: string; ContentHash?: string; FileStatus?: string; CreatedAt?: string; UpdatedAt?: string; id?: number; title?: string; bodyMarkdown?: string; source?: string; sourcePath?: string; contentHash?: string; fileStatus?: string; createdAt?: string; updatedAt?: string}): Note {
  return {
    id: note.ID ?? note.id ?? 0,
    title: note.Title ?? note.title ?? 'Untitled',
    bodyMarkdown: note.BodyMarkdown ?? note.bodyMarkdown ?? '',
    source: note.Source ?? note.source ?? 'manual',
    sourcePath: note.SourcePath ?? note.sourcePath ?? '',
    contentHash: note.ContentHash ?? note.contentHash ?? '',
    fileStatus: note.FileStatus ?? note.fileStatus ?? 'ok',
    createdAt: note.CreatedAt ?? note.createdAt ?? '',
    updatedAt: note.UpdatedAt ?? note.updatedAt ?? '',
  };
}

function normalizeTag(tag: {ID?: number; Name?: string; CreatedAt?: string; id?: number; name?: string; createdAt?: string}): Tag {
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
  const title = note.title || 'Untitled';
  const existing = current.find((tab) => tab.id === note.id);
  if (existing) {
    if (existing.title === title) return current;
    return current.map((tab) => (tab.id === note.id ? {...tab, title} : tab));
  }
  return [...current, {id: note.id, title}];
}
