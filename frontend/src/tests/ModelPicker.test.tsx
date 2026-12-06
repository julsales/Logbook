import '@testing-library/jest-dom/vitest';
import {act, cleanup, render, screen, waitFor} from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import {afterEach, describe, expect, it, vi} from 'vitest';
import {ModelPicker} from '../components/ModelPicker';
import {AI_LANGUAGE_EVENT, CHAT_MODEL_EVENT, CHAT_MODEL_INSTALL_EVENT} from '../lib/chatModel';
import {emitWorkspaceOpened} from '../lib/workspaceEvents';
import {emitWailsEvent, resetWailsEventMock} from './wailsEventMock';

vi.mock('../lib/wailsEvents', async () => {
  const mock = await import('./wailsEventMock');
  return {
    onWailsEvent: mock.onWailsEvent,
  };
});

const mocks = vi.hoisted(() => ({
  listChatModelChoices: vi.fn(),
  selectedChatModel: vi.fn(),
  setSelectedChatModel: vi.fn(),
}));

vi.mock('../../wailsjs/go/main/App', () => ({
  ListChatModelChoices: mocks.listChatModelChoices,
  SelectedChatModel: mocks.selectedChatModel,
  SetSelectedChatModel: mocks.setSelectedChatModel,
}));

afterEach(() => {
  cleanup();
  vi.clearAllMocks();
  resetWailsEventMock();
  mocks.selectedChatModel.mockResolvedValue('qwen3:8b');
  mocks.listChatModelChoices.mockResolvedValue([
    {id: 'qwen3:8b', compatible: true, recommended: true, installed: true},
    {id: 'qwen3:4b', compatible: true, recommended: false, installed: false},
    {id: 'qwen3:14b', compatible: false, recommended: false, installed: false},
  ]);
  mocks.setSelectedChatModel.mockResolvedValue(undefined);
});

mocks.selectedChatModel.mockResolvedValue('qwen3:8b');
mocks.listChatModelChoices.mockResolvedValue([
  {id: 'qwen3:8b', compatible: true, recommended: true, installed: true},
  {id: 'qwen3:4b', compatible: true, recommended: false, installed: false},
  {id: 'qwen3:14b', compatible: false, recommended: false, installed: false},
]);

