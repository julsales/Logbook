import {useEffect, useState} from 'react';
import {countDueByNote} from '../../lib/review';

/**
 * How many flashcards are due in each note, read again whenever `refreshKey`
 * changes while `active`. Undefined until the first answer, and when it fails.
 */
export function useDueCards(active: boolean, refreshKey: unknown): Record<number, number> | undefined {
  const [counts, setCounts] = useState<Record<number, number> | undefined>(undefined);

  useEffect(() => {
    if (!active) return;
    let current = true;
    countDueByNote()
      .then((answer) => {
        if (current) setCounts(answer);
      })
      .catch(() => {
        if (current) setCounts(undefined);
      });
    return () => {
      current = false;
    };
  }, [active, refreshKey]);

  return counts;
}
