import {useId, useState} from 'react';
import {useT} from '../../i18n';
import type {MessageKey} from '../../i18n';
import type {QuizItemType} from '../../lib/quiz';
import {Icon} from '../ui/Icon';
import {Modal} from '../ui/Modal';

type GenerateQuizDialogProps = {
  onCreate: (type: QuizItemType) => void;
  onClose: () => void;
};

const TYPES: {value: QuizItemType; label: MessageKey; hint: MessageKey}[] = [
  {value: 'multiple_choice', label: 'quiz.multipleChoice', hint: 'quiz.generateChoiceHint'},
  {value: 'typed', label: 'quiz.openAnswer', hint: 'quiz.generateOpenHint'},
];

/** Asks which type of question the model should write, multiple choice first. */
export function GenerateQuizDialog({onCreate, onClose}: GenerateQuizDialogProps) {
  const t = useT();
  const id = useId();
  const [type, setType] = useState<QuizItemType>('multiple_choice');
  const chosen = TYPES.find((entry) => entry.value === type) ?? TYPES[0];

  return (
    <Modal labelledBy={`${id}-title`} onClose={onClose} onSubmit={() => onCreate(type)}>
      <div className="lb-dlgh">
        <h2 className="lb-h2" id={`${id}-title`}>
          {t('quiz.generateQuiz')}
        </h2>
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
      <div className="lb-seg" role="radiogroup" aria-label={t('quiz.questionType')} aria-describedby={`${id}-hint`}>
        {TYPES.map((entry) => (
          <label key={entry.value}>
            <input
              type="radio"
              name={`${id}-type`}
              data-autofocus={entry.value === 'multiple_choice' ? true : undefined}
              checked={type === entry.value}
              onChange={() => setType(entry.value)}
            />
            {t(entry.label)}
          </label>
        ))}
      </div>
      <p className="lb-lbl" id={`${id}-hint`}>
        {t(chosen.hint)}
      </p>
      <div className="lb-dlga">
        <button className="lb-btn p" type="submit">
          <Icon name="sparkle" small />
          {t('quiz.generateQuiz')}
        </button>
        <button className="lb-btn g" type="button" onClick={onClose}>
          {t('common.cancel')}
        </button>
      </div>
    </Modal>
  );
}
