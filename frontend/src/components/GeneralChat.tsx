import {useCallback, useEffect, useRef, useState} from 'react';
import {useStickToBottom} from '../lib/chatScroll';
import {
  ListGeneralChatMessages,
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
  primaryButton,
  studyTabActive,
  studyTabBase,
} from './classes';
import {MarkdownView} from './MarkdownView';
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

type SendOwner = {
  pendingUserId: number;
  jobId?: string;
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
  const {status, error: stopError, blocked, begin, started, failed, finish, stop} = useChatGeneration('general');
  const pendingSeqRef = useRef(0);
  const activeSendRef = useRef<SendOwner | null>(null);
  const pendingUserIdsRef = useRef<number[]>([]);
  const pendingByJobRef = useRef(new Map<string, SendOwner>());
  const failedJobsRef = useRef(new Set<string>());
  const loadEpochRef = useRef(0);
  const {ref: messagesContainerRef, onScroll: onMessagesScroll, followNext} = useStickToBottom(messages);

  const removePendingUserMessage = useCallback((pendingUserId?: number) => {
    if (pendingUserId === undefined) return;
    pendingUserIdsRef.current = pendingUserIdsRef.current.filter((id) => id !== pendingUserId);
    for (const [jobId, owner] of pendingByJobRef.current) {
      if (owner.pendingUserId === pendingUserId) pendingByJobRef.current.delete(jobId);
    }
    setMessages((current) => current.filter((message) => message.id !== pendingUserId));
  }, []);

  const finishSend = useCallback((owner: SendOwner | null) => {
    if (!owner || activeSendRef.current !== owner) return;
    activeSendRef.current = null;
  }, []);

  const loadMessages = useCallback(async () => {
    const epoch = loadEpochRef.current;
    try {
      const raw = await ListGeneralChatMessages();
      if (loadEpochRef.current !== epoch) return;
      setMessages(normalizeMessages(raw));
      pendingUserIdsRef.current = [];
      pendingByJobRef.current.clear();
      failedJobsRef.current.clear();
    } catch {
      if (loadEpochRef.current !== epoch) return;
      setErrorText('Could not load chat history.');
    }
  }, []);

  useEffect(() => {
    void Promise.resolve(SelectedChatModel()).then((model) => {
      if (model) setModelID(model);
    }).catch(() => {});
    void loadMessages();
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
      finish(jobId);
      const owner = jobId ? pendingByJobRef.current.get(jobId) : activeSendRef.current;
      if (owner) finishSend(owner);
      else if (activeSendRef.current && !activeSendRef.current.jobId) finishSend(activeSendRef.current);
      if (!activeSendRef.current) void loadMessages();
    });

    const unsubscribeError = onWailsEvent<ErrorPayload>('generalchat:error', (payload) => {
      const jobId = String(payload?.jobId ?? payload?.JobID ?? '');
      const stopped = finish(jobId);
      if (!stopped) setErrorText(String(payload?.message ?? payload?.Message ?? '').trim() || 'Chat failed.');
      const activeOwner = activeSendRef.current;
      const owner = jobId ? pendingByJobRef.current.get(jobId) : undefined;
      if (owner) {
        removePendingUserMessage(owner.pendingUserId);
        finishSend(owner);
        return;
      }
      if (jobId) failedJobsRef.current.add(jobId);
      if (!jobId || !activeOwner?.jobId || activeOwner.jobId === jobId) finishSend(activeOwner);
    });

    return () => {
      unsubscribeToken();
      unsubscribeDone();
      unsubscribeError();
    };
  }, [finish, finishSend, loadMessages, removePendingUserMessage]);

  const sendDisabled = blocked || !ollamaReady || !input.trim();

  async function handleSend() {
    const text = input.trim();
    if (!text || !ollamaReady) return;
    const run = begin();
    if (!run) return;
    const steerJob = run.previousJobId;
    const owner: SendOwner = {pendingUserId: -(++pendingSeqRef.current)};
    activeSendRef.current = owner;
    followNext();
    setInput('');
    setErrorText('');
    loadEpochRef.current += 1;
    pendingUserIdsRef.current.push(owner.pendingUserId);
    setMessages((current) => [...current, {id: owner.pendingUserId, role: 'user', body: text}]);
    try {
      const jobId = String(await (steerJob
        ? SteerGeneralChat(steerJob, modelID, mode, text)
        : StartGeneralChat(modelID, mode, text)) ?? '');
      started(run, jobId);
      if (jobId && failedJobsRef.current.has(jobId)) {
        failedJobsRef.current.delete(jobId);
        finishSend(owner);
        removePendingUserMessage(owner.pendingUserId);
        return;
      }
      if (jobId) {
        owner.jobId = jobId;
        pendingByJobRef.current.set(jobId, owner);
      } else {
        finishSend(owner);
      }
    } catch (err) {
      failed(run);
      finishSend(owner);
      removePendingUserMessage(owner.pendingUserId);
      setErrorText(err instanceof Error ? err.message : 'Could not send message.');
    }
  }

  return (
    <section className={generalChatPage} aria-label="General chat" data-testid="general-chat-page">
      <div className={generalChatColumn}>
        <div className="flex items-center justify-end">
          <ModelPicker />
        </div>
        {!ollamaReady ? (
          <p className="m-0 text-[0.8125rem] leading-snug text-[var(--text-secondary)]">
            Local AI is not ready. Notes, flashcards, and the rest of Logbook still work.
          </p>
        ) : null}

        {errorText || stopError ? (
          <p className="m-0 text-[0.8125rem] text-[var(--danger)]" role="alert">{errorText || stopError}</p>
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

function normalizeCitations(raw: unknown): Citation[] {
  if (!Array.isArray(raw)) return [];
  return raw.map((item) => {
    const record = item as Record<string, unknown>;
    return {
      sourceKind: String(record.SourceKind ?? record.sourceKind ?? ''),
      sourceId: Number(record.SourceID ?? record.sourceId ?? 0),
      title: String(record.Title ?? record.title ?? ''),
    };
  });
}
