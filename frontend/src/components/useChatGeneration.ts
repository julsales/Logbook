import {useCallback, useEffect, useRef, useState} from 'react';
import {CancelOperation} from '../../wailsjs/go/main/App';
import {onWailsEvent} from '../lib/wailsEvents';
import {t} from '../i18n';

type Status = 'idle' | 'starting' | 'generating' | 'stopping';
type Terminal = {kind: 'done' | 'error' | 'operation'; message?: string};
export type Outcome = Terminal & {current: boolean; stopped: boolean};
/** Adopts a reply the backend is still generating; false when it is not shown as generating. */
export type Adopt = (jobId: string, onTerminal: (outcome: Outcome) => void) => boolean;
/** A reply the backend is still generating: its job and the question that asked for it. */
export type RunningReply = {jobId: string; message: string};

/** Asks the backend which reply is still generating; none when it cannot tell. */
export async function lookupRunningReply(
  lookup: () => Promise<{jobId?: string; message?: string} | null | undefined>,
): Promise<RunningReply> {
  try {
    const pending = await lookup();
    return {jobId: String(pending?.jobId ?? ''), message: String(pending?.message ?? '')};
  } catch {
    return {jobId: '', message: ''};
  }
}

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
  // Bumped when the scope changes, so a lookup started for another chat is ignored.
  const generation = useRef(0);
  // Terminals no run owned, seen while a resume looked its job up.
  const watches = useRef(new Set<Map<string, Terminal>>());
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

  const record = useCallback((jobId: string, terminal: Terminal) => {
    for (const seen of watches.current) seen.set(jobId, terminal);
  }, []);

  const finish = useCallback((jobId: string, terminal: Terminal) => {
    // Synchronous Send can emit id-less events. UI Start/Steer always returns
    // a job id, so those events cannot safely identify any UI-owned run.
    if (!jobId) return;
    const run = runs.current.get(jobId);
    if (run) {complete(run, terminal); return;}
    record(jobId, terminal);
    const pending = current.current;
    if (pending && !pending.jobId && terminal.kind !== 'operation') {
      pending.early.set(jobId, terminal);
    }
  }, [complete, record]);

  // A chat opened again resumes the reply its backend is still generating
  // (leaving does not stop it). Call resume before looking the job up and
  // adopt it once the transcript is shown: a reply that ended in between goes
  // to onTerminal instead of showing as generating.
  const resume = useCallback((): Adopt => {
    const lookup = generation.current;
    const seen = new Map<string, Terminal>();
    watches.current.add(seen);
    return (jobId, onTerminal) => {
      watches.current.delete(seen);
      if (lookup !== generation.current || !jobId || current.current || runs.current.has(jobId)) return false;
      const terminal = seen.get(jobId);
      if (terminal) {onTerminal({...terminal, current: true, stopped: false}); return false;}
      const run: Run = {
        jobId, previousJobId: '', stopping: false, done: false, abandoned: false, cancelSent: false,
        early: new Map(), onTerminal,
      };
      current.current = run;
      runs.current.set(jobId, run);
      setError('');
      setStatus('generating');
      return true;
    };
  }, []);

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
      generation.current += 1;
      watches.current.clear();
    };
  }, [scope, cancel]);

  useEffect(() => onWailsEvent<{jobId?: string; JobID?: string}>('operation:done', (event) => {
    // Imports, model pulls and other chats share this channel. Cache only
    // chat-specific early terminals; operation events require a known owner.
    const jobId = String(event.jobId ?? event.JobID ?? '');
    if (runs.current.has(jobId)) finish(jobId, {kind: 'operation'});
    else if (jobId) record(jobId, {kind: 'operation'});
  }), [finish, record]);

  return {
    status, error, begin, started, failed, finish, stop, idle, resume,
    blocked: status === 'starting' || status === 'stopping',
  };
}
