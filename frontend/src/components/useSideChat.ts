import {useCallback, useEffect, useRef, useState} from 'react';
import {
  ConfirmChatFlashcards,
  ListChatMessages,
  ProposeChatAction,
  RecommendedChatModel,
  StartChat,
} from '../../wailsjs/go/main/App';
import {t} from '../i18n';
import {onWailsEvent} from '../lib/wailsEvents';
import type {QuizStart} from './types';
import {
  ACTION_DRAFT,
  ACTION_EXPLAIN,
  ACTION_QUIZ,
  ACTION_SUMMARIZE,
  actionJobFor,
  actionSelectionArg,
  actionSelectionError,
  applyChatDone,
  applyChatToken,
  bindSendJob,
  bindThreadId,
  eventErrorMessage,
  eventJobId,
  eventMessageId,
  eventNoteId,
  eventThreadId,
  eventToken,
  forgetActionJob,
  forgetSendJob,
  hasActionJob,
  holdActionResult,
  mergeLoadedHistory,
  normalizeMessages,
  normalizeProposal,
  normalizeQuizStart,
  rememberActionJob,
  rememberSendJob,
  sendJobsFor,
  shouldApplyChatAction,
  shouldApplyChatError,
  shouldApplyChatStream,
  takeHeldAction,
  threadIdFromMessages,
  type ChatEventFields,
  type ChatMessage,
  type ChatMode,
  type HeldChatAction,
  type ProposalState,
} from './sideChatModel';

type UseSideChatArgs = {
  noteId: number;
  ollamaReady: boolean;
  selection: string;
  noteBody: string;
  onQuizStarted?: (quiz: QuizStart) => void;
};

