import {useEffect, useId, useRef, useState} from 'react';
import {
  CreateFlashcard,
  DraftNoteSummary,
  ExplainSelection,
  SaveNoteSummary,
  SaveSelectionSummary,
  SelectedChatModel,
  SummarizeSelection,
} from '../../wailsjs/go/main/App';
import {t as translate, useT} from '../i18n';
import type {MessageKey} from '../i18n';
import {CHAT_MODEL_EVENT} from '../lib/chatModel';
import {aiErrorMessage} from '../lib/errors';
import {normalizeNoteSummary} from '../lib/noteSummary';
import {beginStudyAction, useStudyActionRunning} from '../lib/studyBusy';
import {onWailsEvent} from '../lib/wailsEvents';
import {
  clearFlashcardGenerationError,
  dismissFlashcardSuggestions,
  dismissUnreadFlashcards,
  removeFlashcardSuggestion,
  startFlashcardGeneration,
  useFlashcardGeneration,
} from './flashcardGeneration';
import type {CardSuggestion} from './flashcardGeneration';
import {MarkdownView} from './MarkdownView';
import {GenerateQuizDialog} from './quiz/GenerateQuizDialog';
import {QuizSuggestion} from './quiz/QuizSuggestion';
import type {QuizItemType} from '../lib/quiz';
import {startQuizGeneration, useAnyQuizGeneration} from './quiz/quizGeneration';
import {SideChat} from './SideChat';
import {MLBadge} from '../ml/MLBadge';
import {useENEMModel} from '../ml/useENEMModel';
import {useENEMQuizStart} from '../ml/useENEMQuizStart';
import {Icon} from './ui/Icon';
import {Skeleton, TypingDots} from './ui/Skeleton';

type AIPanelTab = 'study' | 'chat';

/** Something the note screen asks the panel to run as it opens. */
export type AIPanelRequest = {
  action: 'study' | 'chat' | 'summarize-selection' | 'flashcards' | 'quiz' | 'enem-quiz';
  /** For `quiz`: the type of question to write. */
  quizType?: QuizItemType;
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
  kind: 'summarize' | 'explain';
  title: string;
  markdown: string;
};

/** What the panel says while the model works, by phase; read when needed so it follows the language. */
function phaseLabel(phase: string): string | undefined {
  const labels: Record<string, MessageKey> = {
    generate_summary: 'chat.panelWriting',
    summarize_selection: 'chat.panelSummarizing',
    explain_selection: 'chat.panelExplaining',
    draft_flashcards: 'chat.panelSuggesting',
  };
  return labels[phase] ? translate(labels[phase]) : undefined;
}

function message(err: unknown, fallback: string): string {
  return aiErrorMessage(err, fallback);
}

