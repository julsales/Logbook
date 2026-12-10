import {useSyncExternalStore} from 'react';
import {CancelOperation, StartENEMModelDownload} from '../../wailsjs/go/main/App';
import {onWailsEvent} from '../lib/wailsEvents';
import {OPERATION_DONE_EVENT, OPERATION_PROGRESS_EVENT} from './enemQuestions';
import {t} from '../i18n';

type OperationPayload = {JobID?: string; Current?: number; Total?: number; DisplayLabel?: string; Status?: string};

export type ENEMModelDownload = {
  job: string;
  step: {current: number; total: number; label: string} | null;
  error: string;
};

const idle: ENEMModelDownload = {job: '', step: null, error: ''};
let state: ENEMModelDownload = idle;
let starting = false;
let stopRequested = false;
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
// Subscribe before StartENEMModelDownload resolves so a fast terminal event
// cannot be missed, and buffer events until the job ID is known.
export async function startENEMModelDownload() {
  if (state.job || starting) return;
  starting = true;
  stopRequested = false;
  stopListening();
  let activeJob = '';
  const pending: {kind: 'progress' | 'done'; payload: OperationPayload}[] = [];

  const handleProgress = (payload: OperationPayload) => {
    if (payload?.JobID !== activeJob) return;
    set({...state, step: {current: Number(payload.Current ?? 0), total: Number(payload.Total ?? 0), label: String(payload.DisplayLabel ?? '')}});
  };
  const handleDone = (payload: OperationPayload) => {
    if (payload?.JobID !== activeJob) return;
    stopListening();
    stopRequested = false;
    set({
      job: '',
      step: null,
      error: payload.Status === 'error' ? t('ml.enemDownloadFailed') : '',
    });
  };

  const offProgress = onWailsEvent<OperationPayload>(OPERATION_PROGRESS_EVENT, (payload) => {
    if (!activeJob) {
      pending.push({kind: 'progress', payload});
      return;
    }
    handleProgress(payload);
  });
  const offDone = onWailsEvent<OperationPayload>(OPERATION_DONE_EVENT, (payload) => {
    if (!activeJob) {
      pending.push({kind: 'done', payload});
      return;
    }
    handleDone(payload);
  });
  unsubscribeEvents = () => {
    offProgress();
    offDone();
  };

  set({...idle});
  try {
    const job = (await StartENEMModelDownload()) || '';
    starting = false;
    if (!job) {
      stopListening();
      return;
    }
    activeJob = job;
    set({job, step: null, error: ''});
    for (const ev of pending) {
      if (ev.kind === 'progress') handleProgress(ev.payload);
      else handleDone(ev.payload);
    }
    if (stopRequested && state.job === job) {
      void Promise.resolve(CancelOperation(job)).catch(() => {});
    }
  } catch (err) {
    starting = false;
    stopRequested = false;
    stopListening();
    set({...idle, error: err instanceof Error ? err.message : t('ml.enemDownloadFailedShort')});
  }
}

export function cancelENEMModelDownload() {
  stopRequested = true;
  if (!state.job) return;
  void Promise.resolve(CancelOperation(state.job)).catch(() => {});
}

export function setENEMModelError(error: string) {
  set({...state, error});
}

/** Test hook: forget any download between tests. */
export function resetENEMModelDownload() {
  stopListening();
  starting = false;
  stopRequested = false;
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
