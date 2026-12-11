import '@testing-library/jest-dom/vitest';
import {cleanup, render, screen, waitFor} from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import {afterEach, beforeAll, describe, expect, it, vi} from 'vitest';
import {GeneralChat} from '../components/GeneralChat';
import {SideChat} from '../components/SideChat';
import {emitWailsEvent, resetWailsEventMock} from './wailsEventMock';

const mocks = vi.hoisted(() => ({
  listChatMessages: vi.fn(),
  listGeneralChatMessages: vi.fn(),
  newGeneralChat: vi.fn(),
  listGeneralChats: vi.fn(),
  openGeneralChat: vi.fn(),
  recommendedChatModel: vi.fn(),
  selectedChatModel: vi.fn(),
  listChatModelChoices: vi.fn(),
  setSelectedChatModel: vi.fn(),
  startChat: vi.fn(),
  startGeneralChat: vi.fn(),
  steerGeneralChat: vi.fn(),
  confirmChatFlashcards: vi.fn(),
  proposeChatAction: vi.fn(),
  getRAGStatus: vi.fn(),
  reindexKnowledge: vi.fn(),
}));

vi.mock('../lib/wailsEvents', async () => {
  const mock = await import('./wailsEventMock');
  return {
    onWailsEvent: mock.onWailsEvent,
  };
});

