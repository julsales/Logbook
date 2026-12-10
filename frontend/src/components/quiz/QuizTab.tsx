import {useCallback, useEffect, useId, useRef, useState} from 'react';
import {
  CreateQuiz,
  DeleteQuiz,
  ListQuizAttempts,
  ListQuizzes,
  QuizGenerationStatus,
} from '../../../wailsjs/go/main/App';
import {t as translate, useT} from '../../i18n';
import {shortDate} from '../../lib/notebooks';
import {errorMessage, lastScoreLabel, normalizeAttempt, normalizeQuizSummary, quizCountsLabel} from '../../lib/quiz';
import type {QuizAttempt, QuizItemType, QuizKind, QuizSummary} from '../../lib/quiz';
import {ENEMJudgeDialog} from '../../ml/ENEMJudgeDialog';
import {enemJudgeBlock, type JudgeBlock} from '../../ml/enemJudge';
import {forgetFinishedDownload} from '../../ml/enemJudgeDownload';
import {ENEMQuizSection} from '../../ml/ENEMQuizSection';
import {useENEMGeneration} from '../../ml/useENEMGeneration';
import {ConfirmDialog} from '../ui/ConfirmDialog';
import {Icon} from '../ui/Icon';
import {Modal} from '../ui/Modal';
import {ENEMQuizDialog} from './ENEMQuizDialog';
import {GenerateQuizDialog} from './GenerateQuizDialog';
import {QuizEditor} from './QuizEditor';
import type {QuizRunSource} from './QuizRun';

type QuizTabProps = {
  noteId: number;
  /** Changes when a quiz was saved somewhere else, so the list reads it again. */
  refreshKey?: unknown;
  onError?: (message: string) => void;
  /** Opens the AI panel to write a quiz of this kind. */
  onGenerate?: (kind: QuizKind, type?: QuizItemType) => void;
  /** Starts a quiz, or opens an old result. */
  onRun: (source: QuizRunSource) => void;
};

type OpenDialog =
  | 'new'
  | 'generate'
  | 'enem'
  | {judge: JudgeBlock; run: () => void}
  | {remove: {id: number; title: string}}
  | null;

/**
 * The Quiz tab of a note: its saved quizzes, the two ways to have the model
 * write one, and the attempts already made, each with its score.
 */
