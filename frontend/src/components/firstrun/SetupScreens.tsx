import type {ReactNode} from 'react';
import type {TextSize} from '../../lib/preferences';
import type {Theme} from '../types';
import {TextSizeChoice} from '../ui/TextSizeChoice';
import {Icon} from '../ui/Icon';
import type {IconName} from '../ui/Icon';
import {
  DEFAULT_WORKSPACE_NAME,
  SOURCE_COPY,
  aiSummary,
  baseName,
  canContinueFromNotes,
  graphicsLabel,
  memoryLabel,
  notesSummary,
  stepLabel,
  themeName,
  workspaceNameOrDefault,
} from './setupFlow';
import type {ImportSource, SetupScreen, SetupState} from './setupFlow';

export const LANGUAGES = [
  {code: 'en', name: 'English'},
  {code: 'pt-BR', name: 'Português (Brasil)'},
];

export type SetupError = {message: string; logPath: string} | null;

export type MachineInfo = {ramGB: number; vramGB: number};

export type RecommendedModel = {id: string; weightGB: number; installed: boolean} | null;

type ScreenFrameProps = {
  screen: SetupScreen;
  title: string;
  lead?: string;
  error: SetupError;
  children: ReactNode;
  footer?: ReactNode;
};

/** One setup screen: step number, title, content, then the actions at the bottom. */
function ScreenFrame({screen, title, lead, error, children, footer}: ScreenFrameProps) {
  const step = stepLabel(screen);
  return (
    <>
      <section className="lb-ss lb-step" aria-labelledby="setup-title" key={screen}>
        <div className="lb-sw">
          {step ? <p className="lb-stepn">{step}</p> : null}
          <h1 className="lb-h1" id="setup-title" tabIndex={-1}>
            {title}
          </h1>
          {lead ? <p className="lb-lead">{lead}</p> : null}
          {children}
          {error ? (
            <div className="lb-alert" role="alert">
              <span>{error.message}</span>
              {error.logPath ? <span className="lb-lbl">Log file: {error.logPath}</span> : null}
            </div>
          ) : null}
        </div>
      </section>
      {footer ? <footer className="lb-sf">{footer}</footer> : null}
    </>
  );
}

function BackButton({onBack, disabled}: {onBack: () => void; disabled?: boolean}) {
  return (
    <button className="lb-btn g" type="button" disabled={disabled} onClick={onBack}>
      <Icon name="arrowLeft" small />
      Back
    </button>
  );
}

function ContinueButton({
  onClick,
  disabled,
  label = 'Continue',
}: {
  onClick: () => void;
  disabled?: boolean;
  label?: string;
}) {
  return (
    <button className="lb-btn p" type="button" disabled={disabled} onClick={onClick}>
      {label}
      <Icon name="arrowRight" small />
    </button>
  );
}

type Common = {state: SetupState; error: SetupError; busy: boolean; onBack: () => void};

export function StartScreen({
  error,
  busy,
  language,
  onCreate,
  onOpen,
  onImport,
  onLanguageChange,
}: {
  error: SetupError;
  busy: boolean;
  language: string;
  onCreate: () => void;
  onOpen: () => void;
  onImport: () => void;
  onLanguageChange: (code: string) => void;
}) {
  return (
    <ScreenFrame
      screen="start"
      title="Welcome to Logbook"
      lead="Create a workspace, open an existing one, or import your study material to get started."
      error={error}
    >
      <div className="lb-list">
        <button className="lb-act pri" type="button" disabled={busy} onClick={onCreate}>
          <Icon name="plus" />
          Create new workspace
        </button>
        <button className="lb-act" type="button" disabled={busy} onClick={onOpen}>
          <Icon name="folder" />
          Open existing workspace
        </button>
        <button className="lb-act" type="button" disabled={busy} onClick={onImport}>
          <Icon name="download" />
          Import notes
        </button>
      </div>
      <label className="lb-wl">
        <Icon name="globe" small />
        <span className="lb-vh">Language</span>
        <select className="lb-in gh" value={language} onChange={(event) => onLanguageChange(event.target.value)}>
          {LANGUAGES.map((option) => (
            <option key={option.code} value={option.code} lang={option.code}>
              {option.name}
            </option>
          ))}
        </select>
      </label>
    </ScreenFrame>
  );
}

