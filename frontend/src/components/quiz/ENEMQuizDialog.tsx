import {useId} from 'react';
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
          {model.installed ? 'The ENEM model is ready' : 'Download the ENEM model first'}
        </h2>
        <button className="lb-ib" type="button" aria-label="Close" title="Close" onClick={onClose}>
          <Icon name="close" small />
        </button>
      </div>

      {model.installed ? (
        <p className="lb-lbl">
          It is on this computer now, with {model.questions} ENEM questions. You can create the ENEM quiz of this note.
        </p>
      ) : (
        <>
          <p className="lb-lbl">
            An ENEM quiz is written from real ENEM questions on the subject of this note. The ENEM model has two parts:
            the set of questions, and a classifier that checks each new question before you see it.
          </p>
          <p className="lb-lbl">
            You download it once and it stays on this computer. It can be removed in Settings, under AI and Chat.
          </p>
        </>
      )}

      {!model.installed && !model.published ? (
        <p className="lb-lbl" role="status">
          The model is not published yet: it is still being trained.
        </p>
      ) : null}

      {downloading ? (
        <div className="lb-field">
          <div
            className={`lb-progt${percent < 0 ? ' ind' : ''}`}
            role="progressbar"
            aria-label="Downloading the ENEM model"
            aria-valuemin={0}
            aria-valuemax={100}
            aria-valuenow={percent >= 0 ? percent : undefined}
          >
            <span className="lb-progv" style={percent >= 0 ? {width: `${Math.max(percent, 4)}%`} : undefined} />
          </div>
          <p className="lb-lbl" aria-live="polite">
            {step?.label || 'Downloading the ENEM model…'}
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
            Create ENEM quiz
          </button>
        ) : downloading ? (
          <button className="lb-btn" type="button" data-autofocus onClick={cancelENEMModelDownload}>
            Stop download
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
            Download ENEM model
          </button>
        )}
        <button className="lb-btn g" type="button" data-autofocus={blocked ? true : undefined} onClick={onClose}>
          {model.installed ? 'Not now' : downloading ? 'Keep downloading in the background' : 'Cancel'}
        </button>
      </div>
    </Modal>
  );
}
