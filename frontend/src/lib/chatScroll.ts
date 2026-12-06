import {useCallback, useLayoutEffect, useRef} from 'react';

const nearBottomPx = 80;

export function isNearBottom(element: HTMLElement) {
  return element.scrollHeight - element.scrollTop - element.clientHeight <= nearBottomPx;
}

// Follow new messages only while the reader is already at the end.
// resetKey turns following back on, for example when the note changes.
export function useStickToBottom(items: unknown, resetKey?: unknown) {
  const elementRef = useRef<HTMLDivElement | null>(null);
  const stickRef = useRef(true);
  const lastTopRef = useRef(0);

  function toEnd(element: HTMLDivElement | null) {
    if (element && stickRef.current) element.scrollTop = element.scrollHeight;
  }

  // The list can leave the page and come back (the AI panel's Chat tab): a
  // new element starts at the top, so it is put where the reader was (the
  // end, unless they had scrolled up) as it is attached, before it is painted.
  const ref = useCallback((element: HTMLDivElement | null) => {
    elementRef.current = element;
    if (element && !stickRef.current) element.scrollTop = lastTopRef.current;
    toEnd(element);
  }, []);

  function onScroll() {
    const element = elementRef.current;
    if (!element) return;
    stickRef.current = isNearBottom(element);
    lastTopRef.current = element.scrollTop;
  }

  function followNext() {
    stickRef.current = true;
  }

  // Before paint, so a new message never shows one frame above the fold.
  useLayoutEffect(() => {
    stickRef.current = true;
    lastTopRef.current = 0;
  }, [resetKey]);

  useLayoutEffect(() => {
    toEnd(elementRef.current);
  }, [items, resetKey]);

  return {ref, onScroll, followNext};
}
