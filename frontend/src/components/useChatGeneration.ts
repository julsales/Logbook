import {useCallback, useEffect, useRef, useState} from 'react';
import {CancelOperation} from '../../wailsjs/go/main/App';
import {onWailsEvent} from '../lib/wailsEvents';

type Status = 'idle' | 'starting' | 'generating' | 'stopping';
type Run = {jobId: string; previousJobId: string; stopping: boolean; done: boolean; abandoned: boolean; cancelSent: boolean};

// The ref guards synchronous submissions; React state presents the same run.
// Keep run identity across the asynchronous start response and terminal events.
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
      if (current.current !== run || run.done) return;
      run.stopping = false;
      setStatus('generating');
      setError('Could not stop generation. Try again.');
    });
  }, []);

  const begin = useCallback(() => {
    const previous = current.current;
    if (previous && (!previous.jobId || previous.stopping)) return null;
    const run: Run = {jobId: '', previousJobId: previous?.jobId ?? '', stopping: false, done: false, abandoned: false, cancelSent: false};
    current.current = run;
    setError('');
    setStatus('starting');
    return run;
  }, []);

  const started = useCallback((run: Run, jobId: string) => {
    run.jobId = jobId;
    if (!jobId || run.done) {
      if (current.current === run) {current.current = null; setStatus('idle');}
      return;
    }
    runs.current.set(jobId, run);
    if (run.abandoned || run.stopping) {cancel(run); return;}
    if (current.current === run) setStatus('generating');
  }, [cancel]);

  const failed = useCallback((run: Run) => {
    run.done = true;
    if (current.current === run) {current.current = null; setStatus('idle');}
  }, []);

  const finish = useCallback((jobId: string) => {
    const active = current.current;
    const run = runs.current.get(jobId) ?? (active && (!jobId || !active.jobId || active.jobId === jobId) ? active : null);
    if (!run) return false;
    if (jobId) runs.current.set(jobId, run);
    run.done = true;
    if (current.current === run) {current.current = null; setStatus('idle');}
    return run.stopping;
  }, []);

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
    return () => {
      const run = current.current;
      if (run) {run.abandoned = true; cancel(run);}
      current.current = null;
      runs.current.clear();
    };
  }, [scope, cancel]);

  useEffect(() => onWailsEvent<{jobId?: string; JobID?: string}>('operation:done', (event) => {
    const jobId = String(event.jobId ?? event.JobID ?? '');
    // Operation events also belong to imports, model pulls, and other chats.
    if (runs.current.has(jobId)) finish(jobId);
  }), [finish]);

  return {status, error, begin, started, failed, finish, stop, blocked: status === 'starting' || status === 'stopping'};
}
