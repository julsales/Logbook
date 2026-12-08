import '@testing-library/jest-dom/vitest';
import {act, cleanup, render, screen, waitFor, within} from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import {afterEach, describe, expect, it, vi} from 'vitest';
import {Settings} from '../components/Settings';
import {AI_LANGUAGE_EVENT, emitChatModelChange} from '../lib/chatModel';
import {emitWailsEvent, resetWailsEventMock} from './wailsEventMock';
import {resetENEMModelDownload} from '../ml/enemModelDownload';
import {resetSocraticModelDownload} from '../ml/socraticModelDownload';

const mocks = vi.hoisted(() => ({
  listDownloadableModels: vi.fn(),
  startModelPull: vi.fn(),
  cancelModelPull: vi.fn(),
  removeModel: vi.fn(),
  selectedChatModel: vi.fn(),
  getChatPreprompt: vi.fn(),
  setChatPreprompt: vi.fn(),
  logFilePath: vi.fn(),
  enemModelStatus: vi.fn(),
  startENEMModelDownload: vi.fn(),
  removeENEMModel: vi.fn(),
  cancelOperation: vi.fn(),
  socraticModelStatus: vi.fn(),
  startSocraticModelDownload: vi.fn(),
  removeSocraticModel: vi.fn(),
}));

vi.mock('../lib/wailsEvents', async () => {
  const mock = await import('./wailsEventMock');
  return {
    onWailsEvent: mock.onWailsEvent,
  };
});

vi.mock('../../wailsjs/go/main/App', () => ({
  GetAILanguage: vi.fn().mockResolvedValue({
    selected: '',
    resolved: 'en',
    options: [
      {code: '', name: 'Auto (system language)'},
      {code: 'en', name: 'English'},
    ],
  }),
  GetAIContext: vi
    .fn()
    .mockResolvedValue({selected: 0, resolved: 8192, model: 'gemma3:4b', options: [8192, 16384, 32768, 65536]}),
  SetAIContext: vi.fn().mockResolvedValue(undefined),
  SetAILanguage: vi.fn().mockResolvedValue(undefined),
  ListDownloadableModels: mocks.listDownloadableModels,
  StartModelPull: mocks.startModelPull,
  CancelModelPull: mocks.cancelModelPull,
  RemoveModel: mocks.removeModel,
  SelectedChatModel: mocks.selectedChatModel,
  GetChatPreprompt: mocks.getChatPreprompt,
  SetChatPreprompt: mocks.setChatPreprompt,
  LogFilePath: mocks.logFilePath,
  ENEMModelStatus: mocks.enemModelStatus,
  StartENEMModelDownload: mocks.startENEMModelDownload,
  RemoveENEMModel: mocks.removeENEMModel,
  CancelOperation: mocks.cancelOperation,
  SocraticModelStatus: mocks.socraticModelStatus,
  StartSocraticModelDownload: mocks.startSocraticModelDownload,
  RemoveSocraticModel: mocks.removeSocraticModel,
}));

const catalog = [
  {
    id: 'qwen3:8b',
    installed: true,
    compatible: true,
    recommended: true,
    embed: false,
    weightGB: 5.2,
    summary: 'Balanced study companion',
  },
  {
    id: 'qwen3:4b',
    installed: false,
    compatible: true,
    recommended: false,
    embed: false,
    weightGB: 2.5,
    summary: 'Quick answers',
  },
  {
    id: 'qwen3:30b',
    installed: false,
    compatible: false,
    recommended: false,
    embed: false,
    weightGB: 19,
    summary: 'Deepest reasoning',
  },
  {
    id: 'llama3.1:8b',
    installed: false,
    compatible: true,
    recommended: false,
    embed: false,
    weightGB: 4.9,
    summary: 'Llama alternative',
  },
  {
    id: 'nomic-embed-text',
    installed: false,
    compatible: true,
    recommended: false,
    embed: true,
    weightGB: 0.274,
    summary: 'Indexes notes',
  },
];

it('ignores an older language catalog after guidance has refreshed', async () => {
  let resolve!: (rows: unknown[]) => void;
  const withGuidance = (label: string) =>
    catalog.map((model) => ({...model, languageFit: model.id === 'qwen3:8b' ? label : '', languageSupported: true}));
  mocks.listDownloadableModels
    .mockReturnValueOnce(
      new Promise((r) => {
        resolve = r;
      }),
    )
    .mockResolvedValueOnce(withGuidance('Portuguese: documented support'));
  const user = userEvent.setup();
  await openAI(user);
  act(() => window.dispatchEvent(new Event(AI_LANGUAGE_EVENT)));
  expect((await screen.findAllByText('Portuguese: documented support')).length).toBeGreaterThan(0);
  await act(async () => resolve(withGuidance('English: old guidance')));
  expect(screen.queryAllByText('Portuguese: documented support').length).toBeGreaterThan(0);
  expect(screen.queryAllByText('English: old guidance')).toHaveLength(0);
});

async function openAI(user: ReturnType<typeof userEvent.setup>) {
  render(<Settings ollamaReady theme="dark" workspaceLabel="My study notes" />);
  await user.click(screen.getByRole('button', {name: 'AI and Chat'}));
}

