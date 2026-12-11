import '@testing-library/jest-dom/vitest';
import {act, cleanup, render, screen, waitFor} from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import {afterEach, beforeAll, describe, expect, it, vi} from 'vitest';
import {AIPanel} from '../components/AIPanel';
import {SideChat} from '../components/SideChat';
import {emitWailsEvent, resetWailsEventMock} from './wailsEventMock';

const mocks = vi.hoisted(() => ({
  confirmChatFlashcards: vi.fn(),
  confirmChatStudyFlashcards: vi.fn(),
  dismissChatStudyProposal: vi.fn(),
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
  startChatAction: vi.fn(),
  steerChat: vi.fn(),
  summarizeSelection: vi.fn(),
  updateNoteSummary: vi.fn(),
  socraticModelStatus: vi.fn(),
}));

vi.mock('../lib/wailsEvents', async () => {
  const mock = await import('./wailsEventMock');
  return {
    onWailsEvent: mock.onWailsEvent,
  };
});

vi.mock('../../wailsjs/go/main/App', () => ({
  ConfirmChatFlashcards: mocks.confirmChatFlashcards,
  ConfirmChatStudyFlashcards: mocks.confirmChatStudyFlashcards,
  DismissChatStudyProposal: mocks.dismissChatStudyProposal,
  CreateFlashcard: mocks.createFlashcard,
  DraftFlashcards: mocks.draftFlashcards,
  ExplainSelection: mocks.explainSelection,
  GenerateNoteSummary: mocks.generateNoteSummary,
  GetNoteSummary: mocks.getNoteSummary,
  ListChatMessages: mocks.listChatMessages,
  RunningChat: vi.fn(async () => ({jobId: '', message: ''})),
  RunningChatAction: vi.fn(async () => ''),
  ProposeChatAction: mocks.proposeChatAction,
  RecommendedChatModel: mocks.recommendedChatModel,
  SelectedChatModel: mocks.selectedChatModel,
  ListChatModelChoices: mocks.listChatModelChoices,
  SetSelectedChatModel: mocks.setSelectedChatModel,
  StartChat: mocks.startChat,
  StartChatAction: mocks.startChatAction,
  SteerChat: mocks.steerChat,
  SummarizeSelection: mocks.summarizeSelection,
  UpdateNoteSummary: mocks.updateNoteSummary,
  SocraticModelStatus: mocks.socraticModelStatus,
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
  mocks.socraticModelStatus.mockResolvedValue({
    id: 'hf.co/x/socratic:Q4_K_M',
    published: true,
    installed: false,
    weightGB: 1.4,
  });
  mocks.recommendedChatModel.mockResolvedValue('gemma3:4b');
  mocks.selectedChatModel.mockResolvedValue('gemma3:4b');
  mocks.listChatModelChoices.mockResolvedValue([{id: 'gemma3:4b', compatible: true, recommended: true}]);
  mocks.setSelectedChatModel.mockResolvedValue(undefined);
  mocks.listChatMessages.mockResolvedValue([]);
  mocks.startChat.mockResolvedValue('job-1');
  mocks.steerChat.mockResolvedValue('job-2');
  mocks.startChatAction.mockResolvedValue('action-1');
  mocks.proposeChatAction.mockResolvedValue({id: 9, kind: 'draft_flashcards', markdown: 'Q: Term\nA: Def'});
  mocks.confirmChatFlashcards.mockResolvedValue(undefined);
  mocks.confirmChatStudyFlashcards.mockResolvedValue(undefined);
  mocks.dismissChatStudyProposal.mockResolvedValue(undefined);
});

mocks.getNoteSummary.mockResolvedValue({NoteID: 41, Markdown: '', Stale: false});
mocks.recommendedChatModel.mockResolvedValue('gemma3:4b');
mocks.selectedChatModel.mockResolvedValue('gemma3:4b');
mocks.listChatModelChoices.mockResolvedValue([{id: 'gemma3:4b', compatible: true, recommended: true}]);
mocks.listChatMessages.mockResolvedValue([]);

describe('SideChat disabled state', () => {
  it('shows disabled copy and disables Send and Chat mode when Ollama is not ready, with no study buttons', async () => {
    render(<SideChat noteId={41} open ollamaReady={false} selection="" noteBody="" />);

    expect(await screen.findByText(/local ai is not ready/i)).toBeInTheDocument();
    expect(screen.getByRole('button', {name: 'Send'})).toBeDisabled();
    expect(screen.getByRole('button', {name: 'Chat mode: Chat'})).toBeDisabled();
    expect(screen.queryByRole('button', {name: 'Generate flashcards'})).not.toBeInTheDocument();
    expect(screen.queryByRole('button', {name: 'Generate quiz'})).not.toBeInTheDocument();
    expect(screen.queryByRole('button', {name: 'Summarize selection'})).not.toBeInTheDocument();
    expect(screen.queryByRole('button', {name: 'Explain selection'})).not.toBeInTheDocument();
  });
});

describe('SideChat empty state', () => {
  it('shows centered empty state when ListChatMessages returns no rows and drops it on send', async () => {
    const user = userEvent.setup();
    render(<SideChat noteId={41} open ollamaReady selection="" noteBody="" />);

    expect(await screen.findByText("Ask a question about the note you're reading.")).toBeInTheDocument();
    expect(screen.getByRole('heading', {name: 'Ask about this note'})).toBeInTheDocument();
    expect(mocks.listChatMessages).toHaveBeenCalledWith(41);
    const composer = screen.getByLabelText('Chat message').closest('.lb-pf');
    expect(composer).toHaveClass('empty');

    await user.type(screen.getByLabelText('Chat message'), 'What is ATP?{Enter}');
    await waitFor(() => expect(composer).not.toHaveClass('empty'));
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

    await user.click(await screen.findByRole('button', {name: 'Chat mode: Chat'}));
    await user.click(screen.getByRole('menuitemradio', {name: /Explain/}));
    expect(screen.getByRole('button', {name: 'Chat mode: Explain'})).toHaveFocus();
    const input = screen.getByPlaceholderText('Ask about this note…');
    await user.type(input, 'Explain mitochondria');
    await user.click(screen.getByRole('button', {name: 'Send'}));

    await waitFor(() => {
      expect(mocks.startChat).toHaveBeenCalledWith(41, 'gemma3:4b', 'explain', 'Explain mitochondria', '');
    });
  });

  it('keeps conversational requests about flashcards on ordinary chat', async () => {
    const user = userEvent.setup();
    render(<SideChat noteId={41} open ollamaReady selection="" noteBody="Body text" />);

    const input = await screen.findByPlaceholderText('Ask about this note…');
    await user.type(input, 'Can you explain flashcards?');
    await user.click(screen.getByRole('button', {name: 'Send'}));

    await waitFor(() => {
      expect(mocks.startChat).toHaveBeenCalledWith(41, 'gemma3:4b', 'ask', 'Can you explain flashcards?', '');
    });
    expect(mocks.startChatAction).not.toHaveBeenCalled();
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

  it('steers the in-flight reply when sending during generation', async () => {
    const user = userEvent.setup();
    render(<SideChat noteId={41} open ollamaReady selection="ATP" noteBody="Body text" />);

    const input = await screen.findByPlaceholderText('Ask about this note…');
    await user.type(input, 'Explain ATP');
    await user.click(screen.getByRole('button', {name: 'Send'}));
    await waitFor(() => expect(mocks.startChat).toHaveBeenCalledTimes(1));
    await user.type(input, 'Shorter please');
    await user.click(screen.getByRole('button', {name: 'Send'}));

    await waitFor(() => {
      expect(mocks.steerChat).toHaveBeenCalledWith(41, 'job-1', 'gemma3:4b', 'ask', 'Shorter please', 'ATP');
    });
    expect(mocks.startChat).toHaveBeenCalledTimes(1);

    emitWailsEvent('chat:token', {
      noteId: 41,
      threadId: 1,
      messageId: 2,
      jobId: 'job-1',
      token: 'Partial _(interrupted)_',
    });
    emitWailsEvent('chat:done', {noteId: 41, threadId: 1, messageId: 2, jobId: 'job-1'});
    emitWailsEvent('chat:token', {noteId: 41, threadId: 1, messageId: 4, jobId: 'job-2', token: 'Short answer.'});

    expect(await screen.findByText('Short answer.')).toBeInTheDocument();
    expect(screen.getByText('Shorter please')).toBeInTheDocument();
    emitWailsEvent('chat:done', {noteId: 41, threadId: 1, messageId: 4, jobId: 'job-2'});
  });

  it('removes only the failed send when overlapping jobs error', async () => {
    const user = userEvent.setup();
    render(<SideChat noteId={41} open ollamaReady selection="" noteBody="" />);

    const input = await screen.findByPlaceholderText('Ask about this note…');
    await user.type(input, 'First question');
    await user.click(screen.getByRole('button', {name: 'Send'}));
    await user.type(input, 'Second question');
    await user.click(screen.getByRole('button', {name: 'Send'}));

    await waitFor(() => {
      expect(mocks.steerChat).toHaveBeenCalledWith(41, 'job-1', 'gemma3:4b', 'ask', 'Second question', '');
    });
    expect(mocks.startChat).toHaveBeenCalledTimes(1);
    expect(screen.getByText('First question')).toBeInTheDocument();
    expect(screen.getByText('Second question')).toBeInTheDocument();

    emitWailsEvent('chat:error', {noteId: 41, jobId: 'job-1', message: 'first send failed'});

    await waitFor(() => {
      expect(screen.queryByText('First question')).not.toBeInTheDocument();
    });
    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
    expect(screen.queryByText('First question')).not.toBeInTheDocument();
    expect(screen.getByText('Second question')).toBeInTheDocument();
  });

  it('keeps the optimistic send when a late history load finishes', async () => {
    let resolveList: ((value: unknown[]) => void) | undefined;
    mocks.listChatMessages.mockImplementation(
      () =>
        new Promise((resolve) => {
          resolveList = resolve;
        }),
    );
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
    mocks.startChat.mockImplementation(
      () =>
        new Promise((resolve) => {
          resolveStart = resolve;
        }),
    );
    const user = userEvent.setup();
    render(<SideChat noteId={41} open ollamaReady selection="" noteBody="" />);

    const input = await screen.findByPlaceholderText('Ask about this note…');
    await user.type(input, 'Hello?');
    await user.click(screen.getByRole('button', {name: 'Send'}));

    expect(await screen.findByText('Hello?')).toBeInTheDocument();
    emitWailsEvent('chat:error', {noteId: 41, jobId: 'job-late', message: 'chat send failed'});
    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
    expect(screen.getByText('Hello?')).toBeInTheDocument();
    resolveStart?.('job-late');
    await waitFor(() => {
      expect(screen.getByRole('alert')).toHaveTextContent('chat send failed');
    });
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
  it('shows the note chat when the chat tab is active and hides the chat box on Study', async () => {
    const user = userEvent.setup();
    render(<AIPanel noteId={41} open ollamaReady onClose={() => {}} />);

    expect(await screen.findByRole('tab', {name: 'Study', selected: true})).toBeInTheDocument();
    expect(screen.queryByLabelText('Chat messages')).not.toBeInTheDocument();
    expect(screen.queryByLabelText('Chat message')).not.toBeInTheDocument();

    await user.click(screen.getByRole('tab', {name: 'Chat'}));
    expect(screen.getByRole('tab', {name: 'Chat', selected: true})).toBeInTheDocument();
    expect(screen.getByLabelText('Chat messages')).toBeInTheDocument();
    expect(screen.getByLabelText('Chat message')).toBeInTheDocument();
    expect(screen.getByRole('complementary', {name: 'Study with AI'})).toHaveClass('lb-panel');
  });
});

describe('SideChat auto-scroll', () => {
  it('auto-scrolls message container to bottom as tokens stream and messages are appended', async () => {
    const user = userEvent.setup();
    render(<SideChat noteId={41} open ollamaReady selection="" noteBody="" />);
    const container = screen.getByLabelText('Chat messages');

    Object.defineProperty(container, 'scrollHeight', {
      configurable: true,
      get: () => 500,
    });

    const input = await screen.findByPlaceholderText('Ask about this note…');
    await user.type(input, 'Tell me more');
    await user.click(screen.getByRole('button', {name: 'Send'}));

    await waitFor(() => {
      expect(container.scrollTop).toBe(500);
    });

    Object.defineProperty(container, 'scrollHeight', {
      configurable: true,
      get: () => 750,
    });

    emitWailsEvent('chat:token', {noteId: 41, messageId: 10, token: 'More details'});

    await waitFor(() => {
      expect(container.scrollTop).toBe(750);
    });
  });

  it('does not pull the view down when the reader has scrolled up', async () => {
    const user = userEvent.setup();
    render(<SideChat noteId={41} open ollamaReady selection="" noteBody="" />);
    const container = screen.getByLabelText('Chat messages');
    Object.defineProperty(container, 'scrollHeight', {configurable: true, get: () => 900});
    Object.defineProperty(container, 'clientHeight', {configurable: true, get: () => 200});

    const input = await screen.findByPlaceholderText('Ask about this note…');
    await user.type(input, 'Tell me more');
    await user.click(screen.getByRole('button', {name: 'Send'}));
    await waitFor(() => {
      expect(container.scrollTop).toBe(900);
    });

    container.scrollTop = 40;
    container.dispatchEvent(new Event('scroll'));
    emitWailsEvent('chat:token', {noteId: 41, messageId: 10, token: 'More details'});

    await waitFor(() => {
      expect(screen.getByText(/More details/)).toBeInTheDocument();
    });
    expect(container.scrollTop).toBe(40);
  });

  it('returns to the newest message when the reader sends after scrolling up', async () => {
    const user = userEvent.setup();
    render(<SideChat noteId={41} open ollamaReady selection="" noteBody="" />);
    const container = screen.getByLabelText('Chat messages');
    Object.defineProperty(container, 'scrollHeight', {configurable: true, get: () => 900});
    Object.defineProperty(container, 'clientHeight', {configurable: true, get: () => 200});

    const input = await screen.findByPlaceholderText('Ask about this note…');
    await user.type(input, 'Tell me more');
    await user.click(screen.getByRole('button', {name: 'Send'}));
    await waitFor(() => {
      expect(container.scrollTop).toBe(900);
    });

    container.scrollTop = 40;
    container.dispatchEvent(new Event('scroll'));
    await user.type(input, 'And the next step?');
    await user.click(screen.getByRole('button', {name: 'Send'}));

    await waitFor(() => {
      expect(screen.getByText('And the next step?')).toBeInTheDocument();
      expect(container.scrollTop).toBe(900);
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
});

describe('SideChat message box', () => {
  it('names the mode and the model under the message box', async () => {
    render(<SideChat noteId={41} open ollamaReady selection="" noteBody="" />);

    expect(await screen.findByRole('button', {name: 'Chat mode: Chat'})).toBeInTheDocument();
    expect(await screen.findByRole('button', {name: /^Chat model gemma3:4b/})).toBeInTheDocument();
  });

  it('closes the mode menu with Esc and returns focus to its button', async () => {
    const user = userEvent.setup();
    render(<SideChat noteId={41} open ollamaReady selection="" noteBody="" />);

    const chip = await screen.findByRole('button', {name: 'Chat mode: Chat'});
    await user.click(chip);
    expect(screen.getByRole('menuitemradio', {name: /^Chat/})).toHaveFocus();
    await user.keyboard('{ArrowDown}');
    expect(screen.getByRole('menuitemradio', {name: /Explain/})).toHaveFocus();

    await user.keyboard('{Escape}');
    expect(screen.queryByRole('menu')).not.toBeInTheDocument();
    expect(chip).toHaveFocus();
  });

  it('starts a new line with Shift+Enter instead of sending', async () => {
    const user = userEvent.setup();
    render(<SideChat noteId={41} open ollamaReady selection="" noteBody="" />);

    const box = await screen.findByLabelText('Chat message');
    await user.type(box, 'First{Shift>}{Enter}{/Shift}second');

    expect(box).toHaveValue('First\nsecond');
    expect(mocks.startChat).not.toHaveBeenCalled();
  });
});

describe('SideChat Socratic mode', () => {
  it('keeps Socratic mode available without the Socratic model', async () => {
    mocks.socraticModelStatus.mockResolvedValue({
      id: 'hf.co/x/socratic:Q4_K_M',
      published: true,
      installed: false,
      weightGB: 1.4,
    });
    render(<SideChat noteId={41} open ollamaReady selection="" noteBody="" />);
    const user = userEvent.setup();
    await user.click(await screen.findByRole('button', {name: 'Chat mode: Chat'}));
    const socratic = screen.getByRole('menuitemradio', {name: /Socratic/});
    expect(socratic).toBeEnabled();
    expect(socratic).toHaveTextContent('Asks questions back');
    await user.click(socratic);
    expect(screen.getByRole('button', {name: 'Chat mode: Socratic'})).toBeInTheDocument();
  });
});
