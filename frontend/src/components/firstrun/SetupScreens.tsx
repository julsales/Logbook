import type {ReactNode} from 'react';
import {t, useT} from '../../i18n';
import type {LanguagePreference} from '../../i18n';
import type {TextSize} from '../../lib/preferences';
import type {Theme} from '../types';
import {LanguageSelect} from '../ui/LanguageSelect';
import {TextSizeChoice} from '../ui/TextSizeChoice';
import {Icon} from '../ui/Icon';
import type {IconName} from '../ui/Icon';
import {
  aiSummary,
  baseName,
  canContinueFromNotes,
  defaultWorkspaceName,
  graphicsLabel,
  memoryLabel,
  notesSummary,
  sourceCopy,
  stepLabel,
  themeName,
  workspaceNameOrDefault,
} from './setupFlow';
import type {ImportSource, SetupScreen, SetupState} from './setupFlow';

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
  const t = useT();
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
              {error.logPath ? <span className="lb-lbl">{t('firstRun.logFile', {path: error.logPath})}</span> : null}
            </div>
          ) : null}
        </div>
      </section>
      {footer ? <footer className="lb-sf">{footer}</footer> : null}
    </>
  );
}

function BackButton({onBack, disabled}: {onBack: () => void; disabled?: boolean}) {
  const t = useT();
  return (
    <button className="lb-btn g" type="button" disabled={disabled} onClick={onBack}>
      <Icon name="arrowLeft" small />
      {t('firstRun.back')}
    </button>
  );
}

