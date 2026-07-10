type EventHandler<T = unknown> = (payload: T) => void;

const handlers = new Map<string, Set<EventHandler>>();

export function onWailsEvent<T = unknown>(eventName: string, handler: EventHandler<T>): () => void {
  const eventHandlers = handlers.get(eventName) ?? new Set<EventHandler>();
  eventHandlers.add(handler as EventHandler);
  handlers.set(eventName, eventHandlers);

  return () => {
    eventHandlers.delete(handler as EventHandler);
    if (eventHandlers.size === 0) {
      handlers.delete(eventName);
    }
  };
}

export function emitWailsEvent<T = unknown>(eventName: string, payload: T): void {
  for (const handler of handlers.get(eventName) ?? []) {
    handler(payload);
  }
}

export function resetWailsEventMock(): void {
  handlers.clear();
}

export function wailsEventSubscriptionCount(eventName: string): number {
  return handlers.get(eventName)?.size ?? 0;
}
