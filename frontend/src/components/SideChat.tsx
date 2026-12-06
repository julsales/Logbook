import {useCallback, useEffect, useRef, useState} from 'react';
import {MLBadge} from '../ml/MLBadge';
import {useStickToBottom} from '../lib/chatScroll';
import {
  ConfirmChatStudyFlashcards,
  DismissChatStudyProposal,
  ListChatMessages,
  ProposeChatAction,
  SelectedChatModel,
  StartChatAction,
  StartChatQuiz,
  StartChat,
  SteerChat,
} from '../../wailsjs/go/main/App';
import {onWailsEvent} from '../lib/wailsEvents';
import {CHAT_MODEL_EVENT} from '../lib/chatModel';
import {chatMessages} from './classes';
import {ChatModeMenu} from './ChatModeMenu';
import {t as translate, useT} from '../i18n';
import {chatModeOptions} from './chatModes';
import type {ChatMode} from './chatModes';
import {MarkdownView} from './MarkdownView';
import {ModelPicker} from './ModelPicker';
import {Icon} from './ui/Icon';
import {ChatGenerationStatus} from './ChatGenerationStatus';
import {Loading, Skeleton} from './ui/Skeleton';
import {useChatGeneration} from './useChatGeneration';

type ChatMessage = {
  id: number;
  role: 'user' | 'assistant';
  body: string;
  streaming?: boolean;
};

type TokenPayload = {
  threadId?: number;
  ThreadID?: number;
  messageId?: number;
  MessageID?: number;
  noteId?: number;
  NoteID?: number;
  jobId?: string;
  JobID?: string;
  token?: string;
  Token?: string;
};

type DonePayload = {
  threadId?: number;
  ThreadID?: number;
  messageId?: number;
  MessageID?: number;
  noteId?: number;
  NoteID?: number;
  jobId?: string;
  JobID?: string;
};

type ErrorPayload = {
  threadId?: number;
  ThreadID?: number;
  noteId?: number;
  NoteID?: number;
  jobId?: string;
  JobID?: string;
  message?: string;
  Message?: string;
};

type StudyCandidateItem = {
  front?: string;
  back?: string;
  prompt?: string;
  answer?: string;
};

type StudyCandidate = {
  kind?: string;
  items?: StudyCandidateItem[];
};

type ActionPayload = {
  id?: number;
  ID?: number;
  noteId?: number;
  NoteID?: number;
  jobId?: string;
  JobID?: string;
  kind?: string;
  Kind?: string;
  proposal?: {
    id?: number;
    ID?: number;
    noteId?: number;
    NoteID?: number;
    candidate?: StudyCandidate;
    Candidate?: StudyCandidate;
  };
  Proposal?: {
    id?: number;
    ID?: number;
    noteId?: number;
    NoteID?: number;
    candidate?: StudyCandidate;
    Candidate?: StudyCandidate;
  };
  message?: string;
  Message?: string;
  error?: boolean;
};

type ProposalState = {
  id: number;
  kind: string;
  markdown: string;
  candidate?: StudyCandidate;
};

type SideChatProps = {
  noteId: number;
  open: boolean;
  ollamaReady: boolean;
  selection?: string;
  noteBody?: string;
  /** Shows only the message box: the panel is on another tab. */
  composerOnly?: boolean;
  /** A message or a study command left the message box. */
  onSent?: () => void;
  onQuizStarted?: (quiz?: unknown) => void;
};

