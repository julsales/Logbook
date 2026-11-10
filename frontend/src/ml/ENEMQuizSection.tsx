import {primaryButton, secondaryButton} from '../components/classes';
import {MLBadge} from './MLBadge';
import type {ENEMGeneration} from './useENEMGeneration';
import {useENEMModel} from './useENEMModel';

type ENEMQuizSectionProps = {
  generation: ENEMGeneration;
  loading: boolean;
  onStartQuiz: () => void;
};

/**
 * The ENEM quiz source on a note's Quiz tab (RF05). Renders nothing until the
 * ENEM predictive model is downloaded. Generation state comes from the quiz
 * panel (useENEMGeneration) so it survives this section unmounting.
 */
export function ENEMQuizSection({generation, loading, onStartQuiz}: ENEMQuizSectionProps) {
  const {installed} = useENEMModel();
  if (!installed) return null;
  const {derivedCount, generating, generate, cancel} = generation;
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
        {generating ? <button className={secondaryButton} type="button" onClick={cancel}>Cancel generation</button> : null}
      </div>
    </section>
  );
}
