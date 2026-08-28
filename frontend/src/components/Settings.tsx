import {useEffect, useState} from 'react';
import {
  GetChatPreprompt,
  ListDownloadableModels,
  LogFilePath,
  SelectedChatModel,
  SetChatPreprompt,
  StartModelPull,
} from '../../wailsjs/go/main/App';
import {onWailsEvent} from '../lib/wailsEvents';
import {
  backendRow,
  installedModelList,
  installedModelRow,
  modelDownloadGroup,
  modelDownloadFlag,
  modelDownloadIconButton,
  modelDownloadMeta,
  modelDownloadName,
  modelDownloadRow,
  modelListBrowse,
  modelListMoreButton,
  modelListScroll,
  settingDesc,
  settingHint,
  settingLabel,
  settingRow,
  settingRowVertical,
  settingTextarea,
  settingsActionButton,
  settingsCard,
  settingsCardHeader,
  settingsHeader,
  settingsHeaderLead,
  settingsHeaderTitle,
  settingsNav,
  settingsNavItem,
  settingsNavItemActive,
  settingsNavItemIdle,
  settingsPage,
  settingsPageContent,
  settingsSectionTitle,
  statusDotOffline,
  statusDotOnline,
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
};

type PullPayload = {
  model?: string;
  status?: string;
  completed?: number;
  total?: number;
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

function formatSize(gb: number): string {
  if (!Number.isFinite(gb) || gb <= 0) return '';
  return `${gb.toFixed(1)} GB`;
}

function groupForDownload(models: DownloadableModel[]) {
  const groups = [
    {label: 'Recommended', items: models.filter((model) => model.recommended && !model.embed)},
    {label: 'Fits this machine', items: models.filter((model) => model.compatible && !model.recommended && !model.embed)},
    {label: 'May not fit', items: models.filter((model) => !model.compatible && !model.embed)},
    {label: 'Embeddings', items: models.filter((model) => model.embed)},
  ];
  return groups.filter((group) => group.items.length > 0);
}

function CatalogDownloadRow({
  model,
  pulling,
  confirmId,
  onDownload,
}: {
  model: DownloadableModel;
  pulling: string;
  confirmId: string;
  onDownload: (id: string) => void;
}) {
  const busy = pulling === model.id;
  const unfit = !model.compatible && !model.embed;
  const awaitingConfirm = unfit && confirmId === model.id;
  const label = busy
    ? `Downloading ${model.id}`
    : awaitingConfirm
      ? `Confirm download ${model.id}`
      : unfit
        ? `Download ${model.id} (may not fit this machine)`
        : `Download ${model.id}`;
  const flag = awaitingConfirm
    ? 'Click again'
    : unfit
      ? 'May not fit'
      : model.recommended
        ? 'Recommended'
        : '';
  return (
    <div className={modelDownloadRow}>
      <span className={modelDownloadName}>{model.id}</span>
      <span className={modelDownloadMeta}>{formatSize(model.weightGB)}</span>
      <span className={modelDownloadFlag}>{flag}</span>
      <button
        className={modelDownloadIconButton}
        type="button"
        title={label}
        aria-label={label}
        aria-busy={busy}
        disabled={pulling !== ''}
        onClick={() => { onDownload(model.id); }}
      >
        <DownloadIcon />
      </button>
    </div>
  );
}

function DownloadIcon() {
  return (
    <svg aria-hidden="true" className="h-4 w-4" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round">
      <path d="M12 3v12" />
      <path d="m8 11 4 4 4-4" />
      <path d="M5 21h14" />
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
  const [confirmId, setConfirmId] = useState('');
  const [pulling, setPulling] = useState('');
  const [progressText, setProgressText] = useState('');
  const [errorText, setErrorText] = useState('');
  const [prepromptError, setPrepromptError] = useState('');
  const [preprompt, setPreprompt] = useState('');
  const [savedPreprompt, setSavedPreprompt] = useState('');
  const [prepromptSaved, setPrepromptSaved] = useState(false);
  const [logPath, setLogPath] = useState('');

  async function loadModels() {
    try {
      const raw = await safeCall(ListDownloadableModels, [] as unknown[]);
      const next = (raw ?? []).map(normalizeModel).filter((model): model is DownloadableModel => model !== null);
      setModels(next);
      setMoreOpen(!next.some((model) => model.installed && !model.embed));
    } catch {
      setModels([]);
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
    const unsubscribe = onWailsEvent<PullPayload>('model:pull', (payload) => {
      const model = String(payload?.model ?? '');
      const status = String(payload?.status ?? '');
      if (!model) return;
      if (status === 'done') {
        setPulling('');
        setProgressText('');
        void loadModels();
        return;
      }
      if (status === 'error') {
        setPulling('');
        setProgressText('');
        setErrorText(`Could not download ${model}.`);
        return;
      }
      const completed = Number(payload?.completed ?? 0);
      const total = Number(payload?.total ?? 0);
      if (total > 0) {
        setProgressText(`${model}: ${Math.round((completed / total) * 100)}%`);
      } else if (status) {
        setProgressText(`${model}: ${status}`);
      }
    });
    return unsubscribe;
  }, []);

  const installed = models.filter((model) => model.installed);
  const downloadable = models.filter((model) => !model.installed);
  const recommended = downloadable.filter((model) => model.recommended && !model.embed);
  const extra = downloadable.filter((model) => !model.recommended || model.embed);

  async function download(id: string) {
    const model = models.find((item) => item.id === id);
    if (model && !model.compatible && !model.embed && confirmId !== id) {
      setConfirmId(id);
      return;
    }
    if (pulling) return;
    setConfirmId('');
    setErrorText('');
    setPulling(id);
    setProgressText(`Starting ${id}…`);
    try {
      await StartModelPull(id);
    } catch (err) {
      setPulling('');
      setProgressText('');
      setErrorText(err instanceof Error ? err.message : 'Could not start download.');
    }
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
                <div className={settingsCardHeader}>Basics</div>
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
                <div className={settingsCardHeader}>Storage</div>
                <div className={settingRow}>
                  <div className="flex min-w-0 flex-col gap-0.5">
                    <span className={settingLabel}>Current workspace</span>
                    <span className={`${settingDesc} font-mono`}>{workspaceLabel}</span>
                  </div>
                </div>
                <div className={settingRow}>
                  <div className="flex min-w-0 flex-col gap-0.5">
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
                <div className={settingsCardHeader}>AI Backends</div>
                <div className={backendRow}>
                  <span className={ollamaReady ? statusDotOnline : statusDotOffline} />
                  <span className="min-w-0 flex-1 font-semibold">Ollama (embedded)</span>
                  <span className="text-[0.8125rem] text-[var(--text-secondary)]">
                    {ollamaReady ? (activeModel ? `Running — ${activeModel}` : 'Running') : 'Not running — a download starts it'}
                  </span>
                </div>
              </div>

              <div className={settingsCard}>
                <div className={settingsCardHeader}>Active Model</div>
                <p className={settingHint}>Chat model is chosen from the titlebar. Download a model here if it is not on this machine yet.</p>
                {errorText ? <p className="m-0 px-4 pb-2 text-[0.8125rem] text-[var(--danger)]" role="alert">{errorText}</p> : null}
                {progressText ? <p className="m-0 px-4 pb-2 text-[0.8125rem] text-[var(--text-secondary)]" aria-live="polite">{progressText}</p> : null}
                {models.length === 0 ? (
                  <p className={`${settingDesc} px-4 py-4`}>No catalog models.</p>
                ) : (
                  <>
                    {installed.length > 0 ? (
                      <ul className={installedModelList} aria-label="Installed models">
                        {installed.map((model) => (
                          <li className={installedModelRow} key={model.id}>
                            <span className={modelDownloadName}>{model.id}</span>
                            <span className={modelDownloadMeta}>{formatSize(model.weightGB)}</span>
                            <span className={modelDownloadFlag}>
                              {!model.embed && model.id === activeModel ? 'Active' : 'On disk'}
                            </span>
                            <span className="inline-flex h-11 w-11 shrink-0" aria-hidden="true" />
                          </li>
                        ))}
                      </ul>
                    ) : null}
                    {recommended.length > 0 ? (
                      <>
                        <p className={modelDownloadGroup}>Recommended</p>
                        {recommended.map((model) => (
                          <CatalogDownloadRow key={model.id} model={model} pulling={pulling} confirmId={confirmId} onDownload={(id) => { void download(id); }} />
                        ))}
                      </>
                    ) : null}
                    {downloadable.length === 0 ? (
                      <p className={`${settingDesc} px-4 py-4`}>All catalog models are downloaded.</p>
                    ) : null}
                    {extra.length > 0 ? (
                      <>
                        {moreOpen ? (
                          <div className={modelListScroll} id="more-models" role="region" aria-label="More models">
                            {groupForDownload(extra).map((group) => (
                              <div key={group.label}>
                                <p className={modelDownloadGroup}>{group.label}</p>
                                {group.items.map((model) => (
                                  <CatalogDownloadRow key={model.id} model={model} pulling={pulling} confirmId={confirmId} onDownload={(id) => { void download(id); }} />
                                ))}
                              </div>
                            ))}
                          </div>
                        ) : null}
                        <div className={modelListBrowse}>
                          <button
                            className={modelListMoreButton}
                            type="button"
                            aria-expanded={moreOpen}
                            aria-controls="more-models"
                            onClick={() => { setMoreOpen((open) => !open); }}
                          >
                            {moreOpen ? 'Hide other models' : `More models (${extra.length})`}
                          </button>
                        </div>
                      </>
                    ) : null}
                  </>
                )}
              </div>

              <div className={settingsCard}>
                <div className={settingsCardHeader}>Chat Pre-Prompt</div>
                <p className={settingHint}>Applies to chat only — does not affect summaries, flashcards, or quizzes.</p>
                {prepromptError ? <p className="m-0 px-4 pb-2 text-[0.8125rem] text-[var(--danger)]" role="alert">{prepromptError}</p> : null}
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
                  />
                  <div className="flex flex-wrap gap-2">
                    <button className={settingsActionButton} type="button" onClick={() => { void savePreprompt(); }}>
                      {prepromptSaved ? 'Saved' : 'Save'}
                    </button>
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
                  </div>
                </div>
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
        <div className={settingsCardHeader}>{title}</div>
        <div className={settingRow}>
          <span className={settingDesc}>{copy}</span>
        </div>
      </div>
    </section>
  );
}
