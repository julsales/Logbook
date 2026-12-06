import {useId, useState} from 'react';
import {StartQuizAttempt} from '../../../wailsjs/go/main/App';
import {countLabel} from '../../lib/notebooks';
import {errorMessage, itemTypeLabel, promptText} from '../../lib/quiz';
import {areaLabel} from '../../ml/enemQuestions';
import {Icon} from '../ui/Icon';
import {cancelQuizGeneration, confirmQuizDraft, dismissQuizDraft, useQuizGeneration} from './quizGeneration';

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
  const headingId = useId();
  const {job, kind, draft, rejected, error} = useQuizGeneration(noteId);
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
        setStartError(`The quiz is saved in the Quiz tab, but it did not start. ${errorMessage(err, '')}`.trim());
      }
    } catch (err) {
      setStartError(errorMessage(err, 'Could not save the quiz.'));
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

  const problem = startError || error;
  if (!job && !draft && !problem) return null;

  return (
    <section className="lb-ps" aria-labelledby={headingId}>
      <div className="lb-psh">
        <h2 id={headingId}>Suggested quiz</h2>
        {draft ? <span className="lb-lbl">Not started yet</span> : null}
      </div>

      {job ? (
        <p className="lb-pwork" aria-live="polite">
          <span className="lb-spin" aria-hidden="true" />
          {kind === 'enem' ? 'Writing an ENEM quiz…' : 'Writing a quiz…'}
          <button className="lb-btn" type="button" onClick={() => cancelQuizGeneration(noteId)}>
            Stop
          </button>
        </p>
      ) : null}

      {problem ? (
        <p className="lb-alert" role="alert">
          {problem}
        </p>
      ) : null}

      {draft ? (
        <>
          <p className="lb-lbl">
            {countLabel(draft.items.length, 'question')} from this note. Answers stay hidden until you check them.
          </p>
          {rejected > 0 ? (
            <p className="lb-lbl" role="status">
              {rejected === 1
                ? '1 question the model wrote was left out: it did not pass the check.'
                : `${rejected} questions the model wrote were left out: they did not pass the check.`}
            </p>
          ) : null}
          <ol className="lb-qpv" aria-label="Questions of the suggested quiz">
            {draft.items.map((item, index) => (
              <li key={index}>
                <span>{promptText(item.prompt)}</span>
                <span className="lb-lbl">
                  {itemTypeLabel(item.type, item.prompt)}
                  {item.area ? ` · ENEM ${areaLabel(item.area)}` : ''}
                </span>
              </li>
            ))}
          </ol>
          <div className="lb-sca">
            <button className="lb-btn g" type="button" disabled={busy} onClick={() => void dismiss()}>
              <Icon name="close" small />
              Dismiss
            </button>
            <button className="lb-btn p" type="button" disabled={busy} onClick={() => void start()}>
              <Icon name="quiz" small />
              Start quiz
            </button>
          </div>
        </>
      ) : null}
    </section>
  );
}
