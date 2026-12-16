import assert from 'node:assert/strict';
import { createHmac } from 'node:crypto';
import { test } from 'node:test';
import { inflateSync } from 'node:zlib';
import {
  AvatarKitError,
  Code,
  createClient,
  Disposition,
  Region,
  describeClientOptions,
} from '../src';
import { ConnIdGenerator } from '../src/connid';
import { redactDetail, redactUrl } from '../src/redact';
import { resolveEndpoints } from '../src/region';
import { DEFAULT_USER_ID, validateSessionOptions } from '../src/sessionOptions';
import { generateUserSig } from '../src/tlsig';
import { decodeEnvelope, encodeEnvelope } from '../src/wire/envelope';
import { decodeFrame, FrameEncoder, MaxMessageSize, FrameOverhead } from '../src/wire/frame';
import { textCmd, validateModifyPayload, interruptCmd } from '../src/wire/payload';

test('tlsig: 输出可反解且 HMAC 可自行验证', () => {
  const sig = generateUserSig(1400000000, 'secret', 'user_001', 24 * 3600 * 1000);
  assert.ok(!/[+/=]/.test(sig), '必须是 URL 安全 base64');

  const b64 = sig.replace(/\*/g, '+').replace(/-/g, '/').replace(/_/g, '=');
  const json = inflateSync(Buffer.from(b64, 'base64')).toString('utf8');
  const obj = JSON.parse(json);
  assert.equal(obj['TLS.ver'], '2.0');
  assert.equal(obj['TLS.identifier'], 'user_001');
  assert.equal(obj['TLS.sdkappid'], 1400000000);
  assert.equal(obj['TLS.expire'], 86400);

  const ts = obj['TLS.time'];
  const content = `TLS.identifier:user_001\nTLS.sdkappid:1400000000\nTLS.time:${ts}\nTLS.expire:86400\n`;
  assert.equal(obj['TLS.sig'], createHmac('sha256', 'secret').update(content).digest('base64'));
});

test('tlsig: 非法参数', () => {
  assert.throws(() => generateUserSig(0, 's', 'u', 1000));
  assert.throws(() => generateUserSig(1, '', 'u', 1000));
  assert.throws(() => generateUserSig(1, 's', '', 1000));
  assert.throws(() => generateUserSig(1, 's', 'u', 500));
  assert.throws(() => generateUserSig(1, 's', 'u', Number.NaN));
  assert.throws(() => generateUserSig(1, 's', 'u', Number.POSITIVE_INFINITY));
});

// 固定 Date.now 后，输出必须与官方 `tls-sig-api-v2@1.0.2` 的 genUserSig
// 逐字节一致；升级依赖导致输出变化时会在这里失败。
test('tlsig: 与 tls-sig-api-v2@1.0.2 逐字节一致（golden 向量）', () => {
  const golden =
    'eJyrVgrxCdYrSy1SslIy0jNQ0gHzM1NS80oy0zLBwqXFqUXxBgaGULnilOzEgoLMFCUrQxMDKIDIlGTmpgJFzVFFUysKMouA4hZmJjCh4sx0oLnuESbenlE*Bc4Wxv5*jvoZhR6G*WHheY6lJcU53qmlblVpvsblFelmFWYWtkq1APfLMT8_';

  const realNow = Date.now;
  Date.now = () => 1700000000000;
  let sig: string;
  try {
    sig = generateUserSig(1400000000, 'secret', 'user_001', 86400 * 1000);
  } finally {
    Date.now = realNow;
  }

  assert.equal(sig, golden);
  assert.ok(!/[+/=\s]/.test(sig), '不得含 RFC 4648 字符或空白');
});

test('envelope: 编码与解码（ConnId 数字/字符串双形态）', () => {
  const raw = encodeEnvelope(123, 1, 5, 't1', { RequestId: 'r' });
  assert.deepEqual(JSON.parse(raw), {
    ConnId: 123,
    SeqId: 1,
    Type: 5,
    Name: 'ConnInit',
    TaskId: 't1',
    Payload: { RequestId: 'r' },
  });
  assert.match(encodeEnvelope(1, 1, 5, 't', null), /"Payload":\{\}/);

  const e = decodeEnvelope('{"ConnId":"9007199254740991","SeqId":2,"Type":6,"TaskId":"t","Payload":{"Error":{"Code":"X","Message":"m"}}}');
  assert.equal(e.connId, 9007199254740991);
  assert.equal(e.seqId, 2);
  assert.equal(e.payloadError()?.Code, 'X');

  for (const bad of ['{"ConnId":"+1","SeqId":1}', '{"ConnId":1.5,"SeqId":1}', '{"ConnId":"1e3","SeqId":1}', '{"ConnId":-1,"SeqId":1}', 'not json']) {
    assert.throws(() => decodeEnvelope(bad), bad);
  }
});

test('frame: 头部布局、往返与边界', () => {
  const enc = new FrameEncoder();
  const f0 = enc.encode(Buffer.from([1, 2, 3, 4]));
  assert.equal(f0.toString('hex'), '28010200000000000000000000000000040102030437');
  assert.deepEqual(decodeFrame(f0), Buffer.from([1, 2, 3, 4]));
  assert.equal(enc.encode(Buffer.alloc(1)).readUInt32BE(9), 1, 'seq 自增');

  assert.equal(enc.encode(Buffer.alloc(MaxMessageSize - FrameOverhead)).length, MaxMessageSize);
  assert.throws(() => enc.encode(Buffer.alloc(MaxMessageSize - FrameOverhead + 1)));

  const bad = Buffer.from(f0);
  bad[bad.length - 1] = 0;
  assert.throws(() => decodeFrame(bad));
  assert.throws(() => decodeFrame(f0.subarray(0, 10)));
});

