import '@testing-library/jest-dom/vitest';
import {cleanup, render, screen} from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import {afterEach, describe, expect, it, vi} from 'vitest';
import {Dialog} from '../../components/Dialog';

describe('Dialog', () => {
  afterEach(cleanup);

  it('traps focus and closes on Escape', async () => {
    const user = userEvent.setup();
    const onClose = vi.fn();
    render(
      <Dialog title="Example" open onClose={onClose}>
        <button type="button">First</button>
        <button type="button">Second</button>
      </Dialog>,
    );
    expect(screen.getByRole('dialog', {name: 'Example'})).toBeInTheDocument();
    expect(screen.getByRole('button', {name: 'First'})).toHaveFocus();
    await user.tab();
    expect(screen.getByRole('button', {name: 'Second'})).toHaveFocus();
    await user.tab();
    expect(screen.getByRole('button', {name: 'First'})).toHaveFocus();
    await user.keyboard('{Escape}');
    expect(onClose).toHaveBeenCalled();
  });

  it('skips disabled and unfocusable initial focus targets', () => {
    const {rerender} = render(
      <Dialog title="Example" open onClose={() => undefined}>
        <button type="button" disabled>Disabled</button>
        <button type="button">Enabled</button>
      </Dialog>,
    );
    expect(screen.getByRole('button', {name: 'Enabled'})).toHaveFocus();

    rerender(
      <Dialog title="Example" open onClose={() => undefined} initialFocusSelector="[data-initial]">
        <button type="button" data-initial tabIndex={-1}>Unfocusable</button>
        <button type="button">Fallback</button>
      </Dialog>,
    );
    expect(screen.getByRole('button', {name: 'Fallback'})).toHaveFocus();
  });

  it('wraps focus backward and restores focus when closed', async () => {
    const user = userEvent.setup();
    const trigger = document.createElement('button');
    document.body.appendChild(trigger);
    trigger.focus();
    const {rerender} = render(
      <Dialog title="Example" open onClose={() => undefined}>
        <button type="button">First</button>
        <button type="button">Second</button>
      </Dialog>,
    );

    expect(screen.getByRole('button', {name: 'First'})).toHaveFocus();
    await user.tab({shift: true});
    expect(screen.getByRole('button', {name: 'Second'})).toHaveFocus();

    rerender(
      <Dialog title="Example" open={false} onClose={() => undefined}>
        <button type="button">First</button>
      </Dialog>,
    );
    expect(trigger).toHaveFocus();
    trigger.remove();
  });
});
