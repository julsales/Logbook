import '@testing-library/jest-dom/vitest';
import {act, cleanup, render, screen, waitFor, within} from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import {afterEach, describe, expect, it, vi} from 'vitest';
import {ModelPicker} from '../components/ModelPicker';
import noteCss from '../styles/note.css?raw';
import {AI_LANGUAGE_EVENT, CHAT_MODEL_EVENT, CHAT_MODEL_INSTALL_EVENT, fitText} from '../lib/chatModel';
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
  socraticModelStatus: vi.fn(),
}));

vi.mock('../../wailsjs/go/main/App', () => ({
  ListChatModelChoices: mocks.listChatModelChoices,
  SelectedChatModel: mocks.selectedChatModel,
  SetSelectedChatModel: mocks.setSelectedChatModel,
  SocraticModelStatus: mocks.socraticModelStatus,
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
  mocks.socraticModelStatus.mockResolvedValue({id: '', installed: false});
});

mocks.selectedChatModel.mockResolvedValue('qwen3:8b');
mocks.listChatModelChoices.mockResolvedValue([
  {id: 'qwen3:8b', compatible: true, recommended: true, installed: true},
  {id: 'qwen3:4b', compatible: true, recommended: false, installed: false},
  {id: 'qwen3:14b', compatible: false, recommended: false, installed: false},
]);
mocks.socraticModelStatus.mockResolvedValue({id: '', installed: false});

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
  it('keeps language guidance out of the picker', async () => {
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
  it('shows the selected model on the chip', async () => {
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

  it('marks the model in use with a check and the words, apart from its name', async () => {
    const user = userEvent.setup();
    render(<ModelPicker />);
    await user.click(await screen.findByRole('button', {name: /^Chat model/}));

    const current = screen.getByRole('option', {name: /qwen3:8b/, selected: true});
    const badge = within(current).getByText('Using this');
    expect(badge).toHaveClass('lb-mpcur');
    expect(badge.querySelector('svg')).not.toBeNull();
    // The name is the model id alone, in the machine font.
    expect(current.querySelector('.machine-text')).toHaveTextContent(/^qwen3:8b$/);
    expect(screen.getAllByText('Using this')).toHaveLength(1);
  });

  it('says why each model fits this machine, or does not', async () => {
    mocks.listChatModelChoices.mockResolvedValue([
      {
        id: 'qwen3:14b',
        compatible: true,
        recommended: true,
        installed: true,
        weightGB: 9.3,
        summary: 'Strong reasoning',
        needsGB: 10.43,
        budgetGB: 16,
        budgetSource: 'gpu',
      },
      {
        id: 'qwen3:8b',
        compatible: true,
        recommended: false,
        installed: true,
        weightGB: 5.2,
        needsGB: 5.92,
        budgetGB: 16,
        budgetSource: 'gpu',
      },
      {
        id: 'qwen3:30b',
        compatible: false,
        recommended: false,
        installed: false,
        weightGB: 19,
        needsGB: 21.1,
        budgetGB: 16,
        budgetSource: 'gpu',
      },
    ]);
    mocks.selectedChatModel.mockResolvedValue('qwen3:14b');
    const user = userEvent.setup();
    render(<ModelPicker />);
    await user.click(await screen.findByRole('button', {name: /^Chat model/}));

    const best = within(screen.getByRole('group', {name: 'Best for this machine'})).getByRole('option');
    expect(best).toHaveTextContent('qwen3:14b');
    expect(best).toHaveTextContent('Strong reasoning');
    expect(best).toHaveTextContent('9.3 GB · Fits in 16 GB GPU');
    expect(screen.getByRole('option', {name: /qwen3:30b/})).toHaveTextContent(
      '19.0 GB · Needs about 22 GB, more than the 16 GB GPU',
    );
  });

  it('names system memory when there is no graphics card, and stays plain without figures', () => {
    expect(fitText({compatible: true, needsGB: 3, budgetGB: 7.5, budgetSource: 'ram'})).toBe(
      'Fits in 7.5 GB of memory',
    );
    expect(fitText({compatible: true})).toBe('Fits this machine');
    expect(fitText({compatible: false})).toBe('May not fit this machine');
  });

  it('explains the amber dot in words on the row and in a legend', async () => {
    const user = userEvent.setup();
    render(<ModelPicker />);
    await user.click(await screen.findByRole('button', {name: /^Chat model/}));

    const missing = screen.getByRole('option', {name: /qwen3:4b/});
    expect(within(missing).getByText('Not on this machine yet')).toBeInTheDocument();
    expect(missing.querySelector('.lb-mpdot')).toHaveAttribute('aria-hidden', 'true');
    expect(
      screen.getByText('Not on this machine yet. Choose it here, then download it in Settings.'),
    ).toBeInTheDocument();
  });

  it('shows no legend when every model is on this machine', async () => {
    mocks.listChatModelChoices.mockResolvedValue([
      {id: 'qwen3:8b', compatible: true, recommended: true, installed: true},
    ]);
    const user = userEvent.setup();
    render(<ModelPicker />);
    await user.click(await screen.findByRole('button', {name: /^Chat model/}));
    expect(screen.queryByText(/then download it in Settings/)).not.toBeInTheDocument();
  });

  it('wraps a long description instead of cutting it', () => {
    const body = (selector: string) =>
      noteCss.match(new RegExp(`\\n  ${selector.replace('.', '\\.')} \\{([^}]*)\\}`))?.[1] ?? '';
    for (const selector of ['.lb-mpd', '.lb-mpn']) {
      expect(body(selector), selector).toMatch(/overflow-wrap: anywhere/);
      expect(body(selector), selector).not.toMatch(/text-overflow|white-space: nowrap/);
    }
    expect(body('.lb-mp')).toMatch(/max-width: calc\(100vw - 32px\)/);
  });

  it('opens with the keyboard, picks with Enter and closes', async () => {
    const user = userEvent.setup();
    render(<ModelPicker />);
    const chip = await screen.findByRole('button', {name: /^Chat model/});
    chip.focus();
    await user.keyboard('{Enter}');
    expect(screen.getByRole('listbox', {name: 'Chat models'})).toBeInTheDocument();
    await waitFor(() => expect(screen.getByRole('option', {name: /qwen3:8b/})).toHaveFocus());

    await user.keyboard('{End}');
    expect(screen.getByRole('option', {name: /qwen3:14b/})).toHaveFocus();
    await user.keyboard('{Home}{Enter}');
    await waitFor(() => expect(mocks.setSelectedChatModel).toHaveBeenCalledWith('qwen3:8b'));
    await waitFor(() => expect(screen.queryByRole('listbox')).not.toBeInTheDocument());
  });

  it('defaults to the installed Socratic model in Socratic mode while allowing switching to another model', async () => {
    mocks.socraticModelStatus.mockResolvedValue({
      id: 'hf.co/julsales/logbook-socratic-qwen3-1.7b:Q4_K_M',
      installed: true,
      weightGB: 1.1,
    });
    const user = userEvent.setup();
    const seen: string[] = [];
    const {rerender} = render(<ModelPicker mode="socratic" onModelChange={(id) => seen.push(id)} />);

    const chip = await screen.findByRole('button', {name: 'Chat model logbook-socratic-qwen3-1.7b'});
    expect(within(chip).getByText('ML')).toBeInTheDocument();
    expect(seen.at(-1)).toBe('hf.co/julsales/logbook-socratic-qwen3-1.7b:Q4_K_M');

    // User can open the picker in Socratic mode and choose a general model without overwriting SelectedChatModel.
    await user.click(chip);
    expect(screen.getByRole('group', {name: 'Socratic model'})).toBeInTheDocument();
    await user.click(screen.getByRole('option', {name: /qwen3:8b/i}));
    expect(mocks.setSelectedChatModel).not.toHaveBeenCalled();
    expect(await screen.findByRole('button', {name: 'Chat model qwen3:8b'})).toBeInTheDocument();
    expect(seen.at(-1)).toBe('qwen3:8b');

    // Switching back to the Socratic model works too.
    await user.click(screen.getByRole('button', {name: 'Chat model qwen3:8b'}));
    await user.click(screen.getByRole('option', {name: /logbook-socratic-qwen3-1\.7b/i}));
    expect(await screen.findByRole('button', {name: 'Chat model logbook-socratic-qwen3-1.7b'})).toBeInTheDocument();
    expect(seen.at(-1)).toBe('hf.co/julsales/logbook-socratic-qwen3-1.7b:Q4_K_M');

    // Leaving Socratic mode restores the general chat model.
    rerender(<ModelPicker mode="ask" onModelChange={(id) => seen.push(id)} />);
    expect(await screen.findByRole('button', {name: /^Chat model qwen3:8b/})).toBeInTheDocument();
    expect(seen.at(-1)).toBe('qwen3:8b');
  });

  it('keeps the regular chat model picker in Socratic mode when the Socratic model is not installed', async () => {
    mocks.socraticModelStatus.mockResolvedValue({
      id: 'hf.co/julsales/logbook-socratic-qwen3-1.7b:Q4_K_M',
      installed: false,
    });
    render(<ModelPicker mode="socratic" />);
    expect(await screen.findByRole('button', {name: /^Chat model qwen3:8b/})).toBeInTheDocument();
    expect(screen.queryByText('ML')).not.toBeInTheDocument();
  });
});
