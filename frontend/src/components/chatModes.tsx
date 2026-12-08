import {MLBadge} from '../ml/MLBadge';
import type {ChatModeOption} from './ChatModeMenu';

export type ChatMode = 'ask' | 'explain' | 'socratic';

/** The modes of the note chat and of the general chat, in menu order. */
export const CHAT_MODE_OPTIONS: ChatModeOption<ChatMode>[] = [
  {value: 'ask', label: 'Chat', hint: 'Answers your question', icon: 'chat'},
  {value: 'explain', label: 'Explain', hint: 'Explains it step by step', icon: 'bookOpen'},
  {
    value: 'socratic',
    label: 'Socratic',
    hint: 'Asks questions back',
    icon: 'quiz',
    badge: <MLBadge title="Uses the downloadable Socratic model" />,
  },
];
