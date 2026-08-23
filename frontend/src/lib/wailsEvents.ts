import {EventsOn} from '../../wailsjs/runtime/runtime';

export function onWailsEvent<T = unknown>(eventName: string, handler: (payload: T) => void): () => void {
  try {
    return EventsOn(eventName, (payload: T) => {
      handler(payload);
    });
  } catch {
    // Browser/dev reconnect races can throw inside the Wails IPC dialer.
    return () => {};
  }
}
