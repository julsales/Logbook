import {useEffect, useState} from 'react';
import {RemoveENEMModel, StartENEMModelDownload} from '../../wailsjs/go/main/App';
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
import {useENEMModel} from './useENEMModel';

type OperationPayload = {JobID?: string; Current?: number; Total?: number; DisplayLabel?: string; Status?: string};

/**
 * The downloadable predictive models of the ML track, next to the chat model
 * list. Each one turns on its features only once it is downloaded.
 */
export function MLModelsCard() {
  return (
    <div className={settingsCard}>
      <h4 className={`${settingsCardHeader} flex items-center gap-1.5`}>Predictive models <MLBadge /></h4>
      <p className={settingHint}>Machine learning models trained for Logbook. Each one adds its feature only after you download it.</p>
      <ENEMModelRow />
    </div>
  );
}

function ENEMModelRow() {
  const model = useENEMModel();
  const [job, setJob] = useState('');
  const [step, setStep] = useState<{current: number; total: number; label: string} | null>(null);
  const [error, setError] = useState('');

  useEffect(() => {
    if (!job) return;
    const offProgress = onWailsEvent<OperationPayload>(OPERATION_PROGRESS_EVENT, (payload) => {
      if (payload?.JobID !== job) return;
      setStep({current: Number(payload.Current ?? 0), total: Number(payload.Total ?? 0), label: String(payload.DisplayLabel ?? '')});
    });
    const offDone = onWailsEvent<OperationPayload>(OPERATION_DONE_EVENT, (payload) => {
      if (payload?.JobID !== job) return;
      setJob('');
      setStep(null);
      if (payload.Status === 'error') setError('Could not download the ENEM model. Check the internet connection and that the local AI runtime is running.');
    });
    return () => {
      offProgress();
      offDone();
    };
  }, [job]);

  async function download() {
    setError('');
    try {
      setJob((await StartENEMModelDownload()) || '');
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Could not download the ENEM model.');
    }
  }

  async function remove() {
    setError('');
    try {
      await RemoveENEMModel();
      await model.refresh();
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Could not remove the ENEM model.');
    }
  }

  const busy = job !== '';
  const percent = step && step.total > 0 ? Math.round((step.current / step.total) * 100) : -1;
  return (
    <>
      <div className={settingRow}>
        <div className={settingRowText}>
          <span className={settingLabel}>ENEM model</span>
          <span className={settingDesc}>
            {model.installed
              ? `Installed (${model.classifier}, ${model.questions} ENEM questions). Quizzes and flashcards can generate questions based on ENEM, and reviews show ENEM progress.`
              : 'Checks whether questions generated from ENEM are valid (questao_valida classifier). Adds “Generate from ENEM questions” to quizzes and flashcards, and ENEM progress to reviews.'}
          </span>
          {!model.installed && !model.published ? <span className={settingDesc}>Not published yet: the model is still being trained.</span> : null}
          {error ? <span className={`${settingDesc} text-[var(--danger)]`} role="alert">{error}</span> : null}
        </div>
        {busy ? (
          <span className="text-[0.6875rem] text-[var(--text-secondary)]" aria-live="polite">Downloading…</span>
        ) : model.installed ? (
          <button className={settingsInlineButton} type="button" aria-label="Remove the ENEM model" onClick={() => { void remove(); }}>Remove</button>
        ) : (
          <button
            className={modelDownloadButton}
            type="button"
            aria-label="Download the ENEM model"
            disabled={!model.published}
            title={model.published ? 'Download the ENEM model' : 'Not published yet'}
            onClick={() => { void download(); }}
          >
            <DownloadIcon />
            Download
          </button>
        )}
      </div>
      {busy ? (
        <div className="px-4 pb-3">
          <div
            className={modelProgressTrack}
            role="progressbar"
            aria-label="Downloading the ENEM model"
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
    </>
  );
}
