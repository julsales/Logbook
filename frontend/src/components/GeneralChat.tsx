import {useCallback, useEffect, useRef, useState} from 'react';
import {useStickToBottom} from '../lib/chatScroll';
import {
  ListGeneralChatMessages,
  ListGeneralChats,
  NewGeneralChat,
  OpenGeneralChat,
  RunningGeneralChat,
  SelectedChatModel,
  StartGeneralChat,
  SteerGeneralChat,
} from '../../wailsjs/go/main/App';
import {onWailsEvent} from '../lib/wailsEvents';
import {CHAT_MODEL_EVENT} from '../lib/chatModel';
import {AllConversations} from './chat/AllConversations';
import {ChatHistoryMenu} from './chat/ChatHistoryMenu';
import {ConversationDialog} from './chat/ConversationDialog';
import type {ConversationAction} from './chat/ConversationList';
import {normalizeConversations} from '../lib/conversations';
import type {Conversation} from '../lib/conversations';
import {MarkdownView} from './MarkdownView';
import {KnowledgeIndexStatus} from './KnowledgeIndexStatus';
import {ModelPicker} from './ModelPicker';
import {ChatGenerationStatus} from './ChatGenerationStatus';
import {lookupRunningReply, useChatGeneration} from './useChatGeneration';
import type {Outcome} from './useChatGeneration';
import {ChatModeMenu} from './ChatModeMenu';
import {t as translate, useT} from '../i18n';
import {chatModeOptions} from './chatModes';
import type {ChatMode} from './chatModes';
import {Icon} from './ui/Icon';
import {Loading, Skeleton} from './ui/Skeleton';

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

type GeneralChatProps = {
  ollamaReady: boolean;
  /** Opens the note a citation points to. */
  onOpenNote?: (noteId: number) => void;
};

