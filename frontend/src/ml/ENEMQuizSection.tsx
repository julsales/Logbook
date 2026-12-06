import {useT} from '../i18n';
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
  const t = useT();
  const {installed} = useENEMModel();
  if (!installed) return null;
  const {derivedCount, generating, generate, cancel} = generation;
  return (
    <section className="lb-qsec lb-qenem" aria-label={t('ml.enemSection')}>
      <p className="lb-eyebrow">
        {t('ml.enemSection')} <MLBadge />
      </p>
      <p className="lb-lbl">{derivedCount > 0 ? t('ml.enemDerived', {count: derivedCount}) : t('ml.enemNone')}</p>
      <div className="lb-dlga">
        <button className="lb-btn" disabled={loading || derivedCount === 0} type="button" onClick={onStartQuiz}>
          {t('ml.enemSection')}
        </button>
        <button
          className="lb-btn g"
          disabled={generating}
          type="button"
          onClick={() => {
            void generate();
          }}
        >
          {generating ? t('ml.generating') : t('ml.generateFromEnem')}
        </button>
        {generating ? (
          <button className="lb-btn g" type="button" onClick={cancel}>
            {t('ml.cancelGeneration')}
          </button>
        ) : null}
      </div>
    </section>
  );
}
