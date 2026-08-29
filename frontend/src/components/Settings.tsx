import {Fragment, useEffect, useRef, useState, type ReactNode} from 'react';
import {
  CancelModelPull,
  GetChatPreprompt,
  ListDownloadableModels,
  LogFilePath,
  RemoveModel,
  SelectedChatModel,
  SetChatPreprompt,
  StartModelPull,
} from '../../wailsjs/go/main/App';
import {CHAT_MODEL_EVENT, CHAT_MODEL_INSTALL_EVENT} from '../lib/chatModel';
import {onWailsEvent} from '../lib/wailsEvents';
import {
  backendRow,
  installedModelList,
  modelConfirmStrip,
  modelDownloadButton,
  modelDownloadButtonPrimary,
  modelDownloadFlag,
  modelDownloadID,
  modelDownloadMeta,
  modelDownloadName,
  modelDownloadSummary,
  modelFitBadge,
  modelFilterInput,
  modelFilterRow,
  modelGroupLabel,
  modelListMoreButton,
  modelListMoreButtonQuiet,
  modelListScroll,
  modelProgressFill,
  modelProgressRow,
  modelProgressTrack,
  modelRow,
  modelRowAction,
  settingDesc,
  settingHint,
  settingLabel,
  settingRow,
  settingRowText,
  settingRowVertical,
  settingTextarea,
  settingValue,
  settingsActionButton,
  settingsAlert,
  settingsCard,
  settingsCardHeader,
  settingsCardHeaderQuiet,
  settingsDangerButton,
  settingsHeader,
  settingsHeaderLead,
  settingsHeaderTitle,
  settingsInlineButton,
  settingsWarningButton,
  settingsNav,
  settingsNavItem,
  settingsNavItemActive,
  settingsNavItemIdle,
  settingsPage,
  settingsPageContent,
  settingsSectionTitle,
  statusDotMissing,
  statusDotOnline,
  statusDotStandby,
} from './classes';
import type {Theme} from './types';

type SettingsSection = 'personalization' | 'workspace' | 'sync' | 'integrations' | 'ai' | 'account';

type DownloadableModel = {
  id: string;
  installed: boolean;
  compatible: boolean;
  recommended: boolean;
  embed: boolean;
  weightGB: number;
  summary: string;
};

type PullPayload = {
  model?: string;
  status?: string;
  completed?: number;
  total?: number;
};

type PullProgress = {
  model: string;
  percent: number;
  status: string;
};

const NAV: {id: SettingsSection; label: string}[] = [
  {id: 'personalization', label: 'Personalization'},
  {id: 'workspace', label: 'Workspace'},
  {id: 'sync', label: 'Sync'},
  {id: 'integrations', label: 'Integrations'},
  {id: 'ai', label: 'AI and Chat'},
  {id: 'account', label: 'Account'},
];

function normalizeModel(raw: unknown): DownloadableModel | null {
  if (!raw || typeof raw !== 'object') return null;
  const rec = raw as Record<string, unknown>;
  const id = String(rec.id ?? rec.ID ?? '');
  if (!id) return null;
  return {
    id,
    installed: Boolean(rec.installed ?? rec.Installed ?? false),
    compatible: Boolean(rec.compatible ?? rec.Compatible ?? false),
    recommended: Boolean(rec.recommended ?? rec.Recommended ?? false),
    embed: Boolean(rec.embed ?? rec.Embed ?? false),
    weightGB: Number(rec.weightGB ?? rec.WeightGB ?? 0),
    summary: String(rec.summary ?? rec.Summary ?? ''),
  };
}

function safeCall<T>(fn: unknown, fallback: T): Promise<T> {
  if (typeof fn !== 'function') return Promise.resolve(fallback);
  try {
    return Promise.resolve((fn as () => T | Promise<T>)()).catch(() => fallback);
  } catch {
    return Promise.resolve(fallback);
  }
}

// The save handler accepts either modifier, so the label must not promise the
// wrong key on the platform it is running on.
const saveShortcut = typeof navigator !== 'undefined' && /Mac|iPhone|iPad/.test(navigator.platform) ? 'Cmd+S' : 'Ctrl+S';

function formatSize(gb: number): string {
  if (!Number.isFinite(gb) || gb <= 0) return '';
  return `${gb.toFixed(1)} GB`;
}

