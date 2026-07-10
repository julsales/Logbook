import {EventsOn} from '../../wailsjs/runtime/runtime';

export function onWailsEvent<T = unknown>(eventName: string, handler: (payload: T) => void): () => void {
  return EventsOn(eventName, (payload: T) => {
    handler(payload);
  });
}
