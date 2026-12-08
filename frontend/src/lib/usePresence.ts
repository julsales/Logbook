import {useEffect, useRef, useState} from 'react';
import type {RefObject} from 'react';

/** Longer than any leave animation: the fallback when the browser reports no end. */
const LEAVE_FALLBACK_MS = 400;

/** True when motion must be skipped: the person asked for it, or the browser cannot say. */
export function prefersReducedMotion(): boolean {
  if (typeof window === 'undefined' || typeof window.matchMedia !== 'function') return true;
  return window.matchMedia('(prefers-reduced-motion: reduce)').matches;
}

/**
 * Keeps something on the page while it animates out. `mounted` stays true
 * after `open` turns false, with `closing` set, until the element given `ref`
 * ends its animation or a short fallback passes. Under prefers-reduced-motion
 * nothing waits: it leaves at once.
 */
export function usePresence<T extends HTMLElement>(
  open: boolean,
): {mounted: boolean; closing: boolean; ref: RefObject<T>} {
  const [wasOpen, setWasOpen] = useState(open);
  const [closing, setClosing] = useState(false);
  const ref = useRef<T>(null);

  if (open !== wasOpen) {
    setWasOpen(open);
    setClosing(!open && !prefersReducedMotion());
  }

  useEffect(() => {
    if (!closing) return;
    const element = ref.current;
    const done = () => setClosing(false);
    // Only its own animation counts, not one of a child that happens to end.
    const onEnd = (event: Event) => {
      if (event.target === element) done();
    };
    element?.addEventListener('animationend', onEnd);
    const timer = window.setTimeout(done, LEAVE_FALLBACK_MS);
    return () => {
      element?.removeEventListener('animationend', onEnd);
      window.clearTimeout(timer);
    };
  }, [closing]);

  return {mounted: open || closing, closing, ref};
}
