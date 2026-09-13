import '@testing-library/jest-dom/vitest';
import {cleanup, render, screen, waitFor} from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import {afterEach, beforeAll, describe, expect, it, vi} from 'vitest';
import {AIPanel} from '../components/AIPanel';
import {SideChat} from '../components/SideChat';
import {aiPanel} from '../components/classes';
import {resetChatSession} from '../components/sideChatModel';
import {emitWailsEvent, resetWailsEventMock} from './wailsEventMock';

const mocks = vi.hoisted(() => ({
  confirmChatFlashcards: vi.fn(),
  createFlashcard: vi.fn(),
  draftFlashcards: vi.fn(),
  explainSelection: vi.fn(),
  generateNoteSummary: vi.fn(),
  getNoteSummary: vi.fn(),
  listChatMessages: vi.fn(),
  proposeChatAction: vi.fn(),
  recommendedChatModel: vi.fn(),
  startChat: vi.fn(),
  summarizeSelection: vi.fn(),
  updateNoteSummary: vi.fn(),
}));

vi.mock('../lib/wailsEvents', async () => {
  const mock = await import('./wailsEventMock');
  return {
    onWailsEvent: mock.onWailsEvent,
  };
});

vi.mock('../../wailsjs/go/main/App', () => ({
  ConfirmChatFlashcards: mocks.confirmChatFlashcards,
  CreateFlashcard: mocks.createFlashcard,
  DraftFlashcards: mocks.draftFlashcards,
  ExplainSelection: mocks.explainSelection,
  GenerateNoteSummary: mocks.generateNoteSummary,
  GetNoteSummary: mocks.getNoteSummary,
  ListChatMessages: mocks.listChatMessages,
  ProposeChatAction: mocks.proposeChatAction,
  RecommendedChatModel: mocks.recommendedChatModel,
  StartChat: mocks.startChat,
  SummarizeSelection: mocks.summarizeSelection,
  UpdateNoteSummary: mocks.updateNoteSummary,
}));

beforeAll(() => {
  (globalThis as {ResizeObserver?: typeof ResizeObserver}).ResizeObserver = class {
    observe() {}
    unobserve() {}
    disconnect() {}
  };
});

afterEach(() => {
  cleanup();
  vi.clearAllMocks();
  resetWailsEventMock();
  resetChatSession();
  mocks.getNoteSummary.mockResolvedValue({NoteID: 41, Markdown: '', Stale: false});
  mocks.recommendedChatModel.mockResolvedValue('gemma3:4b');
  mocks.listChatMessages.mockResolvedValue([]);
  mocks.startChat.mockResolvedValue('job-1');
  mocks.proposeChatAction.mockResolvedValue('job-1');
  mocks.confirmChatFlashcards.mockResolvedValue(undefined);
});

mocks.getNoteSummary.mockResolvedValue({NoteID: 41, Markdown: '', Stale: false});
mocks.recommendedChatModel.mockResolvedValue('gemma3:4b');
mocks.listChatMessages.mockResolvedValue([]);

async function finishChatAction(payload: Record<string, unknown>) {
  await waitFor(() => {
    expect(mocks.proposeChatAction).toHaveBeenCalled();
  });
  emitWailsEvent('chat:action:done', payload);
}

describe('SideChat disabled state', () => {
  it('shows disabled copy and disables Send and Draft flashcards when Ollama is not ready', async () => {
    render(<SideChat noteId={41} open ollamaReady={false} selection="" noteBody="" />);

    expect(await screen.findByText(/local ai is not ready/i)).toBeInTheDocument();
    expect(screen.getByRole('button', {name: 'Send'})).toBeDisabled();
    expect(screen.getByRole('button', {name: 'Draft flashcards'})).toBeDisabled();
    expect(screen.getByRole('button', {name: 'Ask'})).toBeDisabled();
    expect(screen.getByRole('button', {name: 'Explain'})).toBeDisabled();
    expect(screen.getByRole('button', {name: 'Socratic'})).toBeDisabled();
  });
});

describe('SideChat empty state', () => {
  it('shows empty state when ListChatMessages returns no rows', async () => {
    render(<SideChat noteId={41} open ollamaReady selection="" noteBody="" />);

    expect(await screen.findByText("Ask a question about the note you're reading.")).toBeInTheDocument();
    expect(mocks.listChatMessages).toHaveBeenCalledWith(41);
  });
});