afterEach(() => {
  cleanup();
  vi.clearAllMocks();
  resetWailsEventMock();
  resetENEMModelDownload();
  resetSocraticModelDownload();
  mocks.listDownloadableModels.mockResolvedValue(catalog);
  mocks.startModelPull.mockResolvedValue('job-pull');
  mocks.cancelModelPull.mockResolvedValue(undefined);
  mocks.removeModel.mockResolvedValue(undefined);
  mocks.selectedChatModel.mockResolvedValue('qwen3:8b');
  mocks.getChatPreprompt.mockResolvedValue('You are a helpful study assistant.');
  mocks.setChatPreprompt.mockResolvedValue(undefined);
  mocks.logFilePath.mockResolvedValue('C:\\Users\\Ju\\AppData\\Roaming\\Logbook\\logs\\logbook.jsonl');
  mocks.enemModelStatus.mockResolvedValue({published: true, installed: false, questions: 0, classifier: ''});
  mocks.startENEMModelDownload.mockResolvedValue('job-enem-model');
  mocks.removeENEMModel.mockResolvedValue(undefined);
  mocks.cancelOperation.mockResolvedValue(undefined);
  mocks.socraticModelStatus.mockResolvedValue({
    id: 'hf.co/julsales/logbook-socratic-qwen3-1.7b:Q4_K_M',
    published: true,
    installed: false,
    weightGB: 1.4,
  });
  mocks.startSocraticModelDownload.mockResolvedValue('job-socratic');
  mocks.removeSocraticModel.mockResolvedValue(undefined);
});

mocks.listDownloadableModels.mockResolvedValue(catalog);
mocks.selectedChatModel.mockResolvedValue('qwen3:8b');
mocks.getChatPreprompt.mockResolvedValue('');
mocks.logFilePath.mockResolvedValue('');
mocks.enemModelStatus.mockResolvedValue({published: true, installed: false, questions: 0, classifier: ''});
mocks.startENEMModelDownload.mockResolvedValue('job-enem-model');
mocks.removeENEMModel.mockResolvedValue(undefined);
mocks.socraticModelStatus.mockResolvedValue({
  id: 'hf.co/julsales/logbook-socratic-qwen3-1.7b:Q4_K_M',
  published: true,
  installed: false,
  weightGB: 1.4,
});
mocks.startSocraticModelDownload.mockResolvedValue('job-socratic');
mocks.removeSocraticModel.mockResolvedValue(undefined);

describe('Settings model list', () => {
  it('says why a model fits this machine, as the chat picker does', async () => {
    mocks.listDownloadableModels.mockResolvedValue([
      {
        id: 'qwen3:14b',
        installed: false,
        compatible: true,
        recommended: true,
        embed: false,
        weightGB: 9.3,
        summary: 'Strong reasoning',
        needsGB: 10.43,
        budgetGB: 16,
        budgetSource: 'gpu',
      },
      {
        id: 'qwen3:30b',
        installed: false,
        compatible: false,
        recommended: false,
        embed: false,
        weightGB: 19,
        summary: 'Deepest reasoning',
        needsGB: 21.1,
        budgetGB: 16,
        budgetSource: 'gpu',
      },
      {
        id: 'nomic-embed-text',
        installed: false,
        compatible: true,
        recommended: false,
        embed: true,
        weightGB: 0.27,
        summary: 'Indexes notes',
      },
    ]);
    const user = userEvent.setup();
    render(<Settings ollamaReady />);
    await user.click(screen.getByRole('button', {name: 'AI and Chat'}));

    expect(await screen.findByText('Fits in 16 GB GPU')).toBeInTheDocument();
    await user.click(await screen.findByRole('button', {name: /^More models/}));
    expect(screen.getByText('Needs about 22 GB, more than the 16 GB GPU')).toBeInTheDocument();
    // The embedding model fits every machine: it carries no fit line.
    expect(screen.getAllByText(/GB GPU$/)).toHaveLength(2);
  });
});

