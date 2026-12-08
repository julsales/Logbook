import {useEffect, useRef, useState} from 'react';
import {DeleteFromTrashForever, EmptyTrash, ListTrash, RestoreFromTrash} from '../../../wailsjs/go/main/App';
import {errorMessage} from '../../lib/errors';
import type {Notebook} from '../../lib/notebooks';
import {colorClass, countLabel, shortDate} from '../../lib/notebooks';
import type {TrashItem} from '../../lib/trash';
import {normalizeRestored, normalizeTrashItem, placeLabel, purgeLabel, restoredLabel} from '../../lib/trash';
import {useSelection} from '../../lib/useSelection';
import {NotebookIcon} from '../notebooks/NotebookIcon';
import {ConfirmDialog} from '../ui/ConfirmDialog';
import {Icon} from '../ui/Icon';
import {RowCheckbox, SelectionBar} from '../ui/SelectionBar';
import {Loading, SkeletonRows} from '../ui/Skeleton';

type TrashPageProps = {
  /** The shelf, for the colour of the notebook a deleted note was in. */
  notebooks: Notebook[];
  /** Something came back or was deleted forever: the library is read again. */
  onChanged: () => void;
  /** Says what happened, in the toast. */
  onNotify: (text: string) => void;
  onError: (message: string) => void;
  now?: Date;
  /** The notes drawer is open on top: Esc and Ctrl+A belong to its list. */
  paused?: boolean;
};

/** What Delete forever is about to delete: some rows, or the whole trash. */
type Pending = {ids: number[]; title: string; detail: string} | 'empty' | null;

/**
 * The trash: deleted notebooks and notes, for 30 days. A row is restored or
 * deleted forever; a deleted notebook is one row and comes back whole.
 */
export function TrashPage({notebooks, onChanged, onNotify, onError, now, paused}: TrashPageProps) {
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
      onError(errorMessage(err, 'Could not read the trash.'));
    }
  }

  useEffect(() => {
    void refresh();
  }, []);

  async function restore(ids: number[]) {
    try {
      const restored = ((await RestoreFromTrash(ids)) ?? []).map(normalizeRestored);
      onNotify(restoredLabel(restored));
    } catch (err) {
      onError(errorMessage(err, 'Could not restore from the trash.'));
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
      return errorMessage(err, 'Could not delete forever.');
    }
    setPending(null);
    selection.clear();
    onNotify(ids.length === 1 ? 'Deleted forever' : `${ids.length} items deleted forever`);
    await refresh();
    onChanged();
  }

  async function emptyTrash(): Promise<string | void> {
    try {
      await EmptyTrash();
    } catch (err) {
      await refresh();
      return errorMessage(err, 'Could not empty the trash.');
    }
    setPending(null);
    selection.clear();
    onNotify('Trash emptied');
    await refresh();
    onChanged();
  }

  function askDeleteForever(rows: TrashItem[]) {
    if (rows.length === 0) return;
    const [first] = rows;
    setPending({
      ids: rows.map((row) => row.id),
      title: rows.length === 1 ? `Delete ${first.name} forever?` : `Delete ${rows.length} items forever?`,
      detail:
        rows.length === 1 && first.kind === 'notebook'
          ? `The notebook and its ${countLabel(first.noteCount, 'note')} are deleted with their files, summaries, flashcards and quizzes. This can't be undone.`
          : `${rows.length === 1 ? 'The note is' : 'They are'} deleted with ${rows.length === 1 ? 'its' : 'their'} files, summaries, flashcards and quizzes. This can't be undone.`,
    });
  }

  const loading = items === null;
  const rows = items ?? [];
  const selectedRows = rows.filter((item) => selection.has(item.id));

  return (
    <div className="lb-scroll">
      <div className="lb-page">
        <header className="lb-ph">
          <div className="lb-pht">
            <p className="lb-eyebrow">Library</p>
            <h1 className="lb-h1">Trash</h1>
            <p className="lb-lbl">
              Deleted notebooks and notes stay here for 30 days. After that they are deleted forever.
            </p>
          </div>
          {rows.length > 0 ? (
            <button className="lb-btn" type="button" onClick={() => setPending('empty')}>
              <Icon name="trash" small />
              Empty trash
            </button>
          ) : null}
        </header>
        {loading ? (
          <Loading label="Loading the trash…" className="lb-skbox">
            <SkeletonRows rows={4} detail />
          </Loading>
        ) : rows.length === 0 ? (
          <div className="lb-rl">
            <p className="lb-lbl lb-rl-empty">
              <strong className="lb-tt2">Trash is empty</strong>
              <br />
              Notebooks and notes you delete show up here, and you can restore them for 30 days.
            </p>
          </div>
        ) : (
          <ul className="lb-rl sel trl" aria-label="Trash" data-selecting={selection.count > 0}>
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
            Restore
          </button>
          <button className="lb-btn" type="button" onClick={() => askDeleteForever(selectedRows)}>
            <Icon name="trash" small />
            Delete forever
          </button>
        </SelectionBar>
      </div>

      {pending === 'empty' ? (
        <ConfirmDialog
          title="Empty trash?"
          confirmLabel="Empty trash"
          icon="trash"
          onConfirm={emptyTrash}
          onClose={() => setPending(null)}
        >
          {rows.length === 1 ? 'The item in the trash is' : `All ${rows.length} items in the trash are`} deleted
          forever. This can&apos;t be undone.
        </ConfirmDialog>
      ) : pending ? (
        <ConfirmDialog
          title={pending.title}
          confirmLabel="Delete forever"
          icon="trash"
          onConfirm={() => deleteForever(pending.ids)}
          onClose={() => setPending(null)}
        >
          {pending.detail}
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
              <span className="lb-vh">{isNotebook ? 'Notebook' : 'Note'},</span>{' '}
              {isNotebook ? countLabel(item.noteCount, 'note') : `from ${placeLabel(item.notebook, item.section)}`}
            </span>
          </p>
          <p className="lb-lbl">
            {deleted ? (
              <>
                Deleted <time dateTime={item.trashedAt}>{deleted}</time>
              </>
            ) : (
              'Deleted'
            )}
            {purge ? ` · ${purge}` : ''}
          </p>
        </div>
      </div>
      <div className="lb-tra">
        <button
          className="lb-btn g"
          type="button"
          aria-label={`Restore ${item.name}`}
          title="Restore"
          onClick={onRestore}
        >
          <Icon name="undo" small />
          <span>Restore</span>
        </button>
        <button
          className="lb-btn g"
          type="button"
          aria-label={`Delete ${item.name} forever`}
          title="Delete forever"
          onClick={onDeleteForever}
        >
          <Icon name="trash" small />
          <span>Delete forever</span>
        </button>
      </div>
    </li>
  );
}
