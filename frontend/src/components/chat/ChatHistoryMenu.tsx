import {useEffect, useRef} from 'react';
import {useT} from '../../i18n';
import type {Conversation} from '../../lib/conversations';
import {Icon} from '../ui/Icon';
import {Loading, SkeletonRows} from '../ui/Skeleton';
import {ConversationList} from './ConversationList';
import type {ConversationAction} from './ConversationList';

type ChatHistoryMenuProps = {
  open: boolean;
  disabled: boolean;
  /** A dialog is open over the menu: Esc and clicks belong to it. */
  paused: boolean;
  /** Null while the list is being read. */
  conversations: Conversation[] | null;
  onToggle: () => void;
  onClose: () => void;
  onOpen: (conversation: Conversation) => void;
  onAction: (action: ConversationAction) => void;
  onShowAll: () => void;
};

/** The clock button of the chat and the list of conversations it opens. */
export function ChatHistoryMenu({
  open,
  disabled,
  paused,
  conversations,
  onToggle,
  onClose,
  onOpen,
  onAction,
  onShowAll,
}: ChatHistoryMenuProps) {
  const t = useT();
  const rootRef = useRef<HTMLDivElement>(null);
  const buttonRef = useRef<HTMLButtonElement>(null);
  const shown = open && !disabled;

  // Esc and a click elsewhere close the list; Esc returns to its button.
  useEffect(() => {
    if (!shown || paused) return;
    function onKeyDown(event: KeyboardEvent) {
      if (event.key !== 'Escape') return;
      onClose();
      buttonRef.current?.focus();
    }
    function onPointerDown(event: MouseEvent) {
      if (!rootRef.current?.contains(event.target as Node)) onClose();
    }
    document.addEventListener('keydown', onKeyDown);
    document.addEventListener('mousedown', onPointerDown);
    return () => {
      document.removeEventListener('keydown', onKeyDown);
      document.removeEventListener('mousedown', onPointerDown);
    };
  }, [shown, paused, onClose]);

  return (
    <div className="lb-chist" ref={rootRef}>
      <button
        ref={buttonRef}
        className="lb-ib"
        type="button"
        aria-label={t('chat.history')}
        title={t('chat.history')}
        aria-expanded={shown}
        disabled={disabled}
        onClick={onToggle}
      >
        <Icon name="clock" small />
      </button>
      {shown ? (
        <div className="lb-chistp">
          <div className="lb-chistl chat-scrollbar">
            {conversations === null ? (
              <Loading label={t('chat.loadingConversations')}>
                <SkeletonRows rows={3} />
              </Loading>
            ) : conversations.length === 0 ? (
              <p className="lb-lbl px-2 py-1.5">{t('chat.noEarlier')}</p>
            ) : (
              <ConversationList
                label={t('chat.conversationHistory')}
                conversations={conversations}
                onOpen={onOpen}
                onAction={onAction}
              />
            )}
          </div>
          <button className="lb-chistall" type="button" onClick={onShowAll}>
            <Icon name="search" small />
            {t('chat.allConversations')}
          </button>
        </div>
      ) : null}
    </div>
  );
}
