import {useId, useState} from 'react';
import {DeleteGeneralChat, RenameGeneralChat} from '../../../wailsjs/go/main/App';
import {useT} from '../../i18n';
import {errorMessage} from '../../lib/errors';
import {ConfirmDialog} from '../ui/ConfirmDialog';
import {Modal} from '../ui/Modal';
import type {ConversationAction} from './ConversationList';

type ConversationDialogProps = {
  action: ConversationAction;
  /** The conversation was renamed or deleted. */
  onDone: (action: ConversationAction) => void;
  onClose: () => void;
};

/** Asks for the new name of a conversation, or before deleting it. */
export function ConversationDialog({action, onDone, onClose}: ConversationDialogProps) {
  const t = useT();
  if (action.kind === 'rename') return <RenameDialog action={action} onDone={onDone} onClose={onClose} />;
  const {conversation} = action;
  return (
    <ConfirmDialog
      title={t('chat.deleteTitle')}
      confirmLabel={t('common.delete')}
      icon="trash"
      onClose={onClose}
      onConfirm={async () => {
        try {
          await DeleteGeneralChat(conversation.id);
        } catch (err) {
          return errorMessage(err, t('chat.deleteFailed'));
        }
        onDone(action);
      }}
    >
      {t('chat.deleteBody', {title: conversation.title || t('chat.untitled')})}
    </ConfirmDialog>
  );
}

function RenameDialog({action, onDone, onClose}: ConversationDialogProps) {
  const t = useT();
  const titleId = useId();
  const nameId = useId();
  const [name, setName] = useState(action.conversation.title);
  const [error, setError] = useState('');
  const [busy, setBusy] = useState(false);

  async function submit() {
    if (busy) return;
    // Saving the name as it was keeps a title that follows the first message.
    if (name.trim() === action.conversation.title) {
      onClose();
      return;
    }
    setBusy(true);
    try {
      await RenameGeneralChat(action.conversation.id, name);
    } catch (err) {
      setError(errorMessage(err, t('chat.renameFailed')));
      setBusy(false);
      return;
    }
    onDone(action);
  }

  return (
    <Modal labelledBy={titleId} onClose={onClose} onSubmit={() => void submit()}>
      <div className="lb-dlgh">
        <h2 className="lb-h2" id={titleId}>
          {t('chat.renameConversation')}
        </h2>
      </div>
      <div className="lb-field">
        <label htmlFor={nameId}>{t('chat.conversationName')}</label>
        <input
          className="lb-in"
          id={nameId}
          type="text"
          maxLength={120}
          autoComplete="off"
          data-autofocus
          value={name}
          aria-describedby={`${nameId}-hint`}
          onChange={(event) => setName(event.target.value)}
        />
        <p className="lb-lbl" id={`${nameId}-hint`}>
          {t('chat.renameHint')}
        </p>
      </div>
      {error ? (
        <p className="lb-alert" role="alert">
          {error}
        </p>
      ) : null}
      <div className="lb-dlga">
        <button className="lb-btn p" type="submit" disabled={busy}>
          {t('common.save')}
        </button>
        <button className="lb-btn g" type="button" onClick={onClose}>
          {t('common.cancel')}
        </button>
      </div>
    </Modal>
  );
}
