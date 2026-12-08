import {useEffect, useState} from 'react';
import {StudyIndicators as fetchStudyIndicators} from '../../wailsjs/go/main/App';
import {useT} from '../i18n';
import {areaLabel} from './enemQuestions';
import {flashcardSurface} from '../components/studyClasses';
import {MLBadge} from './MLBadge';
import {useENEMModel} from './useENEMModel';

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

export function percent(value: number, count: number): string {
  if (count <= 0) return '—';
  return `${Math.round(value * 100)}%`;
}

const cell = 'px-3 py-2 text-[0.8125rem] text-[var(--text)] tabular-nums';
const head = 'px-3 py-2 text-left text-[0.625rem] font-semibold uppercase tracking-[0.08em] text-[var(--text-muted)]';

/** RF12: learner indicators per ENEM area over the student's real use. Hidden until the ENEM model is downloaded. */
export function StudyIndicators() {
  const t = useT();
  const {installed} = useENEMModel();
  const [report, setReport] = useState<StudyReport | null>(null);

  useEffect(() => {
    let cancelled = false;
    try {
      void Promise.resolve(fetchStudyIndicators())
        .then((raw) => {
          if (!cancelled) setReport(normalizeReport(raw));
        })
        .catch(() => {});
    } catch {
      // Binding unavailable (tests, early boot): the panel simply stays hidden.
    }
    return () => {
      cancelled = true;
    };
  }, []);

  if (!installed || !report || (report.areas.length === 0 && report.fsrs.reviews === 0)) return null;

  const {fsrs} = report;
  return (
    <section className={`${flashcardSurface} w-full max-w-[640px]`} aria-label={t('ml.indicators')}>
      <p className="m-0 mb-3 flex items-center gap-1.5 text-[0.75rem] font-semibold uppercase tracking-[0.08em] text-[var(--text-muted)]">{t('ml.indicatorsTitle')} <MLBadge /></p>
      {report.areas.length > 0 ? (
        <table className="w-full border-collapse">
          <thead>
            <tr className="border-b border-[var(--border)]">
              <th className={head} scope="col">{t('ml.area')}</th>
              <th className={head} scope="col" title={t('ml.retentionTitle')}>{t('ml.retention')}</th>
              <th className={head} scope="col" title={t('ml.retrievabilityTitle')}>{t('ml.retrievability')}</th>
              <th className={head} scope="col" title={t('ml.quizAccuracyTitle')}>{t('ml.quizAccuracy')}</th>
            </tr>
          </thead>
          <tbody>
            {report.areas.map((area) => (
              <tr className="border-b border-[var(--border)] last:border-b-0" key={area.area}>
                <th className={`${cell} text-left font-semibold`} scope="row">{areaLabel(area.area)}</th>
                <td className={cell}>{percent(area.retention, area.reviews)}<span className="text-[var(--text-muted)]"> · {area.reviews}</span></td>
                <td className={cell}>{percent(area.meanRetrievability, area.reviews)}<span className="text-[var(--text-muted)]"> · {t('ml.cardsCount', {count: area.cards})}</span></td>
                <td className={cell}>{percent(area.quizAccuracy, area.quizAnswered)}<span className="text-[var(--text-muted)]"> · {area.quizAnswered}</span></td>
              </tr>
            ))}
          </tbody>
        </table>
      ) : null}
      <p className="m-0 mt-3 text-[0.75rem] text-[var(--text-secondary)]">
        {fsrs.reviews > 0
          ? t('ml.fsrsLoss', {
              logLoss: fsrs.logLoss.toFixed(3),
              constantLogLoss: fsrs.constantLogLoss.toFixed(3),
              count: fsrs.reviews,
              better: fsrs.logLoss < fsrs.constantLogLoss ? t('ml.fsrsBetter') : '',
            })
          : t('ml.fsrsNeeds')}
      </p>
    </section>
  );
}
