/**
 * ConnIdGenerator is owned exclusively by one Session and never persisted.
 *
 * The protocol requires that a new connection's `connid` be strictly greater
 * than every previous value *within the same task*. That monotonicity only
 * needs to hold for the lifetime of one task, and a task is exclusively
 * owned by one `Session` (there is no "adopt an existing task" entry point),
 * so an in-memory counter is sufficient — no external persistence needed.
 */
export class ConnIdGenerator {
  private last = 0;

  /**
   * next returns `max(last + 1, now_ms)`. On the first call `last` is 0, so
   * this simply returns the current millisecond timestamp — already large
   * enough and naturally increasing across process restarts in practice.
   */
  next(nowMs: number = Date.now()): number {
    this.last = Math.max(this.last + 1, nowMs);
    return this.last;
  }
}
