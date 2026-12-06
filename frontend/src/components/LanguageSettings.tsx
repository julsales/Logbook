import {useEffect, useRef, useState} from 'react';
import {GetAILanguage, SetAILanguage} from '../../wailsjs/go/main/App';
import {t as translate, useT} from '../i18n';
import type {MessageKey} from '../i18n';
import {catalog} from '../i18n/catalog';
import {AI_LANGUAGE_EVENT} from '../lib/chatModel';
import {WORKSPACE_OPENED_EVENT} from '../lib/workspaceEvents';
import {settingsCard, settingsCardHeader, settingRow, settingHint, settingDesc} from './classes';

type Preference = {selected: string; resolved: string; options: {code: string; name: string}[]};

/** The name of an output language in the language of the app; the app sends names in English. */
function outputLanguageName(option?: {code: string; name: string}): string | undefined {
  if (!option) return undefined;
  if (option.code === '') return translate('ai.aiLanguageAuto');
  const key = `ai.aiLanguage_${option.code}`;
  return key in catalog.en ? translate(key as MessageKey) : option.name;
}

export function LanguageSettings() {
  const t = useT();
  const [preference, setPreference] = useState<Preference | null>(null);
  const [error, setError] = useState('');
  const [saving, setSaving] = useState(false);
  const request = useRef(0);
  useEffect(() => {
    let active = true;
    async function load() {
      const epoch = ++request.current;
      setSaving(false);
      try {
        const value = await GetAILanguage();
        if (active && epoch === request.current) {
          setPreference(value);
          setError('');
        }
      } catch {
        if (active && epoch === request.current) setError(translate('ai.aiLanguageLoadFailed'));
      }
    }
    void load();
    window.addEventListener(WORKSPACE_OPENED_EVENT, load);
    return () => {
      active = false;
      request.current++;
      window.removeEventListener(WORKSPACE_OPENED_EVENT, load);
    };
  }, []);

  async function save(code: string) {
    const epoch = ++request.current;
    setSaving(true);
    setError('');
    try {
      await SetAILanguage(code);
      const value = await GetAILanguage();
      if (epoch !== request.current) return;
      setPreference(value);
      window.dispatchEvent(new Event(AI_LANGUAGE_EVENT));
    } catch {
      if (epoch === request.current) setError(translate('ai.aiLanguageSaveFailed'));
    } finally {
      if (epoch === request.current) setSaving(false);
    }
  }

  return (
    <div className={settingsCard}>
      <h3 className={settingsCardHeader}>{t('ai.aiLanguageTitle')}</h3>
      <p className={settingHint}>{t('ai.aiLanguageHint')}</p>
      <div className={settingRow}>
        <label htmlFor="ai-output-language" className={settingDesc}>
          {t('ai.aiLanguageLabel')}
        </label>
        <select
          id="ai-output-language"
          className="min-w-[10rem] appearance-none rounded-[4px] border border-[var(--border)] bg-[var(--bg)] py-1.5 pl-2 pr-7 text-[0.8125rem] text-[var(--text)] outline-none focus:border-[var(--warning)] [background-image:linear-gradient(45deg,transparent_50%,var(--text-muted)_50%),linear-gradient(135deg,var(--text-muted)_50%,transparent_50%)] [background-position:calc(100%-14px)_50%,calc(100%-9px)_50%] [background-repeat:no-repeat] [background-size:5px_5px]"
          value={preference?.selected ?? ''}
          disabled={!preference || saving}
          onChange={(event) => {
            void save(event.target.value);
          }}
        >
          {(preference?.options ?? [{code: '', name: t('ai.aiLanguageAuto')}]).map((option) => (
            <option key={option.code} value={option.code}>
              {outputLanguageName(option)}
            </option>
          ))}
        </select>
      </div>
      {preference ? (
        <p className={settingHint}>
          {t('ai.aiLanguageCurrent', {
            language:
              outputLanguageName(preference.options.find((option) => option.code === preference.resolved)) ??
              preference.resolved,
          })}
        </p>
      ) : null}
      {saving ? (
        <p role="status" className={settingHint}>
          {t('ai.aiLanguageSaving')}
        </p>
      ) : null}
      {error ? (
        <p role="alert" className={settingHint}>
          {error}
        </p>
      ) : null}
    </div>
  );
}
