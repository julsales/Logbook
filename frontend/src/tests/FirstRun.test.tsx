import '@testing-library/jest-dom/vitest';
import {cleanup, render, screen, waitFor, within} from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import {afterEach, beforeEach, describe, expect, it, vi} from 'vitest';
import {FirstRun} from '../components/firstrun/FirstRun';

const mocks = vi.hoisted(() => ({
  completeFirstRunSetup: vi.fn(),
  createDefaultWorkspace: vi.fn(),
  createDefaultWorkspaceWithFilesDir: vi.fn(),
  importFile: vi.fn(),
  importPDFFile: vi.fn(),
  listDownloadableModels: vi.fn(),
  logFilePath: vi.fn(),
  machineSummary: vi.fn(),
  openDefaultWorkspace: vi.fn(),
  pickObsidianImportFolder: vi.fn(),
  pickPDFImportFile: vi.fn(),
  pickTXTImportFile: vi.fn(),
  pickWorkspaceFilesFolder: vi.fn(),
  startModelPull: vi.fn(),
  startObsidianImport: vi.fn(),
}));

vi.mock('../../wailsjs/go/main/App', () => ({
  CompleteFirstRunSetup: mocks.completeFirstRunSetup,
  CreateDefaultWorkspace: mocks.createDefaultWorkspace,
  CreateDefaultWorkspaceWithFilesDir: mocks.createDefaultWorkspaceWithFilesDir,
  ImportFile: mocks.importFile,
  ImportPDFFile: mocks.importPDFFile,
  ListDownloadableModels: mocks.listDownloadableModels,
  LogFilePath: mocks.logFilePath,
  MachineSummary: mocks.machineSummary,
  OpenDefaultWorkspace: mocks.openDefaultWorkspace,
  PickObsidianImportFolder: mocks.pickObsidianImportFolder,
  PickPDFImportFile: mocks.pickPDFImportFile,
  PickTXTImportFile: mocks.pickTXTImportFile,
  PickWorkspaceFilesFolder: mocks.pickWorkspaceFilesFolder,
  StartModelPull: mocks.startModelPull,
  StartObsidianImport: mocks.startObsidianImport,
}));

const handlers = {
  onComplete: vi.fn(),
  onLanguageChange: vi.fn(),
  onThemeChange: vi.fn(),
  onTextSizeChange: vi.fn(),
};

beforeEach(() => {
  vi.clearAllMocks();
  mocks.completeFirstRunSetup.mockResolvedValue(undefined);
  mocks.createDefaultWorkspace.mockResolvedValue({Name: 'My study notes'});
  mocks.createDefaultWorkspaceWithFilesDir.mockResolvedValue({Name: 'My study notes'});
  mocks.importFile.mockResolvedValue({});
  mocks.importPDFFile.mockResolvedValue({});
  mocks.listDownloadableModels.mockResolvedValue([
    {id: 'nomic-embed-text', installed: false, compatible: true, recommended: true, embed: true, weightGB: 0.3},
    {id: 'qwen3:4b', installed: false, compatible: true, recommended: false, embed: false, weightGB: 2.5},
    {id: 'gemma3:4b', installed: false, compatible: true, recommended: true, embed: false, weightGB: 3.3},
  ]);
  mocks.logFilePath.mockResolvedValue('/logs/logbook.jsonl');
  mocks.machineSummary.mockResolvedValue({ramGB: 15.6, vramGB: 0});
  mocks.openDefaultWorkspace.mockResolvedValue({Name: 'Old notes'});
  mocks.startModelPull.mockResolvedValue('job-1');
  mocks.startObsidianImport.mockResolvedValue(undefined);
});

afterEach(cleanup);

function renderFirstRun(theme: 'light' | 'dark' = 'light') {
  return render(<FirstRun theme={theme} language="en" {...handlers} />);
}

/** Renders the first run and leaves the welcome intro. */
async function openSetup(user: ReturnType<typeof userEvent.setup>) {
  renderFirstRun();
  await user.click(screen.getByRole('button', {name: 'Next'}));
}

async function reachAI(user: ReturnType<typeof userEvent.setup>) {
  await openSetup(user);
  await user.click(screen.getByRole('button', {name: 'Create new workspace'}));
  await user.click(screen.getByRole('button', {name: 'Continue'}));
  await user.click(screen.getByRole('button', {name: 'Continue'}));
  await screen.findByRole('heading', {name: 'Set up local AI'});
}

