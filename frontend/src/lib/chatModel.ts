export const CHAT_MODEL_EVENT = 'logbook:chat-model';
export const AI_LANGUAGE_EVENT = 'logbook:ai-language';

export type ChatModelChoice = {
  id: string;
  compatible: boolean;
  recommended: boolean;
  installed: boolean;
  summary: string;
  weightGB: number;
  languageFit?: string;
  languageSupported?: boolean;
  /** Memory the model takes once loaded, and what this machine can give it. */
  needsGB?: number;
  budgetGB?: number;
  budgetSource?: 'gpu' | 'ram';
};

export function emitChatModelChange(id: string) {
  window.dispatchEvent(new CustomEvent(CHAT_MODEL_EVENT, {detail: id}));
}

// Asking to install the selected model from the chip: the menu deliberately has
// no download control, so it hands the request to whoever owns that button.
export const CHAT_MODEL_INSTALL_EVENT = 'logbook:chat-model-install';

export function emitChatModelInstall() {
  window.dispatchEvent(new CustomEvent(CHAT_MODEL_INSTALL_EVENT));
}

function gigabytes(gb: number): string {
  return `${Number.isInteger(gb) ? gb : gb.toFixed(1)} GB`;
}

/**
 * Why a model is in its group: what it needs against what this machine has.
 * The numbers come from the app, which decides the fit; without them the
 * line only says which side of the line the model is on.
 */
export function fitText(choice: Pick<ChatModelChoice, 'compatible' | 'needsGB' | 'budgetGB' | 'budgetSource'>): string {
  const budget = choice.budgetGB ?? 0;
  if (!(budget > 0)) return choice.compatible ? 'Fits this machine' : 'May not fit this machine';
  const where = choice.budgetSource === 'gpu' ? `${gigabytes(budget)} GPU` : `${gigabytes(budget)} of memory`;
  if (choice.compatible) return `Fits in ${where}`;
  const needs = choice.needsGB ?? 0;
  return needs > 0 ? `Needs about ${gigabytes(Math.ceil(needs))}, more than the ${where}` : `May not fit in ${where}`;
}
