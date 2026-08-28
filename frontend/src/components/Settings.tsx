import {useEffect, useState} from 'react';
import {
  GetChatPreprompt,
  ListDownloadableModels,
  LogFilePath,
  SelectedChatModel,
  SetChatPreprompt,
  SetSelectedChatModel,
  StartModelPull,
} from '../../wailsjs/go/main/App';
import {onWailsEvent} from '../lib/wailsEvents';
import {
  backendRow,
  ghostButtonXs,
  modelBadgeActive,
  modelBadgeCached,
  modelBadgeDownloading,
  modelListBrowse,
  modelListItem,
  modelListScroll,
  modelName,
  modelSize,
  secondaryButton,
  settingDesc,
  settingHint,
  settingLabel,
  settingRow,
  settingRowVertical,
  settingTextarea,
  settingsCard,
  settingsCardHeader,
  settingsHeader,
  settingsHeaderLead,
  settingsHeaderTitle,
  settingsNav,
  settingsNavItem,
  settingsNavItemActive,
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

function formatSize(gb: number): string {
  if (!Number.isFinite(gb) || gb <= 0) return '';
  return `${gb.toFixed(1)} GB`;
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
  const [browseOpen, setBrowseOpen] = useState(false);
  const [pulling, setPulling] = useState('');
  const [progressText, setProgressText] = useState('');
  const [errorText, setErrorText] = useState('');
  const [preprompt, setPreprompt] = useState('');
  const [prepromptSaved, setPrepromptSaved] = useState(false);
  const [logPath, setLogPath] = useState('');

  async function loadModels() {
    try {
      const raw = await ListDownloadableModels();
      const next = (raw ?? []).map(normalizeModel).filter((model): model is DownloadableModel => model !== null);
      setModels(next);
      if (!next.some((model) => model.installed && !model.embed)) {
        setBrowseOpen(true);
      }
    } catch {
      setModels([]);
    }
    try {
      setActiveModel(String(await SelectedChatModel() ?? ''));
    } catch {
      setActiveModel('');
    }
  }

  useEffect(() => {
    void LogFilePath().then(setLogPath).catch(() => setLogPath(''));
  }, []);

  useEffect(() => {
    if (section !== 'ai') return;
    void loadModels();
    void GetChatPreprompt().then(setPreprompt).catch(() => setPreprompt(''));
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

  async function download(id: string) {
    if (pulling) return;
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

  async function activate(id: string) {
    try {
      await SetSelectedChatModel(id);
      setActiveModel(id);
    } catch (err) {
      setErrorText(err instanceof Error ? err.message : 'Could not set chat model.');
    }
  }

  async function savePreprompt() {
    try {
      await SetChatPreprompt(preprompt);
      setPrepromptSaved(true);
    } catch (err) {
      setErrorText(err instanceof Error ? err.message : 'Could not save pre-prompt.');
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
                className={`${settingsNavItem} ${section === item.id ? settingsNavItemActive : ''}`}
                type="button"
                key={item.id}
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
                  <button className={secondaryButton} type="button" onClick={onToggleTheme}>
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
                    {ollamaReady ? 'Running' : 'Stopped'}
                    {activeModel && ollamaReady ? ` — ${activeModel}` : ''}
                  </span>
                </div>
              </div>

              {errorText ? <p className="mb-4 mt-0 text-[0.8125rem] text-[var(--danger)]" role="alert">{errorText}</p> : null}
              {progressText ? <p className="mb-4 mt-0 text-[0.8125rem] text-[var(--text-secondary)]">{progressText}</p> : null}

              <div className={settingsCard}>
                <div className={settingsCardHeader}>Active Model</div>
                <div className={modelListScroll} role="region" aria-label="Active Model">
                {installed.length === 0 && !browseOpen ? (
                  <div className={modelListItem}>
                    <span className="text-[var(--text-muted)]">No models downloaded yet.</span>
                  </div>
                ) : null}
                {installed.map((model) => {
                  const isActive = !model.embed && model.id === activeModel;
                  const isPulling = pulling === model.id;
                  return (
                    <div className={modelListItem} key={model.id}>
                      <span className={modelName}>{model.id}</span>
                      {formatSize(model.weightGB) ? <span className={modelSize}>{formatSize(model.weightGB)}</span> : null}
                      {isPulling ? (
                        <span className={modelBadgeDownloading}>Downloading</span>
                      ) : isActive ? (
                        <span className={modelBadgeActive}>Active</span>
                      ) : (
                        <span className={modelBadgeCached}>Cached</span>
                      )}
                      {isActive ? (
                        <button className={ghostButtonXs} type="button" onClick={() => setBrowseOpen(true)}>
                          Change
                        </button>
                      ) : model.embed ? null : (
                        <button
                          className={ghostButtonXs}
                          type="button"
                          aria-label={`Use ${model.id}`}
                          onClick={() => { void activate(model.id); }}
                        >
                          Use
                        </button>
                      )}
                    </div>
                  );
                })}
                {browseOpen ? downloadable.map((model) => (
                  <div className={modelListItem} key={model.id}>
                    <span className={modelName}>{model.id}</span>
                    {formatSize(model.weightGB) ? <span className={modelSize}>{formatSize(model.weightGB)}</span> : null}
                    {pulling === model.id ? (
                      <span className={modelBadgeDownloading}>Downloading</span>
                    ) : (
                      <span className={modelBadgeCached}>{model.recommended ? 'Recommended' : 'Available'}</span>
                    )}
                    <button
                      className={ghostButtonXs}
                      type="button"
                      aria-label={pulling === model.id ? `Downloading ${model.id}` : `Download ${model.id}`}
                      disabled={pulling !== ''}
                      onClick={() => { void download(model.id); }}
                    >
                      Download
                    </button>
                  </div>
                )) : null}
                </div>
                <div className={`${modelListItem} ${modelListBrowse}`}>
                  <button className="border-0 bg-transparent p-0 text-[0.8125rem] text-[var(--text-secondary)]" type="button" onClick={() => setBrowseOpen((open) => !open)}>
                    + Browse available models
                  </button>
                </div>
              </div>

              <div className={settingsCard}>
                <div className={settingsCardHeader}>Chat Pre-Prompt</div>
                <p className={settingHint}>Applies to chat only — does not affect summaries, flashcards, or quizzes.</p>
                <div className={settingRowVertical}>
                  <textarea
                    className={settingTextarea}
                    value={preprompt}
                    placeholder="You are a helpful study assistant. Answer concisely and reference specific notes when possible."
                    onChange={(event) => {
                      setPreprompt(event.target.value);
                      setPrepromptSaved(false);
                    }}
                  />
                  <button className={`${secondaryButton} self-start`} type="button" onClick={() => { void savePreprompt(); }}>
                    {prepromptSaved ? 'Saved' : 'Save'}
                  </button>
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
