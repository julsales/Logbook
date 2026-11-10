import {useEffect, useState} from 'react';
import {StartENEMDatasetImport, StartENEMPackDownload} from '../../wailsjs/go/main/App';
import {onWailsEvent} from '../lib/wailsEvents';
import {DownloadIcon} from '../components/DownloadIcon';
import {
  modelDownloadButton,
  modelProgressFill,
  modelProgressTrack,
  settingDesc,
  settingHint,
  settingLabel,
  settingRow,
  settingRowText,
  settingsCard,
  settingsCardHeader,
  settingsInlineButton,
} from '../components/classes';
import {MLBadge} from './MLBadge';
import {OPERATION_DONE_EVENT, OPERATION_PROGRESS_EVENT} from './enemQuestions';
import {useENEMPack} from './useENEMPack';

type OperationPayload = {JobID?: string; Current?: number; Total?: number; DisplayLabel?: string; Status?: string};
type Job = {id: string; kind: 'download' | 'import'};

/**
 * The optional ENEM pack (ML track). Nothing ENEM shows in the app until this
 * pack is downloaded, or imported from a folder when offline.
 */
export function ENEMPackCard() {
  const {questions, installed} = useENEMPack();
  const [job, setJob] = useState<Job | null>(null);
  const [step, setStep] = useState<{current: number; total: number; label: string} | null>(null);
  const [error, setError] = useState('');

  useEffect(() => {
    if (!job) return;
    const offProgress = onWailsEvent<OperationPayload>(OPERATION_PROGRESS_EVENT, (payload) => {
      if (payload?.JobID !== job.id) return;
      setStep({current: Number(payload.Current ?? 0), total: Number(payload.Total ?? 0), label: String(payload.DisplayLabel ?? '')});
    });
    const offDone = onWailsEvent<OperationPayload>(OPERATION_DONE_EVENT, (payload) => {
      if (payload?.JobID !== job.id) return;
      setJob(null);
      setStep(null);
      if (payload.Status === 'error') {
        setError(job.kind === 'download'
          ? 'Could not download the ENEM pack. Check the internet connection and that the local AI runtime is running.'
          : 'Could not import the ENEM dataset. Check the folder and that the local AI runtime is running.');
      }
    });
    return () => {
      offProgress();
      offDone();
    };
  }, [job]);

  async function start(kind: Job['kind']) {
    setError('');
    try {
      const id = kind === 'download' ? await StartENEMPackDownload() : await StartENEMDatasetImport();
      if (id) setJob({id, kind});
    } catch (err) {
      setError(err instanceof Error ? err.message : `Could not ${kind} the ENEM pack.`);
    }
  }

  const busy = job !== null;
  const percent = step && step.total > 0 ? Math.round((step.current / step.total) * 100) : -1;
  return (
    <div className={settingsCard}>
      <h4 className={settingsCardHeader}>Optional packs</h4>
      <p className={settingHint}>Extra features you add only if you want them. Without a pack, the app shows nothing about it.</p>
      <div className={settingRow}>
        <div className={settingRowText}>
          <span className={`${settingLabel} flex items-center gap-1.5`}>ENEM pack <MLBadge /></span>
          <span className={settingDesc}>
            {installed
              ? `${questions} ENEM questions installed. Notes can generate quiz questions and flashcards from them, and reviews show ENEM progress.`
              : 'Text-only ENEM questions (2022–2024). Adds “Generate from ENEM questions” to quizzes and flashcards, and ENEM progress to reviews. Downloading needs internet once; everything else stays on this machine.'}
          </span>
          {error ? <span className={`${settingDesc} text-[var(--danger)]`} role="alert">{error}</span> : null}
          {!busy ? (
            <button className={`${settingsInlineButton} self-start px-0`} type="button" onClick={() => { void start('import'); }}>
              Import from a folder instead
            </button>
          ) : null}
        </div>
        {busy ? (
          <span className="text-[0.6875rem] text-[var(--text-secondary)]" aria-live="polite">
            {job.kind === 'download' ? 'Downloading…' : 'Importing…'}
          </span>
        ) : (
          <button
            className={modelDownloadButton}
            type="button"
            aria-label={installed ? 'Download the ENEM pack again' : 'Download the ENEM pack'}
            onClick={() => { void start('download'); }}
          >
            <DownloadIcon />
            {installed ? 'Download again' : 'Download'}
          </button>
        )}
      </div>
      {busy ? (
        <div className="px-4 pb-3">
          <div
            className={modelProgressTrack}
            role="progressbar"
            aria-label="Installing the ENEM pack"
            aria-valuemin={0}
            aria-valuemax={100}
            aria-valuenow={percent >= 0 ? percent : undefined}
          >
            <div
              className={percent >= 0 ? modelProgressFill : `${modelProgressFill} progress-indeterminate`}
              style={percent >= 0 ? {width: `${Math.max(percent, 5)}%`} : undefined}
            />
          </div>
          {step?.label ? <p className={`${settingDesc} m-0 mt-1`}>{step.label}</p> : null}
        </div>
      ) : null}
    </div>
  );
}
