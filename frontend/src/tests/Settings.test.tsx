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
  setSelectedChatModel: vi.fn(),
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
  SetSelectedChatModel: mocks.setSelectedChatModel,
  GetChatPreprompt: mocks.getChatPreprompt,
  SetChatPreprompt: mocks.setChatPreprompt,
  LogFilePath: mocks.logFilePath,
}));

const catalog = [
  {id: 'qwen3:8b', installed: true, compatible: true, recommended: true, embed: false, weightGB: 5.2},
  {id: 'qwen3:4b', installed: false, compatible: true, recommended: false, embed: false, weightGB: 2.5},
  {id: 'qwen3:30b', installed: false, compatible: false, recommended: false, embed: false, weightGB: 19},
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
  mocks.setSelectedChatModel.mockResolvedValue(undefined);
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

  it('shows the Active Model card with Use, Change, and Browse', async () => {
    const user = userEvent.setup();
    await openAI(user);

    expect(await screen.findByText('Active Model')).toBeInTheDocument();
    const list = screen.getByRole('region', {name: 'Active Model'});
    expect(list.className).toMatch(/max-h-/);
    expect(list.className).toMatch(/overflow-y-scroll/);
    expect(within(list).getByText('qwen3:8b')).toBeInTheDocument();
    expect(screen.getByText('5.2 GB')).toBeInTheDocument();
    expect(screen.getByText('Active')).toBeInTheDocument();
    expect(screen.getByRole('button', {name: 'Change'})).toBeInTheDocument();
    expect(screen.getByRole('button', {name: '+ Browse available models'})).toBeInTheDocument();
    expect(screen.queryByRole('combobox')).not.toBeInTheDocument();
  });

  it('downloads a browsed model from the Active Model card', async () => {
    const user = userEvent.setup();
    await openAI(user);

    await user.click(await screen.findByRole('button', {name: '+ Browse available models'}));
    expect(within(screen.getByText('qwen3:4b').parentElement as HTMLElement).getByRole('button', {name: 'Download qwen3:4b'})).toBeEnabled();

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
      expect(screen.getByRole('button', {name: 'Use qwen3:4b'})).toBeInTheDocument();
    });
  });

  it('still lets the user click download when Ollama is not ready so the error can surface', async () => {
    const user = userEvent.setup();
    mocks.startModelPull.mockRejectedValue(new Error('local AI is not ready'));
    render(<Settings ollamaReady={false} />);
    await user.click(screen.getByRole('button', {name: 'AI and Chat'}));
    await user.click(await screen.findByRole('button', {name: '+ Browse available models'}));
    await user.click(await screen.findByRole('button', {name: 'Download qwen3:4b'}));
    await waitFor(() => {
      expect(mocks.startModelPull).toHaveBeenCalledWith('qwen3:4b');
    });
    expect(await screen.findByRole('alert')).toHaveTextContent('local AI is not ready');
  });

  it('activates a cached model with Use', async () => {
    const user = userEvent.setup();
    mocks.listDownloadableModels.mockResolvedValue([
      {id: 'qwen3:8b', installed: true, compatible: true, recommended: true, embed: false, weightGB: 5.2},
      {id: 'qwen3:4b', installed: true, compatible: true, recommended: false, embed: false, weightGB: 2.5},
    ]);
    await openAI(user);

    await user.click(await screen.findByRole('button', {name: 'Use qwen3:4b'}));
    await waitFor(() => {
      expect(mocks.setSelectedChatModel).toHaveBeenCalledWith('qwen3:4b');
    });
  });
});
