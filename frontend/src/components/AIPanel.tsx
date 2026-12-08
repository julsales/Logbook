import {useEffect, useId, useRef, useState} from 'react';
import {
  CreateFlashcard,
  DraftFlashcards,
  DraftNoteSummary,
  ExplainSelection,
  GetNoteSummary,
  SaveNoteSummary,
  SelectedChatModel,
  SummarizeSelection,
} from '../../wailsjs/go/main/App';
import {CHAT_MODEL_EVENT} from '../lib/chatModel';
import {parseFlashcardDrafts} from '../lib/flashcardDrafts';
import type {FlashcardDraft} from '../lib/flashcardDrafts';
import {normalizeNoteSummary} from '../lib/noteSummary';
import {onWailsEvent} from '../lib/wailsEvents';
import {MarkdownView} from './MarkdownView';
import {QuizSuggestion} from './quiz/QuizSuggestion';
import {startQuizGeneration, useQuizGeneration} from './quiz/quizGeneration';
import {SideChat} from './SideChat';
import {Icon} from './ui/Icon';
import {Skeleton, TypingDots} from './ui/Skeleton';

type AIPanelTab = 'study' | 'chat';

/** Something the note screen asks the panel to run as it opens. */
export type AIPanelRequest = {
  action: 'study' | 'chat' | 'summarize-selection' | 'flashcards' | 'quiz' | 'enem-quiz';
  /** A new number for each request, so the same action can be asked twice. */
  nonce: number;
};

type AIPanelProps = {
  noteId: number;
  open: boolean;
  ollamaReady: boolean;
  selection?: string;
  noteBody?: string;
  initialTab?: AIPanelTab;
  request?: AIPanelRequest | null;
  onClose: () => void;
  onQuizStarted?: (quiz?: unknown) => void;
  /** A suggested quiz was saved as a quiz of the note. */
  onQuizSaved?: () => void;
  /** The draft summary was saved as the note's summary. */
  onSummarySaved?: () => void;
  /** A suggested card was kept and is now in the note's deck. */
  onFlashcardKept?: () => void;
};

type ProgressPayload = {
  phase?: string;
  status?: string;
};

type SummaryDraft = {
  markdown: string;
  sourceHash: string;
};

type SelectionResult = {
  title: string;
  markdown: string;
};

type CardSuggestion = FlashcardDraft & {key: number};

const phaseLabels: Record<string, string> = {
  generate_summary: 'Writing a summary…',
  summarize_selection: 'Summarizing the selection…',
  explain_selection: 'Explaining the selection…',
  draft_flashcards: 'Suggesting flashcards…',
};

function message(err: unknown, fallback: string): string {
  return err instanceof Error && err.message ? err.message : fallback;
}

/**
 * The AI panel of a note, 340px over the sheet. Study holds what the model
 * writes until the person decides: a summary is a draft until Save, and a
 * suggested flashcard becomes a card only with Keep, and a suggested quiz is
 * saved only with Start quiz. Chat is the note's chat.
 */
