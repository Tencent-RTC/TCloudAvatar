/**
 * State is the SDK's local *connection lifecycle* state. It is only ever
 * delivered as the payload of a `StateChanged` event — there is no
 * `session.getState()` query method, matching the Go SDK's design
 * ("push, don't poll").
 *
 * Do not confuse this with `Status` (wire/payload.ts), which is the
 * protocol-level *task* status reported by the server.
 */
export enum State {
  /** Task created (HTTP succeeded), WebSocket not yet connected. */
  Idle = 0,
  /** WebSocket connecting (including during reconnects). */
  Starting = 1,
  /** Type=5 sent, waiting for Type=6. */
  Initializing = 2,
  /** on_live: instructions and audio can be sent. */
  Live = 3,
  /** Close() has been accepted by the server (Type=32). */
  Ending = 4,
  /** Terminal: session ended normally. */
  Ended = 5,
  /** Terminal: session failed (e.g. reconnect exhausted). */
  Failed = 6,
}

export function stateToString(s: State): string {
  switch (s) {
    case State.Idle:
      return 'idle';
    case State.Starting:
      return 'starting';
    case State.Initializing:
      return 'initializing';
    case State.Live:
      return 'live';
    case State.Ending:
      return 'ending';
    case State.Ended:
      return 'ended';
    case State.Failed:
      return 'failed';
    default:
      return 'unknown';
  }
}

export function isTerminalState(s: State): boolean {
  return s === State.Ended || s === State.Failed;
}
