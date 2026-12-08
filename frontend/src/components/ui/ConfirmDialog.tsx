import {useId, useState} from 'react';
import type {ReactNode} from 'react';
import type {IconName} from './Icon';
import {useT} from '../../i18n';
import {Icon} from './Icon';
import {Modal} from './Modal';

type ConfirmDialogProps = {
  title: string;
  children?: ReactNode;
  confirmLabel: string;
  icon?: IconName;
  /** May resolve to an error message, which keeps the dialog open. */
  onConfirm: () => void | Promise<string | void>;
  onClose: () => void;
};

/** Asks before something that cannot be undone. Focus starts on Cancel. */
export function ConfirmDialog({title, children, confirmLabel, icon, onConfirm, onClose}: ConfirmDialogProps) {
  const t = useT();
  const titleId = useId();
  const [error, setError] = useState('');
  const [busy, setBusy] = useState(false);

  async function confirm() {
    setBusy(true);
    const failure = await onConfirm();
    setBusy(false);
    if (failure) setError(failure);
  }

  return (
    <Modal labelledBy={titleId} onClose={onClose}>
      <div className="lb-dlgh">
        <h2 className="lb-h2" id={titleId}>
          {title}
        </h2>
      </div>
      {children ? <p className="lb-lbl">{children}</p> : null}
      {error ? (
        <p className="lb-alert" role="alert">
          {error}
        </p>
      ) : null}
      <div className="lb-dlga">
        <button className="lb-btn p" type="button" disabled={busy} onClick={() => void confirm()}>
          {icon ? <Icon name={icon} small /> : null}
          {confirmLabel}
        </button>
        <button className="lb-btn g" type="button" data-autofocus onClick={onClose}>
          {t('common.cancel')}
        </button>
      </div>
    </Modal>
  );
}