export function WorkspaceScreen({
  state,
  error,
  busy,
  onBack,
  onNameChange,
  onChooseFolder,
  onContinue,
}: Common & {onNameChange: (name: string) => void; onChooseFolder: () => void; onContinue: () => void}) {
  const locked = state.workspaceCreated;
  return (
    <ScreenFrame
      screen="workspace"
      title="Create new workspace"
      lead="A workspace keeps your notes, flashcards and quizzes together on this computer."
      error={error}
      footer={
        <>
          <ContinueButton disabled={busy} onClick={onContinue} />
          <BackButton onBack={onBack} />
        </>
      }
    >
      <div className="lb-field">
        <label htmlFor="ws-name">Workspace name</label>
        <input
          className="lb-in"
          id="ws-name"
          type="text"
          placeholder={DEFAULT_WORKSPACE_NAME}
          value={locked ? workspaceNameOrDefault(state) : state.workspaceName}
          disabled={locked}
          aria-describedby="ws-name-hint"
          onChange={(event) => onNameChange(event.target.value)}
          onKeyDown={(event) => {
            if (event.key === 'Enter') onContinue();
          }}
        />
        <p className="lb-lbl" id="ws-name-hint">
          {locked
            ? 'This workspace was created when the import started, so its name is set.'
            : 'Logbook stores the workspace in app data automatically.'}
        </p>
      </div>
      {locked ? null : (
        <div className="lb-pick">
          <p className="lb-lbl" aria-live="polite">
            {state.filesDir
              ? `Markdown files go to ${state.filesDir}`
              : 'Markdown files go to the app-data folder. You can pick another folder.'}
          </p>
          <button className="lb-btn" type="button" onClick={onChooseFolder}>
            <Icon name="folder" small />
            Choose folder
          </button>
        </div>
      )}
    </ScreenFrame>
  );
}

const SOURCES: Exclude<ImportSource, 'empty'>[] = ['folder', 'file', 'pdf'];

export function NotesScreen({
  state,
  error,
  busy,
  onBack,
  onSourceChange,
  onChoose,
  onContinue,
  onStartEmpty,
}: Common & {
  onSourceChange: (source: ImportSource) => void;
  onChoose: () => void;
  onContinue: () => void;
  onStartEmpty: () => void;
}) {
  const importOnly = state.entry === 'import';
  const source = state.source === 'empty' ? null : SOURCE_COPY[state.source];
  return (
    <ScreenFrame
      screen="notes"
      title={importOnly ? 'Import your notes' : 'Bring your notes'}
      lead={
        importOnly
          ? 'Logbook creates a default workspace and copies your notes into it. Your originals are never changed.'
          : 'Start with a blank workspace or copy in what you already have. Logbook makes a copy. Your originals are never changed.'
      }
      error={error}
      footer={
        <>
          <ContinueButton disabled={busy || !canContinueFromNotes(state)} onClick={onContinue} />
          {importOnly ? (
            <button className="lb-btn g" type="button" disabled={busy} onClick={onStartEmpty}>
              Start empty instead
            </button>
          ) : null}
          <BackButton onBack={onBack} />
        </>
      }
    >
      <fieldset className="lb-fs">
        <legend className="lb-vh">What to import</legend>
        <div className="lb-opt">
          {importOnly ? null : (
            <SourceOption
              icon="plus"
              title="Start empty"
              hint="Write your first note after setup."
              checked={state.source === 'empty'}
              onSelect={() => onSourceChange('empty')}
            />
          )}
          {SOURCES.map((id) => (
            <SourceOption
              key={id}
              icon={SOURCE_COPY[id].icon}
              title={SOURCE_COPY[id].option}
              hint={SOURCE_COPY[id].hint}
              checked={state.source === id}
              onSelect={() => onSourceChange(id)}
            />
          ))}
        </div>
      </fieldset>
      {source ? (
        <div className="lb-pick">
          <p className="lb-lbl" aria-live="polite">
            {state.sourcePath || source.empty}
          </p>
          <button className="lb-btn" type="button" disabled={busy} onClick={onChoose}>
            <Icon name={source.icon} small />
            {source.choose}
          </button>
        </div>
      ) : null}
    </ScreenFrame>
  );
}

