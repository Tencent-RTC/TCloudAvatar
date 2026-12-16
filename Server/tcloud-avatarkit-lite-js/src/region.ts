/**
 * Region selects the service deployment region. It determines both the HTTP
 * and WebSocket endpoints (derived from the same value — there is no
 * "half configured" state).
 *
 * Default is `Region.CN` (mainland China). Overseas integrators MUST set
 * `Region.Overseas` explicitly: forgetting to do so silently falls back to
 * the CN endpoints, which typically manifests as "connects but can't reach
 * the service" rather than a configuration error.
 */
export enum Region {
  CN = 0,
  Overseas = 1,
}

export function regionToString(r: Region): string {
  switch (r) {
    case Region.CN:
      return 'cn';
    case Region.Overseas:
      return 'overseas';
    default:
      return 'unknown';
  }
}

/** regionHost centralizes the per-region domain names (protocol §0). */
const regionHost: Record<number, string> = {
  [Region.CN]: 'aieffect-cn-api.musiclibservice.com',
  [Region.Overseas]: 'aieffect-trtc-api.musiclibservice.com',
};

export interface Endpoints {
  consoleBaseUrl: string;
  wsBaseUrl: string;
}

/**
 * resolveEndpoints derives the HTTP and WebSocket base URLs from a region.
 * Unknown enum values throw rather than silently falling back to a default.
 */
export function resolveEndpoints(region: Region): Endpoints {
  const host = regionHost[region];
  if (!host) {
    throw new Error(`avatarkit: invalid region ${String(region)}; use Region.CN or Region.Overseas`);
  }
  return {
    consoleBaseUrl: `https://${host}/`,
    wsBaseUrl: `wss://${host}/ws-conn/`,
  };
}