test('modify: 指令校验', () => {
  validateModifyPayload(interruptCmd('r'));
  validateModifyPayload(textCmd('r', 'hi', 'act'));
  assert.throws(() => validateModifyPayload(textCmd('r', '', 'act')));
  assert.throws(() => validateModifyPayload(textCmd('r', 'x'.repeat(2001), 'act')));
  assert.throws(() => validateModifyPayload({ RequestId: 'r' }));
  assert.throws(() => validateModifyPayload({ Interrupt: {}, ResetPose: {} }));
});

test('connid: 严格单调递增', () => {
  const g = new ConnIdGenerator();
  const a = g.next(1000);
  assert.equal(a, 1000);
  assert.equal(g.next(1000), 1001);
  assert.equal(g.next(5000), 5000);
  assert.equal(g.next(1), 5001);
});

test('redact: 整条替换与 URL 脱敏', () => {
  assert.equal(redactDetail('a SECRET b', 'SECRET'), '[redacted]');
  assert.equal(redactDetail('clean', 'SECRET', ''), 'clean');
  const u = redactUrl('wss://h/ws-conn/?connid=1&sess=abc&usersig=zzz');
  assert.ok(!u.includes('abc') && !u.includes('zzz'));
  assert.match(u, /sess=\*\*\*/);
});

test('region: 端点推导与未知枚举', () => {
  assert.equal(resolveEndpoints(Region.CN).wsBaseUrl, 'wss://aieffect-cn-api.musiclibservice.com/ws-conn/');
  assert.equal(resolveEndpoints(Region.Overseas).consoleBaseUrl, 'https://aieffect-trtc-api.musiclibservice.com/');
  assert.throws(() => resolveEndpoints(9 as Region));
});

test('client: 配置校验在 createClient 抛出', () => {
  assert.throws(() => createClient({ sdkAppId: 0, secretKey: 's' }));
  assert.throws(() => createClient({ sdkAppId: 1, secretKey: '' }), (e: unknown) => e instanceof AvatarKitError && e.code === Code.SigSecretMissing);
  assert.throws(() => createClient({ sdkAppId: 1, secretKey: 's', userSigExpireMs: 31 * 24 * 3600 * 1000 }), (e: unknown) => e instanceof AvatarKitError && e.code === Code.SigExpireInvalid);
  assert.throws(() => createClient({ sdkAppId: 1, secretKey: 's', region: 9 as Region }));
  assert.doesNotThrow(() => createClient({ sdkAppId: 1, secretKey: 's' }));
});

test('describeClientOptions: 脱敏密钥但保留排查所需字段', () => {
  const d = describeClientOptions({ sdkAppId: 1400000000, secretKey: 'topsecret', region: Region.Overseas, requestTimeoutMs: 3000 });
  assert.ok(!d.includes('topsecret'), '不得泄漏 secretKey');
  assert.match(d, /sdkAppId=1400000000/, 'sdkAppId 必须可见，否则无法排查配置错');
  assert.match(d, /region=overseas/);
  assert.match(d, /requestTimeoutMs=3000/);
  assert.match(d, /secretKey=\[redacted\]/);
});

test('sessionOptions: 调用期校验', () => {
  const ok = { userId: 'u', avatar: { persona: 'p', resourceId: 'r' } };
  assert.doesNotThrow(() => validateSessionOptions(ok));
  const code = (o: Parameters<typeof validateSessionOptions>[0]) => {
    try {
      validateSessionOptions(o);
    } catch (e) {
      return (e as AvatarKitError).code;
    }
    return undefined;
  };
  assert.equal(code({ ...ok, avatar: { persona: '', resourceId: 'r' } }), Code.MissingParameter);
  assert.equal(code({ ...ok, avatar: { persona: 'p' } }), Code.InvalidRequest);
  assert.equal(code({ ...ok, avatar: { persona: 'p', resourceId: 'r', imageUrl: 'u' } }), Code.InvalidRequest);
  assert.equal(code({ ...ok, resolution: '4k' as never }), Code.InvalidRequest);
  assert.equal(code({ ...ok, rtc: { roomId: '', userId: 'x' } }), Code.InvalidRequest);
});

test('sessionOptions: userId 省略时回落为 DEFAULT_USER_ID', () => {
  const o = { avatar: { persona: 'p', resourceId: 'r' } };
  validateSessionOptions(o);
  assert.equal(o.userId, DEFAULT_USER_ID);
});

test('errors: 处置建议与动态 message', () => {
  const e = new AvatarKitError({ code: Code.AuthRejected, phase: 'create' });
  assert.equal(e.retry, Disposition.Fatal);
  assert.equal(e.temporary, false);
  e.taskId = 't9';
  assert.match(e.message, /task=t9/);
  assert.equal(new AvatarKitError({ code: Code.InternalError }).retry, Disposition.Backoff);
  assert.equal(new AvatarKitError({ code: Code.UpstreamUnavailable }).retry, Disposition.Recreate);
});
