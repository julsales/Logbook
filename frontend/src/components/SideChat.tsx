import {useCallback, useEffect, useRef, useState} from 'react';
import {useStickToBottom} from '../lib/chatScroll';
import {
  ConfirmChatFlashcards,
  ListChatMessages,
  ProposeChatAction,
  SelectedChatModel,
  StartChat,
} from '../../wailsjs/go/main/App';
import {onWailsEvent} from '../lib/wailsEvents';
import {CHAT_MODEL_EVENT} from '../lib/chatModel';
import {
  aiMarkdownBox,
  aiPanelActions,
  chatBubbleAssistant,
  chatBubbleUser,
  chatInputRow,
  chatMessages,
  chatModeRow,
  primaryButton,
  secondaryButton,
  studyTabActive,
  studyTabBase,
} from './classes';
import {MarkdownView} from './MarkdownView';

type ChatMode = 'ask' | 'explain' | 'socratic';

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

type ProposalState = {
  id: number;
  kind: string;
  markdown: string;
};

type SideChatProps = {
  noteId: number;
  open: boolean;
  ollamaReady: boolean;
  selection?: string;
  noteBody?: string;
  onQuizStarted?: (quiz?: unknown) => void;
};

const modeLabels: Record<ChatMode, string> = {
  ask: 'Ask',
  explain: 'Explain',
  socratic: 'Socratic',
};