function groupForDownload(models: DownloadableModel[]) {
  const groups = [
    {label: 'Also fits this machine', items: models.filter((model) => model.compatible && !model.embed)},
    {label: 'May not fit', items: models.filter((model) => !model.compatible && !model.embed)},
    {label: 'Note indexing', items: models.filter((model) => model.embed)},
  ];
  return groups.filter((group) => group.items.length > 0);
}

function ModelGroup({label, children, sticky = false}: {label: string; children: ReactNode; sticky?: boolean}) {
  return (
    <div>
      {/* Inside the scroll well the label sticks, so a group that starts above
          the fold still says what you are looking at. */}
      <p className={sticky ? `${modelGroupLabel} sticky top-0 z-10` : modelGroupLabel}>{label}</p>
      <div className="flex flex-col" role="list" aria-label={label}>{children}</div>
    </div>
  );
}

function CatalogDownloadRow({
  model,
  pulling,
  progress,
  confirmId,
  onDownload,
  onCancelConfirm,
  onCancelDownload,
  primary,
  stopping,
}: {
  model: DownloadableModel;
  pulling: string;
  progress: PullProgress | null;
  confirmId: string;
  onDownload: (id: string) => void;
  onCancelConfirm: () => void;
  onCancelDownload: () => void;
  primary: boolean;
  stopping: boolean;
}) {
  const busy = pulling === model.id;
  const unfit = !model.compatible && !model.embed;
  const awaitingConfirm = unfit && confirmId === model.id;
  const label = unfit ? `Install ${model.id} (may not fit this machine)` : `Install ${model.id}`;
  const percent = busy && progress ? progress.percent : -1;
  // The group label already says whether a model fits or is recommended, so the
  // status column only carries what changes: download progress.
  const flag = busy ? (percent >= 0 ? `${percent}%` : progress?.status || 'Starting…') : '';
  return (
    <>
      <div className={modelRow} role="listitem">
        <span className={modelDownloadName}>
          <span className={modelDownloadID}>{model.id}</span>
          <span className={modelDownloadSummary}>{model.summary}</span>
        </span>
        <span className={modelDownloadMeta}>{formatSize(model.weightGB)}</span>
        <span className={modelRowAction}>
          {busy ? (
            <>
              <span className="text-[0.6875rem] tabular-nums text-[var(--text-secondary)]" aria-live="polite">{flag}</span>
              <button
                className={settingsInlineButton}
                type="button"
                aria-label={`Stop downloading ${model.id}`}
                onClick={onCancelDownload}
              >
                {stopping ? 'Stopping…' : 'Stop'}
              </button>
            </>
          ) : (
            <button
              className={primary ? modelDownloadButtonPrimary : modelDownloadButton}
              type="button"
              aria-label={label}
              disabled={pulling !== ''}
              title={pulling !== '' ? 'Another download is running' : label}
              onClick={() => { onDownload(model.id); }}
            >
              <DownloadIcon />
              Install
            </button>
          )}
        </span>
      </div>
      {busy ? (
        <div className={modelProgressRow}>
          <div
            className={modelProgressTrack}
            role="progressbar"
            aria-label={`Downloading ${model.id}`}
            aria-valuemin={0}
            aria-valuemax={100}
            aria-valuenow={percent >= 0 ? percent : undefined}
          >
            <div
              className={percent >= 0 ? modelProgressFill : `${modelProgressFill} progress-indeterminate`}
              style={percent >= 0 ? {width: `${percent}%`} : undefined}
            />
          </div>
        </div>
      ) : null}
      {awaitingConfirm ? (
        <div className={modelConfirmStrip}>
          <span>{model.id} is larger than this machine comfortably runs. Installing is allowed; it takes the disk space either way and does not change what chat uses.</span>
          <span className="flex gap-2">
            <button
              className={settingsWarningButton}
              type="button"
              aria-label={`Confirm install ${model.id}`}
              onClick={() => { onDownload(model.id); }}
            >
              Install anyway
            </button>
            <button
              className={settingsInlineButton}
              type="button"
              aria-label={`Cancel install ${model.id}`}
              autoFocus
              onClick={onCancelConfirm}
            >
              Cancel
            </button>
          </span>
        </div>
      ) : null}
    </>
  );
}

function DownloadIcon() {
  return (
    <svg aria-hidden="true" className="h-3.5 w-3.5" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round">
      <path d="M12 3v12" />
      <path d="m8 11 4 4 4-4" />
      <path d="M5 21h14" />
    </svg>
  );
}

