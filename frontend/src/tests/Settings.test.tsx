import '@testing-library/jest-dom/vitest';
import {cleanup, render, screen, waitFor, within} from '@testing-library/react';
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

const catalog = [
  {id: 'qwen3:8b', installed: true, compatible: true, recommended: true, embed: false},
  {id: 'qwen3:4b', installed: false, compatible: true, recommended: false, embed: false},
  {id: 'qwen3:30b', installed: false, compatible: false, recommended: false, embed: false},
  {id: 'nomic-embed-text', installed: false, compatible: true, recommended: false, embed: true},
];

afterEach(() => {
  cleanup();
  vi.clearAllMocks();
  resetWailsEventMock();
  mocks.listDownloadableModels.mockResolvedValue(catalog);
  mocks.startModelPull.mockResolvedValue('job-pull');
});

mocks.listDownloadableModels.mockResolvedValue(catalog);

describe('Settings model downloads', () => {
  it('shows a compact scroll box with a download icon on each catalog row', async () => {
    render(<Settings ollamaReady />);

    const box = await screen.findByRole('region', {name: 'Available to download'});
    expect(box.className).toMatch(/max-h-/);
    expect(box.className).toMatch(/overflow-y-auto/);
    expect(within(box).getByRole('button', {name: 'Download qwen3:4b'})).toBeEnabled();
    expect(within(box).getByRole('button', {name: 'Download qwen3:30b'})).toBeEnabled();
    expect(within(box).getByRole('button', {name: 'Download nomic-embed-text'})).toBeEnabled();
    expect(within(box).queryByRole('button', {name: 'Download qwen3:8b'})).not.toBeInTheDocument();
    expect(screen.queryByRole('button', {name: /^Download$/})).not.toBeInTheDocument();
    expect(screen.queryByRole('combobox')).not.toBeInTheDocument();
  });

  it('groups options by fit', async () => {
    render(<Settings ollamaReady />);

    const box = await screen.findByRole('region', {name: 'Available to download'});
    expect(within(box).getByText('Fits this machine')).toBeInTheDocument();
    expect(within(box).getByText('May not fit')).toBeInTheDocument();
    expect(within(box).getByText('Embeddings')).toBeInTheDocument();
  });

  it('lists installed models separately', async () => {
    render(<Settings ollamaReady />);

    const installed = await screen.findByRole('list', {name: 'Installed models'});
    expect(within(installed).getAllByRole('listitem')).toHaveLength(1);
    expect(within(installed).getByText('qwen3:8b')).toBeInTheDocument();
  });

  it('still lets the user click download when Ollama is not ready so the error can surface', async () => {
    const user = userEvent.setup();
    mocks.startModelPull.mockRejectedValue(new Error('local AI is not ready'));
    render(<Settings ollamaReady={false} />);

    await user.click(await screen.findByRole('button', {name: 'Download qwen3:4b'}));
    await waitFor(() => {
      expect(mocks.startModelPull).toHaveBeenCalledWith('qwen3:4b');
    });
    expect(await screen.findByRole('alert')).toHaveTextContent('local AI is not ready');
  });

  it('pulls that row and shows progress', async () => {
    const user = userEvent.setup();
    render(<Settings ollamaReady />);

    await user.click(await screen.findByRole('button', {name: 'Download qwen3:4b'}));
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
      const installed = screen.getByRole('list', {name: 'Installed models'});
      expect(within(installed).getByText('qwen3:4b')).toBeInTheDocument();
    });
    const box = screen.getByRole('region', {name: 'Available to download'});
    expect(within(box).queryByRole('button', {name: 'Download qwen3:4b'})).not.toBeInTheDocument();
  });

  it('hides the download box when every catalog model is downloaded', async () => {
    mocks.listDownloadableModels.mockResolvedValue(catalog.map((model) => ({...model, installed: true})));
    render(<Settings ollamaReady />);

    expect(await screen.findByText('All catalog models are downloaded.')).toBeInTheDocument();
    expect(screen.queryByRole('region', {name: 'Available to download'})).not.toBeInTheDocument();
  });

  it('tells the user when nothing is downloaded yet', async () => {
    mocks.listDownloadableModels.mockResolvedValue(catalog.map((model) => ({...model, installed: false})));
    render(<Settings ollamaReady />);

    expect(await screen.findByText('No models downloaded yet.')).toBeInTheDocument();
    expect(screen.queryByRole('list', {name: 'Installed models'})).not.toBeInTheDocument();
  });
});