export function SideChat({
  noteId,
  open,
  ollamaReady,
  selection = '',
  noteBody = '',
  composerOnly = false,
  onSent,
  onQuizStarted,
}: SideChatProps) {
  const t = useT();
  const [messages, setMessages] = useState<ChatMessage[]>([]);
  const [mode, setMode] = useState<ChatMode>('ask');
  const [input, setInput] = useState('');
  const [modelID, setModelID] = useState('gemma3:4b');
  const [errorText, setErrorText] = useState('');
  const [notice, setNotice] = useState('');
  const {
    status,
    error: stopError,
    blocked,
    begin,
    started,
    failed,
    finish,
    stop,
  } = useChatGeneration(`${noteId}:${open}`);
  const [proposal, setProposal] = useState<ProposalState | null>(null);
  const [selectionMessage, setSelectionMessage] = useState('');
  const [actionBusy, setActionBusy] = useState(false);
  const [actionStatus, setActionStatus] = useState('');
  /** False while the messages of this note's chat are being read. */
  const [transcriptLoaded, setTranscriptLoaded] = useState(false);
  const pendingSeqRef = useRef(0);
  const noteIdRef = useRef(noteId);
  const loadEpochRef = useRef(0);
  const actionRequestRef = useRef(0);
  const actionJobRef = useRef('');
  const actionOutcomeRef = useRef(new Map<string, ActionPayload>());
  const {ref: messagesContainerRef, onScroll: onMessagesScroll, followNext} = useStickToBottom(messages, noteId);
  noteIdRef.current = noteId;

  const removePendingUserMessage = useCallback((pendingUserId?: number) => {
    if (pendingUserId === undefined) return;
    setMessages((current) => current.filter((message) => message.id !== pendingUserId));
  }, []);

  const loadMessages = useCallback(async () => {
    if (!open || noteId <= 0) return;
    const epoch = loadEpochRef.current;
    try {
      const raw = await ListChatMessages(noteId);
      if (loadEpochRef.current !== epoch) return;
      setMessages(normalizeMessages(raw));
      setTranscriptLoaded(true);
    } catch {
      if (loadEpochRef.current !== epoch) return;
      setTranscriptLoaded(true);
      setErrorText(translate('chat.loadHistoryFailed'));
    }
  }, [noteId, open]);

  useEffect(() => {
    actionRequestRef.current += 1;
    actionJobRef.current = '';
    actionOutcomeRef.current.clear();
    loadEpochRef.current += 1;
    setErrorText('');
    setMessages([]);
    setTranscriptLoaded(false);
    setProposal(null);
    setSelectionMessage('');
    setActionBusy(false);
    setActionStatus('');
    if (!open) return;
    let active = true;
    void SelectedChatModel()
      .then((model) => {
        if (active && model) setModelID(model);
      })
      .catch(() => {});
    void loadMessages();
    return () => {
      active = false;
      loadEpochRef.current += 1;
    };
  }, [loadMessages, open, noteId]);

  useEffect(() => {
    function onChanged(event: Event) {
      const id = String((event as CustomEvent<string>).detail ?? '');
      if (id) setModelID(id);
    }
    window.addEventListener(CHAT_MODEL_EVENT, onChanged);
    return () => window.removeEventListener(CHAT_MODEL_EVENT, onChanged);
  }, []);

  useEffect(() => {
    if (!open) {
      setInput('');
      setErrorText('');
      setProposal(null);
      setSelectionMessage('');
      setActionBusy(false);
      setActionStatus('');
      actionJobRef.current = '';
      actionOutcomeRef.current.clear();
    }
  }, [open]);

  useEffect(() => {
    if (!open) return;

    const eventNoteId = (payload: {noteId?: number; NoteID?: number}) =>
      Number(payload?.noteId ?? payload?.NoteID ?? 0);

    const unsubscribeToken = onWailsEvent<TokenPayload>('chat:token', (payload) => {
      if (eventNoteId(payload) !== noteIdRef.current) return;
      const messageId = Number(payload?.messageId ?? payload?.MessageID ?? 0);
      const token = String(payload?.token ?? payload?.Token ?? '');
      if (!messageId || !token) return;
      setMessages((current) => {
        const index = current.findIndex((message) => message.id === messageId);
        if (index >= 0) {
          // Late tokens must not append to a finished or reloaded reply.
          if (!current[index].streaming) return current;
          const next = [...current];
          next[index] = {
            ...next[index],
            body: next[index].body + token,
            streaming: true,
          };
          return next;
        }
        return [...current, {id: messageId, role: 'assistant', body: token, streaming: true}];
      });
    });

    const unsubscribeDone = onWailsEvent<DonePayload>('chat:done', (payload) => {
      if (eventNoteId(payload) !== noteIdRef.current) return;
      const messageId = Number(payload?.messageId ?? payload?.MessageID ?? 0);
      if (!messageId) return;
      const jobId = String(payload?.jobId ?? payload?.JobID ?? '');
      finish(jobId, {kind: 'done'});
      setMessages((current) =>
        current.map((message) => (message.id === messageId ? {...message, streaming: false} : message)),
      );
    });

    const unsubscribeError = onWailsEvent<ErrorPayload>('chat:error', (payload) => {
      if (eventNoteId(payload) !== noteIdRef.current) return;
      const jobId = String(payload?.jobId ?? payload?.JobID ?? '');
      finish(jobId, {
        kind: 'error',
        message: String(payload?.message ?? payload?.Message ?? '').trim() || translate('chat.chatFailed'),
      });
    });

    const applyActionDone = (payload: ActionPayload) => {
      const eventNote = Number(payload?.noteId ?? payload?.NoteID ?? 0);
      const jobID = String(payload?.jobId ?? payload?.JobID ?? '');
      if (eventNote !== noteIdRef.current || !jobID) return;
      if (actionJobRef.current && actionJobRef.current !== jobID) return;
      if (!actionJobRef.current) {
        actionOutcomeRef.current.set(jobID, payload);
        return;
      }
      actionJobRef.current = '';
      setActionBusy(false);
      setActionStatus('');
      const proposalPayload = payload.proposal ?? payload.Proposal;
      const proposal = proposalPayload ? normalizeProposal(proposalPayload) : normalizeProposal(payload);
      if (proposal) setProposal(proposal);
    };

    const unsubscribeActionDone = onWailsEvent<ActionPayload>('chat:action:done', applyActionDone);
    const unsubscribeActionError = onWailsEvent<ActionPayload>('chat:action:error', (payload) => {
      const eventNote = Number(payload?.noteId ?? payload?.NoteID ?? 0);
      const jobID = String(payload?.jobId ?? payload?.JobID ?? '');
      if (eventNote !== noteIdRef.current || !jobID) return;
      if (actionJobRef.current && actionJobRef.current !== jobID) return;
      if (!actionJobRef.current) {
        actionOutcomeRef.current.set(jobID, {...payload, error: true});
        return;
      }
      actionJobRef.current = '';
      setActionBusy(false);
      setActionStatus('');
      setErrorText(String(payload?.message ?? payload?.Message ?? '').trim() || translate('chat.chatActionFailed'));
    });

    return () => {
      unsubscribeToken();
      unsubscribeDone();
      unsubscribeError();
      unsubscribeActionDone();
      unsubscribeActionError();
    };
  }, [open, finish, removePendingUserMessage]);

  const trimmedSelection = selection.trim();
  const sendDisabled = blocked || !ollamaReady || !input.trim();
  const actionDisabled = !ollamaReady || actionBusy;

  async function handleSend() {
    const text = input.trim();
    if (!text || !ollamaReady) return;
    const studyCommand = detectStudyCommand(text);
    if (studyCommand) {
      if (actionDisabled) return;
      setInput('');
      onSent?.();
      if (studyCommand === 'flashcards') void handleDraftFlashcards();
      else void handleStartQuiz();
      return;
    }
    const pendingUserId = -++pendingSeqRef.current;
    const sentFor = noteId;
    const run = begin((outcome) => {
      if (outcome.stopped && outcome.kind !== 'done') {
        removePendingUserMessage(pendingUserId);
        if (outcome.current) {
          setInput((current) => current || text);
          setNotice(translate('chat.replyStopped'));
        }
        return;
      }
      if (outcome.kind === 'error') {
        removePendingUserMessage(pendingUserId);
        if (outcome.current) setErrorText(outcome.message ?? translate('chat.chatFailed'));
      }
      // Token events are unordered, so show the persisted transcript once a reply ends.
      if (outcome.kind === 'done' && outcome.current && noteIdRef.current === sentFor) void loadMessages();
    });
    if (!run) return;
    onSent?.();
    followNext();
    const steerJob = run.previousJobId;
    setInput('');
    setErrorText('');
    setNotice('');
    loadEpochRef.current += 1;
    setMessages((current) => [...current, {id: pendingUserId, role: 'user', body: text}]);
    try {
      const jobId = String(
        (await (steerJob
          ? SteerChat(sentFor, steerJob, modelID, mode, text, trimmedSelection)
          : StartChat(sentFor, modelID, mode, text, trimmedSelection))) ?? '',
      );
      started(run, jobId);
    } catch (err) {
      if (!failed(run)) return;
      removePendingUserMessage(pendingUserId);
      setErrorText(err instanceof Error ? err.message : translate('chat.sendFailed'));
    }
  }

  async function handleDraftFlashcards() {
    if (actionDisabled) return;
    const draftSource = trimmedSelection || noteBody.trim();
    if (!draftSource) {
      setSelectionMessage(translate('chat.selectForFlashcards'));
      return;
    }
    setSelectionMessage('');
    setErrorText('');
    setActionBusy(true);
    setActionStatus(translate('chat.generatingFlashcards'));
    const request = actionRequestRef.current;
    try {
      const jobID = String((await StartChatAction(noteId, modelID, 'draft_flashcards', draftSource)) ?? '');
      if (actionRequestRef.current !== request) return;
      if (!jobID) throw new Error(translate('chat.draftFlashcardsFailed'));
      actionJobRef.current = jobID;
      const outcome = actionOutcomeRef.current.get(jobID);
      if (outcome) {
        actionOutcomeRef.current.delete(jobID);
        actionJobRef.current = '';
        setActionBusy(false);
        setActionStatus('');
        if (outcome.error)
          setErrorText(String(outcome.message ?? outcome.Message ?? '').trim() || translate('chat.chatActionFailed'));
        else setProposal(normalizeProposal(outcome.proposal ?? outcome.Proposal ?? outcome));
      }
    } catch (err) {
      if (actionRequestRef.current === request) {
        actionJobRef.current = '';
        setActionBusy(false);
        setActionStatus('');
        setErrorText(err instanceof Error ? err.message : translate('chat.draftFlashcardsFailed'));
      }
    }
  }

  async function handleSummarizeSelection() {
    if (actionDisabled) return;
    if (!trimmedSelection) {
      setSelectionMessage(translate('chat.selectForActions'));
      return;
    }
    setSelectionMessage('');
    setErrorText('');
    setActionBusy(true);
    setActionStatus(translate('chat.summarizingSelection'));
    try {
      const raw = await ProposeChatAction(noteId, 'summarize_selection', trimmedSelection);
      setProposal(normalizeProposal(raw));
    } catch (err) {
      setErrorText(err instanceof Error ? err.message : translate('chat.summarizeFailed'));
    } finally {
      setActionBusy(false);
      setActionStatus('');
    }
  }

  async function handleExplainSelection() {
    if (actionDisabled) return;
    if (!trimmedSelection) {
      setSelectionMessage(translate('chat.selectForActions'));
      return;
    }
    setSelectionMessage('');
    setErrorText('');
    setActionBusy(true);
    setActionStatus(translate('chat.explainingSelection'));
    try {
      const raw = await ProposeChatAction(noteId, 'explain_selection', trimmedSelection);
      setProposal(normalizeProposal(raw));
    } catch (err) {
      setErrorText(err instanceof Error ? err.message : translate('chat.explainFailed'));
    } finally {
      setActionBusy(false);
      setActionStatus('');
    }
  }

  async function handleStartQuiz() {
    if (actionDisabled) return;
    setSelectionMessage('');
    setErrorText('');
    setActionBusy(true);
    setActionStatus(translate('chat.generatingQuiz'));
    const request = actionRequestRef.current;
    try {
      const jobID = String((await StartChatAction(noteId, modelID, 'start_quiz', trimmedSelection)) ?? '');
      if (actionRequestRef.current !== request) return;
      if (!jobID) throw new Error(translate('chat.startQuizFailed'));
      actionJobRef.current = jobID;
      const outcome = actionOutcomeRef.current.get(jobID);
      if (outcome) {
        actionOutcomeRef.current.delete(jobID);
        actionJobRef.current = '';
        setActionBusy(false);
        setActionStatus('');
        if (outcome.error)
          setErrorText(String(outcome.message ?? outcome.Message ?? '').trim() || translate('chat.chatActionFailed'));
        else setProposal(normalizeProposal(outcome.proposal ?? outcome.Proposal ?? outcome));
      }
    } catch (err) {
      if (actionRequestRef.current === request) {
        actionJobRef.current = '';
        setActionBusy(false);
        setActionStatus('');
        setErrorText(err instanceof Error ? err.message : translate('chat.startQuizFailed'));
      }
    }
  }

  async function handleConfirmFlashcards() {
    if (!proposal) return;
    setActionBusy(true);
    setActionStatus(translate('chat.confirmingFlashcards'));
    setErrorText('');
    try {
      await ConfirmChatStudyFlashcards(noteId, proposal.id);
      setProposal(null);
    } catch (err) {
      if (isSettledProposalError(err)) {
        setProposal(null);
        return;
      }
      setErrorText(err instanceof Error ? err.message : translate('chat.confirmFailed'));
    } finally {
      setActionBusy(false);
      setActionStatus('');
    }
  }

  async function handleDismissProposal() {
    if (actionBusy) return;
    const current = proposal;
    if (!current) return;
    if (!current.candidate || current.id <= 0) {
      setProposal(null);
      return;
    }
    setActionBusy(true);
    setErrorText('');
    const request = actionRequestRef.current;
    try {
      await DismissChatStudyProposal(noteId, current.id);
      if (actionRequestRef.current !== request) return;
      setProposal(null);
    } catch (err) {
      if (actionRequestRef.current !== request) return;
      setErrorText(err instanceof Error ? err.message : translate('chat.dismissFailed'));
    } finally {
      if (actionRequestRef.current === request) setActionBusy(false);
    }
  }

  async function handleStartTypedQuiz() {
    if (!proposal || proposal.kind !== 'start_quiz' || !proposal.candidate) return;
    setActionBusy(true);
    setActionStatus(translate('chat.startingQuiz'));
    setErrorText('');
    try {
      const quiz = await StartChatQuiz(noteId, proposal.id);
      setProposal(null);
      onQuizStarted?.(quiz);
    } catch (err) {
      if (isSettledProposalError(err)) {
        setProposal(null);
        return;
      }
      setErrorText(err instanceof Error ? err.message : translate('chat.startQuizFailed'));
    } finally {
      setActionBusy(false);
      setActionStatus('');
    }
  }

  const chatDisabledCopy = !ollamaReady ? <p className="lb-lbl">{translate('chat.localNotReady')}</p> : null;

  return (
    <>
      {composerOnly ? null : (
        <div className="lb-pchat lb-arrive">
          {chatDisabledCopy}

          {errorText || stopError ? (
            <p className="lb-lbl text-[var(--bad-text)]" role="alert">
              {errorText || stopError}
            </p>
          ) : null}

          {notice && !errorText && !stopError ? (
            <p className="lb-lbl" role="status">
              {notice}
            </p>
          ) : null}

          <div
            ref={messagesContainerRef}
            className={chatMessages}
            aria-label={t('chat.chatMessages')}
            aria-busy={status !== 'idle'}
            onScroll={onMessagesScroll}
          >
            {!transcriptLoaded && messages.length === 0 ? (
              <Loading label={t('chat.loadingConversation')} className="lb-skchat">
                <div className="lb-m u">
                  <Skeleton lines={1} />
                </div>
                <div className="lb-m a">
                  <Skeleton lines={3} />
                </div>
              </Loading>
            ) : messages.length === 0 ? (
              <p className="lb-lbl">{t('chat.emptyNote')}</p>
            ) : (
              messages.map((message) => (
                <div
                  key={message.id}
                  className={`lb-m ${message.role === 'user' ? 'u' : 'a'}`}
                  data-role={message.role}
                >
                  {message.role === 'assistant' ? <MarkdownView markdown={message.body} /> : message.body}
                </div>
              ))
            )}
            {status !== 'idle' ? (
              <ChatGenerationStatus
                stopping={status === 'stopping'}
                waiting={!messages.some((message) => message.streaming)}
                onStop={stop}
              />
            ) : null}
          </div>

          <section className="lb-pacts" aria-label={t('chat.studyActions')} aria-busy={actionBusy}>
            {actionStatus ? (
              <p className="lb-lbl" role="status" aria-live="polite">
                {actionStatus}
              </p>
            ) : null}
            {selectionMessage ? <p className="lb-lbl">{selectionMessage}</p> : null}
            <div className="lb-pactb">
              <button
                className="lb-btn"
                type="button"
                disabled={actionDisabled}
                onClick={() => {
                  void handleDraftFlashcards();
                }}
              >
                {t('chat.generateFlashcards')}
              </button>
              <button
                className="lb-btn"
                type="button"
                disabled={actionDisabled}
                onClick={() => {
                  void handleStartQuiz();
                }}
              >
                {t('chat.generateQuiz')}
              </button>
              <button
                className="lb-btn"
                type="button"
                disabled={actionDisabled}
                onClick={() => {
                  void handleSummarizeSelection();
                }}
              >
                {t('chat.summarizeSelection')}
              </button>
              <button
                className="lb-btn"
                type="button"
                disabled={actionDisabled}
                onClick={() => {
                  void handleExplainSelection();
                }}
              >
                {t('chat.explainSelection')}
              </button>
            </div>
            {proposal ? (
              <div className="lb-sc">
                <div className="lb-pmd">
                  {proposal.candidate ? (
                    <TypedProposalPreview candidate={proposal.candidate} />
                  ) : (
                    <MarkdownView markdown={proposal.markdown} />
                  )}
                </div>
                <div className="lb-sca">
                  <button
                    className="lb-btn g"
                    type="button"
                    disabled={actionBusy}
                    onClick={() => {
                      void handleDismissProposal();
                    }}
                  >
                    {t('chat.dismiss')}
                  </button>
                  {proposal.kind === 'draft_flashcards' ? (
                    <button
                      className="lb-btn"
                      type="button"
                      disabled={actionBusy}
                      onClick={() => {
                        void handleConfirmFlashcards();
                      }}
                    >
                      {t('chat.confirm')}
                    </button>
                  ) : null}
                  {proposal.kind === 'start_quiz' && proposal.candidate ? (
                    <button
                      className="lb-btn"
                      type="button"
                      disabled={actionBusy}
                      onClick={() => {
                        void handleStartTypedQuiz();
                      }}
                    >
                      {t('chat.startGeneratedQuiz')}
                    </button>
                  ) : null}
                </div>
              </div>
            ) : null}
          </section>
        </div>
      )}

      <div className="lb-pf">
        <form
          className="lb-composer"
          onSubmit={(event) => {
            event.preventDefault();
            void handleSend();
          }}
        >
          <div className="lb-cbox">
            <textarea
              rows={1}
              placeholder={t('chat.askAboutNote')}
              aria-label={t('chat.chatMessage')}
              value={input}
              disabled={!ollamaReady}
              onChange={(event) => setInput(event.target.value)}
              onKeyDown={(event) => {
                // Enter sends; Shift+Enter starts a new line.
                if (event.key === 'Enter' && !event.shiftKey && !event.repeat && !event.nativeEvent.isComposing) {
                  event.preventDefault();
                  void handleSend();
                }
              }}
            />
            <button
              className="lb-ib"
              type="submit"
              aria-label={t('chat.send')}
              title={t('chat.send')}
              disabled={sendDisabled}
            >
              <Icon name="arrowUp" small />
            </button>
          </div>
          <div className="lb-cbar">
            <ChatModeMenu options={chatModeOptions()} value={mode} disabled={!ollamaReady} onChange={setMode} />
            <ModelPicker />
          </div>
        </form>
      </div>
    </>
  );
}

