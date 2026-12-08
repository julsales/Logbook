import {useEffect, useMemo, useRef, useState} from 'react';

export type Selection = {
  /** The selected ids that are still in the list. */
  ids: number[];
  count: number;
  /** True when every row is selected. */
  all: boolean;
  has: (id: number) => boolean;
  /** Selects or clears one row; with `range` it selects from the last row clicked to this one. */
  toggle: (id: number, range?: boolean) => void;
  selectAll: () => void;
  clear: () => void;
};

function typingSomewhere(target: EventTarget | null): boolean {
  if (!(target instanceof HTMLElement)) return false;
  if (target instanceof HTMLInputElement) return !['checkbox', 'radio', 'button'].includes(target.type);
  return target.isContentEditable || ['TEXTAREA', 'SELECT'].includes(target.tagName);
}

/** A dialog or an open menu takes Esc before the selection does. */
function somethingOnTop(): boolean {
  return Boolean(document.querySelector('[aria-modal="true"], [role="menu"]'));
}

/**
 * The selection of a list of rows, given in the order they are shown.
 * Shift-click selects a range, Esc clears, and Ctrl+A (Cmd+A) selects every
 * row once a selection has started. A row that leaves the list leaves the
 * selection. While `paused` (another list is open on top) the keys are left to
 * that list and this selection waits.
 */
export function useSelection(orderedIds: number[], paused = false): Selection {
  const [selected, setSelected] = useState<Set<number>>(() => new Set());
  const anchor = useRef<number | null>(null);
  const order = useRef(orderedIds);
  order.current = orderedIds;

  const ids = useMemo(() => orderedIds.filter((id) => selected.has(id)), [orderedIds, selected]);
  const active = ids.length > 0;
  const listening = active && !paused;

  function clear() {
    anchor.current = null;
    setSelected(new Set());
  }

  function selectAll() {
    setSelected(new Set(order.current));
  }

  function toggle(id: number, range = false) {
    const rows = order.current;
    const from = anchor.current === null ? -1 : rows.indexOf(anchor.current);
    const to = rows.indexOf(id);
    if (range && from >= 0 && to >= 0) {
      const [start, end] = from < to ? [from, to] : [to, from];
      setSelected((current) => new Set([...current, ...rows.slice(start, end + 1)]));
      return;
    }
    anchor.current = id;
    setSelected((current) => {
      const next = new Set(current);
      if (!next.delete(id)) next.add(id);
      return next;
    });
  }

  useEffect(() => {
    if (!listening) return;
    function onKeyDown(event: KeyboardEvent) {
      if (event.defaultPrevented || somethingOnTop()) return;
      if (event.key === 'Escape') {
        // Whatever is under the selection (the notes drawer) keeps open.
        event.preventDefault();
        clear();
        return;
      }
      if (event.key.toLowerCase() === 'a' && (event.ctrlKey || event.metaKey) && !typingSomewhere(event.target)) {
        event.preventDefault();
        selectAll();
      }
    }
    // Heard first, so the screen below does not also act on the key.
    document.addEventListener('keydown', onKeyDown, true);
    return () => document.removeEventListener('keydown', onKeyDown, true);
  }, [listening]);

  return {
    ids,
    count: ids.length,
    all: active && ids.length === orderedIds.length,
    has: (id) => selected.has(id),
    toggle,
    selectAll,
    clear,
  };
}
