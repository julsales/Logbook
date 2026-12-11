import {useEffect, useState} from 'react';
import {StudyIndicators as fetchStudyIndicators} from '../../wailsjs/go/main/App';
import {useT} from '../i18n';
import {areaLabel} from './enemQuestions';
import {Metric, percent} from '../components/study/Metric';
import {Loading, SkeletonRows} from '../components/ui/Skeleton';
import {MLBadge} from './MLBadge';

export type AreaIndicator = {
  area: string;
  cards: number;
  reviews: number;
  retention: number;
  meanRetrievability: number;
  quizAnswered: number;
  quizCorrect: number;
  quizAccuracy: number;
};

export type StudyReport = {
  areas: AreaIndicator[];
  fsrs: {reviews: number; logLoss: number; constantLogLoss: number; real: boolean};
  real: boolean;
};

function normalizeReport(raw: unknown): StudyReport | null {
  if (!raw || typeof raw !== 'object') return null;
  const rec = raw as Record<string, unknown>;
  const fsrs = (rec.fsrs ?? {}) as Record<string, unknown>;
  return {
    areas: ((rec.areas ?? []) as Record<string, unknown>[]).map((area) => ({
      area: String(area.area ?? ''),
      cards: Number(area.cards ?? 0),
      reviews: Number(area.reviews ?? 0),
      retention: Number(area.retention ?? 0),
      meanRetrievability: Number(area.meanRetrievability ?? 0),
      quizAnswered: Number(area.quizAnswered ?? 0),
      quizCorrect: Number(area.quizCorrect ?? 0),
      quizAccuracy: Number(area.quizAccuracy ?? 0),
    })),
    fsrs: {
      reviews: Number(fsrs.reviews ?? 0),
      logLoss: Number(fsrs.logLoss ?? 0),
      constantLogLoss: Number(fsrs.constantLogLoss ?? 0),
      real: Boolean(fsrs.real ?? true),
    },
    real: Boolean(rec.real ?? true),
  };
}

/** The rate of every area together, weighing each area by how much it counted. */
function overall(areas: AreaIndicator[], rate: (area: AreaIndicator) => number, count: (area: AreaIndicator) => number) {
  const total = areas.reduce((sum, area) => sum + count(area), 0);
  const part = areas.reduce((sum, area) => sum + rate(area) * count(area), 0);
  return {total, rate: total > 0 ? part / total : 0};
}

function Cell({value, count}: {value: string; count: string}) {
  return (
    <td>
      {value}
      <span className="lb-lbl"> · {count}</span>
    </td>
  );
}

function Areas({areas}: {areas: AreaIndicator[]}) {
  const t = useT();
  return (
    <section className="lb-stl" aria-labelledby="enem-areas">
      <div className="lb-stlh">
        <h2 id="enem-areas">{t('ml.byArea')}</h2>
      </div>
      <div className="lb-mtw">
        <table className="lb-mtb">
          <thead>
            <tr>
              <th scope="col">{t('ml.area')}</th>
              <th scope="col" title={t('ml.retentionTitle')}>{t('ml.retention')}</th>
              <th scope="col" title={t('ml.retrievabilityTitle')}>{t('ml.retrievability')}</th>
              <th scope="col" title={t('ml.quizAccuracyTitle')}>{t('ml.quizAccuracy')}</th>
            </tr>
          </thead>
          <tbody>
            {areas.map((area) => (
              <tr key={area.area}>
                <th scope="row">{areaLabel(area.area)}</th>
                <Cell value={percent(area.retention, area.reviews)} count={t('ml.reviewsCount', {count: area.reviews})} />
                <Cell value={percent(area.meanRetrievability, area.reviews)} count={t('ml.cardsCount', {count: area.cards})} />
                <Cell
                  value={percent(area.quizAccuracy, area.quizAnswered)}
                  count={t('ml.answersCount', {correct: area.quizCorrect, count: area.quizAnswered})}
                />
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </section>
  );
}

function Report({report}: {report: StudyReport}) {
  const t = useT();
  const {areas, fsrs} = report;
  const quiz = overall(areas, (area) => area.quizAccuracy, (area) => area.quizAnswered);
  const reviews = overall(areas, (area) => area.retention, (area) => area.reviews);
  const correct = areas.reduce((sum, area) => sum + area.quizCorrect, 0);
  return (
    <>
      {areas.length > 0 ? (
        <>
          <div className="lb-mts">
            <Metric
              label={t('ml.quizAccuracy')}
              value={percent(quiz.rate, quiz.total)}
              hint={t('ml.answersCount', {correct, count: quiz.total})}
            />
            <Metric
              label={t('ml.retention')}
              value={percent(reviews.rate, reviews.total)}
              hint={t('ml.reviewsCount', {count: reviews.total})}
            />
            <Metric label={t('ml.enemCards')} value={areas.reduce((sum, area) => sum + area.cards, 0)} />
          </div>
          <Areas areas={areas} />
        </>
      ) : (
        <p className="lb-lbl">{t('ml.indicatorsEmpty')}</p>
      )}
      <p className="lb-lbl">
        {fsrs.reviews > 0
          ? t('ml.fsrsLoss', {
              logLoss: fsrs.logLoss.toFixed(3),
              constantLogLoss: fsrs.constantLogLoss.toFixed(3),
              count: fsrs.reviews,
              better: fsrs.logLoss < fsrs.constantLogLoss ? t('ml.fsrsBetter') : '',
            })
          : t('ml.fsrsNeeds')}
      </p>
    </>
  );
}

/** RF12: the ENEM page of Study, the learner's indicators per ENEM area over real use. */
export function StudyIndicators() {
  const t = useT();
  const [report, setReport] = useState<StudyReport | null>(null);
  const [failed, setFailed] = useState(false);

  useEffect(() => {
    let cancelled = false;
    fetchStudyIndicators()
      .then((raw) => {
        if (!cancelled) setReport(normalizeReport(raw));
      })
      .catch(() => {
        if (!cancelled) setFailed(true);
      });
    return () => {
      cancelled = true;
    };
  }, []);

  return (
    <div className="lb-scroll">
      <section className="lb-page" aria-label={t('ml.indicators')}>
        <header className="lb-ph">
          <div className="lb-pht">
            <h1 className="lb-h1">{t('ml.indicatorsTitle')}</h1>
            <p className="lb-lbl">
              {t('ml.indicatorsLead')} <MLBadge />
            </p>
          </div>
        </header>
        {report ? (
          <Report report={report} />
        ) : failed ? (
          <p className="lb-lbl">{t('ml.indicatorsFailed')}</p>
        ) : (
          <Loading label={t('study.metricsReading')}>
            <SkeletonRows rows={4} />
          </Loading>
        )}
      </section>
    </div>
  );
}
