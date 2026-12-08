import {useId} from 'react';
import {useT} from '../../i18n';
import {cancelENEMModelDownload, startENEMModelDownload, useENEMModelDownload} from '../../ml/enemModelDownload';
import {useENEMModel} from '../../ml/useENEMModel';
import {Icon} from '../ui/Icon';
import {Modal} from '../ui/Modal';

type ENEMQuizDialogProps = {
  /** Writes the ENEM quiz, once the model is on this computer. */
  onCreate: () => void;
  onClose: () => void;
};

/**
 * Shown when an ENEM quiz is asked for without the ENEM model: says what the
 * model is, downloads it here, and offers the quiz as soon as it is ready.
 */
export function ENEMQuizDialog({onCreate, onClose}: ENEMQuizDialogProps) {
  const t = useT();
  const titleId = useId();
  const model = useENEMModel();
  const {job, step, error} = useENEMModelDownload();
  const downloading = job !== '';
  const percent = step && step.total > 0 ? Math.round((step.current / step.total) * 100) : -1;
  const stage = model.installed ? 'ready' : downloading ? 'downloading' : 'missing';
  // A download that cannot start yet leaves the focus on the way out.
  const blocked = stage === 'missing' && !model.published;

  return (
    <Modal labelledBy={titleId} onClose={onClose} focusKey={`${stage}:${blocked}`}>
      <div className="lb-dlgh">
        <h2 className="lb-h2" id={titleId}>
          {model.installed ? t('quiz.enemReady') : t('quiz.enemDownloadFirst')}
        </h2>
        <button
          className="lb-ib"
          type="button"
          aria-label={t('common.close')}
          title={t('common.close')}
          onClick={onClose}
        >
          <Icon name="close" small />
        </button>
      </div>

      {model.installed ? (
        <p className="lb-lbl">{t('quiz.enemOnComputer', {questions: model.questions})}</p>
      ) : (
        <>
          <p className="lb-lbl">{t('quiz.enemExplain1')}</p>
          <p className="lb-lbl">{t('quiz.enemExplain2')}</p>
        </>
      )}

      {!model.installed && !model.published ? (
        <p className="lb-lbl" role="status">
          {t('quiz.enemNotPublished')}
        </p>
      ) : null}

      {downloading ? (
        <div className="lb-field">
          <div
            className={`lb-progt${percent < 0 ? ' ind' : ''}`}
            role="progressbar"
            aria-label={t('quiz.enemDownloading')}
            aria-valuemin={0}
            aria-valuemax={100}
            aria-valuenow={percent >= 0 ? percent : undefined}
          >
            <span className="lb-progv" style={percent >= 0 ? {width: `${Math.max(percent, 4)}%`} : undefined} />
          </div>
          <p className="lb-lbl" aria-live="polite">
            {step?.label || t('quiz.enemDownloadingDots')}
          </p>
        </div>
      ) : null}

      {error ? (
        <p className="lb-alert" role="alert">
          {error}
        </p>
      ) : null}

      <div className="lb-dlga">
        {model.installed ? (
          <button className="lb-btn p" type="button" data-autofocus onClick={onCreate}>
            <Icon name="sparkle" small />
            {t('quiz.createEnemQuiz')}
          </button>
        ) : downloading ? (
          <button className="lb-btn" type="button" data-autofocus onClick={cancelENEMModelDownload}>
            {t('quiz.stopDownload')}
          </button>
        ) : (
          <button
            className="lb-btn p"
            type="button"
            data-autofocus={blocked ? undefined : true}
            disabled={blocked}
            onClick={() => void startENEMModelDownload()}
          >
            <Icon name="download" small />
            {t('quiz.downloadEnem')}
          </button>
        )}
        <button className="lb-btn g" type="button" data-autofocus={blocked ? true : undefined} onClick={onClose}>
          {model.installed ? t('quiz.notNow') : downloading ? t('quiz.keepDownloading') : t('common.cancel')}
        </button>
      </div>
    </Modal>
  );
}
