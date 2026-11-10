import {useEffect, useState} from 'react';
import {LogFilePath, StartENEMDatasetImport} from '../../wailsjs/go/main/App';
import {CHAT_MODEL_INSTALL_EVENT} from '../lib/chatModel';
import {onWailsEvent} from '../lib/wailsEvents';
import {ENEM_IMPORT_DONE_EVENT, OPERATION_DONE_EVENT, loadDatasetCount} from './enemQuestions';
import {
  settingDesc,
  settingLabel,
  settingRow,
  settingRowText,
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
} from './classes';
import {SettingsAI} from './SettingsAI';
import type {Theme} from './types';

type SettingsSection = 'personalization' | 'workspace' | 'sync' | 'integrations' | 'ai' | 'account';

const NAV: {id: SettingsSection; label: string}[] = [
  {id: 'personalization', label: 'Personalization'},
  {id: 'workspace', label: 'Workspace'},
  {id: 'sync', label: 'Sync'},
  {id: 'integrations', label: 'Integrations'},
  {id: 'ai', label: 'AI and Chat'},
  {id: 'account', label: 'Account'},
];

function safeCall<T>(fn: unknown, fallback: T): Promise<T> {
  if (typeof fn !== 'function') return Promise.resolve(fallback);
  try {
    return Promise.resolve((fn as () => T | Promise<T>)()).catch(() => fallback);
  } catch {
    return Promise.resolve(fallback);
  }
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
  const [installFocusToken, setInstallFocusToken] = useState(0);
  const [logPath, setLogPath] = useState('');
  const [enemQuestions, setEnemQuestions] = useState(0);
  const [enemImportJob, setEnemImportJob] = useState('');
  const enemImporting = enemImportJob !== '';
  const [enemError, setEnemError] = useState('');

  useEffect(() => {
    void safeCall(LogFilePath, '').then(setLogPath);
    void loadDatasetCount().then(setEnemQuestions);
    return onWailsEvent<{questions?: number}>(ENEM_IMPORT_DONE_EVENT, (payload) => {
      setEnemImportJob('');
      setEnemQuestions(Number(payload?.questions ?? 0));
    });
  }, []);

  // A failed or cancelled import never emits enem:import:done; the job's own
  // terminal event is what releases the button.
  useEffect(() => {
    if (!enemImportJob) return;
    return onWailsEvent<{JobID?: string; Status?: string}>(OPERATION_DONE_EVENT, (payload) => {
      if (payload?.JobID !== enemImportJob || payload?.Status === 'success') return;
      setEnemImportJob('');
      if (payload?.Status === 'error') setEnemError('Could not import the ENEM dataset. Check the folder and that the local AI runtime is running.');
    });
  }, [enemImportJob]);

  async function importENEM() {
    setEnemError('');
    try {
      const jobId = await StartENEMDatasetImport();
      // An empty id means the picker was dismissed.
      setEnemImportJob(jobId || '');
    } catch (err) {
      setEnemError(err instanceof Error ? err.message : 'Could not import the ENEM dataset.');
    }
  }

  useEffect(() => {
    function onInstallRequest() {
      setSection('ai');
      setInstallFocusToken((token) => token + 1);
    }
    window.addEventListener(CHAT_MODEL_INSTALL_EVENT, onInstallRequest);
    return () => window.removeEventListener(CHAT_MODEL_INSTALL_EVENT, onInstallRequest);
  }, []);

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
              <div className={settingsCard}>
                <h4 className={settingsCardHeader}>ENEM questions</h4>
                <div className={settingRow}>
                  <div className={settingRowText}>
                    <span className={settingLabel}>Dataset</span>
                    <span className={settingDesc}>
                      {enemQuestions > 0
                        ? `${enemQuestions} text-only questions imported. Notes can generate derived quiz questions and flashcards from them.`
                        : 'Pick the folder with the maritaca-ai/enem JSONL files (one per edition). Importing embeds the questions with the local model.'}
                    </span>
                    {enemError ? <span className={`${settingDesc} text-[var(--danger)]`}>{enemError}</span> : null}
                  </div>
                  <button className={settingsActionButton} type="button" disabled={enemImporting} onClick={() => { void importENEM(); }}>
                    {enemImporting ? 'Importing…' : enemQuestions > 0 ? 'Import again' : 'Import folder'}
                  </button>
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
            <SettingsAI ollamaReady={ollamaReady} installFocusToken={installFocusToken} />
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
