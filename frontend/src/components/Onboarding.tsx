import {useState} from 'react';
import {
  CreateDefaultWorkspace,
  CreateDefaultWorkspaceWithFilesDir,
  ImportFile,
  LogFilePath,
  OpenDefaultWorkspace,
  PickObsidianImportFolder,
  PickTXTImportFile,
  PickWorkspaceFilesFolder,
  StartObsidianImport,
} from '../../wailsjs/go/main/App';
import {secondaryButton} from './classes';
import {Dialog} from './Dialog';

type OnboardingMode = 'welcome' | 'create' | 'open' | 'obsidian' | 'txt';

const primaryButton = 'inline-flex items-center justify-center rounded-[4px] border-0 bg-[var(--primary)] px-3 py-1.5 text-xs font-semibold leading-snug text-[var(--bg)] shadow-[var(--shadow-1)] transition hover:-translate-y-px dark:bg-[var(--success)]';
const welcomeBtn = 'flex items-center justify-center rounded-[4px] border border-[var(--border)] bg-[var(--elevated)] px-3 py-1.5 text-xs font-semibold leading-snug text-[var(--text)] transition hover:-translate-y-px w-full text-center';
const field = 'w-full rounded-[6px] border border-[var(--border)] bg-[var(--surface)] px-3 py-2 text-sm text-[var(--text)] outline-none placeholder:text-[var(--text-muted)] focus:border-[var(--warning)] focus:shadow-[0_0_0_3px_rgba(212,165,116,0.15)]';
type OnboardingProps = {
  onComplete: () => void;
  importsOnly?: boolean;
  onClose?: () => void;
};

export function Onboarding({onComplete, importsOnly = false, onClose}: OnboardingProps) {
  const [mode, setMode] = useState<OnboardingMode>('welcome');

  const title = importsOnly && mode === 'welcome' ? 'Import study material' : titleForMode(mode);
  const content = mode === 'welcome'
    ? <WelcomeActions importsOnly={importsOnly} onClose={onClose} onSelect={setMode} />
    : <ActionForm mode={mode} onBack={() => setMode('welcome')} onComplete={onComplete} />;

  if (importsOnly) {
    return <Dialog key={mode} title={title} open onClose={onClose ?? (() => undefined)}>{content}</Dialog>;
  }

  return (
    <div className="fixed inset-0 z-80 flex items-center justify-center bg-black/30 p-4 backdrop-blur-[2px]">
      <section className="w-full max-w-md rounded-[8px] border border-[var(--border)] bg-[var(--bg)] p-6 text-center text-[var(--text)] shadow-[var(--shadow-3)] sm:max-w-lg sm:p-8" role="dialog" aria-labelledby="onboarding-title">
        <h2 className="m-0 mb-2 font-serif text-2xl font-semibold tracking-[-0.02em]" id="onboarding-title">{title}</h2>
        {content}
      </section>
    </div>
  );
}

function WelcomeActions({importsOnly, onClose, onSelect}: {importsOnly: boolean; onClose?: () => void; onSelect: (mode: OnboardingMode) => void}) {
  return (
    <>
      <p className="m-0 mb-6 leading-relaxed text-[var(--text-secondary)]">
        {importsOnly ? 'Choose study material to add to this workspace.' : 'Create a workspace, open an existing one, or import your study material to get started.'}
      </p>
      <div className="flex flex-col gap-2">
        {!importsOnly ? <button className={`${primaryButton} w-full`} type="button" onClick={() => onSelect('create')}>Create new workspace</button> : null}
        {!importsOnly ? <button className={welcomeBtn} type="button" onClick={() => onSelect('open')}>Open existing workspace</button> : null}
        <button className={welcomeBtn} type="button" onClick={() => onSelect('obsidian')}>Import Obsidian vault</button>
        <button className={welcomeBtn} type="button" onClick={() => onSelect('txt')}>Import TXT / Markdown</button>
        {onClose ? <button className={secondaryButton} type="button" onClick={onClose}>Close</button> : null}
      </div>
    </>
  );
}