function currentStep() {
  const steps = within(screen.getByRole('navigation', {name: 'Setup steps'})).getAllByRole('listitem');
  return steps.find((step) => step.querySelector('[aria-current="step"]'))?.textContent ?? '';
}

describe('welcome intro', () => {
  it('opens with the welcome title and one round Next button, focused for the keyboard', () => {
    renderFirstRun();

    expect(screen.getByRole('heading', {level: 1, name: 'Welcome to Logbook'})).toBeInTheDocument();
    const next = screen.getByRole('button', {name: 'Next'});
    expect(next).toHaveFocus();
    expect(screen.getAllByRole('button')).toHaveLength(1);
    expect(screen.queryByRole('navigation', {name: 'Setup steps'})).not.toBeInTheDocument();
  });

  it('leads into the setup start with the three actions and the four steps ahead', async () => {
    const user = userEvent.setup();
    await openSetup(user);

    const steps = within(screen.getByRole('navigation', {name: 'Setup steps'})).getAllByRole('listitem');
    expect(steps.map((step) => step.querySelector('b')?.textContent)).toEqual([
      'Workspace',
      'Notes',
      'Local AI',
      'Appearance',
    ]);
    expect(currentStep()).toBe('');
    expect(screen.getByRole('heading', {name: 'Welcome to Logbook'})).toHaveFocus();
    expect(screen.getByRole('button', {name: 'Create new workspace'})).toBeInTheDocument();
    expect(screen.getByRole('button', {name: 'Open existing workspace'})).toBeInTheDocument();
    expect(screen.getByRole('button', {name: 'Import notes'})).toBeInTheDocument();
  });
});

describe('setup start', () => {
  it('stores the language choice without translating the interface', async () => {
    const user = userEvent.setup();
    await openSetup(user);

    await user.selectOptions(screen.getByRole('combobox', {name: 'Language'}), 'pt-BR');

    expect(handlers.onLanguageChange).toHaveBeenCalledWith('pt-BR');
    expect(screen.getByRole('button', {name: 'Create new workspace'})).toBeInTheDocument();
  });

  it('opens the existing workspace and ends the first run', async () => {
    const user = userEvent.setup();
    await openSetup(user);

    await user.click(screen.getByRole('button', {name: 'Open existing workspace'}));

    await waitFor(() => expect(handlers.onComplete).toHaveBeenCalledTimes(1));
    expect(mocks.openDefaultWorkspace).toHaveBeenCalledTimes(1);
    expect(mocks.completeFirstRunSetup).toHaveBeenCalledTimes(1);
    expect(mocks.createDefaultWorkspace).not.toHaveBeenCalled();
  });

  it('stays in the setup with the error and the log path when no workspace can be opened', async () => {
    mocks.openDefaultWorkspace.mockRejectedValue('workspace is not configured');
    const user = userEvent.setup();
    await openSetup(user);

    await user.click(screen.getByRole('button', {name: 'Open existing workspace'}));

    const alert = await screen.findByRole('alert');
    expect(alert).toHaveTextContent('workspace is not configured');
    expect(alert).toHaveTextContent('/logs/logbook.jsonl');
    expect(handlers.onComplete).not.toHaveBeenCalled();
    expect(mocks.completeFirstRunSetup).not.toHaveBeenCalled();
  });
});

describe('step 1, workspace', () => {
  it('asks for the name and goes back to the start', async () => {
    const user = userEvent.setup();
    await openSetup(user);
    await user.click(screen.getByRole('button', {name: 'Create new workspace'}));

    expect(screen.getByText('Step 1 of 4')).toBeInTheDocument();
    expect(currentStep()).toContain('Workspace');
    expect(screen.getByLabelText('Workspace name')).toHaveAttribute('placeholder', 'My study notes');
    expect(screen.getByText('Logbook stores the workspace in app data automatically.')).toBeInTheDocument();

    await user.click(screen.getByRole('button', {name: 'Back'}));
    expect(screen.getByRole('button', {name: 'Import notes'})).toBeInTheDocument();
  });

  it('does not create anything until the setup ends', async () => {
    const user = userEvent.setup();
    await openSetup(user);
    await user.click(screen.getByRole('button', {name: 'Create new workspace'}));
    await user.type(screen.getByLabelText('Workspace name'), 'Chemistry{Enter}');

    expect(screen.getByRole('heading', {name: 'Bring your notes'})).toBeInTheDocument();
    expect(mocks.createDefaultWorkspace).not.toHaveBeenCalled();
  });
});

