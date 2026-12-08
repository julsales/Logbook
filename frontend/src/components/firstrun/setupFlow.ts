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

export const DEFAULT_WORKSPACE_NAME = 'My study notes';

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

export const SETUP_STEPS: SetupStep[] = [
  {
    id: 'workspace',
    label: 'Workspace',
    icon: 'folder',
    hint: 'Name the place where your notes and study material will live.',
  },
  {
    id: 'notes',
    label: 'Notes',
    icon: 'note',
    hint: 'Start empty, or bring in an Obsidian vault, a text file or a PDF.',
  },
  {
    id: 'ai',
    label: 'Local AI',
    icon: 'ai',
    hint: 'Check this computer and download a model that runs well on it.',
  },
  {id: 'appearance', label: 'Appearance', icon: 'palette', hint: 'Pick a theme for reading and writing.'},
];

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
  if (index < 0 || index >= SETUP_STEPS.length) return '';
  return `Step ${index + 1} of ${SETUP_STEPS.length}`;
}

export function workspaceNameOrDefault(state: SetupState): string {
  return state.workspaceName.trim() || DEFAULT_WORKSPACE_NAME;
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

export const SOURCE_COPY: Record<
  Exclude<ImportSource, 'empty'>,
  {option: string; hint: string; empty: string; choose: string; title: string; detail: string; icon: IconName}
> = {
  folder: {
    option: 'Obsidian vault or folder',
    hint: 'Every Markdown note in the folder is copied.',
    empty: 'No folder selected.',
    choose: 'Choose folder',
    title: 'Import folder',
    detail: 'Folder. Its Markdown notes are copied into the workspace.',
    icon: 'folder',
  },
  file: {
    option: 'TXT or Markdown',
    hint: 'One file becomes one note.',
    empty: 'No file selected.',
    choose: 'Choose file',
    title: 'Import file',
    detail: 'Text file. It becomes one note.',
    icon: 'note',
  },
  pdf: {
    option: 'PDF',
    hint: "One file becomes one note. Scanned pages can't be read.",
    empty: 'No PDF selected.',
    choose: 'Choose PDF',
    title: 'Import PDF',
    detail: "PDF. Its text becomes one note. Scanned pages can't be read.",
    icon: 'pdf',
  },
};

export function notesSummary(state: SetupState): string {
  if (state.source === 'empty' || !state.sourcePath) return 'Start empty';
  const name = baseName(state.sourcePath);
  if (state.sourcePath !== state.importedPath) return name;
  // A folder keeps importing in the background; a single file is already in.
  return state.source === 'folder' ? `${name}, importing` : `${name}, imported`;
}

export function aiSummary(state: SetupState): string {
  if (state.aiChoice === 'download') return 'downloading';
  if (state.aiChoice === 'installed') return 'installed';
  return 'Not set up. You can download a model later in Settings.';
}

export function themeName(theme: 'light' | 'dark'): string {
  return theme === 'dark' ? 'Dark desk' : 'Light paper';
}

/** "16 GB", or a plain sentence when the probe found nothing. */
export function memoryLabel(ramGB: number): string {
  return ramGB > 0 ? `${formatGB(ramGB)} GB` : 'Not detected';
}

export function graphicsLabel(vramGB: number): string {
  return vramGB > 0 ? `${formatGB(vramGB)} GB of video memory` : 'No dedicated graphics memory detected';
}

function formatGB(value: number): string {
  return value >= 10 ? String(Math.round(value)) : String(Math.round(value * 10) / 10);
}
