/**
 * tlsig.ts — UserSig 签发。
 *
 * 直接使用腾讯云官方实现 tls-sig-api-v2
 * （https://github.com/tencentyun/tls-sig-api-v2-node）的 genUserSig，
 * 这里只做参数校验和毫秒 -> 秒的换算。
 */

// 官方包不带类型声明，这里只声明用到的部分。
interface TLSSigApi {
  /** expire 单位为秒。 */
  genUserSig(userid: string, expire: number): string;
}
// eslint-disable-next-line @typescript-eslint/no-require-imports
const TLSSigAPIv2 = require('tls-sig-api-v2') as {
  Api: new (sdkappid: number, key: string) => TLSSigApi;
};

/**
 * generateUserSig produces a TLSSigAPIv2-formatted UserSig.
 *
 * @param sdkAppId  TRTC application id.
 * @param secret    SDK secret key.
 * @param userId    Identifier being signed for (non-empty).
 * @param expireMs  Validity period in milliseconds (must be >= 1000ms).
 */
export function generateUserSig(sdkAppId: number, secret: string, userId: string, expireMs: number): string {
  if (!sdkAppId || !secret || !userId) {
    throw new Error('tlsig: sdkAppId, secret and userId are required');
  }
  const expireSec = Math.floor(expireMs / 1000);
  if (expireSec <= 0) {
    throw new Error('tlsig: expire must be at least 1s');
  }
  // NaN / Infinity 会让签名内容变成 "TLS.expire:NaN"，服务端只会回一个难排查的
  // AuthRejected；在这里就地失败。
  if (!Number.isFinite(expireSec)) {
    throw new Error('tlsig: expire must be a finite number of milliseconds');
  }

  const api = new TLSSigAPIv2.Api(sdkAppId, secret);
  return api.genUserSig(userId, expireSec);
}
