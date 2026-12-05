import {useEffect, useRef} from 'react';
import type {FormEvent, KeyboardEvent as ReactKeyboardEvent, ReactNode} from 'react';

type ModalProps = {
  /** The id of the heading that names the dialog. */
  labelledBy: string;
  onClose: () => void;
  children: ReactNode;
  /** When set the dialog is a form and Enter submits it. */
  onSubmit?: () => void;
  /** Changes when the dialog shows a new step, so focus moves into it. */
  focusKey?: string;
};

const FOCUSABLE = 'button, [href], input, select, textarea, [tabindex]:not([tabindex="-1"])';

function focusable(root: HTMLElement): HTMLElement[] {
  return Array.from(root.querySelectorAll<HTMLElement>(FOCUSABLE)).filter(
    (element) => !element.hasAttribute('disabled') && element.tabIndex !== -1,
  );
}

/**
 * A dialog over a scrim. Focus goes to the element marked `data-autofocus`,
 * or to the dialog itself, when it opens and at each new step; Tab stays
 * inside; Esc and a click on the scrim close it; focus returns to where it
 * was.
 */
export function Modal({labelledBy, onClose, children, onSubmit, focusKey}: ModalProps) {
  const panelRef = useRef<HTMLDivElement & HTMLFormElement>(null);
  const onCloseRef = useRef(onClose);
  onCloseRef.current = onClose;

  useEffect(() => {
    const previous = document.activeElement as HTMLElement | null;
    // Esc is heard on the document, so it still closes the dialog when the
    // focused control was removed by a change of step.
    function onKeyDown(event: KeyboardEvent) {
      if (event.key === 'Escape') onCloseRef.current();
    }
    document.addEventListener('keydown', onKeyDown);
    return () => {
      document.removeEventListener('keydown', onKeyDown);
      previous?.focus?.();
    };
  }, []);

  useEffect(() => {
    const panel = panelRef.current;
    (panel?.querySelector<HTMLElement>('[data-autofocus]') ?? panel)?.focus();
  }, [focusKey]);

  function onKeyDown(event: ReactKeyboardEvent<HTMLElement>) {
    if (event.key !== 'Tab' || !panelRef.current) return;
    const items = focusable(panelRef.current);
    if (items.length === 0) {
      event.preventDefault();
      return;
    }
    const first = items[0];
    const last = items[items.length - 1];
    const active = document.activeElement;
    if (event.shiftKey && (active === first || active === panelRef.current)) {
      event.preventDefault();
      last.focus();
    } else if (!event.shiftKey && active === last) {
      event.preventDefault();
      first.focus();
    }
  }

  const shared = {
    ref: panelRef,
    className: 'lb-dlg',
    role: 'dialog',
    'aria-modal': true,
    'aria-labelledby': labelledBy,
    tabIndex: -1,
    onKeyDown,
  } as const;

  return (
    <div
      className="lb-scrim"
      role="presentation"
      onMouseDown={(event) => {
        if (event.target === event.currentTarget) onClose();
      }}
    >
      {onSubmit ? (
        <form
          {...shared}
          onSubmit={(event: FormEvent) => {
            event.preventDefault();
            onSubmit();
          }}
        >
          {children}
        </form>
      ) : (
        <div {...shared}>{children}</div>
      )}
    </div>
  );
}
