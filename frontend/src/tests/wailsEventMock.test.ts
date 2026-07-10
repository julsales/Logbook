import {afterEach, describe, expect, it, vi} from 'vitest';
import {emitWailsEvent, onWailsEvent, resetWailsEventMock, wailsEventSubscriptionCount} from './wailsEventMock';

afterEach(() => {
  resetWailsEventMock();
});

describe('wailsEventMock', () => {
  it('emits payloads to every subscriber for an event', () => {
    const first = vi.fn();
    const second = vi.fn();

    onWailsEvent('import:progress', first);
    onWailsEvent('import:progress', second);
    emitWailsEvent('import:progress', {current: 2, total: 5});

    expect(first).toHaveBeenCalledWith({current: 2, total: 5});
    expect(second).toHaveBeenCalledWith({current: 2, total: 5});
    expect(wailsEventSubscriptionCount('import:progress')).toBe(2);
  });

  it('removes subscribers when the unsubscribe callback runs', () => {
    const handler = vi.fn();

    const unsubscribe = onWailsEvent('import:done', handler);
    unsubscribe();
    emitWailsEvent('import:done', {ok: true});

    expect(handler).not.toHaveBeenCalled();
    expect(wailsEventSubscriptionCount('import:done')).toBe(0);
  });
});
