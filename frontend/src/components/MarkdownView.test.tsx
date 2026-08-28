import '@testing-library/jest-dom/vitest';
import {cleanup, render, screen} from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import {afterEach, describe, expect, it, vi} from 'vitest';
import {MarkdownView} from './MarkdownView';

const mocks = vi.hoisted(() => ({
  browserOpenURL: vi.fn(),
}));

vi.mock('../../wailsjs/runtime/runtime', () => ({
  BrowserOpenURL: mocks.browserOpenURL,
}));

afterEach(() => {
  cleanup();
  vi.clearAllMocks();
});

describe('MarkdownView link clicks', () => {
  it('opens http(s) and mailto links via BrowserOpenURL instead of navigating', async () => {
    const user = userEvent.setup();
    render(<MarkdownView markdown={'[web](https://example.com)\n[mail](mailto:user@example.com)'} />);

    await user.click(screen.getByRole('link', {name: 'web'}));
    expect(mocks.browserOpenURL).toHaveBeenCalledWith('https://example.com');

    await user.click(screen.getByRole('link', {name: 'mail'}));
    expect(mocks.browserOpenURL).toHaveBeenCalledWith('mailto:user@example.com');
  });

  it('does not navigate or open the browser for in-document fragments', async () => {
    const user = userEvent.setup();
    render(<MarkdownView markdown="[here](#section-1)" />);

    await user.click(screen.getByRole('link', {name: 'here'}));
    expect(mocks.browserOpenURL).not.toHaveBeenCalled();
  });
});
