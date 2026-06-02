// Drop-in replacement for the Wails runtime event API (`EventsOn`/`EventsOff`).
//
// The Go/Wails build pushed events from the backend; the Spring Boot build streams them over SSE.
// This module keeps a simple in-process listener registry. The HTTP client (`./api`) drives the
// streams (e.g. POST /api/write-katha) and calls `emit(...)` so existing components that subscribe
// via `EventsOn("katha:generation-progress", cb)` keep working unchanged.

type Listener = (...args: unknown[]) => void;

const listeners = new Map<string, Set<Listener>>();

/** Subscribe to an event. Returns an unsubscribe function (matches Wails' EventsOn contract). */
export function EventsOn(event: string, cb: Listener): () => void {
  let set = listeners.get(event);
  if (!set) {
    set = new Set();
    listeners.set(event, set);
  }
  set.add(cb);
  return () => {
    set?.delete(cb);
  };
}

/** Remove all listeners for an event (matches Wails' EventsOff contract). */
export function EventsOff(event: string): void {
  listeners.delete(event);
}

/** Dispatch an event to all subscribers (used internally by the HTTP client). */
export function emit(event: string, payload: unknown): void {
  const set = listeners.get(event);
  if (!set) {
    return;
  }
  for (const cb of set) {
    try {
      cb(payload);
    } catch {
      // A listener throwing must not break the stream.
    }
  }
}

export const GENERATION_PROGRESS = "katha:generation-progress";
export const SETUP_PROGRESS = "katha:setup-progress";
