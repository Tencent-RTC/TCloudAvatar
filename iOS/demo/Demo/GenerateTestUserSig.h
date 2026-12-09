//
//  在**本机**算 userSig —— 只为跑通 demo。
//
//  ⚠️⚠️ **不要用到生产里。** 把 SecretKey 打进客户端等于把密钥公开出去，
//     别人拿到就能盗用你的云流量。正确做法是放到你的业务服务器上算，
//     客户端需要时向服务端要（这也正是 SDK 提供 `userSigProvider` 的原因）。
//
//  参考：https://cloud.tencent.com/document/product/269/32688#Server
//

#import <Foundation/Foundation.h>

NS_ASSUME_NONNULL_BEGIN

@interface GenerateTestUserSig : NSObject

/** 有效期 7 天 */
+ (NSString *)genTestUserSigWithSdkAppId:(int)sdkAppId
                                  userId:(NSString *)userId
                               secretKey:(NSString *)secretKey;

@end

NS_ASSUME_NONNULL_END
