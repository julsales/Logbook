import '@testing-library/jest-dom/vitest';
import {act, cleanup, fireEvent, render, screen, within} from '@testing-library/react';
import {afterEach, beforeEach, describe, expect, it, vi} from 'vitest';
import {TOAST_DURATION_MS, Toast} from '../components/ui/Toast';
import css from '../styles/trash.css?raw';

beforeEach(() => {
  vi.useFakeTimers();
});

afterEach(() => {
  cleanup();
  vi.useRealTimers();
});

function region() {
  return screen.getByRole('region', {name: 'Notifications'});
}

describe('Toast', () => {
  it('keeps a polite live region on the page, empty until there is something to say', () => {
    render(<Toast toast={null} onDismiss={vi.fn()} />);

    expect(region()).toHaveAttribute('aria-live', 'polite');
    expect(region()).toBeEmptyDOMElement();
  });

  it('shows the message with its action, and runs the action from the button', () => {
    const run = vi.fn();
    render(
      <Toast toast={{id: 1, text: 'Notebook moved to trash', action: {label: 'Undo', run}}} onDismiss={vi.fn()} />,
    );

    expect(within(region()).getByText('Notebook moved to trash')).toBeInTheDocument();
    const undo = within(region()).getByRole('button', {name: 'Undo'});
    // A real button, so Tab reaches it and Enter or Space presses it.
    expect(undo.tagName).toBe('BUTTON');
    fireEvent.click(undo);
    expect(run).toHaveBeenCalledTimes(1);
  });

  it('leaves by itself after about eight seconds', () => {
    const onDismiss = vi.fn();
    render(<Toast toast={{id: 1, text: '3 notes moved to trash'}} onDismiss={onDismiss} />);

    expect(TOAST_DURATION_MS).toBe(8000);
    act(() => void vi.advanceTimersByTime(7900));
    expect(onDismiss).not.toHaveBeenCalled();
    act(() => void vi.advanceTimersByTime(200));
    expect(onDismiss).toHaveBeenCalledTimes(1);
  });

  it('waits while the pointer or the focus is on it, then counts again', () => {
    const onDismiss = vi.fn();
    render(
      <Toast
        toast={{id: 1, text: 'Moved to Biology › Cells', action: {label: 'Undo', run: vi.fn()}}}
        onDismiss={onDismiss}
      />,
    );
    const undo = screen.getByRole('button', {name: 'Undo'});

    act(() => void vi.advanceTimersByTime(6000));
    act(() => undo.focus());
    act(() => void vi.advanceTimersByTime(20000));
    expect(onDismiss).not.toHaveBeenCalled();

    act(() => undo.blur());
    act(() => void vi.advanceTimersByTime(7900));
    expect(onDismiss).not.toHaveBeenCalled();
    act(() => void vi.advanceTimersByTime(200));
    expect(onDismiss).toHaveBeenCalledTimes(1);
  });

  it('starts the count again for a new message', () => {
    const onDismiss = vi.fn();
    const {rerender} = render(<Toast toast={{id: 1, text: 'Note moved to trash'}} onDismiss={onDismiss} />);

    act(() => void vi.advanceTimersByTime(6000));
    rerender(<Toast toast={{id: 2, text: 'Moved to Loose notes'}} onDismiss={onDismiss} />);
    act(() => void vi.advanceTimersByTime(6000));

    expect(onDismiss).not.toHaveBeenCalled();
    expect(screen.getByText('Moved to Loose notes')).toBeInTheDocument();
  });

  it('runs the action on Ctrl+Z, but not while someone is typing or a dialog is open', () => {
    const run = vi.fn();
    render(
      <>
        <input aria-label="Title" />
        <Toast toast={{id: 1, text: 'Note moved to trash', action: {label: 'Undo', run}}} onDismiss={vi.fn()} />
      </>,
    );

    fireEvent.keyDown(screen.getByLabelText('Title'), {key: 'z', ctrlKey: true});
    expect(run).not.toHaveBeenCalled();

    fireEvent.keyDown(document.body, {key: 'z', ctrlKey: true});
    expect(run).toHaveBeenCalledTimes(1);
    fireEvent.keyDown(document.body, {key: 'z', metaKey: true});
    expect(run).toHaveBeenCalledTimes(2);
  });

  it('closes from its Dismiss button and with Esc', () => {
    const onDismiss = vi.fn();
    render(<Toast toast={{id: 1, text: 'Trash emptied'}} onDismiss={onDismiss} />);

    fireEvent.click(screen.getByRole('button', {name: 'Dismiss notification'}));
    fireEvent.keyDown(screen.getByRole('button', {name: 'Dismiss notification'}), {key: 'Escape'});
    expect(onDismiss).toHaveBeenCalledTimes(2);
  });

  it('only moves when motion is allowed', () => {
    const allowed = css.slice(css.indexOf('@media (prefers-reduced-motion: no-preference)'));
    expect(allowed).toMatch(/\.lb-toast\s*\{\s*animation: lb-toast-in/);
    const before = css.slice(0, css.indexOf('@media (prefers-reduced-motion: no-preference)'));
    expect(before).not.toMatch(/animation|transition/);
  });
  it('shows the time left as a bar that starts over whenever the count does', () => {
    const {rerender} = render(
      <Toast toast={{id: 1, text: 'Note moved to trash', action: {label: 'Undo', run: vi.fn()}}} onDismiss={vi.fn()} />,
    );
    const bar = () => region().querySelector<HTMLElement>('.lb-toastb');

    const first = bar();
    expect(first).not.toBeNull();
    expect(first).toHaveAttribute('aria-hidden', 'true');
    expect(first?.style.animationDuration).toBe(`${TOAST_DURATION_MS}ms`);
    expect(first).not.toHaveAttribute('data-held');

    const undo = screen.getByRole('button', {name: 'Undo'});
    act(() => undo.focus());
    expect(bar()).toHaveAttribute('data-held');

    act(() => undo.blur());
    expect(bar()).not.toHaveAttribute('data-held');
    expect(bar()).not.toBe(first);

    const beforeNew = bar();
    rerender(<Toast toast={{id: 2, text: 'Moved to Loose notes'}} onDismiss={vi.fn()} />);
    expect(bar()).not.toBe(beforeNew);
  });

  it('runs the time bar only when motion is allowed, and hides it otherwise', () => {
    const allowedAt = css.indexOf('@media (prefers-reduced-motion: no-preference)');
    expect(css.slice(0, allowedAt)).toMatch(/\.lb-toastb\s*\{[^}]*display: none/);
    expect(css.slice(allowedAt)).toMatch(/\.lb-toastb\s*\{[^}]*animation: lb-toast-time/);
  });

  it('sits compactly at the bottom right with the card and petrol palette', () => {
    expect(css).toMatch(/\.lb-toasts\s*\{[^}]*justify-content:\s*flex-end/);
    expect(css).toMatch(/\.lb-toast\s*\{[^}]*max-width:\s*min\(360px,\s*100%\)/);
    expect(css).toMatch(/\.lb-toast\s*\{[^}]*background:\s*var\(--card\)/);
    expect(css).toMatch(/\.lb-toasta\s*\{[^}]*color:\s*var\(--primary\)/);
  });
});
