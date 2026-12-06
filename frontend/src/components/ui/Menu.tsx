import {useEffect, useId, useRef, useState} from 'react';
import type {ReactNode} from 'react';
import {Icon} from './Icon';
import type {IconName} from './Icon';

type MenuProps = {
  /** The accessible name of the button that opens the menu. */
  label: string;
  icon?: IconName;
  /** Marks the button when the menu holds a choice that is not the default. */
  active?: boolean;
  /** The rows; call `close` after acting. */
  children: (close: () => void) => ReactNode;
};

const MENU_KEYS: Record<string, number | 'first' | 'last'> = {ArrowDown: 1, ArrowUp: -1, Home: 'first', End: 'last'};

/** An icon button that opens a small menu. Esc and a click outside close it. */
export function Menu({label, icon = 'more', active = false, children}: MenuProps) {
  const [open, setOpen] = useState(false);
  const rootRef = useRef<HTMLDivElement>(null);
  const buttonRef = useRef<HTMLButtonElement>(null);
  const menuId = useId();

  useEffect(() => {
    if (!open) return;
    function onPointerDown(event: MouseEvent) {
      if (!rootRef.current?.contains(event.target as Node)) setOpen(false);
    }
    document.addEventListener('mousedown', onPointerDown);
    return () => document.removeEventListener('mousedown', onPointerDown);
  }, [open]);

  function close() {
    setOpen(false);
    buttonRef.current?.focus();
  }

  return (
    <div
      className="lb-menu"
      ref={rootRef}
      onKeyDown={(event) => {
        if (!open) return;
        if (event.key === 'Escape') {
          event.stopPropagation();
          close();
          return;
        }
        // The arrow keys walk the rows, as in any menu.
        const step = MENU_KEYS[event.key];
        if (step === undefined) return;
        const rows = Array.from(rootRef.current?.querySelectorAll<HTMLElement>('[role^="menuitem"]') ?? []);
        if (rows.length === 0) return;
        event.preventDefault();
        const current = rows.indexOf(document.activeElement as HTMLElement);
        const next =
          step === 'first'
            ? 0
            : step === 'last'
              ? rows.length - 1
              : current < 0
                ? step > 0
                  ? 0
                  : rows.length - 1
                : (current + step + rows.length) % rows.length;
        rows[next].focus();
      }}
    >
      <button
        ref={buttonRef}
        className="lb-ib"
        type="button"
        aria-label={label}
        title={label}
        aria-haspopup="menu"
        aria-expanded={open}
        aria-controls={open ? menuId : undefined}
        data-active={active}
        onClick={() => setOpen((current) => !current)}
      >
        <Icon name={icon} small />
      </button>
      {open ? (
        <div className="lb-menup" id={menuId} role="menu" aria-label={label}>
          {children(close)}
        </div>
      ) : null}
    </div>
  );
}