/**
 * The AI panel of a note, 400px over the sheet. Study holds what the model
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
  const t = useT();
  const [activeTab, setActiveTab] = useState<AIPanelTab>(initialTab);
  const [busy, setBusy] = useState(false);
  const [generating, setGenerating] = useState(false);
  const [progressText, setProgressText] = useState('');
  const [hint, setHint] = useState('');
  const [errorText, setErrorText] = useState('');
  const {installed: enemInstalled} = useENEMModel();
  const enemQuiz = useENEMQuizStart(() => generateQuiz('enem'), setErrorText);
  const closeENEMQuiz = enemQuiz.close;
  const [draft, setDraft] = useState<SummaryDraft | null>(null);
  const [editingDraft, setEditingDraft] = useState(false);
  const [savedNotice, setSavedNotice] = useState('');
  const [selectionResult, setSelectionResult] = useState<SelectionResult | null>(null);
  const [editingSelection, setEditingSelection] = useState(false);
  /** Set while the quiz type is being chosen: the selected text to quiz on, or '' for the whole note. */
  const [quizSource, setQuizSource] = useState<string | null>(null);
  const panelRef = useRef<HTMLElement>(null);
  // Counts the model runs: a reply from any run but the latest is dropped.
  const runSeq = useRef(0);
  // The saved model is read from the backend: actions wait for that read.
  const modelIDRef = useRef('gemma3:4b');
  const modelLoading = useRef<Promise<void>>(Promise.resolve());
  const handledRequest = useRef(0);
  const tabsId = useId();

  // What the model wrote belongs to one note: none of it follows to the next.
  // Closing the panel keeps it, and a run still going finishes into it.
  // Suggested flashcards live in flashcardGeneration, so they also survive
  // another note opening, or the note screen closing, while they are written.
  useEffect(() => {
    runSeq.current += 1;
    setDraft(null);
    setEditingDraft(false);
    setSavedNotice('');
    setSelectionResult(null);
    setEditingSelection(false);
    setHint('');
    setErrorText('');
    setProgressText('');
    setBusy(false);
    setGenerating(false);
    setQuizSource(null);
    closeENEMQuiz();
  }, [noteId]);

  useEffect(() => {
    if (!open) return;
    setActiveTab(initialTab);
  }, [initialTab, open, noteId]);

  useEffect(() => {
    if (!open || noteId <= 0) return;
    modelLoading.current = SelectedChatModel()
      .then((model) => {
        if (model) modelIDRef.current = model;
      })
      .catch(() => {});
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
      setProgressText(
        payload.status === 'started' ? (phaseLabel(payload.phase) ?? translate('chat.panelWorking')) : '',
      );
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
  const cards = useFlashcardGeneration(noteId);
  const suggestions = cards.suggestions;
  const unreadCards = cards.unread;
  const shownError = errorText || cards.error;
  const writingQuiz = useAnyQuizGeneration();
  const studyRunning = useStudyActionRunning();

  useEffect(() => {
    if (!generating) return;
    return beginStudyAction();
  }, [generating]);

  // The ai:progress that ends a draft can arrive while the panel is closed.
  useEffect(() => {
    if (!cards.running && !busy) setProgressText('');
  }, [cards.running]);

  const generationBusy = !ollamaReady || busy || writingQuiz || studyRunning || cards.running;
  const generationDisabled = generationBusy || enemQuiz.checking;

  /** The quiz is written in the background; its preview shows up below. */
  function generateQuiz(kind: 'general' | 'enem', type?: QuizItemType, source?: string) {
    if (generationBusy) return;
    setHint('');
    setSavedNotice('');
    void startQuizGeneration(noteId, kind, type, source);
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
    setGenerating(true);
    setHint('');
    setErrorText('');
    clearFlashcardGenerationError(noteId);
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
        setGenerating(false);
        setProgressText('');
      }
    }
  }

  function summarizeNote() {
    void run(
      phaseLabel('generate_summary') ?? '',
      translate('chat.summaryFailed'),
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
      setHint(translate('chat.selectForActions'));
      return;
    }
    const summarize = kind === 'summarize';
    void run(
      (summarize ? phaseLabel('summarize_selection') : phaseLabel('explain_selection')) ?? '',
      translate('chat.studyActionFailed'),
      (model) =>
        summarize
          ? SummarizeSelection(noteId, model, trimmedSelection)
          : ExplainSelection(noteId, model, trimmedSelection),
      (raw) => {
        setSelectionResult({
          kind,
          title: summarize ? translate('chat.selectionSummary') : translate('chat.explanation'),
          markdown: raw?.Markdown ?? '',
        });
        setEditingSelection(false);
      },
    );
  }

  function suggestFlashcards() {
    if (!ollamaReady) return;
    const source = trimmedSelection || noteBody.trim();
    if (!source) {
      setHint(translate('chat.selectForSuggestions'));
      return;
    }
    if (generationDisabled) return;
    setHint('');
    setErrorText('');
    setSavedNotice('');
    void startFlashcardGeneration(
      noteId,
      async () => {
        await modelLoading.current;
        return modelIDRef.current;
      },
      source,
    );
  }

  // The selection toolbar opens the panel with something to do.
  useEffect(() => {
    if (!open || !request || request.nonce === handledRequest.current) return;
    handledRequest.current = request.nonce;
    setActiveTab(request.action === 'chat' ? 'chat' : 'study');
    if (request.action === 'summarize-selection') selectionAction('summarize');
    if (request.action === 'flashcards') suggestFlashcards();
    if (request.action === 'quiz') generateQuiz('general', request.quizType);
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
      setSavedNotice(translate('chat.savedInSummaries'));
      onSummarySaved?.();
    } catch (err) {
      setErrorText(message(err, translate('chat.saveSummaryFailed')));
    } finally {
      setBusy(false);
    }
  }

  async function saveSelectionSummary() {
    if (!selectionResult || selectionResult.kind !== 'summarize' || busy || !selectionResult.markdown.trim()) return;
    setBusy(true);
    setErrorText('');
    try {
      await SaveSelectionSummary(noteId, selectionResult.markdown);
      setSelectionResult(null);
      setEditingSelection(false);
      setSavedNotice(translate('chat.savedInSummaries'));
      onSummarySaved?.();
    } catch (err) {
      setErrorText(message(err, translate('chat.saveSummaryFailed')));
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
      removeFlashcardSuggestion(noteId, card.key);
      onFlashcardKept?.();
    } catch (err) {
      setErrorText(message(err, translate('chat.keepCardFailed')));
    } finally {
      setBusy(false);
    }
  }

  async function keepAllCards() {
    if (busy || suggestions.length === 0) return;
    setBusy(true);
    setErrorText('');
    let kept = 0;
    try {
      for (const card of suggestions) {
        await CreateFlashcard(noteId, card.front, card.back);
        kept += 1;
        removeFlashcardSuggestion(noteId, card.key);
      }
    } catch (err) {
      setErrorText(message(err, translate('chat.keepCardFailed')));
    } finally {
      if (kept > 0) onFlashcardKept?.();
      setBusy(false);
    }
  }

  if (!open) return null;

  return (
    <aside
      className="lb-panel"
      ref={panelRef}
      role="complementary"
      aria-label={t('chat.studyWithAi')}
      onKeyDown={(event) => {
        if (event.key !== 'Escape') return;
        // An open menu or dialog inside the panel takes the first Esc.
        if (
          quizSource !== null ||
          enemQuiz.open ||
          panelRef.current?.querySelector('[aria-haspopup][aria-expanded="true"]')
        )
          return;
        onClose();
      }}
    >
      <div className="lb-pt">
        <div
          className="lb-vt"
          role="tablist"
          aria-label={t('chat.panel')}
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
            {t('chat.tabStudy')}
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
            {t('chat.tabChat')}
          </button>
        </div>
        <button
          className="lb-ib"
          type="button"
          aria-label={t('chat.closePanel')}
          title={t('chat.close')}
          onClick={onClose}
        >
          <Icon name="close" small />
        </button>
      </div>

      {activeTab === 'study' ? (
        <div className="lb-pb lb-arrive">
          {!ollamaReady ? <p className="lb-lbl">{t('chat.localNotReady')}</p> : null}

          {shownError ? (
            <p className="lb-alert" role="alert">
              {shownError}
            </p>
          ) : null}

          {savedNotice ? (
            <p className="lb-lbl" role="status">
              {savedNotice}
            </p>
          ) : null}

          <section className="lb-ps" aria-labelledby={`${tabsId}-act`}>
            <h2 id={`${tabsId}-act`}>{t('chat.studyActionsTitle')}</h2>
            {hint ? <p className="lb-lbl">{hint}</p> : null}
            <div className="lb-pa">
              <button type="button" disabled={generationDisabled} onClick={summarizeNote}>
                <Icon name="lines" small />
                {t('chat.summarizeNote')}
              </button>
              <button type="button" disabled={generationDisabled} onClick={() => selectionAction('summarize')}>
                <Icon name="lines" small />
                {t('chat.summarizeSelection')}
              </button>
              <button type="button" disabled={generationDisabled} onClick={() => selectionAction('explain')}>
                <Icon name="bookOpen" small />
                {t('chat.explainSelection')}
              </button>
              <button type="button" disabled={generationDisabled} onClick={suggestFlashcards}>
                <Icon name="study" small />
                {t('chat.generateFlashcards')}
              </button>
              <button type="button" disabled={generationDisabled} onClick={() => setQuizSource('')}>
                <Icon name="quiz" small />
                {t('chat.generateQuiz')}
              </button>
              {enemInstalled ? (
                <button type="button" disabled={generationDisabled} onClick={() => void enemQuiz.start()}>
                  <Icon name="quiz" small />
                  {t('chat.generateEnemQuiz')}
                  <MLBadge />
                </button>
              ) : null}
            </div>
          </section>

          {progressText || busy || cards.running ? (
            <div className="lb-pgen" data-testid="ai-panel-working">
              <p className="lb-pwork" role="status">
                <TypingDots />
                {progressText || (cards.running ? phaseLabel('draft_flashcards') : t('chat.panelWorking'))}
              </p>
              {/* Only the model writes text; saving has nothing to draw. */}
              {progressText || cards.running ? <Skeleton lines={4} /> : null}
            </div>
          ) : null}

          <QuizSuggestion
            noteId={noteId}
            onStarted={onQuizStarted}
            onSaved={() => {
              setSavedNotice(translate('quiz.savedInQuizzes'));
              onQuizSaved?.();
            }}
          />

          {draft ? (
            <section className="lb-ps" aria-labelledby={`${tabsId}-sum`}>
              <div className="lb-psh">
                <h2 id={`${tabsId}-sum`}>{t('chat.summary')}</h2>
                <span className="lb-lbl">{t('chat.notSavedYet')}</span>
              </div>
              {editingDraft ? (
                <textarea
                  className="lb-in"
                  aria-label={t('chat.summaryDraft')}
                  rows={8}
                  value={draft.markdown}
                  onChange={(event) => setDraft({...draft, markdown: event.target.value})}
                />
              ) : (
                <div className="lb-pmd">
                  <MarkdownView markdown={draft.markdown} />
                </div>
              )}
              <div className="lb-sca">
                <button
                  className="lb-ib"
                  type="button"
                  aria-label={t('chat.editSummary')}
                  title={t('chat.editSummary')}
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
                  {t('chat.dismiss')}
                </button>
                <button
                  className="lb-btn p"
                  type="button"
                  disabled={busy || !draft.markdown.trim()}
                  onClick={() => void saveDraft()}
                >
                  <Icon name="check" small />
                  {t('chat.save')}
                </button>
              </div>
            </section>
          ) : null}

          {selectionResult ? (
            <section className="lb-ps" aria-labelledby={`${tabsId}-sel`}>
              <div className="lb-psh">
                <h2 id={`${tabsId}-sel`}>{selectionResult.title}</h2>
                <span className="lb-lbl">
                  {selectionResult.kind === 'summarize' ? t('chat.notSavedYet') : t('chat.notSaved')}
                </span>
              </div>
              {selectionResult.kind === 'summarize' && editingSelection ? (
                <textarea
                  className="lb-in"
                  aria-label={t('chat.summaryDraft')}
                  rows={8}
                  value={selectionResult.markdown}
                  onChange={(event) => setSelectionResult({...selectionResult, markdown: event.target.value})}
                />
              ) : (
                <div className="lb-pmd">
                  <MarkdownView markdown={selectionResult.markdown} />
                </div>
              )}
              <div className="lb-sca">
                {selectionResult.kind === 'summarize' ? (
                  <button
                    className="lb-ib"
                    type="button"
                    aria-label={t('chat.editSummary')}
                    title={t('chat.editSummary')}
                    aria-pressed={editingSelection}
                    onClick={() => setEditingSelection((editing) => !editing)}
                  >
                    <Icon name="pencil" small />
                  </button>
                ) : null}
                <button
                  className="lb-btn g"
                  type="button"
                  onClick={() => {
                    setSelectionResult(null);
                    setEditingSelection(false);
                  }}
                >
                  <Icon name="close" small />
                  {t('chat.dismiss')}
                </button>
                {selectionResult.kind === 'summarize' ? (
                  <button
                    className="lb-btn p"
                    type="button"
                    disabled={busy || !selectionResult.markdown.trim()}
                    onClick={() => void saveSelectionSummary()}
                  >
                    <Icon name="check" small />
                    {t('chat.save')}
                  </button>
                ) : null}
              </div>
            </section>
          ) : null}

          {suggestions.length > 0 || unreadCards ? (
            <section className="lb-ps" aria-labelledby={`${tabsId}-sug`}>
              <div className="lb-psh">
                <h2 id={`${tabsId}-sug`}>{t('chat.suggestedFlashcards')}</h2>
                <span className="lb-lbl">{t('chat.notSavedYet')}</span>
              </div>
              {unreadCards ? (
                <div className="lb-sc">
                  <p className="lb-lbl">{t('chat.unreadCards')}</p>
                  <div className="lb-pmd">
                    <MarkdownView markdown={unreadCards} />
                  </div>
                  <div className="lb-sca">
                    <button className="lb-btn g" type="button" onClick={() => dismissUnreadFlashcards(noteId)}>
                      <Icon name="close" small />
                      {t('chat.dismiss')}
                    </button>
                  </div>
                </div>
              ) : null}
              {suggestions.map((card) => (
                <div
                  className="lb-sc"
                  key={card.key}
                  role="group"
                  aria-label={t('chat.suggestedCard', {front: card.front})}
                >
                  <p className="lb-scq">{card.front}</p>
                  <p className="lb-lbl">{card.back}</p>
                  <div className="lb-sca">
                    <button
                      className="lb-btn g"
                      type="button"
                      disabled={busy}
                      onClick={() => removeFlashcardSuggestion(noteId, card.key)}
                    >
                      <Icon name="close" small />
                      {t('chat.dismiss')}
                    </button>
                    <button className="lb-btn" type="button" disabled={busy} onClick={() => void keepCard(card)}>
                      <Icon name="check" small />
                      {t('chat.keep')}
                    </button>
                  </div>
                </div>
              ))}
              {suggestions.length > 0 ? (
                <div className="lb-sca">
                  {suggestions.length > 1 ? (
                    <button
                      className="lb-btn g"
                      type="button"
                      disabled={busy}
                      onClick={() => dismissFlashcardSuggestions(noteId)}
                    >
                      <Icon name="close" small />
                      {t('chat.dismissAll')}
                    </button>
                  ) : null}
                  <button className="lb-btn p" type="button" disabled={busy} onClick={() => void keepAllCards()}>
                    <Icon name="check" small />
                    {t('chat.acceptAll')}
                  </button>
                </div>
              ) : null}
            </section>
          ) : null}
        </div>
      ) : null}

      {enemQuiz.dialogs}
      {quizSource !== null ? (
        <GenerateQuizDialog
          onCreate={(type) => {
            setQuizSource(null);
            setActiveTab('study');
            generateQuiz('general', type, quizSource);
          }}
          onClose={() => setQuizSource(null)}
        />
      ) : null}

      {activeTab === 'chat' ? (
        <SideChat noteId={noteId} open={open} ollamaReady={ollamaReady} selection={selection} />
      ) : null}
    </aside>
  );
}
