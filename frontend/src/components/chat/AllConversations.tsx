import {useEffect, useRef, useState} from 'react';
import {SearchGeneralChats} from '../../../wailsjs/go/main/App';
import {useT} from '../../i18n';
import {normalizeConversations} from '../../lib/conversations';
import type {Conversation} from '../../lib/conversations';
import {errorMessage} from '../../lib/errors';
import {Icon} from '../ui/Icon';
import {Loading, SkeletonRows} from '../ui/Skeleton';
import {ConversationList} from './ConversationList';
import type {ConversationAction} from './ConversationList';

type AllConversationsProps = {
  /** Changes when a conversation was renamed or deleted: the list is read again. */
  version: number;
  /** Why the last attempt to open a conversation or start one failed. */
  error: string;
  onBack: () => void;
  onNewChat: () => void;
  onOpen: (conversation: Conversation) => void;
  onAction: (action: ConversationAction) => void;
};

/** Every general-chat conversation, with a search over titles and messages. */
export function AllConversations({version, error, onBack, onNewChat, onOpen, onAction}: AllConversationsProps) {
  const t = useT();
  const [query, setQuery] = useState('');
  /** Null while the first read is under way. */
  const [conversations, setConversations] = useState<Conversation[] | null>(null);
  /** The query the list answers, so "no match" never names a newer one. */
  const [answered, setAnswered] = useState('');
  const [readError, setReadError] = useState('');
  const run = useRef(0);

  useEffect(() => {
    const mine = ++run.current;
    async function search() {
      try {
        // The page is for finding what was said: a new chat has nothing yet.
        const found = normalizeConversations(await SearchGeneralChats(query.trim())).filter((entry) => !entry.empty);
        if (run.current !== mine) return;
        setConversations(found);
        setReadError('');
      } catch (err) {
        if (run.current !== mine) return;
        setConversations([]);
        setReadError(errorMessage(err, t('chat.searchFailed')));
      }
      setAnswered(query.trim());
    }
    void search();
  }, [query, version]);

  return (
    <section className="lb-allc" aria-label={t('chat.allConversations')}>
      <button className="lb-btn g lb-allcb" type="button" onClick={onBack}>
        <Icon name="arrowLeft" small />
        {t('chat.backToChat')}
      </button>
      <div className="lb-allch">
        <h1 className="lb-h1">{t('chat.allConversations')}</h1>
        <button className="lb-btn g" type="button" onClick={onNewChat}>
          <Icon name="plus" small />
          {t('chat.newChat')}
        </button>
      </div>
      <label className="lb-srch lb-allcs">
        <span className="lb-vh">{t('chat.searchConversations')}</span>
        <Icon name="search" small />
        <input
          className="lb-in"
          type="search"
          placeholder={t('chat.searchConversationsPlaceholder')}
          autoFocus
          value={query}
          onChange={(event) => setQuery(event.target.value)}
        />
      </label>
      {error || readError ? (
        <p className="lb-lbl text-[var(--bad-text)]" role="alert">
          {error || readError}
        </p>
      ) : null}
      <div className="lb-allcl chat-scrollbar">
        {conversations === null ? (
          <Loading label={t('chat.loadingConversations')}>
            <SkeletonRows rows={5} />
          </Loading>
        ) : conversations.length > 0 ? (
          <ConversationList
            label={t('chat.conversationHistory')}
            conversations={conversations}
            onOpen={onOpen}
            onAction={onAction}
          />
        ) : readError ? null : (
          <p className="lb-lbl" role="status">
            {answered ? t('chat.noMatch', {query: answered}) : t('chat.noEarlier')}
          </p>
        )}
      </div>
    </section>
  );
}