describe('SideChat send', () => {
  it('calls StartChat with noteId, model, ask mode, text, and selection then clears input', async () => {
    const user = userEvent.setup();
    render(<SideChat noteId={41} open ollamaReady selection="ATP" noteBody="Body text" />);

    const input = await screen.findByPlaceholderText('Ask about this note…');
    await user.type(input, 'What is ATP?');
    await user.click(screen.getByRole('button', {name: 'Send'}));

    await waitFor(() => {
      expect(mocks.startChat).toHaveBeenCalledWith(41, 'gemma3:4b', 'ask', 'What is ATP?', 'ATP');
    });
    expect(input).toHaveValue('');
    expect(screen.getByText('What is ATP?')).toBeInTheDocument();
  });

  it('sends with explain mode after switching modes', async () => {
    const user = userEvent.setup();
    render(<SideChat noteId={41} open ollamaReady selection="" noteBody="" />);

    await user.click(await screen.findByRole('button', {name: 'Explain'}));
    const input = screen.getByPlaceholderText('Ask about this note…');
    await user.type(input, 'Explain mitochondria');
    await user.click(screen.getByRole('button', {name: 'Send'}));

    await waitFor(() => {
      expect(mocks.startChat).toHaveBeenCalledWith(41, 'gemma3:4b', 'explain', 'Explain mitochondria', '');
    });
  });
});

