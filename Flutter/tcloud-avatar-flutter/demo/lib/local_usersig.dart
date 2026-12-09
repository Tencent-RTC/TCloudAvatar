import 'dart:convert';
import 'dart:io' show ZLibCodec;

import 'package:crypto/crypto.dart';

/// 在**本机**算 UserSig —— 与 Android demo 的 `GenerateTestUserSig` 等价。
///
/// ⚠️⚠️ **只用于跑通 demo，不要用在生产。** 把 SecretKey 打进客户端等于把密钥公开，
///    别人拿到就能盗用你的云流量。正确做法是放到业务服务器上，客户端按需向服务端要。
///
/// 算法（TLS 签名 v2）：
/// 1. 待签名串 `TLS.identifier:{userId}\nTLS.sdkappid:{appId}\nTLS.time:{time}\nTLS.expire:{expire}\n`
/// 2. `sig = base64(HMAC-SHA256(secretKey, 待签名串))`
/// 3. 把 `{TLS.ver, TLS.identifier, TLS.sdkappid, TLS.expire, TLS.time, TLS.sig}` 序列化成 JSON
/// 4. zlib 压缩 → base64 → URL 安全替换（`+`→`*`、`/`→`-`、`=`→`_`）
///
/// 参考：https://cloud.tencent.com/document/product/269/32688
class LocalUserSig {
  const LocalUserSig._();

  /// 默认有效期：7 天（与 Android demo 一致）。
  static const int defaultExpireSeconds = 604800;

  /// 生成 UserSig。[now] 只用于测试固定时间戳。
  static String generate({
    required int sdkAppId,
    required String userId,
    required String secretKey,
    int expireSeconds = defaultExpireSeconds,
    DateTime? now,
  }) {
    if (userId.trim().isEmpty) {
      throw ArgumentError.value(userId, 'userId', '不能为空');
    }
    if (secretKey.trim().isEmpty) {
      throw ArgumentError.value(secretKey, 'secretKey', '不能为空');
    }

    final int time = (now ?? DateTime.now()).millisecondsSinceEpoch ~/ 1000;

    // 注意换行与末尾的 \n，少一个字符签名就不通过
    final String contentToBeSigned = 'TLS.identifier:$userId\n'
        'TLS.sdkappid:$sdkAppId\n'
        'TLS.time:$time\n'
        'TLS.expire:$expireSeconds\n';

    final Hmac hmac = Hmac(sha256, utf8.encode(secretKey));
    final String sig = base64.encode(hmac.convert(utf8.encode(contentToBeSigned)).bytes);

    final Map<String, Object> doc = <String, Object>{
      'TLS.ver': '2.0',
      'TLS.identifier': userId,
      'TLS.sdkappid': sdkAppId,
      'TLS.expire': expireSeconds,
      'TLS.time': time,
      'TLS.sig': sig,
    };

    final List<int> raw = utf8.encode(jsonEncode(doc));
    // ZLibCodec 默认产出带 zlib 头的流，与 Java 的 Deflater() 默认行为一致
    final List<int> compressed = ZLibCodec().encode(raw);
    return _base64UrlSafe(compressed);
  }

  /// URL 安全的 base64：`+` → `*`、`/` → `-`、`=` → `_`（与 demo 的替换表一致）。
  static String _base64UrlSafe(List<int> input) {
    final String encoded = base64.encode(input);
    return encoded
        .replaceAll('+', '*')
        .replaceAll('/', '-')
        .replaceAll('=', '_');
  }
}