describe('Settings ENEM model', () => {
  it('lists the ENEM model as a downloadable predictive model next to the chat models', async () => {
    const user = userEvent.setup();
    render(<Settings ollamaReady />);
    await user.click(screen.getByRole('button', {name: 'Workspace'}));
    expect(screen.queryByText(/ENEM/)).not.toBeInTheDocument();

    await user.click(screen.getByRole('button', {name: 'AI and Chat'}));
    expect(await screen.findByText('Predictive models')).toBeInTheDocument();
    expect(await screen.findByRole('button', {name: 'Download the ENEM model'})).toBeEnabled();
    expect(screen.queryByText(/dataset|folder/i)).not.toBeInTheDocument();
  });

  it('keeps the download off until the model is published', async () => {
    const user = userEvent.setup();
    mocks.enemModelStatus.mockResolvedValue({published: false, installed: false, questions: 0, classifier: ''});
    await openAI(user);
    await waitFor(() => {
      expect(screen.getByRole('button', {name: 'Download the ENEM model'})).toBeDisabled();
    });
    expect(screen.getAllByText(/Not published yet/)).toHaveLength(1);
  });

  it('downloads the model, shows its progress, and reports the installed classifier', async () => {
    const user = userEvent.setup();
    await openAI(user);
    await user.click(await screen.findByRole('button', {name: 'Download the ENEM model'}));
    await waitFor(() => {
      expect(mocks.startENEMModelDownload).toHaveBeenCalledTimes(1);
    });
    expect(await screen.findByRole('progressbar', {name: 'Downloading the ENEM model'})).toBeInTheDocument();

    act(() => {
      emitWailsEvent('operation:progress', {
        JobID: 'job-enem-model',
        Current: 1,
        Total: 3,
        DisplayLabel: 'storing ENEM questions',
      });
    });
    expect(screen.getByRole('progressbar', {name: 'Downloading the ENEM model'})).toHaveAttribute(
      'aria-valuenow',
      '33',
    );

    act(() => {
      emitWailsEvent('enem:model:installed', {
        published: true,
        installed: true,
        questions: 393,
        classifier: 'logistic C=1',
      });
      emitWailsEvent('operation:done', {JobID: 'job-enem-model', Status: 'success'});
    });
    expect(await screen.findByText(/Installed \(logistic C=1, 393 ENEM questions\)/)).toBeInTheDocument();
    expect(screen.getByRole('button', {name: 'Remove the ENEM model'})).toBeEnabled();
  });

  it('releases the download and reports the failure when the job fails', async () => {
    const user = userEvent.setup();
    await openAI(user);
    await user.click(await screen.findByRole('button', {name: 'Download the ENEM model'}));
    expect(await screen.findByRole('progressbar', {name: 'Downloading the ENEM model'})).toBeInTheDocument();

    act(() => {
      emitWailsEvent('operation:done', {JobID: 'another-job', Status: 'error', Message: 'unrelated'});
    });
    expect(screen.getByRole('progressbar', {name: 'Downloading the ENEM model'})).toBeInTheDocument();

    act(() => {
      emitWailsEvent('operation:done', {JobID: 'job-enem-model', Status: 'error', Message: 'offline'});
    });
    expect(await screen.findByRole('button', {name: 'Download the ENEM model'})).toBeEnabled();
    expect(screen.getByRole('alert')).toHaveTextContent('Could not download the ENEM model.');
  });

  it('keeps a running download when the user leaves the section and comes back', async () => {
    const user = userEvent.setup();
    await openAI(user);
    await user.click(await screen.findByRole('button', {name: 'Download the ENEM model'}));
    expect(await screen.findByRole('progressbar', {name: 'Downloading the ENEM model'})).toBeInTheDocument();

    await user.click(screen.getByRole('button', {name: 'Workspace'}));
    act(() => {
      emitWailsEvent('operation:progress', {
        JobID: 'job-enem-model',
        Current: 2,
        Total: 3,
        DisplayLabel: 'storing ENEM questions',
      });
    });
    await user.click(screen.getByRole('button', {name: 'AI and Chat'}));

    expect(await screen.findByRole('progressbar', {name: 'Downloading the ENEM model'})).toHaveAttribute(
      'aria-valuenow',
      '67',
    );
    expect(screen.queryByRole('button', {name: 'Download the ENEM model'})).not.toBeInTheDocument();
    expect(mocks.startENEMModelDownload).toHaveBeenCalledTimes(1);
  });

  it('stops a running download', async () => {
    const user = userEvent.setup();
    await openAI(user);
    await user.click(await screen.findByRole('button', {name: 'Download the ENEM model'}));
    await user.click(await screen.findByRole('button', {name: 'Stop downloading the ENEM model'}));
    expect(mocks.cancelOperation).toHaveBeenCalledWith('job-enem-model');

    act(() => {
      emitWailsEvent('operation:done', {JobID: 'job-enem-model', Status: 'canceled'});
    });
    expect(await screen.findByRole('button', {name: 'Download the ENEM model'})).toBeEnabled();
    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
  });

  it('removes an installed model', async () => {
    const user = userEvent.setup();
    mocks.enemModelStatus.mockResolvedValue({
      published: true,
      installed: true,
      questions: 393,
      classifier: 'logistic C=1',
    });
    await openAI(user);
    mocks.enemModelStatus.mockResolvedValue({published: true, installed: false, questions: 0, classifier: ''});
    await user.click(await screen.findByRole('button', {name: 'Remove the ENEM model'}));
    expect(mocks.removeENEMModel).toHaveBeenCalledTimes(1);
    expect(await screen.findByRole('button', {name: 'Download the ENEM model'})).toBeEnabled();
  });
});

describe('Settings Socratic model', () => {
  const socraticID = 'hf.co/julsales/logbook-socratic-qwen3-1.7b:Q4_K_M';

  it('keeps the Socratic download off until the model is published', async () => {
    const user = userEvent.setup();
    mocks.socraticModelStatus.mockResolvedValue({id: socraticID, published: false, installed: false, weightGB: 1.4});
    await openAI(user);
    await waitFor(() => {
      expect(screen.getByRole('button', {name: 'Download the Socratic model'})).toBeDisabled();
    });
  });

  it('downloads the Socratic model through the model pull and shows it installed', async () => {
    const user = userEvent.setup();
    await openAI(user);
    await user.click(await screen.findByRole('button', {name: 'Download the Socratic model'}));
    expect(mocks.startSocraticModelDownload).toHaveBeenCalledTimes(1);
    expect(await screen.findByRole('progressbar', {name: 'Downloading the Socratic model'})).toBeInTheDocument();

    act(() => {
      emitWailsEvent('model:pull', {model: socraticID, status: 'pulling', completed: 50, total: 100});
    });
    expect(screen.getByRole('progressbar', {name: 'Downloading the Socratic model'})).toHaveAttribute(
      'aria-valuenow',
      '50',
    );

    mocks.socraticModelStatus.mockResolvedValue({id: socraticID, published: true, installed: true, weightGB: 1.4});
    act(() => {
      emitWailsEvent('model:pull', {model: socraticID, status: 'done'});
    });
    expect(await screen.findByText(/Socratic mode in chat uses this model/)).toBeInTheDocument();
    expect(screen.getByRole('button', {name: 'Remove the Socratic model'})).toBeEnabled();
  });

  it('catches a pull that finishes before the download call returns', async () => {
    const user = userEvent.setup();
    mocks.startSocraticModelDownload.mockImplementation(async () => {
      mocks.socraticModelStatus.mockResolvedValue({id: socraticID, published: true, installed: true, weightGB: 1.4});
      emitWailsEvent('model:pull', {model: socraticID, status: 'done'});
      return 'job-socratic';
    });
    await openAI(user);
    await user.click(await screen.findByRole('button', {name: 'Download the Socratic model'}));
    expect(await screen.findByText(/Socratic mode in chat uses this model/)).toBeInTheDocument();
    expect(screen.queryByRole('progressbar', {name: 'Downloading the Socratic model'})).not.toBeInTheDocument();
  });

  it('keeps the Socratic download across sections and can stop it', async () => {
    const user = userEvent.setup();
    await openAI(user);
    await user.click(await screen.findByRole('button', {name: 'Download the Socratic model'}));
    await user.click(screen.getByRole('button', {name: 'Workspace'}));
    act(() => {
      emitWailsEvent('model:pull', {model: socraticID, status: 'pulling', completed: 25, total: 100});
    });
    await user.click(screen.getByRole('button', {name: 'AI and Chat'}));
    expect(await screen.findByRole('progressbar', {name: 'Downloading the Socratic model'})).toHaveAttribute(
      'aria-valuenow',
      '25',
    );

    await user.click(screen.getByRole('button', {name: 'Stop downloading the Socratic model'}));
    expect(mocks.cancelModelPull).toHaveBeenCalledWith(socraticID);
    act(() => {
      emitWailsEvent('model:pull', {model: socraticID, status: 'canceled'});
    });
    expect(await screen.findByRole('button', {name: 'Download the Socratic model'})).toBeEnabled();
  });
});

