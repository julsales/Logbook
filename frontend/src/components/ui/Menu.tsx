import {useEffect, useId, useLayoutEffect, useRef, useState} from 'react';
import type {CSSProperties, ReactNode} from 'react';
import {Icon} from './Icon';
import type {IconName} from './Icon';

type MenuProps = {
  /** The accessible name of the button that opens the menu. */
  label: string;
  icon?: IconName;
  /** Marks the button when the menu holds a choice that is not the default. */
  active?: boolean;
  /** The id of the text that says what the menu acts on, for a menu repeated on every row. */
  describedBy?: string;
  /**
   * Places the menu against the window instead of its button, so a list that
   * clips or scrolls its rows cannot cut it off. It opens upwards when there
   * is no room below.
   */
  floating?: boolean;
  /** The rows; call `close` after acting. */
  children: (close: () => void) => ReactNode;
};

/** The space between a floating menu and its button, and the window edge. */
const GAP = 4;
const EDGE = 8;

const MENU_KEYS: Record<string, number | 'first' | 'last'> = {ArrowDown: 1, ArrowUp: -1, Home: 'first', End: 'last'};

/** An icon button that opens a small menu. Esc and a click outside close it. */
export function Menu({label, icon = 'more', active = false, describedBy, floating = false, children}: MenuProps) {
  const [open, setOpen] = useState(false);
  const [place, setPlace] = useState<CSSProperties>();
  const rootRef = useRef<HTMLDivElement>(null);
  const buttonRef = useRef<HTMLButtonElement>(null);
  const panelRef = useRef<HTMLDivElement>(null);
  const menuId = useId();

  useLayoutEffect(() => {
    if (!open || !floating) return;
    const button = buttonRef.current?.getBoundingClientRect();
    const panel = panelRef.current?.getBoundingClientRect();
    if (!button || !panel) return;
    const below = window.innerHeight - button.bottom;
    const up = below < panel.height + GAP + EDGE && button.top > below;
    setPlace({
      position: 'fixed',
      top: up ? Math.max(EDGE, button.top - GAP - panel.height) : button.bottom + GAP,
      right: Math.max(EDGE, window.innerWidth - button.right),
      left: 'auto',
    });
    // The rows under a floating menu may move; it does not follow them.
    const dismiss = (event: Event) => {
      if (!panelRef.current?.contains(event.target as Node)) setOpen(false);
    };
    window.addEventListener('resize', dismiss);
    document.addEventListener('scroll', dismiss, true);
    return () => {
      window.removeEventListener('resize', dismiss);
      document.removeEventListener('scroll', dismiss, true);
    };
  }, [open, floating]);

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
        aria-describedby={describedBy}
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
        <div
          className={`lb-menup${floating ? ' fl' : ''}`}
          id={menuId}
          role="menu"
          aria-label={label}
          ref={panelRef}
          style={floating ? place : undefined}
        >
          {children(close)}
        </div>
      ) : null}
    </div>
  );
}