describe('SideChat streaming', () => {
  it('appends streamed tokens into the assistant bubble', async () => {
    const user = userEvent.setup();
    render(<SideChat noteId={41} open ollamaReady selection="" noteBody="" />);

    const input = await screen.findByPlaceholderText('Ask about this note…');
    await user.type(input, 'Hello?');
    await user.click(screen.getByRole('button', {name: 'Send'}));

    emitWailsEvent('chat:token', {threadId: 1, messageId: 2, noteId: 41, token: 'Hello '});
    emitWailsEvent('chat:token', {threadId: 1, messageId: 2, noteId: 41, token: 'world'});
    emitWailsEvent('chat:done', {threadId: 1, messageId: 2, noteId: 41});

    await waitFor(() => {
      expect(screen.getByText('Hello world')).toBeInTheDocument();
    });
  });

  it('does not append tokens or errors from another note after the drawer switches notes', async () => {
    mocks.listChatMessages.mockImplementation(async (id: number) => {
      if (id === 41) return [{id: 1, threadId: 10, role: 'assistant', body: 'A body'}];
      return [{id: 5, threadId: 20, role: 'assistant', body: 'B body'}];
    });

    const {rerender} = render(<SideChat noteId={41} open ollamaReady selection="" noteBody="" />);
    expect(await screen.findByText('A body')).toBeInTheDocument();

    rerender(<SideChat noteId={42} open ollamaReady selection="" noteBody="" />);
    expect(await screen.findByText('B body')).toBeInTheDocument();

    emitWailsEvent('chat:token', {threadId: 10, messageId: 1, noteId: 41, token: ' leaked'});
    emitWailsEvent('chat:error', {threadId: 10, noteId: 41, message: 'Note A failed'});

    await waitFor(() => {
      expect(screen.queryByText(/leaked/)).not.toBeInTheDocument();
    });
    expect(screen.queryByText('Note A failed')).not.toBeInTheDocument();
    expect(screen.getByText('B body')).toBeInTheDocument();
  });

  it('does not bind another note\'s tokens after switching notes and sending', async () => {
    mocks.listChatMessages.mockImplementation(async (id: number) => {
      if (id === 41) return [{id: 1, threadId: 10, role: 'assistant', body: 'A body'}];
      return [];
    });
    const user = userEvent.setup();
    const {rerender} = render(<SideChat noteId={41} open ollamaReady selection="" noteBody="" />);
    expect(await screen.findByText('A body')).toBeInTheDocument();

    rerender(<SideChat noteId={42} open ollamaReady selection="" noteBody="" />);
    expect(await screen.findByText(/ask a question/i)).toBeInTheDocument();

    const input = screen.getByPlaceholderText('Ask about this note…');
    await user.type(input, 'Note B question');
    await user.click(screen.getByRole('button', {name: 'Send'}));
    expect(screen.getByText('Note B question')).toBeInTheDocument();

    emitWailsEvent('chat:token', {threadId: 10, messageId: 1, noteId: 41, token: ' leaked'});
    expect(screen.queryByText(/leaked/)).not.toBeInTheDocument();

    emitWailsEvent('chat:token', {threadId: 20, messageId: 8, noteId: 42, token: 'B reply'});
    expect(await screen.findByText('B reply')).toBeInTheDocument();
    expect(screen.queryByText(/leaked/)).not.toBeInTheDocument();
    expect(screen.getByText('Note B question')).toBeInTheDocument();
  });

  it('does not append tokens onto loaded complete replies without a pending send', async () => {
    mocks.listChatMessages.mockResolvedValue([
      {id: 2, threadId: 10, role: 'assistant', body: 'Hello world'},
    ]);
    render(<SideChat noteId={41} open ollamaReady selection="" noteBody="" />);
    expect(await screen.findByText('Hello world')).toBeInTheDocument();

    emitWailsEvent('chat:token', {threadId: 10, messageId: 2, noteId: 41, token: ' extra'});
    emitWailsEvent('chat:done', {threadId: 10, messageId: 2, noteId: 41});

    expect(screen.getByText('Hello world')).toBeInTheDocument();
    expect(screen.queryByText(/extra/)).not.toBeInTheDocument();
  });

  it('keeps the second reply after the first in-flight send completes', async () => {
    mocks.startChat.mockResolvedValueOnce('job-a').mockResolvedValueOnce('job-b');
    const user = userEvent.setup();
    render(<SideChat noteId={41} open ollamaReady selection="" noteBody="" />);

    const input = await screen.findByPlaceholderText('Ask about this note…');
    await user.type(input, 'First?');
    await user.click(screen.getByRole('button', {name: 'Send'}));
    await user.type(input, 'Second?');
    await user.click(screen.getByRole('button', {name: 'Send'}));

    expect(screen.getByText('First?')).toBeInTheDocument();
    expect(screen.getByText('Second?')).toBeInTheDocument();
    await waitFor(() => {
      expect(mocks.startChat).toHaveBeenCalledTimes(2);
    });

    emitWailsEvent('chat:token', {threadId: 1, messageId: 2, noteId: 41, jobId: 'job-a', token: 'Reply A'});
    emitWailsEvent('chat:done', {threadId: 1, messageId: 2, noteId: 41, jobId: 'job-a'});
    emitWailsEvent('chat:token', {threadId: 1, messageId: 4, noteId: 41, jobId: 'job-b', token: 'Reply B'});
    emitWailsEvent('chat:done', {threadId: 1, messageId: 4, noteId: 41, jobId: 'job-b'});

    expect(await screen.findByText('Reply A')).toBeInTheDocument();
    expect(screen.getByText('Reply B')).toBeInTheDocument();
  });

  it('keeps the second stream when the first in-flight send errors', async () => {
    mocks.startChat.mockResolvedValueOnce('job-a').mockResolvedValueOnce('job-b');
    const user = userEvent.setup();
    render(<SideChat noteId={41} open ollamaReady selection="" noteBody="" />);

    const input = await screen.findByPlaceholderText('Ask about this note…');
    await user.type(input, 'First?');
    await user.click(screen.getByRole('button', {name: 'Send'}));
    await user.type(input, 'Second?');
    await user.click(screen.getByRole('button', {name: 'Send'}));
    await waitFor(() => {
      expect(mocks.startChat).toHaveBeenCalledTimes(2);
    });

    emitWailsEvent('chat:error', {noteId: 41, jobId: 'job-a', message: 'chat send failed'});
    emitWailsEvent('chat:token', {threadId: 1, messageId: 4, noteId: 41, jobId: 'job-b', token: 'Reply B'});
    emitWailsEvent('chat:done', {threadId: 1, messageId: 4, noteId: 41, jobId: 'job-b'});

    expect(await screen.findByText('Reply B')).toBeInTheDocument();
    expect(screen.getByText('Second?')).toBeInTheDocument();
  });
});

