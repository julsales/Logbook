import {useCallback, useEffect, useState} from 'react';
import {SocraticModelStatus} from '../../wailsjs/go/main/App';
import {onWailsEvent} from '../lib/wailsEvents';

/** The downloadable Socratic predictive model (Qwen3-1.7B fine-tuned on SocraticChat). */
export type SocraticModelState = {id: string; published: boolean; installed: boolean; weightGB: number};

export const NO_SOCRATIC_MODEL: SocraticModelState = {id: '', published: false, installed: false, weightGB: 0};

export function normalizeSocraticModel(raw: unknown): SocraticModelState {
  if (!raw || typeof raw !== 'object') return NO_SOCRATIC_MODEL;
  const rec = raw as Record<string, unknown>;
  return {
    id: String(rec.id ?? ''),
    published: Boolean(rec.published),
    installed: Boolean(rec.installed),
    weightGB: Number(rec.weightGB ?? 0),
  };
}

export async function loadSocraticModel(): Promise<SocraticModelState> {
  try {
    return normalizeSocraticModel(await SocraticModelStatus());
  } catch {
    return NO_SOCRATIC_MODEL;
  }
}

/**
 * State of the Socratic model. Socratic mode uses it once it is installed and
 * otherwise falls back to the selected chat model; a finished or removed
 * download refreshes it.
 */
export function useSocraticModel() {
  const [model, setModel] = useState<SocraticModelState>(NO_SOCRATIC_MODEL);

  const refresh = useCallback(async () => {
    setModel(await loadSocraticModel());
  }, []);

  useEffect(() => {
    void refresh();
    return onWailsEvent<{model?: string; status?: string}>('model:pull', (payload) => {
      if (payload?.status === 'done') void refresh();
    });
  }, [refresh]);

  return {...model, refresh};
}
