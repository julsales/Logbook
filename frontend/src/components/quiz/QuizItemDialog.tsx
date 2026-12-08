import {useId, useState} from 'react';
import {useT} from '../../i18n';
import type {MessageKey} from '../../i18n';
import {
  MAX_ALTERNATIVES,
  MIN_ALTERNATIVES,
  alternativeLetter,
  draftFromItem,
  emptyItemDraft,
  validateItemDraft,
} from '../../lib/quiz';
import type {QuizItem, QuizItemDraft, QuizItemErrors, QuizItemType} from '../../lib/quiz';
import {Icon} from '../ui/Icon';
import {LineField} from '../ui/LineField';
import {Modal} from '../ui/Modal';

type QuizItemDialogProps = {
  /** The question to edit; leave out for a new one. */
  item?: QuizItem;
  /** Where the question is in the quiz, from 0, and how many there are. */
  index: number;
  total: number;
  /** Resolves to an error message, or to nothing when it was saved. */
  onSave: (draft: QuizItemDraft) => Promise<string | void>;
  onMove: (direction: -1 | 1) => void;
  onDelete: () => void;
  onClose: () => void;
};

const TYPES: {value: QuizItemType; label: MessageKey}[] = [
  {value: 'multiple_choice', label: 'quiz.multipleChoice'},
  {value: 'typed', label: 'quiz.typedAnswer'},
];

/** A message under the field it is about. */
function FieldError({id, text}: {id: string; text?: string}) {
  if (!text) return null;
  return (
    <p className="lb-qerr" id={id} role="alert">
      <Icon name="alert" small />
      {text}
    </p>
  );
}

/**
 * One question of a quiz: multiple choice, with 2 to 5 alternatives and one
 * marked correct, or a typed answer. What is missing is said under its field
 * when Save is pressed, and then as the form changes.
 */
