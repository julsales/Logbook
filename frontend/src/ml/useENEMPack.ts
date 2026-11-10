import {useCallback, useEffect, useState} from 'react';
import {onWailsEvent} from '../lib/wailsEvents';
import {ENEM_IMPORT_DONE_EVENT, loadDatasetCount} from './enemQuestions';

/**
 * Whether the optional ENEM pack is installed in the current workspace, i.e.
 * whether any ENEM question is stored. Every ML surface hides itself until it is.
 */
export function useENEMPack() {
  const [questions, setQuestions] = useState(0);
  const [loaded, setLoaded] = useState(false);

  const refresh = useCallback(async () => {
    const count = await loadDatasetCount();
    setQuestions(count);
    setLoaded(true);
  }, []);

  useEffect(() => {
    void refresh();
    return onWailsEvent<{questions?: number}>(ENEM_IMPORT_DONE_EVENT, (payload) => {
      setQuestions(Number(payload?.questions ?? 0));
      setLoaded(true);
    });
  }, [refresh]);

  return {questions, installed: questions > 0, loaded, refresh};
}
