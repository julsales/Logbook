import {useEffect, useRef} from 'react';
import {Icon} from './Icon';

export type ToastMessage = {
  /** Changes with every message, so a new one restarts the timer. */
  id: number;
  text: string;
  /** One action, such as Undo. It runs once and the toast leaves. */
  action?: {label: string; run: () => void};
};

type ToastProps = {
  toast: ToastMessage | null;
  onDismiss: () => void;
  /** How long it stays when nobody points at it or focuses it. */
  duration?: number;
};

export const TOAST_DURATION_MS = 8000;

function typingSomewhere(target: EventTarget | null): boolean {
  if (!(target instanceof HTMLElement)) return false;
  return target.isContentEditable || ['INPUT', 'TEXTAREA', 'SELECT'].includes(target.tagName);
}

/**
 * A short message over the bottom of the screen, with at most one action.
 * It is announced politely, leaves by itself after a few seconds, waits
 * while the pointer or the focus is on it, and its action also answers
 * Ctrl+Z (Cmd+Z) when nobody is typing, so the keyboard reaches it at once.
 */
export function Toast({toast, onDismiss, duration = TOAST_DURATION_MS}: ToastProps) {
  const timer = useRef<number>();
  const held = useRef(false);
  const onDismissRef = useRef(onDismiss);
  onDismissRef.current = onDismiss;
  const actionRef = useRef(toast?.action);
  actionRef.current = toast?.action;

  function start() {
    window.clearTimeout(timer.current);
    timer.current = window.setTimeout(() => onDismissRef.current(), duration);
  }

  function hold(on: boolean) {
    held.current = on;
    if (on) window.clearTimeout(timer.current);
    else start();
  }

  useEffect(() => {
    if (!toast) return;
    held.current = false;
    start();
    return () => window.clearTimeout(timer.current);
  }, [toast?.id, duration]);

  useEffect(() => {
    if (!toast?.action) return;
    function onKeyDown(event: KeyboardEvent) {
      if (event.key.toLowerCase() !== 'z' || !(event.ctrlKey || event.metaKey) || event.shiftKey || event.altKey)
        return;
      if (typingSomewhere(event.target) || document.querySelector('[aria-modal="true"]')) return;
      event.preventDefault();
      actionRef.current?.run();
    }
    document.addEventListener('keydown', onKeyDown);
    return () => document.removeEventListener('keydown', onKeyDown);
  }, [toast?.id, Boolean(toast?.action)]);

  return (
    <div className="lb-toasts" role="region" aria-label="Notifications" aria-live="polite" aria-atomic="true">
      {toast ? (
        <div
          className="lb-toast"
          key={toast.id}
          onMouseEnter={() => hold(true)}
          onMouseLeave={() => hold(false)}
          onFocus={() => hold(true)}
          onBlur={() => hold(false)}
          onKeyDown={(event) => {
            if (event.key !== 'Escape') return;
            event.stopPropagation();
            onDismiss();
          }}
        >
          <span>{toast.text}</span>
          {toast.action ? (
            <button className="lb-toasta" type="button" aria-keyshortcuts="Control+Z Meta+Z" onClick={toast.action.run}>
              {toast.action.label}
            </button>
          ) : null}
          <button className="lb-ib" type="button" aria-label="Dismiss notification" title="Dismiss" onClick={onDismiss}>
            <Icon name="close" small />
          </button>
        </div>
      ) : null}
    </div>
  );
}