function SourceOption({
  icon,
  title,
  hint,
  checked,
  onSelect,
}: {
  icon: IconName;
  title: string;
  hint: string;
  checked: boolean;
  onSelect: () => void;
}) {
  return (
    <label className="lb-op">
      <input type="radio" name="setup-source" checked={checked} onChange={onSelect} />
      <Icon name={icon} />
      <span>
        <b>{title}</b>
        <span className="lb-lbl">{hint}</span>
      </span>
    </label>
  );
}

export function SourceScreen({state, error, busy, onBack, onContinue}: Common & {onContinue: () => void}) {
  if (state.source === 'empty') return null;
  const source = SOURCE_COPY[state.source];
  return (
    <ScreenFrame
      screen="source"
      title={source.title}
      error={error}
      footer={
        <>
          <ContinueButton disabled={busy} label={busy ? 'Starting import…' : 'Continue'} onClick={onContinue} />
          <BackButton disabled={busy} onBack={onBack} />
        </>
      }
    >
      <div className="lb-imph">
        <p className="lb-lbl">
          <b className="lb-tt">{baseName(state.sourcePath)}</b>
          <br />
          {source.detail}
          <br />
          <span className="lb-mono">{state.sourcePath}</span>
        </p>
        <button className="lb-btn g" type="button" disabled={busy} onClick={onBack}>
          <Icon name="arrowLeft" small />
          Change
        </button>
      </div>
      <p className="lb-lbl">
        Logbook makes a copy. Your originals are never changed. The import starts when you continue and keeps running
        during setup.
      </p>
    </ScreenFrame>
  );
}

export function AIScreen({
  state,
  error,
  busy,
  machine,
  model,
  loading,
  onBack,
  onDownload,
  onSkip,
}: Common & {
  machine: MachineInfo | null;
  model: RecommendedModel;
  loading: boolean;
  onDownload: () => void;
  onSkip: () => void;
}) {
  const started = state.aiChoice === 'download' && state.modelID === model?.id;
  const ready = Boolean(model?.installed) || started;
  return (
    <ScreenFrame
      screen="ai"
      title="Set up local AI"
      lead="Logbook runs models on this computer through Ollama. Your notes stay here."
      error={error}
      footer={
        <>
          {model && !ready ? (
            <button className="lb-btn p" type="button" disabled={busy} onClick={onDownload}>
              <Icon name="download" small />
              {busy ? 'Starting download…' : 'Download and continue'}
            </button>
          ) : null}
          {ready ? (
            <ContinueButton disabled={busy} onClick={onSkip} />
          ) : (
            <button className={`lb-btn${model ? '' : ' p'}`} type="button" disabled={busy} onClick={onSkip}>
              Skip for now
            </button>
          )}
          <BackButton disabled={busy} onBack={onBack} />
        </>
      }
    >
      <table className="lb-spec">
        <caption className="lb-vh">This computer</caption>
        <tbody>
          <tr>
            <th scope="row">Memory</th>
            <td>{machine ? memoryLabel(machine.ramGB) : 'Checking…'}</td>
          </tr>
          <tr>
            <th scope="row">Graphics</th>
            <td>{machine ? graphicsLabel(machine.vramGB) : 'Checking…'}</td>
          </tr>
        </tbody>
      </table>
      <div className="lb-rec" aria-live="polite">
        <p className="lb-lbl">Best for this machine</p>
        {model ? (
          <>
            <p className="lb-mono m-0">{model.id}</p>
            <p className="lb-lbl">{modelNote(model, started)}</p>
          </>
        ) : (
          <p className="lb-lbl">
            {loading
              ? 'Checking which model fits…'
              : 'Logbook could not pick a model right now. You can download one later in Settings, under AI and Chat.'}
          </p>
        )}
      </div>
    </ScreenFrame>
  );
}

function modelNote(model: NonNullable<RecommendedModel>, started: boolean): string {
  if (model.installed) return 'Already installed on this computer.';
  if (started) return 'Downloading in the background. You can keep going.';
  const size = model.weightGB > 0 ? `${model.weightGB.toFixed(1)} GB download. ` : '';
  return `${size}It continues in the background while you use Logbook.`;
}

