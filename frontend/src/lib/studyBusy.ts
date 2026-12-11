import {useSyncExternalStore} from 'react';

let active = 0;
const subscribers = new Set<() => void>();

function notify() {
  subscribers.forEach((listener) => listener());
}

/**
 * Marks a local-AI study action as running across screens (AI panel, note
 * toolbar, Quiz tab, side chat) so a second generation cannot start beside it.
 * Call the returned function when the action finishes; extra calls are ignored.
 */
export function beginStudyAction(): () => void {
  active += 1;
  if (active === 1) notify();
  let released = false;
  return () => {
    if (released) return;
    released = true;
    active = Math.max(0, active - 1);
    if (active === 0) notify();
  };
}

export function isStudyActionRunning(): boolean {
  return active > 0;
}

export function useStudyActionRunning(): boolean {
  return useSyncExternalStore(
    (listener) => {
      subscribers.add(listener);
      return () => subscribers.delete(listener);
    },
    () => active > 0,
  );
}

/** Test hook: clear any in-flight count between tests. */
export function resetStudyActions() {
  if (active === 0) return;
  active = 0;
  notify();
}
