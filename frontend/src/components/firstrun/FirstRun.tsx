import {useEffect, useRef, useState} from 'react';
import {
  CompleteFirstRunSetup,
  CreateDefaultWorkspace,
  CreateDefaultWorkspaceWithFilesDir,
  ImportFile,
  ImportPDFFile,
  ListDownloadableModels,
  LogFilePath,
  MachineSummary,
  OpenDefaultWorkspace,
  PickObsidianImportFolder,
  PickPDFImportFile,
  PickTXTImportFile,
  PickWorkspaceFilesFolder,
  StartModelPull,
  StartObsidianImport,
} from '../../../wailsjs/go/main/App';
import {t as translate} from '../../i18n';
import type {LanguagePreference} from '../../i18n';
import type {TextSize} from '../../lib/preferences';
import type {Theme} from '../types';
import {Logo} from '../ui/Logo';
import {ThemeToggle} from '../ui/ThemeToggle';
import {
  AIScreen,
  AppearanceScreen,
  NotesScreen,
  ReadyScreen,
  SourceScreen,
  StartScreen,
  WorkspaceScreen,
} from './SetupScreens';
import type {MachineInfo, RecommendedModel, SetupError} from './SetupScreens';
import {StepPanel} from './StepPanel';
import {WelcomeIntro} from './WelcomeIntro';
import {INITIAL_SETUP, needsImport, previousScreen, workspaceNameOrDefault} from './setupFlow';
import type {ImportSource, SetupScreen, SetupState} from './setupFlow';

type FirstRunProps = {
  theme: Theme;
  language: LanguagePreference;
  /** The size of note text; medium until the person picks one. */
  textSize?: TextSize;
  onThemeChange: (theme: Theme) => void;
  onLanguageChange: (code: LanguagePreference) => void;
  onTextSizeChange?: (size: TextSize) => void;
  /** The setup ended and a workspace exists; it never shows again. */
  onComplete: () => void;
};

const PICKERS: Record<Exclude<ImportSource, 'empty'>, () => Promise<string>> = {
  folder: PickObsidianImportFolder,
  file: PickTXTImportFile,
  pdf: PickPDFImportFile,
};

const IMPORTERS: Record<Exclude<ImportSource, 'empty'>, (path: string) => Promise<unknown>> = {
  folder: StartObsidianImport,
  file: ImportFile,
  pdf: ImportPDFFile,
};

/**
 * The first launch: an animated welcome, then the setup. It owns the flow and
 * the calls into the app; the screens only draw.
 */
