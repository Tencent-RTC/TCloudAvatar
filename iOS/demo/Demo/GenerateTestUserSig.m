#import "GenerateTestUserSig.h"
#import <CommonCrypto/CommonHMAC.h>
#import <zlib.h>

@implementation GenerateTestUserSig

+ (NSString *)genTestUserSigWithSdkAppId:(int)sdkAppId
                                  userId:(NSString *)userId
                               secretKey:(NSString *)secretKey {
    if (secretKey.length == 0 || userId.length == 0) return @"";

    long expire = 604800;   // 7 天
    long currTime = (long)[[NSDate date] timeIntervalSince1970];

    // 1) 待签名的 canonical 串
    NSString *content = [NSString stringWithFormat:
        @"TLS.identifier:%@\nTLS.sdkappid:%d\nTLS.time:%ld\nTLS.expire:%ld\n",
        userId, sdkAppId, currTime, expire];

    // 2) HMAC-SHA256
    const char *cKey = secretKey.UTF8String;
    const char *cData = content.UTF8String;
    unsigned char cHMAC[CC_SHA256_DIGEST_LENGTH];
    CCHmac(kCCHmacAlgSHA256, cKey, strlen(cKey), cData, strlen(cData), cHMAC);
    NSData *sigData = [NSData dataWithBytes:cHMAC length:sizeof(cHMAC)];
    NSString *sig = [sigData base64EncodedStringWithOptions:0];

    // 3) 装进 JSON（字段顺序按文档来）
    NSString *doc = [NSString stringWithFormat:
        @"{\"TLS.ver\":\"2.0\",\"TLS.identifier\":\"%@\",\"TLS.sdkappid\":%d,"
         "\"TLS.expire\":%ld,\"TLS.time\":%ld,\"TLS.sig\":\"%@\"}",
        userId, sdkAppId, expire, currTime, sig];

    // 4) zlib deflate
    NSData *raw = [doc dataUsingEncoding:NSUTF8StringEncoding];
    z_stream stream;
    memset(&stream, 0, sizeof(stream));
    deflateInit(&stream, Z_DEFAULT_COMPRESSION);
    NSMutableData *compressed = [NSMutableData dataWithLength:2048];
    stream.next_in = (Bytef *)raw.bytes;
    stream.avail_in = (uInt)raw.length;
    stream.next_out = compressed.mutableBytes;
    stream.avail_out = (uInt)compressed.length;
    deflate(&stream, Z_FINISH);
    NSUInteger outLen = compressed.length - stream.avail_out;
    deflateEnd(&stream);
    NSData *out = [compressed subdataWithRange:NSMakeRange(0, outLen)];

    // 5) URL 安全的 base64：+ → *、/ → -、= → _
    NSMutableString *b64 = [[out base64EncodedStringWithOptions:0] mutableCopy];
    [b64 replaceOccurrencesOfString:@"+" withString:@"*" options:0 range:NSMakeRange(0, b64.length)];
    [b64 replaceOccurrencesOfString:@"/" withString:@"-" options:0 range:NSMakeRange(0, b64.length)];
    [b64 replaceOccurrencesOfString:@"=" withString:@"_" options:0 range:NSMakeRange(0, b64.length)];
    return b64;
}

@end
