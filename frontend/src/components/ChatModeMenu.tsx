import {useEffect, useId, useRef, useState} from 'react';
import type {ReactNode} from 'react';
import {useT} from '../i18n';
import {Icon} from './ui/Icon';
import type {IconName} from './ui/Icon';

export type ChatModeOption<Mode extends string> = {
  value: Mode;
  label: string;
  /** One line on what the mode does. */
  hint: string;
  icon: IconName;
  badge?: ReactNode;
};

type ChatModeMenuProps<Mode extends string> = {
  options: ChatModeOption<Mode>[];
  value: Mode;
  disabled?: boolean;
  onChange: (mode: Mode) => void;
};

/**
 * The mode of a chat, under its message box: a chip that names the current
 * mode and opens a menu upwards, with one line on what each mode does.
 */
export function ChatModeMenu<Mode extends string>({options, value, disabled, onChange}: ChatModeMenuProps<Mode>) {
  const t = useT();
  const [open, setOpen] = useState(false);
  const rootRef = useRef<HTMLDivElement>(null);
  const buttonRef = useRef<HTMLButtonElement>(null);
  const menuId = useId();
  const current = options.find((option) => option.value === value) ?? options[0];

  useEffect(() => {
    if (!open) return;
    function onPointerDown(event: MouseEvent) {
      if (!rootRef.current?.contains(event.target as Node)) setOpen(false);
    }
    document.addEventListener('mousedown', onPointerDown);
    rootRef.current?.querySelector<HTMLElement>('[aria-checked="true"]')?.focus();
    return () => document.removeEventListener('mousedown', onPointerDown);
  }, [open]);

  function close() {
    setOpen(false);
    buttonRef.current?.focus();
  }

  function moveFocus(step: number) {
    const items = Array.from(rootRef.current?.querySelectorAll<HTMLElement>('[role="menuitemradio"]') ?? []);
    const index = items.indexOf(document.activeElement as HTMLElement);
    items[(index + step + items.length) % items.length]?.focus();
  }

  return (
    <div
      className="lb-cm"
      ref={rootRef}
      onKeyDown={(event) => {
        if (!open) return;
        if (event.key === 'Escape') {
          event.stopPropagation();
          close();
        } else if (event.key === 'ArrowDown' || event.key === 'ArrowUp') {
          event.preventDefault();
          moveFocus(event.key === 'ArrowDown' ? 1 : -1);
        }
      }}
    >
      <button
        ref={buttonRef}
        className="lb-chip"
        type="button"
        aria-label={t('chat.modeLabel', {mode: current.label})}
        aria-haspopup="menu"
        aria-expanded={open}
        aria-controls={open ? menuId : undefined}
        disabled={disabled}
        onClick={() => setOpen((isOpen) => !isOpen)}
      >
        <Icon name={current.icon} small />
        {current.label}
        <Icon name="chevronDown" small />
      </button>
      {open ? (
        <div className="lb-menup" id={menuId} role="menu" aria-label={t('chat.mode')}>
          {options.map((option) => (
            <button
              key={option.value}
              type="button"
              role="menuitemradio"
              aria-checked={option.value === value}
              onClick={() => {
                onChange(option.value);
                close();
              }}
            >
              <Icon name={option.icon} small />
              <span className="lb-cmt">
                <span>
                  {option.label} {option.badge}
                </span>
                <small>{option.hint}</small>
              </span>
              <Icon name="check" small />
            </button>
          ))}
        </div>
      ) : null}
    </div>
  );
}
