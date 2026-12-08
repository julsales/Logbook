import {useCallback, useEffect, useRef, useState} from 'react';
import {CancelOperation} from '../../wailsjs/go/main/App';
import {onWailsEvent} from '../lib/wailsEvents';
import {t} from '../i18n';

type Status = 'idle' | 'starting' | 'generating' | 'stopping';
type Terminal = {kind: 'done' | 'error' | 'operation'; message?: string};
type Outcome = Terminal & {current: boolean; stopped: boolean};
type Run = {
  jobId: string; previousJobId: string; stopping: boolean; done: boolean;
  abandoned: boolean; cancelSent: boolean;
  early: Map<string, Terminal>;
  onTerminal: (outcome: Outcome) => void;
};

// Only live jobs are retained; abandoned runs keep generating in the backend. Early chat events belong to a pending start's
// inbox until its response identifies which (if any) event belongs to that run.
export function useChatGeneration(scope: string) {
  const current = useRef<Run | null>(null);
  const runs = useRef(new Map<string, Run>());
  const [status, setStatus] = useState<Status>('idle');
  const [error, setError] = useState('');

  const cancel = useCallback((run: Run) => {
    if (!run.jobId || run.done || run.cancelSent) return;
    run.cancelSent = true;
    void Promise.resolve().then(() => CancelOperation(run.jobId)).catch(() => {
      run.cancelSent = false;
      if (current.current !== run || run.done || run.abandoned) return;
      run.stopping = false;
      setStatus('generating');
      setError(t('chat.stopGenerationFailed'));
    });
  }, []);

  const complete = useCallback((run: Run, terminal: Terminal) => {
    if (run.done || run.abandoned) return;
    const isCurrent = current.current === run;
    run.done = true;
    runs.current.delete(run.jobId);
    run.early.clear();
    if (isCurrent) {current.current = null; setStatus('idle'); setError('');}
    run.onTerminal({...terminal, current: isCurrent, stopped: run.stopping});
  }, []);

  const begin = useCallback((onTerminal: Run['onTerminal']) => {
    const previous = current.current;
    if (previous && (!previous.jobId || previous.stopping)) return null;
    const run: Run = {
      jobId: '', previousJobId: previous?.jobId ?? '', stopping: false,
      done: false, abandoned: false, cancelSent: false, early: new Map(), onTerminal,
    };
    current.current = run;
    setError('');
    setStatus('starting');
    return run;
  }, []);

  const started = useCallback((run: Run, jobId: string) => {
    run.jobId = jobId;
    // Cleanup can precede the start response. Leaving keeps the job running in
    // the background; only an explicit Stop is still honored.
    if (run.abandoned) {if (run.stopping) cancel(run); return;}
    const terminal = run.early.get(jobId);
    run.early.clear();
    if (terminal) {complete(run, terminal); return;}
    if (!jobId) {complete(run, {kind: 'operation'}); return;}
    runs.current.set(jobId, run);
    if (run.stopping) {cancel(run); return;}
    if (current.current === run) setStatus('generating');
  }, [cancel, complete]);

  const failed = useCallback((run: Run) => {
    const isCurrent = current.current === run && !run.abandoned;
    run.done = true;
    runs.current.delete(run.jobId);
    run.early.clear();
    if (isCurrent) {current.current = null; setStatus('idle');}
    return isCurrent;
  }, []);

  const finish = useCallback((jobId: string, terminal: Terminal) => {
    // Synchronous Send can emit id-less events. UI Start/Steer always returns
    // a job id, so those events cannot safely identify any UI-owned run.
    if (!jobId) return;
    const run = runs.current.get(jobId);
    if (run) {complete(run, terminal); return;}
    const pending = current.current;
    if (pending && !pending.jobId && terminal.kind !== 'operation') {
      pending.early.set(jobId, terminal);
    }
  }, [complete]);

  const idle = useCallback(() => current.current === null, []);
  const stop = useCallback(() => {
    const run = current.current;
    if (!run || run.stopping) return;
    run.stopping = true;
    setError('');
    setStatus('stopping');
    cancel(run);
  }, [cancel]);

  useEffect(() => {
    setStatus('idle');
    setError('');
    return () => {
      const live = new Set(runs.current.values());
      if (current.current) live.add(current.current);
      for (const run of live) {
        run.abandoned = true;
        run.early.clear();
        // Leaving a note/chat does not cancel generation (maintainer decision);
        // a Stop the user already requested is still delivered.
        if (run.stopping) cancel(run);
      }
      current.current = null;
      runs.current.clear();
    };
  }, [scope, cancel]);

  useEffect(() => onWailsEvent<{jobId?: string; JobID?: string}>('operation:done', (event) => {
    // Imports, model pulls and other chats share this channel. Cache only
    // chat-specific early terminals; operation events require a known owner.
    const jobId = String(event.jobId ?? event.JobID ?? '');
    if (runs.current.has(jobId)) finish(jobId, {kind: 'operation'});
  }), [finish]);

  return {status, error, begin, started, failed, finish, stop, idle, blocked: status === 'starting' || status === 'stopping'};
}
