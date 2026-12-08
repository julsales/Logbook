import {cleanup, render} from '@testing-library/react';
import {afterEach, describe, expect, it} from 'vitest';
import {useStickToBottom} from '../../lib/chatScroll';

afterEach(cleanup);

/** jsdom lays nothing out: give every thread a height taller than its box. */
function sizeThreads(scrollHeight: number, clientHeight: number) {
  Object.defineProperty(HTMLElement.prototype, 'scrollHeight', {configurable: true, get: () => scrollHeight});
  Object.defineProperty(HTMLElement.prototype, 'clientHeight', {configurable: true, get: () => clientHeight});
}

function Thread({messages, shown = true}: {messages: string[]; shown?: boolean}) {
  const {ref, onScroll} = useStickToBottom(messages);
  return shown ? (
    <div data-testid="thread" ref={ref} onScroll={onScroll}>
      {messages.join(' ')}
    </div>
  ) : null;
}

const thread = () => document.querySelector<HTMLElement>('[data-testid="thread"]')!;

describe('useStickToBottom', () => {
  it('is at the end as soon as the thread is on the page', () => {
    sizeThreads(900, 300);
    render(<Thread messages={['a', 'b']} />);
    expect(thread().scrollTop).toBe(900);
  });

  // The AI panel takes the thread off the page on its Study tab. Coming back
  // must not show it from the top and then jump.
  it('is at the end again when the thread comes back to the page', () => {
    sizeThreads(900, 300);
    const {rerender} = render(<Thread messages={['a', 'b']} />);
    rerender(<Thread messages={['a', 'b']} shown={false} />);
    rerender(<Thread messages={['a', 'b']} />);
    expect(thread().scrollTop).toBe(900);
  });

  it('comes back where the reader had scrolled up to', () => {
    sizeThreads(900, 300);
    const {rerender} = render(<Thread messages={['a', 'b']} />);
    thread().scrollTop = 120;
    thread().dispatchEvent(new Event('scroll', {bubbles: true}));

    rerender(<Thread messages={['a', 'b']} shown={false} />);
    rerender(<Thread messages={['a', 'b']} />);
    expect(thread().scrollTop).toBe(120);
  });

  it('follows a new message only while the reader is at the end', () => {
    sizeThreads(900, 300);
    const {rerender} = render(<Thread messages={['a']} />);
    thread().scrollTop = 120;
    thread().dispatchEvent(new Event('scroll', {bubbles: true}));
    rerender(<Thread messages={['a', 'b']} />);
    expect(thread().scrollTop).toBe(120);
  });
});
