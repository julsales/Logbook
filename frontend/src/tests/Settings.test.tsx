import '@testing-library/jest-dom/vitest';
import {cleanup, render, screen, waitFor} from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import {afterEach, describe, expect, it, vi} from 'vitest';
import {Settings} from '../components/Settings';
import {emitWailsEvent, resetWailsEventMock} from './wailsEventMock';

const mocks = vi.hoisted(() => ({
  listDownloadableModels: vi.fn(),
  startModelPull: vi.fn(),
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
}));

afterEach(() => {
  cleanup();
  vi.clearAllMocks();
  resetWailsEventMock();
  mocks.listDownloadableModels.mockResolvedValue([
    {id: 'qwen3:8b', installed: true, compatible: true, recommended: true, embed: false},
    {id: 'qwen3:4b', installed: false, compatible: true, recommended: false, embed: false},
    {id: 'nomic-embed-text', installed: false, compatible: true, recommended: false, embed: true},
  ]);
  mocks.startModelPull.mockResolvedValue('job-pull');
});

mocks.listDownloadableModels.mockResolvedValue([
  {id: 'qwen3:8b', installed: true, compatible: true, recommended: true, embed: false},
  {id: 'qwen3:4b', installed: false, compatible: true, recommended: false, embed: false},
  {id: 'nomic-embed-text', installed: false, compatible: true, recommended: false, embed: true},
]);

describe('Settings download list', () => {
  it('lists models to download and marks installed ones', async () => {
    render(<Settings ollamaReady />);
    expect(screen.getByRole('heading', {name: 'Settings'})).toBeInTheDocument();
    expect(await screen.findByText('Installed')).toBeInTheDocument();
    expect(screen.getByRole('button', {name: 'Download qwen3:4b'})).toBeEnabled();
    expect(screen.getByRole('button', {name: 'Download nomic-embed-text'})).toBeEnabled();
    expect(screen.queryByRole('radiogroup', {name: 'Chat model'})).not.toBeInTheDocument();
  });

  it('disables download when Ollama is not ready', async () => {
    render(<Settings ollamaReady={false} />);
    expect(await screen.findByRole('button', {name: 'Download qwen3:4b'})).toBeDisabled();
  });

  it('starts a pull and shows progress', async () => {
    const user = userEvent.setup();
    render(<Settings ollamaReady />);
    await user.click(await screen.findByRole('button', {name: 'Download qwen3:4b'}));
    await waitFor(() => {
      expect(mocks.startModelPull).toHaveBeenCalledWith('qwen3:4b');
    });
    emitWailsEvent('model:pull', {model: 'qwen3:4b', status: 'pulling', completed: 50, total: 100});
    expect(await screen.findByText('qwen3:4b: 50%')).toBeInTheDocument();
    mocks.listDownloadableModels.mockResolvedValue([
      {id: 'qwen3:8b', installed: true, compatible: true, recommended: true, embed: false},
      {id: 'qwen3:4b', installed: true, compatible: true, recommended: false, embed: false},
      {id: 'nomic-embed-text', installed: false, compatible: true, recommended: false, embed: true},
    ]);
    emitWailsEvent('model:pull', {model: 'qwen3:4b', status: 'done'});
    await waitFor(() => {
      expect(screen.queryByRole('button', {name: 'Download qwen3:4b'})).not.toBeInTheDocument();
    });
  });
});
