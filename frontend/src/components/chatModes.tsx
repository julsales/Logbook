import {t} from '../i18n';
import {MLBadge} from '../ml/MLBadge';
import type {ChatModeOption} from './ChatModeMenu';

export type ChatMode = 'ask' | 'explain' | 'socratic';

/** The modes of the note chat and of the general chat, in menu order, in the language of the app. */
export function chatModeOptions(): ChatModeOption<ChatMode>[] {
  return [
    {value: 'ask', label: t('chat.modeChat'), hint: t('chat.modeChatHint'), icon: 'chat'},
    {value: 'explain', label: t('chat.modeExplain'), hint: t('chat.modeExplainHint'), icon: 'bookOpen'},
    {
      value: 'socratic',
      label: t('chat.modeSocratic'),
      hint: t('chat.modeSocraticHint'),
      icon: 'quiz',
      badge: <MLBadge title={t('chat.socraticBadge')} />,
    },
  ];
}
