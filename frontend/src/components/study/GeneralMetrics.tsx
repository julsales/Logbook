import {useEffect, useRef, useState} from 'react';
import {StudyMetrics} from '../../../wailsjs/go/main/App';
import type {studymetrics} from '../../../wailsjs/go/models';
import {t as translate, useT} from '../../i18n';
import {shortDate} from '../../lib/notebooks';
import {Loading, SkeletonRows} from '../ui/Skeleton';
import {Metric, percent} from './Metric';

/** "10 Dec" for a local date; noon keeps the time zone from moving it a day. */
function dayLabel(date: string): string {
  return shortDate(`${date}T12:00:00`);
}

function Activity({days}: {days: studymetrics.Day[]}) {
  const t = useT();
  if (days.length === 0) return null;
  const total = days.reduce((sum, day) => sum + day.reviews, 0);
  const most = Math.max(1, ...days.map((day) => day.reviews));
  return (
    <section className="lb-stl" aria-labelledby="metrics-activity">
      <div className="lb-stlh">
        <h2 id="metrics-activity">{t('study.activity')}</h2>
        <span className="lb-lbl">{t('study.reviewCount', {count: total})}</span>
      </div>
      <ul className="lb-days">
        {days.map((day) => {
          const label = t('study.reviewsOn', {date: dayLabel(day.date), count: day.reviews});
          return (
            <li key={day.date} title={label}>
              <span className="lb-vh">{label}</span>
              <span
                className={`lb-dayb${day.reviews === 0 ? ' none' : ''}`}
                aria-hidden="true"
                style={{height: `${(day.reviews / most) * 100}%`}}
              />
            </li>
          );
        })}
      </ul>
      <div className="lb-lbl lb-dayx" aria-hidden="true">
        <span>{dayLabel(days[0].date)}</span>
        <span>{dayLabel(days[days.length - 1].date)}</span>
      </div>
    </section>
  );
}

/** The student's metrics over the whole workspace. */
export function GeneralMetrics({onError}: {onError?: (message: string) => void}) {
  const t = useT();
  const [report, setReport] = useState<studymetrics.Report | null>(null);
  const [failed, setFailed] = useState(false);
  const onErrorRef = useRef(onError);
  onErrorRef.current = onError;

  useEffect(() => {
    let active = true;
    StudyMetrics()
      .then((read) => {
        if (active) setReport(read);
      })
      .catch((err) => {
        if (!active) return;
        setFailed(true);
        onErrorRef.current?.(err instanceof Error && err.message ? err.message : translate('study.metricsFailed'));
      });
    return () => {
      active = false;
    };
  }, []);

  return (
    <div className="lb-scroll">
      <div className="lb-page">
        <header className="lb-ph">
          <div className="lb-pht">
            <h1 className="lb-h1">{t('study.metricsTitle')}</h1>
            <p className="lb-lbl">{t('study.metricsLead')}</p>
          </div>
        </header>
        {report ? (
          <>
            <div className="lb-mts">
              <Metric
                label={t('study.streak')}
                value={t('study.dayCount', {count: report.streakDays})}
                hint={t('study.studyDays', {count: report.studyDays})}
              />
              <Metric
                label={t('study.cards')}
                value={report.cards}
                hint={t('study.cardsReviewed', {count: report.reviewedCards})}
              />
              <Metric label={t('study.reviews')} value={report.reviews} hint={t('study.reviewsHint')} />
              <Metric
                label={t('study.retention')}
                value={percent(report.retention, report.reviews)}
                hint={t('study.retentionHint')}
              />
              <Metric
                label={t('study.retrievability')}
                value={percent(report.meanRetrievability, report.reviewedCards)}
                hint={t('study.retrievabilityHint')}
              />
              <Metric
                label={t('study.quizAccuracy')}
                value={percent(report.quizAccuracy, report.quizAnswered)}
                hint={t('study.quizAccuracyHint', {
                  correct: report.quizCorrect,
                  answered: report.quizAnswered,
                  done: report.quizzesDone,
                })}
              />
            </div>
            <Activity days={report.activity ?? []} />
          </>
        ) : failed ? (
          <p className="lb-lbl">{t('study.metricsFailed')}</p>
        ) : (
          <Loading label={t('study.metricsReading')}>
            <SkeletonRows rows={4} />
          </Loading>
        )}
      </div>
    </div>
  );
}
