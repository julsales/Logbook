import {useEffect, useState} from 'react';
import {onWailsEvent} from '../../lib/wailsEvents';
import type {ModelDownload} from './Today';

type PullPayload = {
  model?: string;
  status?: string;
  completed?: number;
  total?: number;
  next?: string;
};

/** The model download running in the background, or null when there is none. */
export function useModelDownload(): ModelDownload | null {
  const [download, setDownload] = useState<ModelDownload | null>(null);

  useEffect(
    () =>
      onWailsEvent<PullPayload>('model:pull', (payload) => {
        const model = String(payload?.model ?? '');
        const status = String(payload?.status ?? '');
        if (!model) return;
        if (status === 'done' && payload?.next) {
          setDownload({model: String(payload.next), percent: -1});
          return;
        }
        if (status === 'done' || status === 'canceled' || status === 'error') {
          setDownload(null);
          return;
        }
        const completed = Number(payload?.completed ?? 0);
        const total = Number(payload?.total ?? 0);
        setDownload({model, percent: total > 0 ? Math.round((completed / total) * 100) : -1});
      }),
    [],
  );

  return download;
}
