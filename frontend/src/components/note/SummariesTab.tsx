import {useEffect, useId, useState} from 'react';
import {DeleteNoteSummary, GetNoteSummary, UpdateNoteSummary} from '../../../wailsjs/go/main/App';
import {t as translate, useT} from '../../i18n';
import {shortDate} from '../../lib/notebooks';
import {normalizeNoteSummary} from '../../lib/noteSummary';
import type {SavedSummary} from '../../lib/noteSummary';
import {MarkdownView} from '../MarkdownView';
import {ConfirmDialog} from '../ui/ConfirmDialog';
import {Icon} from '../ui/Icon';
import {Loading, Skeleton} from '../ui/Skeleton';

type SummariesTabProps = {
  noteId: number;
  /** Changes when a summary was saved somewhere else, so the tab reads it again. */
  revision?: number;
  /** Opens the AI panel, where a summary is written. */
  onGenerate?: () => void;
  onError?: (message: string) => void;
};

function message(err: unknown, fallback: string): string {
  return err instanceof Error && err.message ? err.message : fallback;
}

/**
 * The summary saved for a note, as a dated sheet that stays editable. A note
 * keeps one summary; a new one replaces it only when the person saves it.
 */
export function SummariesTab({noteId, revision = 0, onGenerate, onError}: SummariesTabProps) {
  const t = useT();
  const headingId = useId();
  const [summary, setSummary] = useState<SavedSummary | null>(null);
  const [loaded, setLoaded] = useState(false);
  const [editing, setEditing] = useState(false);
  const [draft, setDraft] = useState('');
  const [busy, setBusy] = useState(false);
  const [confirmDelete, setConfirmDelete] = useState(false);

  useEffect(() => {
    let current = true;
    GetNoteSummary(noteId)
      .then((raw) => {
        if (!current) return;
        const next = normalizeNoteSummary(raw);
        setSummary(next.markdown.trim() ? next : null);
        setLoaded(true);
      })
      .catch((err) => {
        if (!current) return;
        setSummary(null);
        setLoaded(true);
        onError?.(message(err, translate('note.loadSummaryFailed')));
      });
    return () => {
      current = false;
    };
    // onError is not a reason to read the summary again.
  }, [noteId, revision]);

  async function save() {
    if (busy || !draft.trim()) return;
    setBusy(true);
    try {
      setSummary(normalizeNoteSummary(await UpdateNoteSummary(noteId, draft)));
      setEditing(false);
    } catch (err) {
      onError?.(message(err, translate('note.saveSummaryFailed')));
    } finally {
      setBusy(false);
    }
  }

  async function remove(): Promise<string | void> {
    try {
      await DeleteNoteSummary(noteId);
      setSummary(null);
      setEditing(false);
      setConfirmDelete(false);
    } catch (err) {
      return message(err, translate('note.deleteSummaryFailed'));
    }
  }

  const date = summary ? shortDate(summary.updatedAt) : '';

  return (
    <div className="lb-nb sums">
      <header className="lb-ph">
        <div className="lb-pht">
          <h1 className="lb-h1">{t('note.summariesTitle')}</h1>
          <p className="lb-lbl">
            {!loaded ? (
              <Skeleton lines={1} className="lb-skin" />
            ) : summary ? (
              t('note.oneSaved')
            ) : (
              t('note.noSummaries')
            )}
          </p>
        </div>
        {onGenerate ? (
          <button className={`lb-btn${loaded && !summary ? ' p' : ''}`} type="button" onClick={onGenerate}>
            <Icon name="sparkle" small />
            {t('note.generate')}
          </button>
        ) : null}
      </header>
      {!loaded ? (
        <Loading label={t('note.loadingSummaries')} className="lb-sheet sum">
          <Skeleton title lines={5} ruled />
        </Loading>
      ) : null}
      {summary ? (
        <article className="lb-sheet sum" aria-labelledby={headingId}>
          {date ? (
            <time className="lb-mline lb-hand" dateTime={summary.updatedAt}>
              {date}
            </time>
          ) : null}
          {editing ? null : (
            <div className="lb-sumx">
              <button
                className="lb-ib"
                type="button"
                aria-label={t('note.editSummary')}
                title={t('note.editSummary')}
                onClick={() => {
                  setDraft(summary.markdown);
                  setEditing(true);
                }}
              >
                <Icon name="pencil" small />
              </button>
              <button
                className="lb-ib"
                type="button"
                aria-label={t('note.deleteSummary')}
                title={t('note.deleteSummary')}
                onClick={() => setConfirmDelete(true)}
              >
                <Icon name="trash" small />
              </button>
            </div>
          )}
          <h2 className="lb-h2" id={headingId}>
            {t('note.wholeNote')}
          </h2>
          {editing ? (
            <form
              className="lb-sumedit"
              onSubmit={(event) => {
                event.preventDefault();
                void save();
              }}
              onKeyDown={(event) => {
                if (event.key !== 'Escape') return;
                event.stopPropagation();
                setEditing(false);
              }}
            >
              <textarea
                className="lb-in"
                aria-label={t('note.summaryText')}
                autoFocus
                value={draft}
                onChange={(event) => setDraft(event.target.value)}
              />
              <div className="lb-dlga">
                <button className="lb-btn p" type="submit" disabled={busy || !draft.trim()}>
                  {t('common.save')}
                </button>
                <button className="lb-btn g" type="button" onClick={() => setEditing(false)}>
                  {t('common.cancel')}
                </button>
              </div>
            </form>
          ) : (
            <div className="lb-sumbody">
              <MarkdownView markdown={summary.markdown} />
            </div>
          )}
          {summary.stale ? (
            <p className="lb-lbl lb-sst">
              <Icon name="info" small />
              {t('note.noteChanged')}
            </p>
          ) : null}
        </article>
      ) : null}
      {confirmDelete ? (
        <ConfirmDialog
          title={t('note.deleteSummaryTitle')}
          confirmLabel={t('note.deleteSummary')}
          icon="trash"
          onConfirm={remove}
          onClose={() => setConfirmDelete(false)}
        >
          {t('note.deleteSummaryBody')}
        </ConfirmDialog>
      ) : null}
    </div>
  );
}
