import {useId} from 'react';
import type {RefObject} from 'react';
import {useT} from '../../i18n';
import {alternativeLetter, hasBlank, splitBlank} from '../../lib/quiz';
import type {QuizQuestionResult, QuizQuestionView} from '../../lib/quiz';
import {Icon} from '../ui/Icon';

type QuizQuestionProps = {
  question: QuizQuestionView;
  /** Set once the answer was checked. */
  result?: QuizQuestionResult;
  choice: number;
  answer: string;
  disabled?: boolean;
  /** The field of a typed question, so focus can go to it. */
  inputRef: RefObject<HTMLInputElement>;
  onChoose: (index: number) => void;
  onAnswer: (value: string) => void;
  onSubmit: () => void;
};

/** Questions this long are written smaller, so the sheet still fits. */
const LONG_PROMPT = 180;

/**
 * One question on the sheet: alternatives A to E, a blank inside the
 * sentence, or a line to type the answer. After the check the same sheet
 * shows which was right and which was chosen, with colour, icon and text.
 */
export function QuizQuestion({
  question,
  result,
  choice,
  answer,
  disabled = false,
  inputRef,
  onChoose,
  onAnswer,
  onSubmit,
}: QuizQuestionProps) {
  const t = useT();
  const groupName = useId();
  const answerId = useId();
  const promptClass = `lb-qq${question.prompt.length > LONG_PROMPT ? ' long' : ''}`;
  const checked = Boolean(result);
  const verdict = result ? (result.correct ? ' ok' : ' no') : '';

  function onEnter(event: {key: string; preventDefault: () => void}) {
    if (event.key !== 'Enter') return;
    event.preventDefault();
    onSubmit();
  }

  if (question.type === 'multiple_choice') {
    return (
      <>
        <p className={promptClass}>{question.prompt}</p>
        {result ? (
          <ul className="lb-qos" aria-label={t('quiz.answers')}>
            {question.alternatives.map((text, index) => {
              const correct = Boolean(result.alternatives[index]?.correct);
              const chosen = result.chosenIndex === index;
              const state = correct ? 'ok' : chosen ? 'no' : 'off';
              return (
                <li className={`lb-qo ${state}`} key={index}>
                  <span className="lb-qol">{alternativeLetter(index)}</span>
                  <span>{text}</span>
                  {correct ? (
                    <span className="lb-qom">
                      <Icon name="check" small />
                      {chosen ? t('quiz.yourAnswerCorrect') : t('quiz.correct')}
                    </span>
                  ) : chosen ? (
                    <span className="lb-qom">
                      <Icon name="close" small />
                      {t('quiz.yourAnswer')}
                    </span>
                  ) : null}
                </li>
              );
            })}
          </ul>
        ) : (
          <div className="lb-qos" role="radiogroup" aria-label={t('quiz.answers')}>
            {question.alternatives.map((text, index) => (
              <label className="lb-qo" key={index}>
                <input
                  type="radio"
                  name={groupName}
                  aria-label={`${alternativeLetter(index)}: ${text}`}
                  checked={choice === index}
                  disabled={disabled}
                  onChange={() => onChoose(index)}
                />
                <span className="lb-qol" aria-hidden="true">
                  {alternativeLetter(index)}
                </span>
                <span>{text}</span>
              </label>
            ))}
          </div>
        )}
      </>
    );
  }

  if (hasBlank(question.prompt)) {
    const {before, after} = splitBlank(question.prompt);
    return (
      <p className={promptClass}>
        {before}
        <input
          ref={inputRef}
          className={`lb-qbl${verdict}`}
          type="text"
          aria-label={t('quiz.missingWord')}
          autoComplete="off"
          spellCheck={false}
          value={answer}
          disabled={disabled || checked}
          onChange={(event) => onAnswer(event.target.value)}
          onKeyDown={onEnter}
        />
        {after}
      </p>
    );
  }

  return (
    <>
      <p className={promptClass}>{question.prompt}</p>
      <div className="lb-field lb-qans">
        <label htmlFor={answerId}>{t('quiz.yourAnswer')}</label>
        <input
          ref={inputRef}
          className="lb-in"
          id={answerId}
          type="text"
          autoComplete="off"
          value={answer}
          disabled={disabled || checked}
          onChange={(event) => onAnswer(event.target.value)}
          onKeyDown={onEnter}
        />
      </div>
    </>
  );
}