export function useSideChat({noteId, ollamaReady, selection, noteBody, onQuizStarted}: UseSideChatArgs) {
  const [messages, setMessages] = useState<ChatMessage[]>([]);
  const [mode, setMode] = useState<ChatMode>('ask');
  const [input, setInput] = useState('');
  const [modelID, setModelID] = useState('gemma3:4b');
  const [errorText, setErrorText] = useState('');
  const [proposal, setProposal] = useState<ProposalState | null>(null);
  const [selectionMessage, setSelectionMessage] = useState('');
  const [actionBusy, setActionBusy] = useState(false);

  const noteIdRef = useRef(noteId);
  const threadIdRef = useRef(0);
  const loadGenRef = useRef(0);
  const localChatRef = useRef(false);
  const onQuizStartedRef = useRef(onQuizStarted);
  noteIdRef.current = noteId;
  onQuizStartedRef.current = onQuizStarted;

  const applyHeldOrDoneAction = useCallback((payload: ChatEventFields, forNote: number) => {
    const kind = String(payload?.kind ?? payload?.Kind ?? '');
    if (kind === ACTION_QUIZ) {
      const quiz = normalizeQuizStart(payload?.quiz ?? payload?.Quiz);
      if (quiz) {
        onQuizStartedRef.current?.(quiz);
        return;
      }
      if (noteIdRef.current === forNote) {
        setErrorText(t('chat.quizNoQuestions'));
      }
      return;
    }
    if (noteIdRef.current === forNote) {
      setProposal(normalizeProposal(payload));
      return;
    }
    holdActionResult(forNote, 'done', payload);
  }, []);

  const consumeHeldAction = useCallback((held: HeldChatAction | undefined, forNote: number) => {
    if (!held) return;
    if (held.type === 'error') {
      setErrorText(eventErrorMessage(held.payload) === t('chat.chatFailed') ? t('chat.chatActionFailed') : eventErrorMessage(held.payload));
      setActionBusy(false);
      return;
    }
    setActionBusy(false);
    applyHeldOrDoneAction(held.payload, forNote);
  }, [applyHeldOrDoneAction]);

  const resetViewState = useCallback(() => {
    setMessages([]);
    setInput('');
    setErrorText('');
    setProposal(null);
    setSelectionMessage('');
    setActionBusy(false);
    threadIdRef.current = 0;
    localChatRef.current = false;
    loadGenRef.current += 1;
  }, []);

  const loadMessages = useCallback(async (forNote: number) => {
    if (forNote <= 0) return;
    const gen = loadGenRef.current;
    try {
      const raw = await ListChatMessages(forNote);
      if (noteIdRef.current !== forNote) return;
      if (gen !== loadGenRef.current) return;
      if (localChatRef.current) return;
      const loaded = normalizeMessages(raw);
      setMessages((current) => mergeLoadedHistory(current, loaded));
      const loadedThread = threadIdFromMessages(loaded);
      if (loadedThread) threadIdRef.current = loadedThread;
    } catch {
      if (noteIdRef.current !== forNote) return;
      if (gen !== loadGenRef.current) return;
      if (localChatRef.current) return;
      if (sendJobsFor(forNote).length > 0) return;
      setMessages([]);
      threadIdRef.current = 0;
    }
  }, []);

  const refreshAfterJob = useCallback(async (forNote: number) => {
    if (forNote <= 0 || noteIdRef.current !== forNote) return;
    try {
      const raw = await ListChatMessages(forNote);
      if (noteIdRef.current !== forNote) return;
      const loaded = normalizeMessages(raw);
      setMessages((current) => mergeLoadedHistory(current, loaded));
      const mergedThread = threadIdFromMessages(loaded);
      if (mergedThread) threadIdRef.current = mergedThread;
    } catch {
      // Keep the in-memory transcript if history reload fails.
    }
  }, []);

  useEffect(() => {
    resetViewState();
    void RecommendedChatModel().then((model) => {
      if (model) setModelID(model);
    });
    consumeHeldAction(takeHeldAction(noteId), noteId);
    if (hasActionJob(noteId)) setActionBusy(true);
    void loadMessages(noteId);
  }, [consumeHeldAction, loadMessages, noteId, resetViewState]);

  useEffect(() => {
    const unsubscribeToken = onWailsEvent<ChatEventFields>('chat:token', (payload) => {
      const threadId = eventThreadId(payload);
      const messageId = eventMessageId(payload);
      const token = eventToken(payload);
      const eventNote = eventNoteId(payload);
      if (!messageId || !token) return;
      const pendingJobIds = sendJobsFor(eventNote);
      if (eventNote !== noteIdRef.current) return;
      if (!shouldApplyChatStream({
        eventNoteId: eventNote,
        eventThreadId: threadId,
        eventJobId: eventJobId(payload),
        noteId: noteIdRef.current,
        acceptedThreadId: threadIdRef.current,
        pendingSend: pendingJobIds.length > 0,
        pendingJobIds,
      })) return;
      threadIdRef.current = bindThreadId(threadIdRef.current, threadId);
      setMessages((current) => applyChatToken(current, messageId, token));
    });

    const unsubscribeDone = onWailsEvent<ChatEventFields>('chat:done', (payload) => {
      const threadId = eventThreadId(payload);
      const messageId = eventMessageId(payload);
      const eventNote = eventNoteId(payload);
      const jobId = eventJobId(payload);
      if (!messageId) return;
      const pendingJobIds = sendJobsFor(eventNote);
      const matchesJob = jobId
        ? pendingJobIds.includes(jobId) || pendingJobIds.includes('')
        : pendingJobIds.length > 0;
      if (!matchesJob && eventNote !== noteIdRef.current) return;
      if (eventNote === noteIdRef.current) {
        if (!shouldApplyChatStream({
          eventNoteId: eventNote,
          eventThreadId: threadId,
          eventJobId: jobId,
          noteId: noteIdRef.current,
          acceptedThreadId: threadIdRef.current,
          pendingSend: pendingJobIds.length > 0,
          pendingJobIds,
        })) return;
        threadIdRef.current = bindThreadId(threadIdRef.current, threadId);
        setMessages((current) => applyChatDone(current, messageId));
        void refreshAfterJob(eventNote);
      } else if (!matchesJob) {
        return;
      }
      if (jobId) bindSendJob(eventNote, jobId);
      forgetSendJob(eventNote, jobId);
    });

    const unsubscribeError = onWailsEvent<ChatEventFields>('chat:error', (payload) => {
      const eventNote = eventNoteId(payload);
      const jobId = eventJobId(payload);
      const pendingJobIds = sendJobsFor(eventNote);
      const matchesJob = jobId
        ? pendingJobIds.includes(jobId) || pendingJobIds.includes('')
        : pendingJobIds.length > 0;
      if (eventNote === noteIdRef.current) {
        if (!shouldApplyChatError({
          eventNoteId: eventNote,
          eventThreadId: eventThreadId(payload),
          eventJobId: jobId,
          noteId: noteIdRef.current,
          acceptedThreadId: threadIdRef.current,
          pendingSend: pendingJobIds.length > 0,
          pendingJobIds,
        })) return;
        setErrorText(eventErrorMessage(payload));
      } else if (!matchesJob) {
        return;
      }
      if (jobId) bindSendJob(eventNote, jobId);
      forgetSendJob(eventNote, jobId);
    });

    const unsubscribeActionDone = onWailsEvent<ChatEventFields>('chat:action:done', (payload) => {
      const eventNote = eventNoteId(payload);
      if (!shouldApplyChatAction({
        eventNoteId: eventNote,
        eventJobId: eventJobId(payload),
        pendingJobForEventNote: hasActionJob(eventNote) ? actionJobFor(eventNote) : undefined,
      })) return;
      forgetActionJob(eventNote);
      if (eventNote === noteIdRef.current) setActionBusy(false);
      applyHeldOrDoneAction(payload, eventNote);
    });

    const unsubscribeActionError = onWailsEvent<ChatEventFields>('chat:action:error', (payload) => {
      const eventNote = eventNoteId(payload);
      if (!shouldApplyChatAction({
        eventNoteId: eventNote,
        eventJobId: eventJobId(payload),
        pendingJobForEventNote: hasActionJob(eventNote) ? actionJobFor(eventNote) : undefined,
      })) return;
      forgetActionJob(eventNote);
      if (eventNote === noteIdRef.current) {
        setActionBusy(false);
        setErrorText(eventErrorMessage(payload) === t('chat.chatFailed') ? t('chat.chatActionFailed') : eventErrorMessage(payload));
        return;
      }
      holdActionResult(eventNote, 'error', payload);
    });

    return () => {
      unsubscribeToken();
      unsubscribeDone();
      unsubscribeError();
      unsubscribeActionDone();
      unsubscribeActionError();
    };
  }, [applyHeldOrDoneAction, refreshAfterJob]);

  const trimmedSelection = selection.trim();
  const sendDisabled = !ollamaReady || !input.trim();
  const actionDisabled = !ollamaReady || actionBusy;

  async function handleSend() {
    const text = input.trim();
    if (!text || !ollamaReady) return;
    const sentFor = noteId;
    setInput('');
    setErrorText('');
    setMessages((current) => [...current, {id: -Date.now(), role: 'user', body: text}]);
    localChatRef.current = true;
    loadGenRef.current += 1;
    rememberSendJob(sentFor, '');
    try {
      const jobId = await StartChat(sentFor, modelID, mode, text, trimmedSelection);
      bindSendJob(sentFor, String(jobId ?? ''));
    } catch (err) {
      forgetSendJob(sentFor, '');
      if (noteIdRef.current !== sentFor) return;
      setErrorText(err instanceof Error ? err.message : t('chat.sendFailed'));
    }
  }

  async function runAction(kind: string) {
    if (actionDisabled) return;
    const startedFor = noteId;
    const selectionError = actionSelectionError(kind, trimmedSelection, noteBody);
    if (selectionError) {
      setSelectionMessage(selectionError);
      return;
    }
    setSelectionMessage('');
    setErrorText('');
    setProposal(null);
    setActionBusy(true);
    rememberActionJob(startedFor, '');
    try {
      const jobId = await ProposeChatAction(startedFor, kind, actionSelectionArg(kind, trimmedSelection, noteBody));
      rememberActionJob(startedFor, String(jobId ?? ''));
    } catch (err) {
      forgetActionJob(startedFor);
      if (noteIdRef.current !== startedFor) return;
      setActionBusy(false);
      setErrorText(err instanceof Error ? err.message : t('chat.runActionFailed'));
    }
  }

  async function handleConfirmFlashcards() {
    if (!proposal || proposal.kind !== ACTION_DRAFT) return;
    const startedFor = noteId;
    setActionBusy(true);
    setErrorText('');
    try {
      await ConfirmChatFlashcards(startedFor, proposal.id);
      if (noteIdRef.current !== startedFor) return;
      setProposal(null);
    } catch (err) {
      if (noteIdRef.current !== startedFor) return;
      setErrorText(err instanceof Error ? err.message : t('chat.confirmFailed'));
    } finally {
      if (noteIdRef.current === startedFor) setActionBusy(false);
    }
  }

  return {
    messages,
    mode,
    setMode,
    input,
    setInput,
    errorText,
    proposal,
    setProposal,
    selectionMessage,
    actionBusy,
    sendDisabled,
    actionDisabled,
    handleSend,
    handleConfirmFlashcards,
    summarizeSelection: () => runAction(ACTION_SUMMARIZE),
    explainSelection: () => runAction(ACTION_EXPLAIN),
    draftFlashcards: () => runAction(ACTION_DRAFT),
    startQuiz: () => runAction(ACTION_QUIZ),
  };
}
