import {useId} from 'react';
import {useT} from '../../i18n';
import type {MessageKey} from '../../i18n';
import {Icon} from '../ui/Icon';
import {Modal} from '../ui/Modal';

export type ExportKind = 'markdown' | 'txt' | 'json' | 'anki-tsv' | 'anki-apkg' | 'pdf';

/** A label that is a name (Markdown, PDF, JSON) stays as it is; the others are translated. */
const FORMATS: {kind: ExportKind; label: string | MessageKey; extension: string}[] = [
  {kind: 'markdown', label: 'Markdown', extension: '.md'},
  {kind: 'txt', label: 'note.formatPlainText', extension: '.txt'},
  {kind: 'pdf', label: 'PDF', extension: '.pdf'},
  {kind: 'json', label: 'JSON', extension: '.json'},
  {kind: 'anki-tsv', label: 'note.formatAnkiTsv', extension: '.tsv'},
  {kind: 'anki-apkg', label: 'note.formatAnkiPackage', extension: '.apkg'},
];

type ExportNoteDialogProps = {
  onExport: (kind: ExportKind) => void;
  onClose: () => void;
};

/** The formats a note can be exported to. Picking one opens the system's save dialog. */
export function ExportNoteDialog({onExport, onClose}: ExportNoteDialogProps) {
  const t = useT();
  const titleId = useId();
  const formatLabel = (label: string) => (label.startsWith('note.') ? t(label as MessageKey) : label);
  return (
    <Modal labelledBy={titleId} onClose={onClose}>
      <div className="lb-dlgh">
        <h2 className="lb-h2" id={titleId}>
          {t('note.exportTitle')}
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
      <p className="lb-lbl">{t('note.exportHint')}</p>
      <ul className="lb-explist">
        {FORMATS.map((format, index) => (
          <li key={format.kind}>
            <button
              type="button"
              aria-label={`${formatLabel(format.label)} (${format.extension})`}
              data-autofocus={index === 0 ? true : undefined}
              onClick={() => onExport(format.kind)}
            >
              <Icon name="share" small />
              <span>{formatLabel(format.label)}</span>
              <span className="lb-mono">{format.extension}</span>
            </button>
          </li>
        ))}
      </ul>
    </Modal>
  );
}
