import {useState} from 'react';
import {CompleteQuiz, StartQuiz, SubmitQuizAnswer} from '../../wailsjs/go/main/App';
import {flashcardSurface} from './studyClasses';
import {primaryButton, secondaryButton} from './classes';
import type {QuizAttempt, QuizQuestion} from './types';

type QuizPanelProps = {
  noteId: number;
  onError?: (message: string) => void;
};

function normalizeQuestion(raw: Record<string, unknown>): QuizQuestion {
  return {
    id: Number(raw.id ?? raw.ID ?? 0),
    attemptId: Number(raw.attemptId ?? raw.AttemptID ?? 0),
    prompt: String(raw.prompt ?? raw.Prompt ?? ''),
    answer: String(raw.answer ?? raw.Answer ?? ''),
    userAnswer: String(raw.userAnswer ?? raw.UserAnswer ?? ''),
    correct: Boolean(raw.correct ?? raw.Correct ?? false),
    sortOrder: Number(raw.sortOrder ?? raw.SortOrder ?? 0),
  };
}

function normalizeAttempt(raw: Record<string, unknown>): QuizAttempt {
  return {
    id: Number(raw.id ?? raw.ID ?? 0),
    noteId: Number(raw.noteId ?? raw.NoteID ?? 0),
    score: Number(raw.score ?? raw.Score ?? 0),
    total: Number(raw.total ?? raw.Total ?? 0),
    completedAt: String(raw.completedAt ?? raw.CompletedAt ?? ''),
  };
}

export function QuizPanel({noteId, onError}: QuizPanelProps) {
  const [attemptId, setAttemptId] = useState<number | null>(null);
  const [questions, setQuestions] = useState<QuizQuestion[]>([]);
  const [index, setIndex] = useState(0);
  const [answer, setAnswer] = useState('');
  const [feedback, setFeedback] = useState<string | null>(null);
  const [result, setResult] = useState<QuizAttempt | null>(null);
  const [loading, setLoading] = useState(false);

  async function begin() {
    setLoading(true);
    setResult(null);
    setFeedback(null);
    try {
      const started = await StartQuiz(noteId) as unknown as {attempt?: Record<string, unknown>; questions?: Record<string, unknown>[]; Attempt?: Record<string, unknown>; Questions?: Record<string, unknown>[]};
      const attempt = normalizeAttempt((started.attempt ?? started.Attempt ?? {}) as Record<string, unknown>);
      const qs = (started.questions ?? started.Questions ?? []).map((item) => normalizeQuestion(item as Record<string, unknown>));
      setAttemptId(attempt.id);
      setQuestions(qs);
      setIndex(0);
      setAnswer('');
    } catch (err) {
      onError?.(err instanceof Error ? err.message : 'Could not start quiz.');
    } finally {
      setLoading(false);
    }
  }

  async function submitCurrent() {
    if (attemptId == null) return;
    const question = questions[index];
    if (!question) return;
    setLoading(true);
    try {
      const updated = await SubmitQuizAnswer(attemptId, question.id, answer);
      const normalized = normalizeQuestion(updated as unknown as Record<string, unknown>);
      const nextQuestions = [...questions];
      nextQuestions[index] = normalized;
      setQuestions(nextQuestions);
      setFeedback(normalized.correct ? 'Correct' : 'Incorrect');
      if (index + 1 >= questions.length) {
        const completed = await CompleteQuiz(attemptId);
        setResult(normalizeAttempt(completed as unknown as Record<string, unknown>));
      } else {
        setIndex(index + 1);
        setAnswer('');
        setFeedback(null);
      }
    } catch (err) {
      onError?.(err instanceof Error ? err.message : 'Could not submit answer.');
    } finally {
      setLoading(false);
    }
  }

  const current = questions[index];

  if (result) {
    return (
      <div className={`${flashcardSurface} mx-auto max-w-[720px] text-center`}>
        <p className="m-0 text-[1.125rem] text-[var(--text)]">Quiz complete</p>
        <p className="mt-2 text-[2rem] font-semibold text-[var(--warning)]">{result.score} / {result.total}</p>
        <button className={`${secondaryButton} mt-4`} type="button" onClick={() => { void begin(); }}>Retake</button>
      </div>
    );
  }

  if (!attemptId || !current) {
    return (
      <div className={`${flashcardSurface} mx-auto max-w-[720px]`}>
        <p className="m-0 mb-4 text-[0.9375rem] text-[var(--text-secondary)]">Generate a quick practice quiz from this note&apos;s flashcards or headings.</p>
        <button className={primaryButton} disabled={loading} type="button" onClick={() => { void begin(); }}>{loading ? 'Starting...' : 'Start quiz'}</button>
      </div>
    );
  }

  return (
    <div className={`${flashcardSurface} mx-auto max-w-[720px]`}>
      <p className="m-0 text-[0.75rem] font-semibold uppercase tracking-[0.08em] text-[var(--text-muted)]">Question {index + 1} of {questions.length}</p>
      <p className="mt-3 mb-4 text-[1rem] leading-relaxed text-[var(--text)]">{current.prompt}</p>
      <input
        className="mb-3 w-full rounded-[6px] border border-[var(--border)] bg-[var(--surface)] px-3 py-2 text-sm text-[var(--text)] outline-none focus:border-[var(--warning)]"
        value={answer}
        aria-label="Your answer"
        onChange={(event) => setAnswer(event.target.value)}
        onKeyDown={(event) => { if (event.key === 'Enter') void submitCurrent(); }}
      />
      {feedback ? <p className="m-0 mb-3 text-[0.8125rem] text-[var(--text-secondary)]">{feedback}</p> : null}
      <button className={primaryButton} disabled={loading || !answer.trim()} type="button" onClick={() => { void submitCurrent(); }}>
        {index + 1 >= questions.length ? 'Finish quiz' : 'Next question'}
      </button>
    </div>
  );
}
