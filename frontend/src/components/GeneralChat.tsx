import {useCallback, useEffect, useRef, useState} from 'react';
import {useStickToBottom} from '../lib/chatScroll';
import {
  ListGeneralChatMessages,
  ListGeneralChats,
  NewGeneralChat,
  OpenGeneralChat,
  SelectedChatModel,
  StartGeneralChat,
  SteerGeneralChat,
} from '../../wailsjs/go/main/App';
import {onWailsEvent} from '../lib/wailsEvents';
import {CHAT_MODEL_EVENT} from '../lib/chatModel';
import {modelPickerList, modelPickerMenu, modelPickerOption, modelPickerOptionActive} from './classes';
import {MarkdownView} from './MarkdownView';
import {KnowledgeIndexStatus} from './KnowledgeIndexStatus';
import {ModelPicker} from './ModelPicker';
import {ChatGenerationStatus} from './ChatGenerationStatus';
import {useChatGeneration} from './useChatGeneration';
import {ChatModeMenu} from './ChatModeMenu';
import {CHAT_MODE_OPTIONS} from './chatModes';
import type {ChatMode} from './chatModes';
import {Icon} from './ui/Icon';
import {Loading, Skeleton, SkeletonRows} from './ui/Skeleton';

type Citation = {
  sourceKind: string;
  sourceId: number;
  title: string;
};

type ChatMessage = {
  id: number;
  role: 'user' | 'assistant';
  body: string;
  streaming?: boolean;
  citations?: Citation[];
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
  messageId?: number;
  MessageID?: number;
  jobId?: string;
  JobID?: string;
};

type ErrorPayload = {
  message?: string;
  Message?: string;
  jobId?: string;
  JobID?: string;
};

type Conversation = {
  id: number;
  title: string;
  updatedAt: string;
  current: boolean;
};

type GeneralChatProps = {
  ollamaReady: boolean;
  /** Opens the note a citation points to. */
  onOpenNote?: (noteId: number) => void;
};

const emptyState =
  'Ask anything about your study material. Citations show which notes and references informed each answer.';