function ActionForm({mode, onBack, onComplete}: {mode: Exclude<OnboardingMode, 'welcome'>; onBack: () => void; onComplete: () => void}) {
  const [workspaceName, setWorkspaceName] = useState('My study notes');
  const [error, setError] = useState('');
  const [logPath, setLogPath] = useState('');
  const [selectedSource, setSelectedSource] = useState('');
  const [selectedFilesDir, setSelectedFilesDir] = useState('');

  async function submitWorkspaceAction() {
    setError('');
    setLogPath('');
    try {
      if (mode === 'create') {
        const name = workspaceName.trim() || 'My study notes';
        if (selectedFilesDir) {
          await CreateDefaultWorkspaceWithFilesDir(name, selectedFilesDir);
        } else {
          await CreateDefaultWorkspace(name);
        }
      } else if (mode === 'open') {
        await OpenDefaultWorkspace();
      }
      onComplete();
    } catch (err) {
      setError(errorMessage(err, 'Workspace action failed.'));
      setLogPath(await readableLogPath());
    }
  }

  async function submitImportAction() {
    if (!selectedSource) {
      return;
    }

    setError('');
    setLogPath('');
    try {
      if (mode === 'txt') {
        await ImportFile(selectedSource);
      } else if (mode === 'obsidian') {
        await StartObsidianImport(selectedSource);
      } else {
        return;
      }
      onComplete();
    } catch (err) {
      setError(errorMessage(err, 'Import failed.'));
      setLogPath(await readableLogPath());
    }
  }

  async function chooseWorkspaceFilesDir() {
    setError('');
    setLogPath('');
    try {
      const filesDir = await PickWorkspaceFilesFolder();
      if (filesDir) setSelectedFilesDir(filesDir);
    } catch (err) {
      setError(errorMessage(err, 'Could not open file explorer.'));
      setLogPath(await readableLogPath());
    }
  }

  async function chooseImportSource(importMode: Exclude<OnboardingMode, 'welcome' | 'create' | 'open'>) {
    setError('');
    setLogPath('');
    try {
      const source = importMode === 'txt'
        ? await PickTXTImportFile()
        : await PickObsidianImportFolder();
      if (source) setSelectedSource(source);
    } catch (err) {
      setError(errorMessage(err, 'Could not open file explorer.'));
      setLogPath(await readableLogPath());
    }
  }

  if (mode === 'create') {
    return (
      <form className="mt-6 space-y-4 text-left">
        <label className="block text-sm font-semibold text-[var(--text-secondary)]" htmlFor="workspace-name">Workspace name</label>
        <input className={field} id="workspace-name" placeholder="My study notes" value={workspaceName} onChange={(event) => setWorkspaceName(event.target.value)} />
        <WorkspaceFilesDirControl selectedFilesDir={selectedFilesDir} onChoose={chooseWorkspaceFilesDir} />
        <InternalStorageNotice />
        <FormError message={error} logPath={logPath} />
        <FormActions primaryLabel="Create workspace" onBack={onBack} onPrimary={submitWorkspaceAction} />
      </form>
    );
  }

  if (mode === 'open') {
    return (
      <form className="mt-6 space-y-4 text-left">
        <p className="m-0 text-sm leading-relaxed text-[var(--text-secondary)]">Open the default Logbook workspace.</p>
        <InternalStorageNotice />
        <FormError message={error} logPath={logPath} />
        <FormActions primaryLabel="Open workspace" onBack={onBack} onPrimary={submitWorkspaceAction} />
      </form>
    );
  }

  return (
    <form className="mt-6 space-y-4 text-left">
      <p className="m-0 text-sm leading-relaxed text-[var(--text-secondary)]">Select source material to import. Imports are read-only in Phase 1.</p>
      <ImportSourceControl mode={mode} selectedSource={selectedSource} onChoose={() => chooseImportSource(mode)} />
      <p className="m-0 text-xs leading-relaxed text-[var(--text-muted)]">Imported files are copied into Logbook app data.</p>
      <FormError message={error} logPath={logPath} />
      <FormActions primaryLabel={importButtonLabel(mode)} onBack={onBack} onPrimary={submitImportAction} />
    </form>
  );
}

