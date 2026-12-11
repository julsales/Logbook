import {useCallback, useEffect, useRef, useState} from 'react';
import {useStickToBottom} from '../lib/chatScroll';
import {ListChatMessages, RunningChat, SelectedChatModel, StartChat, SteerChat} from '../../wailsjs/go/main/App';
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
import {lookupRunningReply, useChatGeneration} from './useChatGeneration';
import type {Outcome} from './useChatGeneration';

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

type SideChatProps = {
  noteId: number;
  open: boolean;
  ollamaReady: boolean;
  selection?: string;
  noteBody?: string;
};

export function SideChat({noteId, open, ollamaReady, selection = ''}: SideChatProps) {
  const t = useT();
  const [messages, setMessages] = useState<ChatMessage[]>([]);
  const [mode, setMode] = useState<ChatMode>('ask');
  const [input, setInput] = useState('');
  const [modelID, setModelID] = useState('gemma3:4b');
  const [activeModelID, setActiveModelID] = useState('');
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
    resume,
  } = useChatGeneration(`${noteId}:${open}`);
  /** False while the messages of this note's chat are being read. */
  const [transcriptLoaded, setTranscriptLoaded] = useState(false);
  const pendingSeqRef = useRef(0);
  const noteIdRef = useRef(noteId);
  const loadEpochRef = useRef(0);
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

  /** What a reply's end does to the question it answers, asked in sentFor's chat. */
  const replyOutcome = useCallback(
    (pendingUserId: number, text: string, sentFor: number) => (outcome: Outcome) => {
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
    },
    [loadMessages, removePendingUserMessage],
  );

  useEffect(() => {
    loadEpochRef.current += 1;
    setErrorText('');
    setMessages([]);
    setTranscriptLoaded(false);
    if (!open) return;
    let active = true;
    void SelectedChatModel()
      .then((model) => {
        if (active && model) setModelID(model);
      })
      .catch(() => {});
    // Leaving the chat does not stop its reply: show the one still running for this note.
    const adopt = resume();
    void (async () => {
      const running = await lookupRunningReply(() => RunningChat(noteId));
      if (!active) return;
      await loadMessages();
      if (!active) return;
      const pendingUserId = -++pendingSeqRef.current;
      if (adopt(running.jobId, replyOutcome(pendingUserId, running.message, noteId)) && running.message) {
        setMessages((current) => [...current, {id: pendingUserId, role: 'user', body: running.message}]);
      }
    })();
    return () => {
      active = false;
      loadEpochRef.current += 1;
    };
  }, [loadMessages, open, noteId, resume, replyOutcome]);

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

    return () => {
      unsubscribeToken();
      unsubscribeDone();
      unsubscribeError();
    };
  }, [open, finish, removePendingUserMessage]);

  const trimmedSelection = selection.trim();
  const sendDisabled = blocked || !ollamaReady || !input.trim();

  async function handleSend() {
    const text = input.trim();
    if (!text || !ollamaReady) return;
    const pendingUserId = -++pendingSeqRef.current;
    const sentFor = noteId;
    const run = begin(replyOutcome(pendingUserId, text, sentFor));
    if (!run) return;
    followNext();
    const steerJob = run.previousJobId;
    setInput('');
    setErrorText('');
    setNotice('');
    loadEpochRef.current += 1;
    setMessages((current) => [...current, {id: pendingUserId, role: 'user', body: text}]);
    try {
      const sendModel = activeModelID || modelID;
      const jobId = String(
        (await (steerJob
          ? SteerChat(sentFor, steerJob, sendModel, mode, text, trimmedSelection)
          : StartChat(sentFor, sendModel, mode, text, trimmedSelection))) ?? '',
      );
      started(run, jobId);
    } catch (err) {
      if (!failed(run)) return;
      removePendingUserMessage(pendingUserId);
      setErrorText(err instanceof Error ? err.message : translate('chat.sendFailed'));
    }
  }

  if (!open) return null;

  const chatDisabledCopy = !ollamaReady ? <p className="lb-lbl">{translate('chat.localNotReady')}</p> : null;
  const isEmpty = transcriptLoaded && messages.length === 0 && status === 'idle' && !errorText;

  return (
    <>
      <div className={`lb-pchat lb-arrive${isEmpty ? ' empty' : ''}`}>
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
            <div className="lb-chat-hero">
              <h2 className="lb-h2">{t('chat.emptyNoteHeading')}</h2>
              <p className="lb-lbl">{t('chat.emptyNote')}</p>
            </div>
          ) : (
            messages.map((message) => (
              <div key={message.id} className={`lb-m ${message.role === 'user' ? 'u' : 'a'}`} data-role={message.role}>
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
      </div>

      <div className={`lb-pf${isEmpty ? ' empty' : ''}`}>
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
            <ModelPicker mode={mode} onModelChange={setActiveModelID} />
          </div>
        </form>
      </div>
    </>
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
