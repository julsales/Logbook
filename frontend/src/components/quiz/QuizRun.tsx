import {useCallback, useEffect, useRef, useState} from 'react';
import {
  CompleteQuiz,
  GetQuizAttempt,
  StartENEMQuiz,
  StartQuiz,
  StartQuizAttempt,
  SubmitQuizAnswer,
  SubmitQuizChoice,
} from '../../../wailsjs/go/main/App';
import {
  alternativeForKey,
  alternativeLetter,
  errorMessage,
  normalizeAttempt,
  normalizeAttemptStart,
  normalizeQuestionResult,
} from '../../lib/quiz';
import type {QuizAttempt, QuizAttemptStart, QuizQuestionResult} from '../../lib/quiz';
import {areaLabel} from '../../ml/enemQuestions';
import {Icon} from '../ui/Icon';
import {QuizQuestion} from './QuizQuestion';
import {QuizResult} from './QuizResult';

/** What to run: a saved quiz, one of the one-step starts, or an old result. */
export type QuizRunSource =
  | {kind: 'quiz'; quizId: number}
  /** The offline quiz that blanks a word of the note. */
  | {kind: 'offline'}
  /** The note's questions derived from ENEM. */
  | {kind: 'enem'}
  /** An attempt something else already started, as the app returned it. */
  | {kind: 'started'; start: unknown}
  | {kind: 'result'; attemptId: number};

type QuizRunProps = {
  noteId: number;
  source: QuizRunSource;
  onError?: (message: string) => void;
  onExit?: () => void;
  /** Opens the note the question came from. */
  onOpenNote?: () => void;
};

async function begin(noteId: number, source: QuizRunSource): Promise<unknown> {
  if (source.kind === 'quiz') return StartQuizAttempt(source.quizId);
  if (source.kind === 'offline') return StartQuiz(noteId);
  if (source.kind === 'enem') return StartENEMQuiz(noteId);
  if (source.kind === 'started') return source.start;
  return null;
}

/**
 * Taking a quiz: one question on the sheet, a bar of right and wrong, the
 * checked answer with its explanation, then the result. Keys 1 to 5 or A to E
 * choose an alternative and Enter checks it, then moves on.
 */
