import {ENEMJudgeStatus, SelectedChatModel} from '../../wailsjs/go/main/App';

/** The judge model that still has to be downloaded before ENEM questions can be written. */
export type MissingJudge = {
  generator: string;
  model: string;
  sizeGb: number;
};

/** Null when the selected model's ENEM questions can be written now. */
export async function missingENEMJudge(): Promise<MissingJudge | null> {
  const generator = await SelectedChatModel();
  const status = await ENEMJudgeStatus(generator);
  if (!status?.required || status.installed) return null;
  return {generator, model: status.model, sizeGb: status.sizeGb};
}
