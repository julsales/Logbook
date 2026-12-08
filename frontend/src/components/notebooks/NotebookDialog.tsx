import {useEffect, useId, useState} from 'react';
import {useT} from '../../i18n';
import type {Notebook, NotebookColor} from '../../lib/notebooks';
import {NOTEBOOK_COLORS, colorClass} from '../../lib/notebooks';
import {Icon} from '../ui/Icon';
import {Modal} from '../ui/Modal';
import {NotebookIcon} from './NotebookIcon';

type NotebookDialogProps = {
  /** The notebook to rename; leave out to create one. */
  notebook?: Notebook;
  /** The name a new notebook would really get: a numbered one when taken. */
  availableName: (name: string) => Promise<string>;
  /** Resolves to an error message, or to nothing when it worked. */
  onSubmit: (name: string, color: NotebookColor) => Promise<string | void>;
  onClose: () => void;
};

/** Name and cover colour of a notebook, for a new one or an existing one. */
export function NotebookDialog({notebook, availableName, onSubmit, onClose}: NotebookDialogProps) {
  const t = useT();
  const titleId = useId();
  const nameId = useId();
  const [name, setName] = useState(notebook?.name ?? '');
  const [color, setColor] = useState<NotebookColor>(
    notebook && notebook.color !== 'neutral' ? notebook.color : 'petrol',
  );
  const [finalName, setFinalName] = useState('');
  const [error, setError] = useState('');
  const [busy, setBusy] = useState(false);
  const trimmed = name.trim();
  const creating = !notebook;

  // A repeated name is allowed for a new notebook, so say what it will be
  // called before it is created.
  useEffect(() => {
    setFinalName('');
    if (!creating || !trimmed) return;
    let current = true;
    const timer = window.setTimeout(() => {
      availableName(trimmed)
        .then((available) => {
          if (current) setFinalName(available);
        })
        .catch(() => undefined);
    }, 200);
    return () => {
      current = false;
      window.clearTimeout(timer);
    };
  }, [creating, trimmed, availableName]);

  async function submit() {
    if (!trimmed || busy) return;
    setBusy(true);
    const failure = await onSubmit(trimmed, color);
    setBusy(false);
    if (failure) setError(failure);
  }

  const renamed = creating && finalName !== '' && finalName !== trimmed;

  return (
    <Modal labelledBy={titleId} onClose={onClose} onSubmit={() => void submit()}>
      <div className="lb-dlgh">
        <NotebookIcon notebook={{color, loose: false}} size="m" />
        <h2 className="lb-h2" id={titleId}>
          {creating ? t('library.newNotebook') : t('library.notebookRename')}
        </h2>
        <button
          className="lb-ib"
          type="button"
          aria-label={t('common.close')}
          title={t('common.close')}
          onClick={onClose}
        >
          <Icon name="close" small />
        </button>
      </div>
      <div className="lb-field">
        <label htmlFor={nameId}>{t('library.name')}</label>
        <input
          className="lb-in"
          id={nameId}
          type="text"
          placeholder={t('library.namePlaceholder')}
          maxLength={80}
          autoComplete="off"
          data-autofocus
          value={name}
          aria-invalid={error ? true : undefined}
          aria-describedby={`${nameId}-say`}
          onChange={(event) => {
            setName(event.target.value);
            setError('');
          }}
        />
        <p className="lb-lbl lb-tt2" id={`${nameId}-say`} aria-live="polite">
          {error ? error : renamed ? t('library.nameTaken', {name: trimmed, final: finalName}) : ''}
        </p>
      </div>
      <fieldset className="lb-fs">
        <legend className="lb-lbl">{t('library.cover')}</legend>
        <div className="lb-swts">
          {NOTEBOOK_COLORS.map((option) => (
            <label className={`lb-swt ${colorClass(option.value)}`} key={option.value} title={t(option.label)}>
              <input
                type="radio"
                name={`${nameId}-cover`}
                aria-label={t(option.label)}
                checked={color === option.value}
                onChange={() => setColor(option.value)}
              />
            </label>
          ))}
        </div>
      </fieldset>
      <div className="lb-dlga">
        <button className="lb-btn p" type="submit" disabled={!trimmed || busy}>
          {creating ? t('library.createNotebook') : t('common.save')}
        </button>
        <button className="lb-btn g" type="button" onClick={onClose}>
          {t('common.cancel')}
        </button>
      </div>
    </Modal>
  );
}
