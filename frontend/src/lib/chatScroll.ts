import {useEffect, useRef} from 'react';

const nearBottomPx = 80;

export function isNearBottom(element: HTMLElement) {
  return element.scrollHeight - element.scrollTop - element.clientHeight <= nearBottomPx;
}

// Follow new messages only while the reader is already at the end.
export function useStickToBottom(items: unknown) {
  const ref = useRef<HTMLDivElement | null>(null);
  const stickRef = useRef(true);

  function onScroll() {
    const element = ref.current;
    if (!element) return;
    stickRef.current = isNearBottom(element);
  }

  useEffect(() => {
    const element = ref.current;
    if (!element || !stickRef.current) return;
    element.scrollTop = element.scrollHeight;
  }, [items]);

  return {ref, onScroll};
}
