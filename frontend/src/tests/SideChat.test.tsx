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
  startChatQuiz: vi.fn(),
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
  ProposeChatAction: mocks.proposeChatAction,
  RecommendedChatModel: mocks.recommendedChatModel,
  SelectedChatModel: mocks.selectedChatModel,
  ListChatModelChoices: mocks.listChatModelChoices,
  SetSelectedChatModel: mocks.setSelectedChatModel,
  StartChat: mocks.startChat,
  StartChatAction: mocks.startChatAction,
  StartChatQuiz: mocks.startChatQuiz,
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
  mocks.startChatQuiz.mockResolvedValue({attempt: {id: 3}, questions: []});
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
  it('shows disabled copy and disables Send and Generate flashcards when Ollama is not ready', async () => {
    render(<SideChat noteId={41} open ollamaReady={false} selection="" noteBody="" />);

    expect(await screen.findByText(/local ai is not ready/i)).toBeInTheDocument();
    expect(screen.getByRole('button', {name: 'Send'})).toBeDisabled();
    expect(screen.getByRole('button', {name: 'Generate flashcards'})).toBeDisabled();
    expect(screen.getByRole('button', {name: 'Generate quiz'})).toBeDisabled();
    expect(screen.getByRole('button', {name: 'Chat mode: Chat'})).toBeDisabled();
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

  it('routes an exact English flashcard command through the typed study action', async () => {
    const user = userEvent.setup();
    render(<SideChat noteId={41} open ollamaReady selection="ATP" noteBody="Body text" />);

    const input = await screen.findByPlaceholderText('Ask about this note…');
    await user.type(input, 'Generate flashcards');
    await user.click(screen.getByRole('button', {name: 'Send'}));

    await waitFor(() => {
      expect(mocks.startChatAction).toHaveBeenCalledWith(41, 'gemma3:4b', 'draft_flashcards', 'ATP');
    });
    expect(mocks.startChat).not.toHaveBeenCalled();
    expect(input).toHaveValue('');
  });

  it('routes a Portuguese quiz command through the typed study action', async () => {
    const user = userEvent.setup();
    render(<SideChat noteId={41} open ollamaReady selection="" noteBody="Body text" />);

    const input = await screen.findByPlaceholderText('Ask about this note…');
    await user.type(input, 'Gere um quiz');
    await user.click(screen.getByRole('button', {name: 'Send'}));

    await waitFor(() => {
      expect(mocks.startChatAction).toHaveBeenCalledWith(41, 'gemma3:4b', 'start_quiz', '');
    });
    expect(mocks.startChat).not.toHaveBeenCalled();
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

describe('SideChat flashcard confirm', () => {
  it('proposes typed draft flashcards, confirms via the typed seam, and never calls CreateFlashcard', async () => {
    const user = userEvent.setup();
    render(<SideChat noteId={41} open ollamaReady selection="" noteBody="Note body" />);

    await user.click(await screen.findByRole('button', {name: 'Generate flashcards'}));

    await waitFor(() => {
      expect(mocks.startChatAction).toHaveBeenCalledWith(41, 'gemma3:4b', 'draft_flashcards', 'Note body');
    });
    emitWailsEvent('chat:action:done', {
      noteId: 41,
      jobId: 'action-1',
      proposal: {
        id: 9,
        candidate: {
          kind: 'flashcards',
          items: [
            {front: 'Term', back: 'Definition'},
            {front: 'Term 2', back: 'Definition 2'},
            {front: 'Term 3', back: 'Definition 3'},
          ],
        },
      },
    });
    expect(await screen.findByText('Term')).toBeInTheDocument();

    await user.click(screen.getByRole('button', {name: 'Confirm'}));

    await waitFor(() => {
      expect(mocks.confirmChatStudyFlashcards).toHaveBeenCalledWith(41, 9);
    });
    expect(mocks.createFlashcard).not.toHaveBeenCalled();
  });

  it('dismisses the flashcard preview without confirming', async () => {
    const user = userEvent.setup();
    render(<SideChat noteId={41} open ollamaReady selection="" noteBody="Note body" />);

    await user.click(await screen.findByRole('button', {name: 'Generate flashcards'}));
    emitWailsEvent('chat:action:done', {
      noteId: 41,
      jobId: 'action-1',
      proposal: {id: 9, candidate: {kind: 'flashcards', items: [{front: 'Term', back: 'Definition'}]}},
    });
    expect(await screen.findByText('Term')).toBeInTheDocument();

    await user.click(screen.getByRole('button', {name: 'Dismiss'}));
    await waitFor(() => {
      expect(screen.queryByText('Term')).not.toBeInTheDocument();
    });
    expect(mocks.confirmChatStudyFlashcards).not.toHaveBeenCalled();
    expect(mocks.dismissChatStudyProposal).toHaveBeenCalledWith(41, 9);
  });

  it('keeps the preview when dismiss fails so it can be retried', async () => {
    mocks.dismissChatStudyProposal.mockRejectedValueOnce(new Error('database is locked'));
    const user = userEvent.setup();
    render(<SideChat noteId={41} open ollamaReady selection="" noteBody="Note body" />);

    await user.click(await screen.findByRole('button', {name: 'Generate flashcards'}));
    emitWailsEvent('chat:action:done', {
      noteId: 41,
      jobId: 'action-1',
      proposal: {id: 9, candidate: {kind: 'flashcards', items: [{front: 'Term', back: 'Definition'}]}},
    });
    await user.click(await screen.findByRole('button', {name: 'Dismiss'}));

    expect(await screen.findByRole('alert')).toHaveTextContent('database is locked');
    expect(screen.getByText('Term')).toBeInTheDocument();
    await user.click(screen.getByRole('button', {name: 'Dismiss'}));
    await waitFor(() => {
      expect(screen.queryByText('Term')).not.toBeInTheDocument();
    });
    expect(mocks.dismissChatStudyProposal).toHaveBeenCalledTimes(2);
  });

  it('ignores a stale dismiss success while the next note is generating', async () => {
    let resolveDismiss: ((value: unknown) => void) | undefined;
    let resolveFreshStart: ((value: string) => void) | undefined;
    mocks.dismissChatStudyProposal.mockImplementationOnce(
      () =>
        new Promise((resolve) => {
          resolveDismiss = resolve;
        }),
    );
    mocks.startChatAction.mockResolvedValueOnce('action-1').mockImplementationOnce(
      () =>
        new Promise((resolve) => {
          resolveFreshStart = resolve;
        }),
    );
    const user = userEvent.setup();
    const {rerender} = render(<SideChat noteId={41} open ollamaReady selection="" noteBody="Note body" />);

    await user.click(await screen.findByRole('button', {name: 'Generate flashcards'}));
    emitWailsEvent('chat:action:done', {
      noteId: 41,
      jobId: 'action-1',
      proposal: {id: 9, candidate: {kind: 'flashcards', items: [{front: 'Old term', back: 'Definition'}]}},
    });
    await user.click(await screen.findByRole('button', {name: 'Dismiss'}));

    rerender(<SideChat noteId={42} open ollamaReady selection="DNA" noteBody="Other body" />);
    await user.click(await screen.findByRole('button', {name: 'Generate flashcards'}));
    expect(screen.getByRole('status')).toHaveTextContent('Generating flashcards…');
    expect(screen.getByRole('button', {name: 'Generate flashcards'})).toBeDisabled();

    emitWailsEvent('chat:action:done', {
      noteId: 42,
      jobId: 'fresh-job',
      proposal: {id: 10, candidate: {kind: 'flashcards', items: [{front: 'Fresh term', back: 'Definition'}]}},
    });
    await act(async () => {
      resolveFreshStart?.('fresh-job');
    });

    expect(await screen.findByText('Fresh term')).toBeInTheDocument();
    expect(screen.getByRole('button', {name: 'Generate flashcards'})).not.toBeDisabled();

    await act(async () => {
      resolveDismiss?.(undefined);
    });

    expect(screen.getByText('Fresh term')).toBeInTheDocument();
    expect(screen.getByRole('button', {name: 'Generate flashcards'})).not.toBeDisabled();
  });

  it('ignores a stale dismiss failure while the next note is generating', async () => {
    let rejectDismiss: ((reason: Error) => void) | undefined;
    let resolveFreshStart: ((value: string) => void) | undefined;
    mocks.dismissChatStudyProposal.mockImplementationOnce(
      () =>
        new Promise((_resolve, reject) => {
          rejectDismiss = reject;
        }),
    );
    mocks.startChatAction.mockResolvedValueOnce('action-1').mockImplementationOnce(
      () =>
        new Promise((resolve) => {
          resolveFreshStart = resolve;
        }),
    );
    const user = userEvent.setup();
    const {rerender} = render(<SideChat noteId={41} open ollamaReady selection="" noteBody="Note body" />);

    await user.click(await screen.findByRole('button', {name: 'Generate flashcards'}));
    emitWailsEvent('chat:action:done', {
      noteId: 41,
      jobId: 'action-1',
      proposal: {id: 9, candidate: {kind: 'flashcards', items: [{front: 'Old term', back: 'Definition'}]}},
    });
    await user.click(await screen.findByRole('button', {name: 'Dismiss'}));

    rerender(<SideChat noteId={42} open ollamaReady selection="DNA" noteBody="Other body" />);
    await user.click(await screen.findByRole('button', {name: 'Generate flashcards'}));
    expect(screen.getByRole('status')).toHaveTextContent('Generating flashcards…');
    expect(screen.getByRole('button', {name: 'Generate flashcards'})).toBeDisabled();

    await act(async () => {
      rejectDismiss?.(new Error('stale dismiss failed'));
    });

    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
    expect(screen.getByRole('button', {name: 'Generate flashcards'})).toBeDisabled();
    expect(screen.getByRole('status')).toHaveTextContent('Generating flashcards…');
    await act(async () => {
      resolveFreshStart?.('fresh-job');
    });
  });

  it('disables dismiss while confirm is in flight', async () => {
    let resolveConfirm: ((value: unknown) => void) | undefined;
    mocks.confirmChatStudyFlashcards.mockImplementation(
      () =>
        new Promise((resolve) => {
          resolveConfirm = resolve;
        }),
    );
    const user = userEvent.setup();
    render(<SideChat noteId={41} open ollamaReady selection="" noteBody="Note body" />);

    await user.click(await screen.findByRole('button', {name: 'Generate flashcards'}));
    emitWailsEvent('chat:action:done', {
      noteId: 41,
      jobId: 'action-1',
      proposal: {id: 9, candidate: {kind: 'flashcards', items: [{front: 'Term', back: 'Definition'}]}},
    });
    await user.click(await screen.findByRole('button', {name: 'Confirm'}));

    expect(screen.getByRole('button', {name: 'Dismiss'})).toBeDisabled();
    resolveConfirm?.(undefined);
    await waitFor(() => {
      expect(screen.queryByText('Term')).not.toBeInTheDocument();
    });
  });

  it('clears a second confirm when the proposal was already consumed', async () => {
    mocks.confirmChatStudyFlashcards.mockRejectedValue(new Error('study proposal already consumed'));
    const user = userEvent.setup();
    render(<SideChat noteId={41} open ollamaReady selection="" noteBody="Note body" />);

    await user.click(await screen.findByRole('button', {name: 'Generate flashcards'}));
    emitWailsEvent('chat:action:done', {
      noteId: 41,
      jobId: 'action-1',
      proposal: {id: 9, candidate: {kind: 'flashcards', items: [{front: 'Term', back: 'Definition'}]}},
    });
    await user.click(await screen.findByRole('button', {name: 'Confirm'}));

    await waitFor(() => {
      expect(screen.queryByText('Term')).not.toBeInTheDocument();
    });
    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
  });

  it('does not show Confirm for summarize selection previews', async () => {
    mocks.proposeChatAction.mockResolvedValue({
      id: 4,
      kind: 'summarize_selection',
      markdown: 'Selection summary preview',
    });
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
    const user = userEvent.setup();
    render(<SideChat noteId={41} open ollamaReady selection="" noteBody="" onQuizStarted={onQuizStarted} />);

    const startButtons = await screen.findAllByRole('button', {name: 'Generate quiz'});
    await user.click(startButtons[startButtons.length - 1]);

    await waitFor(() => {
      expect(mocks.startChatAction).toHaveBeenCalledWith(41, 'gemma3:4b', 'start_quiz', '');
    });
    emitWailsEvent('chat:action:done', {
      noteId: 41,
      jobId: 'action-1',
      proposal: {id: 11, candidate: {kind: 'quiz', items: [{prompt: 'Q1', answer: 'A1'}]}},
    });
    const proposalStartButton = await screen.findByRole('button', {name: 'Start generated quiz'});
    await waitFor(() => expect(proposalStartButton).not.toBeDisabled());
    await user.click(proposalStartButton);
    await waitFor(() => expect(mocks.startChatQuiz).toHaveBeenCalledWith(41, 11));
    expect(onQuizStarted).toHaveBeenCalledWith({attempt: {id: 3}, questions: []});
  });
});

describe('SideChat typed study action races', () => {
  it('keeps action busy until the typed done event arrives', async () => {
    const user = userEvent.setup();
    render(<SideChat noteId={41} open ollamaReady selection="ATP" noteBody="Body" />);
    await user.click(await screen.findByRole('button', {name: 'Generate flashcards'}));
    await waitFor(() => expect(mocks.startChatAction).toHaveBeenCalledWith(41, 'gemma3:4b', 'draft_flashcards', 'ATP'));
    expect(screen.getByRole('button', {name: 'Generate flashcards'})).toBeDisabled();
    expect(screen.getByRole('status')).toHaveTextContent('Generating flashcards…');
    emitWailsEvent('chat:action:done', {
      noteId: 41,
      jobId: 'action-1',
      proposal: {id: 10, kind: 'draft_flashcards', candidate: {kind: 'flashcards', items: [{front: 'a', back: 'b'}]}},
    });
    await waitFor(() => expect(screen.getByText('Flashcards')).toBeInTheDocument());
    expect(screen.getByRole('button', {name: 'Generate flashcards'})).not.toBeDisabled();
  });

  it('buffers an action error emitted before StartChatAction resolves', async () => {
    let resolveStart: ((value: string) => void) | undefined;
    mocks.startChatAction.mockImplementation(
      () =>
        new Promise((resolve) => {
          resolveStart = resolve;
        }),
    );
    const user = userEvent.setup();
    render(<SideChat noteId={41} open ollamaReady selection="ATP" noteBody="Body" />);
    await user.click(await screen.findByRole('button', {name: 'Generate flashcards'}));
    emitWailsEvent('chat:action:error', {noteId: 41, jobId: 'action-late', message: 'chat study tool failed'});
    resolveStart?.('action-late');
    await waitFor(() => expect(screen.getByRole('alert')).toHaveTextContent('chat study tool failed'));
    expect(screen.getByRole('button', {name: 'Generate flashcards'})).not.toBeDisabled();
  });

  it('does not let a finished action from the previous note drop the next note preview', async () => {
    let resolveFirst: ((value: string) => void) | undefined;
    let resolveSecond: ((value: string) => void) | undefined;
    mocks.startChatAction
      .mockImplementationOnce(
        () =>
          new Promise((resolve) => {
            resolveFirst = resolve;
          }),
      )
      .mockImplementationOnce(
        () =>
          new Promise((resolve) => {
            resolveSecond = resolve;
          }),
      );
    const user = userEvent.setup();
    const {rerender} = render(<SideChat noteId={41} open ollamaReady selection="ATP" noteBody="Body" />);
    await user.click(await screen.findByRole('button', {name: 'Generate flashcards'}));
    rerender(<SideChat noteId={42} open ollamaReady selection="DNA" noteBody="Other body" />);
    resolveFirst?.('stale-job');
    await user.click(await screen.findByRole('button', {name: 'Generate flashcards'}));
    emitWailsEvent('chat:action:done', {
      noteId: 42,
      jobId: 'fresh-job',
      proposal: {id: 12, candidate: {kind: 'flashcards', items: [{front: 'fresh', back: 'card'}]}},
    });
    resolveSecond?.('fresh-job');
    expect(await screen.findByText('fresh')).toBeInTheDocument();
    expect(screen.getByRole('button', {name: 'Generate flashcards'})).not.toBeDisabled();
  });

  it('keeps a fresh flashcard completion after returning to the same note', async () => {
    let resolveOld: ((value: string) => void) | undefined;
    let resolveFresh: ((value: string) => void) | undefined;
    mocks.startChatAction
      .mockImplementationOnce(
        () =>
          new Promise((resolve) => {
            resolveOld = resolve;
          }),
      )
      .mockImplementationOnce(
        () =>
          new Promise((resolve) => {
            resolveFresh = resolve;
          }),
      );
    const user = userEvent.setup();
    const {rerender} = render(<SideChat noteId={41} open ollamaReady selection="ATP" noteBody="Body" />);

    await user.click(await screen.findByRole('button', {name: 'Generate flashcards'}));
    rerender(<SideChat noteId={42} open ollamaReady selection="DNA" noteBody="Other body" />);
    rerender(<SideChat noteId={41} open ollamaReady selection="ATP" noteBody="Body" />);
    await user.click(await screen.findByRole('button', {name: 'Generate flashcards'}));

    await act(async () => {
      resolveOld?.('stale-job');
    });
    emitWailsEvent('chat:action:done', {
      noteId: 41,
      jobId: 'fresh-job',
      proposal: {id: 13, candidate: {kind: 'flashcards', items: [{front: 'fresh card', back: 'answer'}]}},
    });
    await act(async () => {
      resolveFresh?.('fresh-job');
    });

    expect(await screen.findByText('fresh card')).toBeInTheDocument();
    expect(screen.getByRole('button', {name: 'Generate flashcards'})).not.toBeDisabled();
  });

  it('keeps a fresh quiz completion after returning to the same note', async () => {
    let resolveOld: ((value: string) => void) | undefined;
    let resolveFresh: ((value: string) => void) | undefined;
    mocks.startChatAction
      .mockImplementationOnce(
        () =>
          new Promise((resolve) => {
            resolveOld = resolve;
          }),
      )
      .mockImplementationOnce(
        () =>
          new Promise((resolve) => {
            resolveFresh = resolve;
          }),
      );
    const user = userEvent.setup();
    const {rerender} = render(<SideChat noteId={41} open ollamaReady selection="ATP" noteBody="Body" />);

    const initialQuizButtons = await screen.findAllByRole('button', {name: 'Generate quiz'});
    await user.click(initialQuizButtons[initialQuizButtons.length - 1]);
    rerender(<SideChat noteId={42} open ollamaReady selection="DNA" noteBody="Other body" />);
    rerender(<SideChat noteId={41} open ollamaReady selection="ATP" noteBody="Body" />);
    const freshQuizButtons = await screen.findAllByRole('button', {name: 'Generate quiz'});
    await user.click(freshQuizButtons[freshQuizButtons.length - 1]);

    await act(async () => {
      resolveOld?.('stale-job');
    });
    emitWailsEvent('chat:action:done', {
      noteId: 41,
      jobId: 'fresh-job',
      proposal: {id: 14, candidate: {kind: 'quiz', items: [{prompt: 'fresh quiz', answer: 'answer'}]}},
    });
    await act(async () => {
      resolveFresh?.('fresh-job');
    });

    expect(await screen.findByText('fresh quiz')).toBeInTheDocument();
    expect(screen.getByRole('button', {name: 'Generate quiz'})).not.toBeDisabled();
  });

  it.each([
    {
      name: 'flashcards',
      button: 'Generate flashcards',
      preview: 'fresh card',
      proposal: {id: 15, candidate: {kind: 'flashcards', items: [{front: 'fresh card', back: 'answer'}]}},
    },
    {
      name: 'quiz',
      button: 'Generate quiz',
      preview: 'fresh quiz',
      proposal: {id: 16, candidate: {kind: 'quiz', items: [{prompt: 'fresh quiz', answer: 'answer'}]}},
    },
  ])('ignores a stale $name start rejection after returning to the same note', async ({button, preview, proposal}) => {
    let rejectOld: ((reason: Error) => void) | undefined;
    let resolveFresh: ((value: string) => void) | undefined;
    mocks.startChatAction
      .mockImplementationOnce(
        () =>
          new Promise((_resolve, reject) => {
            rejectOld = reject;
          }),
      )
      .mockImplementationOnce(
        () =>
          new Promise((resolve) => {
            resolveFresh = resolve;
          }),
      );
    const user = userEvent.setup();
    const {rerender} = render(<SideChat noteId={41} open ollamaReady selection="ATP" noteBody="Body" />);

    const initialButtons = await screen.findAllByRole('button', {name: button});
    await user.click(initialButtons[initialButtons.length - 1]);
    rerender(<SideChat noteId={42} open ollamaReady selection="DNA" noteBody="Other body" />);
    rerender(<SideChat noteId={41} open ollamaReady selection="ATP" noteBody="Body" />);
    const freshButtons = await screen.findAllByRole('button', {name: button});
    await user.click(freshButtons[freshButtons.length - 1]);

    emitWailsEvent('chat:action:done', {noteId: 41, jobId: 'fresh-job', proposal});
    await act(async () => {
      resolveFresh?.('fresh-job');
    });
    expect(await screen.findByText(preview)).toBeInTheDocument();

    await act(async () => {
      rejectOld?.(new Error('stale generation failed'));
    });

    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
    expect(screen.getByText(preview)).toBeInTheDocument();
    expect(screen.getByRole('button', {name: button})).not.toBeDisabled();
  });

  it('clears the preview and ignores a completion from the previous note', async () => {
    const user = userEvent.setup();
    const {rerender} = render(<SideChat noteId={41} open ollamaReady selection="ATP" noteBody="Body" />);
    await user.click(await screen.findByRole('button', {name: 'Generate flashcards'}));
    await waitFor(() => expect(mocks.startChatAction).toHaveBeenCalled());
    rerender(<SideChat noteId={42} open ollamaReady selection="DNA" noteBody="Other body" />);
    emitWailsEvent('chat:action:done', {
      noteId: 41,
      jobId: 'action-1',
      proposal: {id: 10, candidate: {kind: 'flashcards', items: [{front: 'old', back: 'old'}]}},
    });
    expect(screen.queryByText('old')).not.toBeInTheDocument();
    expect(screen.getByRole('button', {name: 'Generate flashcards'})).not.toBeDisabled();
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
  it('shows the note chat when the chat tab is active', async () => {
    render(<AIPanel noteId={41} open ollamaReady={false} initialTab="chat" onClose={() => {}} />);

    expect(await screen.findByRole('tab', {name: 'Chat', selected: true})).toBeInTheDocument();
    expect(screen.getByLabelText('Chat messages')).toBeInTheDocument();
    expect(screen.getByRole('complementary', {name: 'Study with AI'})).toHaveClass('lb-panel');
  });

  it('keeps the message box under the Study tab and moves to Chat when a message is sent', async () => {
    const user = userEvent.setup();
    render(<AIPanel noteId={41} open ollamaReady onClose={() => {}} />);

    expect(await screen.findByRole('tab', {name: 'Study', selected: true})).toBeInTheDocument();
    expect(screen.queryByLabelText('Chat messages')).not.toBeInTheDocument();

    await user.type(screen.getByLabelText('Chat message'), 'What is ATP?{Enter}');

    await waitFor(() => {
      expect(mocks.startChat).toHaveBeenCalledWith(41, 'gemma3:4b', 'ask', 'What is ATP?', '');
    });
    expect(screen.getByRole('tab', {name: 'Chat', selected: true})).toBeInTheDocument();
    expect(screen.getByLabelText('Chat messages')).toHaveTextContent('What is ATP?');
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

  it('shows only the message box when the panel is on another tab', async () => {
    const onSent = vi.fn();
    const user = userEvent.setup();
    render(<SideChat noteId={41} open ollamaReady selection="" noteBody="" composerOnly onSent={onSent} />);

    expect(screen.queryByLabelText('Chat messages')).not.toBeInTheDocument();
    expect(screen.queryByRole('button', {name: 'Generate quiz'})).not.toBeInTheDocument();
    await user.type(await screen.findByLabelText('Chat message'), 'Hello{Enter}');

    await waitFor(() => expect(onSent).toHaveBeenCalled());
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
