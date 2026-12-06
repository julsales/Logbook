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
import {countLabel} from '../../lib/notebooks';
import {errorMessage, itemInput, itemTypeLabel, normalizeQuiz} from '../../lib/quiz';
import type {Quiz, QuizItem, QuizItemDraft} from '../../lib/quiz';
import {Icon} from '../ui/Icon';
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
    item.type === 'multiple_choice' ? countLabel(item.alternatives.length, 'alternative') : `Answer: ${item.answer}`;
  return `${type} · ${detail}`;
}

/**
 * One quiz, edited like a deck: its title, its questions in order, and a
 * dialog to write each one.
 */
export function QuizEditor({quizId, onBack, onStart, onDelete, onError}: QuizEditorProps) {
  const [quiz, setQuiz] = useState<Quiz | null>(null);
  const [title, setTitle] = useState('');
  const [titleError, setTitleError] = useState('');
  /** The question in the dialog: its id, `new`, or null when it is closed. */
  const [editing, setEditing] = useState<number | 'new' | null>(null);
  const titleId = useId();
  const onErrorRef = useRef(onError);
  onErrorRef.current = onError;

  const refresh = useCallback(async () => {
    try {
      const loaded = normalizeQuiz(await GetQuiz(quizId));
      setQuiz(loaded);
      setTitle(loaded.title);
    } catch (err) {
      onErrorRef.current?.(errorMessage(err, 'Could not open the quiz.'));
    }
  }, [quizId]);

  useEffect(() => {
    void refresh();
  }, [refresh]);

  async function rename() {
    if (!quiz) return;
    const next = title.trim().replace(/\s+/g, ' ');
    if (!next) {
      setTitleError('Give the quiz a title.');
      return;
    }
    setTitleError('');
    if (next === quiz.title) return;
    try {
      await RenameQuiz(quiz.id, next);
      setQuiz({...quiz, title: next});
      setTitle(next);
    } catch (err) {
      setTitleError(errorMessage(err, 'Could not rename the quiz.'));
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
      return errorMessage(err, 'Could not save the question.');
    }
  }

  async function remove(id: number) {
    try {
      await DeleteQuizItem(id);
      if (editing === id) setEditing(null);
      await refresh();
    } catch (err) {
      onErrorRef.current?.(errorMessage(err, 'Could not delete the question.'));
    }
  }

  async function move(id: number, direction: -1 | 1) {
    if (!quiz) return;
    const from = quiz.items.findIndex((item) => item.id === id);
    const to = from + direction;
    if (from < 0 || to < 0 || to >= quiz.items.length) return;
    const items = [...quiz.items];
    const [moved] = items.splice(from, 1);
    items.splice(to, 0, moved);
    try {
      await ReorderQuizItems(
        quiz.id,
        items.map((item) => item.id),
      );
      setQuiz({...quiz, items});
    } catch (err) {
      onErrorRef.current?.(errorMessage(err, 'Could not reorder the questions.'));
    }
  }

  const items = quiz?.items ?? [];
  const editingIndex = items.findIndex((item) => item.id === editing);
  const editingItem = editingIndex >= 0 ? items[editingIndex] : undefined;

  return (
    <>
      <button className="lb-ln" type="button" onClick={onBack}>
        <Icon name="arrowLeft" small />
        All quizzes
      </button>
      <header className="lb-qeh">
        <div className="lb-field">
          <label htmlFor={titleId}>Quiz title</label>
          <input
            className="lb-in"
            id={titleId}
            type="text"
            value={title}
            disabled={!quiz}
            aria-invalid={titleError ? true : undefined}
            aria-describedby={titleError ? `${titleId}-error` : undefined}
            onChange={(event) => setTitle(event.target.value)}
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
          Start quiz
        </button>
        <button
          className="lb-ib"
          type="button"
          aria-label="Delete quiz"
          title="Delete quiz"
          disabled={!quiz}
          onClick={() => quiz && onDelete(quiz)}
        >
          <Icon name="trash" small />
        </button>
      </header>

      <section className="lb-qsec" aria-label="Questions">
        <p className="lb-lbl" role="status">
          {!quiz
            ? 'Opening the quiz…'
            : items.length === 0
              ? 'No questions yet. Add the first one.'
              : countLabel(items.length, 'question')}
        </p>
        {items.length > 0 ? (
          <ol className="lb-qzl lb-qel">
            {items.map((item, index) => (
              <li key={item.id}>
                <div className="lb-qzt">
                  <b>{item.prompt}</b>
                  <span className="lb-lbl">{itemSummary(item)}</span>
                </div>
                <div className="lb-qza">
                  <button
                    className="lb-ib"
                    type="button"
                    aria-label={`Move question ${index + 1} up`}
                    title="Move up"
                    disabled={index === 0}
                    onClick={() => void move(item.id, -1)}
                  >
                    <Icon name="arrowUp" small />
                  </button>
                  <button
                    className="lb-ib"
                    type="button"
                    aria-label={`Move question ${index + 1} down`}
                    title="Move down"
                    disabled={index === items.length - 1}
                    onClick={() => void move(item.id, 1)}
                  >
                    <Icon name="arrowDown" small />
                  </button>
                  <button
                    className="lb-ib"
                    type="button"
                    aria-label={`Edit question ${index + 1}: ${item.prompt}`}
                    title="Edit question"
                    onClick={() => setEditing(item.id)}
                  >
                    <Icon name="pencil" small />
                  </button>
                  <button
                    className="lb-ib del"
                    type="button"
                    aria-label={`Delete question ${index + 1}: ${item.prompt}`}
                    title="Delete question"
                    onClick={() => void remove(item.id)}
                  >
                    <Icon name="trash" small />
                  </button>
                </div>
              </li>
            ))}
          </ol>
        ) : null}
        {quiz ? (
          <button className="lb-qadd" type="button" onClick={() => setEditing('new')}>
            <Icon name="plus" small />
            Add question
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
