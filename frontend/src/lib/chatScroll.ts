import {useEffect, useRef} from 'react';

const nearBottomPx = 80;

export function isNearBottom(element: HTMLElement) {
  return element.scrollHeight - element.scrollTop - element.clientHeight <= nearBottomPx;
}

// Follow new messages only while the reader is already at the end.
// resetKey turns following back on, for example when the note changes.
export function useStickToBottom(items: unknown, resetKey?: unknown) {
  const ref = useRef<HTMLDivElement | null>(null);
  const stickRef = useRef(true);

  function onScroll() {
    const element = ref.current;
    if (!element) return;
    stickRef.current = isNearBottom(element);
  }

  function followNext() {
    stickRef.current = true;
  }

  useEffect(() => {
    stickRef.current = true;
  }, [resetKey]);

  useEffect(() => {
    const element = ref.current;
    if (!element || !stickRef.current) return;
    element.scrollTop = element.scrollHeight;
  }, [items, resetKey]);

  return {ref, onScroll, followNext};
}
