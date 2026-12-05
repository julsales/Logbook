import {useEffect, useState} from 'react';
import {ListDueCards} from '../../../wailsjs/go/main/App';

/** Enough to count a study backlog; beyond it the label would not help. */
const DUE_LIMIT = 500;

/**
 * The note of every flashcard that is due, read again whenever `refreshKey`
 * changes while `active`. Undefined until the first answer, and when it fails.
 */
export function useDueCards(active: boolean, refreshKey: unknown): number[] | undefined {
  const [noteIds, setNoteIds] = useState<number[] | undefined>(undefined);

  useEffect(() => {
    if (!active) return;
    let current = true;
    ListDueCards(DUE_LIMIT)
      .then((cards) => {
        if (!current) return;
        const raw = (cards ?? []) as unknown as {noteId?: number; NoteID?: number}[];
        setNoteIds(raw.map((card) => Number(card.noteId ?? card.NoteID ?? 0)));
      })
      .catch(() => {
        if (current) setNoteIds(undefined);
      });
    return () => {
      current = false;
    };
  }, [active, refreshKey]);

  return noteIds;
}
