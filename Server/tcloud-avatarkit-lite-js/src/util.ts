/**
 * util.ts — small internal helpers shared across the SDK: cancellable sleep,
 * AbortSignal composition (the TS analogue of Go's `context.Context`
 * cancellation chaining), and request-id generation.
 */
import { randomBytes } from 'crypto';

/** reasonText renders an AbortSignal's `.reason` as a readable string. */
export function reasonText(reason: unknown): string {
  if (reason instanceof Error) return reason.message;
  if (reason === undefined || reason === null) return 'aborted';
  return String(reason);
}

/**
 * isUserCancellation is the TS analogue of Go's `errors.Is(ctx.Err(), context.Canceled)`.
 *
 * Unlike Go's `context`, a single `AbortSignal` has no built-in way to tell "the caller
 * cancelled" apart from "an internal deadline fired" — both just set `.aborted = true`.
 * This SDK's own internal deadlines always abort with a plain `Error` carrying a
 * descriptive message (e.g. "reconnect window exceeded"); a bare `controller.abort()`
 * (no reason) or an explicit `AbortError` DOMException is what a *caller* produces when
 * they cancel. Treat exactly that shape as "cancelled"; everything else (including an
 * unrecognized custom reason) is treated the same as Go's default branch: retryable.
 */
export function isUserCancellation(reason: unknown): boolean {
  if (reason === undefined) return true;
  if (typeof DOMException !== 'undefined' && reason instanceof DOMException) {
    return reason.name === 'AbortError';
  }
  return false;
}

/**
 * sleep resolves after `ms`, or rejects immediately/early if `signal` is
 * already aborted or becomes aborted while waiting. `ms <= 0` resolves
 * immediately (matching the Go SDK's `sleep()` treating non-positive
 * durations as a no-op check rather than a real wait).
 */
export function sleep(ms: number, signal?: AbortSignal): Promise<void> {
  if (signal?.aborted) {
    return Promise.reject(signal.reason ?? new Error('aborted'));
  }
  if (ms <= 0) {
    return Promise.resolve();
  }
  return new Promise<void>((resolve, reject) => {
    const timer = setTimeout(() => {
      cleanup();
      resolve();
    }, ms);
    // This is internal bookkeeping, not real outstanding work: it must
    // never by itself keep the Node process alive (e.g. a short-lived
    // script awaiting a `Promise.race` that resolves via some other
    // branch should be able to exit immediately instead of waiting out
    // every losing timer).
    timer.unref();
    const onAbort = () => {
      cleanup();
      reject(signal?.reason ?? new Error('aborted'));
    };
    function cleanup() {
      clearTimeout(timer);
      signal?.removeEventListener('abort', onAbort);
    }
    signal?.addEventListener('abort', onAbort);
  });
}

/**
 * combineSignals returns a signal that aborts as soon as any of `signals`
 * aborts (the TS analogue of Go's `context.WithCancel` chained to a parent).
 * Call `dispose()` once the combined signal is no longer needed to detach
 * the internal listeners.
 */
export function combineSignals(...signals: Array<AbortSignal | undefined>): { signal: AbortSignal; dispose: () => void } {
  const controller = new AbortController();
  const cleanups: Array<() => void> = [];
  for (const s of signals) {
    if (!s) continue;
    if (s.aborted) {
      controller.abort(s.reason);
      break;
    }
    const onAbort = () => controller.abort(s.reason);
    s.addEventListener('abort', onAbort, { once: true });
    cleanups.push(() => s.removeEventListener('abort', onAbort));
  }
  return {
    signal: controller.signal,
    dispose: () => {
      for (const fn of cleanups) fn();
    },
  };
}

/** abortToPromise resolves (never rejects) once `signal` aborts. */
export function abortToPromise(signal: AbortSignal): Promise<void> {
  if (signal.aborted) return Promise.resolve();
  return new Promise((resolve) => signal.addEventListener('abort', () => resolve(), { once: true }));
}

/** newRequestId generates a short, sufficiently-unique request id. */
export function newRequestId(prefix: string): string {
  try {
    return `${prefix}-${randomBytes(8).toString('hex')}`;
  } catch {
    return `${prefix}-${Date.now()}`;
  }
}

/**
 * AsyncMutex serializes async critical sections (the TS analogue of Go's
 * `sync.Mutex` for code that needs to `await` while holding the lock).
 * Used by Session to keep audio-frame encode+enqueue ordered even though
 * `SendAudio` and the keep-alive injector both call into it concurrently.
 */
export class AsyncMutex {
  private tail: Promise<void> = Promise.resolve();

  /** acquire resolves with a release function once the lock is held. Always call release() exactly once. */
  acquire(): Promise<() => void> {
    let release!: () => void;
    const released = new Promise<void>((resolve) => {
      release = resolve;
    });
    const acquired = this.tail.then(() => release);
    this.tail = this.tail.then(() => released);
    return acquired;
  }

  /** runExclusive runs `fn` while holding the lock, releasing it even if `fn` throws. */
  async runExclusive<T>(fn: () => Promise<T> | T): Promise<T> {
    const release = await this.acquire();
    try {
      return await fn();
    } finally {
      release();
    }
  }
}
