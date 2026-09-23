import {useCallback, useEffect, useState} from 'react';
import {
  DraftFlashcards,
  ExplainSelection,
  GenerateNoteSummary,
  GetNoteSummary,
  SelectedChatModel,
  SummarizeSelection,
  UpdateNoteSummary,
} from '../../wailsjs/go/main/App';
import {onWailsEvent} from '../lib/wailsEvents';
import {CHAT_MODEL_EVENT} from '../lib/chatModel';
import {aiMarkdownBox, aiPanel, aiPanelActions, aiPanelBody, aiPanelHeader, primaryButton, secondaryButton, studyTabActive, studyTabBase} from './classes';
import {MarkdownView} from './MarkdownView';
import {ModelPicker} from './ModelPicker';
import {SideChat} from './SideChat';

type AIPanelTab = 'study' | 'chat';

type SummaryState = {
  markdown: string;
  stale: boolean;
};

type AIPanelProps = {
  noteId: number;
  open: boolean;
  ollamaReady: boolean;
  selection?: string;
  noteBody?: string;
  initialTab?: AIPanelTab;
  onClose: () => void;
  onQuizStarted?: (quiz?: unknown) => void;
};

type ProgressPayload = {
  phase?: string;
  status?: string;
};

const phaseLabels: Record<string, string> = {
  generate_summary: 'Generating summary…',
  summarize_selection: 'Summarizing selection…',
  explain_selection: 'Explaining selection…',
  draft_flashcards: 'Drafting flashcards…',
};