export function FirstRun({
  theme,
  language,
  textSize = 'medium',
  onThemeChange,
  onLanguageChange,
  onTextSizeChange,
  onComplete,
}: FirstRunProps) {
  const [introDone, setIntroDone] = useState(false);
  const [state, setState] = useState<SetupState>(INITIAL_SETUP);
  const [error, setError] = useState<SetupError>(null);
  const [busy, setBusy] = useState(false);
  const [machine, setMachine] = useState<MachineInfo | null>(null);
  const [model, setModel] = useState<RecommendedModel>(null);
  const [modelLoading, setModelLoading] = useState(false);
  const aiLoaded = useRef(false);

  // Each screen starts at its title, for keyboard and screen-reader users.
  useEffect(() => {
    if (introDone) document.getElementById('setup-title')?.focus();
  }, [introDone, state.screen]);

  useEffect(() => {
    if (state.screen !== 'ai' || aiLoaded.current) return;
    aiLoaded.current = true;
    setModelLoading(true);
    void loadMachine().then(setMachine);
    void loadRecommendedModel().then((found) => {
      setModel(found);
      setModelLoading(false);
    });
  }, [state.screen]);

  function patch(change: Partial<SetupState>) {
    setState((current) => ({...current, ...change}));
  }

  function goTo(screen: SetupScreen) {
    setError(null);
    patch({screen});
  }

  async function fail(err: unknown, fallback: string) {
    setError({message: errorMessage(err, fallback), logPath: await readableLogPath()});
  }

  /** Runs one app call with the buttons held; reports whether it succeeded. */
  async function run(action: () => Promise<void>, fallback: string): Promise<boolean> {
    setError(null);
    setBusy(true);
    try {
      await action();
      return true;
    } catch (err) {
      await fail(err, fallback);
      return false;
    } finally {
      setBusy(false);
    }
  }

  async function ensureWorkspace(current: SetupState) {
    if (current.workspaceCreated) return;
    const name = workspaceNameOrDefault(current);
    if (current.filesDir) {
      await CreateDefaultWorkspaceWithFilesDir(name, current.filesDir);
    } else {
      await CreateDefaultWorkspace(name);
    }
    patch({workspaceCreated: true});
  }

  async function finish() {
    await CompleteFirstRunSetup();
    onComplete();
  }

  async function openExisting() {
    await run(async () => {
      await OpenDefaultWorkspace();
      await finish();
    }, translate('firstRun.openWorkspaceFailed'));
  }

  async function chooseWorkspaceFolder() {
    await run(async () => {
      const filesDir = await PickWorkspaceFilesFolder();
      if (filesDir) patch({filesDir});
    }, translate('firstRun.openExplorerFailed'));
  }

  async function chooseSource() {
    const source = state.source;
    if (source === 'empty') return;
    await run(async () => {
      const sourcePath = await PICKERS[source]();
      if (sourcePath) patch({sourcePath, screen: 'source'});
    }, translate('firstRun.openExplorerFailed'));
  }

  async function startImport() {
    const current = state;
    if (current.source === 'empty') return;
    const importer = IMPORTERS[current.source];
    const ok = await run(async () => {
      if (!needsImport(current)) return;
      await ensureWorkspace(current);
      await importer(current.sourcePath);
      patch({importedPath: current.sourcePath});
    }, translate('firstRun.importFailed'));
    if (ok) patch({screen: 'ai'});
  }

  async function downloadModel() {
    if (!model) return;
    const ok = await run(async () => {
      await StartModelPull(model.id);
    }, translate('firstRun.startDownloadFailed'));
    if (ok) patch({modelID: model.id, aiChoice: 'download', screen: 'appearance'});
  }

  function leaveAI() {
    if (state.aiChoice === 'download') return goTo('appearance');
    setError(null);
    if (model?.installed) return patch({modelID: model.id, aiChoice: 'installed', screen: 'appearance'});
    patch({aiChoice: 'skip', screen: 'appearance'});
  }

  async function openWorkspace() {
    const current = state;
    await run(async () => {
      await ensureWorkspace(current);
      await finish();
    }, translate('firstRun.createWorkspaceFailed'));
  }

  const back = () => goTo(previousScreen(state));
  const common = {state, error, busy, onBack: back};

  if (!introDone) {
    return (
      <div className="lb-first">
        <WelcomeIntro onNext={() => setIntroDone(true)} />
      </div>
    );
  }

  return (
    <div className="lb-first">
      <header className="lb-tb">
        <span className="lb-logo" role="img" aria-label="Logbook">
          <Logo />
        </span>
        <div className="lb-tabs" />
        <ThemeToggle theme={theme} onToggle={() => onThemeChange(theme === 'dark' ? 'light' : 'dark')} />
      </header>
      <div className="lb-setup">
        <StepPanel state={state} onGoTo={goTo} />
        <main className="lb-sb">
          {state.screen === 'start' ? (
            <StartScreen
              error={error}
              busy={busy}
              language={language}
              onCreate={() => {
                setError(null);
                patch({entry: 'create', screen: 'workspace'});
              }}
              onOpen={() => void openExisting()}
              onImport={() => {
                setError(null);
                patch({entry: 'import', screen: 'notes', source: state.source === 'empty' ? 'folder' : state.source});
              }}
              onLanguageChange={onLanguageChange}
            />
          ) : null}
          {state.screen === 'workspace' ? (
            <WorkspaceScreen
              {...common}
              onNameChange={(workspaceName) => patch({workspaceName})}
              onChooseFolder={() => void chooseWorkspaceFolder()}
              onContinue={() => goTo('notes')}
            />
          ) : null}
          {state.screen === 'notes' ? (
            <NotesScreen
              {...common}
              onSourceChange={(source) => patch({source, sourcePath: ''})}
              onChoose={() => void chooseSource()}
              onContinue={() => goTo(state.source === 'empty' ? 'ai' : 'source')}
              onStartEmpty={() => {
                setError(null);
                patch({source: 'empty', sourcePath: '', screen: 'ai'});
              }}
            />
          ) : null}
          {state.screen === 'source' ? <SourceScreen {...common} onContinue={() => void startImport()} /> : null}
          {state.screen === 'ai' ? (
            <AIScreen
              {...common}
              machine={machine}
              model={model}
              loading={modelLoading}
              onDownload={() => void downloadModel()}
              onSkip={leaveAI}
            />
          ) : null}
          {state.screen === 'appearance' ? (
            <AppearanceScreen
              error={error}
              theme={theme}
              textSize={textSize}
              onBack={back}
              onThemeChange={onThemeChange}
              onTextSizeChange={(size) => onTextSizeChange?.(size)}
              onContinue={() => goTo('ready')}
            />
          ) : null}
          {state.screen === 'ready' ? (
            <ReadyScreen
              {...common}
              theme={theme}
              textSize={textSize}
              onGoTo={goTo}
              onOpen={() => void openWorkspace()}
            />
          ) : null}
        </main>
      </div>
    </div>
  );
}

async function loadMachine(): Promise<MachineInfo> {
  try {
    const summary = await MachineSummary();
    return {ramGB: Number(summary?.ramGB ?? 0), vramGB: Number(summary?.vramGB ?? 0)};
  } catch {
    return {ramGB: 0, vramGB: 0};
  }
}

async function loadRecommendedModel(): Promise<RecommendedModel> {
  try {
    const models = (await ListDownloadableModels()) ?? [];
    const chat = models.filter((item) => !item.embed);
    const pick = chat.find((item) => item.recommended) ?? null;
    if (!pick?.id) return null;
    return {id: pick.id, weightGB: Number(pick.weightGB ?? 0), installed: Boolean(pick.installed)};
  } catch {
    return null;
  }
}

function errorMessage(err: unknown, fallback: string): string {
  if (err instanceof Error && err.message.trim()) return err.message;
  if (typeof err === 'string' && err.trim()) return err;
  return fallback;
}

async function readableLogPath(): Promise<string> {
  try {
    return await LogFilePath();
  } catch {
    return '';
  }
}