export function GeneralChat({ollamaReady, onOpenNote}: GeneralChatProps) {
  const [messages, setMessages] = useState<ChatMessage[]>([]);
  const [mode, setMode] = useState<ChatMode>('ask');
  const [input, setInput] = useState('');
  const [modelID, setModelID] = useState('gemma3:4b');
  const [errorText, setErrorText] = useState('');
  const [notice, setNotice] = useState('');
  const [historyOpen, setHistoryOpen] = useState(false);
  const historyRef = useRef<HTMLDivElement>(null);
  const historyButtonRef = useRef<HTMLButtonElement>(null);
  // Set while the current conversation's messages could not be loaded:
  // sending stays off so a reply cannot land in a conversation not shown.
  const [transcriptFailed, setTranscriptFailed] = useState(false);
  /** Null while the history list is being read. */
  const [conversations, setConversations] = useState<Conversation[] | null>(null);
  /** False while the messages of the open conversation are being read. */
  const [transcriptLoaded, setTranscriptLoaded] = useState(false);
  const {status, error: stopError, blocked, begin, started, failed, finish, stop, idle} = useChatGeneration('general');
  const pendingSeqRef = useRef(0);
  const loadEpochRef = useRef(0);
  const {ref: messagesContainerRef, onScroll: onMessagesScroll, followNext} = useStickToBottom(messages);

  const removePendingUserMessage = useCallback((pendingUserId?: number) => {
    if (pendingUserId === undefined) return;
    setMessages((current) => current.filter((message) => message.id !== pendingUserId));
  }, []);

  const loadMessages = useCallback(async () => {
    const epoch = loadEpochRef.current;
    try {
      const raw = await ListGeneralChatMessages();
      if (loadEpochRef.current !== epoch) return;
      setMessages(normalizeMessages(raw));
      setTranscriptFailed(false);
      setTranscriptLoaded(true);
    } catch {
      if (loadEpochRef.current !== epoch) return;
      setTranscriptLoaded(true);
      setTranscriptFailed(true);
      setErrorText('Could not load chat history.');
    }
  }, []);

  async function retryLoadMessages() {
    setErrorText('');
    await loadMessages();
  }

  const loadConversations = useCallback(async () => {
    try {
      setConversations(normalizeConversations(await ListGeneralChats()));
    } catch {
      setConversations([]);
    }
  }, []);

  useEffect(() => {
    let active = true;
    void Promise.resolve(SelectedChatModel())
      .then((model) => {
        if (active && model) setModelID(model);
      })
      .catch(() => {});
    void loadMessages();
    return () => {
      active = false;
      loadEpochRef.current += 1;
    };
  }, [loadMessages]);

  useEffect(() => {
    function onChanged(event: Event) {
      const id = String((event as CustomEvent<string>).detail ?? '');
      if (id) setModelID(id);
    }
    window.addEventListener(CHAT_MODEL_EVENT, onChanged);
    return () => window.removeEventListener(CHAT_MODEL_EVENT, onChanged);
  }, []);

  useEffect(() => {
    const unsubscribeToken = onWailsEvent<TokenPayload>('generalchat:token', (payload) => {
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

    const unsubscribeDone = onWailsEvent<DonePayload>('generalchat:done', (payload) => {
      const messageId = Number(payload?.messageId ?? payload?.MessageID ?? 0);
      if (!messageId) return;
      setMessages((current) =>
        current.map((message) => (message.id === messageId ? {...message, streaming: false} : message)),
      );
      const jobId = String(payload?.jobId ?? payload?.JobID ?? '');
      finish(jobId, {kind: 'done'});
      if (!jobId && idle()) void loadMessages();
    });

    const unsubscribeError = onWailsEvent<ErrorPayload>('generalchat:error', (payload) => {
      const jobId = String(payload?.jobId ?? payload?.JobID ?? '');
      finish(jobId, {
        kind: 'error',
        message: String(payload?.message ?? payload?.Message ?? '').trim() || 'Chat failed.',
      });
    });

    return () => {
      unsubscribeToken();
      unsubscribeDone();
      unsubscribeError();
    };
  }, [finish, idle, loadMessages]);

  const sendDisabled = blocked || !ollamaReady || !input.trim() || transcriptFailed;

  async function handleSend() {
    const text = input.trim();
    if (!text || !ollamaReady || transcriptFailed) return;
    const pendingUserId = -++pendingSeqRef.current;
    const run = begin((outcome) => {
      if (outcome.stopped && outcome.kind !== 'done') {
        removePendingUserMessage(pendingUserId);
        if (outcome.current) {
          setInput((current) => current || text);
          setNotice('Reply stopped. Your question is back in the message box.');
        }
        return;
      }
      if (outcome.kind === 'error') {
        removePendingUserMessage(pendingUserId);
        if (outcome.current) setErrorText(outcome.message ?? 'Chat failed.');
      }
      // Token events are unordered, so show the persisted transcript once a reply ends.
      if (outcome.kind === 'done' && outcome.current) {
        void loadMessages();
        if (historyOpen) void loadConversations();
      }
    });
    if (!run) return;
    const steerJob = run.previousJobId;
    followNext();
    setInput('');
    setErrorText('');
    setNotice('');
    loadEpochRef.current += 1;
    setTranscriptLoaded(true);
    setMessages((current) => [...current, {id: pendingUserId, role: 'user', body: text}]);
    try {
      const jobId = String(
        (await (steerJob ? SteerGeneralChat(steerJob, modelID, mode, text) : StartGeneralChat(modelID, mode, text))) ??
          '',
      );
      started(run, jobId);
    } catch (err) {
      if (!failed(run)) return;
      removePendingUserMessage(pendingUserId);
      setErrorText(err instanceof Error ? err.message : 'Could not send message.');
    }
  }

  async function handleNewChat() {
    try {
      await NewGeneralChat();
    } catch (err) {
      setErrorText(err instanceof Error ? err.message : 'Could not start a new chat.');
      return;
    }
    loadEpochRef.current += 1;
    setMessages([]);
    setTranscriptLoaded(true);
    setTranscriptFailed(false);
    setErrorText('');
    setNotice('');
    if (historyOpen) void loadConversations();
  }

  // Esc and a click elsewhere close the history list; Esc returns to its button.
  useEffect(() => {
    if (!historyOpen) return;
    function onKeyDown(event: KeyboardEvent) {
      if (event.key !== 'Escape') return;
      setHistoryOpen(false);
      historyButtonRef.current?.focus();
    }
    function onPointerDown(event: MouseEvent) {
      if (!historyRef.current?.contains(event.target as Node)) setHistoryOpen(false);
    }
    document.addEventListener('keydown', onKeyDown);
    document.addEventListener('mousedown', onPointerDown);
    return () => {
      document.removeEventListener('keydown', onKeyDown);
      document.removeEventListener('mousedown', onPointerDown);
    };
  }, [historyOpen]);

  function toggleHistory() {
    if (!historyOpen) void loadConversations();
    setHistoryOpen(!historyOpen);
  }

  async function handleOpenConversation(id: number) {
    try {
      await OpenGeneralChat(id);
    } catch (err) {
      setErrorText(err instanceof Error ? err.message : 'Could not open the conversation.');
      return;
    }
    setHistoryOpen(false);
    loadEpochRef.current += 1;
    // The backend switched: never keep showing the previous transcript.
    setMessages([]);
    setTranscriptLoaded(false);
    setTranscriptFailed(true);
    setErrorText('');
    setNotice('');
    await loadMessages();
  }

  return (
    <section className="lb-chat" aria-label="General chat" data-testid="general-chat-page">
      <h1 className="lb-vh">Chat</h1>
      <div className="lb-chath">
        <KnowledgeIndexStatus />
        <div className="lb-chatt" ref={historyRef}>
          <button
            ref={historyButtonRef}
            className="lb-btn g"
            type="button"
            aria-expanded={historyOpen}
            disabled={status !== 'idle'}
            onClick={toggleHistory}
          >
            History
          </button>
          {historyOpen && status === 'idle' ? (
            <div className={modelPickerMenu}>
              <ul className={modelPickerList} aria-label="Conversation history">
                {conversations === null ? (
                  <li>
                    <Loading label="Loading conversations…">
                      <SkeletonRows rows={3} />
                    </Loading>
                  </li>
                ) : conversations.length === 0 ? (
                  <li className="lb-lbl px-2 py-1.5">No earlier conversations.</li>
                ) : null}
                {(conversations ?? []).map((conversation) => (
                  <li key={conversation.id}>
                    <button
                      className={`${modelPickerOption} ${conversation.current ? modelPickerOptionActive : ''}`}
                      type="button"
                      aria-current={conversation.current ? 'true' : undefined}
                      onClick={() => {
                        void handleOpenConversation(conversation.id);
                      }}
                    >
                      <span>{conversation.title || 'Untitled'}</span>
                      <span className="text-[0.8125rem] text-[var(--text-secondary)]">
                        {formatDate(conversation.updatedAt)}
                      </span>
                    </button>
                  </li>
                ))}
              </ul>
            </div>
          ) : null}
          <button
            className="lb-btn g"
            type="button"
            disabled={status !== 'idle' || messages.length === 0}
            onClick={() => {
              void handleNewChat();
            }}
          >
            <Icon name="plus" small />
            New chat
          </button>
        </div>
      </div>

      {!ollamaReady ? (
        <p className="lb-lbl">Local AI is not ready. Notes, flashcards, and the rest of Logbook still work.</p>
      ) : null}

      {errorText || stopError ? (
        <p className="lb-lbl text-[var(--bad-text)]" role="alert">
          {errorText || stopError}
          {transcriptFailed ? (
            <>
              {' '}
              <button
                className="lb-btn lb-sm"
                type="button"
                onClick={() => {
                  void retryLoadMessages();
                }}
              >
                Try again
              </button>
            </>
          ) : null}
        </p>
      ) : null}

      {notice && !errorText && !stopError ? (
        <p className="lb-lbl" role="status">
          {notice}
        </p>
      ) : null}

      <div
        ref={messagesContainerRef}
        className="lb-msgs chat-scrollbar"
        aria-label="General chat messages"
        aria-busy={status !== 'idle'}
        onScroll={onMessagesScroll}
      >
        {!transcriptLoaded && messages.length === 0 ? (
          <Loading label="Loading conversation…" className="lb-skchat">
            <div className="lb-m u">
              <Skeleton lines={1} />
            </div>
            <div className="lb-m a">
              <Skeleton lines={3} />
            </div>
          </Loading>
        ) : messages.length === 0 && !errorText ? (
          <p className="lb-lbl">{emptyState}</p>
        ) : (
          messages.map((message) => (
            <div key={message.id} className={`lb-m ${message.role === 'user' ? 'u' : 'a'}`} data-role={message.role}>
              {message.role === 'assistant' ? <MarkdownView markdown={message.body} /> : message.body}
              {message.role === 'assistant' && message.citations && message.citations.length > 0 ? (
                <ul className="lb-cites" aria-label="Citations">
                  {message.citations.map((citation, index) => (
                    <li key={`${citation.sourceKind}-${citation.sourceId}-${index}`}>
                      <CitationChip citation={citation} onOpenNote={onOpenNote} />
                    </li>
                  ))}
                </ul>
              ) : null}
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

      <form
        className="lb-composer"
        onSubmit={(event) => {
          event.preventDefault();
          void handleSend();
        }}
      >
        <div className="lb-cbox">
          <textarea
            rows={2}
            placeholder="Search across your library…"
            aria-label="General chat message"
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
          <button className="lb-ib" type="submit" aria-label="Send" title="Send" disabled={sendDisabled}>
            <Icon name="arrowUp" small />
          </button>
        </div>
        <div className="lb-cbar">
          <ChatModeMenu options={CHAT_MODE_OPTIONS} value={mode} disabled={!ollamaReady} onChange={setMode} />
          <ModelPicker variant="composer" />
        </div>
      </form>
    </section>
  );
}

/** One source of an answer. A note opens; any other source is only named. */
function CitationChip({citation, onOpenNote}: {citation: Citation; onOpenNote?: (noteId: number) => void}) {
  const content = (
    <>
      <Icon name="note" small />
      <span>{citation.title}</span>
    </>
  );
  if (citation.sourceKind !== 'note' || !citation.sourceId || !onOpenNote) {
    return <span className="lb-cite">{content}</span>;
  }
  return (
    <button
      className="lb-cite"
      type="button"
      title={`Open ${citation.title}`}
      onClick={() => onOpenNote(citation.sourceId)}
    >
      {content}
    </button>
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
      citations: normalizeCitations(record.Citations ?? record.citations),
    };
  });
}

// The backend keeps one citation per retrieved chunk; the reader needs one chip per source.
function normalizeCitations(raw: unknown): Citation[] {
  if (!Array.isArray(raw)) return [];
  const seen = new Set<string>();
  const citations: Citation[] = [];
  for (const item of raw) {
    const record = item as Record<string, unknown>;
    const citation = {
      sourceKind: String(record.SourceKind ?? record.sourceKind ?? ''),
      sourceId: Number(record.SourceID ?? record.sourceId ?? 0),
      title: String(record.Title ?? record.title ?? ''),
    };
    const key = `${citation.sourceKind}:${citation.sourceId}`;
    if (seen.has(key)) continue;
    seen.add(key);
    citations.push(citation);
  }
  return citations;
}

function normalizeConversations(raw: unknown): Conversation[] {
  if (!Array.isArray(raw)) return [];
  return raw.map((item) => {
    const record = item as Record<string, unknown>;
    return {
      id: Number(record.id ?? record.ID ?? 0),
      title: String(record.title ?? record.Title ?? ''),
      updatedAt: String(record.updatedAt ?? record.UpdatedAt ?? ''),
      current: Boolean(record.current ?? record.Current),
    };
  });
}

function formatDate(value: string): string {
  const date = new Date(value);
  return Number.isNaN(date.getTime()) ? value.slice(0, 10) : date.toLocaleDateString();
}
