import {useEffect, useState} from 'react';
import type {ReactNode} from 'react';
import {LogFilePath} from '../../wailsjs/go/main/App';
import {CHAT_MODEL_INSTALL_EVENT} from '../lib/chatModel';
import {LANGUAGES} from './firstrun/SetupScreens';
import {SettingsAI} from './SettingsAI';
import type {TextSize} from '../lib/preferences';
import type {Theme} from './types';
import {Icon} from './ui/Icon';
import type {IconName} from './ui/Icon';
import {TextSizeChoice} from './ui/TextSizeChoice';

type SettingsSection = 'personalization' | 'workspace' | 'sync' | 'integrations' | 'ai' | 'account';

const NAV: {id: SettingsSection; label: string; icon: IconName}[] = [
  {id: 'personalization', label: 'Personalization', icon: 'palette'},
  {id: 'workspace', label: 'Workspace', icon: 'folder'},
  {id: 'sync', label: 'Sync', icon: 'sync'},
  {id: 'integrations', label: 'Integrations', icon: 'integrations'},
  {id: 'ai', label: 'AI and Chat', icon: 'ai'},
  {id: 'account', label: 'Account', icon: 'account'},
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
  /** Interface language preference. It is stored only; the interface is not translated. */
  language?: string;
  /** The size of note text. */
  textSize?: TextSize;
  workspaceLabel?: string;
  onToggleTheme?: () => void;
  onLanguageChange?: (code: string) => void;
  onTextSizeChange?: (size: TextSize) => void;
};

export function Settings({
  ollamaReady = false,
  theme = 'dark',
  language = 'en',
  textSize = 'medium',
  workspaceLabel = 'No workspace open',
  onToggleTheme,
  onLanguageChange,
  onTextSizeChange,
}: SettingsProps) {
  const [section, setSection] = useState<SettingsSection>('personalization');
  const [installFocusToken, setInstallFocusToken] = useState(0);
  const [logPath, setLogPath] = useState('');

  useEffect(() => {
    void safeCall(LogFilePath, '').then(setLogPath);
  }, []);

  useEffect(() => {
    function onInstallRequest() {
      setSection('ai');
      setInstallFocusToken((token) => token + 1);
    }
    window.addEventListener(CHAT_MODEL_INSTALL_EVENT, onInstallRequest);
    return () => window.removeEventListener(CHAT_MODEL_INSTALL_EVENT, onInstallRequest);
  }, []);

  return (
    <div className="lb-setscroll paper-scrollbar">
      <section className="lb-set" aria-label="Settings" data-testid="settings-page">
        <header className="lb-seth">
          <p className="lb-eyebrow">Preferences</p>
          <h1 className="lb-h1">Settings</h1>
          <p className="lb-lbl">Preferences, workspace, sync, integrations, AI, and account controls.</p>
        </header>

        <nav className="lb-snav" aria-label="Settings sections">
          {NAV.map((item) => (
            <button
              type="button"
              key={item.id}
              aria-current={section === item.id ? 'page' : undefined}
              onClick={() => setSection(item.id)}
            >
              <Icon name={item.icon} small />
              {item.label}
            </button>
          ))}
        </nav>

        {section === 'personalization' ? (
          <SettingsPanel id="settings-personalization" title="Personalization">
            <SettingsGroup title="Basics">
              <SettingRow
                label="Theme"
                description={`Switch between dark desk and light paper. Now ${theme === 'dark' ? 'dark desk' : 'light paper'}.`}
              >
                <button className="lb-btn" type="button" onClick={onToggleTheme}>
                  <Icon name={theme === 'dark' ? 'moon' : 'sun'} small />
                  Toggle theme
                </button>
              </SettingRow>
              <SettingRow
                label="Language"
                description="Your preferred language is saved. Logbook is in English for now, and your notes stay as written."
              >
                <label>
                  <span className="lb-vh">Language</span>
                  <select
                    className="lb-in"
                    value={language}
                    onChange={(event) => onLanguageChange?.(event.target.value)}
                  >
                    {LANGUAGES.map((option) => (
                      <option key={option.code} value={option.code} lang={option.code}>
                        {option.name}
                      </option>
                    ))}
                  </select>
                </label>
              </SettingRow>
              <SettingRow
                label="Text size"
                description="Applies to the note you are reading or writing, and to its summaries."
              >
                <TextSizeChoice
                  name="settings-text-size"
                  value={textSize}
                  onChange={(size) => onTextSizeChange?.(size)}
                />
              </SettingRow>
            </SettingsGroup>
          </SettingsPanel>
        ) : null}

        {section === 'workspace' ? (
          <SettingsPanel id="settings-workspace" title="Workspace">
            <SettingsGroup title="Storage">
              <SettingRow label="Current workspace" description={workspaceLabel} mono />
              <SettingRow label="Logs" description={logPath || 'Not available'} mono />
            </SettingsGroup>
          </SettingsPanel>
        ) : null}

        {section === 'sync' ? <ComingSoon title="Sync" copy="Device sync is not in this build." /> : null}

        {section === 'integrations' ? (
          <ComingSoon
            title="Integrations"
            copy="Notion, Drive, and bidirectional Obsidian sync are not in this build. Import stays in the sidebar."
          />
        ) : null}

        {section === 'ai' ? <SettingsAI ollamaReady={ollamaReady} installFocusToken={installFocusToken} /> : null}

        {section === 'account' ? (
          <ComingSoon title="Account" copy="Licensing and device activations are not in this build." />
        ) : null}
      </section>
    </div>
  );
}

function SettingsPanel({id, title, children}: {id: string; title: string; children: ReactNode}) {
  return (
    <section className="flex flex-col gap-8" aria-labelledby={id}>
      <h2 className="lb-h2" id={id}>
        {title}
      </h2>
      {children}
    </section>
  );
}

function SettingsGroup({title, children}: {title: string; children: ReactNode}) {
  return (
    <div className="lb-sgrp">
      <h3 className="lb-sgh">{title}</h3>
      {children}
    </div>
  );
}

/** One option card: what it is on the left, its control on the right. */
function SettingRow({
  label,
  description,
  mono = false,
  children,
}: {
  label: string;
  description: string;
  mono?: boolean;
  children?: ReactNode;
}) {
  return (
    <div className="lb-sr">
      <div className="lb-srt">
        <p>{label}</p>
        <p className={`lb-lbl${mono ? ' lb-mono' : ''}`}>{description}</p>
      </div>
      {children}
    </div>
  );
}

function ComingSoon({title, copy}: {title: string; copy: string}) {
  return (
    <SettingsPanel id={`settings-${title.toLowerCase()}`} title={title}>
      <SettingsGroup title="Not in this build">
        <SettingRow label={title} description={copy} />
      </SettingsGroup>
    </SettingsPanel>
  );
}
