import {useId} from 'react';
import {Icon} from '../ui/Icon';
import {Modal} from '../ui/Modal';

export type ExportKind = 'markdown' | 'txt' | 'json' | 'anki-tsv' | 'anki-apkg' | 'pdf';

const FORMATS: {kind: ExportKind; label: string; extension: string}[] = [
  {kind: 'markdown', label: 'Markdown', extension: '.md'},
  {kind: 'txt', label: 'Plain text', extension: '.txt'},
  {kind: 'pdf', label: 'PDF', extension: '.pdf'},
  {kind: 'json', label: 'JSON', extension: '.json'},
  {kind: 'anki-tsv', label: 'Anki TSV', extension: '.tsv'},
  {kind: 'anki-apkg', label: 'Anki package', extension: '.apkg'},
];

type ExportNoteDialogProps = {
  onExport: (kind: ExportKind) => void;
  onClose: () => void;
};

/** The formats a note can be exported to. Picking one opens the system's save dialog. */
export function ExportNoteDialog({onExport, onClose}: ExportNoteDialogProps) {
  const titleId = useId();
  return (
    <Modal labelledBy={titleId} onClose={onClose}>
      <div className="lb-dlgh">
        <h2 className="lb-h2" id={titleId}>
          Share or export
        </h2>
        <button className="lb-ib" type="button" aria-label="Close" title="Close" onClick={onClose}>
          <Icon name="close" small />
        </button>
      </div>
      <p className="lb-lbl">Pick a format. The Anki formats export this note's flashcards.</p>
      <ul className="lb-explist">
        {FORMATS.map((format, index) => (
          <li key={format.kind}>
            <button
              type="button"
              aria-label={`${format.label} (${format.extension})`}
              data-autofocus={index === 0 ? true : undefined}
              onClick={() => onExport(format.kind)}
            >
              <Icon name="share" small />
              <span>{format.label}</span>
              <span className="lb-mono">{format.extension}</span>
            </button>
          </li>
        ))}
      </ul>
    </Modal>
  );
}
