import {useSyncExternalStore} from 'react';
import {CancelModelPull, StartSocraticModelDownload} from '../../wailsjs/go/main/App';
import {onWailsEvent} from '../lib/wailsEvents';
import {t} from '../i18n';

type PullPayload = {model?: string; status?: string; completed?: number; total?: number; message?: string};

export type SocraticModelDownload = {
  model: string;
  busy: boolean;
  percent: number;
  error: string;
};

const idle: SocraticModelDownload = {model: '', busy: false, percent: -1, error: ''};
let state: SocraticModelDownload = idle;
let jobID = '';
let stopRequested = false;
const subscribers = new Set<() => void>();
let unsubscribeEvents: (() => void) | null = null;

function set(next: SocraticModelDownload) {
  state = next;
  subscribers.forEach((notify) => notify());
}

function stopListening() {
  unsubscribeEvents?.();
  unsubscribeEvents = null;
}

// The pull starts in the background before StartSocraticModelDownload
// returns, so the listener is in place before the call and its final event
// cannot be missed. The state lives outside the Settings section, which
// unmounts when the user moves on.
export async function startSocraticModelDownload(model: string) {
  if (state.busy || !model) return;
  stopListening();
  jobID = '';
  stopRequested = false;
  set({model, busy: true, percent: -1, error: ''});
  unsubscribeEvents = onWailsEvent<PullPayload>('model:pull', (payload) => {
    if (payload?.model !== model) return;
    const status = String(payload.status ?? '');
    if (status === 'done' || status === 'canceled' || status === 'error') {
      stopListening();
      jobID = '';
      stopRequested = false;
      set({
        ...idle,
        error: status === 'error' ? payload.message || t('ml.socraticDownloadFailed') : '',
      });
      return;
    }
    const total = Number(payload.total ?? 0);
    set({...state, percent: total > 0 ? Math.round((Number(payload.completed ?? 0) / total) * 100) : -1});
  });
  try {
    const id = (await StartSocraticModelDownload()) || '';
    if (!state.busy) return;
    jobID = id;
    if (stopRequested && jobID) {
      void Promise.resolve(CancelModelPull(jobID)).catch(() => {});
    }
  } catch (err) {
    stopListening();
    jobID = '';
    stopRequested = false;
    set({...idle, error: err instanceof Error ? err.message : t('ml.socraticDownloadFailedShort')});
  }
}

export function cancelSocraticModelDownload() {
  if (!state.busy) return;
  stopRequested = true;
  if (jobID) {
    void Promise.resolve(CancelModelPull(jobID)).catch(() => {});
  }
}

export function setSocraticModelError(error: string) {
  set({...state, error});
}

/** Test hook: forget any download between tests. */
export function resetSocraticModelDownload() {
  stopListening();
  jobID = '';
  stopRequested = false;
  state = idle;
}

export function useSocraticModelDownload(): SocraticModelDownload {
  return useSyncExternalStore(
    (notify) => {
      subscribers.add(notify);
      return () => subscribers.delete(notify);
    },
    () => state,
  );
}
