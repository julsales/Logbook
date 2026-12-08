import {useId} from 'react';
import {Icon} from '../components/ui/Icon';
import {Modal} from '../components/ui/Modal';
import {useT} from '../i18n';
import type {JudgeBlock} from './enemJudge';
import {cancelJudgeDownload, startJudgeDownload, useJudgeDownload} from './enemJudgeDownload';

type ENEMJudgeDialogProps = {
  block: JudgeBlock;
  /** Writes the ENEM questions, once nothing stands in the way. */
  onCreate: () => void;
  /** Serves the original questions, when nothing can check new ones. */
  onUseOriginals: () => void;
  onClose: () => void;
};

/**
 * Shown when ENEM questions are asked for and either the judge model that
 * checks them has to be downloaded first, or nothing can check them: this
 * computer is below the minimum requirements, or the ENEM model has no checker
 * for the selected model.
 */
export function ENEMJudgeDialog({block, onCreate, onUseOriginals, onClose}: ENEMJudgeDialogProps) {
  const t = useT();
  const titleId = useId();
  const download = useJudgeDownload();
  const mine = block.kind === 'missing' && download.model === block.model;
  const stage = block.kind === 'unchecked' ? 'unchecked' : mine && download.stage !== 'idle' ? download.stage : 'missing';
  const belowMinimum = block.kind === 'unchecked' && block.belowMinimum;
  const title = belowMinimum
    ? t('ml.judgeMinimumTitle')
    : stage === 'unchecked'
      ? t('ml.judgeUncheckedTitle')
      : stage === 'done'
        ? t('ml.judgeReady')
        : t('ml.judgeFirst');
  const percent = download.percent;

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

      {block.kind === 'missing' ? (
        <p className="lb-lbl">
          {t('ml.judgeExplain', {generator: block.generator, judge: block.model, size: block.sizeGb})}
        </p>
      ) : block.belowMinimum ? (
        <>
          <p className="lb-lbl">{t('ml.judgeMinimum')}</p>
          <p className="lb-lbl">
            {t('ml.judgeMinimumDetail', {memory: block.memoryGb, ram: Math.ceil(block.memoryGb * 2)})}
            {block.tooLarge ? ` ${t('ml.judgeMinimumModel', {judge: block.tooLarge})}` : ''}
          </p>
        </>
      ) : (
        <>
          <p className="lb-lbl">{t('ml.judgeUnchecked', {generator: block.generator})}</p>
          <p className="lb-lbl">{t('ml.judgeNoneYet', {generator: block.generator})}</p>
        </>
      )}

      {stage === 'downloading' && block.kind === 'missing' ? (
        <div
          className={`lb-progt${percent < 0 ? ' ind' : ''}`}
          role="progressbar"
          aria-label={t('ml.judgeDownloading', {judge: block.model})}
          aria-valuemin={0}
          aria-valuemax={100}
          aria-valuenow={percent >= 0 ? percent : undefined}
        >
          <span className="lb-progv" style={percent >= 0 ? {width: `${Math.max(percent, 4)}%`} : undefined} />
        </div>
      ) : null}

      {mine && download.error ? (
        <p className="lb-alert" role="alert">
          {download.error}
        </p>
      ) : null}

      <div className="lb-dlga">
        {stage === 'unchecked' ? (
          <button className="lb-btn p" type="button" data-autofocus onClick={onUseOriginals}>
            {t('ml.judgeUseOriginals')}
          </button>
        ) : stage === 'done' ? (
          <button className="lb-btn p" type="button" data-autofocus onClick={onCreate}>
            <Icon name="sparkle" small />
            {t('ml.judgeCreate')}
          </button>
        ) : stage === 'downloading' ? (
          <button className="lb-btn" type="button" data-autofocus onClick={cancelJudgeDownload}>
            {t('quiz.stopDownload')}
          </button>
        ) : block.kind === 'missing' ? (
          <button className="lb-btn p" type="button" data-autofocus onClick={() => void startJudgeDownload(block.model)}>
            <Icon name="download" small />
            {t('ml.judgeDownload', {judge: block.model})}
          </button>
        ) : null}
        <button className="lb-btn g" type="button" onClick={onClose}>
          {stage === 'done' ? t('quiz.notNow') : stage === 'downloading' ? t('quiz.keepDownloading') : t('common.cancel')}
        </button>
      </div>
    </Modal>
  );
}
