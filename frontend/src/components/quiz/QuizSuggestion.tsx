import {useId, useState} from 'react';
import {StartQuizAttempt} from '../../../wailsjs/go/main/App';
import {t as translate, useT} from '../../i18n';
import {errorMessage, itemTypeLabel, promptText, questionOriginLabel} from '../../lib/quiz';
import {areaLabel} from '../../ml/enemQuestions';
import {Icon} from '../ui/Icon';
import {Skeleton, TypingDots} from '../ui/Skeleton';
import {
  cancelQuizGeneration,
  confirmQuizDraft,
  dismissQuizDraft,
  dismissQuizDraftItem,
  keepQuizDraftItem,
  useQuizGeneration,
  type QuizProgress,
} from './quizGeneration';

/** Maps ENEM deriving (0–20%) and checking (20–98%) onto one progress bar. */
function enemProgressPercent(progress: QuizProgress): number | null {
  if (progress.phase === 'starting' || progress.total <= 0) return null;
  const ratio = Math.min(1, Math.max(0, progress.current / progress.total));
  if (progress.phase === 'deriving') return Math.max(4, Math.round(ratio * 20));
  return Math.min(98, 20 + Math.round(ratio * 78));
}

function enemStageLabel(progress: QuizProgress, t: ReturnType<typeof useT>): string {
  if (progress.total <= 0) return '';
  if (progress.phase === 'deriving') {
    return t('quiz.enemPhaseDeriving', {current: progress.current, total: progress.total});
  }
  if (progress.phase === 'checking') {
    return t('quiz.enemPhaseChecking', {current: progress.current, total: progress.total});
  }
  return '';
}

function enemEtaLabel(progress: QuizProgress, t: ReturnType<typeof useT>): string {
  const sec = progress.etaSeconds;
  if (sec === null) {
    return progress.phase === 'checking' ? t('quiz.enemEtaEstimating') : t('quiz.enemEstimatedInitial');
  }
  if (sec <= 10) return t('quiz.enemEtaAlmostDone');
  const roundedSec = Math.ceil(sec / 5) * 5;
  if (roundedSec < 60) return t('quiz.enemEtaSeconds', {seconds: roundedSec});
  const minutes = Math.max(1, Math.round(sec / 60));
  return minutes === 1 ? t('quiz.enemEtaOneMinute') : t('quiz.enemEtaMinutes', {minutes});
}

type QuizSuggestionProps = {
  noteId: number;
  /** The suggested quiz was saved and its attempt started. */
  onStarted?: (start: unknown) => void;
  /** The suggested quiz was saved; the Quiz tab has a new quiz. */
  onSaved?: () => void;
};

/**
 * The quiz the model wrote, in the AI panel, before it is a quiz: its
 * questions and the type of each, never an answer. Start quiz saves it and
 * starts an attempt; Dismiss deletes it.
 */