export function QuizRun({noteId, source, onError, onExit, onOpenNote}: QuizRunProps) {
  const [run, setRun] = useState<QuizAttemptStart | null>(null);
  const [index, setIndex] = useState(0);
  const [results, setResults] = useState<Record<number, QuizQuestionResult>>({});
  const [choice, setChoice] = useState(-1);
  const [answer, setAnswer] = useState('');
  const [attempt, setAttempt] = useState<QuizAttempt | null>(null);
  const [loading, setLoading] = useState(true);
  const [failed, setFailed] = useState('');
  const [busy, setBusy] = useState(false);
  const [announcement, setAnnouncement] = useState('');
  const busyRef = useRef(false);
  const cardRef = useRef<HTMLElement>(null);
  const inputRef = useRef<HTMLInputElement>(null);
  const nextRef = useRef<HTMLButtonElement>(null);
  const onErrorRef = useRef(onError);
  onErrorRef.current = onError;

  const question = run?.questions[index] ?? null;
  const result = question ? results[question.id] : undefined;
  const last = run ? index + 1 >= run.questions.length : false;
  const past = source.kind === 'result';

  const fail = useCallback((err: unknown, fallback: string) => {
    onErrorRef.current?.(errorMessage(err, fallback));
  }, []);

  const open = useCallback((started: QuizAttemptStart) => {
    setRun(started);
    setIndex(0);
    setResults({});
    setChoice(-1);
    setAnswer('');
    setAttempt(null);
    setAnnouncement('');
  }, []);

  // One mount is one run: the screen that shows it gives each run its own key.
  // The start is kept, so an effect that runs twice does not start two attempts.
  const startRef = useRef<Promise<unknown> | null>(null);
  useEffect(() => {
    let active = true;
    startRef.current ??=
      source.kind === 'result' ? Promise.resolve(GetQuizAttempt(source.attemptId)) : begin(noteId, source);
    startRef.current
      .then((raw) => {
        if (!active) return;
        if (source.kind === 'result') {
          setAttempt(normalizeAttempt(raw));
          return;
        }
        const started = normalizeAttemptStart(raw);
        if (!started) throw new Error('The quiz started, but it has no questions.');
        open(started);
      })
      .catch((err) => {
        if (!active) return;
        const text = errorMessage(err, 'Could not start the quiz.');
        setFailed(text);
        onErrorRef.current?.(text);
      })
      .finally(() => {
        if (active) setLoading(false);
      });
    return () => {
      active = false;
    };
    // The source of a run does not change; a new run is a new mount.
  }, []);

  // Focus follows the step: the field or the sheet of a new question, then
  // the button that moves on once the answer was checked.
  const questionId = question?.id;
  const isChecked = Boolean(result);
  useEffect(() => {
    if (questionId === undefined || loading) return;
    if (isChecked) nextRef.current?.focus();
    else (inputRef.current ?? cardRef.current)?.focus();
  }, [questionId, isChecked, loading]);

  const guarded = useCallback(async (action: () => Promise<void>) => {
    if (busyRef.current) return;
    busyRef.current = true;
    setBusy(true);
    try {
      await action();
    } finally {
      busyRef.current = false;
      setBusy(false);
    }
  }, []);

  const canCheck = Boolean(
    question && !result && (question.type === 'multiple_choice' ? choice >= 0 : answer.trim() !== ''),
  );

  const check = useCallback(() => {
    if (!run || !question || !canCheck) return;
    void guarded(async () => {
      try {
        const raw =
          question.type === 'multiple_choice'
            ? await SubmitQuizChoice(run.attemptId, question.id, choice)
            : await SubmitQuizAnswer(run.attemptId, question.id, answer);
        const checked = normalizeQuestionResult(raw);
        setResults((current) => ({...current, [question.id]: checked}));
        setAnnouncement(checked.correct ? 'Correct.' : `Not quite. The answer is ${checked.answer}.`);
      } catch (err) {
        fail(err, 'Could not check the answer.');
      }
    });
  }, [run, question, canCheck, choice, answer, guarded, fail]);

  const advance = useCallback(() => {
    if (!run || !result) return;
    if (!last) {
      setIndex((current) => current + 1);
      setChoice(-1);
      setAnswer('');
      setAnnouncement('');
      return;
    }
    void guarded(async () => {
      try {
        const completed = normalizeAttempt(await CompleteQuiz(run.attemptId));
        // The checked questions are already here if the app sent none back.
        const questions =
          completed.questions.length > 0
            ? completed.questions
            : run.questions.map((entry) => results[entry.id]).filter(Boolean);
        setAttempt({...completed, quizId: completed.quizId || run.quizId, questions});
      } catch (err) {
        fail(err, 'Could not finish the quiz.');
      }
    });
  }, [run, result, last, results, guarded, fail]);

  const retake = useCallback(() => {
    const quizId = attempt?.quizId || run?.quizId || (source.kind === 'quiz' ? source.quizId : 0);
    void guarded(async () => {
      try {
        const raw = quizId ? await StartQuizAttempt(quizId) : await begin(noteId, source);
        const started = normalizeAttemptStart(raw);
        if (!started) throw new Error('The quiz has no questions.');
        open(started);
      } catch (err) {
        fail(err, 'Could not start the quiz again.');
      }
    });
  }, [attempt, run, source, noteId, guarded, open, fail]);

  useEffect(() => {
    if (!question || attempt) return;
    const current = question;
    function onKeyDown(event: KeyboardEvent) {
      if (event.defaultPrevented || event.ctrlKey || event.metaKey || event.altKey) return;
      const target = event.target instanceof HTMLElement ? event.target : null;
      // A text field keeps its keys; it sends Enter itself.
      if (target?.isContentEditable || target?.closest('textarea, select, input:not([type="radio"])')) return;
      if (event.key === 'Enter') {
        // A focused button or link answers Enter itself.
        if (target?.closest('button, a[href]')) return;
        event.preventDefault();
        if (result) advance();
        else check();
        return;
      }
      if (result || current.type !== 'multiple_choice') return;
      const picked = alternativeForKey(event.key, current.alternatives.length);
      if (picked < 0) return;
      event.preventDefault();
      setChoice(picked);
    }
    window.addEventListener('keydown', onKeyDown);
    return () => window.removeEventListener('keydown', onKeyDown);
  }, [question, attempt, result, advance, check]);

  if (loading) {
    return (
      <div className="lb-focus fdone">
        <p className="lb-lbl" role="status">
          {past ? 'Opening the result…' : 'Starting the quiz…'}
        </p>
      </div>
    );
  }

  if (attempt) {
    return (
      <div className="lb-focus">
        <QuizResult attempt={attempt} past={past && !run} busy={busy} onRetake={retake} onDone={onExit} />
      </div>
    );
  }

  if (!run || !question) {
    return (
      <div className="lb-focus fdone">
        <h1 className="lb-h1">This quiz could not start</h1>
        <p className="lb-lbl" role="alert">
          {failed || 'There are no questions to answer.'}
        </p>
        {onExit ? (
          <button className="lb-btn p" type="button" onClick={onExit}>
            Back to the note
          </button>
        ) : null}
      </div>
    );
  }

  const total = run.questions.length;
  const multipleChoice = question.type === 'multiple_choice';
  const count = question.alternatives.length;
  const position = `Question ${index + 1} of ${total}`;

  return (
    <div className="lb-focus">
      <h1 className="lb-vh">Quiz</h1>
      <div className="lb-fh">
        {onExit ? (
          <button className="lb-btn g" type="button" onClick={onExit}>
            <Icon name="close" small />
            Exit
          </button>
        ) : (
          <span />
        )}
        <p className="lb-lbl">
          {position}
          {question.area ? ` · ENEM ${areaLabel(question.area)}` : ''}
        </p>
      </div>
      <ol className="lb-qt" aria-hidden="true">
        {run.questions.map((entry, at) => {
          const done = results[entry.id];
          const state = done ? (done.correct ? 'ok' : 'no') : at === index ? 'cur' : '';
          return <li className={state || undefined} key={entry.id} />;
        })}
      </ol>
      <section className="lb-qcard" ref={cardRef} tabIndex={-1} aria-label={`Quiz question, ${position}`}>
        <QuizQuestion
          key={question.id}
          question={question}
          result={result}
          choice={choice}
          answer={answer}
          disabled={busy}
          inputRef={inputRef}
          onChoose={setChoice}
          onAnswer={setAnswer}
          onSubmit={check}
        />

        {result ? (
          <div className="lb-qfb">
            <p className={`lb-qv ${result.correct ? 'ok' : 'no'}`}>
              <Icon name={result.correct ? 'check' : 'close'} small />
              {result.correct ? 'Correct' : 'Not quite'}
            </p>
            {!multipleChoice ? (
              <p>
                {result.correct ? 'Answer: ' : 'The answer is '}
                <b>{result.answer}</b>
              </p>
            ) : null}
            {result.explanation ? <p>{result.explanation}</p> : null}
            {onOpenNote ? (
              <button className="lb-ln" type="button" onClick={onOpenNote}>
                <Icon name="note" small />
                See it in the note
              </button>
            ) : null}
          </div>
        ) : multipleChoice ? (
          <p className="lb-lbl">
            Press <kbd className="lb-kbd">1</kbd> to <kbd className="lb-kbd">{count}</kbd> or{' '}
            <kbd className="lb-kbd">A</kbd> to <kbd className="lb-kbd">{alternativeLetter(count - 1)}</kbd> to choose,
            then <kbd className="lb-kbd">Enter</kbd> to check.
          </p>
        ) : null}

        <div className="lb-sca">
          {result ? (
            <button ref={nextRef} className="lb-btn p" type="button" disabled={busy} onClick={advance}>
              {last ? 'See result' : 'Next question'}
              <Icon name={last ? 'check' : 'arrowRight'} small />
            </button>
          ) : (
            <button className="lb-btn p" type="button" disabled={busy || !canCheck} onClick={check}>
              Check answer
            </button>
          )}
        </div>
      </section>
      <p className="lb-vh" role="status" aria-live="polite">
        {announcement}
      </p>
    </div>
  );
}
