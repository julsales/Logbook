import '@testing-library/jest-dom/vitest';
import {act, cleanup, render, screen, waitFor, within} from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import {afterEach, beforeAll, beforeEach, describe, expect, it, vi} from 'vitest';
import {GeneralChat} from '../components/GeneralChat';
import {resetWailsEventMock} from './wailsEventMock';

const mocks = vi.hoisted(() => ({
  listGeneralChatMessages: vi.fn(),
  listGeneralChats: vi.fn(),
  searchGeneralChats: vi.fn(),
  renameGeneralChat: vi.fn(),
  deleteGeneralChat: vi.fn(),
  newGeneralChat: vi.fn(),
  openGeneralChat: vi.fn(),
}));

vi.mock('../lib/wailsEvents', async () => {
  const mock = await import('./wailsEventMock');
  return {onWailsEvent: mock.onWailsEvent};
});

vi.mock('../../wailsjs/go/main/App', () => ({
  GetRAGStatus: vi.fn().mockResolvedValue({IndexedNotes: 0, PendingSources: 0}),
  ReindexKnowledge: vi.fn(),
  ListChatModelChoices: vi.fn().mockResolvedValue([{id: 'gemma3:4b', compatible: true, recommended: true}]),
  RecommendedChatModel: vi.fn().mockResolvedValue('gemma3:4b'),
  SelectedChatModel: vi.fn().mockResolvedValue('gemma3:4b'),
  SetSelectedChatModel: vi.fn(),
  StartGeneralChat: vi.fn(),
  SteerGeneralChat: vi.fn(),
  ListGeneralChatMessages: mocks.listGeneralChatMessages,
  RunningGeneralChat: vi.fn(async () => ({jobId: '', message: ''})),
  ListGeneralChats: mocks.listGeneralChats,
  SearchGeneralChats: mocks.searchGeneralChats,
  RenameGeneralChat: mocks.renameGeneralChat,
  DeleteGeneralChat: mocks.deleteGeneralChat,
  NewGeneralChat: mocks.newGeneralChat,
  OpenGeneralChat: mocks.openGeneralChat,
}));

const now = new Date();
const daysAgo = (days: number) => new Date(now.getFullYear(), now.getMonth(), now.getDate() - days, 12).toISOString();

const conversation = (id: number, title: string, days: number, extra: object = {}) => ({
  id,
  title,
  updatedAt: daysAgo(days),
  messageCount: 2,
  current: false,
  snippet: '',
  ...extra,
});

const current = conversation(1, 'Glycolysis', 0, {current: true});
const older = conversation(2, 'French Revolution', 20);

beforeAll(() => {
  (globalThis as {ResizeObserver?: typeof ResizeObserver}).ResizeObserver = class {
    observe() {}
    unobserve() {}
    disconnect() {}
  };
});

beforeEach(() => {
  mocks.listGeneralChatMessages.mockResolvedValue([{id: 5, role: 'user', body: 'current question'}]);
  mocks.listGeneralChats.mockResolvedValue([current, older]);
  mocks.searchGeneralChats.mockResolvedValue([current, older]);
  mocks.renameGeneralChat.mockResolvedValue(undefined);
  mocks.deleteGeneralChat.mockResolvedValue(undefined);
  mocks.newGeneralChat.mockResolvedValue(undefined);
  mocks.openGeneralChat.mockResolvedValue(undefined);
});

afterEach(() => {
  cleanup();
  vi.clearAllMocks();
  resetWailsEventMock();
});

async function openMenu() {
  const user = userEvent.setup();
  render(<GeneralChat ollamaReady />);
  await screen.findByText('current question');
  await user.click(screen.getByRole('button', {name: 'History'}));
  await screen.findByRole('button', {name: /French Revolution/});
  return user;
}

/** The row of one conversation, by its title. */
function row(title: string) {
  return screen.getByRole('button', {name: new RegExp(title)}).closest('li') as HTMLElement;
}