export function QuizItemDialog({item, index, total, onSave, onMove, onDelete, onClose}: QuizItemDialogProps) {
  const t = useT();
  const id = useId();
  const [draft, setDraft] = useState<QuizItemDraft>(() => (item ? draftFromItem(item) : emptyItemDraft()));
  const [tried, setTried] = useState(false);
  const [failure, setFailure] = useState('');
  const [busy, setBusy] = useState(false);
  const errors: QuizItemErrors = tried ? validateItemDraft(draft) : {};
  const multipleChoice = draft.type === 'multiple_choice';

  function change(patch: Partial<QuizItemDraft>) {
    setDraft((current) => ({...current, ...patch}));
  }

  function changeAlternative(at: number, text: string) {
    change({alternatives: draft.alternatives.map((entry, position) => (position === at ? {...entry, text} : entry))});
  }

  function markCorrect(at: number) {
    change({alternatives: draft.alternatives.map((entry, position) => ({...entry, correct: position === at}))});
  }

  async function submit() {
    if (busy) return;
    setTried(true);
    setFailure('');
    if (Object.keys(validateItemDraft(draft)).length > 0) return;
    setBusy(true);
    const message = await onSave(draft);
    setBusy(false);
    if (message) setFailure(message);
  }

  const alternativesError = errors.alternatives || errors.correct;

  return (
    <Modal labelledBy={`${id}-title`} onClose={onClose} onSubmit={() => void submit()}>
      <div className="lb-dlgh">
        <h2 className="lb-h2" id={`${id}-title`}>
          {item ? t('quiz.questionOf', {index: index + 1, total}) : t('quiz.newQuestion')}
        </h2>
        {item ? (
          <>
            <button
              className="lb-ib"
              type="button"
              aria-label={t('quiz.moveQuestionUpDialog')}
              title={t('quiz.moveQuestionUpDialog')}
              disabled={index <= 0}
              onClick={() => onMove(-1)}
            >
              <Icon name="arrowUp" small />
            </button>
            <button
              className="lb-ib"
              type="button"
              aria-label={t('quiz.moveQuestionDownDialog')}
              title={t('quiz.moveQuestionDownDialog')}
              disabled={index >= total - 1}
              onClick={() => onMove(1)}
            >
              <Icon name="arrowDown" small />
            </button>
          </>
        ) : null}
        <button
          className="lb-ib"
          type="button"
          aria-label={t('common.close')}
          title={t('common.close')}
          onClick={onClose}
        >
          <Icon name="close" small />
        </button>
      </div>

      <div className="lb-seg" role="radiogroup" aria-label={t('quiz.questionType')}>
        {TYPES.map((type) => (
          <label key={type.value}>
            <input
              type="radio"
              name={`${id}-type`}
              checked={draft.type === type.value}
              onChange={() => change({type: type.value})}
            />
            {t(type.label)}
          </label>
        ))}
      </div>

      <div className="lb-field">
        <label htmlFor={`${id}-prompt`}>{t('quiz.question')}</label>
        <textarea
          className="lb-in"
          id={`${id}-prompt`}
          rows={3}
          placeholder={t('quiz.questionPlaceholder')}
          data-autofocus
          aria-invalid={errors.prompt ? true : undefined}
          aria-describedby={errors.prompt ? `${id}-prompt-error` : undefined}
          value={draft.prompt}
          onChange={(event) => change({prompt: event.target.value})}
        />
        <FieldError id={`${id}-prompt-error`} text={errors.prompt} />
      </div>

      {multipleChoice ? (
        <fieldset className="lb-qalts" aria-describedby={alternativesError ? `${id}-alternatives-error` : undefined}>
          <legend>{t('quiz.alternativesLegend')}</legend>
          {draft.alternatives.map((entry, at) => {
            const letter = alternativeLetter(at);
            return (
              <div className="lb-qalt" key={at}>
                <label className="lb-qmark" title={t('quiz.markCorrect', {letter})}>
                  <input
                    type="radio"
                    name={`${id}-correct`}
                    aria-label={t('quiz.isCorrect', {letter})}
                    checked={entry.correct}
                    onChange={() => markCorrect(at)}
                  />
                  <span className="lb-qol" aria-hidden="true">
                    {entry.correct ? <Icon name="check" small /> : letter}
                  </span>
                </label>
                <LineField
                  className="lb-in"
                  aria-label={t('quiz.alternativeLabel', {letter})}
                  placeholder={t('quiz.alternativeLabel', {letter})}
                  aria-invalid={errors.alternatives && !entry.text.trim() ? true : undefined}
                  value={entry.text}
                  onChange={(text) => changeAlternative(at, text)}
                />
                <button
                  className="lb-ib"
                  type="button"
                  aria-label={t('quiz.removeAlternative', {letter})}
                  title={t('quiz.removeAlternativeTitle')}
                  disabled={draft.alternatives.length <= MIN_ALTERNATIVES}
                  onClick={() => change({alternatives: draft.alternatives.filter((_, position) => position !== at)})}
                >
                  <Icon name="close" small />
                </button>
              </div>
            );
          })}
          {draft.alternatives.length < MAX_ALTERNATIVES ? (
            <button
              className="lb-ln"
              type="button"
              onClick={() => change({alternatives: [...draft.alternatives, {text: '', correct: false}]})}
            >
              <Icon name="plus" small />
              {t('quiz.addAlternative')}
            </button>
          ) : null}
          <FieldError id={`${id}-alternatives-error`} text={alternativesError} />
        </fieldset>
      ) : (
        <div className="lb-field">
          <label htmlFor={`${id}-answer`}>{t('quiz.answer')}</label>
          <LineField
            className="lb-in"
            id={`${id}-answer`}
            placeholder={t('quiz.answerPlaceholder')}
            aria-invalid={errors.answer ? true : undefined}
            aria-describedby={errors.answer ? `${id}-answer-error` : undefined}
            value={draft.answer}
            onChange={(answer) => change({answer})}
          />
          <FieldError id={`${id}-answer-error`} text={errors.answer} />
        </div>
      )}

      <div className="lb-field">
        <label htmlFor={`${id}-explanation`}>{t('quiz.explanation')}</label>
        <textarea
          className="lb-in"
          id={`${id}-explanation`}
          rows={2}
          placeholder={t('quiz.explanationPlaceholder')}
          aria-invalid={errors.explanation ? true : undefined}
          aria-describedby={errors.explanation ? `${id}-explanation-error` : undefined}
          value={draft.explanation}
          onChange={(event) => change({explanation: event.target.value})}
        />
        <FieldError id={`${id}-explanation-error`} text={errors.explanation} />
      </div>

      {failure ? (
        <p className="lb-alert" role="alert">
          {failure}
        </p>
      ) : null}
      <div className="lb-dlga">
        <button className="lb-btn p" type="submit" disabled={busy}>
          {t('common.save')}
        </button>
        <button className="lb-btn g" type="button" onClick={onClose}>
          {t('common.cancel')}
        </button>
        {item ? (
          <button
            className="lb-ib lb-dlgx"
            type="button"
            aria-label={t('quiz.deleteQuestionButton')}
            title={t('quiz.deleteQuestionButton')}
            onClick={onDelete}
          >
            <Icon name="trash" small />
          </button>
        ) : null}
      </div>
    </Modal>
  );
}