function isSettledProposalError(err: unknown): boolean {
  const message = err instanceof Error ? err.message : String(err ?? '');
  return /already consumed|proposal not found/i.test(message);
}

function normalizeMessages(raw: unknown): ChatMessage[] {
  if (!Array.isArray(raw)) return [];
  return raw.map((item) => {
    const record = item as Record<string, unknown>;
    const role = String(record.Role ?? record.role ?? '');
    return {
      id: Number(record.ID ?? record.id ?? 0),
      role: role === 'assistant' ? 'assistant' : 'user',
      body: String(record.Body ?? record.body ?? ''),
    };
  });
}

type StudyCommand = 'flashcards' | 'quiz';

function detectStudyCommand(value: string): StudyCommand | null {
  const normalized = value
    .trim()
    .toLocaleLowerCase()
    .replace(/[!?.,;:]+/g, ' ')
    .replace(/\s+/g, ' ')
    .trim();

  if (/^(?:please )?(?:generate|create|make|draft)(?: (?:some|the))? flashcards$/.test(normalized)) return 'flashcards';
  if (/^(?:por favor )?(?:gere|gerar|crie|criar|faca|fazer|faça)(?: (?:os|as|um|uma))? flashcards$/.test(normalized))
    return 'flashcards';
  if (/^(?:please )?(?:generate|create|make)(?: (?:a|the))? quiz$/.test(normalized)) return 'quiz';
  if (/^(?:por favor )?(?:gere|gerar|crie|criar|faca|fazer|faça)(?: (?:o|um|uma))? quiz$/.test(normalized))
    return 'quiz';
  return null;
}