describe('step 2, notes', () => {
  async function openNotes(user: ReturnType<typeof userEvent.setup>) {
    await openSetup(user);
    await user.click(screen.getByRole('button', {name: 'Create new workspace'}));
    await user.click(screen.getByRole('button', {name: 'Continue'}));
  }

  it('starts empty by default and lets Continue through', async () => {
    const user = userEvent.setup();
    await openNotes(user);

    expect(screen.getByText('Step 2 of 4')).toBeInTheDocument();
    expect(screen.getByRole('radio', {name: /Start empty/})).toBeChecked();
    expect(screen.getByRole('button', {name: 'Continue'})).toBeEnabled();
    expect(screen.queryByRole('button', {name: /^Choose/})).not.toBeInTheDocument();
  });

  it('holds Continue until the marked source has a file', async () => {
    mocks.pickPDFImportFile.mockResolvedValueOnce('').mockResolvedValueOnce('/home/a/Cell biology.pdf');
    const user = userEvent.setup();
    await openNotes(user);

    await user.click(screen.getByRole('radio', {name: /^PDF/}));
    expect(screen.getByText('No PDF selected.')).toBeInTheDocument();
    expect(screen.getByRole('button', {name: 'Continue'})).toBeDisabled();

    // Closing the native picker without a file changes nothing.
    await user.click(screen.getByRole('button', {name: 'Choose PDF'}));
    expect(screen.getByRole('button', {name: 'Continue'})).toBeDisabled();

    await user.click(screen.getByRole('button', {name: 'Choose PDF'}));
    expect(await screen.findByRole('heading', {name: 'Import PDF'})).toBeInTheDocument();
    expect(screen.getByText('Cell biology.pdf')).toBeInTheDocument();
    expect(mocks.importPDFFile).not.toHaveBeenCalled();
  });

  it('creates the workspace, then imports the PDF once, when the confirmation continues', async () => {
    mocks.pickPDFImportFile.mockResolvedValue('/home/a/Cell biology.pdf');
    const user = userEvent.setup();
    await openNotes(user);
    await user.click(screen.getByRole('radio', {name: /^PDF/}));
    await user.click(screen.getByRole('button', {name: 'Choose PDF'}));
    await user.click(await screen.findByRole('button', {name: 'Continue'}));

    await screen.findByRole('heading', {name: 'Set up local AI'});
    expect(mocks.createDefaultWorkspace).toHaveBeenCalledWith('My study notes');
    expect(mocks.importPDFFile).toHaveBeenCalledWith('/home/a/Cell biology.pdf');
    expect(mocks.createDefaultWorkspace.mock.invocationCallOrder[0]).toBeLessThan(
      mocks.importPDFFile.mock.invocationCallOrder[0],
    );

    // Going back and forward again does not import the same file twice.
    await user.click(screen.getByRole('button', {name: 'Back'}));
    await user.click(screen.getByRole('button', {name: 'Continue'}));
    await user.click(await screen.findByRole('button', {name: 'Continue'}));
    await screen.findByRole('heading', {name: 'Set up local AI'});
    expect(mocks.importPDFFile).toHaveBeenCalledTimes(1);
    expect(mocks.createDefaultWorkspace).toHaveBeenCalledTimes(1);
  });

  it('keeps the confirmation open with the error when the import fails', async () => {
    mocks.pickTXTImportFile.mockResolvedValue('/home/a/list.md');
    mocks.importFile.mockRejectedValue(new Error('unsupported import type'));
    const user = userEvent.setup();
    await openNotes(user);
    await user.click(screen.getByRole('radio', {name: /TXT or Markdown/}));
    await user.click(screen.getByRole('button', {name: 'Choose file'}));
    await user.click(await screen.findByRole('button', {name: 'Continue'}));

    expect(await screen.findByRole('alert')).toHaveTextContent('unsupported import type');
    expect(screen.getByRole('heading', {name: 'Import file'})).toBeInTheDocument();
  });

  it('offers only sources, and Start empty instead, when the setup began with Import notes', async () => {
    const user = userEvent.setup();
    await openSetup(user);
    await user.click(screen.getByRole('button', {name: 'Import notes'}));

    expect(screen.getByRole('heading', {name: 'Import your notes'})).toBeInTheDocument();
    expect(screen.queryByRole('radio', {name: /Start empty/})).not.toBeInTheDocument();
    expect(screen.getByRole('radio', {name: /Obsidian vault or folder/})).toBeChecked();
    expect(screen.getByRole('button', {name: 'Continue'})).toBeDisabled();

    await user.click(screen.getByRole('button', {name: 'Start empty instead'}));
    expect(await screen.findByRole('heading', {name: 'Set up local AI'})).toBeInTheDocument();
    expect(mocks.startObsidianImport).not.toHaveBeenCalled();
  });
});

