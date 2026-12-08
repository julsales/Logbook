import {getLanguage, t} from '../i18n';
import type {MessageKey} from '../i18n';
import {catalog} from '../i18n/catalog';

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
  if (!(budget > 0)) return choice.compatible ? t('ai.fitsMachine') : t('ai.mayNotFitMachine');
  const size = gigabytes(budget);
  const where = choice.budgetSource === 'gpu' ? t('ai.gpu', {size}) : t('ai.ofMemory', {size});
  if (choice.compatible) return t('ai.fitsIn', {where});
  const needs = choice.needsGB ?? 0;
  return needs > 0 ? t('ai.needsMore', {needs: gigabytes(Math.ceil(needs)), where}) : t('ai.mayNotFitIn', {where});
}

/** What the model catalog says about a model, in the language of the app; the app sends it in English. */
export function modelSummary(id: string, summary: string): string {
  // The app writes it in English, so English shows it as it came.
  if (getLanguage() === 'en') return summary;
  const key = `ai.modelSummary_${id.replace(/[^a-z0-9]+/gi, '_')}`;
  return key in catalog.en ? t(key as MessageKey) : summary;
}

const LANGUAGE_CODES: Record<string, string> = {
  English: 'en',
  Portuguese: 'pt',
  Spanish: 'es',
  French: 'fr',
  German: 'de',
  Italian: 'it',
  Chinese: 'zh',
  Japanese: 'ja',
};

/** "Portuguese: documented support", said in the language of the app. */
export function languageFitLabel(fit: string): string {
  const match = /^(\w+): (documented support|support not documented)$/.exec(fit);
  const code = match ? LANGUAGE_CODES[match[1]] : undefined;
  if (!match || !code) return fit;
  const language = t(`ai.aiLanguage_${code}` as MessageKey);
  return t(match[2] === 'documented support' ? 'ai.languageDocumented' : 'ai.languageNotDocumented', {language});
}
