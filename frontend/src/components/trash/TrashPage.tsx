import {useEffect, useRef, useState} from 'react';
import {DeleteFromTrashForever, EmptyTrash, ListTrash, RestoreFromTrash} from '../../../wailsjs/go/main/App';
import {tRich, useT} from '../../i18n';
import {errorMessage} from '../../lib/errors';
import type {Notebook} from '../../lib/notebooks';
import {colorClass, shortDate} from '../../lib/notebooks';
import type {TrashItem} from '../../lib/trash';
import {normalizeRestored, normalizeTrashItem, placeLabel, purgeLabel, restoredLabel} from '../../lib/trash';
import {useSelection} from '../../lib/useSelection';
import {NotebookIcon} from '../notebooks/NotebookIcon';
import {ConfirmDialog} from '../ui/ConfirmDialog';
import {Icon} from '../ui/Icon';
import {RowCheckbox, SelectionBar} from '../ui/SelectionBar';
import {Loading, SkeletonRows} from '../ui/Skeleton';
import type {ToastText} from '../ui/Toast';

type TrashPageProps = {
  /** The shelf, for the colour of the notebook a deleted note was in. */
  notebooks: Notebook[];
  /** Something came back or was deleted forever: the library is read again. */
  onChanged: () => void;
  /** Says what happened, in the toast. */
  onNotify: (text: ToastText) => void;
  onError: (message: string) => void;
  now?: Date;
  /** The notes drawer is open on top: Esc and Ctrl+A belong to its list. */
  paused?: boolean;
};

/** What Delete forever is about to delete: some rows, or the whole trash. */
type Pending = {rows: TrashItem[]} | 'empty' | null;

/**
 * The trash: deleted notebooks and notes, for 30 days. A row is restored or
 * deleted forever; a deleted notebook is one row and comes back whole.
 */
export function TrashPage({notebooks, onChanged, onNotify, onError, now, paused}: TrashPageProps) {
  const t = useT();
  const [items, setItems] = useState<TrashItem[] | null>(null);
  const [pending, setPending] = useState<Pending>(null);
  const load = useRef(0);
  const selection = useSelection(
    (items ?? []).map((item) => item.id),
    paused,
  );
  const colors = new Map(notebooks.filter((entry) => !entry.loose).map((entry) => [entry.name, entry.color]));

  async function refresh() {
    const run = ++load.current;
    try {
      const listed = ((await ListTrash()) ?? []).map(normalizeTrashItem);
      if (run === load.current) setItems(listed);
    } catch (err) {
      if (run !== load.current) return;
      setItems((current) => current ?? []);
      onError(errorMessage(err, t('trash.readFailed')));
    }
  }

  useEffect(() => {
    void refresh();
  }, []);

  async function restore(ids: number[]) {
    try {
      const restored = ((await RestoreFromTrash(ids)) ?? []).map(normalizeRestored);
      onNotify(() => restoredLabel(restored));
    } catch (err) {
      onError(errorMessage(err, t('trash.restoreFailed')));
    }
    selection.clear();
    await refresh();
    onChanged();
  }

  async function deleteForever(ids: number[]): Promise<string | void> {
    try {
      await DeleteFromTrashForever(ids);
    } catch (err) {
      await refresh();
      return errorMessage(err, t('trash.deleteForeverFailed'));
    }
    setPending(null);
    selection.clear();
    onNotify(() => t('trash.deletedForever', {count: ids.length}));
    await refresh();
    onChanged();
  }

  async function emptyTrash(): Promise<string | void> {
    try {
      await EmptyTrash();
    } catch (err) {
      await refresh();
      return errorMessage(err, t('trash.emptyFailed'));
    }
    setPending(null);
    selection.clear();
    onNotify(() => t('trash.emptied'));
    await refresh();
    onChanged();
  }

  function askDeleteForever(rows: TrashItem[]) {
    if (rows.length === 0) return;
    setPending({rows});
  }

  // The confirmation is worded when it shows, so it follows a language change.
  function confirmTitle(rows: TrashItem[]): string {
    return rows.length === 1
      ? t('trash.deleteOneTitle', {name: rows[0].name})
      : t('trash.deleteManyTitle', {count: rows.length});
  }

  function confirmDetail(rows: TrashItem[]): string {
    const [first] = rows;
    return rows.length === 1 && first.kind === 'notebook'
      ? t('trash.deleteNotebookBody', {count: first.noteCount})
      : t('trash.deleteItemsBody', {count: rows.length});
  }

  const loading = items === null;
  const rows = items ?? [];
  const selectedRows = rows.filter((item) => selection.has(item.id));

  return (
    <div className="lb-scroll">
      <div className="lb-page">
        <header className="lb-ph">
          <div className="lb-pht">
            <p className="lb-eyebrow">{t('library.library')}</p>
            <h1 className="lb-h1">{t('trash.title')}</h1>
            <p className="lb-lbl">{t('trash.lead')}</p>
          </div>
          {rows.length > 0 ? (
            <button className="lb-btn" type="button" onClick={() => setPending('empty')}>
              <Icon name="trash" small />
              {t('trash.emptyTrash')}
            </button>
          ) : null}
        </header>
        {loading ? (
          <Loading label={t('trash.loading')} className="lb-skbox">
            <SkeletonRows rows={4} detail />
          </Loading>
        ) : rows.length === 0 ? (
          <div className="lb-rl">
            <p className="lb-lbl lb-rl-empty">
              <strong className="lb-tt2">{t('trash.emptyTitle')}</strong>
              <br />
              {t('trash.emptyLead')}
            </p>
          </div>
        ) : (
          <ul className="lb-rl sel trl" aria-label={t('trash.title')} data-selecting={selection.count > 0}>
            {rows.map((item) => (
              <TrashRow
                key={item.id}
                item={item}
                color={item.kind === 'notebook' ? item.color : (colors.get(item.notebook) ?? 'neutral')}
                now={now}
                selected={selection.has(item.id)}
                onToggle={(range) => selection.toggle(item.id, range)}
                onRestore={() => void restore([item.id])}
                onDeleteForever={() => askDeleteForever([item])}
              />
            ))}
          </ul>
        )}
        <SelectionBar selection={selection}>
          <button className="lb-btn" type="button" onClick={() => void restore(selection.ids)}>
            <Icon name="undo" small />
            {t('trash.restore')}
          </button>
          <button className="lb-btn" type="button" onClick={() => askDeleteForever(selectedRows)}>
            <Icon name="trash" small />
            {t('trash.deleteForever')}
          </button>
        </SelectionBar>
      </div>

      {pending === 'empty' ? (
        <ConfirmDialog
          title={t('trash.emptyConfirmTitle')}
          confirmLabel={t('trash.emptyTrash')}
          icon="trash"
          onConfirm={emptyTrash}
          onClose={() => setPending(null)}
        >
          {t('trash.emptyConfirmBody', {count: rows.length})}
        </ConfirmDialog>
      ) : pending ? (
        <ConfirmDialog
          title={confirmTitle(pending.rows)}
          confirmLabel={t('trash.deleteForever')}
          icon="trash"
          onConfirm={() => deleteForever(pending.rows.map((row) => row.id))}
          onClose={() => setPending(null)}
        >
          {confirmDetail(pending.rows)}
        </ConfirmDialog>
      ) : null}
    </div>
  );
}