export function AIPanel({noteId, open, ollamaReady, selection = '', noteBody = '', initialTab = 'study', onClose, onQuizStarted}: AIPanelProps) {
  const [activeTab, setActiveTab] = useState<AIPanelTab>(initialTab);
  const [summary, setSummary] = useState<SummaryState>({markdown: '', stale: false});
  const [modelID, setModelID] = useState('gemma3:4b');
  const [busy, setBusy] = useState(false);
  const [progressText, setProgressText] = useState('');
  const [selectionMessage, setSelectionMessage] = useState('');
  const [errorText, setErrorText] = useState('');
  const [artifactMarkdown, setArtifactMarkdown] = useState('');
  const [editing, setEditing] = useState(false);
  const [editDraft, setEditDraft] = useState('');

  const loadSummary = useCallback(async () => {
    if (!open || noteId <= 0) return;
    try {
      const raw = await GetNoteSummary(noteId);
      setSummary(normalizeSummary(raw));
    } catch {
      setSummary({markdown: '', stale: false});
    }
  }, [noteId, open]);

  useEffect(() => {
    if (!open) return;
    setActiveTab(initialTab);
  }, [initialTab, open, noteId]);

  useEffect(() => {
    if (!open) return;
    void SelectedChatModel().then((model) => {
      if (model) setModelID(model);
    }).catch(() => {});
    void loadSummary();
  }, [loadSummary, open, noteId]);

  useEffect(() => {
    function onChanged(event: Event) {
      const id = String((event as CustomEvent<string>).detail ?? '');
      if (id) setModelID(id);
    }
    window.addEventListener(CHAT_MODEL_EVENT, onChanged);
    return () => window.removeEventListener(CHAT_MODEL_EVENT, onChanged);
  }, []);

  useEffect(() => {
    if (!open) return;
    const unsubscribe = onWailsEvent<ProgressPayload>('ai:progress', (payload) => {
      if (!payload?.phase || !payload?.status) return;
      if (payload.status === 'started') {
        setProgressText(phaseLabels[payload.phase] ?? 'Working…');
        return;
      }
      if (payload.status === 'done' || payload.status === 'error') {
        setProgressText('');
      }
    });
    return unsubscribe;
  }, [open]);

  useEffect(() => {
    if (!open) {
      setEditing(false);
      setSelectionMessage('');
      setErrorText('');
      setArtifactMarkdown('');
      setProgressText('');
      setBusy(false);
    }
  }, [open]);

  if (!open) return null;

  const trimmedSelection = selection.trim();
  const generationDisabled = !ollamaReady || busy;
  const editDisabled = busy;

  async function handleGenerate() {
    if (generationDisabled) return;
    setBusy(true);
    setErrorText('');
    setProgressText('Generating summary…');
    try {
      const raw = await GenerateNoteSummary(noteId, modelID);
      setSummary(normalizeSummary(raw));
      setEditing(false);
    } catch (err) {
      setErrorText(err instanceof Error ? err.message : 'Could not generate summary.');
    } finally {
      setBusy(false);
      setProgressText('');
    }
  }

  async function handleSaveSummary() {
    if (editDisabled) return;
    setBusy(true);
    setErrorText('');
    try {
      const raw = await UpdateNoteSummary(noteId, editDraft);
      setSummary(normalizeSummary(raw));
      setEditing(false);
    } catch (err) {
      setErrorText(err instanceof Error ? err.message : 'Could not save summary.');
    } finally {
      setBusy(false);
    }
  }

  async function runSelectionAction(
    action: 'summarize' | 'explain' | 'flashcards',
    runner: () => Promise<{Markdown?: string; markdown?: string}>,
  ) {
    if (!ollamaReady) return;
    if (action !== 'flashcards' && !trimmedSelection) {
      setSelectionMessage('Select text in the note to use selection actions.');
      return;
    }
    const draftSource = trimmedSelection || noteBody.trim();
    if (action === 'flashcards' && !draftSource) {
      setSelectionMessage('Select text in the note, or add note body, to draft flashcards.');
      return;
    }
    setSelectionMessage('');
    setErrorText('');
    setBusy(true);
    try {
      const raw = await runner();
      setArtifactMarkdown(normalizeArtifact(raw));
    } catch (err) {
      setErrorText(err instanceof Error ? err.message : 'Could not complete the study action.');
    } finally {
      setBusy(false);
    }
  }

  return (
    <aside className={aiPanel} role="complementary" aria-label="AI study panel">
      <div className={aiPanelHeader}>
        <h2 className="m-0 min-w-0 truncate text-[0.9375rem] font-semibold text-[var(--text)]">
          {activeTab === 'chat' ? 'Ask AI about this note' : 'Study with AI'}
        </h2>
        <div className="flex shrink-0 items-center gap-2">
          <ModelPicker />
          <button
            className={secondaryButton}
            type="button"
            aria-label="Close AI panel"
            onClick={onClose}
          >
            Close
          </button>
        </div>
      </div>

      <div className="flex shrink-0 flex-wrap gap-4 border-b border-[var(--border)] px-4 pt-2" role="tablist" aria-label="AI panel views">
        <button
          className={`${studyTabBase} ${activeTab === 'study' ? studyTabActive : ''}`}
          role="tab"
          type="button"
          aria-selected={activeTab === 'study'}
          onClick={() => setActiveTab('study')}
        >
          Study
        </button>
        <button
          className={`${studyTabBase} ${activeTab === 'chat' ? studyTabActive : ''}`}
          role="tab"
          type="button"
          aria-selected={activeTab === 'chat'}
          onClick={() => setActiveTab('chat')}
        >
          Chat
        </button>
      </div>

      <div className={aiPanelBody}>
        {activeTab === 'chat' ? (
          <SideChat
            noteId={noteId}
            open={open}
            ollamaReady={ollamaReady}
            selection={selection}
            noteBody={noteBody}
            onQuizStarted={onQuizStarted}
          />
        ) : (
          <>
            {!ollamaReady ? (
              <p className="m-0 text-[0.8125rem] leading-snug text-[var(--text-secondary)]">
                Local AI is not ready. Notes, flashcards, and the rest of Logbook still work.
              </p>
            ) : null}

            {progressText || busy ? (
              <div className="flex items-center gap-2 text-[0.8125rem] text-[var(--text-secondary)]" aria-live="polite">
                <span className="h-4 w-4 animate-spin rounded-full border-2 border-[var(--border)] border-t-[var(--warning)]" />
                <span>{progressText || 'Working…'}</span>
              </div>
            ) : null}

            {errorText ? (
              <p className="m-0 text-[0.8125rem] text-[var(--danger)]" role="alert">{errorText}</p>
            ) : null}

            <section aria-label="Note summary">
          <div className="mb-2 flex flex-wrap items-center gap-2">
            <h3 className="m-0 text-[0.8125rem] font-semibold uppercase tracking-[0.06em] text-[var(--text-secondary)]">Summary</h3>
            {summary.stale ? (
              <span className="rounded-[4px] border border-[var(--warning)]/40 bg-[var(--elevated)] px-2 py-0.5 text-[0.6875rem] font-semibold uppercase tracking-[0.06em] text-[var(--warning)]">
                Stale
              </span>
            ) : null}
          </div>

          {editing ? (
            <div className="flex flex-col gap-2">
              <textarea
                className="min-h-[120px] w-full resize-y rounded-[6px] border border-[var(--border)] bg-[var(--elevated)] p-2 text-[0.8125rem] text-[var(--text)] outline-none focus:border-[var(--warning)]"
                aria-label="Edit summary"
                value={editDraft}
                onChange={(event) => setEditDraft(event.target.value)}
              />
              <div className="flex flex-wrap gap-2">
                <button className={primaryButton} type="button" disabled={editDisabled} onClick={() => { void handleSaveSummary(); }}>
                  Save summary
                </button>
                <button className={secondaryButton} type="button" onClick={() => setEditing(false)}>Cancel</button>
              </div>
            </div>
          ) : summary.markdown ? (
            <div className={aiMarkdownBox}>
              <MarkdownView markdown={summary.markdown} />
            </div>
          ) : (
            <p className="m-0 text-[0.8125rem] italic text-[var(--text-muted)]">No summary yet.</p>
          )}

          <div className={`${aiPanelActions} mt-3`}>
            {summary.markdown ? (
              <>
                <button className={secondaryButton} type="button" disabled={generationDisabled} onClick={() => { void handleGenerate(); }}>
                  Regenerate summary
                </button>
                <button
                  className={secondaryButton}
                  type="button"
                  disabled={editDisabled}
                  onClick={() => {
                    setEditDraft(summary.markdown);
                    setEditing(true);
                  }}
                >
                  Edit summary
                </button>
              </>
            ) : (
              <button className={primaryButton} type="button" disabled={generationDisabled} onClick={() => { void handleGenerate(); }}>
                Generate summary
              </button>
            )}
          </div>
        </section>

        <section aria-label="Study actions">
          <h3 className="m-0 mb-2 text-[0.8125rem] font-semibold uppercase tracking-[0.06em] text-[var(--text-secondary)]">Study actions</h3>
          {selectionMessage ? (
            <p className="m-0 mb-2 text-[0.8125rem] text-[var(--text-secondary)]">{selectionMessage}</p>
          ) : null}
          <div className={aiPanelActions}>
            <button
              className={secondaryButton}
              type="button"
              disabled={generationDisabled}
              onClick={() => {
                void runSelectionAction('summarize', () => SummarizeSelection(noteId, modelID, trimmedSelection));
              }}
            >
              Summarize selection
            </button>
            <button
              className={secondaryButton}
              type="button"
              disabled={generationDisabled}
              onClick={() => {
                void runSelectionAction('explain', () => ExplainSelection(noteId, modelID, trimmedSelection));
              }}
            >
              Explain selection
            </button>
            <button
              className={secondaryButton}
              type="button"
              disabled={generationDisabled}
              onClick={() => {
                void runSelectionAction('flashcards', () => DraftFlashcards(noteId, modelID, trimmedSelection || noteBody.trim()));
              }}
            >
              Draft flashcards
            </button>
          </div>
          {artifactMarkdown ? (
            <div className={`${aiMarkdownBox} mt-3`}>
              <MarkdownView markdown={artifactMarkdown} />
            </div>
          ) : null}
        </section>
          </>
        )}
      </div>
    </aside>
  );
}

function normalizeSummary(raw: {
  NoteID?: number;
  noteID?: number;
  Markdown?: string;
  markdown?: string;
  Stale?: boolean;
  stale?: boolean;
}): SummaryState {
  return {
    markdown: raw.Markdown ?? raw.markdown ?? '',
    stale: Boolean(raw.Stale ?? raw.stale),
  };
}

function normalizeArtifact(raw: {
  Markdown?: string;
  markdown?: string;
}): string {
  return raw.Markdown ?? raw.markdown ?? '';
}
