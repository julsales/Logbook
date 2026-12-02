import {useCallback, useEffect, useRef, useState} from 'react';
import {MLBadge} from '../ml/MLBadge';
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
import {
  chatBubbleAssistant,
  chatBubbleUser,
  chatInputRow,
  generalChatMessages,
  chatModeRow,
  chip,
  citationList,
  generalChatColumn,
  generalChatPage,
  modelPickerList,
  modelPickerMenu,
  modelPickerOption,
  modelPickerOptionActive,
  primaryButton,
  secondaryButton,
  studyTabActive,
  studyTabBase,
} from './classes';
import {MarkdownView} from './MarkdownView';
import {KnowledgeIndexStatus} from './KnowledgeIndexStatus';
import {ModelPicker} from './ModelPicker';
import {ChatGenerationStatus} from './ChatGenerationStatus';
import {useChatGeneration} from './useChatGeneration';

type ChatMode = 'ask' | 'explain' | 'socratic';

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
};

const modeLabels: Record<ChatMode, string> = {
  ask: 'Ask',
  explain: 'Explain',
  socratic: 'Socratic',
};

const emptyState = 'Ask anything about your study material. Citations show which notes and references informed each answer.';

export function GeneralChat({ollamaReady}: GeneralChatProps) {
  const [messages, setMessages] = useState<ChatMessage[]>([]);
  const [mode, setMode] = useState<ChatMode>('ask');
  const [input, setInput] = useState('');
  const [modelID, setModelID] = useState('gemma3:4b');
  const [errorText, setErrorText] = useState('');
  const [notice, setNotice] = useState('');
  const [historyOpen, setHistoryOpen] = useState(false);
  // Set while the current conversation's messages could not be loaded:
  // sending stays off so a reply cannot land in a conversation not shown.
  const [transcriptFailed, setTranscriptFailed] = useState(false);
  const [conversations, setConversations] = useState<Conversation[]>([]);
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
    } catch {
      if (loadEpochRef.current !== epoch) return;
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
    void Promise.resolve(SelectedChatModel()).then((model) => {
      if (active && model) setModelID(model);
    }).catch(() => {});
    void loadMessages();
    return () => {active = false; loadEpochRef.current += 1;};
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
      setMessages((current) => current.map((message) => (
        message.id === messageId ? {...message, streaming: false} : message
      )));
      const jobId = String(payload?.jobId ?? payload?.JobID ?? '');
      finish(jobId, {kind: 'done'});
      if (!jobId && idle()) void loadMessages();
    });

    const unsubscribeError = onWailsEvent<ErrorPayload>('generalchat:error', (payload) => {
      const jobId = String(payload?.jobId ?? payload?.JobID ?? '');
      finish(jobId, {kind: 'error', message: String(payload?.message ?? payload?.Message ?? '').trim() || 'Chat failed.'});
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
    const pendingUserId = -(++pendingSeqRef.current);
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
    setMessages((current) => [...current, {id: pendingUserId, role: 'user', body: text}]);
    try {
      const jobId = String(await (steerJob
        ? SteerGeneralChat(steerJob, modelID, mode, text)
        : StartGeneralChat(modelID, mode, text)) ?? '');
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
    setTranscriptFailed(false);
    setErrorText('');
    setNotice('');
    if (historyOpen) void loadConversations();
  }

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
    setTranscriptFailed(true);
    setErrorText('');
    setNotice('');
    await loadMessages();
  }

  return (
    <section className={generalChatPage} aria-label="General chat" data-testid="general-chat-page">
      <div className={generalChatColumn}>
        <div className="flex items-center justify-between gap-2">
          <KnowledgeIndexStatus />
          <ModelPicker />
        </div>
        {!ollamaReady ? (
          <p className="m-0 text-[0.8125rem] leading-snug text-[var(--text-secondary)]">
            Local AI is not ready. Notes, flashcards, and the rest of Logbook still work.
          </p>
        ) : null}

        {errorText || stopError ? (
          <p className="m-0 text-[0.8125rem] text-[var(--danger)]" role="alert">
            {errorText || stopError}
            {transcriptFailed ? (
              <>
                {' '}
                <button className={secondaryButton} type="button" onClick={() => { void retryLoadMessages(); }}>
                  Try again
                </button>
              </>
            ) : null}
          </p>
        ) : null}

        {notice && !errorText && !stopError ? (
          <p className="m-0 text-[0.8125rem] text-[var(--text-secondary)]" role="status">{notice}</p>
        ) : null}

        <div className={chatModeRow} role="group" aria-label="Chat mode">
          {(Object.keys(modeLabels) as ChatMode[]).map((chatMode) => (
            <button
              key={chatMode}
              className={`${studyTabBase} ${mode === chatMode ? studyTabActive : ''}`}
              type="button"
              aria-pressed={mode === chatMode}
              disabled={!ollamaReady}
              aria-label={modeLabels[chatMode]}
              onClick={() => setMode(chatMode)}
            >
              {modeLabels[chatMode]}
              {chatMode === 'socratic' ? <> <MLBadge title="Uses the downloadable Socratic model" /></> : null}
            </button>
          ))}
          <div className="relative ml-auto">
            <button
              className={secondaryButton}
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
                  {conversations.map((conversation) => (
                    <li key={conversation.id}>
                      <button
                        className={`${modelPickerOption} ${conversation.current ? modelPickerOptionActive : ''}`}
                        type="button"
                        aria-current={conversation.current ? 'true' : undefined}
                        onClick={() => { void handleOpenConversation(conversation.id); }}
                      >
                        <span>{conversation.title || 'Untitled'}</span>
                        <span className="text-[0.6875rem] text-[var(--text-secondary)]">{formatDate(conversation.updatedAt)}</span>
                      </button>
                    </li>
                  ))}
                </ul>
              </div>
            ) : null}
          </div>
          <button
            className={secondaryButton}
            type="button"
            disabled={status !== 'idle' || messages.length === 0}
            onClick={() => { void handleNewChat(); }}
          >
            New chat
          </button>
        </div>

        <div ref={messagesContainerRef} className={generalChatMessages} aria-label="General chat messages" aria-busy={status !== 'idle'} onScroll={onMessagesScroll}>
          {messages.length === 0 && !errorText ? (
            <p className="m-0 text-[0.8125rem] italic text-[var(--text-muted)]">{emptyState}</p>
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
                {message.role === 'assistant' && message.citations && message.citations.length > 0 ? (
                  <ul className={citationList} aria-label="Citations">
                    {message.citations.map((citation, index) => (
                      <li key={`${citation.sourceKind}-${citation.sourceId}-${index}`} className={chip}>
                        {citation.title}
                      </li>
                    ))}
                  </ul>
                ) : null}
              </div>
            ))
          )}
          {status !== 'idle' ? <ChatGenerationStatus stopping={status === 'stopping'} onStop={stop} /> : null}
        </div>

        <div className={chatInputRow}>
          <input
            className="min-w-[160px] flex-1 rounded-[6px] border border-[var(--border)] bg-[var(--elevated)] px-3 py-2 text-[0.8125rem] text-[var(--text)] outline-none placeholder:text-[var(--text-muted)] focus:border-[var(--warning)]"
            type="text"
            placeholder="Search across your library…"
            aria-label="General chat message"
            value={input}
            disabled={!ollamaReady}
            onChange={(event) => setInput(event.target.value)}
            onKeyDown={(event) => {
              if (event.key === 'Enter' && !event.repeat && !event.nativeEvent.isComposing) {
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
    </section>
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
