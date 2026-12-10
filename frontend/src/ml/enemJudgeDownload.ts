import {useSyncExternalStore} from 'react';
import {CancelModelPull, StartModelPull} from '../../wailsjs/go/main/App';
import {t} from '../i18n';
import {onWailsEvent} from '../lib/wailsEvents';

type PullPayload = {model?: string; status?: string; completed?: number; total?: number; message?: string};

export type JudgeDownload = {
  stage: 'idle' | 'downloading' | 'done';
  percent: number;
  error: string;
};

type Running = {job: string; stopRequested: boolean; stopListening: () => void};

const idle: JudgeDownload = {stage: 'idle', percent: -1, error: ''};

// The state lives outside the dialog, which can be closed while the download
// goes on, so opening it again shows and stops the same download. Each judge
// has its own: switching the chat model may ask for another one.
const states = new Map<string, JudgeDownload>();
const running = new Map<string, Running>();
const subscribers = new Set<() => void>();

function read(model: string): JudgeDownload {
  return states.get(model) ?? idle;
}

function set(model: string, next: JudgeDownload) {
  states.set(model, next);
  subscribers.forEach((notify) => notify());
}

function finish(model: string, next: JudgeDownload) {
  running.get(model)?.stopListening();
  running.delete(model);
  set(model, next);
}

export async function startJudgeDownload(model: string) {
  if (running.has(model)) return;
  const current: Running = {job: '', stopRequested: false, stopListening: () => {}};
  running.set(model, current);
  set(model, {...idle, stage: 'downloading'});
  current.stopListening = onWailsEvent<PullPayload>('model:pull', (payload) => {
    if (payload?.model !== model) return;
    const status = String(payload.status ?? '');
    if (status === 'done') return finish(model, {...idle, stage: 'done'});
    if (status === 'canceled') return finish(model, idle);
    if (status === 'error') return finish(model, {...idle, error: payload.message || t('ml.judgeFailed')});
    const total = Number(payload.total ?? 0);
    const percent = total > 0 ? Math.round((Number(payload.completed ?? 0) / total) * 100) : -1;
    set(model, {...read(model), percent});
  });
  try {
    current.job = String((await StartModelPull(model)) ?? '');
    if (current.stopRequested) cancelJudgeDownload(model);
  } catch (err) {
    finish(model, {...idle, error: err instanceof Error ? err.message : t('ml.judgeFailed')});
  }
}

export function cancelJudgeDownload(model: string) {
  const current = running.get(model);
  if (!current) return;
  current.stopRequested = true;
  if (current.job) void Promise.resolve(CancelModelPull(current.job)).catch(() => {});
}

/** The app reports the model missing, so a finished download is old news: it may have been removed since. */
export function forgetFinishedDownload(model: string) {
  if (read(model).stage === 'done') set(model, idle);
}

/** Test hook: forget any download between tests. */
export function resetJudgeDownload() {
  running.forEach((current) => current.stopListening());
  running.clear();
  states.clear();
}

export function useJudgeDownload(model: string): JudgeDownload {
  return useSyncExternalStore(
    (notify) => {
      subscribers.add(notify);
      return () => subscribers.delete(notify);
    },
    () => read(model),
  );
}
