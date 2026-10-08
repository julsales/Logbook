import '@testing-library/jest-dom/vitest';
import {cleanup, render, screen, waitFor} from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import {afterEach, beforeAll, describe, expect, it, vi} from 'vitest';
import {AIPanel} from '../components/AIPanel';
import {SideChat} from '../components/SideChat';
import {aiPanel} from '../components/classes';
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
  selectedChatModel: vi.fn(),
  listChatModelChoices: vi.fn(),
  setSelectedChatModel: vi.fn(),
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
  SelectedChatModel: mocks.selectedChatModel,
  ListChatModelChoices: mocks.listChatModelChoices,
  SetSelectedChatModel: mocks.setSelectedChatModel,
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
  mocks.getNoteSummary.mockResolvedValue({NoteID: 41, Markdown: '', Stale: false});
  mocks.recommendedChatModel.mockResolvedValue('gemma3:4b');
  mocks.selectedChatModel.mockResolvedValue('gemma3:4b');
  mocks.listChatModelChoices.mockResolvedValue([{id: 'gemma3:4b', compatible: true, recommended: true}]);
  mocks.setSelectedChatModel.mockResolvedValue(undefined);
  mocks.listChatMessages.mockResolvedValue([]);
  mocks.startChat.mockResolvedValue('job-1');
  mocks.proposeChatAction.mockResolvedValue({id: 9, kind: 'draft_flashcards', markdown: 'Q: Term\nA: Def'});
  mocks.confirmChatFlashcards.mockResolvedValue(undefined);
});

