import {useCallback, useEffect, useState} from 'react';
import {CancelOperation, SelectedChatModel, StartENEMGeneration} from '../../wailsjs/go/main/App';
import {primaryButton, secondaryButton} from '../components/classes';
import {onWailsEvent} from '../lib/wailsEvents';
import {ENEM_GENERATION_DONE_EVENT, ENEM_GENERATION_ERROR_EVENT, loadDerivedQuestions} from './enemQuestions';
import {MLBadge} from './MLBadge';
import {useENEMModel} from './useENEMModel';

type ENEMQuizSectionProps = {
  noteId: number;
  loading: boolean;
  onStartQuiz: () => void;
  onError?: (message: string) => void;
};

/**
 * The ENEM quiz source on a note's Quiz tab (RF05). Renders nothing until the
 * ENEM predictive model is downloaded.
 */
export function ENEMQuizSection({noteId, loading, onStartQuiz, onError}: ENEMQuizSectionProps) {
  const {installed} = useENEMModel();
  const [derivedCount, setDerivedCount] = useState(0);
  const [generationJob, setGenerationJob] = useState<string | null>(null);

  const refresh = useCallback(async () => {
    const derived = await loadDerivedQuestions(noteId);
    setDerivedCount(derived.length);
  }, [noteId]);

  useEffect(() => {
    setGenerationJob(null);
    void refresh();
  }, [refresh]);

  useEffect(() => {
    const offDone = onWailsEvent<{noteId?: number}>(ENEM_GENERATION_DONE_EVENT, (payload) => {
      if (Number(payload?.noteId) !== noteId) return;
      setGenerationJob(null);
      void refresh();
    });
    const offError = onWailsEvent<{noteId?: number; message?: string}>(ENEM_GENERATION_ERROR_EVENT, (payload) => {
      if (Number(payload?.noteId) !== noteId) return;
      setGenerationJob(null);
      if (payload?.message !== 'canceled') onError?.(payload?.message || 'ENEM question generation failed.');
    });
    return () => {
      offDone();
      offError();
    };
  }, [noteId, onError, refresh]);

  async function generate() {
    try {
      const model = await SelectedChatModel();
      setGenerationJob(await StartENEMGeneration(noteId, model));
    } catch (err) {
      onError?.(err instanceof Error ? err.message : 'Could not generate ENEM questions.');
    }
  }

  function cancelGeneration() {
    if (!generationJob) return;
    void Promise.resolve(CancelOperation(generationJob)).catch(() => {});
    setGenerationJob(null);
  }

  if (!installed) return null;
  const generating = generationJob != null;
  return (
    <section className="mt-6 border-t border-[var(--border)] pt-4" aria-label="Questões do ENEM">
      <p className="m-0 mb-2 flex items-center gap-1.5 text-[0.75rem] font-semibold uppercase tracking-[0.08em] text-[var(--text-muted)]">Questões do ENEM <MLBadge /></p>
      <p className="m-0 mb-3 text-[0.8125rem] text-[var(--text-secondary)]">
        {derivedCount > 0
          ? `${derivedCount} question${derivedCount === 1 ? '' : 's'} derived from ENEM for this note by the selected local model (synthetic).`
          : 'No ENEM-derived questions for this note yet. Generate them with the selected local model.'}
      </p>
      <div className="flex flex-wrap gap-2">
        <button className={primaryButton} disabled={loading || derivedCount === 0} type="button" onClick={onStartQuiz}>Questões do ENEM</button>
        <button className={secondaryButton} disabled={generating} type="button" onClick={() => { void generate(); }}>{generating ? 'Generating…' : 'Generate from ENEM questions'}</button>
        {generating ? <button className={secondaryButton} type="button" onClick={cancelGeneration}>Cancel generation</button> : null}
      </div>
    </section>
  );
}
