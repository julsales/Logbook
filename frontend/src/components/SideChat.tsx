import {useCallback, useEffect, useRef, useState} from 'react';
import {
  ConfirmChatFlashcards,
  ListChatMessages,
  ProposeChatAction,
  RecommendedChatModel,
  StartChat,
} from '../../wailsjs/go/main/App';
import {onWailsEvent} from '../lib/wailsEvents';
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
  token?: string;
  Token?: string;
};

type DonePayload = {
  threadId?: number;
  ThreadID?: number;
  messageId?: number;
  MessageID?: number;
};

type ErrorPayload = {
  threadId?: number;
  ThreadID?: number;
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
};

const modeLabels: Record<ChatMode, string> = {
  ask: 'Ask',
  explain: 'Explain',
  socratic: 'Socratic',
};

export function SideChat({noteId, open, ollamaReady, selection = '', noteBody = ''}: SideChatProps) {
  const [messages, setMessages] = useState<ChatMessage[]>([]);
  const [mode, setMode] = useState<ChatMode>('ask');
  const [input, setInput] = useState('');
  const [modelID, setModelID] = useState('gemma3:4b');
  const [errorText, setErrorText] = useState('');
  const [proposal, setProposal] = useState<ProposalState | null>(null);
  const [selectionMessage, setSelectionMessage] = useState('');
  const [quizNote, setQuizNote] = useState('');
  const [actionBusy, setActionBusy] = useState(false);
  const pendingUserIdRef = useRef<number | null>(null);

  const loadMessages = useCallback(async () => {
    if (!open || noteId <= 0) return;
    try {
      const raw = await ListChatMessages(noteId);
      setMessages(normalizeMessages(raw));
    } catch {
      setMessages([]);
    }
  }, [noteId, open]);

  useEffect(() => {
    if (!open) return;
    void RecommendedChatModel().then((model) => {
      if (model) setModelID(model);
    });
    void loadMessages();
  }, [loadMessages, open, noteId]);

  useEffect(() => {
    if (!open) {
      setInput('');
      setErrorText('');
      setProposal(null);
      setSelectionMessage('');
      setQuizNote('');
      setActionBusy(false);
    }
  }, [open]);

  useEffect(() => {
    if (!open) return;

    const unsubscribeToken = onWailsEvent<TokenPayload>('chat:token', (payload) => {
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
      const messageId = Number(payload?.messageId ?? payload?.MessageID ?? 0);
      if (!messageId) return;
      setMessages((current) => current.map((message) => (
        message.id === messageId ? {...message, streaming: false} : message
      )));
    });

    const unsubscribeError = onWailsEvent<ErrorPayload>('chat:error', (payload) => {
      setErrorText(String(payload?.message ?? payload?.Message ?? '').trim() || 'Chat failed.');
      const pendingUserId = pendingUserIdRef.current;
      if (pendingUserId === null) return;
      pendingUserIdRef.current = null;
      setMessages((current) => current.filter((message) => message.id !== pendingUserId));
    });

    return () => {
      unsubscribeToken();
      unsubscribeDone();
      unsubscribeError();
    };
  }, [open]);

  const trimmedSelection = selection.trim();
  const sendDisabled = !ollamaReady || !input.trim();
  const actionDisabled = !ollamaReady || actionBusy;

  async function handleSend() {
    const text = input.trim();
    if (!text || !ollamaReady) return;
    setInput('');
    setErrorText('');
    const pendingUserId = -Date.now();
    pendingUserIdRef.current = pendingUserId;
    setMessages((current) => [...current, {id: pendingUserId, role: 'user', body: text}]);
    try {
      await StartChat(noteId, modelID, mode, text, trimmedSelection);
    } catch (err) {
      pendingUserIdRef.current = null;
      setMessages((current) => current.filter((message) => message.id !== pendingUserId));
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
      const raw = await ProposeChatAction(noteId, 'draft_flashcards', trimmedSelection);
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
    setQuizNote('');
    setActionBusy(true);
    try {
      await ProposeChatAction(noteId, 'start_quiz', trimmedSelection);
      setQuizNote('Quiz started.');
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

      <div className={chatMessages} aria-label="Chat messages">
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
        {quizNote ? (
          <p className="m-0 mb-2 text-[0.8125rem] text-[var(--text-secondary)]">{quizNote}</p>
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