mocks.getNoteSummary.mockResolvedValue({NoteID: 41, Markdown: '', Stale: false});
mocks.recommendedChatModel.mockResolvedValue('gemma3:4b');
mocks.selectedChatModel.mockResolvedValue('gemma3:4b');
mocks.listChatModelChoices.mockResolvedValue([{id: 'gemma3:4b', compatible: true, recommended: true}]);
mocks.listChatMessages.mockResolvedValue([]);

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

  it('auto-scrolls to the newest streamed content', async () => {
    const user = userEvent.setup();
    render(<SideChat noteId={41} open ollamaReady selection="ATP" noteBody="Body text" />);
    const container = await screen.findByLabelText('Chat messages');

    Object.defineProperty(container, 'scrollHeight', {
      configurable: true,
      get: () => 480,
    });

    const input = await screen.findByPlaceholderText('Ask about this note…');
    await user.type(input, 'What is ATP?');
    await user.click(screen.getByRole('button', {name: 'Send'}));

    await waitFor(() => {
      expect(container.scrollTop).toBe(480);
    });

    Object.defineProperty(container, 'scrollHeight', {
      configurable: true,
      get: () => 720,
    });

    emitWailsEvent('chat:token', {noteId: 41, messageId: 9, token: 'ATP stores energy'});

    await waitFor(() => {
      expect(container.scrollTop).toBe(720);
    });
  });

  it('follows the latest history after the note changes', async () => {
    mocks.listChatMessages
      .mockResolvedValueOnce([{id: 1, role: 'user', body: 'Old question'}])
      .mockResolvedValueOnce([{id: 2, role: 'user', body: 'New question'}]);
    const {rerender} = render(<SideChat noteId={41} open ollamaReady selection="" noteBody="" />);
    expect(await screen.findByText('Old question')).toBeInTheDocument();
    const container = screen.getByLabelText('Chat messages');
    Object.defineProperty(container, 'scrollHeight', {configurable: true, get: () => 900});
    Object.defineProperty(container, 'clientHeight', {configurable: true, get: () => 200});
    container.scrollTop = 40;
    container.dispatchEvent(new Event('scroll'));

    rerender(<SideChat noteId={42} open ollamaReady selection="" noteBody="" />);

    expect(await screen.findByText('New question')).toBeInTheDocument();
    await waitFor(() => {
      expect(container.scrollTop).toBe(900);
    });
  });

  it('removes the optimistic user message when StartChat rejects', async () => {
    mocks.startChat.mockRejectedValue(new Error('workspace not open'));
    const user = userEvent.setup();
    render(<SideChat noteId={41} open ollamaReady selection="" noteBody="" />);

    const input = await screen.findByPlaceholderText('Ask about this note…');
    await user.type(input, 'What is ATP?');
    await user.click(screen.getByRole('button', {name: 'Send'}));

    await waitFor(() => {
      expect(screen.getByRole('alert')).toHaveTextContent('workspace not open');
    });
    expect(screen.queryByText('What is ATP?')).not.toBeInTheDocument();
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

    emitWailsEvent('chat:token', {threadId: 1, messageId: 2, noteId: 41, jobId: 'job-1', token: 'Hello '});
    emitWailsEvent('chat:token', {threadId: 1, messageId: 2, noteId: 41, jobId: 'job-1', token: 'world'});
    emitWailsEvent('chat:done', {threadId: 1, messageId: 2, noteId: 41, jobId: 'job-1'});

    await waitFor(() => {
      expect(screen.getByText('Hello world')).toBeInTheDocument();
    });
  });

  it('ignores tokens and errors that belong to another note', async () => {
    const user = userEvent.setup();
    render(<SideChat noteId={41} open ollamaReady selection="" noteBody="" />);

    const input = await screen.findByPlaceholderText('Ask about this note…');
    await user.type(input, 'Hello?');
    await user.click(screen.getByRole('button', {name: 'Send'}));

    await waitFor(() => {
      expect(mocks.startChat).toHaveBeenCalled();
    });

    emitWailsEvent('chat:token', {messageId: 9, noteId: 99, token: 'Other note'});
    emitWailsEvent('chat:error', {noteId: 99, jobId: 'job-other', message: 'other note failed'});

    expect(screen.queryByText('Other note')).not.toBeInTheDocument();
    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
    expect(screen.getByText('Hello?')).toBeInTheDocument();
  });

  it('removes only the failed send when overlapping jobs error', async () => {
    mocks.startChat
      .mockResolvedValueOnce('job-1')
      .mockResolvedValueOnce('job-2');
    const user = userEvent.setup();
    render(<SideChat noteId={41} open ollamaReady selection="" noteBody="" />);

    const input = await screen.findByPlaceholderText('Ask about this note…');
    await user.type(input, 'First question');
    await user.click(screen.getByRole('button', {name: 'Send'}));
    await user.type(input, 'Second question');
    await user.click(screen.getByRole('button', {name: 'Send'}));

    await waitFor(() => {
      expect(mocks.startChat).toHaveBeenCalledTimes(2);
    });
    expect(screen.getByText('First question')).toBeInTheDocument();
    expect(screen.getByText('Second question')).toBeInTheDocument();

    emitWailsEvent('chat:error', {noteId: 41, jobId: 'job-1', message: 'first send failed'});

    await waitFor(() => {
      expect(screen.getByRole('alert')).toHaveTextContent('first send failed');
    });
    expect(screen.queryByText('First question')).not.toBeInTheDocument();
    expect(screen.getByText('Second question')).toBeInTheDocument();
  });

  it('keeps the optimistic send when a late history load finishes', async () => {
    let resolveList: ((value: unknown[]) => void) | undefined;
    mocks.listChatMessages.mockImplementation(() => new Promise((resolve) => {
      resolveList = resolve;
    }));
    const user = userEvent.setup();
    render(<SideChat noteId={41} open ollamaReady selection="" noteBody="" />);

    await waitFor(() => {
      expect(mocks.listChatMessages).toHaveBeenCalled();
    });

    const input = screen.getByPlaceholderText('Ask about this note…');
    await user.type(input, 'Hello?');
    await user.click(screen.getByRole('button', {name: 'Send'}));
    expect(await screen.findByText('Hello?')).toBeInTheDocument();

    resolveList?.([{id: 1, role: 'user', body: 'Old history'}]);
    await waitFor(() => {
      expect(screen.getByText('Hello?')).toBeInTheDocument();
    });
    expect(screen.queryByText('Old history')).not.toBeInTheDocument();
  });

  it('removes the optimistic user message when chat:error arrives before StartChat resolves', async () => {
    let resolveStart: ((value: string) => void) | undefined;
    mocks.startChat.mockImplementation(() => new Promise((resolve) => {
      resolveStart = resolve;
    }));
    const user = userEvent.setup();
    render(<SideChat noteId={41} open ollamaReady selection="" noteBody="" />);

    const input = await screen.findByPlaceholderText('Ask about this note…');
    await user.type(input, 'Hello?');
    await user.click(screen.getByRole('button', {name: 'Send'}));

    expect(await screen.findByText('Hello?')).toBeInTheDocument();
    emitWailsEvent('chat:error', {noteId: 41, jobId: 'job-late', message: 'chat send failed'});
    await waitFor(() => {
      expect(screen.getByRole('alert')).toHaveTextContent('chat send failed');
    });
    expect(screen.getByText('Hello?')).toBeInTheDocument();

    resolveStart?.('job-late');
    await waitFor(() => {
      expect(screen.queryByText('Hello?')).not.toBeInTheDocument();
    });
  });

  it('drops the previous note transcript when switching notes', async () => {
    mocks.listChatMessages
      .mockResolvedValueOnce([{id: 1, role: 'user', body: 'Note 41 question'}])
      .mockResolvedValueOnce([]);
    const {rerender} = render(<SideChat noteId={41} open ollamaReady selection="" noteBody="" />);

    expect(await screen.findByText('Note 41 question')).toBeInTheDocument();

    rerender(<SideChat noteId={42} open ollamaReady selection="" noteBody="" />);

    await waitFor(() => {
      expect(mocks.listChatMessages).toHaveBeenCalledWith(42);
    });
    expect(screen.queryByText('Note 41 question')).not.toBeInTheDocument();
    expect(await screen.findByText("Ask a question about the note you're reading.")).toBeInTheDocument();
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
    expect(await screen.findByText(/Q: Term/)).toBeInTheDocument();

    await user.click(screen.getByRole('button', {name: 'Dismiss'}));
    expect(screen.queryByText('Q: Term')).not.toBeInTheDocument();
    expect(mocks.confirmChatFlashcards).not.toHaveBeenCalled();
  });

  it('does not show Confirm for summarize selection previews', async () => {
    mocks.proposeChatAction.mockResolvedValue({id: 4, kind: 'summarize_selection', markdown: 'Selection summary preview'});
    const user = userEvent.setup();
    render(<SideChat noteId={41} open ollamaReady selection="ATP stores energy" noteBody="Body" />);

    await user.click(await screen.findByRole('button', {name: 'Summarize selection'}));
    expect(await screen.findByText('Selection summary preview')).toBeInTheDocument();
    expect(screen.queryByRole('button', {name: 'Confirm'})).not.toBeInTheDocument();
    expect(screen.getByRole('button', {name: 'Dismiss'})).toBeInTheDocument();
    expect(mocks.confirmChatFlashcards).not.toHaveBeenCalled();
    expect(mocks.createFlashcard).not.toHaveBeenCalled();
  });
});

describe('SideChat start quiz', () => {
  it('proposes start_quiz then hands off to onQuizStarted', async () => {
    const onQuizStarted = vi.fn();
    mocks.proposeChatAction.mockResolvedValue({kind: 'start_quiz', quiz: {attempt: {id: 3}}});
    const user = userEvent.setup();
    render(<SideChat noteId={41} open ollamaReady selection="" noteBody="" onQuizStarted={onQuizStarted} />);

    await user.click(await screen.findByRole('button', {name: 'Start quiz'}));

    await waitFor(() => {
      expect(mocks.proposeChatAction).toHaveBeenCalledWith(41, 'start_quiz', '');
    });
    expect(onQuizStarted).toHaveBeenCalledWith({kind: 'start_quiz', quiz: {attempt: {id: 3}}});
    expect(screen.queryByText('Quiz started.')).not.toBeInTheDocument();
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
});
