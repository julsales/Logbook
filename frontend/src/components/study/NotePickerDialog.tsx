import {useId, useState} from 'react';
import {useT} from '../../i18n';
import type {NotePlacement} from '../../lib/notebooks';
import type {NoteSummary} from '../types';
import {Icon} from '../ui/Icon';
import {Modal} from '../ui/Modal';

type NotePickerDialogProps = {
  title: string;
  /** What the dialog does with the note, under the field. */
  hint: string;
  /** The name of the button that confirms. */
  action: string;
  notes: NoteSummary[];
  placements: Map<number, NotePlacement>;
  onPick: (noteId: number) => void;
  onClose: () => void;
};

/** Flashcards belong to a note, so a card made from Study first asks which one. */
export function NotePickerDialog({title, hint, action, notes, placements, onPick, onClose}: NotePickerDialogProps) {
  const t = useT();
  const [noteId, setNoteId] = useState(notes[0]?.id ?? 0);
  const titleId = useId();
  const fieldId = useId();

  return (
    <Modal labelledBy={titleId} onClose={onClose} onSubmit={() => onPick(noteId)}>
      <div className="lb-dlgh">
        <h2 className="lb-h2" id={titleId}>
          {title}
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
        <label htmlFor={fieldId}>{t('study.note')}</label>
        <select
          className="lb-in"
          id={fieldId}
          data-autofocus
          value={noteId}
          onChange={(event) => setNoteId(Number(event.target.value))}
        >
          {notes.map((note) => (
            <option key={note.id} value={note.id}>
              {note.title} · {placements.get(note.id)?.title ?? t('common.looseNotes')}
            </option>
          ))}
        </select>
      </div>
      <p className="lb-lbl">{hint}</p>
      <div className="lb-dlga">
        <button className="lb-btn p" type="submit" disabled={!noteId}>
          {action}
        </button>
        <button className="lb-btn g" type="button" onClick={onClose}>
          {t('common.cancel')}
        </button>
      </div>
    </Modal>
  );
}
