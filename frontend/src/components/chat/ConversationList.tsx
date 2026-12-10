import {useId} from 'react';
import {useLanguage, useT} from '../../i18n';
import {daysSince, groupByDate} from '../../lib/conversations';
import type {Conversation} from '../../lib/conversations';
import {shortDate} from '../../lib/notebooks';
import {Icon} from '../ui/Icon';

export type ConversationAction = {kind: 'rename' | 'delete'; conversation: Conversation};

type ConversationListProps = {
  label: string;
  conversations: Conversation[];
  onOpen: (conversation: Conversation) => void;
  onAction: (action: ConversationAction) => void;
};

const GROUP_LABELS = {
  today: 'chat.groupToday',
  yesterday: 'chat.groupYesterday',
  week: 'chat.groupWeek',
  older: 'chat.groupOlder',
} as const;

/** Conversations under date headings; each row opens, renames or deletes one. */
export function ConversationList({label, conversations, onOpen, onAction}: ConversationListProps) {
  const t = useT();
  return (
    <ul className="lb-convs" aria-label={label}>
      {groupByDate(conversations).map((group) => (
        <li key={group.key}>
          <h3 className="lb-convg">{t(GROUP_LABELS[group.key])}</h3>
          <ul>
            {group.items.map((conversation) => (
              <Row key={conversation.id} conversation={conversation} onOpen={onOpen} onAction={onAction} />
            ))}
          </ul>
        </li>
      ))}
    </ul>
  );
}

function Row({
  conversation,
  onOpen,
  onAction,
}: {conversation: Conversation} & Pick<ConversationListProps, 'onOpen' | 'onAction'>) {
  const t = useT();
  const language = useLanguage();
  const titleId = useId();
  return (
    <li className="lb-conv">
      <button
        className="lb-convo"
        type="button"
        aria-current={conversation.current ? 'true' : undefined}
        onClick={() => onOpen(conversation)}
      >
        <span className="lb-convt" id={titleId}>
          {conversation.title || t('chat.untitled')}
        </span>
        <span className="lb-convd">{when(conversation.updatedAt, language)}</span>
        {conversation.snippet ? <span className="lb-convs-hit">{conversation.snippet}</span> : null}
      </button>
      {conversation.empty ? null : (
        <span className="lb-conva">
          <button
            className="lb-ib"
            type="button"
            aria-label={t('chat.renameConversation')}
            aria-describedby={titleId}
            title={t('chat.renameConversation')}
            onClick={() => onAction({kind: 'rename', conversation})}
          >
            <Icon name="pencil" small />
          </button>
          <button
            className="lb-ib"
            type="button"
            aria-label={t('chat.deleteConversation')}
            aria-describedby={titleId}
            title={t('chat.deleteConversation')}
            onClick={() => onAction({kind: 'delete', conversation})}
          >
            <Icon name="trash" small />
          </button>
        </span>
      )}
    </li>
  );
}

/** The time for today and yesterday, whose heading already says the day. */
function when(iso: string, language: string): string {
  const now = new Date();
  if (daysSince(iso, now) > 1) return shortDate(iso, now);
  return new Intl.DateTimeFormat(language, {hour: '2-digit', minute: '2-digit'}).format(new Date(iso));
}
