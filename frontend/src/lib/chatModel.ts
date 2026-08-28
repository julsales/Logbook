export const CHAT_MODEL_EVENT = 'logbook:chat-model';

export type ChatModelChoice = {
  id: string;
  compatible: boolean;
  recommended: boolean;
  installed: boolean;
};

export function emitChatModelChange(id: string) {
  window.dispatchEvent(new CustomEvent(CHAT_MODEL_EVENT, {detail: id}));
}