describe('SideChat note changes', () => {
  it('ignores ListChatMessages that resolve after switching notes', async () => {
    let resolveA!: (value: unknown) => void;
    mocks.listChatMessages
      .mockImplementationOnce(() => new Promise((resolve) => {
        resolveA = resolve;
      }))
      .mockResolvedValueOnce([{id: 5, threadId: 20, role: 'user', body: 'Note B question'}]);

    const {rerender} = render(<SideChat noteId={41} open ollamaReady selection="" noteBody="" />);
    rerender(<SideChat noteId={42} open ollamaReady selection="" noteBody="" />);

    expect(await screen.findByText('Note B question')).toBeInTheDocument();
    resolveA([{id: 1, threadId: 10, role: 'user', body: 'Note A question'}]);

    await waitFor(() => {
      expect(screen.queryByText('Note A question')).not.toBeInTheDocument();
    });
    expect(screen.getByText('Note B question')).toBeInTheDocument();
  });

  it('ignores ListChatMessages that resolve after a local send', async () => {
    let resolveHistory!: (value: unknown) => void;
    mocks.listChatMessages.mockImplementation(() => new Promise((resolve) => {
      resolveHistory = resolve;
    }));
    const user = userEvent.setup();
    render(<SideChat noteId={41} open ollamaReady selection="" noteBody="" />);
    await waitFor(() => {
      expect(mocks.listChatMessages).toHaveBeenCalledWith(41);
    });

    const input = await screen.findByPlaceholderText('Ask about this note…');
    await user.type(input, 'What is ATP?');
    await user.click(screen.getByRole('button', {name: 'Send'}));
    expect(screen.getByText('What is ATP?')).toBeInTheDocument();

    resolveHistory([{id: 1, threadId: 10, role: 'assistant', body: 'Stale history'}]);

    await waitFor(() => {
      expect(screen.queryByText('Stale history')).not.toBeInTheDocument();
    });
    expect(screen.getByText('What is ATP?')).toBeInTheDocument();
  });

  it('clears a draft preview when the open note changes', async () => {
    const user = userEvent.setup();
    const {rerender} = render(<SideChat noteId={41} open ollamaReady selection="" noteBody="Note body" />);

    await user.click(await screen.findByRole('button', {name: 'Draft flashcards'}));
    await finishChatAction({
      jobId: 'job-1',
      id: 9,
      noteId: 41,
      kind: 'draft_flashcards',
      markdown: 'Q: Term\nA: Def',
    });
    expect(await screen.findByText(/Q: Term/)).toBeInTheDocument();

    rerender(<SideChat noteId={42} open ollamaReady selection="" noteBody="Other body" />);
    expect(screen.queryByText(/Q: Term/)).not.toBeInTheDocument();

    emitWailsEvent('chat:action:done', {
      jobId: 'job-1',
      id: 9,
      noteId: 41,
      kind: 'draft_flashcards',
      markdown: 'Q: Late\nA: Nope',
    });
    expect(screen.queryByText(/Q: Late/)).not.toBeInTheDocument();
  });

  it('applies in-flight tokens after leaving a note and returning before persist', async () => {
    mocks.startChat.mockResolvedValue('job-a');
    const user = userEvent.setup();
    const {rerender} = render(<SideChat noteId={41} open ollamaReady selection="" noteBody="" />);

    const input = await screen.findByPlaceholderText('Ask about this note…');
    await user.type(input, 'What is ATP?');
    await user.click(screen.getByRole('button', {name: 'Send'}));
    await waitFor(() => {
      expect(mocks.startChat).toHaveBeenCalledWith(41, 'gemma3:4b', 'ask', 'What is ATP?', '');
    });

    rerender(<SideChat noteId={42} open ollamaReady selection="" noteBody="" />);
    expect(await screen.findByText(/ask a question/i)).toBeInTheDocument();

    rerender(<SideChat noteId={41} open ollamaReady selection="" noteBody="" />);
    expect(await screen.findByText(/ask a question/i)).toBeInTheDocument();

    emitWailsEvent('chat:token', {threadId: 10, messageId: 8, noteId: 41, jobId: 'job-a', token: 'ATP is energy.'});
    emitWailsEvent('chat:done', {threadId: 10, messageId: 8, noteId: 41, jobId: 'job-a'});

    expect(await screen.findByText('ATP is energy.')).toBeInTheDocument();
  });

  it('does not let a delayed history load wipe in-flight tokens after returning to a note', async () => {
    mocks.startChat.mockResolvedValue('job-a');
    const user = userEvent.setup();
    const {rerender} = render(<SideChat noteId={41} open ollamaReady selection="" noteBody="" />);

    const input = await screen.findByPlaceholderText('Ask about this note…');
    await user.type(input, 'What is ATP?');
    await user.click(screen.getByRole('button', {name: 'Send'}));
    await waitFor(() => {
      expect(mocks.startChat).toHaveBeenCalledWith(41, 'gemma3:4b', 'ask', 'What is ATP?', '');
    });

    rerender(<SideChat noteId={42} open ollamaReady selection="" noteBody="" />);
    expect(await screen.findByText(/ask a question/i)).toBeInTheDocument();

    let resolveReturn!: (value: unknown) => void;
    mocks.listChatMessages.mockImplementationOnce(() => new Promise((resolve) => {
      resolveReturn = resolve;
    }));
    rerender(<SideChat noteId={41} open ollamaReady selection="" noteBody="" />);
    emitWailsEvent('chat:token', {threadId: 10, messageId: 8, noteId: 41, jobId: 'job-a', token: 'ATP is energy.'});
    expect(await screen.findByText('ATP is energy.')).toBeInTheDocument();

    resolveReturn([]);
    await waitFor(() => {
      expect(screen.getByText('ATP is energy.')).toBeInTheDocument();
    });
  });

  it('does not let an older job steal a new send after switching notes', async () => {
    mocks.startChat.mockResolvedValueOnce('job-a').mockResolvedValueOnce('job-b');
    const user = userEvent.setup();
    const {rerender} = render(<SideChat noteId={41} open ollamaReady selection="" noteBody="" />);

    const input = await screen.findByPlaceholderText('Ask about this note…');
    await user.type(input, 'Note A question');
    await user.click(screen.getByRole('button', {name: 'Send'}));
    await waitFor(() => {
      expect(mocks.startChat).toHaveBeenCalledWith(41, 'gemma3:4b', 'ask', 'Note A question', '');
    });

    rerender(<SideChat noteId={42} open ollamaReady selection="" noteBody="" />);
    const inputB = await screen.findByPlaceholderText('Ask about this note…');
    await user.type(inputB, 'Note B question');
    await user.click(screen.getByRole('button', {name: 'Send'}));
    await waitFor(() => {
      expect(mocks.startChat).toHaveBeenCalledWith(42, 'gemma3:4b', 'ask', 'Note B question', '');
    });

    emitWailsEvent('chat:done', {threadId: 10, messageId: 2, noteId: 41, jobId: 'job-a'});
    emitWailsEvent('chat:token', {threadId: 20, messageId: 8, noteId: 42, jobId: 'job-b', token: 'B reply'});

    expect(await screen.findByText('B reply')).toBeInTheDocument();
    expect(screen.queryByText('Note A question')).not.toBeInTheDocument();
    expect(screen.getByText('Note B question')).toBeInTheDocument();
  });
});

