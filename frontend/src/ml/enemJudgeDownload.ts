import {useSyncExternalStore} from 'react';
import {CancelModelPull, StartModelPull} from '../../wailsjs/go/main/App';
import {t} from '../i18n';
import {onWailsEvent} from '../lib/wailsEvents';

type PullPayload = {model?: string; status?: string; completed?: number; total?: number; message?: string};

export type JudgeDownload = {
  model: string;
  stage: 'idle' | 'downloading' | 'done';
  percent: number;
  error: string;
};

const idle: JudgeDownload = {model: '', stage: 'idle', percent: -1, error: ''};

// The state lives outside the dialog, which can be closed while the download
// goes on, so opening it again shows and stops the same download.
let state: JudgeDownload = idle;
let job = '';
let stopRequested = false;
const subscribers = new Set<() => void>();
let stopListening: (() => void) | null = null;

function set(next: JudgeDownload) {
  state = next;
  subscribers.forEach((notify) => notify());
}

function finish(next: JudgeDownload) {
  stopListening?.();
  stopListening = null;
  job = '';
  set(next);
}

export async function startJudgeDownload(model: string) {
  if (state.stage === 'downloading') return;
  stopListening?.();
  stopRequested = false;
  set({model, stage: 'downloading', percent: -1, error: ''});
  stopListening = onWailsEvent<PullPayload>('model:pull', (payload) => {
    if (payload?.model !== model) return;
    const status = String(payload.status ?? '');
    if (status === 'done') return finish({...idle, model, stage: 'done'});
    if (status === 'canceled') return finish(idle);
    if (status === 'error') return finish({...idle, model, error: payload.message || t('ml.judgeFailed')});
    const total = Number(payload.total ?? 0);
    set({...state, percent: total > 0 ? Math.round((Number(payload.completed ?? 0) / total) * 100) : -1});
  });
  try {
    job = String((await StartModelPull(model)) ?? '');
    if (stopRequested) cancelJudgeDownload();
  } catch (err) {
    finish({...idle, model, error: err instanceof Error ? err.message : t('ml.judgeFailed')});
  }
}

export function cancelJudgeDownload() {
  if (state.stage !== 'downloading') return;
  stopRequested = true;
  if (job) void Promise.resolve(CancelModelPull(job)).catch(() => {});
}

/** Test hook: forget any download between tests. */
export function resetJudgeDownload() {
  stopListening?.();
  stopListening = null;
  job = '';
  stopRequested = false;
  state = idle;
}

export function useJudgeDownload(): JudgeDownload {
  return useSyncExternalStore(
    (notify) => {
      subscribers.add(notify);
      return () => subscribers.delete(notify);
    },
    () => state,
  );
}