type TrashRowProps = {
  item: TrashItem;
  color: Notebook['color'];
  now?: Date;
  selected: boolean;
  onToggle: (range: boolean) => void;
  onRestore: () => void;
  onDeleteForever: () => void;
};

function TrashRow({item, color, now, selected, onToggle, onRestore, onDeleteForever}: TrashRowProps) {
  const t = useT();
  const isNotebook = item.kind === 'notebook';
  const deleted = shortDate(item.trashedAt, now);
  const purge = purgeLabel(item.purgeAt, now);
  return (
    <li className={colorClass(color)} data-selected={selected}>
      <RowCheckbox name={item.name} checked={selected} onToggle={onToggle} />
      <div className="lb-trm">
        {isNotebook ? (
          <NotebookIcon notebook={{color, loose: false}} size="l" />
        ) : (
          // A note keeps the colour of the notebook it was in.
          <Icon name="note" className="lb-bk l" />
        )}
        <div className="lb-trt">
          <p>
            <b>{item.name}</b>{' '}
            <span className="lb-lbl">
              <span className="lb-vh">{isNotebook ? t('trash.kindNotebook') : t('trash.kindNote')},</span>{' '}
              {isNotebook
                ? t('common.note', {count: item.noteCount})
                : t('trash.from', {place: placeLabel(item.notebook, item.section)})}
            </span>
          </p>
          <p className="lb-lbl">
            {deleted
              ? tRich(isNotebook ? 'trash.deletedNotebookOn' : 'trash.deletedNoteOn', {
                  date: <time dateTime={item.trashedAt}>{deleted}</time>,
                })
              : t(isNotebook ? 'trash.deletedNotebook' : 'trash.deletedNote')}
            {purge ? ` · ${purge}` : ''}
          </p>
        </div>
      </div>
      <div className="lb-tra">
        <button
          className="lb-btn g"
          type="button"
          aria-label={t('trash.restoreName', {name: item.name})}
          title={t('trash.restore')}
          onClick={onRestore}
        >
          <Icon name="undo" small />
          <span>{t('trash.restore')}</span>
        </button>
        <button
          className="lb-btn g"
          type="button"
          aria-label={t('trash.deleteNameForever', {name: item.name})}
          title={t('trash.deleteForever')}
          onClick={onDeleteForever}
        >
          <Icon name="trash" small />
          <span>{t('trash.deleteForever')}</span>
        </button>
      </div>
    </li>
  );
}
