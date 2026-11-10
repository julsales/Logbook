import {useCallback, useEffect, useState} from 'react';
import {CancelOperation, CompleteQuiz, SelectedChatModel, StartENEMGeneration, StartENEMQuiz, StartQuiz, SubmitQuizAnswer} from '../../wailsjs/go/main/App';
import {flashcardSurface} from './studyClasses';
import {primaryButton, secondaryButton} from './classes';
import {escapeHtml} from './renderMarkdown';
import {ENEM_GENERATION_DONE_EVENT, ENEM_GENERATION_ERROR_EVENT, loadDatasetCount, loadDerivedQuestions} from './enemQuestions';
import {onWailsEvent} from '../lib/wailsEvents';
import type {QuizAttempt, QuizQuestion} from './types';

type QuizPanelProps = {
  noteId: number;
  initialQuiz?: unknown;
  onError?: (message: string) => void;
  onExit?: () => void;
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
    area: String(raw.area ?? raw.Area ?? '') || undefined,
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

function normalizeQuizStart(raw: unknown): {attempt: QuizAttempt; questions: QuizQuestion[]} | null {
  if (!raw || typeof raw !== 'object') return null;
  const rec = raw as Record<string, unknown>;
  const quiz = (rec.quiz ?? rec.Quiz ?? rec) as Record<string, unknown>;
  const attemptRaw = quiz.attempt ?? quiz.Attempt;
  const questionsRaw = quiz.questions ?? quiz.Questions;
  if (!attemptRaw || typeof attemptRaw !== 'object' || !Array.isArray(questionsRaw) || questionsRaw.length === 0) {
    return null;
  }
  return {
    attempt: normalizeAttempt(attemptRaw as Record<string, unknown>),
    questions: questionsRaw.map((item) => normalizeQuestion(item as Record<string, unknown>)),
  };
}

type QuizSource = 'note' | 'enem';

export function QuizPanel({noteId, initialQuiz, onError, onExit}: QuizPanelProps) {
  const [attemptId, setAttemptId] = useState<number | null>(null);
  const [questions, setQuestions] = useState<QuizQuestion[]>([]);
  const [index, setIndex] = useState(0);
  const [answer, setAnswer] = useState('');
  const [feedback, setFeedback] = useState<string | null>(null);
  const [result, setResult] = useState<QuizAttempt | null>(null);
  const [loading, setLoading] = useState(false);
  const [awaitingFinish, setAwaitingFinish] = useState(false);
  const [source, setSource] = useState<QuizSource>('note');
  const [datasetCount, setDatasetCount] = useState(0);
  const [enemCount, setEnemCount] = useState(0);
  const [generationJob, setGenerationJob] = useState<string | null>(null);

  const refreshENEM = useCallback(async () => {
    const [count, derived] = await Promise.all([loadDatasetCount(), loadDerivedQuestions(noteId)]);
    setDatasetCount(count);
    setEnemCount(derived.length);
  }, [noteId]);

  useEffect(() => {
    setAttemptId(null);
    setQuestions([]);
    setIndex(0);
    setAnswer('');
    setFeedback(null);
    setResult(null);
    setLoading(false);
    setAwaitingFinish(false);
    setSource('note');
    setGenerationJob(null);
    void refreshENEM();
    const started = normalizeQuizStart(initialQuiz);
    if (!started) return;
    setAttemptId(started.attempt.id);
    setQuestions(started.questions);
  }, [noteId, initialQuiz, refreshENEM]);

  useEffect(() => {
    const offDone = onWailsEvent<{noteId?: number; stored?: number}>(ENEM_GENERATION_DONE_EVENT, (payload) => {
      if (Number(payload?.noteId) !== noteId) return;
      setGenerationJob(null);
      void refreshENEM();
    });
    const offError = onWailsEvent<{noteId?: number; message?: string}>(ENEM_GENERATION_ERROR_EVENT, (payload) => {
      if (Number(payload?.noteId) !== noteId) return;
      setGenerationJob(null);
      if (payload?.message !== 'canceled') onError?.(payload?.message || 'ENEM question generation failed.');
    });
    return () => {
      offDone();
      offError();
    };
  }, [noteId, onError, refreshENEM]);

  async function begin(from: QuizSource = source) {
    setLoading(true);
    setResult(null);
    setFeedback(null);
    setAwaitingFinish(false);
    setSource(from);
    try {
      const start = from === 'enem' ? StartENEMQuiz(noteId) : StartQuiz(noteId);
      const started = await start as unknown as {attempt?: Record<string, unknown>; questions?: Record<string, unknown>[]; Attempt?: Record<string, unknown>; Questions?: Record<string, unknown>[]};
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

  async function generateENEM() {
    try {
      const model = await SelectedChatModel();
      const jobId = await StartENEMGeneration(noteId, model);
      setGenerationJob(jobId);
    } catch (err) {
      onError?.(err instanceof Error ? err.message : 'Could not generate ENEM questions.');
    }
  }

  function cancelGeneration() {
    if (!generationJob) return;
    void Promise.resolve(CancelOperation(generationJob)).catch(() => {});
    setGenerationJob(null);
  }

  async function submitCurrent() {
    if (attemptId == null) return;
    if (awaitingFinish) {
      await finishQuiz();
      return;
    }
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
        setAwaitingFinish(true);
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

  async function finishQuiz() {
    if (attemptId == null) return;
    setLoading(true);
    try {
      const completed = await CompleteQuiz(attemptId);
      setResult(normalizeAttempt(completed as unknown as Record<string, unknown>));
    } catch (err) {
      onError?.(err instanceof Error ? err.message : 'Could not complete quiz.');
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
        <div className="mt-4 flex justify-center gap-2">
          <button className={secondaryButton} type="button" onClick={() => { void begin(); }}>Retake</button>
          {onExit ? <button className={primaryButton} type="button" onClick={onExit}>Done</button> : null}
        </div>
      </div>
    );
  }

  if (!attemptId || !current) {
    const generating = generationJob != null;
    return (
      <div className={`${flashcardSurface} mx-auto max-w-[720px]`}>
        <p className="m-0 mb-4 text-[0.9375rem] text-[var(--text-secondary)]">Generate a quick practice quiz from this note.</p>
        <div className="flex gap-2">
          <button className={primaryButton} disabled={loading} type="button" onClick={() => { void begin('note'); }}>{loading ? 'Starting...' : 'Start quiz'}</button>
          {onExit ? <button className={secondaryButton} type="button" onClick={onExit}>Cancel</button> : null}
        </div>
        <section className="mt-6 border-t border-[var(--border)] pt-4" aria-label="Questões do ENEM">
          <p className="m-0 mb-2 text-[0.75rem] font-semibold uppercase tracking-[0.08em] text-[var(--text-muted)]">Questões do ENEM</p>
          {datasetCount === 0 ? (
            <p className="m-0 text-[0.8125rem] text-[var(--text-secondary)]">Import the ENEM dataset in Settings → Workspace to practice with questions derived from the exam.</p>
          ) : (
            <>
              <p className="m-0 mb-3 text-[0.8125rem] text-[var(--text-secondary)]">
                {enemCount > 0
                  ? `${enemCount} question${enemCount === 1 ? '' : 's'} derived from ENEM for this note by the selected local model (synthetic).`
                  : 'No ENEM-derived questions for this note yet. Generate them with the selected local model.'}
              </p>
              <div className="flex flex-wrap gap-2">
                <button className={primaryButton} disabled={loading || enemCount === 0} type="button" onClick={() => { void begin('enem'); }}>Questões do ENEM</button>
                <button className={secondaryButton} disabled={generating} type="button" onClick={() => { void generateENEM(); }}>{generating ? 'Generating…' : 'Generate from this note'}</button>
                {generating ? <button className={secondaryButton} type="button" onClick={cancelGeneration}>Cancel generation</button> : null}
              </div>
            </>
          )}
        </section>
      </div>
    );
  }

  return (
    <div className={`${flashcardSurface} mx-auto max-w-[720px]`}>
      <div className="mb-3 flex items-center justify-between">
        <p className="m-0 text-[0.75rem] font-semibold uppercase tracking-[0.08em] text-[var(--text-muted)]">
          Question {index + 1} of {questions.length}{current.area ? ` · ENEM ${current.area}` : ''}
        </p>
        {onExit ? <button className={secondaryButton} type="button" onClick={onExit}>Exit</button> : null}
      </div>
      <p
        className="mt-3 mb-4 text-[1rem] leading-relaxed text-[var(--text)]"
        dangerouslySetInnerHTML={{__html: escapeHtml(current.prompt)}}
      />
      <input
        className="mb-3 w-full rounded-[6px] border border-[var(--border)] bg-[var(--surface)] px-3 py-2 text-sm text-[var(--text)] outline-none focus:border-[var(--warning)]"
        value={answer}
        aria-label="Your answer"
        disabled={awaitingFinish}
        onChange={(event) => setAnswer(event.target.value)}
        onKeyDown={(event) => {
          if (event.key === 'Enter' && !awaitingFinish) void submitCurrent();
          if (event.key === 'Enter' && awaitingFinish) void finishQuiz();
        }}
      />
      {feedback ? <p className="m-0 mb-3 text-[0.8125rem] text-[var(--text-secondary)]">{feedback}</p> : null}
      <button
        className={primaryButton}
        disabled={loading || (!awaitingFinish && !answer.trim())}
        type="button"
        onClick={() => { void submitCurrent(); }}
      >
        {awaitingFinish ? 'See results' : index + 1 >= questions.length ? 'Finish quiz' : 'Next question'}
      </button>
    </div>
  );
}
