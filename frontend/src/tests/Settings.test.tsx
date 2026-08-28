import '@testing-library/jest-dom/vitest';
import {cleanup, render, screen, waitFor, within} from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import {afterEach, describe, expect, it, vi} from 'vitest';
import {Settings} from '../components/Settings';
import {emitWailsEvent, resetWailsEventMock} from './wailsEventMock';

const mocks = vi.hoisted(() => ({
  listDownloadableModels: vi.fn(),
  startModelPull: vi.fn(),
  selectedChatModel: vi.fn(),
  getChatPreprompt: vi.fn(),
  setChatPreprompt: vi.fn(),
  logFilePath: vi.fn(),
}));

vi.mock('../lib/wailsEvents', async () => {
  const mock = await import('./wailsEventMock');
  return {
    onWailsEvent: mock.onWailsEvent,
  };
});

vi.mock('../../wailsjs/go/main/App', () => ({
  ListDownloadableModels: mocks.listDownloadableModels,
  StartModelPull: mocks.startModelPull,
  SelectedChatModel: mocks.selectedChatModel,
  GetChatPreprompt: mocks.getChatPreprompt,
  SetChatPreprompt: mocks.setChatPreprompt,
  LogFilePath: mocks.logFilePath,
}));

const catalog = [
  {id: 'qwen3:8b', installed: true, compatible: true, recommended: true, embed: false, weightGB: 5.2},
  {id: 'qwen3:4b', installed: false, compatible: true, recommended: false, embed: false, weightGB: 2.5},
  {id: 'qwen3:30b', installed: false, compatible: false, recommended: false, embed: false, weightGB: 19},
  {id: 'llama3.1:8b', installed: false, compatible: true, recommended: false, embed: false, weightGB: 4.9},
  {id: 'nomic-embed-text', installed: false, compatible: true, recommended: false, embed: true, weightGB: 0.274},
];

async function openAI(user: ReturnType<typeof userEvent.setup>) {
  render(<Settings ollamaReady theme="dark" workspaceLabel="My study notes" />);
  await user.click(screen.getByRole('button', {name: 'AI and Chat'}));
}

afterEach(() => {
  cleanup();
  vi.clearAllMocks();
  resetWailsEventMock();
  mocks.listDownloadableModels.mockResolvedValue(catalog);
  mocks.startModelPull.mockResolvedValue('job-pull');
  mocks.selectedChatModel.mockResolvedValue('qwen3:8b');
  mocks.getChatPreprompt.mockResolvedValue('You are a helpful study assistant.');
  mocks.setChatPreprompt.mockResolvedValue(undefined);
  mocks.logFilePath.mockResolvedValue('C:\\Users\\Ju\\AppData\\Roaming\\Logbook\\logs\\logbook.jsonl');
});

mocks.listDownloadableModels.mockResolvedValue(catalog);
mocks.selectedChatModel.mockResolvedValue('qwen3:8b');
mocks.getChatPreprompt.mockResolvedValue('');
mocks.logFilePath.mockResolvedValue('');