vi.mock('../../wailsjs/go/main/App', () => ({
  ConfirmChatFlashcards: mocks.confirmChatFlashcards,
  GetRAGStatus: mocks.getRAGStatus,
  ListChatMessages: mocks.listChatMessages,
  RunningChat: vi.fn(async () => ({jobId: '', message: ''})),
  RunningChatAction: vi.fn(async () => ''),
  ListGeneralChatMessages: mocks.listGeneralChatMessages,
  RunningGeneralChat: vi.fn(async () => ({jobId: '', message: ''})),
  NewGeneralChat: mocks.newGeneralChat,
  ListGeneralChats: mocks.listGeneralChats,
  OpenGeneralChat: mocks.openGeneralChat,
  ListChatModelChoices: mocks.listChatModelChoices,
  ProposeChatAction: mocks.proposeChatAction,
  ReindexKnowledge: mocks.reindexKnowledge,
  RecommendedChatModel: mocks.recommendedChatModel,
  SelectedChatModel: mocks.selectedChatModel,
  SetSelectedChatModel: mocks.setSelectedChatModel,
  StartChat: mocks.startChat,
  StartGeneralChat: mocks.startGeneralChat,
  SteerGeneralChat: mocks.steerGeneralChat,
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
  mocks.recommendedChatModel.mockResolvedValue('gemma3:4b');
  mocks.selectedChatModel.mockResolvedValue('gemma3:4b');
  mocks.listChatModelChoices.mockResolvedValue([{id: 'gemma3:4b', compatible: true, recommended: true}]);
  mocks.setSelectedChatModel.mockResolvedValue(undefined);
  mocks.listGeneralChatMessages.mockResolvedValue([]);
  mocks.listChatMessages.mockResolvedValue([]);
  mocks.startGeneralChat.mockResolvedValue('job-g1');
  mocks.steerGeneralChat.mockResolvedValue('job-g2');
  mocks.startChat.mockResolvedValue('job-1');
  mocks.getRAGStatus.mockResolvedValue({IndexedNotes: 0, PendingSources: 0});
  mocks.reindexKnowledge.mockResolvedValue(undefined);
  mocks.newGeneralChat.mockResolvedValue(undefined);
  mocks.listGeneralChats.mockResolvedValue([]);
  mocks.openGeneralChat.mockResolvedValue(undefined);
});

mocks.recommendedChatModel.mockResolvedValue('gemma3:4b');
mocks.selectedChatModel.mockResolvedValue('gemma3:4b');
mocks.listChatModelChoices.mockResolvedValue([{id: 'gemma3:4b', compatible: true, recommended: true}]);
mocks.setSelectedChatModel.mockResolvedValue(undefined);
mocks.listGeneralChatMessages.mockResolvedValue([]);
mocks.listChatMessages.mockResolvedValue([]);
mocks.startGeneralChat.mockResolvedValue('job-g1');
mocks.startChat.mockResolvedValue('job-1');
mocks.getRAGStatus.mockResolvedValue({IndexedNotes: 0, PendingSources: 0});
mocks.reindexKnowledge.mockResolvedValue(undefined);

describe('GeneralChat empty state', () => {
  it('shows the library empty state when there are no messages', async () => {
    render(<GeneralChat ollamaReady />);

    expect(
      await screen.findByText(
        'Ask anything about your study material. Citations show which notes and references informed each answer.',
      ),
    ).toBeInTheDocument();
    expect(mocks.listGeneralChatMessages).toHaveBeenCalled();
  });
});

describe('GeneralChat send', () => {
  it('calls StartGeneralChat with model, ask mode, and text then clears input', async () => {
    const user = userEvent.setup();
    render(<GeneralChat ollamaReady />);

    const input = await screen.findByPlaceholderText('Search across your library…');
    await user.type(input, 'What is ATP?');
    await user.click(screen.getByRole('button', {name: 'Send'}));

    await waitFor(() => {
      expect(mocks.startGeneralChat).toHaveBeenCalledWith('gemma3:4b', 'ask', 'What is ATP?');
    });
    expect(mocks.startChat).not.toHaveBeenCalled();
    expect(input).toHaveValue('');
    expect(screen.getByText('What is ATP?')).toBeInTheDocument();
  });

  it('sends with explain mode after switching modes', async () => {
    const user = userEvent.setup();
    render(<GeneralChat ollamaReady />);

    await user.click(await screen.findByRole('button', {name: 'Chat mode: Chat'}));
    await user.click(screen.getByRole('menuitemradio', {name: /Explain/}));
    const input = screen.getByPlaceholderText('Search across your library…');
    await user.type(input, 'Explain respiration');
    await user.click(screen.getByRole('button', {name: 'Send'}));

    await waitFor(() => {
      expect(mocks.startGeneralChat).toHaveBeenCalledWith('gemma3:4b', 'explain', 'Explain respiration');
    });
  });
});

describe('GeneralChat citations and streaming', () => {
  it('renders citation titles under assistant messages', async () => {
    mocks.listGeneralChatMessages.mockResolvedValue([
      {id: 1, role: 'user', body: 'What is ATP?'},
      {
        id: 2,
        role: 'assistant',
        body: 'ATP stores energy.',
        citations: [{title: 'Cells', sourceKind: 'note', sourceId: 41}],
      },
    ]);

    render(<GeneralChat ollamaReady />);

    expect(await screen.findByText('ATP stores energy.')).toBeInTheDocument();
    expect(screen.getByText('Cells')).toBeInTheDocument();
    expect(screen.getByRole('list', {name: 'Citations'})).toBeInTheDocument();
  });

  it('shows one citation chip per source even when several chunks of it were retrieved', async () => {
    mocks.listGeneralChatMessages.mockResolvedValue([
      {id: 1, role: 'user', body: 'Fotossíntese?'},
      {
        id: 2,
        role: 'assistant',
        body: 'Fase clara.',
        citations: [
          {title: 'Fotossíntese', sourceKind: 'note', sourceId: 1},
          {title: 'Fotossíntese', sourceKind: 'note', sourceId: 1},
          {title: '2 Guerra Mundial', sourceKind: 'note', sourceId: 2},
          {title: 'Fotossíntese', sourceKind: 'note', sourceId: 1},
        ],
      },
    ]);

    render(<GeneralChat ollamaReady />);

    const list = await screen.findByRole('list', {name: 'Citations'});
    expect(Array.from(list.querySelectorAll('li')).map((li) => li.textContent)).toEqual([
      'Fotossíntese',
      '2 Guerra Mundial',
    ]);
  });

  it('starts a new chat that clears the visible conversation', async () => {
    mocks.listGeneralChatMessages.mockResolvedValue([
      {id: 1, role: 'user', body: 'oi'},
      {id: 2, role: 'assistant', body: 'Oi!'},
    ]);
    const user = userEvent.setup();
    render(<GeneralChat ollamaReady />);
    expect(await screen.findByText('Oi!')).toBeInTheDocument();

    await user.click(screen.getByRole('button', {name: 'New chat'}));

    expect(mocks.newGeneralChat).toHaveBeenCalledTimes(1);
    await waitFor(() => expect(screen.queryByText('Oi!')).not.toBeInTheDocument());
    expect(screen.getByRole('button', {name: 'New chat'})).toBeDisabled();
  });

  it('closes the history list on Escape and returns focus to its button', async () => {
    mocks.listGeneralChatMessages.mockResolvedValue([{id: 5, role: 'user', body: 'current'}]);
    mocks.listGeneralChats.mockResolvedValue([
      {id: 2, title: 'current', updatedAt: '2026-12-02T10:00:00Z', current: true},
    ]);
    const user = userEvent.setup();
    render(<GeneralChat ollamaReady />);
    expect(await screen.findByText('current')).toBeInTheDocument();

    const history = screen.getByRole('button', {name: 'History'});
    await user.click(history);
    expect(await screen.findByRole('list', {name: 'Conversation history'})).toBeInTheDocument();
    await user.keyboard('{Escape}');

    expect(screen.queryByRole('list', {name: 'Conversation history'})).not.toBeInTheDocument();
    expect(history).toHaveFocus();
  });

  it('lists past conversations and reopens one', async () => {
    mocks.listGeneralChatMessages.mockResolvedValue([{id: 5, role: 'user', body: 'atual'}]);
    mocks.listGeneralChats.mockResolvedValue([
      {id: 2, title: 'atual', updatedAt: '2026-12-02T10:00:00Z', current: true},
      {id: 1, title: 'Fotossíntese', updatedAt: '2026-12-01T10:00:00Z', current: false},
      {id: 3, title: '', updatedAt: '2026-11-30T10:00:00Z', current: false},
    ]);
    const user = userEvent.setup();
    render(<GeneralChat ollamaReady />);
    expect(await screen.findByText('atual')).toBeInTheDocument();

    await user.click(screen.getByRole('button', {name: 'History'}));
    const list = await screen.findByRole('list', {name: 'Conversation history'});
    const items = Array.from(list.querySelectorAll('button[class="lb-convo"]')).map((button) => button.textContent ?? '');
    expect(items).toHaveLength(3);
    expect(items[1]).toContain('Fotossíntese');
    expect(items[2]).toContain('Untitled');

    mocks.listGeneralChatMessages.mockResolvedValue([
      {id: 1, role: 'user', body: 'O que é fotossíntese?'},
      {id: 2, role: 'assistant', body: 'É o processo...'},
    ]);
    await user.click(screen.getByRole('button', {name: /Fotossíntese/}));

    expect(mocks.openGeneralChat).toHaveBeenCalledWith(1);
    expect(await screen.findByText('É o processo...')).toBeInTheDocument();
    expect(screen.queryByText('atual')).not.toBeInTheDocument();
    expect(screen.queryByRole('list', {name: 'Conversation history'})).not.toBeInTheDocument();
  });

  it('closes the history list on a new chat and reads it again when reopened', async () => {
    mocks.listGeneralChatMessages.mockResolvedValue([{id: 5, role: 'user', body: 'oi'}]);
    mocks.listGeneralChats.mockResolvedValue([{id: 1, title: 'oi', updatedAt: '', current: true}]);
    const user = userEvent.setup();
    render(<GeneralChat ollamaReady />);
    expect(await screen.findByText('oi')).toBeInTheDocument();
    await user.click(screen.getByRole('button', {name: 'History'}));
    await screen.findByRole('list', {name: 'Conversation history'});

    mocks.listGeneralChats.mockResolvedValue([
      {id: 2, title: '', updatedAt: '', current: true},
      {id: 1, title: 'oi', updatedAt: '', current: false},
    ]);
    await user.click(screen.getByRole('button', {name: 'New chat'}));
    expect(screen.queryByRole('list', {name: 'Conversation history'})).not.toBeInTheDocument();
    await user.click(screen.getByRole('button', {name: 'History'}));

    await waitFor(() => expect(mocks.listGeneralChats).toHaveBeenCalledTimes(2));
    expect(await screen.findByRole('button', {name: /Untitled/})).toHaveAttribute('aria-current', 'true');
  });

  it('keeps the current conversation when one cannot be reopened', async () => {
    mocks.listGeneralChatMessages.mockResolvedValue([{id: 5, role: 'user', body: 'atual'}]);
    mocks.listGeneralChats.mockResolvedValue([{id: 1, title: 'Antiga', updatedAt: '', current: false}]);
    mocks.openGeneralChat.mockRejectedValue(new Error('general chat send already in progress'));
    const user = userEvent.setup();
    render(<GeneralChat ollamaReady />);
    expect(await screen.findByText('atual')).toBeInTheDocument();

    await user.click(screen.getByRole('button', {name: 'History'}));
    await user.click(await screen.findByRole('button', {name: /Antiga/}));

    expect(await screen.findByRole('alert')).toHaveTextContent('general chat send already in progress');
    expect(screen.getByText('atual')).toBeInTheDocument();
  });

  it('clears the old transcript and blocks sending when a reopened conversation cannot load', async () => {
    mocks.listGeneralChatMessages.mockResolvedValue([{id: 5, role: 'user', body: 'atual'}]);
    mocks.listGeneralChats.mockResolvedValue([{id: 1, title: 'Antiga', updatedAt: '', current: false}]);
    const user = userEvent.setup();
    render(<GeneralChat ollamaReady />);
    expect(await screen.findByText('atual')).toBeInTheDocument();

    mocks.listGeneralChatMessages.mockRejectedValueOnce(new Error('db busy'));
    await user.click(screen.getByRole('button', {name: 'History'}));
    await user.click(await screen.findByRole('button', {name: /Antiga/}));

    expect(await screen.findByRole('alert')).toHaveTextContent('Could not load chat history.');
    expect(mocks.openGeneralChat).toHaveBeenCalledWith(1);
    expect(screen.queryByText('atual')).not.toBeInTheDocument();
    await user.type(screen.getByLabelText('General chat message'), 'pergunta');
    expect(screen.getByRole('button', {name: 'Send'})).toBeDisabled();

    mocks.listGeneralChatMessages.mockResolvedValue([{id: 1, role: 'user', body: 'antiga pergunta'}]);
    await user.click(screen.getByRole('button', {name: 'Try again'}));

    expect(await screen.findByText('antiga pergunta')).toBeInTheDocument();
    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
    expect(screen.getByRole('button', {name: 'Send'})).toBeEnabled();
  });

  it('disables history while a reply is generating', async () => {
    const user = userEvent.setup();
    render(<GeneralChat ollamaReady />);
    const input = await screen.findByPlaceholderText('Search across your library…');
    expect(screen.getByRole('button', {name: 'History'})).toBeEnabled();

    await user.type(input, 'pergunta{Enter}');

    await waitFor(() => expect(screen.getByRole('button', {name: 'History'})).toBeDisabled());
    expect(mocks.listGeneralChats).not.toHaveBeenCalled();
  });

  it('keeps the conversation when a new chat cannot start', async () => {
    mocks.listGeneralChatMessages.mockResolvedValue([
      {id: 1, role: 'user', body: 'oi'},
      {id: 2, role: 'assistant', body: 'Oi!'},
    ]);
    mocks.newGeneralChat.mockRejectedValue(new Error('general chat send already in progress'));
    const user = userEvent.setup();
    render(<GeneralChat ollamaReady />);
    expect(await screen.findByText('Oi!')).toBeInTheDocument();

    await user.click(screen.getByRole('button', {name: 'New chat'}));

    expect(await screen.findByRole('alert')).toHaveTextContent('general chat send already in progress');
    expect(screen.getByText('Oi!')).toBeInTheDocument();
  });

  it('appends generalchat tokens and ignores chat tokens', async () => {
    render(<GeneralChat ollamaReady />);
    await screen.findByPlaceholderText('Search across your library…');

    emitWailsEvent('generalchat:token', {messageId: 9, token: 'Hello '});
    emitWailsEvent('chat:token', {messageId: 9, token: 'SIDE'});
    emitWailsEvent('generalchat:token', {messageId: 9, token: 'world'});

    expect(await screen.findByText('Hello world')).toBeInTheDocument();
    expect(screen.queryByText(/SIDE/)).not.toBeInTheDocument();
  });

  it('reloads citation titles after generalchat:done', async () => {
    mocks.listGeneralChatMessages.mockResolvedValueOnce([]).mockResolvedValueOnce([
      {id: 1, role: 'user', body: 'What is ATP?'},
      {
        id: 2,
        role: 'assistant',
        body: 'ATP stores energy.',
        citations: [{title: 'Cells', sourceKind: 'note', sourceId: 41}],
      },
    ]);

    render(<GeneralChat ollamaReady />);
    await screen.findByPlaceholderText('Search across your library…');

    emitWailsEvent('generalchat:token', {messageId: 2, token: 'ATP stores energy.'});
    emitWailsEvent('generalchat:done', {messageId: 2});

    expect(await screen.findByText('Cells')).toBeInTheDocument();
    expect(screen.getByRole('list', {name: 'Citations'})).toBeInTheDocument();
  });
});

describe('GeneralChat failed sends', () => {
  it('removes the optimistic user message when StartGeneralChat rejects', async () => {
    mocks.startGeneralChat.mockRejectedValue(new Error('workspace not open'));
    const user = userEvent.setup();
    render(<GeneralChat ollamaReady />);

    const input = await screen.findByPlaceholderText('Search across your library…');
    await user.type(input, 'What is ATP?');
    await user.click(screen.getByRole('button', {name: 'Send'}));

    await waitFor(() => {
      expect(screen.getByRole('alert')).toHaveTextContent('workspace not open');
    });
    expect(screen.queryByText('What is ATP?')).not.toBeInTheDocument();
  });

  it('removes the optimistic user message when generalchat:error fires before persistence', async () => {
    const user = userEvent.setup();
    render(<GeneralChat ollamaReady />);

    const input = await screen.findByPlaceholderText('Search across your library…');
    await user.type(input, 'What is ATP?');
    await user.click(screen.getByRole('button', {name: 'Send'}));

    await waitFor(() => {
      expect(screen.getByText('What is ATP?')).toBeInTheDocument();
    });

    emitWailsEvent('generalchat:error', {message: 'general chat retrieve failed', jobId: 'job-g1'});

    await waitFor(() => {
      expect(screen.getByRole('alert')).toHaveTextContent('general chat retrieve failed');
    });
    expect(screen.queryByText('What is ATP?')).not.toBeInTheDocument();
  });

  it('removes the optimistic user message when generalchat:error arrives before StartGeneralChat resolves', async () => {
    let resolveStart: ((value: string) => void) | undefined;
    mocks.startGeneralChat.mockImplementation(
      () =>
        new Promise((resolve) => {
          resolveStart = resolve;
        }),
    );
    const user = userEvent.setup();
    render(<GeneralChat ollamaReady />);

    const input = await screen.findByPlaceholderText('Search across your library…');
    await user.type(input, 'What is ATP?');
    await user.click(screen.getByRole('button', {name: 'Send'}));

    expect(await screen.findByText('What is ATP?')).toBeInTheDocument();
    emitWailsEvent('generalchat:error', {message: 'general chat send failed', jobId: 'job-late'});
    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
    resolveStart?.('job-late');
    await waitFor(() => {
      expect(screen.getByRole('alert')).toHaveTextContent('general chat send failed');
    });

    await waitFor(() => {
      expect(screen.queryByText('What is ATP?')).not.toBeInTheDocument();
    });
  });

  it('blocks a new send until an early error is reconciled with its start response', async () => {
    let resolveFirstStart: ((value: string) => void) | undefined;
    mocks.startGeneralChat.mockImplementation(() => {
      if (!resolveFirstStart) {
        return new Promise((resolve) => {
          resolveFirstStart = resolve;
        });
      }
      return Promise.resolve('job-second');
    });
    const user = userEvent.setup();
    render(<GeneralChat ollamaReady />);

    const input = await screen.findByPlaceholderText('Search across your library…');
    const send = screen.getByRole('button', {name: 'Send'});
    await user.type(input, 'First question');
    await user.click(send);

    expect(await screen.findByText('First question')).toBeInTheDocument();
    emitWailsEvent('generalchat:error', {message: 'general chat send failed', jobId: 'job-first'});
    await user.type(input, 'Second question');
    expect(send).toBeDisabled();
    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
    resolveFirstStart?.('job-first');
    await waitFor(() => {
      expect(screen.getByRole('alert')).toHaveTextContent('general chat send failed');
    });

    expect(send).toBeEnabled();
    await user.click(send);
    await waitFor(() => {
      expect(mocks.startGeneralChat).toHaveBeenCalledTimes(2);
      expect(screen.getByText('Second question')).toBeInTheDocument();
    });

    await user.type(input, 'Third question');
    await waitFor(() => {
      expect(screen.queryByText('First question')).not.toBeInTheDocument();
    });

    await user.keyboard('{Enter}');
    await waitFor(() => {
      expect(mocks.steerGeneralChat).toHaveBeenCalledWith('job-second', 'gemma3:4b', 'ask', 'Third question');
    });
    expect(mocks.startGeneralChat).toHaveBeenCalledTimes(2);
    expect(screen.getByText('Second question')).toBeInTheDocument();
  });
});

describe('GeneralChat steer', () => {
  it('steers the active response instead of queueing a second send', async () => {
    const user = userEvent.setup();
    render(<GeneralChat ollamaReady />);
    const input = await screen.findByPlaceholderText('Search across your library…');
    const send = screen.getByRole('button', {name: 'Send'});

    await user.type(input, 'First question');
    await user.click(send);
    await waitFor(() => expect(mocks.startGeneralChat).toHaveBeenCalledTimes(1));

    await user.type(input, 'Second question');
    await user.keyboard('{Enter}');
    await waitFor(() => {
      expect(mocks.steerGeneralChat).toHaveBeenCalledWith('job-g1', 'gemma3:4b', 'ask', 'Second question');
    });
    expect(mocks.startGeneralChat).toHaveBeenCalledTimes(1);

    const loadsBefore = mocks.listGeneralChatMessages.mock.calls.length;
    emitWailsEvent('generalchat:token', {messageId: 2, jobId: 'job-g1', token: 'Partial'});
    emitWailsEvent('generalchat:done', {messageId: 2, jobId: 'job-g1'});
    expect(await screen.findByText('Partial')).toBeInTheDocument();
    expect(screen.getByText('Second question')).toBeInTheDocument();
    expect(mocks.listGeneralChatMessages).toHaveBeenCalledTimes(loadsBefore);

    emitWailsEvent('generalchat:done', {messageId: 4, jobId: 'job-g2'});
    await waitFor(() => expect(mocks.listGeneralChatMessages).toHaveBeenCalledTimes(loadsBefore + 1));
  });

  it('waits for the active job id before steering', async () => {
    let resolveStart: (jobId: string) => void = () => {};
    mocks.startGeneralChat.mockReturnValueOnce(
      new Promise<string>((resolve) => {
        resolveStart = resolve;
      }),
    );
    const user = userEvent.setup();
    render(<GeneralChat ollamaReady />);
    const input = await screen.findByPlaceholderText('Search across your library…');

    await user.type(input, 'First question');
    await user.keyboard('{Enter}');
    await user.type(input, 'Second question');
    await user.keyboard('{Enter}');

    expect(mocks.steerGeneralChat).not.toHaveBeenCalled();
    expect(mocks.startGeneralChat).toHaveBeenCalledTimes(1);
    resolveStart('job-g1');
  });
});

describe('GeneralChat reload failures', () => {
  it('keeps visible history when ListGeneralChatMessages rejects after done', async () => {
    mocks.listGeneralChatMessages.mockResolvedValueOnce([]).mockRejectedValueOnce(new Error('database unavailable'));

    const user = userEvent.setup();
    render(<GeneralChat ollamaReady />);
    const input = await screen.findByPlaceholderText('Search across your library…');

    await user.type(input, 'What is ATP?');
    await user.click(screen.getByRole('button', {name: 'Send'}));

    emitWailsEvent('generalchat:token', {messageId: 2, token: 'ATP stores energy.'});
    emitWailsEvent('generalchat:done', {messageId: 2, jobId: 'job-g1'});

    expect(await screen.findByText('ATP stores energy.')).toBeInTheDocument();
    expect(await screen.findByText('What is ATP?')).toBeInTheDocument();
    expect(await screen.findByRole('alert')).toHaveTextContent('Could not load chat history.');
  });

  it('keeps a newer optimistic message when an earlier reload finishes late', async () => {
    let resolveFirstReload: ((value: unknown[]) => void) | undefined;
    mocks.listGeneralChatMessages
      .mockResolvedValueOnce([])
      .mockImplementationOnce(
        () =>
          new Promise((resolve) => {
            resolveFirstReload = resolve;
          }),
      )
      .mockResolvedValue([]);
    mocks.startGeneralChat.mockResolvedValueOnce('job-1').mockResolvedValueOnce('job-2');

    const user = userEvent.setup();
    render(<GeneralChat ollamaReady />);
    const input = await screen.findByPlaceholderText('Search across your library…');

    await user.type(input, 'First question');
    await user.click(screen.getByRole('button', {name: 'Send'}));
    await waitFor(() => expect(mocks.startGeneralChat).toHaveBeenCalledTimes(1));
    emitWailsEvent('generalchat:done', {messageId: 2, jobId: 'job-1'});
    await waitFor(() => expect(resolveFirstReload).toBeDefined());

    await user.type(input, 'Second question');
    await user.click(screen.getByRole('button', {name: 'Send'}));
    expect(await screen.findByText('Second question')).toBeInTheDocument();

    resolveFirstReload?.([{id: 1, role: 'user', body: 'First question'}]);
    await waitFor(() => {
      expect(screen.getByText('Second question')).toBeInTheDocument();
    });
  });
});

describe('GeneralChat initial list failure', () => {
  it('shows an error instead of the empty state when history fails to load', async () => {
    mocks.listGeneralChatMessages.mockRejectedValue(new Error('database unavailable'));
    render(<GeneralChat ollamaReady />);

    expect(await screen.findByRole('alert')).toHaveTextContent('Could not load chat history.');
    expect(
      screen.queryByText(
        'Ask anything about your study material. Citations show which notes and references informed each answer.',
      ),
    ).not.toBeInTheDocument();
  });
});

describe('GeneralChat disabled state', () => {
  it('shows disabled copy and disables Send when Ollama is not ready', async () => {
    render(<GeneralChat ollamaReady={false} />);

    expect(await screen.findByText(/local ai is not ready/i)).toBeInTheDocument();
    expect(screen.getByRole('button', {name: 'Send'})).toBeDisabled();
    expect(screen.getByRole('button', {name: 'Chat mode: Chat'})).toBeDisabled();
  });
});

describe('GeneralChat layout', () => {
  it('keeps the message box loose, with only Send in it and the mode and model under it', async () => {
    render(<GeneralChat ollamaReady />);

    const box = await screen.findByRole('textbox', {name: 'General chat message'});
    const form = box.closest('form')!;
    expect(
      Array.from(form.querySelectorAll('.lb-cbox button')).map((button) => button.getAttribute('aria-label')),
    ).toEqual(['Send']);
    const bar = form.querySelector('.lb-cbar')!;
    expect(bar).toContainElement(screen.getByRole('button', {name: 'Chat mode: Chat'}));
    expect(bar).toContainElement(await screen.findByRole('button', {name: /^Chat model gemma3:4b/}));
  });

  it('opens the mode menu with one line on each mode and closes it on Escape', async () => {
    const user = userEvent.setup();
    render(<GeneralChat ollamaReady />);

    const chip = await screen.findByRole('button', {name: 'Chat mode: Chat'});
    await user.click(chip);
    const menu = screen.getByRole('menu', {name: 'Chat mode'});
    expect(menu).toHaveTextContent('Answers your question');
    expect(menu).toHaveTextContent('Asks questions back');
    expect(screen.getByRole('menuitemradio', {name: /^Chat/})).toHaveAttribute('aria-checked', 'true');

    await user.keyboard('{Escape}');
    expect(screen.queryByRole('menu', {name: 'Chat mode'})).not.toBeInTheDocument();
    expect(chip).toHaveFocus();
  });

  it('sends in Socratic mode once it is picked in the menu', async () => {
    const user = userEvent.setup();
    render(<GeneralChat ollamaReady />);

    await user.click(await screen.findByRole('button', {name: 'Chat mode: Chat'}));
    await user.click(screen.getByRole('menuitemradio', {name: /Socratic/}));
    expect(screen.getByRole('button', {name: 'Chat mode: Socratic'})).toBeInTheDocument();
    await user.type(screen.getByRole('textbox', {name: 'General chat message'}), 'Quiz me{Enter}');

    await waitFor(() => {
      expect(mocks.startGeneralChat).toHaveBeenCalledWith('gemma3:4b', 'socratic', 'Quiz me');
    });
  });

  it('starts a new line with Shift+Enter instead of sending', async () => {
    const user = userEvent.setup();
    render(<GeneralChat ollamaReady />);

    const box = await screen.findByRole('textbox', {name: 'General chat message'});
    await user.type(box, 'One{Shift>}{Enter}{/Shift}Two');

    expect(box).toHaveValue('One\nTwo');
    expect(mocks.startGeneralChat).not.toHaveBeenCalled();
  });
});

describe('GeneralChat citations as links', () => {
  const transcript = [
    {id: 1, role: 'user', body: 'Where does respiration happen?'},
    {
      id: 2,
      role: 'assistant',
      body: 'In the mitochondria.',
      citations: [
        {title: 'Cell respiration', sourceKind: 'note', sourceId: 41},
        {title: 'Biology handbook', sourceKind: 'source_document', sourceId: 7},
      ],
    },
  ];

  it('opens the source note of a citation', async () => {
    mocks.listGeneralChatMessages.mockResolvedValue(transcript);
    const onOpenNote = vi.fn();
    const user = userEvent.setup();
    render(<GeneralChat ollamaReady onOpenNote={onOpenNote} />);

    const citation = await screen.findByRole('button', {name: 'Cell respiration'});
    expect(citation.querySelector('svg')).toHaveAttribute('aria-hidden', 'true');
    await user.click(citation);

    expect(onOpenNote).toHaveBeenCalledWith(41);
  });

  it('only names a source that is not a note', async () => {
    mocks.listGeneralChatMessages.mockResolvedValue(transcript);
    render(<GeneralChat ollamaReady onOpenNote={vi.fn()} />);

    expect(await screen.findByText('Biology handbook')).toBeInTheDocument();
    expect(screen.queryByRole('button', {name: 'Biology handbook'})).not.toBeInTheDocument();
  });
});

describe('side chat remains distinct', () => {
  it('keeps Ask AI side chat on StartChat bindings', async () => {
    render(<SideChat noteId={41} open ollamaReady selection="" noteBody="" />);
    expect(await screen.findByText("Ask a question about the note you're reading.")).toBeInTheDocument();
    expect(mocks.listChatMessages).toHaveBeenCalledWith(41);
    expect(mocks.listGeneralChatMessages).not.toHaveBeenCalled();
  });
});

describe('GeneralChat auto-scroll', () => {
  it('auto-scrolls message container to bottom as tokens stream and messages are appended', async () => {
    const user = userEvent.setup();
    render(<GeneralChat ollamaReady />);
    const container = screen.getByLabelText('General chat messages');

    Object.defineProperty(container, 'scrollHeight', {
      configurable: true,
      get: () => 640,
    });

    const input = await screen.findByPlaceholderText('Search across your library…');
    await user.type(input, 'What is ATP?');
    await user.click(screen.getByRole('button', {name: 'Send'}));

    await waitFor(() => {
      expect(container.scrollTop).toBe(640);
    });

    Object.defineProperty(container, 'scrollHeight', {
      configurable: true,
      get: () => 880,
    });

    emitWailsEvent('generalchat:token', {messageId: 9, token: 'ATP stores energy'});

    await waitFor(() => {
      expect(container.scrollTop).toBe(880);
    });
  });

  it('does not pull the view down when the reader has scrolled up', async () => {
    const user = userEvent.setup();
    render(<GeneralChat ollamaReady />);
    const container = screen.getByLabelText('General chat messages');
    Object.defineProperty(container, 'scrollHeight', {configurable: true, get: () => 1000});
    Object.defineProperty(container, 'clientHeight', {configurable: true, get: () => 200});

    const input = await screen.findByPlaceholderText('Search across your library…');
    await user.type(input, 'What is ATP?');
    await user.click(screen.getByRole('button', {name: 'Send'}));
    await waitFor(() => {
      expect(container.scrollTop).toBe(1000);
    });

    container.scrollTop = 40;
    container.dispatchEvent(new Event('scroll'));
    emitWailsEvent('generalchat:token', {messageId: 9, token: 'ATP stores energy'});

    await waitFor(() => {
      expect(screen.getByText(/ATP stores energy/)).toBeInTheDocument();
    });
    expect(container.scrollTop).toBe(40);
  });

  it('returns to the newest message when the reader sends after scrolling up', async () => {
    const user = userEvent.setup();
    render(<GeneralChat ollamaReady />);
    const container = screen.getByLabelText('General chat messages');
    Object.defineProperty(container, 'scrollHeight', {configurable: true, get: () => 1000});
    Object.defineProperty(container, 'clientHeight', {configurable: true, get: () => 200});

    const input = await screen.findByPlaceholderText('Search across your library…');
    await user.type(input, 'What is ATP?');
    await user.click(screen.getByRole('button', {name: 'Send'}));
    await waitFor(() => {
      expect(container.scrollTop).toBe(1000);
    });

    emitWailsEvent('generalchat:done', {messageId: 2});
    container.scrollTop = 40;
    container.dispatchEvent(new Event('scroll'));
    await user.type(input, 'And mitochondria?');
    const send = screen.getByRole('button', {name: 'Send'});
    await waitFor(() => expect(send).toBeEnabled());
    await user.click(send);

    await waitFor(() => {
      expect(screen.getByText('And mitochondria?')).toBeInTheDocument();
      expect(container.scrollTop).toBe(1000);
    });
  });
});

describe('GeneralChat width and scroll styling', () => {
  it('scrolls the messages in their own well with the chat scrollbar', async () => {
    render(<GeneralChat ollamaReady />);

    expect(await screen.findByLabelText('General chat messages')).toHaveClass('lb-msgs', 'chat-scrollbar');
  });

  it('centers the composer when empty and moves it to the bottom once a message is sent', async () => {
    const user = userEvent.setup();
    render(<GeneralChat ollamaReady />);

    const page = await screen.findByTestId('general-chat-page');
    await waitFor(() => expect(page).toHaveClass('lb-chat', 'empty'));
    expect(screen.getByRole('heading', {name: 'Where should we begin?'})).toBeInTheDocument();

    await user.type(screen.getByLabelText('General chat message'), 'Hello{Enter}');

    await waitFor(() => expect(page).not.toHaveClass('empty'));
  });
});