describe('ModelPicker', () => {
  it('reloads the model order when the AI language changes and ignores a late older response', async () => {
    let resolve!: (rows: unknown[]) => void;
    mocks.listChatModelChoices
      .mockReturnValueOnce(
        new Promise((r) => {
          resolve = r;
        }),
      )
      .mockResolvedValueOnce([
        {id: 'qwen3:8b', compatible: true, recommended: true, installed: true},
        {id: 'qwen3:4b', compatible: true, recommended: false, installed: true},
      ]);
    const user = userEvent.setup();
    render(<ModelPicker />);
    await waitFor(() => expect(mocks.listChatModelChoices).toHaveBeenCalledTimes(1));
    act(() => window.dispatchEvent(new Event(AI_LANGUAGE_EVENT)));
    await waitFor(() => expect(mocks.listChatModelChoices).toHaveBeenCalledTimes(2));
    await user.click(screen.getByRole('button', {name: /^Chat model/}));
    expect(await screen.findByRole('option', {name: /qwen3:4b/})).toBeInTheDocument();
    await act(async () => resolve([{id: 'qwen3:8b', compatible: true, recommended: true, installed: true}]));
    expect(screen.getByRole('option', {name: /qwen3:4b/})).toBeInTheDocument();
  });
  it('keeps language guidance out of the corner picker', async () => {
    mocks.listChatModelChoices.mockResolvedValueOnce([
      {
        id: 'qwen3:8b',
        compatible: true,
        recommended: true,
        installed: true,
        languageFit: 'Japanese: support not documented',
        languageSupported: false,
      },
    ]);
    const user = userEvent.setup();
    render(<ModelPicker />);
    const button = await screen.findByRole('button', {name: 'Chat model qwen3:8b'});
    await user.click(button);
    expect(screen.queryByText(/Japanese/)).not.toBeInTheDocument();
  });
  it('shows the selected model in the corner control', async () => {
    render(<ModelPicker />);
    expect(await screen.findByRole('button', {name: /^Chat model/})).toHaveTextContent('qwen3:8b');
  });

  it('moves between options with the arrow keys it promises', async () => {
    const user = userEvent.setup();
    render(<ModelPicker />);

    await user.click(await screen.findByRole('button', {name: /^Chat model/}));
    const options = screen.getAllByRole('option');
    expect(options[0]).toHaveFocus();

    await user.keyboard('{ArrowDown}');
    expect(options[1]).toHaveFocus();
    await user.keyboard('{End}');
    expect(options[options.length - 1]).toHaveFocus();
    await user.keyboard('{Home}');
    expect(options[0]).toHaveFocus();
  });

  it('closes on Escape and returns focus to its button', async () => {
    const user = userEvent.setup();
    render(<ModelPicker />);
    const button = await screen.findByRole('button', {name: /^Chat model qwen3:8b/});

    await user.click(button);
    expect(await screen.findByRole('listbox')).toBeInTheDocument();
    await user.keyboard('{Escape}');

    expect(screen.queryByRole('listbox')).not.toBeInTheDocument();
    expect(button).toHaveFocus();
  });

  it('stays open after choosing a model that still has to be downloaded', async () => {
    const user = userEvent.setup();
    render(<ModelPicker />);

    await user.click(await screen.findByRole('button', {name: /^Chat model/}));
    await user.click(screen.getByRole('option', {name: /qwen3:4b/i}));

    await waitFor(() => {
      expect(mocks.setSelectedChatModel).toHaveBeenCalledWith('qwen3:4b');
    });
    // Closing here would read as "done" while the weights are still missing.
    expect(screen.getByRole('listbox', {name: 'Chat models'})).toBeInTheDocument();
    expect(screen.getByRole('button', {name: 'Download qwen3:4b in Settings'})).toBeInTheDocument();
  });

  it('hands the install request to the page that owns the download', async () => {
    const user = userEvent.setup();
    const seen: string[] = [];
    const onInstall = () => seen.push('install');
    window.addEventListener(CHAT_MODEL_INSTALL_EVENT, onInstall);
    mocks.selectedChatModel.mockResolvedValue('qwen3:4b');
    render(<ModelPicker />);

    await user.click(await screen.findByRole('button', {name: /^Chat model/}));
    await user.click(screen.getByRole('button', {name: 'Download qwen3:4b in Settings'}));

    expect(seen).toEqual(['install']);
    expect(screen.queryByRole('listbox', {name: 'Chat models'})).not.toBeInTheDocument();
    window.removeEventListener(CHAT_MODEL_INSTALL_EVENT, onInstall);
  });

  it('closes once the chosen model is already on this machine', async () => {
    const user = userEvent.setup();
    mocks.selectedChatModel.mockResolvedValue('qwen3:4b');
    render(<ModelPicker />);

    await user.click(await screen.findByRole('button', {name: /^Chat model/}));
    await user.click(screen.getByRole('option', {name: /qwen3:8b/i}));

    await waitFor(() => {
      expect(screen.queryByRole('listbox', {name: 'Chat models'})).not.toBeInTheDocument();
    });
  });

  it('keeps the menu open and says so when switching fails', async () => {
    const user = userEvent.setup();
    mocks.setSelectedChatModel.mockRejectedValue(new Error('workspace is not open'));
    render(<ModelPicker />);

    await user.click(await screen.findByRole('button', {name: /^Chat model/}));
    await user.click(screen.getByRole('option', {name: /qwen3:4b/i}));

    expect(await screen.findByRole('alert')).toHaveTextContent('Could not switch the chat model.');
    expect(screen.getByRole('listbox', {name: 'Chat models'})).toBeInTheDocument();
  });

  it('names the selection and its missing state for screen readers', async () => {
    mocks.selectedChatModel.mockResolvedValue('qwen3:4b');
    render(<ModelPicker />);

    expect(
      await screen.findByRole('button', {name: 'Chat model qwen3:4b, not on this machine yet'}),
    ).toBeInTheDocument();
  });

  it('reports download progress on the chip, not just in settings', async () => {
    mocks.selectedChatModel.mockResolvedValue('qwen3:4b');
    render(<ModelPicker />);
    expect(await screen.findByText('not here')).toBeInTheDocument();

    emitWailsEvent('model:pull', {model: 'qwen3:4b', status: 'pulling', completed: 45, total: 100});
    expect(await screen.findByText('45%')).toBeInTheDocument();
    expect(screen.queryByText('not here')).not.toBeInTheDocument();

    // A pull for some other model must not hijack the chip.
    emitWailsEvent('model:pull', {model: 'qwen3:8b', status: 'pulling', completed: 90, total: 100});
    expect(screen.getByText('45%')).toBeInTheDocument();
  });

  it('drops the missing marker once the model finishes downloading', async () => {
    mocks.selectedChatModel.mockResolvedValue('qwen3:4b');
    render(<ModelPicker />);
    expect(await screen.findByText('Not on this machine yet')).toBeInTheDocument();

    mocks.listChatModelChoices.mockResolvedValue([
      {id: 'qwen3:8b', compatible: true, recommended: true, installed: true},
      {id: 'qwen3:4b', compatible: true, recommended: false, installed: true},
    ]);
    emitWailsEvent('model:pull', {model: 'qwen3:4b', status: 'done'});

    await waitFor(() => {
      expect(screen.queryByText('Not on this machine yet')).not.toBeInTheDocument();
    });
  });

  it('re-reads the workspace selection once the workspace is open', async () => {
    mocks.selectedChatModel.mockResolvedValueOnce('qwen3:8b').mockResolvedValue('qwen2.5:3b');
    render(<ModelPicker />);
    expect(await screen.findByRole('button', {name: /^Chat model/})).toHaveTextContent('qwen3:8b');

    emitWorkspaceOpened();
    await waitFor(() => {
      expect(screen.getByRole('button', {name: /^Chat model/})).toHaveTextContent('qwen2.5:3b');
    });
  });

  it('normalizes Wails Go-style choice fields', async () => {
    mocks.listChatModelChoices.mockResolvedValue([
      {ID: 'qwen3:8b', Compatible: true, Recommended: true},
      {ID: 'qwen3:4b', Compatible: true, Recommended: false},
    ]);
    const user = userEvent.setup();
    render(<ModelPicker />);
    await user.click(await screen.findByRole('button', {name: /^Chat model/}));
    expect(screen.getByRole('option', {name: /qwen3:8b/i})).toBeInTheDocument();
    expect(screen.getByText('Best for this machine')).toBeInTheDocument();
  });

  it('lists catalog models and lets the user pick one', async () => {
    const user = userEvent.setup();
    const seen: string[] = [];
    const onChanged = (event: Event) => {
      seen.push(String((event as CustomEvent<string>).detail ?? ''));
    };
    window.addEventListener(CHAT_MODEL_EVENT, onChanged);
    render(<ModelPicker />);

    await user.click(await screen.findByRole('button', {name: /^Chat model/}));
    expect(screen.getByRole('option', {name: /qwen3:8b/i})).toHaveAttribute('aria-selected', 'true');
    expect(screen.getByText('Best for this machine')).toBeInTheDocument();
    expect(screen.getByText('Also fits this machine')).toBeInTheDocument();
    expect(screen.getByText('May not fit')).toBeInTheDocument();
    expect(screen.getByText('On this machine')).toBeInTheDocument();

    await user.click(screen.getByRole('option', {name: /qwen3:4b/i}));
    await waitFor(() => {
      expect(mocks.setSelectedChatModel).toHaveBeenCalledWith('qwen3:4b');
    });
    expect(seen).toEqual(['qwen3:4b']);
    expect(screen.getByRole('button', {name: /^Chat model/})).toHaveTextContent('qwen3:4b');
    window.removeEventListener(CHAT_MODEL_EVENT, onChanged);
  });
});