describe('SideChat flashcard confirm', () => {
  it('proposes draft flashcards, confirms via ConfirmChatFlashcards, and never calls CreateFlashcard', async () => {
    const user = userEvent.setup();
    render(<SideChat noteId={41} open ollamaReady selection="" noteBody="Note body" />);

    await user.click(await screen.findByRole('button', {name: 'Draft flashcards'}));
    await waitFor(() => {
      expect(mocks.proposeChatAction).toHaveBeenCalledWith(41, 'draft_flashcards', 'Note body');
    });
    await finishChatAction({
      jobId: 'job-1',
      id: 9,
      noteId: 41,
      kind: 'draft_flashcards',
      markdown: 'Q: Term\nA: Def',
    });
    expect(await screen.findByText(/Q: Term/)).toBeInTheDocument();

    await user.click(screen.getByRole('button', {name: 'Confirm'}));

    await waitFor(() => {
      expect(mocks.confirmChatFlashcards).toHaveBeenCalledWith(41, 9);
    });
    expect(mocks.createFlashcard).not.toHaveBeenCalled();
  });

  it('dismisses the flashcard preview without confirming', async () => {
    const user = userEvent.setup();
    render(<SideChat noteId={41} open ollamaReady selection="" noteBody="Note body" />);

    await user.click(await screen.findByRole('button', {name: 'Draft flashcards'}));
    await finishChatAction({
      jobId: 'job-1',
      id: 9,
      noteId: 41,
      kind: 'draft_flashcards',
      markdown: 'Q: Term\nA: Def',
    });
    expect(await screen.findByText(/Q: Term/)).toBeInTheDocument();

    await user.click(screen.getByRole('button', {name: 'Dismiss'}));
    expect(screen.queryByText('Q: Term')).not.toBeInTheDocument();
    expect(mocks.confirmChatFlashcards).not.toHaveBeenCalled();
  });

  it('shows a draft preview after it finishes while another note is open', async () => {
    const user = userEvent.setup();
    const {rerender} = render(<SideChat noteId={41} open ollamaReady selection="" noteBody="Note body" />);

    await user.click(await screen.findByRole('button', {name: 'Draft flashcards'}));
    await waitFor(() => {
      expect(mocks.proposeChatAction).toHaveBeenCalledWith(41, 'draft_flashcards', 'Note body');
    });

    rerender(<SideChat noteId={42} open ollamaReady selection="" noteBody="Other body" />);
    emitWailsEvent('chat:action:done', {
      jobId: 'job-1',
      id: 9,
      noteId: 41,
      kind: 'draft_flashcards',
      markdown: 'Q: Held\nA: Card',
    });
    expect(screen.queryByText(/Q: Held/)).not.toBeInTheDocument();

    rerender(<SideChat noteId={41} open ollamaReady selection="" noteBody="Note body" />);
    expect(await screen.findByText(/Q: Held/)).toBeInTheDocument();
  });

  it('does not show Confirm for summarize selection previews', async () => {
    const user = userEvent.setup();
    render(<SideChat noteId={41} open ollamaReady selection="ATP stores energy" noteBody="Body" />);

    await user.click(await screen.findByRole('button', {name: 'Summarize selection'}));
    await finishChatAction({
      jobId: 'job-1',
      id: 4,
      noteId: 41,
      kind: 'summarize_selection',
      markdown: 'Selection summary preview',
    });
    expect(await screen.findByText('Selection summary preview')).toBeInTheDocument();
    expect(screen.queryByRole('button', {name: 'Confirm'})).not.toBeInTheDocument();
    expect(screen.getByRole('button', {name: 'Dismiss'})).toBeInTheDocument();
    expect(mocks.confirmChatFlashcards).not.toHaveBeenCalled();
    expect(mocks.createFlashcard).not.toHaveBeenCalled();
  });
});

