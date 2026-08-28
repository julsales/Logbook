import '@testing-library/jest-dom/vitest';
import {cleanup, render, screen, waitFor} from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import {afterEach, beforeAll, describe, expect, it, vi} from 'vitest';
import {GeneralChat} from '../components/GeneralChat';
import {SideChat} from '../components/SideChat';
import {chatInputRow, chatModeRow, generalChatPage} from '../components/classes';
import {emitWailsEvent, resetWailsEventMock} from './wailsEventMock';

const mocks = vi.hoisted(() => ({
  listChatMessages: vi.fn(),
  listGeneralChatMessages: vi.fn(),
  recommendedChatModel: vi.fn(),
  selectedChatModel: vi.fn(),
  listChatModelChoices: vi.fn(),
  setSelectedChatModel: vi.fn(),
  startChat: vi.fn(),
  startGeneralChat: vi.fn(),
  confirmChatFlashcards: vi.fn(),
  proposeChatAction: vi.fn(),
}));

vi.mock('../lib/wailsEvents', async () => {
  const mock = await import('./wailsEventMock');
  return {
    onWailsEvent: mock.onWailsEvent,
  };
});

vi.mock('../../wailsjs/go/main/App', () => ({
  ConfirmChatFlashcards: mocks.confirmChatFlashcards,
  ListChatMessages: mocks.listChatMessages,
  ListGeneralChatMessages: mocks.listGeneralChatMessages,
  ProposeChatAction: mocks.proposeChatAction,
  RecommendedChatModel: mocks.recommendedChatModel,
  SelectedChatModel: mocks.selectedChatModel,
  ListChatModelChoices: mocks.listChatModelChoices,
  SetSelectedChatModel: mocks.setSelectedChatModel,
  StartChat: mocks.startChat,
  StartGeneralChat: mocks.startGeneralChat,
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
  mocks.startChat.mockResolvedValue('job-1');
});

mocks.recommendedChatModel.mockResolvedValue('gemma3:4b');
mocks.selectedChatModel.mockResolvedValue('gemma3:4b');
mocks.listChatModelChoices.mockResolvedValue([{id: 'gemma3:4b', compatible: true, recommended: true}]);
mocks.listGeneralChatMessages.mockResolvedValue([]);
mocks.listChatMessages.mockResolvedValue([]);
mocks.startGeneralChat.mockResolvedValue('job-g1');
mocks.startChat.mockResolvedValue('job-1');

describe('GeneralChat empty state', () => {
  it('shows a corner chat model picker', async () => {
    render(<GeneralChat ollamaReady />);

    expect(await screen.findByRole('button', {name: 'Chat model'})).toHaveTextContent('gemma3:4b');
  });

  it('shows the library empty state when there are no messages', async () => {
    render(<GeneralChat ollamaReady />);

    expect(await screen.findByText('Ask anything about your study material. Citations show which notes and references informed each answer.')).toBeInTheDocument();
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

    await user.click(await screen.findByRole('button', {name: 'Explain'}));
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
      {id: 2, role: 'assistant', body: 'ATP stores energy.', citations: [{title: 'Cells', sourceKind: 'note', sourceId: 41}]},
    ]);

    render(<GeneralChat ollamaReady />);

    expect(await screen.findByText('ATP stores energy.')).toBeInTheDocument();
    expect(screen.getByText('Cells')).toBeInTheDocument();
    expect(screen.getByRole('list', {name: 'Citations'})).toBeInTheDocument();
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
    mocks.listGeneralChatMessages
      .mockResolvedValueOnce([])
      .mockResolvedValueOnce([
        {id: 1, role: 'user', body: 'What is ATP?'},
        {id: 2, role: 'assistant', body: 'ATP stores energy.', citations: [{title: 'Cells', sourceKind: 'note', sourceId: 41}]},
      ]);

    render(<GeneralChat ollamaReady />);
    await screen.findByPlaceholderText('Search across your library…');

    emitWailsEvent('generalchat:token', {messageId: 2, token: 'ATP stores energy.'});
    emitWailsEvent('generalchat:done', {messageId: 2});

    expect(await screen.findByText('Cells')).toBeInTheDocument();
    expect(screen.getByRole('list', {name: 'Citations'})).toBeInTheDocument();
  });
});

describe('GeneralChat disabled state', () => {
  it('shows disabled copy and disables Send when Ollama is not ready', async () => {
    render(<GeneralChat ollamaReady={false} />);

    expect(await screen.findByText(/local ai is not ready/i)).toBeInTheDocument();
    expect(screen.getByRole('button', {name: 'Send'})).toBeDisabled();
    expect(screen.getByRole('button', {name: 'Ask'})).toBeDisabled();
  });
});

describe('GeneralChat layout', () => {
  it('uses wrapping layout classes for desktop and narrow widths', () => {
    expect(generalChatPage).toMatch(/max-sm:overflow-x-hidden/);
    expect(chatModeRow).toMatch(/flex-wrap/);
    expect(chatInputRow).toMatch(/flex-wrap/);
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
