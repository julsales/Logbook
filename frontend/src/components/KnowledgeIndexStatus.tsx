import {useCallback, useEffect, useState} from 'react';
import {GetRAGStatus, ReindexKnowledge} from '../../wailsjs/go/main/App';
import {onWailsEvent} from '../lib/wailsEvents';
import {secondaryButton} from './classes';

type SyncPayload = {
  Status?: string;
  Done?: number;
  Total?: number;
};

type IndexView = {
  indexedNotes: number;
  syncing: boolean;
  done: number;
  total: number;
  waiting: boolean;
};

const initialView: IndexView = {indexedNotes: 0, syncing: false, done: 0, total: 0, waiting: false};

function describe(view: IndexView): string {
  if (view.syncing) {
    return view.total > 0 ? `Indexing notes… ${view.done}/${view.total}` : 'Indexing notes…';
  }
  if (view.waiting) return 'Indexing is waiting for the embedding model.';
  return `${view.indexedNotes} ${view.indexedNotes === 1 ? 'note' : 'notes'} indexed for search`;
}

/** Shows how current the note index behind general chat is, with a manual rebuild. */
export function KnowledgeIndexStatus() {
  const [view, setView] = useState<IndexView>(initialView);
  const [error, setError] = useState('');

  const refresh = useCallback(async () => {
    try {
      const status = await GetRAGStatus();
      setView((current) => ({...current, indexedNotes: Number(status?.IndexedNotes ?? 0)}));
    } catch {
      // No workspace yet or the service is not ready: keep the last known counts.
    }
  }, []);

  useEffect(() => {
    void refresh();
    return onWailsEvent<SyncPayload>('rag:sync', (payload) => {
      const status = String(payload?.Status ?? '');
      setView((current) => ({
        ...current,
        syncing: status === 'running',
        waiting: status === 'error',
        done: Number(payload?.Done ?? 0),
        total: Number(payload?.Total ?? 0),
      }));
      if (status !== 'running') void refresh();
    });
  }, [refresh]);

  async function handleReindex() {
    setError('');
    try {
      await ReindexKnowledge();
    } catch {
      setError('Could not start reindexing.');
    }
  }

  return (
    <div className="flex items-center gap-2 text-[0.8125rem] text-[var(--text-secondary)]">
      <span role="status">{describe(view)}</span>
      <button className={secondaryButton} type="button" disabled={view.syncing} onClick={() => void handleReindex()}>
        Reindex
      </button>
      {error ? <span role="alert" className="text-[var(--danger)]">{error}</span> : null}
    </div>
  );
}
