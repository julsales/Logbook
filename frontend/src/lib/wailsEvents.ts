import {EventsOn} from '../../wailsjs/runtime/runtime';

const RETRY_MS = 250;

export function onWailsEvent<T = unknown>(eventName: string, handler: (payload: T) => void): () => void {
  let cancelled = false;
  let unsubscribe: (() => void) | null = null;
  let retryTimer: ReturnType<typeof setTimeout> | null = null;

  function subscribe() {
    if (cancelled) return;
    try {
      unsubscribe = EventsOn(eventName, (payload: T) => {
        handler(payload);
      });
    } catch {
      // Browser/dev reconnect races can throw inside the Wails IPC dialer.
      retryTimer = setTimeout(subscribe, RETRY_MS);
    }
  }

  subscribe();

  return () => {
    cancelled = true;
    if (retryTimer != null) {
      clearTimeout(retryTimer);
      retryTimer = null;
    }
    unsubscribe?.();
    unsubscribe = null;
  };
}
