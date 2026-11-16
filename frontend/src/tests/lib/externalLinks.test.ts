import '@testing-library/jest-dom/vitest';
import {afterEach, describe, expect, it, vi} from 'vitest';
import {handleExternalLinkEvent, installExternalLinkGuard} from '../../lib/externalLinks';

const {browserOpenURL} = vi.hoisted(() => ({
  browserOpenURL: vi.fn(),
}));

vi.mock('../../../wailsjs/runtime/runtime', () => ({
  BrowserOpenURL: (...args: string[]) => browserOpenURL(...args),
}));

describe('externalLinks', () => {
  afterEach(() => {
    document.body.innerHTML = '';
    browserOpenURL.mockReset();
  });

  it('opens https anchors from a document-level capture listener', () => {
    const uninstall = installExternalLinkGuard(document);
    const anchor = document.createElement('a');
    anchor.href = 'https://example.com';
    anchor.textContent = 'docs';
    document.body.appendChild(anchor);

    anchor.dispatchEvent(new MouseEvent('click', {bubbles: true, cancelable: true}));

    expect(browserOpenURL).toHaveBeenCalledWith('https://example.com');
    uninstall();
  });

  it('does not open javascript: hrefs', () => {
    const anchor = document.createElement('a');
    anchor.setAttribute('href', 'javascript:alert(1)');
    const event = new MouseEvent('click', {bubbles: true, cancelable: true});
    Object.defineProperty(event, 'target', {value: anchor});
    handleExternalLinkEvent(event);
    expect(browserOpenURL).not.toHaveBeenCalled();
    expect(event.defaultPrevented).toBe(true);
  });
});
