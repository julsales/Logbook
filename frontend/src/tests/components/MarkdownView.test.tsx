import '@testing-library/jest-dom/vitest';
import {cleanup, fireEvent, render, screen} from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import {afterEach, describe, expect, it, vi} from 'vitest';
import {MarkdownView} from '../../components/MarkdownView';

const {browserOpenURL} = vi.hoisted(() => ({
  browserOpenURL: vi.fn(),
}));

vi.mock('../../../wailsjs/runtime/runtime', () => ({
  BrowserOpenURL: (...args: string[]) => browserOpenURL(...args),
}));

describe('MarkdownView', () => {
  afterEach(() => {
    cleanup();
    browserOpenURL.mockReset();
  });

  it('opens https links with BrowserOpenURL and does not navigate jsdom', async () => {
    const user = userEvent.setup();
    const locationBefore = window.location.href;
    render(<MarkdownView markdown="See [docs](https://example.com)" />);

    await user.click(screen.getByRole('link', {name: 'docs'}));

    expect(browserOpenURL).toHaveBeenCalledTimes(1);
    expect(browserOpenURL).toHaveBeenCalledWith('https://example.com');
    expect(window.location.href).toBe(locationBefore);
  });

  it('opens mailto links with BrowserOpenURL', async () => {
    const user = userEvent.setup();
    render(<MarkdownView markdown="Write [me](mailto:a@b.com)" />);

    await user.click(screen.getByRole('link', {name: 'me'}));

    expect(browserOpenURL).toHaveBeenCalledWith('mailto:a@b.com');
  });

  it('does not navigate when BrowserOpenURL is unavailable', async () => {
    browserOpenURL.mockImplementation(() => {
      throw new Error('Wails runtime is not available');
    });
    const user = userEvent.setup();
    const locationBefore = window.location.href;
    render(<MarkdownView markdown="See [docs](https://example.com)" />);

    await user.click(screen.getByRole('link', {name: 'docs'}));

    expect(window.location.href).toBe(locationBefore);
  });

  it('does not open the browser for in-document fragments', async () => {
    const user = userEvent.setup();
    render(<MarkdownView markdown="[here](#section-1)" />);

    await user.click(screen.getByRole('link', {name: 'here'}));
    expect(browserOpenURL).not.toHaveBeenCalled();
  });

  it('opens https links from the context menu via BrowserOpenURL instead of WebView navigation', () => {
    const locationBefore = window.location.href;
    render(<MarkdownView markdown="See [docs](https://example.com)" />);

    fireEvent.contextMenu(screen.getByRole('link', {name: 'docs'}));

    expect(browserOpenURL).toHaveBeenCalledTimes(1);
    expect(browserOpenURL).toHaveBeenCalledWith('https://example.com');
    expect(window.location.href).toBe(locationBefore);
  });
});