export function SideChat({noteId, open, ollamaReady, selection = '', noteBody = '', onQuizStarted}: SideChatProps) {
  const [messages, setMessages] = useState<ChatMessage[]>([]);
  const [mode, setMode] = useState<ChatMode>('ask');
  const [input, setInput] = useState('');
  const [modelID, setModelID] = useState('gemma3:4b');
  const [errorText, setErrorText] = useState('');
  const [proposal, setProposal] = useState<ProposalState | null>(null);
  const [selectionMessage, setSelectionMessage] = useState('');
  const [actionBusy, setActionBusy] = useState(false);
  const pendingByJobRef = useRef(new Map<string, number>());
  const pendingSeqRef = useRef(0);
  const noteIdRef = useRef(noteId);
  const loadEpochRef = useRef(0);
  const failedJobsRef = useRef(new Set<string>());
  const {ref: messagesContainerRef, onScroll: onMessagesScroll, followNext} = useStickToBottom(messages, noteId);
  noteIdRef.current = noteId;

  const removePendingUserMessage = useCallback((pendingUserId?: number) => {
    if (pendingUserId === undefined) return;
    for (const [jobId, userId] of pendingByJobRef.current) {
      if (userId === pendingUserId) pendingByJobRef.current.delete(jobId);
    }
    setMessages((current) => current.filter((message) => message.id !== pendingUserId));
  }, []);

  const loadMessages = useCallback(async () => {
    if (!open || noteId <= 0) return;
    const epoch = loadEpochRef.current;
    try {
      const raw = await ListChatMessages(noteId);
      if (loadEpochRef.current !== epoch) return;
      setMessages(normalizeMessages(raw));
    } catch {
      if (loadEpochRef.current !== epoch) return;
      setErrorText('Could not load chat history.');
    }
  }, [noteId, open]);

  useEffect(() => {
    pendingByJobRef.current.clear();
    failedJobsRef.current.clear();
    loadEpochRef.current += 1;
    setErrorText('');
    setMessages([]);
    if (!open) return;
    void SelectedChatModel().then((model) => {
      if (model) setModelID(model);
    }).catch(() => {});
    void loadMessages();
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
      setMessages((current) => current.map((message) => (
        message.id === messageId ? {...message, streaming: false} : message
      )));
    });

    const unsubscribeError = onWailsEvent<ErrorPayload>('chat:error', (payload) => {
      if (eventNoteId(payload) !== noteIdRef.current) return;
      setErrorText(String(payload?.message ?? payload?.Message ?? '').trim() || 'Chat failed.');
      const jobId = String(payload?.jobId ?? payload?.JobID ?? '');
      const pendingUserId = jobId ? pendingByJobRef.current.get(jobId) : undefined;
      if (pendingUserId !== undefined) {
        removePendingUserMessage(pendingUserId);
        return;
      }
      if (jobId) failedJobsRef.current.add(jobId);
    });

    return () => {
      unsubscribeToken();
      unsubscribeDone();
      unsubscribeError();
    };
  }, [open, removePendingUserMessage]);

  const trimmedSelection = selection.trim();
  const sendDisabled = !ollamaReady || !input.trim();
  const actionDisabled = !ollamaReady || actionBusy;

  async function handleSend() {
    const text = input.trim();
    if (!text || !ollamaReady) return;
    followNext();
    const sentFor = noteId;
    setInput('');
    setErrorText('');
    loadEpochRef.current += 1;
    const pendingUserId = -(++pendingSeqRef.current);
    setMessages((current) => [...current, {id: pendingUserId, role: 'user', body: text}]);
    try {
      const jobId = String(await StartChat(sentFor, modelID, mode, text, trimmedSelection) ?? '');
      if (jobId && failedJobsRef.current.has(jobId)) {
        failedJobsRef.current.delete(jobId);
        if (noteIdRef.current === sentFor) {
          removePendingUserMessage(pendingUserId);
        }
        return;
      }
      if (jobId && noteIdRef.current === sentFor) {
        pendingByJobRef.current.set(jobId, pendingUserId);
      }
    } catch (err) {
      if (noteIdRef.current !== sentFor) return;
      removePendingUserMessage(pendingUserId);
      setErrorText(err instanceof Error ? err.message : 'Could not send message.');
    }
  }

  async function handleDraftFlashcards() {
    if (actionDisabled) return;
    const draftSource = trimmedSelection || noteBody.trim();
    if (!draftSource) {
      setSelectionMessage('Select text in the note, or add note body, to draft flashcards.');
      return;
    }
    setSelectionMessage('');
    setErrorText('');
    setActionBusy(true);
    try {
      const raw = await ProposeChatAction(noteId, 'draft_flashcards', draftSource);
      setProposal(normalizeProposal(raw));
    } catch (err) {
      setErrorText(err instanceof Error ? err.message : 'Could not draft flashcards.');
    } finally {
      setActionBusy(false);
    }
  }

  async function handleSummarizeSelection() {
    if (actionDisabled) return;
    if (!trimmedSelection) {
      setSelectionMessage('Select text in the note to use selection actions.');
      return;
    }
    setSelectionMessage('');
    setErrorText('');
    setActionBusy(true);
    try {
      const raw = await ProposeChatAction(noteId, 'summarize_selection', trimmedSelection);
      setProposal(normalizeProposal(raw));
    } catch (err) {
      setErrorText(err instanceof Error ? err.message : 'Could not summarize selection.');
    } finally {
      setActionBusy(false);
    }
  }

  async function handleExplainSelection() {
    if (actionDisabled) return;
    if (!trimmedSelection) {
      setSelectionMessage('Select text in the note to use selection actions.');
      return;
    }
    setSelectionMessage('');
    setErrorText('');
    setActionBusy(true);
    try {
      const raw = await ProposeChatAction(noteId, 'explain_selection', trimmedSelection);
      setProposal(normalizeProposal(raw));
    } catch (err) {
      setErrorText(err instanceof Error ? err.message : 'Could not explain selection.');
    } finally {
      setActionBusy(false);
    }
  }

  async function handleStartQuiz() {
    if (actionDisabled) return;
    setSelectionMessage('');
    setErrorText('');
    setActionBusy(true);
    try {
      const raw = await ProposeChatAction(noteId, 'start_quiz', trimmedSelection);
      onQuizStarted?.(raw);
    } catch (err) {
      setErrorText(err instanceof Error ? err.message : 'Could not start quiz.');
    } finally {
      setActionBusy(false);
    }
  }

  async function handleConfirmFlashcards() {
    if (!proposal) return;
    setActionBusy(true);
    setErrorText('');
    try {
      await ConfirmChatFlashcards(noteId, proposal.id);
      setProposal(null);
    } catch (err) {
      setErrorText(err instanceof Error ? err.message : 'Could not confirm flashcards.');
    } finally {
      setActionBusy(false);
    }
  }

  return (
    <div className="flex min-h-0 flex-1 flex-col gap-3">
      {!ollamaReady ? (
        <p className="m-0 text-[0.8125rem] leading-snug text-[var(--text-secondary)]">
          Local AI is not ready. Notes, flashcards, and the rest of Logbook still work.
        </p>
      ) : null}

      {errorText ? (
        <p className="m-0 text-[0.8125rem] text-[var(--danger)]" role="alert">{errorText}</p>
      ) : null}

      <div className={chatModeRow} role="group" aria-label="Chat mode">
        {(Object.keys(modeLabels) as ChatMode[]).map((chatMode) => (
          <button
            key={chatMode}
            className={`${studyTabBase} ${mode === chatMode ? studyTabActive : ''}`}
            type="button"
            aria-pressed={mode === chatMode}
            disabled={!ollamaReady}
            onClick={() => setMode(chatMode)}
          >
            {modeLabels[chatMode]}
          </button>
        ))}
      </div>

      <div ref={messagesContainerRef} className={chatMessages} aria-label="Chat messages" onScroll={onMessagesScroll}>
        {messages.length === 0 ? (
          <p className="m-0 text-[0.8125rem] italic text-[var(--text-muted)]">
            Ask a question about the note you're reading.
          </p>
        ) : (
          messages.map((message) => (
            <div
              key={message.id}
              className={message.role === 'user' ? chatBubbleUser : chatBubbleAssistant}
              data-role={message.role}
            >
              {message.role === 'assistant' ? (
                <MarkdownView markdown={message.body} />
              ) : (
                message.body
              )}
            </div>
          ))
        )}
      </div>

      <section aria-label="Chat study actions">
        {selectionMessage ? (
          <p className="m-0 mb-2 text-[0.8125rem] text-[var(--text-secondary)]">{selectionMessage}</p>
        ) : null}
        <div className={aiPanelActions}>
          <button className={secondaryButton} type="button" disabled={actionDisabled} onClick={() => { void handleSummarizeSelection(); }}>
            Summarize selection
          </button>
          <button className={secondaryButton} type="button" disabled={actionDisabled} onClick={() => { void handleExplainSelection(); }}>
            Explain selection
          </button>
          <button className={secondaryButton} type="button" disabled={actionDisabled} onClick={() => { void handleDraftFlashcards(); }}>
            Draft flashcards
          </button>
          <button className={secondaryButton} type="button" disabled={actionDisabled} onClick={() => { void handleStartQuiz(); }}>
            Start quiz
          </button>
        </div>
        {proposal ? (
          <div className="mt-3 flex flex-col gap-2">
            <div className={aiMarkdownBox}>
              <MarkdownView markdown={proposal.markdown} />
            </div>
            <div className={aiPanelActions}>
              {proposal.kind === 'draft_flashcards' ? (
                <button className={primaryButton} type="button" disabled={actionBusy} onClick={() => { void handleConfirmFlashcards(); }}>
                  Confirm
                </button>
              ) : null}
              <button className={secondaryButton} type="button" onClick={() => setProposal(null)}>
                Dismiss
              </button>
            </div>
          </div>
        ) : null}
      </section>

      <div className={chatInputRow}>
        <input
          className="min-w-[160px] flex-1 rounded-[6px] border border-[var(--border)] bg-[var(--elevated)] px-3 py-2 text-[0.8125rem] text-[var(--text)] outline-none placeholder:text-[var(--text-muted)] focus:border-[var(--warning)]"
          type="text"
          placeholder="Ask about this note…"
          aria-label="Chat message"
          value={input}
          disabled={!ollamaReady}
          onChange={(event) => setInput(event.target.value)}
          onKeyDown={(event) => {
            if (event.key === 'Enter') {
              event.preventDefault();
              void handleSend();
            }
          }}
        />
        <button className={primaryButton} type="button" disabled={sendDisabled} onClick={() => { void handleSend(); }}>
          Send
        </button>
      </div>
    </div>
  );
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

function normalizeProposal(raw: {
  ID?: number;
  id?: number;
  Kind?: string;
  kind?: string;
  Markdown?: string;
  markdown?: string;
}): ProposalState {
  return {
    id: raw.ID ?? raw.id ?? 0,
    kind: String(raw.Kind ?? raw.kind ?? ''),
    markdown: raw.Markdown ?? raw.markdown ?? '',
  };
}