export function QuizTab({noteId, refreshKey, onError, onGenerate, onRun}: QuizTabProps) {
  const t = useT();
  const [quizList, setQuizList] = useState<QuizSummary[]>([]);
  const [attempts, setAttempts] = useState<QuizAttempt[]>([]);
  const [loading, setLoading] = useState(true);
  const [editingId, setEditingId] = useState<number | null>(null);
  const [dialog, setDialog] = useState<OpenDialog>(null);
  const [checkingENEM, setCheckingENEM] = useState(false);
  const quizzesId = useId();
  const attemptsId = useId();
  const noteIdRef = useRef(noteId);
  noteIdRef.current = noteId;
  const onErrorRef = useRef(onError);
  onErrorRef.current = onError;
  const reportError = useCallback((message: string) => onErrorRef.current?.(message), []);
  const enemGeneration = useENEMGeneration(noteId, reportError);

  const refresh = useCallback(async () => {
    const requested = noteId;
    try {
      const [listed, attempted] = await Promise.all([ListQuizzes(requested), ListQuizAttempts(requested)]);
      if (noteIdRef.current !== requested) return;
      setQuizList(((listed ?? []) as unknown[]).map(normalizeQuizSummary));
      setAttempts(((attempted ?? []) as unknown[]).map(normalizeAttempt).filter((attempt) => attempt.completedAt));
    } catch (err) {
      if (noteIdRef.current === requested) reportError(errorMessage(err, translate('quiz.loadFailed')));
    } finally {
      if (noteIdRef.current === requested) setLoading(false);
    }
  }, [noteId, reportError]);

  useEffect(() => {
    setQuizList([]);
    setAttempts([]);
    setEditingId(null);
    setDialog(null);
    setLoading(true);
  }, [noteId]);

  useEffect(() => {
    void refresh();
  }, [refresh, refreshKey]);

  /** Writes ENEM questions, after saying what the judge that checks them needs. */
  async function withJudge(run: () => void) {
    try {
      const judge = await enemJudgeBlock();
      if (judge?.kind === 'missing') forgetFinishedDownload(judge.model);
      setDialog(judge ? {judge, run} : null);
      if (!judge) run();
    } catch (err) {
      setDialog(null);
      reportError(errorMessage(err, translate('ml.enemGenerateFailed')));
    }
  }

  /** An ENEM quiz needs the ENEM model; without it the dialog offers the download. */
  async function createENEM() {
    if (checkingENEM) return;
    setCheckingENEM(true);
    try {
      const status = await QuizGenerationStatus();
      if (status?.enemAvailable) await withJudge(() => onGenerate?.('enem'));
      else setDialog('enem');
    } catch {
      setDialog('enem');
    } finally {
      setCheckingENEM(false);
    }
  }

  async function create(title: string): Promise<string | void> {
    try {
      const created = await CreateQuiz(noteId, title);
      setDialog(null);
      setEditingId(Number(created?.id ?? 0) || null);
      await refresh();
    } catch (err) {
      return errorMessage(err, translate('quiz.createFailed'));
    }
  }

  async function remove(id: number): Promise<string | void> {
    try {
      await DeleteQuiz(id);
      setDialog(null);
      if (editingId === id) setEditingId(null);
      await refresh();
    } catch (err) {
      return errorMessage(err, translate('quiz.deleteFailed'));
    }
  }

  const removing = dialog && typeof dialog === 'object' && 'remove' in dialog ? dialog.remove : null;
  const judging = dialog && typeof dialog === 'object' && 'judge' in dialog ? dialog : null;
  const titles = new Map(quizList.map((quiz) => [quiz.id, quiz.title]));
  const empty = !loading && quizList.length === 0;

  const dialogs = (
    <>
      {dialog === 'generate' ? (
        <GenerateQuizDialog
          onCreate={(type) => {
            setDialog(null);
            onGenerate?.('general', type);
          }}
          onClose={() => setDialog(null)}
        />
      ) : null}
      {dialog === 'new' ? <NewQuizDialog onCreate={create} onClose={() => setDialog(null)} /> : null}
      {dialog === 'enem' ? (
        <ENEMQuizDialog
          onCreate={() => void withJudge(() => onGenerate?.('enem'))}
          onClose={() => setDialog(null)}
        />
      ) : null}
      {judging ? (
        <ENEMJudgeDialog
          block={judging.judge}
          onCreate={() => void withJudge(judging.run)}
          onUseOriginals={() => {
            setDialog(null);
            judging.run();
          }}
          onClose={() => setDialog(null)}
        />
      ) : null}
      {removing ? (
        <ConfirmDialog
          title={t('quiz.deleteTitle')}
          confirmLabel={t('quiz.deleteConfirm')}
          icon="trash"
          onConfirm={() => remove(removing.id)}
          onClose={() => setDialog(null)}
        >
          {t('quiz.deleteBody', {title: removing.title || t('quiz.thisQuiz')})}
        </ConfirmDialog>
      ) : null}
    </>
  );

  if (editingId !== null) {
    return (
      <>
        <QuizEditor
          key={editingId}
          quizId={editingId}
          onBack={() => {
            setEditingId(null);
            void refresh();
          }}
          onStart={(quizId) => onRun({kind: 'quiz', quizId})}
          onDelete={(quiz) => setDialog({remove: {id: quiz.id, title: quiz.title}})}
          onError={onError}
        />
        {dialogs}
      </>
    );
  }

  return (
    <>
      <header className="lb-ph">
        <div className="lb-pht">
          <h1 className="lb-h1">{t('quiz.title')}</h1>
          <p className="lb-lbl">{t('quiz.practiceLead')}</p>
        </div>
        {onGenerate ? (
          <>
            <button className={`lb-btn${empty ? ' p' : ''}`} type="button" onClick={() => setDialog('generate')}>
              <Icon name="sparkle" small />
              {t('quiz.createQuiz')}
            </button>
            <button className="lb-btn" type="button" disabled={checkingENEM} onClick={() => void createENEM()}>
              <Icon name="sparkle" small />
              {t('quiz.createEnemQuiz')}
            </button>
          </>
        ) : null}
      </header>

      <section className="lb-qsec" aria-labelledby={quizzesId}>
        <div className="lb-hsh">
          <h2 className="lb-h2" id={quizzesId}>
            {t('quiz.quizzes')}
          </h2>
          <button className="lb-btn g" type="button" onClick={() => setDialog('new')}>
            <Icon name="plus" small />
            {t('quiz.newQuiz')}
          </button>
        </div>
        {loading ? (
          <p className="lb-lbl" role="status">
            {t('quiz.loadingQuizzes')}
          </p>
        ) : empty ? (
          <div className="lb-qzl">
            <p className="lb-lbl lb-qempty">{t('quiz.noQuizzes')}</p>
          </div>
        ) : (
          <ul className="lb-qzl">
            {quizList.map((quiz) => (
              <li key={quiz.id}>
                <div className="lb-qzt">
                  <b>
                    {quiz.title || t('quiz.untitledQuiz')}
                    {quiz.kind === 'enem' ? <span className="lb-fctag">ENEM</span> : null}
                    {quiz.multipleChoiceCount > 0 ? (
                      <span className="lb-fctag">{t('quiz.multipleChoice')}</span>
                    ) : null}
                    {quiz.typedCount > 0 ? <span className="lb-fctag">{t('quiz.openAnswer')}</span> : null}
                  </b>
                  <span className="lb-lbl">
                    {quizCountsLabel(quiz)} · {lastScoreLabel(quiz)}
                  </span>
                </div>
                <div className="lb-qza">
                  <button
                    className="lb-btn"
                    type="button"
                    aria-label={t('quiz.startQuizNamed', {title: quiz.title})}
                    disabled={quiz.itemCount === 0}
                    title={quiz.itemCount === 0 ? t('quiz.addQuestionFirst') : undefined}
                    onClick={() => onRun({kind: 'quiz', quizId: quiz.id})}
                  >
                    <Icon name="quiz" small />
                    {t('quiz.start')}
                  </button>
                  <button
                    className="lb-ib"
                    type="button"
                    aria-label={t('quiz.editQuizNamed', {title: quiz.title})}
                    title={t('quiz.editQuiz')}
                    onClick={() => setEditingId(quiz.id)}
                  >
                    <Icon name="pencil" small />
                  </button>
                  <button
                    className="lb-ib del"
                    type="button"
                    aria-label={t('quiz.deleteQuizNamed', {title: quiz.title})}
                    title={t('quiz.deleteQuiz')}
                    onClick={() => setDialog({remove: {id: quiz.id, title: quiz.title}})}
                  >
                    <Icon name="trash" small />
                  </button>
                </div>
              </li>
            ))}
          </ul>
        )}
        <button className="lb-ln" type="button" onClick={() => onRun({kind: 'offline'})}>
          <Icon name="bolt" small />
          {t('quiz.quickQuiz')}
        </button>
        <ENEMQuizSection
          generation={{...enemGeneration, generate: () => withJudge(() => void enemGeneration.generate())}}
          loading={false}
          onStartQuiz={() => onRun({kind: 'enem'})}
        />
      </section>

      {attempts.length > 0 ? (
        <section className="lb-qsec" aria-labelledby={attemptsId}>
          <h2 className="lb-h2" id={attemptsId}>
            {t('quiz.pastAttempts')}
          </h2>
          <ul className="lb-rl">
            {attempts.map((attempt) => {
              const title = titles.get(attempt.quizId) || t('quiz.quizFallback');
              const date = shortDate(attempt.completedAt);
              return (
                <li key={attempt.id}>
                  <button
                    type="button"
                    aria-label={t('quiz.attemptLabel', {
                      score: attempt.score,
                      total: attempt.total,
                      title,
                      date: date ? `, ${date}` : '',
                    })}
                    onClick={() => onRun({kind: 'result', attemptId: attempt.id})}
                  >
                    <span className="lb-qsco">
                      {attempt.score} / {attempt.total}
                    </span>
                    <span>{title}</span>
                    <span className="lb-lbl">{date}</span>
                  </button>
                </li>
              );
            })}
          </ul>
        </section>
      ) : null}
      {dialogs}
    </>
  );
}

