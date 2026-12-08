import {useCallback, useEffect, useRef, useState} from 'react';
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

function viewOfSync(payload: SyncPayload): Pick<IndexView, 'syncing' | 'waiting' | 'done' | 'total'> {
  const status = String(payload?.Status ?? '');
  return {
    syncing: status === 'running',
    waiting: status === 'error',
    done: Number(payload?.Done ?? 0),
    total: Number(payload?.Total ?? 0),
  };
}

function describe(view: IndexView): string {
  if (view.syncing) {
    return view.total > 0 ? `Indexing notes… ${view.done}/${view.total}` : 'Indexing notes…';
  }
  if (view.waiting) return 'Indexing is waiting for the embedding model.';
  return `${view.indexedNotes} ${view.indexedNotes === 1 ? 'note' : 'notes'} indexed for search`;
}

/**
 * Shows how current the note index behind general chat is. The app keeps the
 * index up to date by itself; the button only rebuilds it from scratch when
 * search results look wrong.
 */
export function KnowledgeIndexStatus() {
  const [view, setView] = useState<IndexView>(initialView);
  const [error, setError] = useState('');
  // Counts rag:sync events, so a status reply older than the last event does
  // not bring back a state that event already ended.
  const syncEvents = useRef(0);

  const refresh = useCallback(async () => {
    const eventsBefore = syncEvents.current;
    try {
      const status = await GetRAGStatus();
      // A sync event arrived meanwhile and is newer than this reply.
      if (eventsBefore !== syncEvents.current) return;
      const sync = status?.Sync;
      setView((current) => ({
        ...current,
        indexedNotes: Number(status?.IndexedNotes ?? 0),
        // A pass that started before this component mounted has already sent its events.
        ...(sync ? viewOfSync(sync) : {}),
      }));
    } catch {
      // No workspace yet or the service is not ready: keep the last known counts.
    }
  }, []);

  useEffect(() => {
    void refresh();
    return onWailsEvent<SyncPayload>('rag:sync', (payload) => {
      syncEvents.current += 1;
      setView((current) => ({...current, ...viewOfSync(payload)}));
      if (payload?.Status !== 'running') void refresh();
    });
  }, [refresh]);

  async function handleReindex() {
    setError('');
    try {
      await ReindexKnowledge();
    } catch {
      setError('Could not start rebuilding the index.');
    }
  }

  return (
    <div className="flex items-center gap-2 text-[0.8125rem] text-[var(--text-secondary)]">
      <span role="status">{describe(view)}</span>
      {view.syncing && view.total > 0 ? (
        <progress aria-label="Indexing notes" className="h-1 w-24" value={view.done} max={view.total} />
      ) : null}
      <button
        className={secondaryButton}
        type="button"
        title="The index updates itself. Rebuild it only if search results look wrong."
        disabled={view.syncing}
        onClick={() => void handleReindex()}
      >
        Rebuild index
      </button>
      {error ? <span role="alert" className="text-[var(--danger)]">{error}</span> : null}
    </div>
  );
}