describe('chat history menu', () => {
  it('groups the conversations by date', async () => {
    await openMenu();

    const menu = screen.getByRole('list', {name: 'Conversation history'});
    expect(within(menu).getByRole('heading', {name: 'Today'})).toBeInTheDocument();
    expect(within(menu).getByRole('heading', {name: 'Older'})).toBeInTheDocument();
    expect(within(menu).queryByRole('heading', {name: 'Yesterday'})).not.toBeInTheDocument();
  });

  it('renames a conversation and reads the list again', async () => {
    const user = await openMenu();
    await user.click(within(row('French Revolution')).getByRole('button', {name: 'Rename conversation'}));

    const dialog = screen.getByRole('dialog', {name: 'Rename conversation'});
    const field = within(dialog).getByLabelText('Name');
    expect(field).toHaveValue('French Revolution');
    mocks.listGeneralChats.mockResolvedValue([current, {...older, title: 'History test'}]);
    await user.clear(field);
    await user.type(field, 'History test{Enter}');

    expect(mocks.renameGeneralChat).toHaveBeenCalledWith(2, 'History test');
    expect(await screen.findByRole('button', {name: /History test/})).toBeInTheDocument();
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
  });

  it('asks before deleting, and Escape cancels only the question', async () => {
    const user = await openMenu();
    await user.click(within(row('French Revolution')).getByRole('button', {name: 'Delete conversation'}));
    expect(screen.getByRole('dialog', {name: 'Delete this conversation?'})).toHaveTextContent('French Revolution');

    await user.keyboard('{Escape}');

    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
    expect(mocks.deleteGeneralChat).not.toHaveBeenCalled();
    expect(screen.getByRole('list', {name: 'Conversation history'})).toBeInTheDocument();
  });

  it('deletes another conversation without touching the open one', async () => {
    const user = await openMenu();
    await user.click(within(row('French Revolution')).getByRole('button', {name: 'Delete conversation'}));
    mocks.listGeneralChats.mockResolvedValue([current]);
    await user.click(within(screen.getByRole('dialog')).getByRole('button', {name: 'Delete'}));

    expect(mocks.deleteGeneralChat).toHaveBeenCalledWith(2);
    await waitFor(() => expect(screen.queryByRole('button', {name: /French Revolution/})).not.toBeInTheDocument());
    expect(screen.getByText('current question')).toBeInTheDocument();
    expect(mocks.listGeneralChatMessages).toHaveBeenCalledTimes(1);
  });

  it('shows an empty transcript after the open conversation is deleted', async () => {
    const user = await openMenu();
    await user.click(within(row('Glycolysis')).getByRole('button', {name: 'Delete conversation'}));
    mocks.listGeneralChatMessages.mockResolvedValue([]);
    await user.click(within(screen.getByRole('dialog')).getByRole('button', {name: 'Delete'}));

    await waitFor(() => expect(screen.queryByText('current question')).not.toBeInTheDocument());
  });

  it('keeps the question open when a delete fails', async () => {
    mocks.deleteGeneralChat.mockRejectedValue(new Error('general chat send already in progress'));
    const user = await openMenu();
    await user.click(within(row('French Revolution')).getByRole('button', {name: 'Delete conversation'}));
    await user.click(within(screen.getByRole('dialog')).getByRole('button', {name: 'Delete'}));

    expect(await screen.findByRole('alert')).toHaveTextContent('general chat send already in progress');
    expect(screen.getByRole('dialog')).toBeInTheDocument();
  });

  it('keeps a newer dialog open when an earlier rename finishes late', async () => {
    let finish = () => {};
    mocks.renameGeneralChat.mockReturnValueOnce(new Promise<void>((resolve) => (finish = resolve)));
    const user = await openMenu();
    await user.click(within(row('French Revolution')).getByRole('button', {name: 'Rename conversation'}));
    await user.type(within(screen.getByRole('dialog')).getByLabelText('Name'), ' notes{Enter}');
    await user.keyboard('{Escape}');
    await user.click(within(row('Glycolysis')).getByRole('button', {name: 'Rename conversation'}));
    const field = within(screen.getByRole('dialog')).getByLabelText('Name');
    await user.type(field, ' half typed');

    await act(async () => finish());

    expect(field).toBeInTheDocument();
    expect(field).toHaveValue('Glycolysis half typed');
    expect(mocks.listGeneralChats).toHaveBeenCalledTimes(2);
  });

  it('offers no rename or delete for the conversation that is still empty', async () => {
    mocks.listGeneralChats.mockResolvedValue([conversation(3, '', 0, {current: true, messageCount: 0}), older]);
    await openMenu();

    expect(within(row('Untitled')).getAllByRole('button')).toHaveLength(1);
  });
});