describe('step 3, local AI', () => {
  it('shows this computer and the recommended chat model', async () => {
    const user = userEvent.setup();
    await reachAI(user);

    expect(screen.getByText('Step 3 of 4')).toBeInTheDocument();
    expect(await screen.findByRole('row', {name: 'Memory 16 GB'})).toBeInTheDocument();
    expect(screen.getByRole('row', {name: 'Graphics No dedicated graphics memory detected'})).toBeInTheDocument();
    expect(await screen.findByText('gemma3:4b')).toBeInTheDocument();
    expect(screen.getByText(/3\.3 GB download/)).toBeInTheDocument();
    expect(mocks.startModelPull).not.toHaveBeenCalled();
  });

  it('starts the download only when asked and moves on while it runs', async () => {
    const user = userEvent.setup();
    await reachAI(user);

    await user.click(await screen.findByRole('button', {name: 'Download and continue'}));

    expect(mocks.startModelPull).toHaveBeenCalledWith('gemma3:4b');
    expect(await screen.findByRole('heading', {name: 'Choose how it looks'})).toBeInTheDocument();
  });

  it('skips without downloading', async () => {
    const user = userEvent.setup();
    await reachAI(user);

    await user.click(await screen.findByRole('button', {name: 'Skip for now'}));

    expect(mocks.startModelPull).not.toHaveBeenCalled();
    expect(screen.getByRole('heading', {name: 'Choose how it looks'})).toBeInTheDocument();
  });

  it('stays on the step with the reason when the download cannot start', async () => {
    mocks.startModelPull.mockRejectedValue(new Error('local AI runtime did not start'));
    const user = userEvent.setup();
    await reachAI(user);

    await user.click(await screen.findByRole('button', {name: 'Download and continue'}));

    expect(await screen.findByRole('alert')).toHaveTextContent('local AI runtime did not start');
    expect(screen.getByRole('heading', {name: 'Set up local AI'})).toBeInTheDocument();
  });

  it('still lets the setup continue when no model can be recommended', async () => {
    mocks.listDownloadableModels.mockRejectedValue(new Error('offline'));
    mocks.machineSummary.mockRejectedValue(new Error('probe failed'));
    const user = userEvent.setup();
    await reachAI(user);

    expect(await screen.findByText(/could not pick a model right now/)).toBeInTheDocument();
    expect(screen.getByRole('row', {name: 'Memory Not detected'})).toBeInTheDocument();
    expect(screen.queryByRole('button', {name: 'Download and continue'})).not.toBeInTheDocument();
    await user.click(screen.getByRole('button', {name: 'Skip for now'}));
    expect(screen.getByRole('heading', {name: 'Choose how it looks'})).toBeInTheDocument();
  });

  it('offers Continue instead of a download when the model is already installed', async () => {
    mocks.listDownloadableModels.mockResolvedValue([
      {id: 'gemma3:4b', installed: true, compatible: true, recommended: true, embed: false, weightGB: 3.3},
    ]);
    const user = userEvent.setup();
    await reachAI(user);

    expect(await screen.findByText('Already installed on this computer.')).toBeInTheDocument();
    expect(screen.queryByRole('button', {name: 'Download and continue'})).not.toBeInTheDocument();
    expect(screen.getByRole('button', {name: 'Continue'})).toBeInTheDocument();
  });
});

