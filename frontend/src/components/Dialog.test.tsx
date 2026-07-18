import '@testing-library/jest-dom/vitest';
import {render, screen} from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import {describe, expect, it, vi} from 'vitest';
import {Dialog} from './Dialog';

describe('Dialog', () => {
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
});