describe('all conversations page', () => {
  async function openPage() {
    const user = await openMenu();
    await user.click(screen.getByRole('button', {name: 'All conversations'}));
    await screen.findByRole('heading', {name: 'All conversations'});
    await screen.findByRole('button', {name: /French Revolution/});
    return user;
  }

  it('searches as the person types and shows the matching text', async () => {
    const user = await openPage();
    expect(mocks.searchGeneralChats).toHaveBeenLastCalledWith('');

    mocks.searchGeneralChats.mockResolvedValue([{...older, snippet: '…the Bastille fell…'}]);
    await user.type(screen.getByRole('searchbox', {name: 'Search conversations'}), 'bastille');

    await waitFor(() => expect(mocks.searchGeneralChats).toHaveBeenLastCalledWith('bastille'));
    expect(await screen.findByText('…the Bastille fell…')).toBeInTheDocument();
    expect(screen.queryByRole('button', {name: /Glycolysis/})).not.toBeInTheDocument();
  });

  it('leaves out the new conversation that has no message yet', async () => {
    mocks.searchGeneralChats.mockResolvedValue([conversation(3, '', 0, {current: true, messageCount: 0}), older]);
    await openPage();

    expect(screen.queryByRole('button', {name: /Untitled/})).not.toBeInTheDocument();
  });

  it('says when nothing matches', async () => {
    const user = await openPage();
    mocks.searchGeneralChats.mockResolvedValue([]);
    await user.type(screen.getByRole('searchbox'), 'zzz');

    expect(await screen.findByText('No conversation matches “zzz”.')).toBeInTheDocument();
  });

  it('opens a conversation back in the chat', async () => {
    const user = await openPage();
    mocks.listGeneralChatMessages.mockResolvedValue([{id: 8, role: 'user', body: 'old question'}]);
    await user.click(screen.getByRole('button', {name: /French Revolution/}));

    expect(mocks.openGeneralChat).toHaveBeenCalledWith(2);
    expect(await screen.findByText('old question')).toBeInTheDocument();
    expect(screen.queryByRole('heading', {name: 'All conversations'})).not.toBeInTheDocument();
  });

  it('deletes from the page and searches again', async () => {
    const user = await openPage();
    await user.click(within(row('French Revolution')).getByRole('button', {name: 'Delete conversation'}));
    mocks.searchGeneralChats.mockResolvedValue([current]);
    await user.click(within(screen.getByRole('dialog')).getByRole('button', {name: 'Delete'}));

    await waitFor(() => expect(screen.queryByRole('button', {name: /French Revolution/})).not.toBeInTheDocument());
    expect(screen.getByRole('heading', {name: 'All conversations'})).toBeInTheDocument();
  });

  it('goes back to the chat as it was, draft included', async () => {
    const user = userEvent.setup();
    render(<GeneralChat ollamaReady />);
    await screen.findByText('current question');
    await user.type(screen.getByLabelText('General chat message'), 'half a question');
    await user.click(screen.getByRole('button', {name: 'History'}));
    await user.click(await screen.findByRole('button', {name: 'All conversations'}));

    await user.click(screen.getByRole('button', {name: 'Back to chat'}));

    expect(screen.getByLabelText('General chat message')).toHaveValue('half a question');
    expect(screen.getByText('current question')).toBeInTheDocument();
  });
});
