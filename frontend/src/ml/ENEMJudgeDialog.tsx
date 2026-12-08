import {useEffect, useId, useRef, useState} from 'react';
import {CancelModelPull, StartModelPull} from '../../wailsjs/go/main/App';
import {Icon} from '../components/ui/Icon';
import {Modal} from '../components/ui/Modal';
import {useT} from '../i18n';
import {onWailsEvent} from '../lib/wailsEvents';
import type {MissingJudge} from './enemJudge';

type PullPayload = {model?: string; status?: string; completed?: number; total?: number; message?: string};

type ENEMJudgeDialogProps = {
  judge: MissingJudge;
  /** Writes the ENEM questions, once the judge is on this computer. */
  onCreate: () => void;
  onClose: () => void;
};

/**
 * Shown when ENEM questions are asked for without the judge model that checks
 * them: says which model it is and downloads it here.
 */
export function ENEMJudgeDialog({judge, onCreate, onClose}: ENEMJudgeDialogProps) {
  const t = useT();
  const titleId = useId();
  const [stage, setStage] = useState<'missing' | 'downloading' | 'ready'>('missing');
  const [percent, setPercent] = useState(-1);
  const [error, setError] = useState('');
  const job = useRef('');

  useEffect(
    () =>
      onWailsEvent<PullPayload>('model:pull', (payload) => {
        if (payload?.model !== judge.model) return;
        const status = String(payload.status ?? '');
        if (status === 'done') return setStage('ready');
        if (status === 'canceled' || status === 'error') {
          setStage('missing');
          if (status === 'error') setError(payload.message || t('ml.judgeFailed'));
          return;
        }
        const total = Number(payload.total ?? 0);
        setPercent(total > 0 ? Math.round((Number(payload.completed ?? 0) / total) * 100) : -1);
      }),
    [judge.model, t],
  );

  async function download() {
    setError('');
    setPercent(-1);
    setStage('downloading');
    try {
      job.current = String((await StartModelPull(judge.model)) ?? '');
    } catch (err) {
      setStage('missing');
      setError(err instanceof Error ? err.message : t('ml.judgeFailed'));
    }
  }

  const title = stage === 'ready' ? t('ml.judgeReady') : t('ml.judgeFirst');
  return (
    <Modal labelledBy={titleId} onClose={onClose} focusKey={stage}>
      <div className="lb-dlgh">
        <h2 className="lb-h2" id={titleId}>
          {title}
        </h2>
        <button className="lb-ib" type="button" aria-label={t('common.close')} title={t('common.close')} onClick={onClose}>
          <Icon name="close" small />
        </button>
      </div>

      <p className="lb-lbl">
        {t('ml.judgeExplain', {generator: judge.generator, judge: judge.model, size: judge.sizeGb})}
      </p>

      {stage === 'downloading' ? (
        <div
          className={`lb-progt${percent < 0 ? ' ind' : ''}`}
          role="progressbar"
          aria-label={t('ml.judgeDownloading', {judge: judge.model})}
          aria-valuemin={0}
          aria-valuemax={100}
          aria-valuenow={percent >= 0 ? percent : undefined}
        >
          <span className="lb-progv" style={percent >= 0 ? {width: `${Math.max(percent, 4)}%`} : undefined} />
        </div>
      ) : null}

      {error ? (
        <p className="lb-alert" role="alert">
          {error}
        </p>
      ) : null}

      <div className="lb-dlga">
        {stage === 'ready' ? (
          <button className="lb-btn p" type="button" data-autofocus onClick={onCreate}>
            <Icon name="sparkle" small />
            {t('ml.judgeCreate')}
          </button>
        ) : stage === 'downloading' ? (
          <button className="lb-btn" type="button" data-autofocus onClick={() => void CancelModelPull(job.current)}>
            {t('quiz.stopDownload')}
          </button>
        ) : (
          <button className="lb-btn p" type="button" data-autofocus onClick={() => void download()}>
            <Icon name="download" small />
            {t('ml.judgeDownload', {judge: judge.model})}
          </button>
        )}
        <button className="lb-btn g" type="button" onClick={onClose}>
          {stage === 'ready' ? t('quiz.notNow') : stage === 'downloading' ? t('quiz.keepDownloading') : t('common.cancel')}
        </button>
      </div>
    </Modal>
  );
}
