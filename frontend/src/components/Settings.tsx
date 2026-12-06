import {useEffect, useState} from 'react';
import type {ReactNode} from 'react';
import {LogFilePath} from '../../wailsjs/go/main/App';
import {CHAT_MODEL_INSTALL_EVENT} from '../lib/chatModel';
import {useT} from '../i18n';
import type {LanguagePreference, MessageKey} from '../i18n';
import {SettingsAI} from './SettingsAI';
import type {TextSize} from '../lib/preferences';
import type {Theme} from './types';
import {Icon} from './ui/Icon';
import type {IconName} from './ui/Icon';
import {LanguageSelect} from './ui/LanguageSelect';
import {TextSizeChoice} from './ui/TextSizeChoice';

type SettingsSection = 'personalization' | 'workspace' | 'sync' | 'integrations' | 'ai' | 'account';

const NAV: {id: SettingsSection; label: MessageKey; icon: IconName}[] = [
  {id: 'personalization', label: 'settings.personalization', icon: 'palette'},
  {id: 'workspace', label: 'settings.workspace', icon: 'folder'},
  {id: 'sync', label: 'settings.sync', icon: 'sync'},
  {id: 'integrations', label: 'settings.integrations', icon: 'integrations'},
  {id: 'ai', label: 'settings.ai', icon: 'ai'},
  {id: 'account', label: 'settings.account', icon: 'account'},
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
  /** The interface language the person picked; Auto follows the system language. */
  language?: LanguagePreference;
  /** The size of note text. */
  textSize?: TextSize;
  workspaceLabel?: string;
  onToggleTheme?: () => void;
  onLanguageChange?: (code: LanguagePreference) => void;
  onTextSizeChange?: (size: TextSize) => void;
};

export function Settings({
  ollamaReady = false,
  theme = 'dark',
  language = 'auto',
  textSize = 'medium',
  workspaceLabel,
  onToggleTheme,
  onLanguageChange,
  onTextSizeChange,
}: SettingsProps) {
  const t = useT();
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
      <section className="lb-set" aria-label={t('settings.title')} data-testid="settings-page">
        <header className="lb-seth">
          <p className="lb-eyebrow">{t('settings.eyebrow')}</p>
          <h1 className="lb-h1">{t('settings.title')}</h1>
          <p className="lb-lbl">{t('settings.subtitle')}</p>
        </header>

        <nav className="lb-snav" aria-label={t('settings.sections')}>
          {NAV.map((item) => (
            <button
              type="button"
              key={item.id}
              aria-current={section === item.id ? 'page' : undefined}
              onClick={() => setSection(item.id)}
            >
              <Icon name={item.icon} small />
              {t(item.label)}
            </button>
          ))}
        </nav>

        {section === 'personalization' ? (
          <SettingsPanel id="settings-personalization" title={t('settings.personalization')}>
            <SettingsGroup title={t('settings.basics')}>
              <SettingRow
                label={t('settings.theme')}
                description={t('settings.themeDescription', {
                  theme: theme === 'dark' ? t('settings.darkDesk') : t('settings.lightPaper'),
                })}
              >
                <button className="lb-btn" type="button" onClick={onToggleTheme}>
                  <Icon name={theme === 'dark' ? 'moon' : 'sun'} small />
                  {t('settings.toggleTheme')}
                </button>
              </SettingRow>
              <SettingRow label={t('settings.language')} description={t('settings.languageDescription')}>
                <label>
                  <span className="lb-vh">{t('settings.language')}</span>
                  <LanguageSelect value={language} onChange={(code) => onLanguageChange?.(code)} />
                </label>
              </SettingRow>
              <SettingRow label={t('settings.textSize')} description={t('settings.textSizeDescription')}>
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
          <SettingsPanel id="settings-workspace" title={t('settings.workspace')}>
            <SettingsGroup title={t('settings.storage')}>
              <SettingRow
                label={t('settings.currentWorkspace')}
                description={workspaceLabel ?? t('app.noWorkspace')}
                mono
              />
              <SettingRow label={t('settings.logs')} description={logPath || t('settings.notAvailable')} mono />
            </SettingsGroup>
          </SettingsPanel>
        ) : null}

        {section === 'sync' ? <ComingSoon id="sync" title={t('settings.sync')} copy={t('settings.syncCopy')} /> : null}

        {section === 'integrations' ? (
          <ComingSoon id="integrations" title={t('settings.integrations')} copy={t('settings.integrationsCopy')} />
        ) : null}

        {section === 'ai' ? <SettingsAI ollamaReady={ollamaReady} installFocusToken={installFocusToken} /> : null}

        {section === 'account' ? (
          <ComingSoon id="account" title={t('settings.account')} copy={t('settings.accountCopy')} />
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

function ComingSoon({id, title, copy}: {id: string; title: string; copy: string}) {
  const t = useT();
  return (
    <SettingsPanel id={`settings-${id}`} title={title}>
      <SettingsGroup title={t('settings.notInBuild')}>
        <SettingRow label={title} description={copy} />
      </SettingsGroup>
    </SettingsPanel>
  );
}