describe('Settings wireframe', () => {
  it('opens on Personalization with the wireframe section nav', () => {
    render(<Settings ollamaReady />);

    expect(screen.getByRole('heading', {name: 'Settings'})).toBeInTheDocument();
    expect(screen.getByText('Preferences, workspace, sync, integrations, AI, and account controls.')).toBeInTheDocument();
    const nav = screen.getByRole('navigation', {name: 'Settings sections'});
    expect(within(nav).getByRole('button', {name: 'Personalization'})).toBeInTheDocument();
    expect(within(nav).getByRole('button', {name: 'Workspace'})).toBeInTheDocument();
    expect(within(nav).getByRole('button', {name: 'Sync'})).toBeInTheDocument();
    expect(within(nav).getByRole('button', {name: 'Integrations'})).toBeInTheDocument();
    expect(within(nav).getByRole('button', {name: 'AI and Chat'})).toBeInTheDocument();
    expect(within(nav).getByRole('button', {name: 'Account'})).toBeInTheDocument();
    expect(screen.getByRole('heading', {name: 'Personalization'})).toBeInTheDocument();
    expect(screen.getByRole('button', {name: 'Toggle theme'})).toBeInTheDocument();
  });

  it('shows a full-width card with extra models in a scroll box', async () => {
    const user = userEvent.setup();
    await openAI(user);

    expect(await screen.findByText('Active Model')).toBeInTheDocument();
    expect(screen.getByText('Chat model is chosen from the titlebar. Download a model here if it is not on this machine yet.')).toBeInTheDocument();
    expect(within(screen.getByRole('list', {name: 'Installed models'})).getByText('qwen3:8b')).toBeInTheDocument();
    expect(screen.queryByRole('button', {name: 'Download qwen3:4b'})).not.toBeInTheDocument();

    await user.click(screen.getByRole('button', {name: 'More models (4)'}));
    const list = screen.getByRole('region', {name: 'More models'});
    expect(list.className).toMatch(/\bh-52\b/);
    expect(list.className).toMatch(/overflow-y-scroll/);
    expect(within(list).getByText('qwen3:4b')).toBeInTheDocument();
    expect(within(list).getByText('qwen3:30b')).toBeInTheDocument();
    expect(within(list).getByText('llama3.1:8b')).toBeInTheDocument();
    expect(screen.getByRole('button', {name: 'Download qwen3:4b'})).toBeEnabled();
    expect(screen.getByText('Active Model').parentElement?.className).not.toMatch(/max-w-sm/);
    expect(screen.getByText('Active Model').parentElement?.className).toMatch(/rounded-\[6px\]/);
    expect(screen.queryByRole('button', {name: 'Change'})).not.toBeInTheDocument();
    expect(screen.queryByRole('button', {name: '+ Browse available models'})).not.toBeInTheDocument();
    expect(screen.queryByRole('combobox')).not.toBeInTheDocument();
  });

  it('downloads a model from the compact list icon', async () => {
    const user = userEvent.setup();
    await openAI(user);

    await user.click(await screen.findByRole('button', {name: 'More models (4)'}));
    await user.click(screen.getByRole('button', {name: 'Download qwen3:4b'}));
    await waitFor(() => {
      expect(mocks.startModelPull).toHaveBeenCalledWith('qwen3:4b');
    });

    emitWailsEvent('model:pull', {model: 'qwen3:4b', status: 'pulling', completed: 50, total: 100});
    expect(await screen.findByText('qwen3:4b: 50%')).toBeInTheDocument();

    mocks.listDownloadableModels.mockResolvedValue(
      catalog.map((model) => (model.id === 'qwen3:4b' ? {...model, installed: true} : model)),
    );
    emitWailsEvent('model:pull', {model: 'qwen3:4b', status: 'done'});

    await waitFor(() => {
      expect(screen.queryByRole('button', {name: 'Download qwen3:4b'})).not.toBeInTheDocument();
      expect(within(screen.getByRole('list', {name: 'Installed models'})).getByText('qwen3:4b')).toBeInTheDocument();
    });
  });

  it('still lets the user click download when Ollama is not ready so the error can surface', async () => {
    const user = userEvent.setup();
    mocks.startModelPull.mockRejectedValue(new Error('local AI is not ready'));
    render(<Settings ollamaReady={false} />);
    await user.click(screen.getByRole('button', {name: 'AI and Chat'}));
    await user.click(await screen.findByRole('button', {name: 'More models (4)'}));
    await user.click(screen.getByRole('button', {name: 'Download qwen3:4b'}));
    await waitFor(() => {
      expect(mocks.startModelPull).toHaveBeenCalledWith('qwen3:4b');
    });
    expect(await screen.findByRole('alert')).toHaveTextContent('local AI is not ready');
  });

  it('asks again before pulling a model that may not fit', async () => {
    const user = userEvent.setup();
    await openAI(user);
    await user.click(await screen.findByRole('button', {name: 'More models (4)'}));
    await user.click(screen.getByRole('button', {name: 'Download qwen3:30b (may not fit this machine)'}));
    expect(mocks.startModelPull).not.toHaveBeenCalled();
    await user.click(screen.getByRole('button', {name: 'Confirm download qwen3:30b'}));
    await waitFor(() => {
      expect(mocks.startModelPull).toHaveBeenCalledWith('qwen3:30b');
    });
  });
});
