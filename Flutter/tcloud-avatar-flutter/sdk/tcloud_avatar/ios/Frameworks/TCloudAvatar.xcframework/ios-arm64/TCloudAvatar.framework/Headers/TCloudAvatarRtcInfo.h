//
//  Control-plane authentication and identity
//

#import <Foundation/Foundation.h>

NS_ASSUME_NONNULL_BEGIN

/**
 * **On-demand** source of userSig.
 *
 * ⚠️ It is called once before **every request** (the keep-alive ticks every 5
 *    seconds, about 12 times per minute):
 *    · Return a **cached value**; do not start network requests inside the block.
 *    · It runs on an internal serial queue, **not the main thread**, and must be
 *      thread-safe.
 *    · It must not block — blocking delays the request.
 */
typedef NSString * _Nonnull (^TCloudAvatarUserSigProvider)(NSString *userId);

/**
 * ⚠️ This is the **control-plane** credential (sent with every request), not the
 *    RTC join credential. Join information comes from
 *    `TCloudAvatarClient.joinInfo` after creation.
 */
@interface TCloudAvatarRtcInfo : NSObject

/** Build by assigning properties. */
- (instancetype)init;

/** Static userSig form (most common). */
- (instancetype)initWithAppId:(NSString *)appId
                       userId:(NSString *)userId
                      userSig:(nullable NSString *)userSig;

/** userSigProvider form: the signature is fetched on demand. */
- (instancetype)initWithAppId:(NSString *)appId
                       userId:(NSString *)userId
             userSigProvider:(TCloudAvatarUserSigProvider)userSigProvider;

/** SDKAppID of the real-time audio/video application. */
@property (nonatomic, copy) NSString *appId;

/** Control-plane authentication identity: 1–32 chars, letters / digits / `_` / `-`. */
@property (nonatomic, copy) NSString *userId;

/** Control-plane signature. Required unless `userSigProvider` is set. */
@property (nonatomic, copy, nullable) NSString *userSig;

/**
 * On-demand source of userSig. When set, `userSig` becomes optional.
 *
 * ⚠️ Called once before **every request** (about 12 times per minute) — return a
 *    cached value; do not start network requests inside it.
 */
@property (nonatomic, copy, nullable) TCloudAvatarUserSigProvider userSigProvider;

@end

NS_ASSUME_NONNULL_END