export function AppearanceScreen({
  error,
  theme,
  textSize,
  onBack,
  onThemeChange,
  onTextSizeChange,
  onContinue,
}: {
  error: SetupError;
  theme: Theme;
  textSize: TextSize;
  onBack: () => void;
  onThemeChange: (theme: Theme) => void;
  onTextSizeChange: (size: TextSize) => void;
  onContinue: () => void;
}) {
  return (
    <ScreenFrame
      screen="appearance"
      title="Choose how it looks"
      lead="You can change this later in Settings."
      error={error}
      footer={
        <>
          <ContinueButton onClick={onContinue} />
          <BackButton onBack={onBack} />
        </>
      }
    >
      <div className="lb-two">
        <div className="lb-opts2">
          <fieldset className="lb-fs">
            <legend className="lb-lbl">Theme</legend>
            <div className="lb-opt">
              <label className="lb-op">
                <input
                  type="radio"
                  name="setup-theme"
                  checked={theme === 'light'}
                  onChange={() => onThemeChange('light')}
                />
                <Icon name="sun" />
                <span>
                  <b>Light paper</b>
                </span>
              </label>
              <label className="lb-op">
                <input
                  type="radio"
                  name="setup-theme"
                  checked={theme === 'dark'}
                  onChange={() => onThemeChange('dark')}
                />
                <Icon name="moon" />
                <span>
                  <b>Dark desk</b>
                </span>
              </label>
            </div>
          </fieldset>
          <div className="lb-field">
            <p className="lb-lbl">Text size</p>
            <TextSizeChoice name="setup-text-size" value={textSize} onChange={onTextSizeChange} />
          </div>
        </div>
        {/* A sample of note text at the chosen size; decoration for a screen reader. */}
        <div className="lb-pv" data-testid="text-size-preview" data-text-size={textSize} aria-hidden="true">
          <b>Cell respiration</b>
          <p>Cells turn glucose into ATP in three stages.</p>
          <p>Glycolysis happens in the cytoplasm.</p>
        </div>
      </div>
    </ScreenFrame>
  );
}

export function ReadyScreen({
  state,
  error,
  busy,
  theme,
  textSize,
  onBack,
  onGoTo,
  onOpen,
}: Common & {theme: Theme; textSize: TextSize; onGoTo: (screen: SetupScreen) => void; onOpen: () => void}) {
  const model = state.modelID && state.aiChoice !== 'skip' && state.aiChoice !== 'pending';
  return (
    <ScreenFrame
      screen="ready"
      title="Your workspace is ready"
      lead="Check what you chose. You can change any of it before you start."
      error={error}
      footer={
        <>
          <ContinueButton disabled={busy} label={busy ? 'Opening…' : 'Open workspace'} onClick={onOpen} />
          <BackButton disabled={busy} onBack={onBack} />
        </>
      }
    >
      <div className="lb-sum">
        <SummaryRow
          icon="folder"
          label="Workspace"
          change={state.workspaceCreated || state.entry === 'import' ? undefined : () => onGoTo('workspace')}
          changeLabel="Change workspace"
        >
          {workspaceNameOrDefault(state)}
        </SummaryRow>
        <SummaryRow icon="note" label="Notes" change={() => onGoTo('notes')} changeLabel="Change notes">
          {notesSummary(state)}
        </SummaryRow>
        <SummaryRow icon="ai" label="Local AI" change={() => onGoTo('ai')} changeLabel="Change local AI">
          {model ? (
            <>
              <span className="lb-mono">{state.modelID}</span>, {aiSummary(state)}
            </>
          ) : (
            aiSummary(state)
          )}
        </SummaryRow>
        <SummaryRow
          icon="palette"
          label="Appearance"
          change={() => onGoTo('appearance')}
          changeLabel="Change appearance"
        >
          {themeName(theme)}, {textSize} text
        </SummaryRow>
      </div>
    </ScreenFrame>
  );
}

function SummaryRow({
  icon,
  label,
  change,
  changeLabel,
  children,
}: {
  icon: IconName;
  label: string;
  change?: () => void;
  changeLabel: string;
  children: ReactNode;
}) {
  return (
    <div className="lb-sumr">
      <Icon name={icon} />
      <div>
        <b>{label}</b>
        {children}
      </div>
      {change ? (
        <button className="lb-ln" type="button" aria-label={changeLabel} onClick={change}>
          Change
        </button>
      ) : null}
    </div>
  );
}
