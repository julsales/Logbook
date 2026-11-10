import {useEffect, useState} from 'react';
import {RemoveENEMModel, RemoveSocraticModel, StartSocraticModelDownload} from '../../wailsjs/go/main/App';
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
import {cancelENEMModelDownload, setENEMModelError, startENEMModelDownload, useENEMModelDownload} from './enemModelDownload';
import {useENEMModel} from './useENEMModel';
import {useSocraticModel} from './socraticModel';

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
      <SocraticModelRow />
    </div>
  );
}

function ENEMModelRow() {
  const model = useENEMModel();
  const {job, step, error} = useENEMModelDownload();

  async function remove() {
    setENEMModelError('');
    try {
      await RemoveENEMModel();
      await model.refresh();
    } catch (err) {
      setENEMModelError(err instanceof Error ? err.message : 'Could not remove the ENEM model.');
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
          <span className="flex items-center gap-2">
            <span className="text-[0.6875rem] text-[var(--text-secondary)]" aria-live="polite">Downloading…</span>
            <button className={settingsInlineButton} type="button" aria-label="Stop downloading the ENEM model" onClick={cancelENEMModelDownload}>Stop</button>
          </span>
        ) : model.installed ? (
          <button className={settingsInlineButton} type="button" aria-label="Remove the ENEM model" onClick={() => { void remove(); }}>Remove</button>
        ) : (
          <button
            className={modelDownloadButton}
            type="button"
            aria-label="Download the ENEM model"
            disabled={!model.published}
            title={model.published ? 'Download the ENEM model' : 'Not published yet'}
            onClick={() => { void startENEMModelDownload(); }}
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

type PullPayload = {model?: string; status?: string; completed?: number; total?: number; message?: string};

function SocraticModelRow() {
  const model = useSocraticModel();
  const [busy, setBusy] = useState(false);
  const [percent, setPercent] = useState(-1);
  const [error, setError] = useState('');

  useEffect(() => {
    if (!busy || !model.id) return;
    return onWailsEvent<PullPayload>('model:pull', (payload) => {
      if (payload?.model !== model.id) return;
      const status = String(payload.status ?? '');
      if (status === 'done' || status === 'canceled' || status === 'error') {
        setBusy(false);
        setPercent(-1);
        if (status === 'error') setError(payload.message || 'Could not download the Socratic model. Check the internet connection and try again.');
        void model.refresh();
        return;
      }
      const total = Number(payload.total ?? 0);
      setPercent(total > 0 ? Math.round((Number(payload.completed ?? 0) / total) * 100) : -1);
    });
  }, [busy, model]);

  async function download() {
    setError('');
    try {
      await StartSocraticModelDownload();
      setBusy(true);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Could not download the Socratic model.');
    }
  }

  async function remove() {
    setError('');
    try {
      await RemoveSocraticModel();
      await model.refresh();
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Could not remove the Socratic model.');
    }
  }

  return (
    <>
      <div className={settingRow}>
        <div className={settingRowText}>
          <span className={settingLabel}>Socratic model</span>
          <span className={settingDesc}>
            {model.installed
              ? 'Installed. Socratic mode in chat uses this model.'
              : `A tutor model fine-tuned to answer with guiding questions (Qwen3-1.7B, about ${model.weightGB || 1.4} GB). Turns on Socratic mode in chat.`}
          </span>
          {!model.installed && !model.published ? <span className={settingDesc}>Not published yet: the model is still being trained.</span> : null}
          {error ? <span className={`${settingDesc} text-[var(--danger)]`} role="alert">{error}</span> : null}
        </div>
        {busy ? (
          <span className="text-[0.6875rem] tabular-nums text-[var(--text-secondary)]" aria-live="polite">{percent >= 0 ? `${percent}%` : 'Downloading…'}</span>
        ) : model.installed ? (
          <button className={settingsInlineButton} type="button" aria-label="Remove the Socratic model" onClick={() => { void remove(); }}>Remove</button>
        ) : (
          <button
            className={modelDownloadButton}
            type="button"
            aria-label="Download the Socratic model"
            disabled={!model.published}
            title={model.published ? 'Download the Socratic model' : 'Not published yet'}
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
            aria-label="Downloading the Socratic model"
            aria-valuemin={0}
            aria-valuemax={100}
            aria-valuenow={percent >= 0 ? percent : undefined}
          >
            <div
              className={percent >= 0 ? modelProgressFill : `${modelProgressFill} progress-indeterminate`}
              style={percent >= 0 ? {width: `${Math.max(percent, 5)}%`} : undefined}
            />
          </div>
        </div>
      ) : null}
    </>
  );
}