function ContinueButton({onClick, disabled, label}: {onClick: () => void; disabled?: boolean; label?: string}) {
  const t = useT();
  return (
    <button className="lb-btn p" type="button" disabled={disabled} onClick={onClick}>
      {label ?? t('firstRun.continue')}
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
  language: LanguagePreference;
  onCreate: () => void;
  onOpen: () => void;
  onImport: () => void;
  onLanguageChange: (code: LanguagePreference) => void;
}) {
  const t = useT();
  return (
    <ScreenFrame screen="start" title={t('firstRun.startTitle')} lead={t('firstRun.startLead')} error={error}>
      <div className="lb-list">
        <button className="lb-act pri" type="button" disabled={busy} onClick={onCreate}>
          <Icon name="plus" />
          {t('firstRun.createWorkspaceAction')}
        </button>
        <button className="lb-act" type="button" disabled={busy} onClick={onOpen}>
          <Icon name="folder" />
          {t('firstRun.openWorkspaceAction')}
        </button>
        <button className="lb-act" type="button" disabled={busy} onClick={onImport}>
          <Icon name="download" />
          {t('firstRun.importNotes')}
        </button>
      </div>
      <label className="lb-wl">
        <Icon name="globe" small />
        <span className="lb-vh">{t('firstRun.language')}</span>
        <LanguageSelect className="lb-in gh" value={language} onChange={onLanguageChange} />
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
  const t = useT();
  const locked = state.workspaceCreated;
  return (
    <ScreenFrame
      screen="workspace"
      title={t('firstRun.workspaceTitle')}
      lead={t('firstRun.workspaceLead')}
      error={error}
      footer={
        <>
          <ContinueButton disabled={busy} onClick={onContinue} />
          <BackButton onBack={onBack} />
        </>
      }
    >
      <div className="lb-field">
        <label htmlFor="ws-name">{t('firstRun.workspaceName')}</label>
        <input
          className="lb-in"
          id="ws-name"
          type="text"
          placeholder={defaultWorkspaceName()}
          value={locked ? workspaceNameOrDefault(state) : state.workspaceName}
          disabled={locked}
          aria-describedby="ws-name-hint"
          onChange={(event) => onNameChange(event.target.value)}
          onKeyDown={(event) => {
            if (event.key === 'Enter') onContinue();
          }}
        />
        <p className="lb-lbl" id="ws-name-hint">
          {locked ? t('firstRun.workspaceLocked') : t('firstRun.workspaceHint')}
        </p>
      </div>
      {locked ? null : (
        <div className="lb-pick">
          <p className="lb-lbl" aria-live="polite">
            {state.filesDir ? t('firstRun.filesGoTo', {folder: state.filesDir}) : t('firstRun.filesGoToDefault')}
          </p>
          <button className="lb-btn" type="button" onClick={onChooseFolder}>
            <Icon name="folder" small />
            {t('firstRun.chooseFolder')}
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
  const t = useT();
  const importOnly = state.entry === 'import';
  const source = state.source === 'empty' ? null : sourceCopy(state.source);
  return (
    <ScreenFrame
      screen="notes"
      title={importOnly ? t('firstRun.notesTitleImport') : t('firstRun.notesTitle')}
      lead={importOnly ? t('firstRun.notesLeadImport') : t('firstRun.notesLead')}
      error={error}
      footer={
        <>
          <ContinueButton disabled={busy || !canContinueFromNotes(state)} onClick={onContinue} />
          {importOnly ? (
            <button className="lb-btn g" type="button" disabled={busy} onClick={onStartEmpty}>
              {t('firstRun.startEmptyInstead')}
            </button>
          ) : null}
          <BackButton onBack={onBack} />
        </>
      }
    >
      <fieldset className="lb-fs">
        <legend className="lb-vh">{t('firstRun.whatToImport')}</legend>
        <div className="lb-opt">
          {importOnly ? null : (
            <SourceOption
              icon="plus"
              title={t('firstRun.startEmpty')}
              hint={t('firstRun.startEmptyHint')}
              checked={state.source === 'empty'}
              onSelect={() => onSourceChange('empty')}
            />
          )}
          {SOURCES.map((id) => (
            <SourceOption
              key={id}
              icon={sourceCopy(id).icon}
              title={sourceCopy(id).option}
              hint={sourceCopy(id).hint}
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
  const t = useT();
  if (state.source === 'empty') return null;
  const source = sourceCopy(state.source);
  return (
    <ScreenFrame
      screen="source"
      title={source.title}
      error={error}
      footer={
        <>
          <ContinueButton
            disabled={busy}
            label={busy ? t('firstRun.startingImport') : t('firstRun.continue')}
            onClick={onContinue}
          />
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
          {t('firstRun.change')}
        </button>
      </div>
      <p className="lb-lbl">{t('firstRun.sourceCopyNote')}</p>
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
  const t = useT();
  const started = state.aiChoice === 'download' && state.modelID === model?.id;
  const ready = Boolean(model?.installed) || started;
  return (
    <ScreenFrame
      screen="ai"
      title={t('firstRun.aiTitle')}
      lead={t('firstRun.aiLead')}
      error={error}
      footer={
        <>
          {model && !ready ? (
            <button className="lb-btn p" type="button" disabled={busy} onClick={onDownload}>
              <Icon name="download" small />
              {busy ? t('firstRun.startingDownload') : t('firstRun.downloadContinue')}
            </button>
          ) : null}
          {ready ? (
            <ContinueButton disabled={busy} onClick={onSkip} />
          ) : (
            <button className={`lb-btn${model ? '' : ' p'}`} type="button" disabled={busy} onClick={onSkip}>
              {t('firstRun.skipForNow')}
            </button>
          )}
          <BackButton disabled={busy} onBack={onBack} />
        </>
      }
    >
      <table className="lb-spec">
        <caption className="lb-vh">{t('firstRun.thisComputer')}</caption>
        <tbody>
          <tr>
            <th scope="row">{t('firstRun.memory')}</th>
            <td>{machine ? memoryLabel(machine.ramGB) : t('firstRun.checking')}</td>
          </tr>
          <tr>
            <th scope="row">{t('firstRun.graphics')}</th>
            <td>{machine ? graphicsLabel(machine.vramGB) : t('firstRun.checking')}</td>
          </tr>
        </tbody>
      </table>
      <div className="lb-rec" aria-live="polite">
        <p className="lb-lbl">{t('firstRun.bestForMachine')}</p>
        {model ? (
          <>
            <p className="lb-mono m-0">{model.id}</p>
            <p className="lb-lbl">{modelNote(model, started)}</p>
          </>
        ) : (
          <p className="lb-lbl">{loading ? t('firstRun.checkingModel') : t('firstRun.noModelPicked')}</p>
        )}
      </div>
    </ScreenFrame>
  );
}

function modelNote(model: NonNullable<RecommendedModel>, started: boolean): string {
  if (model.installed) return t('firstRun.modelInstalled');
  if (started) return t('firstRun.modelDownloading');
  if (model.weightGB > 0) return t('firstRun.modelDownloadSize', {size: model.weightGB.toFixed(1)});
  return t('firstRun.modelBackground');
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
  const t = useT();
  return (
    <ScreenFrame
      screen="appearance"
      title={t('firstRun.appearanceTitle')}
      lead={t('firstRun.appearanceLead')}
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
            <legend className="lb-lbl">{t('firstRun.theme')}</legend>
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
                  <b>{t('firstRun.lightPaper')}</b>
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
                  <b>{t('firstRun.darkDesk')}</b>
                </span>
              </label>
            </div>
          </fieldset>
          <div className="lb-field">
            <p className="lb-lbl">{t('firstRun.textSize')}</p>
            <TextSizeChoice name="setup-text-size" value={textSize} onChange={onTextSizeChange} />
          </div>
        </div>
        {/* A sample of note text at the chosen size; decoration for a screen reader. */}
        <div className="lb-pv" data-testid="text-size-preview" data-text-size={textSize} aria-hidden="true">
          <b>{t('firstRun.previewTitle')}</b>
          <p>{t('firstRun.previewLine1')}</p>
          <p>{t('firstRun.previewLine2')}</p>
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
  const t = useT();
  const model = state.modelID && state.aiChoice !== 'skip' && state.aiChoice !== 'pending';
  return (
    <ScreenFrame
      screen="ready"
      title={t('firstRun.readyTitle')}
      lead={t('firstRun.readyLead')}
      error={error}
      footer={
        <>
          <ContinueButton
            disabled={busy}
            label={busy ? t('firstRun.opening') : t('firstRun.openWorkspaceButton')}
            onClick={onOpen}
          />
          <BackButton disabled={busy} onBack={onBack} />
        </>
      }
    >
      <div className="lb-sum">
        <SummaryRow
          icon="folder"
          label={t('firstRun.summaryWorkspace')}
          change={state.workspaceCreated || state.entry === 'import' ? undefined : () => onGoTo('workspace')}
          changeLabel={t('firstRun.changeWorkspace')}
        >
          {workspaceNameOrDefault(state)}
        </SummaryRow>
        <SummaryRow
          icon="note"
          label={t('firstRun.summaryNotes')}
          change={() => onGoTo('notes')}
          changeLabel={t('firstRun.changeNotes')}
        >
          {notesSummary(state)}
        </SummaryRow>
        <SummaryRow
          icon="ai"
          label={t('firstRun.summaryAi')}
          change={() => onGoTo('ai')}
          changeLabel={t('firstRun.changeAi')}
        >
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
          label={t('firstRun.summaryAppearance')}
          change={() => onGoTo('appearance')}
          changeLabel={t('firstRun.changeAppearance')}
        >
          {t('firstRun.appearanceSummary', {
            theme: themeName(theme),
            size: t(
              textSize === 'small'
                ? 'firstRun.sizeSmall'
                : textSize === 'large'
                  ? 'firstRun.sizeLarge'
                  : 'firstRun.sizeMedium',
            ),
          })}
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
  const t = useT();
  return (
    <div className="lb-sumr">
      <Icon name={icon} />
      <div>
        <b>{label}</b>
        {children}
      </div>
      {change ? (
        <button className="lb-ln" type="button" aria-label={changeLabel} onClick={change}>
          {t('firstRun.change')}
        </button>
      ) : null}
    </div>
  );
}
