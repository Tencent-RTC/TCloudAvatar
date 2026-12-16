/**
 * options.ts — Client-level configuration (`ClientOptions`) plus the
 * normalized internal config (`ClientConfig`). Port of `options.go`.
 */
import * as https from 'https';
import { Code, newError } from './errors';
import { REDACTED } from './redact';
import { Region, regionToString, resolveEndpoints } from './region';
import { sharedHttpAgent } from './transport/wsx';

export interface Logger {
  debug(msg: string, meta?: Record<string, unknown>): void;
  info(msg: string, meta?: Record<string, unknown>): void;
  warn(msg: string, meta?: Record<string, unknown>): void;
  error(msg: string, meta?: Record<string, unknown>): void;
}

/** defaultLogger writes warn/error/info to console; debug is silent (opt in with a custom Logger). */
export const defaultLogger: Logger = {
  debug: () => {
    /* silent by default */
  },
  info: (msg, meta) => console.info(`[avatarkit] ${msg}`, meta ?? ''),
  warn: (msg, meta) => console.warn(`[avatarkit] ${msg}`, meta ?? ''),
  error: (msg, meta) => console.error(`[avatarkit] ${msg}`, meta ?? ''),
};

/**
 * ClientOptions are the parameters to `createClient`. Only `sdkAppId` and
 * `secretKey` are required; every other field's absence means "use the
 * default".
 */
export interface ClientOptions {
  /** Deployment region. Default `Region.CN`. Overseas integrators must set `Region.Overseas` explicitly. */
  region?: Region;
  /** Single HTTP request timeout. Default 15000ms. */
  requestTimeoutMs?: number;
  /** Required: TRTC application id. */
  sdkAppId: number;
  /** Required: the SDK secret key belonging to `sdkAppId`. */
  secretKey: string;
  /** UserSig validity period. Default 24h, hard cap 30 days. */
  userSigExpireMs?: number;
  /** Total attempts for the HTTP create-task phase. 0 or 1 = no retry (the default). */
  createRetryMaxAttempts?: number;
  /** Wait before each retry attempt; the last entry is reused once exhausted. */
  createRetryBackoffMs?: number[];
  logger?: Logger;
  /**
   * Overrides the internally constructed keep-alive HTTPS agent used for the HTTP create-task calls.
   * WebSocket dials never use it: each dial opens a fresh connection, because an upgrade sent on a
   * pooled socket is routed to the HTTP handler by the gateway.
   */
  httpAgent?: https.Agent;
}

/**
 * describeClientOptions renders a ClientOptions object safe for logging.
 *
 * 用这个代替直接打印 `ClientOptions`：普通 TS 对象无法像 Go 那样拦截
 * `console.log`/`JSON.stringify`，所以只能靠调用方主动走这个函数。
 *
 * 脱敏范围是"能用来冒充这个应用签名的东西"，只有 `secretKey`；其余字段都是
 * 排查配置问题时真正需要看的值（region 错了、超时太短、签名有效期写成了毫秒）。
 * 之前这里无条件返回 `[redacted]`，等于让调用方放弃排查。
 */
export function describeClientOptions(o: ClientOptions): string {
  const parts: string[] = [];
  parts.push(`region=${o.region === undefined ? '(default CN)' : regionToString(o.region)}`);
  parts.push(`sdkAppId=${o.sdkAppId}`);
  // 整值替换而不是部分打码：同一份密钥可能以 base64/URL 编码后的形态出现在别处，
  // 漏掉一个变体和不脱敏等价（与 redact.ts 的策略保持一致）。
  if (o.secretKey) parts.push(`secretKey=${REDACTED}`);
  if (o.userSigExpireMs !== undefined) parts.push(`userSigExpireMs=${o.userSigExpireMs}`);
  if (o.requestTimeoutMs !== undefined) parts.push(`requestTimeoutMs=${o.requestTimeoutMs}`);
  if (o.createRetryMaxAttempts !== undefined) parts.push(`createRetryMaxAttempts=${o.createRetryMaxAttempts}`);
  if (o.createRetryBackoffMs !== undefined) parts.push(`createRetryBackoffMs=[${o.createRetryBackoffMs.join(',')}]`);
  if (o.logger !== undefined) parts.push('logger=custom');
  if (o.httpAgent !== undefined) parts.push('httpAgent=custom');
  return `ClientOptions{${parts.join(' ')}}`;
}

const DEFAULT_REQUEST_TIMEOUT_MS = 15_000;
const DEFAULT_USER_SIG_EXPIRE_MS = 24 * 3600 * 1000;
const MAX_USER_SIG_EXPIRE_MS = 30 * 24 * 3600 * 1000;

/** ClientConfig is the normalized, internal form of ClientOptions. Not part of the public API. */
export interface ClientConfig {
  region: Region;
  requestTimeoutMs: number;
  sdkAppId: number;
  secretKey: string;
  userSigExpireMs: number;
  createRetryMaxAttempts: number;
  createRetryBackoffMs: number[];
  logger: Logger;
  consoleBaseUrl: string;
  wsBaseUrl: string;
  httpAgent: https.Agent;
}

/**
 * newClientConfig normalizes ClientOptions: zero/undefined values become
 * defaults, and every validation happens here — this is the *only* place a
 * configuration error surfaces (matching the Go SDK's `NewClient`
 * contract), rather than failing later on first use.
 */
export function newClientConfig(o: ClientOptions): ClientConfig {
  if (!o.sdkAppId) {
    throw new Error('avatarkit: ClientOptions.sdkAppId is required (TRTC app id)');
  }
  if (!o.secretKey) {
    throw newError(
      '',
      Code.SigSecretMissing,
      `ClientOptions.secretKey is required; set it to the TRTC console SDK secret key of app ${o.sdkAppId}`,
    );
  }
  const userSigExpireMs = o.userSigExpireMs ?? DEFAULT_USER_SIG_EXPIRE_MS;
  if (userSigExpireMs < 0 || userSigExpireMs > MAX_USER_SIG_EXPIRE_MS) {
    throw newError(
      '',
      Code.SigExpireInvalid,
      `userSigExpireMs ${userSigExpireMs} out of range (0, ${MAX_USER_SIG_EXPIRE_MS}]`,
    );
  }

  const region = o.region ?? Region.CN;
  const { consoleBaseUrl, wsBaseUrl } = resolveEndpoints(region);
  const logger = o.logger ?? defaultLogger;

  let requestTimeoutMs = o.requestTimeoutMs ?? DEFAULT_REQUEST_TIMEOUT_MS;
  if (o.requestTimeoutMs !== undefined && o.requestTimeoutMs < 0) {
    logger.warn('avatarkit: negative requestTimeoutMs, using default', { default: DEFAULT_REQUEST_TIMEOUT_MS });
    requestTimeoutMs = DEFAULT_REQUEST_TIMEOUT_MS;
  } else if (requestTimeoutMs <= 0) {
    requestTimeoutMs = DEFAULT_REQUEST_TIMEOUT_MS;
  }

  const createRetryMaxAttempts = Math.max(1, o.createRetryMaxAttempts ?? 1);

  return {
    region,
    requestTimeoutMs,
    sdkAppId: o.sdkAppId,
    secretKey: o.secretKey,
    userSigExpireMs,
    createRetryMaxAttempts,
    createRetryBackoffMs: o.createRetryBackoffMs ? [...o.createRetryBackoffMs] : [],
    logger,
    consoleBaseUrl,
    wsBaseUrl,
    httpAgent: o.httpAgent ?? sharedHttpAgent(),
  };
}
