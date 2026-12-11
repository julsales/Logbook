import {useCallback, useRef, useState} from 'react';
import {QuizGenerationStatus} from '../../wailsjs/go/main/App';
import {ENEMQuizDialog} from '../components/quiz/ENEMQuizDialog';
import {t as translate} from '../i18n';
import {errorMessage} from '../lib/quiz';
import {ENEMJudgeDialog} from './ENEMJudgeDialog';
import {enemJudgeBlock, type JudgeBlock} from './enemJudge';
import {forgetFinishedDownload} from './enemJudgeDownload';

type Dialog = 'model' | {judge: JudgeBlock; run: () => void} | null;

/**
 * Starting an ENEM quiz, wherever it is asked for: without the ENEM model a
 * dialog offers its download, and before ENEM questions are written another
 * one says what the judge that checks them needs. generate writes the quiz.
 */
export function useENEMQuizStart(generate: () => void, onError: (message: string) => void) {
  const [checking, setChecking] = useState(false);
  const [dialog, setDialog] = useState<Dialog>(null);
  const generateRef = useRef(generate);
  generateRef.current = generate;
  const onErrorRef = useRef(onError);
  onErrorRef.current = onError;

  /** Writes ENEM questions, after saying what the judge that checks them needs. */
  const withJudge = useCallback(async (run: () => void) => {
    try {
      const judge = await enemJudgeBlock();
      if (judge?.kind === 'missing') forgetFinishedDownload(judge.model);
      setDialog(judge ? {judge, run} : null);
      if (!judge) run();
    } catch (err) {
      setDialog(null);
      onErrorRef.current(errorMessage(err, translate('ml.enemGenerateFailed')));
    }
  }, []);

  const write = useCallback(() => generateRef.current(), []);

  /** An ENEM quiz needs the ENEM model; without it the dialog offers the download. */
  const start = useCallback(async () => {
    if (checking) return;
    setChecking(true);
    try {
      const status = await QuizGenerationStatus();
      if (status?.enemAvailable) await withJudge(write);
      else setDialog('model');
    } catch {
      setDialog('model');
    } finally {
      setChecking(false);
    }
  }, [checking, withJudge, write]);

  const close = useCallback(() => setDialog(null), []);
  const judging = dialog && typeof dialog === 'object' ? dialog : null;

  const dialogs = (
    <>
      {dialog === 'model' ? <ENEMQuizDialog onCreate={() => void withJudge(write)} onClose={close} /> : null}
      {judging ? (
        <ENEMJudgeDialog
          block={judging.judge}
          onCreate={() => void withJudge(judging.run)}
          onUseOriginals={() => {
            setDialog(null);
            judging.run();
          }}
          onClose={close}
        />
      ) : null}
    </>
  );

  return {start, checking, dialogs, close, open: dialog !== null};
}