describe('SideChat quiz handoff', () => {
  it('passes the committed quiz to onQuizStarted instead of discarding it', async () => {
    const onQuizStarted = vi.fn();
    const user = userEvent.setup();
    const quiz = {
      attempt: {id: 77, noteId: 41, score: 0, total: 1},
      questions: [{id: 1, attemptId: 77, prompt: 'What is ATP?', answer: 'energy', sortOrder: 0}],
    };
    render(<SideChat noteId={41} open ollamaReady selection="" noteBody="" onQuizStarted={onQuizStarted} />);

    await user.click(await screen.findByRole('button', {name: 'Start quiz'}));
    await finishChatAction({
      jobId: 'job-1',
      id: 0,
      noteId: 41,
      kind: 'start_quiz',
      markdown: '',
      quiz,
    });

    await waitFor(() => {
      expect(onQuizStarted).toHaveBeenCalledTimes(1);
    });
    expect(onQuizStarted.mock.calls[0][0].attempt.id).toBe(77);
    expect(onQuizStarted.mock.calls[0][0].questions[0].prompt).toBe('What is ATP?');
    expect(screen.queryByText('Quiz started.')).not.toBeInTheDocument();
  });

  it('hands off a quiz that finishes while another note is open', async () => {
    const onQuizStarted = vi.fn();
    const user = userEvent.setup();
    const quiz = {
      attempt: {id: 88, noteId: 41, score: 0, total: 1},
      questions: [{id: 1, attemptId: 88, prompt: 'Held quiz question', answer: 'ATP', sortOrder: 0}],
    };
    const {rerender} = render(<SideChat noteId={41} open ollamaReady selection="" noteBody="" onQuizStarted={onQuizStarted} />);

    await user.click(await screen.findByRole('button', {name: 'Start quiz'}));
    await waitFor(() => {
      expect(mocks.proposeChatAction).toHaveBeenCalledWith(41, 'start_quiz', '');
    });

    rerender(<SideChat noteId={42} open ollamaReady selection="" noteBody="" onQuizStarted={onQuizStarted} />);
    emitWailsEvent('chat:action:done', {
      jobId: 'job-1',
      id: 0,
      noteId: 41,
      kind: 'start_quiz',
      markdown: '',
      quiz,
    });

    await waitFor(() => {
      expect(onQuizStarted).toHaveBeenCalledTimes(1);
    });
    expect(onQuizStarted.mock.calls[0][0].questions[0].prompt).toBe('Held quiz question');
  });
});