export function AIPanel({
  noteId,
  open,
  ollamaReady,
  selection = '',
  noteBody = '',
  initialTab = 'study',
  request = null,
  onClose,
  onQuizStarted,
  onQuizSaved,
  onSummarySaved,
  onFlashcardKept,
}: AIPanelProps) {
  const [activeTab, setActiveTab] = useState<AIPanelTab>(initialTab);
  const [busy, setBusy] = useState(false);
  const [progressText, setProgressText] = useState('');
  const [hint, setHint] = useState('');
  const [errorText, setErrorText] = useState('');
  const [draft, setDraft] = useState<SummaryDraft | null>(null);
  const [editingDraft, setEditingDraft] = useState(false);
  const [hasSavedSummary, setHasSavedSummary] = useState(false);
  const [savedNotice, setSavedNotice] = useState('');
  const [selectionResult, setSelectionResult] = useState<SelectionResult | null>(null);
  const [suggestions, setSuggestions] = useState<CardSuggestion[]>([]);
  const [unreadCards, setUnreadCards] = useState('');
  const panelRef = useRef<HTMLElement>(null);
  const suggestionSeq = useRef(0);
  // Counts the model runs: a reply from any run but the latest is dropped.
  const runSeq = useRef(0);
  // The saved model is read from the backend: actions wait for that read.
  const modelIDRef = useRef('gemma3:4b');
  const modelLoading = useRef<Promise<void>>(Promise.resolve());
  const handledRequest = useRef(0);
  const tabsId = useId();

  // What the model wrote belongs to one note: none of it follows to the next.
  // Closing the panel keeps it, and a run still going finishes into it.
  useEffect(() => {
    runSeq.current += 1;
    setDraft(null);
    setEditingDraft(false);
    setSavedNotice('');
    setSelectionResult(null);
    setSuggestions([]);
    setUnreadCards('');
    setHint('');
    setErrorText('');
    setProgressText('');
    setBusy(false);
  }, [noteId]);

  useEffect(() => {
    if (!open) return;
    setActiveTab(initialTab);
  }, [initialTab, open, noteId]);

  useEffect(() => {
    if (!open || noteId <= 0) return;
    let current = true;
    modelLoading.current = SelectedChatModel()
      .then((model) => {
        if (model) modelIDRef.current = model;
      })
      .catch(() => {});
    void GetNoteSummary(noteId)
      .then((raw) => {
        if (current) setHasSavedSummary(normalizeNoteSummary(raw).markdown.trim() !== '');
      })
      .catch(() => {
        if (current) setHasSavedSummary(false);
      });
    return () => {
      current = false;
    };
  }, [open, noteId]);

  useEffect(() => {
    function onChanged(event: Event) {
      const id = String((event as CustomEvent<string>).detail ?? '');
      if (id) modelIDRef.current = id;
    }
    window.addEventListener(CHAT_MODEL_EVENT, onChanged);
    return () => window.removeEventListener(CHAT_MODEL_EVENT, onChanged);
  }, []);

  useEffect(() => {
    if (!open) return;
    return onWailsEvent<ProgressPayload>('ai:progress', (payload) => {
      if (!payload?.phase || !payload?.status) return;
      setProgressText(payload.status === 'started' ? (phaseLabels[payload.phase] ?? 'Working…') : '');
    });
  }, [open]);

  // Focus moves into the panel when it opens and back when it closes.
  useEffect(() => {
    if (!open) return;
    const previous = document.activeElement as HTMLElement | null;
    // After this render, so the tab the panel was opened on is the one focused.
    const timer = window.setTimeout(() => {
      panelRef.current?.querySelector<HTMLElement>('[role="tab"][aria-selected="true"]')?.focus();
    }, 0);
    return () => {
      window.clearTimeout(timer);
      if (previous?.isConnected) previous.focus();
    };
  }, [open]);

  const trimmedSelection = selection.trim();
  const generationDisabled = !ollamaReady || busy;
  const writingQuiz = useQuizGeneration(noteId).job !== '';

  /** The quiz is written in the background; its preview shows up below. */
  function generateQuiz(kind: 'general' | 'enem') {
    if (!ollamaReady) return;
    setHint('');
    void startQuizGeneration(noteId, kind);
  }

  /** Runs one model action; a reply from a run that was replaced is dropped. */
  async function run<T>(
    label: string,
    failure: string,
    action: (model: string) => Promise<T>,
    done: (value: T) => void,
  ) {
    if (generationDisabled) return;
    const startedRun = ++runSeq.current;
    setBusy(true);
    setHint('');
    setErrorText('');
    setSavedNotice('');
    setProgressText(label);
    try {
      await modelLoading.current;
      const value = await action(modelIDRef.current);
      if (runSeq.current === startedRun) done(value);
    } catch (err) {
      if (runSeq.current === startedRun) setErrorText(message(err, failure));
    } finally {
      if (runSeq.current === startedRun) {
        setBusy(false);
        setProgressText('');
      }
    }
  }

  function summarizeNote() {
    void run(
      phaseLabels.generate_summary,
      'Could not write the summary.',
      (model) => DraftNoteSummary(noteId, model),
      (raw) => {
        const summary = normalizeNoteSummary(raw);
        setDraft({markdown: summary.markdown, sourceHash: summary.sourceHash});
        setEditingDraft(false);
      },
    );
  }

  function selectionAction(kind: 'summarize' | 'explain') {
    if (!ollamaReady) return;
    if (!trimmedSelection) {
      setHint('Select text in the note to use selection actions.');
      return;
    }
    const summarize = kind === 'summarize';
    void run(
      summarize ? phaseLabels.summarize_selection : phaseLabels.explain_selection,
      'Could not complete the study action.',
      (model) =>
        summarize
          ? SummarizeSelection(noteId, model, trimmedSelection)
          : ExplainSelection(noteId, model, trimmedSelection),
      (raw) =>
        setSelectionResult({
          title: summarize ? 'Selection summary' : 'Explanation',
          markdown: raw?.Markdown ?? '',
        }),
    );
  }

  function suggestFlashcards() {
    if (!ollamaReady) return;
    const source = trimmedSelection || noteBody.trim();
    if (!source) {
      setHint('Select text in the note, or write something in it, to get flashcards.');
      return;
    }
    void run(
      phaseLabels.draft_flashcards,
      'Could not suggest flashcards.',
      (model) => DraftFlashcards(noteId, model, source),
      (raw) => {
        const markdown = raw?.Markdown ?? '';
        const cards = parseFlashcardDrafts(markdown);
        setSuggestions(cards.map((card) => ({...card, key: ++suggestionSeq.current})));
        setUnreadCards(cards.length === 0 ? markdown : '');
      },
    );
  }

  // The selection toolbar opens the panel with something to do.
  useEffect(() => {
    if (!open || !request || request.nonce === handledRequest.current) return;
    handledRequest.current = request.nonce;
    setActiveTab(request.action === 'chat' ? 'chat' : 'study');
    if (request.action === 'summarize-selection') selectionAction('summarize');
    if (request.action === 'flashcards') suggestFlashcards();
    if (request.action === 'quiz') generateQuiz('general');
    if (request.action === 'enem-quiz') generateQuiz('enem');
    // Only a new request runs an action, not each render in between.
  }, [open, request?.nonce]);

  async function saveDraft() {
    if (!draft || busy || !draft.markdown.trim()) return;
    setBusy(true);
    setErrorText('');
    try {
      await SaveNoteSummary(noteId, draft.markdown, draft.sourceHash);
      setDraft(null);
      setEditingDraft(false);
      setHasSavedSummary(true);
      setSavedNotice('Saved. It is in the Summaries tab.');
      onSummarySaved?.();
    } catch (err) {
      setErrorText(message(err, 'Could not save the summary.'));
    } finally {
      setBusy(false);
    }
  }

  async function keepCard(card: CardSuggestion) {
    if (busy) return;
    setBusy(true);
    setErrorText('');
    try {
      await CreateFlashcard(noteId, card.front, card.back);
      setSuggestions((current) => current.filter((entry) => entry.key !== card.key));
      onFlashcardKept?.();
    } catch (err) {
      setErrorText(message(err, 'Could not keep the flashcard.'));
    } finally {
      setBusy(false);
    }
  }

  if (!open) return null;

  return (
    <aside
      className="lb-panel"
      ref={panelRef}
      role="complementary"
      aria-label="Study with AI"
      onKeyDown={(event) => {
        if (event.key !== 'Escape') return;
        // An open menu inside the panel takes the first Esc.
        if (panelRef.current?.querySelector('[aria-haspopup][aria-expanded="true"]')) return;
        onClose();
      }}
    >
      <div className="lb-pt">
        <div
          className="lb-vt"
          role="tablist"
          aria-label="AI panel"
          onKeyDown={(event) => {
            if (event.key !== 'ArrowLeft' && event.key !== 'ArrowRight') return;
            event.preventDefault();
            const next = activeTab === 'study' ? 'chat' : 'study';
            setActiveTab(next);
            document.getElementById(`${tabsId}-${next}`)?.focus();
          }}
        >
          <button
            id={`${tabsId}-study`}
            role="tab"
            type="button"
            aria-selected={activeTab === 'study'}
            tabIndex={activeTab === 'study' ? 0 : -1}
            onClick={() => setActiveTab('study')}
          >
            <Icon name="sparkle" small />
            Study
          </button>
          <button
            id={`${tabsId}-chat`}
            role="tab"
            type="button"
            aria-selected={activeTab === 'chat'}
            tabIndex={activeTab === 'chat' ? 0 : -1}
            onClick={() => setActiveTab('chat')}
          >
            <Icon name="chat" small />
            Chat
          </button>
        </div>
        <button className="lb-ib" type="button" aria-label="Close AI panel" title="Close" onClick={onClose}>
          <Icon name="close" small />
        </button>
      </div>

      {activeTab === 'study' ? (
        <div className="lb-pb lb-arrive">
          {!ollamaReady ? (
            <p className="lb-lbl">Local AI is not ready. Notes, flashcards, and the rest of Logbook still work.</p>
          ) : null}

          {progressText || busy ? (
            <div className="lb-pgen" data-testid="ai-panel-working">
              <p className="lb-pwork" role="status">
                <TypingDots />
                {progressText || 'Working…'}
              </p>
              {/* Only the model writes text; saving has nothing to draw. */}
              {progressText ? <Skeleton lines={4} /> : null}
            </div>
          ) : null}

          {errorText ? (
            <p className="lb-alert" role="alert">
              {errorText}
            </p>
          ) : null}

          {savedNotice ? (
            <p className="lb-lbl" role="status">
              {savedNotice}
            </p>
          ) : null}

          {draft ? (
            <section className="lb-ps" aria-labelledby={`${tabsId}-sum`}>
              <div className="lb-psh">
                <h2 id={`${tabsId}-sum`}>Summary</h2>
                <span className="lb-lbl">Not saved yet</span>
              </div>
              {editingDraft ? (
                <textarea
                  className="lb-in"
                  aria-label="Summary draft"
                  rows={8}
                  value={draft.markdown}
                  onChange={(event) => setDraft({...draft, markdown: event.target.value})}
                />
              ) : (
                <div className="lb-pmd">
                  <MarkdownView markdown={draft.markdown} />
                </div>
              )}
              {hasSavedSummary ? (
                <p className="lb-lbl">A note keeps one summary: saving replaces the one in the Summaries tab.</p>
              ) : null}
              <div className="lb-sca">
                <button
                  className="lb-ib"
                  type="button"
                  aria-label="Edit summary"
                  title="Edit summary"
                  aria-pressed={editingDraft}
                  onClick={() => setEditingDraft((editing) => !editing)}
                >
                  <Icon name="pencil" small />
                </button>
                <button
                  className="lb-btn g"
                  type="button"
                  onClick={() => {
                    setDraft(null);
                    setEditingDraft(false);
                  }}
                >
                  <Icon name="close" small />
                  Dismiss
                </button>
                <button
                  className="lb-btn"
                  type="button"
                  disabled={busy || !draft.markdown.trim()}
                  onClick={() => void saveDraft()}
                >
                  <Icon name="check" small />
                  Save
                </button>
              </div>
            </section>
          ) : null}

          <section className="lb-ps" aria-labelledby={`${tabsId}-act`}>
            <h2 id={`${tabsId}-act`}>Study actions</h2>
            {hint ? <p className="lb-lbl">{hint}</p> : null}
            <div className="lb-pa">
              <button type="button" disabled={generationDisabled} onClick={summarizeNote}>
                <Icon name="lines" small />
                Summarize note
              </button>
              <button type="button" disabled={generationDisabled} onClick={() => selectionAction('summarize')}>
                <Icon name="lines" small />
                Summarize selection
              </button>
              <button type="button" disabled={generationDisabled} onClick={() => selectionAction('explain')}>
                <Icon name="bookOpen" small />
                Explain selection
              </button>
              <button type="button" disabled={generationDisabled} onClick={suggestFlashcards}>
                <Icon name="study" small />
                Generate flashcards
              </button>
              <button type="button" disabled={!ollamaReady || writingQuiz} onClick={() => generateQuiz('general')}>
                <Icon name="quiz" small />
                Generate quiz
              </button>
            </div>
          </section>

          <QuizSuggestion noteId={noteId} onStarted={onQuizStarted} onSaved={onQuizSaved} />

          {selectionResult ? (
            <section className="lb-ps" aria-labelledby={`${tabsId}-sel`}>
              <div className="lb-psh">
                <h2 id={`${tabsId}-sel`}>{selectionResult.title}</h2>
                <span className="lb-lbl">Not saved</span>
              </div>
              <div className="lb-pmd">
                <MarkdownView markdown={selectionResult.markdown} />
              </div>
              <div className="lb-sca">
                <button className="lb-btn g" type="button" onClick={() => setSelectionResult(null)}>
                  <Icon name="close" small />
                  Dismiss
                </button>
              </div>
            </section>
          ) : null}

          {suggestions.length > 0 || unreadCards ? (
            <section className="lb-ps" aria-labelledby={`${tabsId}-sug`}>
              <div className="lb-psh">
                <h2 id={`${tabsId}-sug`}>Suggested flashcards</h2>
                <span className="lb-lbl">Not saved yet</span>
              </div>
              {unreadCards ? (
                <div className="lb-sc">
                  <p className="lb-lbl">The model did not write these as cards. Copy what is useful into a new card.</p>
                  <div className="lb-pmd">
                    <MarkdownView markdown={unreadCards} />
                  </div>
                  <div className="lb-sca">
                    <button className="lb-btn g" type="button" onClick={() => setUnreadCards('')}>
                      <Icon name="close" small />
                      Dismiss
                    </button>
                  </div>
                </div>
              ) : null}
              {suggestions.map((card) => (
                <div className="lb-sc" key={card.key} role="group" aria-label={`Suggested card: ${card.front}`}>
                  <p className="lb-scq">{card.front}</p>
                  <p className="lb-lbl">{card.back}</p>
                  <div className="lb-sca">
                    <button
                      className="lb-btn g"
                      type="button"
                      onClick={() => setSuggestions((current) => current.filter((entry) => entry.key !== card.key))}
                    >
                      <Icon name="close" small />
                      Dismiss
                    </button>
                    <button className="lb-btn" type="button" disabled={busy} onClick={() => void keepCard(card)}>
                      <Icon name="check" small />
                      Keep
                    </button>
                  </div>
                </div>
              ))}
            </section>
          ) : null}
        </div>
      ) : null}

      <SideChat
        noteId={noteId}
        open={open}
        ollamaReady={ollamaReady}
        selection={selection}
        noteBody={noteBody}
        composerOnly={activeTab === 'study'}
        onSent={() => setActiveTab('chat')}
        onQuizStarted={onQuizStarted}
      />
    </aside>
  );
}
