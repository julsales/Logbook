import {useId, useState} from 'react';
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

const TYPES: {value: QuizItemType; label: string}[] = [
  {value: 'multiple_choice', label: 'Multiple choice'},
  {value: 'typed', label: 'Typed answer'},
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
          {item ? `Question ${index + 1} of ${total}` : 'New question'}
        </h2>
        {item ? (
          <>
            <button
              className="lb-ib"
              type="button"
              aria-label="Move question up"
              title="Move question up"
              disabled={index <= 0}
              onClick={() => onMove(-1)}
            >
              <Icon name="arrowUp" small />
            </button>
            <button
              className="lb-ib"
              type="button"
              aria-label="Move question down"
              title="Move question down"
              disabled={index >= total - 1}
              onClick={() => onMove(1)}
            >
              <Icon name="arrowDown" small />
            </button>
          </>
        ) : null}
        <button className="lb-ib" type="button" aria-label="Close" title="Close" onClick={onClose}>
          <Icon name="close" small />
        </button>
      </div>

      <div className="lb-seg" role="radiogroup" aria-label="Question type">
        {TYPES.map((type) => (
          <label key={type.value}>
            <input
              type="radio"
              name={`${id}-type`}
              checked={draft.type === type.value}
              onChange={() => change({type: type.value})}
            />
            {type.label}
          </label>
        ))}
      </div>

      <div className="lb-field">
        <label htmlFor={`${id}-prompt`}>Question</label>
        <textarea
          className="lb-in"
          id={`${id}-prompt`}
          rows={3}
          placeholder="What do you want to ask?"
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
          <legend>Alternatives. Select the letter of the correct one.</legend>
          {draft.alternatives.map((entry, at) => {
            const letter = alternativeLetter(at);
            return (
              <div className="lb-qalt" key={at}>
                <label className="lb-qmark" title={`Mark ${letter} as correct`}>
                  <input
                    type="radio"
                    name={`${id}-correct`}
                    aria-label={`${letter} is the correct alternative`}
                    checked={entry.correct}
                    onChange={() => markCorrect(at)}
                  />
                  <span className="lb-qol" aria-hidden="true">
                    {entry.correct ? <Icon name="check" small /> : letter}
                  </span>
                </label>
                <input
                  className="lb-in"
                  type="text"
                  aria-label={`Alternative ${letter}`}
                  placeholder={`Alternative ${letter}`}
                  aria-invalid={errors.alternatives && !entry.text.trim() ? true : undefined}
                  value={entry.text}
                  onChange={(event) => changeAlternative(at, event.target.value)}
                />
                <button
                  className="lb-ib"
                  type="button"
                  aria-label={`Remove alternative ${letter}`}
                  title="Remove alternative"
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
              Add alternative
            </button>
          ) : null}
          <FieldError id={`${id}-alternatives-error`} text={alternativesError} />
        </fieldset>
      ) : (
        <div className="lb-field">
          <label htmlFor={`${id}-answer`}>Answer</label>
          <input
            className="lb-in"
            id={`${id}-answer`}
            type="text"
            placeholder="Capitals and spacing do not matter when it is checked"
            aria-invalid={errors.answer ? true : undefined}
            aria-describedby={errors.answer ? `${id}-answer-error` : undefined}
            value={draft.answer}
            onChange={(event) => change({answer: event.target.value})}
          />
          <FieldError id={`${id}-answer-error`} text={errors.answer} />
        </div>
      )}

      <div className="lb-field">
        <label htmlFor={`${id}-explanation`}>Explanation (optional)</label>
        <textarea
          className="lb-in"
          id={`${id}-explanation`}
          rows={2}
          placeholder="Shown after the answer is checked"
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
          Save
        </button>
        <button className="lb-btn g" type="button" onClick={onClose}>
          Cancel
        </button>
        {item ? (
          <button
            className="lb-ib lb-dlgx"
            type="button"
            aria-label="Delete question"
            title="Delete question"
            onClick={onDelete}
          >
            <Icon name="trash" small />
          </button>
        ) : null}
      </div>
    </Modal>
  );
}
