import {useCallback, useEffect, useId, useRef, useState} from 'react';
import {
  AddQuizItem,
  DeleteQuizItem,
  GetQuiz,
  RenameQuiz,
  ReorderQuizItems,
  UpdateQuizItem,
} from '../../../wailsjs/go/main/App';
import {quizzes} from '../../../wailsjs/go/models';
import {t as translate, useT} from '../../i18n';
import {errorMessage, itemInput, itemTypeLabel, normalizeQuiz, questionOriginLabel} from '../../lib/quiz';
import type {Quiz, QuizItem, QuizItemDraft} from '../../lib/quiz';
import {Icon} from '../ui/Icon';
import {LineField} from '../ui/LineField';
import {QuizItemDialog} from './QuizItemDialog';

type QuizEditorProps = {
  quizId: number;
  onBack: () => void;
  onStart: (quizId: number) => void;
  onDelete: (quiz: Quiz) => void;
  onError?: (message: string) => void;
};

/** What a row says about its question besides the question itself. */
function itemSummary(item: QuizItem): string {
  const type = itemTypeLabel(item.type, item.prompt);
  const detail =
    item.type === 'multiple_choice'
      ? translate('common.alternative', {count: item.alternatives.length})
      : translate('quiz.answerSummary', {answer: item.answer});
  return `${type} · ${detail}`;
}

/**
 * One quiz, edited like a deck: its title, its questions in order, and a
 * dialog to write each one.
 */