describe('step 4, appearance, and the summary', () => {
  async function reachAppearance(user: ReturnType<typeof userEvent.setup>) {
    await reachAI(user);
    await user.click(await screen.findByRole('button', {name: 'Download and continue'}));
    await screen.findByRole('heading', {name: 'Choose how it looks'});
  }

  it('offers the two themes and applies the choice at once', async () => {
    const user = userEvent.setup();
    await reachAppearance(user);

    expect(screen.getByText('Step 4 of 4')).toBeInTheDocument();
    expect(screen.getByRole('radio', {name: 'Light paper'})).toBeChecked();
    await user.click(screen.getByRole('radio', {name: 'Dark desk'}));

    expect(handlers.onThemeChange).toHaveBeenCalledWith('dark');
  });

  it('shows sample note text in the preview, not placeholder bars', async () => {
    const user = userEvent.setup();
    await reachAppearance(user);

    const preview = screen.getByTestId('text-size-preview');
    expect(within(preview).getByText('Cell respiration')).toBeInTheDocument();
    expect(within(preview).getByText('Cells turn glucose into ATP in three stages.')).toBeInTheDocument();
    expect(within(preview).getByText('Glycolysis happens in the cytoplasm.')).toBeInTheDocument();
    expect(preview.querySelector('.lb-sk, .lb-bar')).not.toBeInTheDocument();
  });

  it('offers three text sizes, medium first, and reports the choice', async () => {
    const user = userEvent.setup();
    await reachAppearance(user);

    const sizes = within(screen.getByRole('radiogroup', {name: 'Text size'}));
    expect(sizes.getAllByRole('radio').map((radio) => radio.parentElement?.textContent)).toEqual([
      'Small',
      'Medium',
      'Large',
    ]);
    expect(sizes.getByRole('radio', {name: 'Medium'})).toBeChecked();
    expect(screen.getByTestId('text-size-preview')).toHaveAttribute('data-text-size', 'medium');

    await user.click(sizes.getByRole('radio', {name: 'Large'}));

    expect(handlers.onTextSizeChange).toHaveBeenCalledWith('large');
  });

  it('draws the preview at the chosen text size', async () => {
    const user = userEvent.setup();
    render(<FirstRun theme="light" language="en" textSize="large" {...handlers} />);
    await user.click(screen.getByRole('button', {name: 'Next'}));
    await user.click(screen.getByRole('button', {name: 'Create new workspace'}));
    await user.click(screen.getByRole('button', {name: 'Continue'}));
    await user.click(screen.getByRole('button', {name: 'Continue'}));
    await user.click(await screen.findByRole('button', {name: 'Download and continue'}));
    await screen.findByRole('heading', {name: 'Choose how it looks'});

    expect(screen.getByRole('radio', {name: 'Large'})).toBeChecked();
    expect(screen.getByTestId('text-size-preview')).toHaveAttribute('data-text-size', 'large');

    await user.click(screen.getByRole('button', {name: 'Continue'}));
    expect(screen.getByText('Light paper, large text')).toBeInTheDocument();
  });

  it('switches the theme from the title bar on any setup screen', async () => {
    const user = userEvent.setup();
    await openSetup(user);

    await user.click(screen.getByRole('button', {name: 'Switch theme'}));

    expect(handlers.onThemeChange).toHaveBeenCalledWith('dark');
  });

  it('sums up the choices, lets one be changed, and opens the workspace', async () => {
    const user = userEvent.setup();
    await reachAppearance(user);
    await user.click(screen.getByRole('button', {name: 'Continue'}));

    expect(screen.getByRole('heading', {name: 'Your workspace is ready'})).toBeInTheDocument();
    expect(screen.queryByText(/^Step \d of 4$/)).not.toBeInTheDocument();
    expect(screen.getByText('My study notes')).toBeInTheDocument();
    expect(screen.getByText('Start empty')).toBeInTheDocument();
    expect(screen.getByText('gemma3:4b')).toBeInTheDocument();
    expect(screen.getByText('Light paper, medium text')).toBeInTheDocument();

    await user.click(screen.getByRole('button', {name: 'Change workspace'}));
    await user.type(screen.getByLabelText('Workspace name'), 'History');
    await user.click(screen.getByRole('button', {name: 'Continue'}));
    await user.click(screen.getByRole('button', {name: 'Continue'}));
    // The download already started, so the AI step does not start it again.
    await user.click(await screen.findByRole('button', {name: 'Continue'}));
    await user.click(screen.getByRole('button', {name: 'Continue'}));
    expect(mocks.startModelPull).toHaveBeenCalledTimes(1);

    await user.click(screen.getByRole('button', {name: 'Open workspace'}));

    await waitFor(() => expect(handlers.onComplete).toHaveBeenCalledTimes(1));
    expect(mocks.createDefaultWorkspace).toHaveBeenCalledWith('History');
    expect(mocks.completeFirstRunSetup).toHaveBeenCalledTimes(1);
  });

  it('does not mark the setup done when the workspace cannot be created', async () => {
    mocks.createDefaultWorkspace.mockRejectedValue('create workspace directory: permission denied');
    const user = userEvent.setup();
    await reachAppearance(user);
    await user.click(screen.getByRole('button', {name: 'Continue'}));
    await user.click(screen.getByRole('button', {name: 'Open workspace'}));

    expect(await screen.findByRole('alert')).toHaveTextContent('permission denied');
    expect(mocks.completeFirstRunSetup).not.toHaveBeenCalled();
    expect(handlers.onComplete).not.toHaveBeenCalled();
  });
});