describe('SideChat untrusted markdown', () => {
  it('does not produce a navigable javascript or protocol-relative href from assistant markdown', async () => {
    mocks.listChatMessages.mockResolvedValue([
      {id: 1, role: 'assistant', body: '[pwn](javascript:alert(1))'},
      {id: 2, role: 'assistant', body: '[pwn](//evil.example)'},
    ]);

    render(<SideChat noteId={41} open ollamaReady selection="" noteBody="" />);

    expect(await screen.findAllByText(/pwn/)).toHaveLength(2);
    const messages = screen.getByLabelText('Chat messages');
    expect(messages.querySelector('a[href^="javascript:"]')).toBeNull();
    expect(messages.querySelector('a[href*="javascript:"]')).toBeNull();
    expect(messages.innerHTML).not.toMatch(/javascript:/i);
    for (const anchor of Array.from(messages.querySelectorAll('a'))) {
      const href = anchor.getAttribute('href') ?? '';
      expect(href).not.toMatch(/^\/\//);
      expect(href.toLowerCase()).not.toContain('javascript:');
    }
  });
});

describe('AIPanel chat tab', () => {
  it('renders SideChat with Ask AI title when chat tab is active', async () => {
    render(<AIPanel noteId={41} open ollamaReady={false} initialTab="chat" onClose={() => {}} />);

    expect(await screen.findByRole('heading', {name: 'Ask AI about this note'})).toBeInTheDocument();
    expect(screen.getByRole('tab', {name: 'Chat', selected: true})).toBeInTheDocument();
  });

  it('uses aiPanel responsive classes on the drawer', async () => {
    render(<AIPanel noteId={41} open ollamaReady={false} initialTab="chat" onClose={() => {}} />);

    const drawer = await screen.findByRole('complementary', {name: 'AI study panel'});
    expect(drawer.className).toContain('sm:w-[340px]');
    expect(drawer.className).toContain('max-sm:inset-x-0');
    expect(aiPanel).toMatch(/sm:w-\[340px\]/);
    expect(aiPanel).toMatch(/max-sm:inset-x-0/);
  });

  it('keeps chat action listeners when switching to Study or closing the drawer', async () => {
    const user = userEvent.setup();
    const {rerender} = render(
      <AIPanel noteId={41} open ollamaReady selection="" noteBody="Note body" initialTab="chat" onClose={() => {}} />,
    );

    await user.click(await screen.findByRole('button', {name: 'Draft flashcards'}));
    await waitFor(() => {
      expect(mocks.proposeChatAction).toHaveBeenCalledWith(41, 'draft_flashcards', 'Note body');
    });

    await user.click(screen.getByRole('tab', {name: 'Study'}));
    emitWailsEvent('chat:action:done', {
      jobId: 'job-1',
      id: 9,
      noteId: 41,
      kind: 'draft_flashcards',
      markdown: 'Q: Term\nA: Def',
    });

    await user.click(screen.getByRole('tab', {name: 'Chat'}));
    expect(await screen.findByText(/Q: Term/)).toBeInTheDocument();

    rerender(
      <AIPanel noteId={41} open={false} ollamaReady selection="" noteBody="Note body" initialTab="chat" onClose={() => {}} />,
    );
    expect(screen.queryByRole('complementary', {name: 'AI study panel'})).not.toBeInTheDocument();

    rerender(
      <AIPanel noteId={41} open ollamaReady selection="" noteBody="Note body" initialTab="chat" onClose={() => {}} />,
    );
    expect(await screen.findByText(/Q: Term/)).toBeInTheDocument();
  });
});
