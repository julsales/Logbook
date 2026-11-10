import {useCallback, useEffect, useState} from 'react';
import {onWailsEvent} from '../lib/wailsEvents';
import {ENEM_MODEL_INSTALLED_EVENT, NO_ENEM_MODEL, loadENEMModel, normalizeModelState, type ENEMModelState} from './enemQuestions';

/**
 * State of the downloadable ENEM predictive model. Every ENEM surface hides
 * itself until `installed`.
 */
export function useENEMModel() {
  const [model, setModel] = useState<ENEMModelState>(NO_ENEM_MODEL);

  const refresh = useCallback(async () => {
    setModel(await loadENEMModel());
  }, []);

  useEffect(() => {
    void refresh();
    return onWailsEvent(ENEM_MODEL_INSTALLED_EVENT, (payload) => setModel(normalizeModelState(payload)));
  }, [refresh]);

  return {...model, refresh};
}