export function QuizSuggestion({noteId, onStarted, onSaved}: QuizSuggestionProps) {
  const t = useT();
  const headingId = useId();
  const {job, kind, progress, draft, rejected, error} = useQuizGeneration(noteId);
  const [busy, setBusy] = useState(false);
  const [startError, setStartError] = useState('');

  async function start() {
    if (busy) return;
    setBusy(true);
    setStartError('');
    try {
      const saved = await confirmQuizDraft(noteId);
      onSaved?.();
      try {
        onStarted?.(await StartQuizAttempt(saved.id));
      } catch (err) {
        setStartError(translate('quiz.savedNotStarted', {detail: errorMessage(err, '')}).trim());
      }
    } catch (err) {
      setStartError(errorMessage(err, translate('quiz.saveQuizFailed')));
    } finally {
      setBusy(false);
    }
  }

  async function accept() {
    if (busy) return;
    setBusy(true);
    setStartError('');
    try {
      await confirmQuizDraft(noteId);
      onSaved?.();
    } catch (err) {
      setStartError(errorMessage(err, translate('quiz.saveQuizFailed')));
    } finally {
      setBusy(false);
    }
  }

  async function dismiss() {
    if (busy) return;
    setBusy(true);
    setStartError('');
    await dismissQuizDraft(noteId);
    setBusy(false);
  }

  async function keepItem(itemId: number) {
    if (busy) return;
    setBusy(true);
    setStartError('');
    try {
      await keepQuizDraftItem(noteId, itemId);
      onSaved?.();
    } catch (err) {
      setStartError(errorMessage(err, translate('quiz.keepQuestionFailed')));
    } finally {
      setBusy(false);
    }
  }

  async function dismissItem(itemId: number) {
    if (busy) return;
    setBusy(true);
    setStartError('');
    try {
      await dismissQuizDraftItem(noteId, itemId);
    } catch (err) {
      setStartError(errorMessage(err, translate('quiz.dismissQuestionFailed')));
    } finally {
      setBusy(false);
    }
  }

  const problem = startError || error;
  if (!job && !draft && !problem) return null;

  const enemPercent = kind === 'enem' && progress ? enemProgressPercent(progress) : null;
  const enemStage = kind === 'enem' && progress ? enemStageLabel(progress, t) : '';
  const enemEta = kind === 'enem' && progress ? enemEtaLabel(progress, t) : '';

  return (
    <section className="lb-ps" aria-labelledby={headingId}>
      <div className="lb-psh">
        <h2 id={headingId}>{t('quiz.suggestedQuiz')}</h2>
        {draft ? <span className="lb-lbl">{t('quiz.notStarted')}</span> : null}
      </div>

      {job ? (
        <div className="lb-pgen" data-testid="quiz-suggestion-working">
          <div className="lb-pwork" role="status" aria-live="polite">
            <TypingDots />
            <span>{kind === 'enem' ? t('quiz.writingEnem') : t('quiz.writingQuiz')}</span>
            <button className="lb-btn" type="button" onClick={() => cancelQuizGeneration(noteId)}>
              {t('quiz.stop')}
            </button>
          </div>
          {kind === 'enem' && progress ? (
            <div className="lb-qprog" data-testid="enem-quiz-progress">
              <div
                className={enemPercent === null ? 'lb-progt ind' : 'lb-progt'}
                role="progressbar"
                aria-label={t('quiz.writingEnem')}
                aria-valuemin={0}
                aria-valuemax={100}
                aria-valuenow={enemPercent ?? undefined}
              >
                <span className="lb-progv" style={enemPercent === null ? undefined : {width: `${enemPercent}%`}} />
              </div>
              <div className="lb-qprogm lb-lbl">
                {enemStage ? <span>{enemStage}</span> : null}
                <span>{enemEta}</span>
              </div>
            </div>
          ) : (
            <Skeleton lines={4} />
          )}
        </div>
      ) : null}

      {problem ? (
        <p className="lb-alert" role="alert">
          {problem}
        </p>
      ) : null}

      {draft ? (
        <>
          <p className="lb-lbl">
            {t('quiz.fromThisNote', {questions: t('common.question', {count: draft.items.length})})}
          </p>
          {rejected > 0 ? (
            <p className="lb-lbl" role="status">
              {rejected === 1 ? t('quiz.leftOutOne') : t('quiz.leftOutMany', {count: rejected})}
            </p>
          ) : null}
          <ol className="lb-qpv" aria-label={t('quiz.suggestedQuestions')}>
            {draft.items.map((item, index) => {
              const origin = questionOriginLabel(item.origin);
              return (
                <li key={item.id || index}>
                  <span>{promptText(item.prompt)}</span>
                  <div className="lb-qpvf">
                    <span className="lb-qmeta lb-lbl">
                      <span>
                        {itemTypeLabel(item.type, item.prompt)}
                        {item.area ? ` · ${t('ml.enemArea', {area: areaLabel(item.area)})}` : ''}
                      </span>
                      {origin ? <span className="lb-fctag">{origin}</span> : null}
                    </span>
                    {item.id > 0 ? (
                      <div className="lb-qpva">
                        <button
                          className="lb-ib del"
                          type="button"
                          disabled={busy}
                          aria-label={t('quiz.dismissQuestion', {index: index + 1})}
                          title={t('quiz.dismiss')}
                          onClick={() => void dismissItem(item.id)}
                        >
                          <Icon name="close" small />
                        </button>
                        <button
                          className="lb-ib ok"
                          type="button"
                          disabled={busy}
                          aria-label={t('quiz.keepQuestion', {index: index + 1})}
                          title={t('quiz.keep')}
                          onClick={() => void keepItem(item.id)}
                        >
                          <Icon name="check" small />
                        </button>
                      </div>
                    ) : null}
                  </div>
                </li>
              );
            })}
          </ol>
          <div className="lb-sca">
            <button className="lb-btn g" type="button" disabled={busy} onClick={() => void dismiss()}>
              <Icon name="close" small />
              {t('quiz.dismiss')}
            </button>
            <button className="lb-btn" type="button" disabled={busy} onClick={() => void accept()}>
              <Icon name="check" small />
              {t('quiz.acceptAll')}
            </button>
            <button className="lb-btn p" type="button" disabled={busy} onClick={() => void start()}>
              <Icon name="quiz" small />
              {t('quiz.startQuiz')}
            </button>
          </div>
        </>
      ) : null}
    </section>
  );
}