function InternalStorageNotice() {
  return (
    <div className="rounded-[6px] border border-[var(--border)] bg-[var(--surface)] p-3">
      <p className="m-0 text-sm leading-relaxed text-[var(--text-secondary)]">Logbook stores the workspace in app data automatically.</p>
    </div>
  );
}

function WorkspaceFilesDirControl({selectedFilesDir, onChoose}: {selectedFilesDir: string; onChoose: () => void}) {
  return (
    <div className="space-y-2">
      <div className="flex items-center justify-between gap-3">
        <span className="text-sm font-semibold text-[var(--text-secondary)]">Vault folder</span>
        <button className={secondaryButton} type="button" onClick={onChoose}>Choose folder</button>
      </div>
      <div className="min-h-10 rounded-[6px] border border-[var(--border)] bg-[var(--surface)] px-3 py-2 text-xs text-[var(--text-muted)]" aria-live="polite">
        {selectedFilesDir || 'No folder selected. Logbook will use its default app-data folder.'}
      </div>
    </div>
  );
}

function ImportSourceControl({mode, selectedSource, onChoose}: {mode: Exclude<OnboardingMode, 'welcome' | 'create' | 'open'>; selectedSource: string; onChoose: () => void}) {
  const label = mode === 'txt' ? 'Choose TXT or Markdown file' : 'Choose folder';

  return (
    <div className="space-y-2">
      <button className="flex w-full items-center justify-center rounded-[4px] border border-[var(--border)] bg-[var(--elevated)] px-3 py-2 text-sm font-semibold text-[var(--text)] transition hover:-translate-y-px" type="button" onClick={onChoose}>{label}</button>
      <div className="min-h-10 rounded-[6px] border border-[var(--border)] bg-[var(--surface)] px-3 py-2 text-xs text-[var(--text-muted)]" aria-live="polite">
        {selectedSource || 'No source selected yet.'}
      </div>
    </div>
  );
}

function FormError({message, logPath}: {message: string; logPath: string}) {
  if (!message) return null;
  return (
    <div className="space-y-2 rounded-[6px] border border-[var(--danger)]/40 bg-[var(--danger)]/10 p-3 text-sm text-[var(--danger)]">
      <p className="m-0">{message}</p>
      {logPath ? <p className="m-0 break-all text-xs text-[var(--text-muted)]">Log file: {logPath}</p> : null}
    </div>
  );
}

function FormActions({primaryLabel, onBack, onPrimary}: {primaryLabel: string; onBack: () => void; onPrimary?: () => void}) {
  return (
    <div className="flex justify-end gap-2 pt-2">
      <button className={secondaryButton} type="button" onClick={onBack}>Back</button>
      <button className={primaryButton} type="button" onClick={onPrimary}>{primaryLabel}</button>
    </div>
  );
}

function errorMessage(err: unknown, fallback: string) {
  if (err instanceof Error) return err.message;
  if (typeof err === 'string' && err.trim() !== '') return err;
  return fallback;
}

async function readableLogPath() {
  try {
    return await LogFilePath();
  } catch {
    return '';
  }
}

function titleForMode(mode: OnboardingMode) {
  switch (mode) {
    case 'create':
      return 'Create workspace';
    case 'open':
      return 'Open workspace';
    case 'obsidian':
      return 'Import Obsidian vault';
    case 'txt':
      return 'Import TXT / Markdown';
    default:
      return 'Welcome to Logbook';
  }
}

function importButtonLabel(mode: Exclude<OnboardingMode, 'welcome' | 'create' | 'open'>) {
  if (mode === 'txt') return 'Import TXT / Markdown';
  return 'Import Obsidian vault';
}
