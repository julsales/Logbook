import {useCallback, useEffect, useState} from 'react';
import {
  CancelOperation,
  RunningENEMGeneration,
  SelectedChatModel,
  StartENEMGeneration,
} from '../../wailsjs/go/main/App';
import {onWailsEvent} from '../lib/wailsEvents';
import {ENEM_GENERATION_DONE_EVENT, ENEM_GENERATION_ERROR_EVENT, loadDerivedQuestions} from './enemQuestions';
import {t} from '../i18n';

export type ENEMGeneration = {
  derivedCount: number;
  generating: boolean;
  generate: () => Promise<void>;
  cancel: () => void;
};

/**
 * Generation state for a note's ENEM-derived questions. The Quiz tab owns it
 * rather than the ENEM section, because the section unmounts while a quiz is
 * running and a failure in that window must still reach the user. The job
 * outlives the tab, so a tab opened again asks whether one is running.
 */
export function useENEMGeneration(noteId: number, onError?: (message: string) => void): ENEMGeneration {
  const [derivedCount, setDerivedCount] = useState(0);
  const [job, setJob] = useState<string | null>(null);

  const refresh = useCallback(async () => {
    const derived = await loadDerivedQuestions(noteId);
    setDerivedCount(derived.length);
  }, [noteId]);

  useEffect(() => {
    let current = true;
    setJob(null);
    void refresh();
    void Promise.resolve(RunningENEMGeneration(noteId))
      .then((running) => {
        if (current && running) setJob(running);
      })
      .catch(() => {});
    return () => {
      current = false;
    };
  }, [noteId, refresh]);

  useEffect(() => {
    const offDone = onWailsEvent<{noteId?: number}>(ENEM_GENERATION_DONE_EVENT, (payload) => {
      if (Number(payload?.noteId) !== noteId) return;
      setJob(null);
      void refresh();
    });
    const offError = onWailsEvent<{noteId?: number; message?: string}>(ENEM_GENERATION_ERROR_EVENT, (payload) => {
      if (Number(payload?.noteId) !== noteId) return;
      setJob(null);
      if (payload?.message !== 'canceled') onError?.(payload?.message || t('ml.enemGenerationFailed'));
    });
    return () => {
      offDone();
      offError();
    };
  }, [noteId, onError, refresh]);

  const generate = useCallback(async () => {
    try {
      const model = await SelectedChatModel();
      setJob(await StartENEMGeneration(noteId, model));
    } catch (err) {
      onError?.(err instanceof Error ? err.message : t('ml.enemGenerateFailed'));
    }
  }, [noteId, onError]);

  const cancel = useCallback(() => {
    if (!job) return;
    void Promise.resolve(CancelOperation(job)).catch(() => {});
    setJob(null);
  }, [job]);

  return {derivedCount, generating: job != null, generate, cancel};
}