export function QuizEditor({quizId, onBack, onStart, onDelete, onError}: QuizEditorProps) {
  const t = useT();
  const [quiz, setQuizState] = useState<Quiz | null>(null);
  /** The latest quiz, so a reply that lands late changes it and does not replace it. */
  const quizRef = useRef<Quiz | null>(null);
  /** Reorders run one after another, each from the order the last one saved. */
  const moves = useRef<Promise<void>>(Promise.resolve());
  const [title, setTitle] = useState('');
  const [titleError, setTitleError] = useState('');
  /** The question in the dialog: its id, `new`, or null when it is closed. */
  const [editing, setEditing] = useState<number | 'new' | null>(null);
  const titleId = useId();
  const onErrorRef = useRef(onError);
  onErrorRef.current = onError;

  const setQuiz = useCallback((next: Quiz | null) => {
    quizRef.current = next;
    setQuizState(next);
  }, []);

  /** Changes only what a saved call touched, on top of the latest quiz. */
  function patch(change: (current: Quiz) => Quiz) {
    if (quizRef.current) setQuiz(change(quizRef.current));
  }

  const refresh = useCallback(async () => {
    try {
      const loaded = normalizeQuiz(await GetQuiz(quizId));
      setQuiz(loaded);
      setTitle(loaded.title);
    } catch (err) {
      onErrorRef.current?.(errorMessage(err, translate('quiz.openFailed')));
    }
  }, [quizId, setQuiz]);

  useEffect(() => {
    void refresh();
  }, [refresh]);

  async function rename() {
    const current = quizRef.current;
    if (!current) return;
    const next = title.trim().replace(/\s+/g, ' ');
    if (!next) {
      setTitleError(translate('quiz.giveTitle'));
      return;
    }
    setTitleError('');
    if (next === current.title) return;
    try {
      await RenameQuiz(current.id, next);
      patch((latest) => ({...latest, title: next}));
      setTitle(next);
    } catch (err) {
      setTitleError(errorMessage(err, translate('quiz.renameFailed')));
    }
  }

  async function save(draft: QuizItemDraft): Promise<string | void> {
    try {
      const input = quizzes.ItemInput.createFrom(itemInput(draft));
      if (editing === 'new') await AddQuizItem(quizId, input);
      else if (typeof editing === 'number') await UpdateQuizItem(editing, input);
      setEditing(null);
      await refresh();
    } catch (err) {
      return errorMessage(err, translate('quiz.saveQuestionFailed'));
    }
  }

  async function remove(id: number) {
    try {
      await DeleteQuizItem(id);
      if (editing === id) setEditing(null);
      await refresh();
    } catch (err) {
      onErrorRef.current?.(errorMessage(err, translate('quiz.deleteQuestionFailed')));
    }
  }

  function move(id: number, direction: -1 | 1): Promise<void> {
    moves.current = moves.current.then(() => reorder(id, direction));
    return moves.current;
  }

  async function reorder(id: number, direction: -1 | 1) {
    const current = quizRef.current;
    if (!current) return;
    const from = current.items.findIndex((item) => item.id === id);
    const to = from + direction;
    if (from < 0 || to < 0 || to >= current.items.length) return;
    const items = [...current.items];
    const [moved] = items.splice(from, 1);
    items.splice(to, 0, moved);
    try {
      await ReorderQuizItems(
        current.id,
        items.map((item) => item.id),
      );
      patch((latest) => ({...latest, items}));
    } catch (err) {
      onErrorRef.current?.(errorMessage(err, translate('quiz.reorderFailed')));
    }
  }

  const items = quiz?.items ?? [];
  const editingIndex = items.findIndex((item) => item.id === editing);
  const editingItem = editingIndex >= 0 ? items[editingIndex] : undefined;

  return (
    <>
      <button className="lb-ln" type="button" onClick={onBack}>
        <Icon name="arrowLeft" small />
        {t('quiz.allQuizzes')}
      </button>
      <header className="lb-qeh">
        <div className="lb-field">
          <label htmlFor={titleId}>{t('quiz.quizTitle')}</label>
          <LineField
            className="lb-in"
            id={titleId}
            value={title}
            disabled={!quiz}
            aria-invalid={titleError ? true : undefined}
            aria-describedby={titleError ? `${titleId}-error` : undefined}
            onChange={setTitle}
            onBlur={() => void rename()}
            onKeyDown={(event) => {
              if (event.key === 'Enter') void rename();
            }}
          />
          {titleError ? (
            <p className="lb-qerr" id={`${titleId}-error`} role="alert">
              <Icon name="alert" small />
              {titleError}
            </p>
          ) : null}
        </div>
        <button className="lb-btn p" type="button" disabled={items.length === 0} onClick={() => onStart(quizId)}>
          <Icon name="quiz" small />
          {t('quiz.startQuiz')}
        </button>
        <button
          className="lb-ib"
          type="button"
          aria-label={t('quiz.deleteQuiz')}
          title={t('quiz.deleteQuiz')}
          disabled={!quiz}
          onClick={() => quiz && onDelete(quiz)}
        >
          <Icon name="trash" small />
        </button>
      </header>

      <section className="lb-qsec" aria-label={t('quiz.questions')}>
        <p className="lb-lbl" role="status">
          {!quiz
            ? t('quiz.opening')
            : items.length === 0
              ? t('quiz.noQuestions')
              : t('common.question', {count: items.length})}
        </p>
        {items.length > 0 ? (
          <ol className="lb-qzl lb-qel">
            {items.map((item, index) => {
              const origin = questionOriginLabel(item.origin);
              return (
                <li key={item.id}>
                  <div className="lb-qzt">
                    <b>{item.prompt}</b>
                    <span className="lb-qmeta lb-lbl">
                      <span>{itemSummary(item)}</span>
                      {origin ? <span className="lb-fctag">{origin}</span> : null}
                    </span>
                  </div>
                  <div className="lb-qza">
                    <button
                      className="lb-ib"
                      type="button"
                      aria-label={t('quiz.moveQuestionUp', {index: index + 1})}
                      title={t('quiz.moveUp')}
                      disabled={index === 0}
                      onClick={() => void move(item.id, -1)}
                    >
                      <Icon name="arrowUp" small />
                    </button>
                    <button
                      className="lb-ib"
                      type="button"
                      aria-label={t('quiz.moveQuestionDown', {index: index + 1})}
                      title={t('quiz.moveDown')}
                      disabled={index === items.length - 1}
                      onClick={() => void move(item.id, 1)}
                    >
                      <Icon name="arrowDown" small />
                    </button>
                    <button
                      className="lb-ib"
                      type="button"
                      aria-label={t('quiz.editQuestion', {index: index + 1, prompt: item.prompt})}
                      title={t('quiz.editQuestionTitle')}
                      onClick={() => setEditing(item.id)}
                    >
                      <Icon name="pencil" small />
                    </button>
                    <button
                      className="lb-ib del"
                      type="button"
                      aria-label={t('quiz.deleteQuestion', {index: index + 1, prompt: item.prompt})}
                      title={t('quiz.deleteQuestionTitle')}
                      onClick={() => void remove(item.id)}
                    >
                      <Icon name="trash" small />
                    </button>
                  </div>
                </li>
              );
            })}
          </ol>
        ) : null}
        {quiz ? (
          <button className="lb-qadd" type="button" onClick={() => setEditing('new')}>
            <Icon name="plus" small />
            {t('quiz.addQuestion')}
          </button>
        ) : null}
      </section>

      {editing !== null && (editing === 'new' || editingItem) ? (
        <QuizItemDialog
          key={editing}
          item={editingItem}
          index={editingIndex}
          total={items.length}
          onSave={save}
          onMove={(direction) => {
            if (typeof editing === 'number') void move(editing, direction);
          }}
          onDelete={() => {
            if (typeof editing === 'number') void remove(editing);
          }}
          onClose={() => setEditing(null)}
        />
      ) : null}
    </>
  );
}