function ChevronIcon({open}: {open: boolean}) {
  return (
    <svg
      aria-hidden="true"
      className={`h-3.5 w-3.5 shrink-0 transition-transform ${open ? 'rotate-180' : ''}`}
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="1.8"
      strokeLinecap="round"
      strokeLinejoin="round"
    >
      <path d="m6 9 6 6 6-6" />
    </svg>
  );
}

type SettingsProps = {
  ollamaReady?: boolean;
  theme?: Theme;
  workspaceLabel?: string;
  onToggleTheme?: () => void;
};

export function Settings({
  ollamaReady = false,
  theme = 'dark',
  workspaceLabel = 'No workspace open',
  onToggleTheme,
}: SettingsProps) {
  const [section, setSection] = useState<SettingsSection>('personalization');
  const [models, setModels] = useState<DownloadableModel[]>([]);
  const [activeModel, setActiveModel] = useState('');
  const [moreOpen, setMoreOpen] = useState(false);
  const [filter, setFilter] = useState('');
  const [catalogError, setCatalogError] = useState(false);
  const [confirmId, setConfirmId] = useState('');
  const [pulling, setPulling] = useState('');
  const [pullJob, setPullJob] = useState('');
  const [stopRequested, setStopRequested] = useState(false);
  const stopRequestedRef = useRef(false);
  const moreRef = useRef<HTMLDivElement>(null);
  const downloadRef = useRef<HTMLButtonElement>(null);

  const [removeId, setRemoveId] = useState('');
  const [progress, setProgress] = useState<PullProgress | null>(null);
  const [errorText, setErrorText] = useState('');
  const [failedId, setFailedId] = useState('');
  const [prepromptError, setPrepromptError] = useState('');
  const [preprompt, setPreprompt] = useState('');
  const [savedPreprompt, setSavedPreprompt] = useState('');
  const [prepromptSaved, setPrepromptSaved] = useState(false);
  const [prepromptOpened, setPrepromptOpened] = useState(false);
  const [logPath, setLogPath] = useState('');

  async function loadModels() {
    if (typeof ListDownloadableModels !== 'function') {
      setCatalogError(true);
      setModels([]);
    } else {
      try {
        const raw = await ListDownloadableModels();
        const next = (raw ?? []).map(normalizeModel).filter((model): model is DownloadableModel => model !== null);
        setModels(next);
        setCatalogError(false);
      } catch {
        setModels([]);
        setCatalogError(true);
      }
    }
    try {
      setActiveModel(String(await safeCall(SelectedChatModel, '') ?? ''));
    } catch {
      setActiveModel('');
    }
  }

  useEffect(() => {
    void safeCall(LogFilePath, '').then(setLogPath);
  }, []);

  useEffect(() => {
    if (section !== 'ai') return;
    void loadModels();
    void safeCall(GetChatPreprompt, '').then((value) => {
      setPreprompt(value);
      setSavedPreprompt(value);
    });
  }, [section]);

  useEffect(() => {
    // Land on the section that owns the download, then put the cursor on it.
    function onInstallRequest() {
      setSection('ai');
      window.setTimeout(() => downloadRef.current?.focus(), 0);
    }
    window.addEventListener(CHAT_MODEL_INSTALL_EVENT, onInstallRequest);
    return () => window.removeEventListener(CHAT_MODEL_INSTALL_EVENT, onInstallRequest);
  }, []);

  useEffect(() => {
    function onChatModelChange(event: Event) {
      const id = String((event as CustomEvent<string>).detail ?? '');
      if (id) setActiveModel(id);
    }
    window.addEventListener(CHAT_MODEL_EVENT, onChatModelChange);
    return () => window.removeEventListener(CHAT_MODEL_EVENT, onChatModelChange);
  }, []);

  useEffect(() => {
    stopRequestedRef.current = stopRequested;
  }, [stopRequested]);

  useEffect(() => {
    if (!prepromptSaved) return;
    const timer = window.setTimeout(() => setPrepromptSaved(false), 2000);
    return () => window.clearTimeout(timer);
  }, [prepromptSaved]);

  useEffect(() => {
    if (!confirmId && !removeId) return;
    function onKeyDown(event: KeyboardEvent) {
      if (event.key !== 'Escape') return;
      setConfirmId('');
      setRemoveId('');
    }
    window.addEventListener('keydown', onKeyDown);
    return () => window.removeEventListener('keydown', onKeyDown);
  }, [confirmId, removeId]);

  useEffect(() => {
    const unsubscribe = onWailsEvent<PullPayload>('model:pull', (payload) => {
      const model = String(payload?.model ?? '');
      const status = String(payload?.status ?? '');
      if (!model) return;
      if (status === 'done' || status === 'canceled') {
        setPulling('');
        setPullJob('');
        setProgress(null);
        void loadModels();
        return;
      }
      if (status === 'error') {
        setPulling('');
        setPullJob('');
        setProgress(null);
        setFailedId(model);
        // The pull event does not say why it failed, so the copy must not guess.
        setErrorText(`Could not finish downloading ${model}.`);
        return;
      }
      const completed = Number(payload?.completed ?? 0);
      const total = Number(payload?.total ?? 0);
      setProgress({
        model,
        percent: total > 0 ? Math.round((completed / total) * 100) : -1,
        status: status || 'Starting…',
      });
    });
    return unsubscribe;
  }, []);

  const installed = models.filter((model) => model.installed);
  const activeInstalled = installed.some((model) => model.id === activeModel);
  const activeEntry = models.find((model) => model.id === activeModel);
  const activeMissing = Boolean(activeModel) && models.length > 0 && !activeInstalled;
  const activeUnfit = Boolean(activeEntry && !activeEntry.compatible && !activeEntry.embed);
  const activePulling = Boolean(activeModel) && pulling === activeModel;
  const activePercent = activePulling && progress ? progress.percent : -1;
  const prepromptLong = preprompt.trim().split(/\s+/).filter(Boolean).length > 300;
  // A blank pre-prompt is optional work; it stays folded away until the user
  // asks for it, or until they already have one saved.
  const prepromptOpen = prepromptOpened || savedPreprompt.trim() !== '';
  const downloadable = models.filter((model) => !model.installed);
  const recommended = downloadable.filter((model) => model.recommended && !model.embed && model.id !== activeModel);
  // The active model already has its own row and download, so it never appears
  // a second time in the catalog.
  const extra = downloadable.filter((model) => (!model.recommended || model.embed) && model.id !== activeModel);
  // Nothing installed and no separate recommendation: this card is a disclosure,
  // not a library, so it should not look like a peer of the one with the action.
  const libraryEmpty = installed.length === 0 && recommended.length === 0;
  const query = filter.trim().toLowerCase();
  const matchedExtra = query
    ? extra.filter((model) => `${model.id} ${model.summary}`.toLowerCase().includes(query))
    : extra;

  // skipConfirm is for call sites that already state the size risk in the same
  // sentence as the button, so a second click would only add friction.
  async function download(id: string, skipConfirm = false) {
    const model = models.find((item) => item.id === id);
    if (!skipConfirm && model && !model.compatible && !model.embed && confirmId !== id) {
      setConfirmId(id);
      return;
    }
    if (pulling) return;
    setConfirmId('');
    setErrorText('');
    setFailedId('');
    setStopRequested(false);
    setPulling(id);
    setProgress({model: id, percent: -1, status: 'Starting…'});
    try {
      const job = String((await StartModelPull(id)) ?? '');
      setPullJob(job);
      if (stopRequestedRef.current) void cancelDownload(job);
    } catch (err) {
      setPulling('');
      setProgress(null);
      setFailedId(id);
      setErrorText(err instanceof Error ? err.message : 'Could not start download.');
    }
  }

  async function cancelDownload(jobID = pullJob) {
    setStopRequested(true);
    if (!jobID) {
      // The job id only exists once StartModelPull resolves, which is the same
      // window that boots the runtime. Remember the intent and act on it then.
      return;
    }
    try {
      await CancelModelPull(jobID);
    } catch {
      setErrorText('Could not stop the download.');
    }
  }

  async function remove(id: string) {
    setRemoveId('');
    setErrorText('');
    try {
      await RemoveModel(id);
      await loadModels();
    } catch (err) {
      setErrorText(err instanceof Error ? err.message : `Could not remove ${id}.`);
    }
  }

  // Rendered in whichever card owns the control that failed, so the message is
  // never a card away from the button the user pressed.
  function PullAlert() {
    return (
      <div className={settingsAlert} role="alert">
        <span>{errorText}</span>
        <span className="flex gap-2">
          {failedId ? (
            <button className={settingsInlineButton} type="button" onClick={() => { void download(failedId, true); }}>
              Try again
            </button>
          ) : null}
          <button className={settingsInlineButton} type="button" onClick={() => { setErrorText(''); setFailedId(''); }}>
            Dismiss
          </button>
        </span>
      </div>
    );
  }

  async function savePreprompt() {
    try {
      await SetChatPreprompt(preprompt);
      setPrepromptSaved(true);
      setPrepromptError('');
      setSavedPreprompt(preprompt);
    } catch (err) {
      setPrepromptError(err instanceof Error ? err.message : 'Could not save pre-prompt.');
    }
  }

  return (
    <section className={settingsPage} aria-label="Settings" data-testid="settings-page">
      <div className={settingsPageContent}>
        <header className={settingsHeader}>
          <h2 className={settingsHeaderTitle}>Settings</h2>
          <p className={settingsHeaderLead}>Preferences, workspace, sync, integrations, AI, and account controls.</p>
        </header>

        <div>
          <nav className={settingsNav} aria-label="Settings sections">
            {NAV.map((item) => (
              <button
                className={`${settingsNavItem} ${section === item.id ? settingsNavItemActive : settingsNavItemIdle}`}
                type="button"
                key={item.id}
                aria-current={section === item.id ? 'page' : undefined}
                onClick={() => setSection(item.id)}
              >
                {item.label}
              </button>
            ))}
          </nav>

          {section === 'personalization' ? (
            <section aria-labelledby="settings-personalization">
              <h3 className={settingsSectionTitle} id="settings-personalization">Personalization</h3>
              <div className={settingsCard}>
                <h4 className={settingsCardHeader}>Basics</h4>
                <div className={settingRow}>
                  <div className="flex flex-col gap-0.5">
                    <span className={settingLabel}>Theme</span>
                    <span className={settingDesc}>
                      Switch between dark desk and light paper. Now {theme === 'dark' ? 'dark desk' : 'light paper'}.
                    </span>
                  </div>
                  <button className={settingsActionButton} type="button" onClick={onToggleTheme}>
                    Toggle theme
                  </button>
                </div>
              </div>
            </section>
          ) : null}

          {section === 'workspace' ? (
            <section aria-labelledby="settings-workspace">
              <h3 className={settingsSectionTitle} id="settings-workspace">Workspace</h3>
              <div className={settingsCard}>
                <h4 className={settingsCardHeader}>Storage</h4>
                <div className={settingRow}>
                  <div className={settingRowText}>
                    <span className={settingLabel}>Current workspace</span>
                    <span className={`${settingDesc} font-mono`}>{workspaceLabel}</span>
                  </div>
                </div>
                <div className={settingRow}>
                  <div className={settingRowText}>
                    <span className={settingLabel}>Logs</span>
                    <span className={`${settingDesc} font-mono`}>{logPath || 'Not available'}</span>
                  </div>
                </div>
              </div>
            </section>
          ) : null}

          {section === 'sync' ? (
            <ComingSoon title="Sync" copy="Device sync is not in this build." />
          ) : null}

          {section === 'integrations' ? (
            <ComingSoon title="Integrations" copy="Notion, Drive, and bidirectional Obsidian sync are not in this build. Import stays in the sidebar." />
          ) : null}

          {section === 'ai' ? (
            <section aria-labelledby="settings-ai">
              <h3 className={settingsSectionTitle} id="settings-ai">AI and Chat</h3>

              <div className={settingsCard}>
                <h4 className={settingsCardHeader}>Active Model</h4>
                <p className={settingHint}>
                  {activeMissing
                    ? 'The local AI behind chat and summaries. Download it to start chat.'
                    : 'The local AI behind chat and summaries. Change which one from the model name at the top right of the window.'}
                </p>
                <div className={modelRow}>
                  <span className={modelDownloadName}>
                    <span className="flex min-w-0 items-center gap-2">
                      <span className={modelDownloadID}>{activeModel || 'Not selected'}</span>
                      {/* The fit verdict is a stamp, not the fourth clause of a
                          sentence that truncates before anyone reaches it. */}
                      {activeEntry ? (
                        <span className={modelFitBadge}>
                          {activeEntry.recommended ? 'Best for this machine' : 'Not the best for this machine'}
                        </span>
                      ) : null}
                    </span>
                    {activeModel && models.length > 0 ? (
                      <span className={`${modelDownloadSummary} flex items-center gap-1.5`}>
                        {/* Same amber mark the titlebar uses, so the two surfaces
                            teach one legend instead of two. */}
                        {activeMissing ? <span className={statusDotMissing} aria-hidden="true" /> : null}
                        <span className="truncate">
                          {[
                            activeEntry?.summary,
                            formatSize(activeEntry?.weightGB ?? 0),
                            activeInstalled
                              ? 'On this machine'
                              : activeUnfit
                                ? 'Not on this machine yet, and larger than it fits'
                                : 'Not on this machine yet',
                          ].filter(Boolean).join(' · ')}
                        </span>
                      </span>
                    ) : null}
                  </span>
                  <span className={modelRowAction}>
                    {activePulling ? (
                      <>
                        <span className="text-[0.6875rem] tabular-nums text-[var(--text-secondary)]" aria-live="polite">
                          {activePercent >= 0 ? `${activePercent}%` : progress?.status || 'Starting…'}
                        </span>
                        <button
                          className={settingsInlineButton}
                          type="button"
                          aria-label={`Stop downloading ${activeModel}`}
                          onClick={() => { void cancelDownload(); }}
                        >
                          {stopRequested ? 'Stopping…' : 'Stop'}
                        </button>
                      </>
                    ) : activeMissing ? (
                      <button
                        className={modelDownloadButtonPrimary}
                        type="button"
                        ref={downloadRef}
                        aria-label={`Download ${activeModel} for chat`}
                        disabled={pulling !== ''}
                        onClick={() => { void download(activeModel); }}
                      >
                        <DownloadIcon />
                        Download
                      </button>
                    ) : null}
                  </span>
                </div>
                {errorText && failedId === activeModel ? <PullAlert /> : null}
                {activePulling ? (
                  <div className={modelProgressRow}>
                    <div
                      className={modelProgressTrack}
                      role="progressbar"
                      aria-label={`Downloading ${activeModel}`}
                      aria-valuemin={0}
                      aria-valuemax={100}
                      aria-valuenow={activePercent >= 0 ? activePercent : undefined}
                    >
                      <div
                        className={activePercent >= 0 ? modelProgressFill : `${modelProgressFill} progress-indeterminate`}
                        style={activePercent >= 0 ? {width: `${activePercent}%`} : undefined}
                      />
                    </div>
                  </div>
                ) : null}
                {activeMissing && confirmId === activeModel ? (
                  <div className={modelConfirmStrip}>
                    <span>{activeModel} is larger than this machine comfortably runs. Downloading is allowed, but chat may be slow.</span>
                    <span className="flex gap-2">
                      <button
                        className={settingsWarningButton}
                        type="button"
                        aria-label={`Confirm download ${activeModel}`}
                        onClick={() => { void download(activeModel, true); }}
                      >
                        Download anyway
                      </button>
                      <button
                        className={settingsInlineButton}
                        type="button"
                        aria-label={`Cancel download ${activeModel}`}
                        autoFocus
                        onClick={() => setConfirmId('')}
                      >
                        Cancel
                      </button>
                    </span>
                  </div>
                ) : null}
                <div className={backendRow}>
                  <span className={ollamaReady ? statusDotOnline : statusDotStandby} aria-hidden="true" />
                  <span className={settingDesc}>
                    {ollamaReady
                      ? 'Local AI is running on this machine. Nothing leaves it.'
                      : 'Local AI is on standby and starts on its own with the first download.'}
                  </span>
                </div>
              </div>

              <div className={settingsCard}>
                <h4 className={libraryEmpty ? settingsCardHeaderQuiet : settingsCardHeader}>Models</h4>
                {/* On a first run this card has no rows: the hardware pick lives in
                    Active Model and nothing is installed. A defensive paragraph
                    there would out-weigh the one button that starts chat. */}
                <p className={settingHint}>
                  {activeMissing
                    ? 'Extra models you can keep on this machine. They do not start chat.'
                    : 'Bigger models answer better, smaller ones run faster. Installing keeps a model here without changing what chat uses.'}
                </p>
                {pulling ? (
                  <p className={settingHint} role="status">Downloading {pulling}. Other installs wait their turn.</p>
                ) : null}
                {errorText && failedId !== activeModel ? <PullAlert /> : null}
                {catalogError ? (
                  <div className={settingsAlert} role="alert">
                    <span>Could not load the model catalog.</span>
                    <button className={settingsInlineButton} type="button" onClick={() => { void loadModels(); }}>Try again</button>
                  </div>
                ) : models.length === 0 ? (
                  <p className={`${settingDesc} px-4 pb-4`}>No catalog models.</p>
                ) : (
                  <>
                    {installed.length > 0 ? (
                      <ModelGroup label="On this machine">
                        <div className={installedModelList} role="list" aria-label="Installed models">
                          {installed.map((model) => (
                            <Fragment key={model.id}>
                              <div className={modelRow} role="listitem">
                                <span className={modelDownloadName}>
                                  <span className={modelDownloadID}>{model.id}</span>
                                  <span className={modelDownloadSummary}>{model.summary}</span>
                                </span>
                                <span className={modelDownloadMeta}>{formatSize(model.weightGB)}</span>
                                <span className={modelDownloadFlag}>
                                  {!model.embed && model.id === activeModel ? 'Active' : ''}
                                </span>
                                <span className={modelRowAction}>
                                  <button
                                    className={settingsInlineButton}
                                    type="button"
                                    aria-label={`Remove ${model.id}`}
                                    onClick={() => setRemoveId(model.id)}
                                  >
                                    Remove
                                  </button>
                                </span>
                              </div>
                              {removeId === model.id ? (
                                <div className={modelConfirmStrip}>
                                  <span>
                                    Remove {model.id} and free {formatSize(model.weightGB)} on this machine?
                                    {model.id === activeModel ? ' Chat will stop answering until a model is downloaded again.' : ''}
                                  </span>
                                  <span className="flex gap-2">
                                    <button
                                      className={settingsDangerButton}
                                      type="button"
                                      aria-label={`Confirm removing ${model.id}`}
                                      onClick={() => { void remove(model.id); }}
                                    >
                                      Remove
                                    </button>
                                    <button
                                      className={settingsInlineButton}
                                      type="button"
                                      aria-label={`Keep ${model.id}`}
                                      autoFocus
                                      onClick={() => setRemoveId('')}
                                    >
                                      Keep
                                    </button>
                                  </span>
                                </div>
                              ) : null}
                            </Fragment>
                          ))}
                        </div>
                      </ModelGroup>
                    ) : null}
                    {recommended.length > 0 ? (
                      <ModelGroup label="Best for this machine">

                        {recommended.map((model) => (
                          <CatalogDownloadRow
                            key={model.id}
                            model={model}
                            pulling={pulling}
                            progress={progress}
                            confirmId={confirmId}
                            onDownload={(id) => { void download(id); }}
                            onCancelConfirm={() => setConfirmId('')}
                            onCancelDownload={() => { void cancelDownload(); }}
                            stopping={stopRequested}
                            // The filled button means "this starts chat", which a
                            // library row never does.
                            primary={false}
                          />
                        ))}
                      </ModelGroup>
                    ) : null}
                    {downloadable.length === 0 ? (
                      <p className={`${settingDesc} border-t border-[var(--border)] px-4 py-4`}>Every catalog model is already downloaded.</p>
                    ) : null}
                    {extra.length > 0 ? (
                      <>
                        <div
                          className={modelListScroll}
                          id="more-models"
                          role="region"
                          aria-label="More models"
                          tabIndex={moreOpen ? -1 : undefined}
                          ref={moreRef}
                          hidden={!moreOpen}
                        >
                          {/* The warning belongs to the whole disclosed list, not to a
                              filter that only appears once the list is long. */}
                          {activeMissing ? (
                            <p className={`${settingDesc} sticky top-0 z-30 m-0 flex items-center gap-1.5 border-b border-[var(--border)] bg-[var(--surface)] px-4 py-2`}>
                              <span className={statusDotMissing} aria-hidden="true" />
                              {`Chat still needs ${activeModel}. These stay on the machine only.`}
                            </p>
                          ) : null}
                          {extra.length > 6 ? (
                            <div className={`${modelFilterRow} sticky top-0 z-20 bg-[var(--surface)]`}>
                              <input
                                className={modelFilterInput}
                                type="search"
                                value={filter}
                                aria-label="Filter other models"
                                placeholder="Filter other models, for example qwen or llama"
                                onChange={(event) => setFilter(event.target.value)}
                              />
                            </div>
                          ) : null}
                          {matchedExtra.length === 0 ? (
                            <p className={`${settingDesc} px-4 py-4`}>No models match that filter.</p>
                          ) : (
                            groupForDownload(matchedExtra).map((group) => (
                              <ModelGroup key={group.label} label={group.label} sticky>
                                {group.items.map((model) => (
                                  <CatalogDownloadRow
                                    key={model.id}
                                    model={model}
                                    pulling={pulling}
                                    progress={progress}
                                    confirmId={confirmId}
                                    onDownload={(id) => { void download(id); }}
                                    onCancelConfirm={() => setConfirmId('')}
                                    onCancelDownload={() => { void cancelDownload(); }}
                                    stopping={stopRequested}
                                    primary={false}
                                  />
                                ))}
                              </ModelGroup>
                            ))
                          )}
                        </div>
                        <button
                          className={libraryEmpty && activeMissing ? modelListMoreButtonQuiet : modelListMoreButton}
                          type="button"
                          aria-expanded={moreOpen}
                          aria-controls="more-models"
                          onClick={() => {
                            setMoreOpen((open) => {
                              // The region sits above this control, so opening it
                              // without moving focus would skip the whole list.
                              if (!open) window.setTimeout(() => moreRef.current?.focus(), 0);
                              return !open;
                            });
                          }}
                        >
                          <ChevronIcon open={moreOpen} />
                          {moreOpen ? `Hide other models (${extra.length})` : `More models (${extra.length})`}
                        </button>
                      </>
                    ) : null}
                  </>
                )}
              </div>

              <div className={settingsCard}>
                <h4 className={prepromptOpen ? settingsCardHeader : settingsCardHeaderQuiet}>Chat Pre-Prompt</h4>
                <p className={settingHint}>
                  A standing instruction for how chat should answer. Applies to chat only, not to summaries, flashcards, or quizzes.
                </p>
                {prepromptError ? <p className={settingsAlert} role="alert">{prepromptError}</p> : null}
                {prepromptOpen ? (
                <div className={settingRowVertical}>
                  <textarea
                    className={settingTextarea}
                    value={preprompt}
                    aria-label="Chat pre-prompt"
                    placeholder="How chat should sound on this desk"
                    onChange={(event) => {
                      setPreprompt(event.target.value);
                      setPrepromptSaved(false);
                    }}
                    onKeyDown={(event) => {
                      if (event.key === 's' && (event.metaKey || event.ctrlKey)) {
                        event.preventDefault();
                        void savePreprompt();
                      }
                    }}
                  />
                  <div className="flex flex-wrap items-center gap-2">
                    {prepromptLong ? (
                      <span className={`${settingDesc} flex-1`} role="status">
                        Long pre-prompts crowd out the note on small models. Under 300 words keeps room to answer.
                      </span>
                    ) : (
                      <span className="flex-1" />
                    )}
                    {preprompt !== savedPreprompt || prepromptSaved ? (
                      <button
                        className={settingsActionButton}
                        type="button"
                        aria-live="polite"
                        title={saveShortcut}
                        onClick={() => { void savePreprompt(); }}
                      >
                        {prepromptSaved ? 'Saved' : `Save (${saveShortcut})`}
                      </button>
                    ) : null}
                    {preprompt !== savedPreprompt ? (
                      <button
                        className={settingsActionButton}
                        type="button"
                        onClick={() => {
                          setPreprompt(savedPreprompt);
                          setPrepromptSaved(false);
                        }}
                      >
                        Revert
                      </button>
                    ) : null}
                    {savedPreprompt.trim() === '' && preprompt.trim() === '' ? (
                      <button className={settingsActionButton} type="button" onClick={() => setPrepromptOpened(false)}>
                        Not now
                      </button>
                    ) : null}
                  </div>
                </div>
                ) : (
                  <div className={settingRow}>
                    <span className={settingDesc}>Chat answers in its own voice until you set one.</span>
                    <button className={settingsActionButton} type="button" onClick={() => setPrepromptOpened(true)}>
                      Add a pre-prompt
                    </button>
                  </div>
                )}

              </div>
            </section>
          ) : null}

          {section === 'account' ? (
            <ComingSoon title="Account" copy="Licensing and device activations are not in this build." />
          ) : null}
        </div>
      </div>
    </section>
  );
}

function ComingSoon({title, copy}: {title: string; copy: string}) {
  const id = `settings-${title.toLowerCase()}`;
  return (
    <section aria-labelledby={id}>
      <h3 className={settingsSectionTitle} id={id}>{title}</h3>
      <div className={settingsCard}>
        <h4 className={settingsCardHeader}>{title}</h4>
        <div className={settingRow}>
          <span className={settingDesc}>{copy}</span>
        </div>
      </div>
    </section>
  );
}
