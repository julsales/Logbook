import {useCallback, useEffect, useRef, useState} from 'react';
import {
  ConfirmChatFlashcards,
  ListChatMessages,
  ProposeChatAction,
  RecommendedChatModel,
  StartChat,
} from '../../wailsjs/go/main/App';
import {onWailsEvent} from '../lib/wailsEvents';
import type {QuizStart} from './types';
import {
  ACTION_DRAFT,
  ACTION_EXPLAIN,
  ACTION_QUIZ,
  ACTION_SUMMARIZE,
  actionSelectionArg,
  actionSelectionError,
  applyChatDone,
  applyChatToken,
  beginPendingSend,
  bindThreadId,
  eventErrorMessage,
  eventJobId,
  eventMessageId,
  eventNoteId,
  eventThreadId,
  eventToken,
  finishPendingSend,
  hasPendingSend,
  normalizeMessages,
  normalizeProposal,
  normalizeQuizStart,
  shouldApplyChatAction,
  shouldApplyChatError,
  shouldApplyChatStream,
  threadIdFromMessages,
  type ChatEventFields,
  type ChatMessage,
  type ChatMode,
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
  const pendingSendCountRef = useRef(0);
  const pendingJobRef = useRef('');
  const pendingActionNoteRef = useRef(0);
  const loadGenRef = useRef(0);
  const localChatRef = useRef(false);
  const onQuizStartedRef = useRef(onQuizStarted);
  noteIdRef.current = noteId;
  onQuizStartedRef.current = onQuizStarted;

  const resetTransientState = useCallback(() => {
    setMessages([]);
    setInput('');
    setErrorText('');
    setProposal(null);
    setSelectionMessage('');
    setActionBusy(false);
    threadIdRef.current = 0;
    pendingSendCountRef.current = 0;
    pendingJobRef.current = '';
    pendingActionNoteRef.current = 0;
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
      setMessages(loaded);
      threadIdRef.current = threadIdFromMessages(loaded);
    } catch {
      if (noteIdRef.current !== forNote) return;
      if (gen !== loadGenRef.current) return;
      if (localChatRef.current) return;
      setMessages([]);
      threadIdRef.current = 0;
    }
  }, []);

  useEffect(() => {
    resetTransientState();
    void RecommendedChatModel().then((model) => {
      if (model) setModelID(model);
    });
    void loadMessages(noteId);
  }, [loadMessages, noteId, resetTransientState]);

  useEffect(() => {
    const unsubscribeToken = onWailsEvent<ChatEventFields>('chat:token', (payload) => {
      const threadId = eventThreadId(payload);
      const messageId = eventMessageId(payload);
      const token = eventToken(payload);
      if (!messageId || !token) return;
      if (!shouldApplyChatStream({
        eventNoteId: eventNoteId(payload),
        eventThreadId: threadId,
        noteId: noteIdRef.current,
        acceptedThreadId: threadIdRef.current,
        pendingSend: hasPendingSend(pendingSendCountRef.current),
      })) return;
      threadIdRef.current = bindThreadId(threadIdRef.current, threadId);
      setMessages((current) => applyChatToken(current, messageId, token));
    });

    const unsubscribeDone = onWailsEvent<ChatEventFields>('chat:done', (payload) => {
      const threadId = eventThreadId(payload);
      const messageId = eventMessageId(payload);
      if (!messageId) return;
      if (!shouldApplyChatStream({
        eventNoteId: eventNoteId(payload),
        eventThreadId: threadId,
        noteId: noteIdRef.current,
        acceptedThreadId: threadIdRef.current,
        pendingSend: hasPendingSend(pendingSendCountRef.current),
      })) return;
      threadIdRef.current = bindThreadId(threadIdRef.current, threadId);
      pendingSendCountRef.current = finishPendingSend(pendingSendCountRef.current);
      setMessages((current) => applyChatDone(current, messageId));
    });

    const unsubscribeError = onWailsEvent<ChatEventFields>('chat:error', (payload) => {
      if (!shouldApplyChatError({
        eventNoteId: eventNoteId(payload),
        eventThreadId: eventThreadId(payload),
        noteId: noteIdRef.current,
        acceptedThreadId: threadIdRef.current,
        pendingSend: hasPendingSend(pendingSendCountRef.current),
      })) return;
      pendingSendCountRef.current = finishPendingSend(pendingSendCountRef.current);
      setErrorText(eventErrorMessage(payload));
    });

    const unsubscribeActionDone = onWailsEvent<ChatEventFields>('chat:action:done', (payload) => {
      if (!shouldApplyChatAction({
        eventNoteId: eventNoteId(payload),
        eventJobId: eventJobId(payload),
        noteId: noteIdRef.current,
        pendingJobId: pendingJobRef.current,
        pendingNoteId: pendingActionNoteRef.current,
      })) return;
      pendingJobRef.current = '';
      pendingActionNoteRef.current = 0;
      setActionBusy(false);
      const kind = String(payload?.kind ?? payload?.Kind ?? '');
      if (kind === ACTION_QUIZ) {
        const quiz = normalizeQuizStart(payload?.quiz ?? payload?.Quiz);
        if (quiz) {
          onQuizStartedRef.current?.(quiz);
          return;
        }
        setErrorText('Quiz started, but no questions were returned.');
        return;
      }
      setProposal(normalizeProposal(payload));
    });

    const unsubscribeActionError = onWailsEvent<ChatEventFields>('chat:action:error', (payload) => {
      if (!shouldApplyChatAction({
        eventNoteId: eventNoteId(payload),
        eventJobId: eventJobId(payload),
        noteId: noteIdRef.current,
        pendingJobId: pendingJobRef.current,
        pendingNoteId: pendingActionNoteRef.current,
      })) return;
      pendingJobRef.current = '';
      pendingActionNoteRef.current = 0;
      setActionBusy(false);
      setErrorText(eventErrorMessage(payload) === 'Chat failed.' ? 'Chat action failed.' : eventErrorMessage(payload));
    });

    return () => {
      unsubscribeToken();
      unsubscribeDone();
      unsubscribeError();
      unsubscribeActionDone();
      unsubscribeActionError();
    };
  }, []);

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
    pendingSendCountRef.current = beginPendingSend(pendingSendCountRef.current);
    try {
      await StartChat(sentFor, modelID, mode, text, trimmedSelection);
    } catch (err) {
      if (noteIdRef.current !== sentFor) return;
      pendingSendCountRef.current = finishPendingSend(pendingSendCountRef.current);
      setErrorText(err instanceof Error ? err.message : 'Could not send message.');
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
    pendingActionNoteRef.current = startedFor;
    pendingJobRef.current = '';
    try {
      const jobId = await ProposeChatAction(startedFor, kind, actionSelectionArg(kind, trimmedSelection, noteBody));
      if (noteIdRef.current !== startedFor) return;
      pendingJobRef.current = String(jobId ?? '');
    } catch (err) {
      if (noteIdRef.current !== startedFor) return;
      pendingJobRef.current = '';
      pendingActionNoteRef.current = 0;
      setActionBusy(false);
      setErrorText(err instanceof Error ? err.message : 'Could not run chat action.');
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
      setErrorText(err instanceof Error ? err.message : 'Could not confirm flashcards.');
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
