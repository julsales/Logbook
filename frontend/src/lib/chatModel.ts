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