function normalizeProposal(raw: {
  ID?: number;
  id?: number;
  Kind?: string;
  kind?: string;
  Markdown?: string;
  markdown?: string;
  Candidate?: StudyCandidate;
  candidate?: StudyCandidate;
}): ProposalState {
  const candidate = raw.Candidate ?? raw.candidate;
  return {
    id: raw.ID ?? raw.id ?? 0,
    kind: String(
      raw.Kind ?? raw.kind ?? (candidate?.kind === 'quiz' ? 'start_quiz' : candidate ? 'draft_flashcards' : ''),
    ),
    markdown: raw.Markdown ?? raw.markdown ?? '',
    candidate,
  };
}

function TypedProposalPreview({candidate}: {candidate: StudyCandidate}) {
  const t = useT();
  const items = Array.isArray(candidate.items) ? candidate.items : [];
  return (
    <div className="flex flex-col gap-2">
      <p className="m-0 text-[0.75rem] font-semibold uppercase tracking-[0.06em] text-[var(--text-secondary)]">
        {candidate.kind === 'quiz' ? t('chat.quizQuestions') : t('chat.flashcards')}
      </p>
      {items.map((item, index) => (
        <div key={index} className="rounded-[4px] border border-[var(--border)] p-2 text-[0.8125rem]">
          <p className="m-0 font-medium text-[var(--text)]">{item.front ?? item.prompt ?? ''}</p>
          <p className="m-0 mt-1 text-[var(--text-secondary)]">{item.back ?? item.answer ?? ''}</p>
        </div>
      ))}
    </div>
  );
}