describe('Settings wireframe', () => {
  it('opens on Personalization with the wireframe section nav', () => {
    render(<Settings ollamaReady />);

    expect(screen.getByRole('heading', {name: 'Settings'})).toBeInTheDocument();
    expect(
      screen.getByText('Preferences, workspace, sync, integrations, AI, and account controls.'),
    ).toBeInTheDocument();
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

  it('offers the note text size under Personalization and reports the choice', async () => {
    const onTextSizeChange = vi.fn();
    const user = userEvent.setup();
    render(<Settings ollamaReady textSize="small" onTextSizeChange={onTextSizeChange} />);

    const sizes = within(screen.getByRole('radiogroup', {name: 'Text size'}));
    expect(sizes.getByRole('radio', {name: 'Small'})).toBeChecked();

    await user.click(sizes.getByRole('radio', {name: 'Large'}));

    expect(onTextSizeChange).toHaveBeenCalledWith('large');
  });

  it('gives every section tab an icon and marks only the open one as current', async () => {
    const user = userEvent.setup();
    render(<Settings ollamaReady />);
    const nav = screen.getByRole('navigation', {name: 'Settings sections'});
    const tabs = within(nav).getAllByRole('button');

    expect(tabs.map((tab) => tab.textContent)).toEqual([
      'Personalization',
      'Workspace',
      'Sync',
      'Integrations',
      'AI and Chat',
      'Account',
    ]);
    for (const tab of tabs) {
      expect(tab.querySelector('svg[aria-hidden="true"]')).not.toBeNull();
    }
    expect(tabs.filter((tab) => tab.getAttribute('aria-current') === 'page')).toEqual([tabs[0]]);

    await user.click(tabs[1]);

    expect(tabs.filter((tab) => tab.getAttribute('aria-current') === 'page')).toEqual([tabs[1]]);
    expect(screen.getByRole('heading', {level: 2, name: 'Workspace'})).toBeInTheDocument();
    expect(screen.queryByRole('heading', {level: 2, name: 'Personalization'})).not.toBeInTheDocument();
  });

  it('shows one section at a time, each with its option cards', async () => {
    const user = userEvent.setup();
    render(<Settings ollamaReady workspaceLabel="My study notes" />);
    const nav = screen.getByRole('navigation', {name: 'Settings sections'});

    await user.click(within(nav).getByRole('button', {name: 'Workspace'}));
    expect(screen.getByText('Current workspace')).toBeInTheDocument();
    expect(screen.getByText('My study notes')).toBeInTheDocument();
    expect(screen.getByText('Logs')).toBeInTheDocument();
    expect(screen.queryByRole('button', {name: 'Toggle theme'})).not.toBeInTheDocument();

    await user.click(within(nav).getByRole('button', {name: 'Sync'}));
    expect(screen.getByText('Device sync is not in this build.')).toBeInTheDocument();

    await user.click(within(nav).getByRole('button', {name: 'Integrations'}));
    expect(screen.getByText(/Import stays in the sidebar/)).toBeInTheDocument();

    await user.click(within(nav).getByRole('button', {name: 'Account'}));
    expect(screen.getByText('Licensing and device activations are not in this build.')).toBeInTheDocument();

    await user.click(within(nav).getByRole('button', {name: 'AI and Chat'}));
    expect(await screen.findByText('Active Model')).toBeInTheDocument();
  });

  it('toggles the theme and names the theme in use', async () => {
    const onToggleTheme = vi.fn();
    const user = userEvent.setup();
    const {rerender} = render(<Settings theme="light" onToggleTheme={onToggleTheme} />);

    expect(screen.getByText(/Now light paper\./)).toBeInTheDocument();
    await user.click(screen.getByRole('button', {name: 'Toggle theme'}));
    expect(onToggleTheme).toHaveBeenCalledTimes(1);

    rerender(<Settings theme="dark" onToggleTheme={onToggleTheme} />);
    expect(screen.getByText(/Now dark desk\./)).toBeInTheDocument();
  });

  it('stores the language preference and leaves the interface in English', async () => {
    const onLanguageChange = vi.fn();
    const user = userEvent.setup();
    render(<Settings language="en" onLanguageChange={onLanguageChange} />);
    const select = screen.getByRole('combobox', {name: 'Language'});

    expect(select).toHaveValue('en');
    expect(
      within(select)
        .getAllByRole('option')
        .map((option) => option.textContent),
    ).toEqual(['English', 'Português (Brasil)']);

    await user.selectOptions(select, 'pt-BR');

    expect(onLanguageChange).toHaveBeenCalledWith('pt-BR');
    expect(screen.getByRole('heading', {name: 'Settings'})).toBeInTheDocument();
    expect(screen.getByText(/Logbook is in English for now/)).toBeInTheDocument();
  });

  it('reports the titlebar chat model instead of a second picker', async () => {
    const user = userEvent.setup();
    await openAI(user);

    expect(await screen.findByText('Active Model')).toBeInTheDocument();
    expect(screen.getByText(/model name at the top right of the window/)).toBeInTheDocument();
    expect(
      await screen.findByText(/Balanced study companion · about 5.2 GB on disk · On this machine/),
    ).toBeInTheDocument();
    expect(screen.queryByRole('button', {name: 'Change'})).not.toBeInTheDocument();
    expect(screen.queryByRole('button', {name: '+ Browse available models'})).not.toBeInTheDocument();
    expect(screen.queryByRole('combobox', {name: /chat model/i})).not.toBeInTheDocument();
  });

  it('warns that installing from the library does not start chat', async () => {
    const user = userEvent.setup();
    mocks.selectedChatModel.mockResolvedValue('qwen3:4b');
    mocks.listDownloadableModels.mockResolvedValue(catalog.map((model) => ({...model, installed: false})));
    await openAI(user);

    expect(await screen.findByText(/They do not start chat/)).toBeInTheDocument();

    // Opening the list carries the warning with it, naming what chat waits on.
    await user.click(screen.getByRole('button', {name: 'More models (3)'}));
    expect(screen.getByText(/Chat still needs qwen3:4b/)).toBeInTheDocument();
  });

  it('says when the selected model is not what this machine would pick', async () => {
    const user = userEvent.setup();
    mocks.selectedChatModel.mockResolvedValue('qwen3:4b');
    await openAI(user);

    expect(await screen.findByText(/Not the best for this machine/)).toBeInTheDocument();
  });

  it('confirms before downloading a chat model that will not fit', async () => {
    const user = userEvent.setup();
    mocks.selectedChatModel.mockResolvedValue('qwen3:30b');
    await openAI(user);

    expect(
      await screen.findByText(/about 19.0 GB on disk · Not on this machine yet, and larger than it fits/),
    ).toBeInTheDocument();

    await user.click(screen.getByRole('button', {name: 'Download qwen3:30b for chat'}));
    expect(mocks.startModelPull).not.toHaveBeenCalled();

    await user.click(screen.getByRole('button', {name: 'Confirm download qwen3:30b'}));
    await waitFor(() => {
      expect(mocks.startModelPull).toHaveBeenCalledWith('qwen3:30b');
    });
  });

  it('cancels the oversized-model confirmation on Escape', async () => {
    const user = userEvent.setup();
    await openAI(user);
    await user.click(await screen.findByRole('button', {name: 'More models (4)'}));
    await user.click(screen.getByRole('button', {name: 'Install qwen3:30b (may not fit this machine)'}));
    expect(screen.getByRole('button', {name: 'Confirm install qwen3:30b'})).toBeInTheDocument();

    await user.keyboard('{Escape}');
    expect(screen.queryByRole('button', {name: 'Confirm install qwen3:30b'})).not.toBeInTheDocument();
    expect(mocks.startModelPull).not.toHaveBeenCalled();
  });

  it('keeps every AI card at the same width with extra models in a scroll box', async () => {
    const user = userEvent.setup();
    await openAI(user);

    expect(await screen.findByText('Models')).toBeInTheDocument();
    for (const header of ['Active Model', 'Models', 'Chat Pre-Prompt']) {
      const card = screen.getByText(header).parentElement;
      expect(card?.className).not.toMatch(/max-w-/);
      expect(card?.className).toMatch(/rounded-\[8px\]/);
    }
    expect(within(screen.getByRole('list', {name: 'Installed models'})).getByText('qwen3:8b')).toBeInTheDocument();
    expect(screen.queryByRole('button', {name: 'Install qwen3:4b'})).not.toBeInTheDocument();

    await user.click(screen.getByRole('button', {name: 'More models (4)'}));
    const list = screen.getByRole('region', {name: 'More models'});
    expect(list.className).toMatch(/\bh-\d+\b/);
    expect(list.className).toMatch(/overflow-y-scroll/);
    expect(within(list).getByText('qwen3:4b')).toBeInTheDocument();
    expect(within(list).getByText('qwen3:30b')).toBeInTheDocument();
    expect(within(list).getByText('llama3.1:8b')).toBeInTheDocument();
    expect(within(list).getByLabelText('qwen3:4b occupies about 2.5 GB on disk')).toBeInTheDocument();
    expect(screen.getByRole('button', {name: 'Install qwen3:4b'})).toBeEnabled();
  });

  it('downloads a model and shows progress on its own row', async () => {
    const user = userEvent.setup();
    await openAI(user);

    await user.click(await screen.findByRole('button', {name: 'More models (4)'}));
    await user.click(screen.getByRole('button', {name: 'Install qwen3:4b'}));
    await waitFor(() => {
      expect(mocks.startModelPull).toHaveBeenCalledWith('qwen3:4b');
    });

    emitWailsEvent('model:pull', {model: 'qwen3:4b', status: 'pulling', completed: 50, total: 100});
    expect(await screen.findByText('50%')).toBeInTheDocument();
    expect(screen.getByRole('progressbar', {name: 'Downloading qwen3:4b'})).toHaveAttribute('aria-valuenow', '50');

    mocks.listDownloadableModels.mockResolvedValue(
      catalog.map((model) => (model.id === 'qwen3:4b' ? {...model, installed: true} : model)),
    );
    emitWailsEvent('model:pull', {model: 'qwen3:4b', status: 'done'});

    await waitFor(() => {
      expect(screen.queryByRole('button', {name: 'Install qwen3:4b'})).not.toBeInTheDocument();
      expect(within(screen.getByRole('list', {name: 'Installed models'})).getByText('qwen3:4b')).toBeInTheDocument();
    });
  });

  it('follows a chat model download with the embedding model in the same job', async () => {
    const user = userEvent.setup();
    await openAI(user);

    await user.click(await screen.findByRole('button', {name: 'More models (4)'}));
    await user.click(screen.getByRole('button', {name: 'Install qwen3:4b'}));
    await waitFor(() => {
      expect(mocks.startModelPull).toHaveBeenCalledWith('qwen3:4b');
    });

    mocks.listDownloadableModels.mockResolvedValue(
      catalog.map((model) => (model.id === 'qwen3:4b' ? {...model, installed: true} : model)),
    );
    emitWailsEvent('model:pull', {model: 'qwen3:4b', status: 'done', next: 'nomic-embed-text'});
    await waitFor(() => {
      expect(within(screen.getByRole('list', {name: 'Installed models'})).getByText('qwen3:4b')).toBeInTheDocument();
    });

    emitWailsEvent('model:pull', {model: 'nomic-embed-text', status: 'pulling', completed: 30, total: 100});
    expect(await screen.findByRole('progressbar', {name: 'Downloading nomic-embed-text'})).toHaveAttribute(
      'aria-valuenow',
      '30',
    );
    await user.click(screen.getByRole('button', {name: 'Stop downloading nomic-embed-text'}));
    await waitFor(() => {
      expect(mocks.cancelModelPull).toHaveBeenCalledWith('job-pull');
    });

    mocks.listDownloadableModels.mockResolvedValue(
      catalog.map((model) => (model.id === 'qwen3:4b' || model.embed ? {...model, installed: true} : model)),
    );
    emitWailsEvent('model:pull', {model: 'nomic-embed-text', status: 'done'});
    await waitFor(() => {
      expect(
        within(screen.getByRole('list', {name: 'Installed models'})).getByText('nomic-embed-text'),
      ).toBeInTheDocument();
    });
  });

  it('shows the embedding download after the active chat model even with More models closed', async () => {
    const user = userEvent.setup();
    mocks.selectedChatModel.mockResolvedValue('qwen3:4b');
    await openAI(user);

    await user.click(await screen.findByRole('button', {name: 'Download qwen3:4b for chat'}));
    expect(screen.getByRole('button', {name: /More models/})).toHaveAttribute('aria-expanded', 'false');

    mocks.listDownloadableModels.mockResolvedValue(
      catalog.map((model) => (model.id === 'qwen3:4b' ? {...model, installed: true} : model)),
    );
    emitWailsEvent('model:pull', {model: 'qwen3:4b', status: 'done', next: 'nomic-embed-text'});
    emitWailsEvent('model:pull', {model: 'nomic-embed-text', status: 'pulling', completed: 30, total: 100});

    const progress = await screen.findByRole('progressbar', {name: 'Downloading nomic-embed-text'});
    expect(progress).toBeVisible();
    expect(progress).toHaveAttribute('aria-valuenow', '30');
    const stop = screen.getByRole('button', {name: 'Stop downloading nomic-embed-text'});
    expect(stop).toBeVisible();
    await user.click(stop);
    await waitFor(() => {
      expect(mocks.cancelModelPull).toHaveBeenCalledWith('job-pull');
    });
  });

  it('keeps the chat model installed when the embedding model download fails', async () => {
    const user = userEvent.setup();
    await openAI(user);

    await user.click(await screen.findByRole('button', {name: 'More models (4)'}));
    await user.click(screen.getByRole('button', {name: 'Install qwen3:4b'}));
    mocks.listDownloadableModels.mockResolvedValue(
      catalog.map((model) => (model.id === 'qwen3:4b' ? {...model, installed: true} : model)),
    );
    emitWailsEvent('model:pull', {model: 'qwen3:4b', status: 'done', next: 'nomic-embed-text'});
    emitWailsEvent('model:pull', {
      model: 'nomic-embed-text',
      status: 'error',
      message: 'qwen3:4b is installed, but the note indexing model nomic-embed-text could not be downloaded.',
    });

    expect(await screen.findByRole('alert')).toHaveTextContent('qwen3:4b is installed, but the note indexing model');
    expect(within(screen.getByRole('list', {name: 'Installed models'})).getByText('qwen3:4b')).toBeInTheDocument();
  });

  it('offers a filter only once the extra catalog gets long', async () => {
    const user = userEvent.setup();
    await openAI(user);
    await user.click(await screen.findByRole('button', {name: 'More models (4)'}));
    expect(screen.queryByRole('searchbox', {name: 'Filter other models'})).not.toBeInTheDocument();

    cleanup();
    mocks.listDownloadableModels.mockResolvedValue([
      ...catalog,
      {
        id: 'llama3.2:3b',
        installed: false,
        compatible: true,
        recommended: false,
        embed: false,
        weightGB: 2,
        summary: 'Small Llama',
      },
      {
        id: 'gemma3:4b',
        installed: false,
        compatible: true,
        recommended: false,
        embed: false,
        weightGB: 3.3,
        summary: 'Gemma alternative',
      },
      {
        id: 'mistral:7b',
        installed: false,
        compatible: true,
        recommended: false,
        embed: false,
        weightGB: 4.4,
        summary: 'Mistral alternative',
      },
      {
        id: 'qwen3:14b',
        installed: false,
        compatible: false,
        recommended: false,
        embed: false,
        weightGB: 9.3,
        summary: 'Strong reasoning',
      },
    ]);
    await openAI(user);
    await user.click(await screen.findByRole('button', {name: 'More models (8)'}));

    await user.type(screen.getByRole('searchbox', {name: 'Filter other models'}), 'llama');
    const list = screen.getByRole('region', {name: 'More models'});
    expect(within(list).getByText('llama3.1:8b')).toBeInTheDocument();
    expect(within(list).queryByText('qwen3:4b')).not.toBeInTheDocument();

    await user.clear(screen.getByRole('searchbox', {name: 'Filter other models'}));
    await user.type(screen.getByRole('searchbox', {name: 'Filter other models'}), 'nothing here');
    expect(
      within(screen.getByRole('region', {name: 'More models'})).getByText('No models match that filter.'),
    ).toBeInTheDocument();
  });

  it('keeps the pre-prompt editor folded away until it is wanted', async () => {
    const user = userEvent.setup();
    mocks.getChatPreprompt.mockResolvedValue('');
    await openAI(user);

    expect(await screen.findByText('Chat answers in its own voice until you set one.')).toBeInTheDocument();
    expect(screen.queryByRole('textbox', {name: 'Chat pre-prompt'})).not.toBeInTheDocument();

    await user.click(screen.getByRole('button', {name: 'Add a pre-prompt'}));
    expect(screen.getByRole('textbox', {name: 'Chat pre-prompt'})).toBeInTheDocument();

    await user.click(screen.getByRole('button', {name: 'Not now'}));
    expect(screen.queryByRole('textbox', {name: 'Chat pre-prompt'})).not.toBeInTheDocument();
  });

  it('keeps an unsaved pre-prompt instead of offering to throw it away', async () => {
    const user = userEvent.setup();
    mocks.getChatPreprompt.mockResolvedValue('');
    await openAI(user);

    await user.click(await screen.findByRole('button', {name: 'Add a pre-prompt'}));
    await user.type(screen.getByRole('textbox', {name: 'Chat pre-prompt'}), 'Quiz me first.');

    expect(screen.queryByRole('button', {name: 'Not now'})).not.toBeInTheDocument();
    expect(screen.getByRole('button', {name: 'Revert'})).toBeInTheDocument();
  });

  it('warns when a pre-prompt is long enough to crowd a small model', async () => {
    const user = userEvent.setup();
    mocks.getChatPreprompt.mockResolvedValue(`${'word '.repeat(301)}`);
    await openAI(user);

    expect(await screen.findByText(/Long pre-prompts crowd out the note on small models/)).toBeInTheDocument();
  });

  it('saves the chat pre-prompt with the save shortcut', async () => {
    const user = userEvent.setup();
    await openAI(user);

    const editor = await screen.findByRole('textbox', {name: 'Chat pre-prompt'});
    await user.clear(editor);
    await user.type(editor, 'Be concise.');
    await user.keyboard('{Control>}s{/Control}');

    await waitFor(() => {
      expect(mocks.setChatPreprompt).toHaveBeenCalledWith('Be concise.');
    });
  });

  it('follows the titlebar when the chat model changes while settings are open', async () => {
    const user = userEvent.setup();
    await openAI(user);
    expect(
      await screen.findByText(/Balanced study companion · about 5.2 GB on disk · On this machine/),
    ).toBeInTheDocument();

    act(() => {
      emitChatModelChange('qwen3:4b');
    });

    expect(
      await screen.findByText(/Quick answers · about 2.5 GB on disk · Not on this machine yet/),
    ).toBeInTheDocument();
  });

  it('shows progress and a stop on the chat model download', async () => {
    const user = userEvent.setup();
    mocks.selectedChatModel.mockResolvedValue('qwen3:4b');
    await openAI(user);

    await user.click(await screen.findByRole('button', {name: 'Download qwen3:4b for chat'}));
    await waitFor(() => {
      expect(mocks.startModelPull).toHaveBeenCalledWith('qwen3:4b');
    });

    emitWailsEvent('model:pull', {model: 'qwen3:4b', status: 'pulling', completed: 40, total: 100});
    expect(await screen.findByText('40%')).toBeInTheDocument();
    expect(screen.getByRole('progressbar', {name: 'Downloading qwen3:4b'})).toHaveAttribute('aria-valuenow', '40');

    await user.click(screen.getByRole('button', {name: 'Stop downloading qwen3:4b'}));
    await waitFor(() => {
      expect(mocks.cancelModelPull).toHaveBeenCalledWith('job-pull');
    });
  });

  it('remembers a stop asked for before the download job exists', async () => {
    const user = userEvent.setup();
    let releaseStart: (jobID: string) => void = () => {};
    mocks.startModelPull.mockReturnValue(
      new Promise<string>((resolve) => {
        releaseStart = resolve;
      }),
    );
    mocks.selectedChatModel.mockResolvedValue('qwen3:4b');
    await openAI(user);

    await user.click(await screen.findByRole('button', {name: 'Download qwen3:4b for chat'}));
    // The job id only arrives once StartModelPull resolves, which is the window
    // that boots the runtime. Stop must not be a dead control there.
    await user.click(await screen.findByRole('button', {name: 'Stop downloading qwen3:4b'}));
    expect(screen.getByText('Stopping…')).toBeInTheDocument();
    expect(mocks.cancelModelPull).not.toHaveBeenCalled();

    releaseStart('job-late');
    await waitFor(() => {
      expect(mocks.cancelModelPull).toHaveBeenCalledWith('job-late');
    });
  });

  it('keeps saying it is stopping until the pull actually ends', async () => {
    const user = userEvent.setup();
    mocks.selectedChatModel.mockResolvedValue('qwen3:4b');
    await openAI(user);

    await user.click(await screen.findByRole('button', {name: 'Download qwen3:4b for chat'}));
    await waitFor(() => {
      expect(mocks.startModelPull).toHaveBeenCalledWith('qwen3:4b');
    });

    emitWailsEvent('model:pull', {model: 'qwen3:4b', status: 'pulling', completed: 10, total: 100});
    await user.click(await screen.findByRole('button', {name: 'Stop downloading qwen3:4b'}));
    // The cancel is in flight, so the control must not offer to stop again.
    expect(await screen.findByText('Stopping…')).toBeInTheDocument();

    emitWailsEvent('model:pull', {model: 'qwen3:4b', status: 'canceled'});
    await waitFor(() => {
      expect(screen.queryByText('Stopping…')).not.toBeInTheDocument();
    });
  });

  it('moves focus into the catalog when it is disclosed', async () => {
    const user = userEvent.setup();
    await openAI(user);

    await user.click(await screen.findByRole('button', {name: 'More models (4)'}));
    await waitFor(() => {
      expect(screen.getByRole('region', {name: 'More models'})).toHaveFocus();
    });
  });

  it('stops an in-flight download from the row that started it', async () => {
    const user = userEvent.setup();
    await openAI(user);
    await user.click(await screen.findByRole('button', {name: 'More models (4)'}));
    await user.click(screen.getByRole('button', {name: 'Install qwen3:4b'}));
    await waitFor(() => {
      expect(mocks.startModelPull).toHaveBeenCalledWith('qwen3:4b');
    });

    emitWailsEvent('model:pull', {model: 'qwen3:4b', status: 'pulling', completed: 10, total: 100});
    await user.click(await screen.findByRole('button', {name: 'Stop downloading qwen3:4b'}));
    await waitFor(() => {
      expect(mocks.cancelModelPull).toHaveBeenCalledWith('job-pull');
    });

    emitWailsEvent('model:pull', {model: 'qwen3:4b', status: 'canceled'});
    expect(await screen.findByRole('button', {name: 'Install qwen3:4b'})).toBeEnabled();
    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
  });

  it('confirms before removing a downloaded model', async () => {
    const user = userEvent.setup();
    await openAI(user);

    await user.click(await screen.findByRole('button', {name: 'Remove qwen3:8b'}));
    expect(screen.getByText(/free about 5.2 GB on this machine/)).toBeInTheDocument();
    expect(mocks.removeModel).not.toHaveBeenCalled();

    await user.click(screen.getByRole('button', {name: 'Keep qwen3:8b'}));
    expect(screen.queryByRole('button', {name: 'Confirm removing qwen3:8b'})).not.toBeInTheDocument();

    await user.click(screen.getByRole('button', {name: 'Remove qwen3:8b'}));
    mocks.listDownloadableModels.mockResolvedValue(
      catalog.map((model) => (model.id === 'qwen3:8b' ? {...model, installed: false} : model)),
    );
    await user.click(screen.getByRole('button', {name: 'Confirm removing qwen3:8b'}));

    await waitFor(() => {
      expect(mocks.removeModel).toHaveBeenCalledWith('qwen3:8b');
      expect(screen.queryByRole('list', {name: 'Installed models'})).not.toBeInTheDocument();
    });
  });

  it('still lets the user click download when Ollama is not ready so the error can surface', async () => {
    const user = userEvent.setup();
    mocks.startModelPull.mockRejectedValue(new Error('local AI is not ready'));
    render(<Settings ollamaReady={false} />);
    await user.click(screen.getByRole('button', {name: 'AI and Chat'}));
    await user.click(await screen.findByRole('button', {name: 'More models (4)'}));
    await user.click(screen.getByRole('button', {name: 'Install qwen3:4b'}));
    await waitFor(() => {
      expect(mocks.startModelPull).toHaveBeenCalledWith('qwen3:4b');
    });
    expect(await screen.findByRole('alert')).toHaveTextContent('local AI is not ready');
  });

  it('confirms in place before pulling a model that may not fit', async () => {
    const user = userEvent.setup();
    await openAI(user);
    await user.click(await screen.findByRole('button', {name: 'More models (4)'}));
    await user.click(screen.getByRole('button', {name: 'Install qwen3:30b (may not fit this machine)'}));
    expect(mocks.startModelPull).not.toHaveBeenCalled();
    // The library confirm must not borrow the chat-speed warning: installing
    // here never changes what chat uses.
    expect(screen.getByText(/does not change what chat uses/)).toBeInTheDocument();

    await user.click(screen.getByRole('button', {name: 'Cancel install qwen3:30b'}));
    expect(screen.queryByRole('button', {name: 'Confirm install qwen3:30b'})).not.toBeInTheDocument();

    await user.click(screen.getByRole('button', {name: 'Install qwen3:30b (may not fit this machine)'}));
    await user.click(screen.getByRole('button', {name: 'Confirm install qwen3:30b'}));
    await waitFor(() => {
      expect(mocks.startModelPull).toHaveBeenCalledWith('qwen3:30b');
    });
  });

  it('reports a failed engine install with the backend message', async () => {
    const user = userEvent.setup();
    mocks.selectedChatModel.mockResolvedValue('qwen3:4b');
    await openAI(user);

    await user.click(await screen.findByRole('button', {name: 'Download qwen3:4b for chat'}));
    emitWailsEvent('model:pull', {
      model: 'qwen3:4b',
      status: 'error',
      message: 'Could not install the local AI engine. Check the network and try again.',
    });

    expect(await screen.findByRole('alert')).toHaveTextContent('Could not install the local AI engine');
  });

  it('reports a failed chat model download in the card that started it', async () => {
    const user = userEvent.setup();
    mocks.selectedChatModel.mockResolvedValue('qwen3:4b');
    await openAI(user);

    await user.click(await screen.findByRole('button', {name: 'Download qwen3:4b for chat'}));
    emitWailsEvent('model:pull', {model: 'qwen3:4b', status: 'error'});

    const alert = await screen.findByRole('alert');
    expect(alert).toHaveTextContent('Could not finish downloading qwen3:4b.');
    // The alert belongs to Active Model, not to the Models card below it.
    expect(screen.getByText('Active Model').parentElement).toContainElement(alert);
  });

  it('offers a retry when the model catalog cannot be read', async () => {
    const user = userEvent.setup();
    mocks.listDownloadableModels.mockRejectedValueOnce(new Error('backend down'));
    await openAI(user);

    expect(await screen.findByText('Could not load the model catalog.')).toBeInTheDocument();
    mocks.listDownloadableModels.mockResolvedValue(catalog);
    await user.click(screen.getByRole('button', {name: 'Try again'}));

    await waitFor(() => {
      expect(screen.queryByText('Could not load the model catalog.')).not.toBeInTheDocument();
    });
    expect(within(screen.getByRole('list', {name: 'Installed models'})).getByText('qwen3:8b')).toBeInTheDocument();
  });
});