/** Names a quiz written by hand; its questions come next, in the editor. */
function NewQuizDialog({
  onCreate,
  onClose,
}: {
  onCreate: (title: string) => Promise<string | void>;
  onClose: () => void;
}) {
  const t = useT();
  const id = useId();
  const [title, setTitle] = useState('');
  const [error, setError] = useState('');
  const [busy, setBusy] = useState(false);

  async function submit() {
    if (busy) return;
    const next = title.trim();
    if (!next) {
      setError(translate('quiz.giveTitle'));
      return;
    }
    setBusy(true);
    const failure = await onCreate(next);
    setBusy(false);
    if (failure) setError(failure);
  }

  return (
    <Modal labelledBy={`${id}-title`} onClose={onClose} onSubmit={() => void submit()}>
      <div className="lb-dlgh">
        <h2 className="lb-h2" id={`${id}-title`}>
          {t('quiz.newQuiz')}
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
      <div className="lb-field">
        <label htmlFor={`${id}-name`}>{t('quiz.titleField')}</label>
        <input
          className="lb-in"
          id={`${id}-name`}
          type="text"
          placeholder={t('quiz.titlePlaceholder')}
          data-autofocus
          aria-invalid={error ? true : undefined}
          aria-describedby={error ? `${id}-error` : `${id}-hint`}
          value={title}
          onChange={(event) => {
            setTitle(event.target.value);
            if (error) setError('');
          }}
        />
        {error ? (
          <p className="lb-qerr" id={`${id}-error`} role="alert">
            <Icon name="alert" small />
            {error}
          </p>
        ) : (
          <p className="lb-lbl" id={`${id}-hint`}>
            {t('quiz.writeNext')}
          </p>
        )}
      </div>
      <div className="lb-dlga">
        <button className="lb-btn p" type="submit" disabled={busy}>
          {t('quiz.createQuiz')}
        </button>
        <button className="lb-btn g" type="button" onClick={onClose}>
          {t('common.cancel')}
        </button>
      </div>
    </Modal>
  );
}
