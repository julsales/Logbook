import {afterEach, describe, expect, it, vi} from 'vitest';
import {onWailsEvent} from '../../lib/wailsEvents';

const eventsOn = vi.hoisted(() => vi.fn());

vi.mock('../../../wailsjs/runtime/runtime', () => ({
  EventsOn: (...args: unknown[]) => eventsOn(...args),
}));

afterEach(() => {
  vi.useRealTimers();
  vi.clearAllMocks();
});

describe('onWailsEvent', () => {
  it('returns the EventsOn unsubscribe callback', () => {
    const off = vi.fn();
    eventsOn.mockReturnValue(off);
    const handler = vi.fn();

    const unsubscribe = onWailsEvent('import:progress', handler);

    expect(eventsOn).toHaveBeenCalledTimes(1);
    unsubscribe();
    expect(off).toHaveBeenCalledTimes(1);
  });

  it('retries EventsOn after a registration failure instead of giving up', async () => {
    vi.useFakeTimers();
    const off = vi.fn();
    eventsOn
      .mockImplementationOnce(() => {
        throw new Error('ipc not ready');
      })
      .mockReturnValue(off);
    const handler = vi.fn();

    const unsubscribe = onWailsEvent('import:done', handler);
    expect(eventsOn).toHaveBeenCalledTimes(1);

    await vi.advanceTimersByTimeAsync(300);
    expect(eventsOn).toHaveBeenCalledTimes(2);

    const registeredHandler = eventsOn.mock.calls[1]?.[1] as (payload: unknown) => void;
    registeredHandler({imported: 3});
    expect(handler).toHaveBeenCalledWith({imported: 3});

    unsubscribe();
    expect(off).toHaveBeenCalledTimes(1);
  });

  it('stops retrying after unsubscribe', async () => {
    vi.useFakeTimers();
    eventsOn.mockImplementation(() => {
      throw new Error('ipc not ready');
    });

    const unsubscribe = onWailsEvent('import:error', vi.fn());
    expect(eventsOn).toHaveBeenCalledTimes(1);
    unsubscribe();

    await vi.advanceTimersByTimeAsync(1000);
    expect(eventsOn).toHaveBeenCalledTimes(1);
  });
});
