import {RemoveENEMModel, RemoveSocraticModel} from '../../wailsjs/go/main/App';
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
import {t as translate, useT} from '../i18n';
import {MLBadge} from './MLBadge';
import {
  cancelENEMModelDownload,
  setENEMModelError,
  startENEMModelDownload,
  useENEMModelDownload,
} from './enemModelDownload';
import {useENEMModel} from './useENEMModel';
import {useSocraticModel} from './socraticModel';
import {
  cancelSocraticModelDownload,
  setSocraticModelError,
  startSocraticModelDownload,
  useSocraticModelDownload,
} from './socraticModelDownload';

/**
 * The downloadable predictive models of the ML track, next to the chat model
 * list. Each one turns on its features only once it is downloaded.
 */
export function MLModelsCard() {
  const t = useT();
  return (
    <div className={settingsCard}>
      <h3 className={`${settingsCardHeader} flex items-center gap-1.5`}>
        {t('ml.cardTitle')} <MLBadge />
      </h3>
      <p className={settingHint}>{t('ml.cardHint')}</p>
      <ENEMModelRow />
      <SocraticModelRow />
    </div>
  );
}

function ENEMModelRow() {
  const t = useT();
  const model = useENEMModel();
  const {job, step, error} = useENEMModelDownload();

  async function remove() {
    setENEMModelError('');
    try {
      await RemoveENEMModel();
      await model.refresh();
    } catch (err) {
      setENEMModelError(err instanceof Error ? err.message : translate('ml.removeEnemFailed'));
    }
  }

  const busy = job !== '';
  const percent = step && step.total > 0 ? Math.round((step.current / step.total) * 100) : -1;
  return (
    <>
      <div className={settingRow}>
        <div className={settingRowText}>
          <span className={settingLabel}>{t('ml.enemModel')}</span>
          <span className={settingDesc}>
            {model.installed
              ? t('ml.enemInstalled', {classifier: model.classifier, questions: model.questions})
              : t('ml.enemDescription')}
          </span>
          {!model.installed && !model.published ? <span className={settingDesc}>{t('ml.notPublished')}</span> : null}
          {error ? (
            <span className={`${settingDesc} text-[var(--bad-text)]`} role="alert">
              {error}
            </span>
          ) : null}
        </div>
        {busy ? (
          <span className="flex items-center gap-2">
            <span className="text-[0.8125rem] text-[var(--text-secondary)]" aria-live="polite">
              {t('ml.downloadingDots')}
            </span>
            <button
              className={settingsInlineButton}
              type="button"
              aria-label={t('ml.stopEnem')}
              onClick={cancelENEMModelDownload}
            >
              {t('ml.stop')}
            </button>
          </span>
        ) : model.installed ? (
          <button
            className={settingsInlineButton}
            type="button"
            aria-label={t('ml.removeEnem')}
            onClick={() => {
              void remove();
            }}
          >
            {t('ml.remove')}
          </button>
        ) : (
          <button
            className={modelDownloadButton}
            type="button"
            aria-label={t('ml.downloadEnem')}
            disabled={!model.published}
            title={model.published ? t('ml.downloadEnem') : t('ml.notPublishedShort')}
            onClick={() => {
              void startENEMModelDownload();
            }}
          >
            <DownloadIcon />
            {t('ml.download')}
          </button>
        )}
      </div>
      {busy ? (
        <div className="px-4 pb-3">
          <div
            className={modelProgressTrack}
            role="progressbar"
            aria-label={t('ml.downloadingEnem')}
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

function SocraticModelRow() {
  const t = useT();
  const model = useSocraticModel();
  const {busy, percent, error} = useSocraticModelDownload();

  async function remove() {
    setSocraticModelError('');
    try {
      await RemoveSocraticModel();
      await model.refresh();
    } catch (err) {
      setSocraticModelError(err instanceof Error ? err.message : translate('ml.removeSocraticFailed'));
    }
  }

  return (
    <>
      <div className={settingRow}>
        <div className={settingRowText}>
          <span className={settingLabel}>{t('ml.socraticModel')}</span>
          <span className={settingDesc}>
            {model.installed ? t('ml.socraticInstalled') : t('ml.socraticDescription', {size: model.weightGB || 1.4})}
          </span>
          {!model.installed && !model.published ? <span className={settingDesc}>{t('ml.notPublished')}</span> : null}
          {error ? (
            <span className={`${settingDesc} text-[var(--bad-text)]`} role="alert">
              {error}
            </span>
          ) : null}
        </div>
        {busy ? (
          <span className="flex items-center gap-2">
            <span className="text-[0.8125rem] tabular-nums text-[var(--text-secondary)]" aria-live="polite">
              {percent >= 0 ? `${percent}%` : t('ml.downloadingDots')}
            </span>
            <button
              className={settingsInlineButton}
              type="button"
              aria-label={t('ml.stopSocratic')}
              onClick={cancelSocraticModelDownload}
            >
              {t('ml.stop')}
            </button>
          </span>
        ) : model.installed ? (
          <button
            className={settingsInlineButton}
            type="button"
            aria-label={t('ml.removeSocratic')}
            onClick={() => {
              void remove();
            }}
          >
            {t('ml.remove')}
          </button>
        ) : (
          <button
            className={modelDownloadButton}
            type="button"
            aria-label={t('ml.downloadSocratic')}
            disabled={!model.published}
            title={model.published ? t('ml.downloadSocratic') : t('ml.notPublishedShort')}
            onClick={() => {
              void startSocraticModelDownload(model.id);
            }}
          >
            <DownloadIcon />
            {t('ml.download')}
          </button>
        )}
      </div>
      {busy ? (
        <div className="px-4 pb-3">
          <div
            className={modelProgressTrack}
            role="progressbar"
            aria-label={t('ml.downloadingSocratic')}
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
