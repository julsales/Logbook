import {t} from '../../i18n';
import type {MessageKey} from '../../i18n';
import type {IconName} from '../ui/Icon';

/** The screens of the first-run setup, in the order the wireframe shows them. */
export type SetupScreen = 'start' | 'workspace' | 'notes' | 'source' | 'ai' | 'appearance' | 'ready';

export type ImportSource = 'empty' | 'folder' | 'file' | 'pdf';

/** How the person entered the setup from the welcome actions. */
export type SetupEntry = 'create' | 'import';

export type AIChoice = 'pending' | 'download' | 'installed' | 'skip';

export type SetupState = {
  screen: SetupScreen;
  entry: SetupEntry;
  workspaceName: string;
  filesDir: string;
  workspaceCreated: boolean;
  source: ImportSource;
  sourcePath: string;
  /** The path whose import already started, so going back never imports twice. */
  importedPath: string;
  modelID: string;
  aiChoice: AIChoice;
};

/** The name a workspace gets when the person types none, in the language of the app. */
export function defaultWorkspaceName(): string {
  return t('firstRun.defaultWorkspaceName');
}

export const INITIAL_SETUP: SetupState = {
  screen: 'start',
  entry: 'create',
  workspaceName: '',
  filesDir: '',
  workspaceCreated: false,
  source: 'empty',
  sourcePath: '',
  importedPath: '',
  modelID: '',
  aiChoice: 'pending',
};

export type SetupStep = {id: 'workspace' | 'notes' | 'ai' | 'appearance'; label: string; icon: IconName; hint: string};

const STEP_COUNT = 4;

/** The four steps, in the language of the app. */
export function setupSteps(): SetupStep[] {
  return [
    {id: 'workspace', label: t('firstRun.stepWorkspace'), icon: 'folder', hint: t('firstRun.stepWorkspaceHint')},
    {id: 'notes', label: t('firstRun.stepNotes'), icon: 'note', hint: t('firstRun.stepNotesHint')},
    {id: 'ai', label: t('firstRun.stepAi'), icon: 'ai', hint: t('firstRun.stepAiHint')},
    {id: 'appearance', label: t('firstRun.stepAppearance'), icon: 'palette', hint: t('firstRun.stepAppearanceHint')},
  ];
}

const STEP_OF_SCREEN: Record<SetupScreen, number> = {
  start: -1,
  workspace: 0,
  notes: 1,
  source: 1,
  ai: 2,
  appearance: 3,
  ready: 4,
};

/** Index of the step a screen belongs to: -1 before the steps, 4 after them. */
export function stepIndex(screen: SetupScreen): number {
  return STEP_OF_SCREEN[screen];
}

export type StepStatus = 'done' | 'current' | 'todo';

export function stepStatus(state: SetupState, index: number): StepStatus {
  const current = stepIndex(state.screen);
  if (index === current) return 'current';
  return index < current ? 'done' : 'todo';
}

/** "Step 2 of 4", or nothing on the welcome and summary screens. */
export function stepLabel(screen: SetupScreen): string {
  const index = stepIndex(screen);
  if (index < 0 || index >= STEP_COUNT) return '';
  return t('firstRun.stepOf', {current: index + 1, total: STEP_COUNT});
}

export function workspaceNameOrDefault(state: SetupState): string {
  return state.workspaceName.trim() || defaultWorkspaceName();
}

/** With a source marked, Continue waits for the folder or file. */
export function canContinueFromNotes(state: SetupState): boolean {
  return state.source === 'empty' || state.sourcePath !== '';
}

export function needsImport(state: SetupState): boolean {
  return state.source !== 'empty' && state.sourcePath !== '' && state.sourcePath !== state.importedPath;
}

/** Where Back leads from each screen. */
export function previousScreen(state: SetupState): SetupScreen {
  switch (state.screen) {
    case 'workspace':
      return 'start';
    case 'notes':
      return state.entry === 'import' ? 'start' : 'workspace';
    case 'source':
      return 'notes';
    case 'ai':
      return 'notes';
    case 'appearance':
      return 'ai';
    case 'ready':
      return 'appearance';
    default:
      return 'start';
  }
}

/** The last path segment, for either separator. */
export function baseName(path: string): string {
  const parts = path.split(/[\\/]/).filter(Boolean);
  return parts[parts.length - 1] ?? path;
}

type SourceId = Exclude<ImportSource, 'empty'>;
type SourceCopy = {
  option: string;
  hint: string;
  empty: string;
  choose: string;
  title: string;
  detail: string;
  icon: IconName;
};

const SOURCE_ICON: Record<SourceId, IconName> = {folder: 'folder', file: 'note', pdf: 'pdf'};

/** What the setup says about each kind of import, in the language of the app. */
export function sourceCopy(source: SourceId): SourceCopy {
  const key = (suffix: string) => `firstRun.source${source[0].toUpperCase()}${source.slice(1)}${suffix}` as MessageKey;
  return {
    option: t(key('') as MessageKey),
    hint: t(key('Hint')),
    empty: t(key('Empty')),
    choose: t(key('Choose')),
    title: t(key('Title')),
    detail: t(key('Detail')),
    icon: SOURCE_ICON[source],
  };
}

export function notesSummary(state: SetupState): string {
  if (state.source === 'empty' || !state.sourcePath) return t('firstRun.notesStartEmpty');
  const name = baseName(state.sourcePath);
  if (state.sourcePath !== state.importedPath) return name;
  // A folder keeps importing in the background; a single file is already in.
  return state.source === 'folder' ? t('firstRun.notesImporting', {name}) : t('firstRun.notesImported', {name});
}

export function aiSummary(state: SetupState): string {
  if (state.aiChoice === 'download') return t('firstRun.aiDownloading');
  if (state.aiChoice === 'installed') return t('firstRun.aiInstalled');
  return t('firstRun.aiNotSetUp');
}

export function themeName(theme: 'light' | 'dark'): string {
  return theme === 'dark' ? t('firstRun.darkDesk') : t('firstRun.lightPaper');
}

/** "16 GB", or a plain sentence when the probe found nothing. */
export function memoryLabel(ramGB: number): string {
  return ramGB > 0 ? t('firstRun.memorySize', {size: formatGB(ramGB)}) : t('firstRun.notDetected');
}

export function graphicsLabel(vramGB: number): string {
  return vramGB > 0 ? t('firstRun.videoMemory', {size: formatGB(vramGB)}) : t('firstRun.noGraphics');
}

function formatGB(value: number): string {
  return value >= 10 ? String(Math.round(value)) : String(Math.round(value * 10) / 10);
}
