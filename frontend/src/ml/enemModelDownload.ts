import {useSyncExternalStore} from 'react';
import {CancelOperation, StartENEMModelDownload} from '../../wailsjs/go/main/App';
import {onWailsEvent} from '../lib/wailsEvents';
import {OPERATION_DONE_EVENT, OPERATION_PROGRESS_EVENT} from './enemQuestions';

type OperationPayload = {JobID?: string; Current?: number; Total?: number; DisplayLabel?: string; Status?: string};

export type ENEMModelDownload = {
  job: string;
  step: {current: number; total: number; label: string} | null;
  error: string;
};

const idle: ENEMModelDownload = {job: '', step: null, error: ''};
let state: ENEMModelDownload = idle;
const subscribers = new Set<() => void>();
let unsubscribeEvents: (() => void) | null = null;

function set(next: ENEMModelDownload) {
  state = next;
  subscribers.forEach((notify) => notify());
}

function stopListening() {
  unsubscribeEvents?.();
  unsubscribeEvents = null;
}

// The download outlives the Settings section that started it, so its state
// lives here rather than in a component that unmounts when the user moves on.
function listen(job: string) {
  stopListening();
  const offProgress = onWailsEvent<OperationPayload>(OPERATION_PROGRESS_EVENT, (payload) => {
    if (payload?.JobID !== job) return;
    set({...state, step: {current: Number(payload.Current ?? 0), total: Number(payload.Total ?? 0), label: String(payload.DisplayLabel ?? '')}});
  });
  const offDone = onWailsEvent<OperationPayload>(OPERATION_DONE_EVENT, (payload) => {
    if (payload?.JobID !== job) return;
    stopListening();
    set({
      job: '',
      step: null,
      error: payload.Status === 'error' ? 'Could not download the ENEM model. Check the internet connection and that the local AI runtime is running.' : '',
    });
  });
  unsubscribeEvents = () => {
    offProgress();
    offDone();
  };
}

export async function startENEMModelDownload() {
  if (state.job) return;
  set({...idle});
  try {
    const job = (await StartENEMModelDownload()) || '';
    if (!job) return;
    listen(job);
    set({job, step: null, error: ''});
  } catch (err) {
    set({...idle, error: err instanceof Error ? err.message : 'Could not download the ENEM model.'});
  }
}

export function cancelENEMModelDownload() {
  if (!state.job) return;
  void Promise.resolve(CancelOperation(state.job)).catch(() => {});
}

export function setENEMModelError(error: string) {
  set({...state, error});
}

/** Test hook: forget any download between tests. */
export function resetENEMModelDownload() {
  stopListening();
  state = idle;
}

export function useENEMModelDownload(): ENEMModelDownload {
  return useSyncExternalStore(
    (notify) => {
      subscribers.add(notify);
      return () => subscribers.delete(notify);
    },
    () => state,
  );
}
