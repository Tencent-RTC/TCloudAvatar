/**
 * wire/errors.ts — protocol-level error shapes and sentinel errors.
 *
 * Mirrors the Go SDK's `wire/errors.go`: this module must not depend on
 * anything outside `wire/` (in particular, not on the SDK-level `Code` /
 * `AvatarKitError` types), so `WireError.Code` stays a plain string.
 */

/** WireError is the on-the-wire shape of `Payload.Error` / `Response.Error`. */
export interface WireError {
  Code: string;
  Message: string;
}

export function wireErrorToString(e: WireError | undefined | null): string {
  if (!e) return '<nil>';
  return e.Message ? `${e.Code}: ${e.Message}` : e.Code;
}

/** Thrown when a single message would exceed the protocol's 1 MiB limit. */
export class FrameTooLargeError extends Error {
  constructor() {
    super('wire: frame exceeds 1 MiB limit');
    this.name = 'FrameTooLargeError';
  }
}

/** Thrown when a binary audio frame fails structural validation. */
export class MalformedFrameError extends Error {
  constructor() {
    super('wire: malformed frame');
    this.name = 'MalformedFrameError';
  }
}

/** Thrown when a Modify command is not "exactly one" legal instruction. */
export class InvalidCommandError extends Error {
  constructor() {
    super('wire: invalid modify command');
    this.name = 'InvalidCommandError';
  }
}

/** Thrown when `TextControl.Text` is empty. */
export class EmptyTextError extends Error {
  constructor() {
    super('wire: text must not be empty');
    this.name = 'EmptyTextError';
  }
}

/** Thrown when `TextControl.Text` exceeds the protocol's length cap. */
export class TextTooLongError extends Error {
  constructor() {
    super('wire: text exceeds 2000 characters');
    this.name = 'TextTooLongError';
  }
}

/** Thrown when `TextControl.Outputs` is not exactly one of "voice"/"act". */
export class InvalidOutputsError extends Error {
  constructor() {
    super('wire: outputs must be exactly one of "voice", "act"');
    this.name = 'InvalidOutputsError';
  }
}
