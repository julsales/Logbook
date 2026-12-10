import {ENEMJudgeStatus, SelectedChatModel} from '../../wailsjs/go/main/App';

/** What stands between the student and ENEM questions of the selected model. */
export type JudgeBlock =
  /** The judge model that checks them still has to be downloaded. */
  | {kind: 'missing'; generator: string; model: string; sizeGb: number}
  /** Nothing can check new ones: only the original questions are served. */
  | {kind: 'unchecked'; generator: string; belowMinimum: boolean; tooLarge: string; memoryGb: number};

/** Null when ENEM questions can be written now. */
export async function enemJudgeBlock(): Promise<JudgeBlock | null> {
  const generator = await SelectedChatModel();
  const status = await ENEMJudgeStatus(generator);
  if (status?.unchecked) {
    return {
      kind: 'unchecked',
      generator,
      belowMinimum: Boolean(status.belowMinimum),
      tooLarge: status.tooLarge ?? '',
      memoryGb: status.memoryGb ?? 0,
    };
  }
  if (!status?.required || status.installed) return null;
  return {kind: 'missing', generator, model: status.model, sizeGb: status.sizeGb};
}
