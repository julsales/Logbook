import {useEffect, useId, useRef} from 'react';
import {useT} from '../../i18n';
import {shortDate} from '../../lib/notebooks';
import {promptText, questionOriginLabel} from '../../lib/quiz';
import type {QuizAttempt, QuizQuestionResult} from '../../lib/quiz';
import {Icon} from '../ui/Icon';

type QuizResultProps = {
  attempt: QuizAttempt;
  /** True when this is an older attempt opened from the list. */
  past?: boolean;
  busy?: boolean;
  onRetake: () => void;
  onDone?: () => void;
};

/** What the student wrote or chose, as text. */
function given(question: QuizQuestionResult): string {
  if (question.type === 'multiple_choice') return question.alternatives[question.chosenIndex]?.text ?? '';
  return question.userAnswer;
}

/** The score in the hand, then each question with its result. */
export function QuizResult({attempt, past = false, busy = false, onRetake, onDone}: QuizResultProps) {
  const t = useT();
  const headingId = useId();
  const headingRef = useRef<HTMLHeadingElement>(null);
  const date = shortDate(attempt.completedAt);

  useEffect(() => {
    headingRef.current?.focus();
  }, [attempt.id]);

  return (
    <section className="lb-qcard" aria-labelledby={headingId}>
      <h1 className="lb-qrh" id={headingId} ref={headingRef} tabIndex={-1}>
        {past ? t('quiz.resultTitlePast') : t('quiz.resultTitle')}
      </h1>
      <p className="lb-qsc" aria-label={t('quiz.scoreLabel', {score: attempt.score, total: attempt.total})}>
        {attempt.score} / {attempt.total}
      </p>
      {past && date ? <p className="lb-lbl">{t('quiz.takenOn', {date})}</p> : null}
      {attempt.questions.length > 0 ? (
        <ul className="lb-qres" aria-label={t('quiz.questions')}>
          {attempt.questions.map((question) => {
            const answered = given(question);
            const origin = questionOriginLabel(question.origin);
            return (
              <li className={question.correct ? 'ok' : 'no'} key={question.id}>
                <Icon name={question.correct ? 'check' : 'close'} small />
                <div>
                  <span>
                    <span className="lb-vh">
                      {question.correct ? t('quiz.correctPrefix') : t('quiz.incorrectPrefix')}
                    </span>
                    {question.correct ? promptText(question.prompt, question.answer) : promptText(question.prompt)}
                  </span>
                  {origin ? (
                    <span className="lb-qmeta">
                      <span className="lb-fctag">{origin}</span>
                    </span>
                  ) : null}
                  {question.correct ? null : (
                    <span className="lb-lbl">
                      {answered ? t('quiz.youAnswered', {answer: answered}) : t('quiz.noAnswer')}
                      {t('quiz.theAnswerIsFull', {answer: question.answer})}
                    </span>
                  )}
                </div>
              </li>
            );
          })}
        </ul>
      ) : null}
      <div className="lb-sca">
        <button className="lb-btn" type="button" disabled={busy} onClick={onRetake}>
          <Icon name="undo" small />
          {t('quiz.retake')}
        </button>
        {onDone ? (
          <button className="lb-btn p" type="button" onClick={onDone}>
            {t('quiz.done')}
          </button>
        ) : null}
      </div>
    </section>
  );
}
