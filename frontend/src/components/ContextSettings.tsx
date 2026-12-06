import {useEffect, useRef, useState} from 'react';
import {GetAIContext, SetAIContext} from '../../wailsjs/go/main/App';
import {CHAT_MODEL_EVENT} from '../lib/chatModel';
import {WORKSPACE_OPENED_EVENT} from '../lib/workspaceEvents';
import {settingsCard, settingsCardHeader, settingRow, settingHint, settingDesc} from './classes';

type Preference = {selected: number; resolved: number; model: string; options: number[]};

export function contextLabel(tokens: number): string {
  return `${Math.round(tokens / 1024)}k tokens`;
}

// Chat memory: how much text (notes, conversation, reply) the model sees at once.
export function ContextSettings() {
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
        const value = await GetAIContext();
        if (active && epoch === request.current) {
          setPreference(value);
          setError('');
        }
      } catch {
        if (active && epoch === request.current) setError('Could not load the context size.');
      }
    }
    void load();
    window.addEventListener(WORKSPACE_OPENED_EVENT, load);
    window.addEventListener(CHAT_MODEL_EVENT, load);
    return () => {
      active = false;
      request.current++;
      window.removeEventListener(WORKSPACE_OPENED_EVENT, load);
      window.removeEventListener(CHAT_MODEL_EVENT, load);
    };
  }, []);

  async function save(tokens: number) {
    const epoch = ++request.current;
    setSaving(true);
    setError('');
    try {
      await SetAIContext(tokens);
      const value = await GetAIContext();
      if (epoch === request.current) setPreference(value);
    } catch {
      if (epoch === request.current) setError('Could not save the context size. Try again.');
    } finally {
      if (epoch === request.current) setSaving(false);
    }
  }

  return (
    <div className={settingsCard}>
      <h3 className={settingsCardHeader}>Context size</h3>
      <p className={settingHint}>
        How much the model reads at once: retrieved notes, the conversation and its reply. Bigger remembers more but
        uses more GPU memory. Auto picks what fits your GPU and model.
      </p>
      <div className={settingRow}>
        <label htmlFor="ai-context-size" className={settingDesc}>
          Context size
        </label>
        <select
          id="ai-context-size"
          className="min-w-[10rem] rounded-[4px] border border-[var(--border)] bg-[var(--bg)] py-1.5 pl-2 pr-2 text-[0.8125rem] text-[var(--text)] outline-none focus:border-[var(--warning)]"
          value={String(preference?.selected ?? 0)}
          disabled={!preference || saving}
          onChange={(event) => {
            void save(Number(event.target.value));
          }}
        >
          <option value="0">Auto</option>
          {(preference?.options ?? []).map((tokens) => (
            <option key={tokens} value={String(tokens)}>
              {contextLabel(tokens)}
            </option>
          ))}
        </select>
      </div>
      {preference?.model ? (
        <p className={settingHint}>
          {preference.model} uses {contextLabel(preference.resolved)}.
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
