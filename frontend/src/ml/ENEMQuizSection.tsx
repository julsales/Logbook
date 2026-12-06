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
 * ENEM predictive model is downloaded. Generation state comes from the Quiz
 * tab (useENEMGeneration) so it survives this section unmounting.
 */
export function ENEMQuizSection({generation, loading, onStartQuiz}: ENEMQuizSectionProps) {
  const {installed} = useENEMModel();
  if (!installed) return null;
  const {derivedCount, generating, generate, cancel} = generation;
  return (
    <section className="lb-qsec lb-qenem" aria-label="Questões do ENEM">
      <p className="lb-eyebrow">
        Questões do ENEM <MLBadge />
      </p>
      <p className="lb-lbl">
        {derivedCount > 0
          ? `${derivedCount} question${derivedCount === 1 ? '' : 's'} derived from ENEM for this note by the selected local model (synthetic).`
          : 'No ENEM-derived questions for this note yet. Generate them with the selected local model.'}
      </p>
      <div className="lb-dlga">
        <button className="lb-btn" disabled={loading || derivedCount === 0} type="button" onClick={onStartQuiz}>
          Questões do ENEM
        </button>
        <button
          className="lb-btn g"
          disabled={generating}
          type="button"
          onClick={() => {
            void generate();
          }}
        >
          {generating ? 'Generating…' : 'Generate from ENEM questions'}
        </button>
        {generating ? (
          <button className="lb-btn g" type="button" onClick={cancel}>
            Cancel generation
          </button>
        ) : null}
      </div>
    </section>
  );
}
