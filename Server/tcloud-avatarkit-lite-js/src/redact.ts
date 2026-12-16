/**
 * Redaction helpers. Mirrors the Go SDK's `redact.go`: secrets must never
 * reach logs, error messages, metrics labels or traces. "Redact the whole
 * string" is used instead of partial masking — partial masking is easy to
 * get wrong (the same value can appear re-encoded, base64'd, URL-encoded...),
 * and a missed case is as bad as no redaction at all.
 */

export const REDACTED = '[redacted]';

/**
 * redactUrl keeps only the path and the query parameter *names*; every value
 * is replaced, e.g. `wss://host/ws-conn/?connid=***&sess=***&usersig=***`.
 */
export function redactUrl(raw: string): string {
  let u: URL;
  try {
    u = new URL(raw);
  } catch {
    return '[invalid-url]';
  }
  const keys = Array.from(new Set(u.searchParams.keys())).sort();
  u.search = keys.map((k) => `${encodeURIComponent(k)}=***`).join('&');
  u.hash = '';
  u.username = '';
  u.password = '';
  return u.toString();
}

/**
 * redactDetail replaces `detail` wholesale with `[redacted]` if it contains
 * any of `secrets` — never a partial mask.
 */
export function redactDetail(detail: string, ...secrets: Array<string | undefined>): string {
  for (const s of secrets) {
    if (s && detail.includes(s)) {
      return REDACTED;
    }
  }
  return detail;
}
