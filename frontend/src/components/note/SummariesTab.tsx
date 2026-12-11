import {useEffect, useId, useState} from 'react';
import {DeleteSummary, ListNoteSummaries, UpdateSummary} from '../../../wailsjs/go/main/App';
import {t as translate, useT} from '../../i18n';
import {shortDate} from '../../lib/notebooks';
import {normalizeNoteSummaries, normalizeNoteSummary} from '../../lib/noteSummary';
import type {SavedSummary} from '../../lib/noteSummary';
import {MarkdownView} from '../MarkdownView';
import {ConfirmDialog} from '../ui/ConfirmDialog';
import {Icon} from '../ui/Icon';
import {Loading, Skeleton} from '../ui/Skeleton';

type SummariesTabProps = {
  noteId: number;
  /** Changes when a summary was saved somewhere else, so the tab reads them again. */
  revision?: number;
  /** Opens the AI panel, where summaries are written. */
  onGenerate?: () => void;
  onError?: (message: string) => void;
};

function message(err: unknown, fallback: string): string {
  return err instanceof Error && err.message ? err.message : fallback;
}

/**
 * The summaries saved for a note, newest first, each as a dated ruled sheet
 * that stays editable and removable on its own.
 */
export function SummariesTab({noteId, revision = 0, onGenerate, onError}: SummariesTabProps) {
  const t = useT();
  const baseId = useId();
  const [summaries, setSummaries] = useState<SavedSummary[]>([]);
  const [loaded, setLoaded] = useState(false);
  const [editingId, setEditingId] = useState<number | null>(null);
  const [draft, setDraft] = useState('');
  const [busy, setBusy] = useState(false);
  const [deletingId, setDeletingId] = useState<number | null>(null);

  useEffect(() => {
    let current = true;
    ListNoteSummaries(noteId)
      .then((raw) => {
        if (!current) return;
        setSummaries(normalizeNoteSummaries(raw));
        setLoaded(true);
      })
      .catch((err) => {
        if (!current) return;
        setSummaries([]);
        setLoaded(true);
        onError?.(message(err, translate('note.loadSummaryFailed')));
      });
    return () => {
      current = false;
    };
    // onError is not a reason to read the summaries again.
  }, [noteId, revision]);

  async function save(id: number) {
    if (busy || !draft.trim()) return;
    setBusy(true);
    try {
      const updated = normalizeNoteSummary(await UpdateSummary(id, draft));
      setSummaries((current) => current.map((entry) => (entry.id === id ? updated : entry)));
      setEditingId(null);
    } catch (err) {
      onError?.(message(err, translate('note.saveSummaryFailed')));
    } finally {
      setBusy(false);
    }
  }

  async function remove(): Promise<string | void> {
    if (deletingId === null) return;
    const id = deletingId;
    try {
      await DeleteSummary(id);
      setSummaries((current) => current.filter((entry) => entry.id !== id));
      if (editingId === id) setEditingId(null);
      setDeletingId(null);
    } catch (err) {
      return message(err, translate('note.deleteSummaryFailed'));
    }
  }

  const count = summaries.length;

  return (
    <div className="lb-nb sums">
      <header className="lb-ph">
        <div className="lb-pht">
          <h1 className="lb-h1">{t('note.summariesTitle')}</h1>
          <p className="lb-lbl">
            {!loaded ? (
              <Skeleton lines={1} className="lb-skin" />
            ) : count === 0 ? (
              t('note.noSummaries')
            ) : count === 1 ? (
              t('note.oneSaved')
            ) : (
              t('note.manySaved', {count})
            )}
          </p>
        </div>
        {onGenerate ? (
          <div className="lb-pha">
            <button className={`lb-btn${loaded && count === 0 ? ' p' : ''}`} type="button" onClick={onGenerate}>
              <Icon name="sparkle" small />
              {t('note.generate')}
            </button>
          </div>
        ) : null}
      </header>
      {!loaded ? (
        <Loading label={t('note.loadingSummaries')} className="lb-sheet sum">
          <Skeleton title lines={5} ruled />
        </Loading>
      ) : null}
      {summaries.map((summary) => {
        const headingId = `${baseId}-${summary.id}`;
        const date = shortDate(summary.updatedAt);
        const editing = editingId === summary.id;
        return (
          <article className="lb-sheet sum" key={summary.id} aria-labelledby={headingId}>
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
                    setEditingId(summary.id);
                  }}
                >
                  <Icon name="pencil" small />
                </button>
                <button
                  className="lb-ib del"
                  type="button"
                  aria-label={t('note.deleteSummary')}
                  title={t('note.deleteSummary')}
                  onClick={() => setDeletingId(summary.id)}
                >
                  <Icon name="trash" small />
                </button>
              </div>
            )}
            <h2 className="lb-h2" id={headingId}>
              {summary.scope === 'selection' ? t('note.selectionSummary') : t('note.wholeNote')}
            </h2>
            {editing ? (
              <form
                className="lb-sumedit"
                onSubmit={(event) => {
                  event.preventDefault();
                  void save(summary.id);
                }}
                onKeyDown={(event) => {
                  if (event.key !== 'Escape') return;
                  event.stopPropagation();
                  setEditingId(null);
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
                  <button className="lb-btn g" type="button" onClick={() => setEditingId(null)}>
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
        );
      })}
      {deletingId !== null ? (
        <ConfirmDialog
          title={t('note.deleteSummaryTitle')}
          confirmLabel={t('note.deleteSummary')}
          icon="trash"
          onConfirm={remove}
          onClose={() => setDeletingId(null)}
        >
          {t('note.deleteSummaryBody')}
        </ConfirmDialog>
      ) : null}
    </div>
  );
}
