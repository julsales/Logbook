import {useCallback, useEffect, useRef, useState} from 'react';
import {GetRAGStatus, ReindexKnowledge} from '../../wailsjs/go/main/App';
import {onWailsEvent} from '../lib/wailsEvents';
import {t, useT} from '../i18n';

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
    return view.total > 0 ? t('chat.indexingProgress', {done: view.done, total: view.total}) : t('chat.indexing');
  }
  if (view.waiting) return t('chat.indexWaiting');
  return t('chat.indexed', {count: view.indexedNotes});
}

/**
 * Shows how current the note index behind general chat is. The app keeps the
 * index up to date by itself; the button only rebuilds it from scratch when
 * search results look wrong.
 */
export function KnowledgeIndexStatus() {
  useT();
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
      setError(t('chat.reindexFailed'));
    }
  }

  return (
    <div className="lb-idxs">
      <span role="status">{describe(view)}</span>
      {view.syncing && view.total > 0 ? (
        <progress aria-label={t('chat.indexingBar')} className="h-1 w-24" value={view.done} max={view.total} />
      ) : null}
      <button
        className="lb-btn"
        type="button"
        title={t('chat.reindexHint')}
        disabled={view.syncing}
        onClick={() => void handleReindex()}
      >
        {t('chat.reindex')}
      </button>
      {error ? (
        <span role="alert" className="text-[var(--bad-text)]">
          {error}
        </span>
      ) : null}
    </div>
  );
}
