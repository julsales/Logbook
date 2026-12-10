import {useState} from 'react';
import {useT} from '../../i18n';
import type {Notebook} from '../../lib/notebooks';
import {notebookTitle} from '../../lib/notebooks';
import {notebookNoteIds} from '../../lib/review';
import {NotebookIcon} from '../notebooks/NotebookIcon';
import type {NoteSummary} from '../types';
import {Icon} from '../ui/Icon';

type ReviewChoiceProps = {
  notebooks: Notebook[];
  notes: NoteSummary[];
  /** The notes left out one by one; undefined when unknown, and then no note can be ticked. */
  leftOutNotes?: Set<number>;
  /** Both are saved as they are ticked: there is nothing to confirm. */
  onNotebook: (notebook: Notebook, inReview: boolean) => void;
  onNotes: (noteIds: number[], inReview: boolean) => void;
};

/**
 * What to review: a box per notebook and, inside it, one per note. A notebook
 * with some of its notes unticked shows as partly ticked, and a click on it
 * ticks them all.
 */
export function ReviewChoice({notebooks, notes, leftOutNotes, onNotebook, onNotes}: ReviewChoiceProps) {
  const t = useT();
  const [open, setOpen] = useState<string | null>(null);
  const titles = new Map(notes.map((note) => [note.id, note.title]));

  return (
    <section className="lb-stl" aria-labelledby="study-what">
      <div className="lb-stlh">
        <h2 id="study-what">{t('study.whatToReview')}</h2>
      </div>
      <p className="lb-lbl lb-stempty">{t('study.whatToReviewHint')}</p>
      <ul className="lb-strv">
        {notebooks.map((notebook) => {
          const key = notebook.loose ? '\u0000loose' : notebook.name;
          const title = notebookTitle(notebook);
          const ids = notebookNoteIds(notebook).filter((id) => titles.has(id));
          const out = Boolean(notebook.outOfReview);
          const unticked = ids.filter((id) => leftOutNotes?.has(id));
          const included = ids.length - unticked.length;
          const partly = !out && unticked.length > 0;
          const listable = leftOutNotes !== undefined && ids.length > 0;
          const expanded = open === key && listable;
          return (
            <li key={key}>
              <div className="lb-strvr">
                <button
                  className="lb-ib"
                  type="button"
                  aria-expanded={expanded}
                  aria-label={t('study.showNotes', {title})}
                  title={t('study.showNotes', {title})}
                  disabled={!listable}
                  onClick={() => setOpen(expanded ? null : key)}
                >
                  <Icon name={expanded ? 'chevronDown' : 'chevronRight'} small />
                </button>
                <label>
                  <input
                    type="checkbox"
                    checked={!out}
                    ref={(input) => {
                      if (input) input.indeterminate = partly;
                    }}
                    onChange={(event) => {
                      if (partly) onNotes(unticked, true);
                      else onNotebook(notebook, event.target.checked);
                    }}
                  />
                  <NotebookIcon notebook={notebook} />
                  <span className="lb-stt">{title}</span>
                </label>
                <span className="lb-lbl">
                  {out
                    ? t('library.outOfReview')
                    : partly
                      ? t('study.someNotes', {included, total: ids.length})
                      : t('common.note', {count: ids.length})}
                </span>
              </div>
              {expanded ? (
                <ul className="lb-strvn" aria-label={t('library.notesIn', {title})}>
                  {ids.map((id) => (
                    <li key={id}>
                      <label>
                        <input
                          type="checkbox"
                          checked={!out && !leftOutNotes?.has(id)}
                          disabled={out}
                          onChange={(event) => onNotes([id], event.target.checked)}
                        />
                        <span className="lb-stt">{titles.get(id)}</span>
                      </label>
                    </li>
                  ))}
                </ul>
              ) : null}
            </li>
          );
        })}
      </ul>
    </section>
  );
}
