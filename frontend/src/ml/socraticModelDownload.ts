import {useSyncExternalStore} from 'react';
import {CancelModelPull, StartSocraticModelDownload} from '../../wailsjs/go/main/App';
import {onWailsEvent} from '../lib/wailsEvents';

type PullPayload = {model?: string; status?: string; completed?: number; total?: number; message?: string};

export type SocraticModelDownload = {
  model: string;
  busy: boolean;
  percent: number;
  error: string;
};

const idle: SocraticModelDownload = {model: '', busy: false, percent: -1, error: ''};
let state: SocraticModelDownload = idle;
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
  set({model, busy: true, percent: -1, error: ''});
  unsubscribeEvents = onWailsEvent<PullPayload>('model:pull', (payload) => {
    if (payload?.model !== model) return;
    const status = String(payload.status ?? '');
    if (status === 'done' || status === 'canceled' || status === 'error') {
      stopListening();
      set({
        ...idle,
        error: status === 'error' ? payload.message || 'Could not download the Socratic model. Check the internet connection and try again.' : '',
      });
      return;
    }
    const total = Number(payload.total ?? 0);
    set({...state, percent: total > 0 ? Math.round((Number(payload.completed ?? 0) / total) * 100) : -1});
  });
  try {
    await StartSocraticModelDownload();
  } catch (err) {
    stopListening();
    set({...idle, error: err instanceof Error ? err.message : 'Could not download the Socratic model.'});
  }
}

export function cancelSocraticModelDownload() {
  if (!state.busy) return;
  void Promise.resolve(CancelModelPull(state.model)).catch(() => {});
}

export function setSocraticModelError(error: string) {
  set({...state, error});
}

/** Test hook: forget any download between tests. */
export function resetSocraticModelDownload() {
  stopListening();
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