export function GeneralChat({ollamaReady, onOpenNote}: GeneralChatProps) {
  const t = useT();
  const [messages, setMessages] = useState<ChatMessage[]>([]);
  const [mode, setMode] = useState<ChatMode>('ask');
  const [input, setInput] = useState('');
  const [modelID, setModelID] = useState('gemma3:4b');
  const [activeModelID, setActiveModelID] = useState('');
  const [errorText, setErrorText] = useState('');
  const [notice, setNotice] = useState('');
  const [historyOpen, setHistoryOpen] = useState(false);
  const closeHistory = useCallback(() => setHistoryOpen(false), []);
  /** The "All conversations" page is showing instead of the chat. */
  const [allOpen, setAllOpen] = useState(false);
  /** The rename or delete being asked about. */
  const [pending, setPending] = useState<ConversationAction | null>(null);
  /** Counts renames and deletes, so the page reads its list again. */
  const [historyVersion, setHistoryVersion] = useState(0);
  // Set while the current conversation's messages could not be loaded:
  // sending stays off so a reply cannot land in a conversation not shown.
  const [transcriptFailed, setTranscriptFailed] = useState(false);
  /** Null while the history list is being read. */
  const [conversations, setConversations] = useState<Conversation[] | null>(null);
  /** False while the messages of the open conversation are being read. */
  const [transcriptLoaded, setTranscriptLoaded] = useState(false);
  const {
    status,
    error: stopError,
    blocked,
    begin,
    started,
    failed,
    finish,
    stop,
    idle,
    resume,
  } = useChatGeneration('general');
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
      setErrorText(translate('chat.loadHistoryFailed'));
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

  /** What a reply's end does to the question it answers. */
  const replyOutcome = useCallback(
    (pendingUserId: number, text: string, refreshHistory: boolean) => (outcome: Outcome) => {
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
      if (outcome.kind === 'done' && outcome.current) {
        void loadMessages();
        if (refreshHistory) void loadConversations();
      }
    },
    [loadConversations, loadMessages, removePendingUserMessage],
  );

  useEffect(() => {
    let active = true;
    void Promise.resolve(SelectedChatModel())
      .then((model) => {
        if (active && model) setModelID(model);
      })
      .catch(() => {});
    // Leaving the chat does not stop its reply: show the one still generating.
    const adopt = resume();
    void (async () => {
      const running = await lookupRunningReply(() => RunningGeneralChat());
      if (!active) return;
      await loadMessages();
      if (!active) return;
      const pendingUserId = -++pendingSeqRef.current;
      if (adopt(running.jobId, replyOutcome(pendingUserId, running.message, false)) && running.message) {
        setMessages((current) => [...current, {id: pendingUserId, role: 'user', body: running.message}]);
      }
    })();
    return () => {
      active = false;
      loadEpochRef.current += 1;
    };
  }, [loadMessages, resume, replyOutcome]);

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
        message: String(payload?.message ?? payload?.Message ?? '').trim() || translate('chat.chatFailed'),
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
    const run = begin(replyOutcome(pendingUserId, text, historyOpen));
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
      const sendModel = activeModelID || modelID;
      const jobId = String(
        (await (steerJob
          ? SteerGeneralChat(steerJob, sendModel, mode, text)
          : StartGeneralChat(sendModel, mode, text))) ?? '',
      );
      started(run, jobId);
    } catch (err) {
      if (!failed(run)) return;
      removePendingUserMessage(pendingUserId);
      setErrorText(err instanceof Error ? err.message : translate('chat.sendFailed'));
    }
  }

  async function handleNewChat() {
    try {
      await NewGeneralChat();
    } catch (err) {
      setErrorText(err instanceof Error ? err.message : translate('chat.newChatFailed'));
      return;
    }
    loadEpochRef.current += 1;
    setMessages([]);
    setTranscriptLoaded(true);
    setTranscriptFailed(false);
    setErrorText('');
    setNotice('');
    setHistoryOpen(false);
    setAllOpen(false);
  }

  function toggleHistory() {
    if (!historyOpen) void loadConversations();
    setHistoryOpen(!historyOpen);
  }

  /** The backend switched conversations: never keep showing the previous one. */
  async function reloadTranscript() {
    loadEpochRef.current += 1;
    setMessages([]);
    setTranscriptLoaded(false);
    setTranscriptFailed(true);
    setErrorText('');
    setNotice('');
    await loadMessages();
  }

  async function handleOpenConversation({id}: Conversation) {
    try {
      await OpenGeneralChat(id);
    } catch (err) {
      setErrorText(err instanceof Error ? err.message : translate('chat.openConversationFailed'));
      return;
    }
    setHistoryOpen(false);
    setAllOpen(false);
    await reloadTranscript();
  }

  function showAll() {
    setHistoryOpen(false);
    // A transcript that failed to load keeps its message and its Try again.
    if (!transcriptFailed) setErrorText('');
    setAllOpen(true);
  }

  function handleConversationChanged(done: ConversationAction) {
    const {kind, conversation} = done;
    // Its dialog may be gone and another one open by the time it finishes.
    setPending((current) => (current === done ? null : current));
    setHistoryVersion((version) => version + 1);
    if (historyOpen) void loadConversations();
    // Deleting the open conversation leaves an empty one in its place.
    if (kind === 'delete' && conversation.current) void reloadTranscript();
  }

  const dialog = pending ? (
    <ConversationDialog action={pending} onDone={handleConversationChanged} onClose={() => setPending(null)} />
  ) : null;

  if (allOpen) {
    return (
      <>
        <AllConversations
          version={historyVersion}
          error={errorText}
          onBack={() => setAllOpen(false)}
          onNewChat={() => {
            void handleNewChat();
          }}
          onOpen={(conversation) => {
            void handleOpenConversation(conversation);
          }}
          onAction={setPending}
        />
        {dialog}
      </>
    );
  }

  const isEmpty = transcriptLoaded && messages.length === 0 && status === 'idle' && !errorText;

  return (
    <section
      className={`lb-chat${isEmpty ? ' empty' : ''}`}
      aria-label={t('chat.generalChat')}
      data-testid="general-chat-page"
    >
      <h1 className="lb-vh">{t('chat.chat')}</h1>
      <div className="lb-chath">
        <KnowledgeIndexStatus />
        <div className="lb-chatt">
          <ChatHistoryMenu
            open={historyOpen}
            disabled={status !== 'idle'}
            paused={pending !== null}
            conversations={conversations}
            onToggle={toggleHistory}
            onClose={closeHistory}
            onOpen={(conversation) => {
              void handleOpenConversation(conversation);
            }}
            onAction={setPending}
            onShowAll={showAll}
          />
          <button
            className="lb-btn g"
            type="button"
            disabled={status !== 'idle' || messages.length === 0}
            onClick={() => {
              void handleNewChat();
            }}
          >
            <Icon name="plus" small />
            {t('chat.newChat')}
          </button>
        </div>
      </div>

      {!ollamaReady ? <p className="lb-lbl">{t('chat.localNotReady')}</p> : null}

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
                {t('chat.tryAgain')}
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
        aria-label={t('chat.generalMessages')}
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
        ) : messages.length === 0 && !errorText ? (
          <div className="lb-chat-hero">
            <h2 className="lb-h1">{t('chat.emptyGeneralHeading')}</h2>
            <p className="lb-lbl">{t('chat.emptyGeneral')}</p>
          </div>
        ) : (
          messages.map((message) => (
            <div key={message.id} className={`lb-m ${message.role === 'user' ? 'u' : 'a'}`} data-role={message.role}>
              {message.role === 'assistant' ? <MarkdownView markdown={message.body} /> : message.body}
              {message.role === 'assistant' && message.citations && message.citations.length > 0 ? (
                <ul className="lb-cites" aria-label={t('chat.citations')}>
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
            rows={1}
            placeholder={t('chat.searchPlaceholder')}
            aria-label={t('chat.generalMessage')}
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
          <ModelPicker mode={mode} onModelChange={setActiveModelID} />
        </div>
      </form>
      {dialog}
    </section>
  );
}

/** One source of an answer. A note opens; any other source is only named. */
function CitationChip({citation, onOpenNote}: {citation: Citation; onOpenNote?: (noteId: number) => void}) {
  const t = useT();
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
      title={t('chat.openCitation', {title: citation.title})}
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
