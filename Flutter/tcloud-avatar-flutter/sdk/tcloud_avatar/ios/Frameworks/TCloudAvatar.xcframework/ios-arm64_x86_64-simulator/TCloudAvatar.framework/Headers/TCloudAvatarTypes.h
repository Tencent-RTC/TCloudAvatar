//
//  Value types used by creation options and update commands
//

#import <Foundation/Foundation.h>

NS_ASSUME_NONNULL_BEGIN

/** LLM configuration (protocol `LLMConfig`). */
@interface TCloudAvatarLlmConfig : NSObject
/** Within `[0, 2)` */
@property (nonatomic, strong, nullable) NSNumber *temperature;
/** Integer within `[1, 65536]` */
@property (nonatomic, strong, nullable) NSNumber *maxTokens;
@end

/**
 * Session configuration update (protocol `UpdateSession` — may be combined in
 * one request).
 *
 * At least one field must be set; an empty update is rejected locally.
 */
@interface TCloudAvatarSessionUpdate : NSObject
@property (nonatomic, copy, nullable) NSString *persona;
/** Preset voice name (platform built-in voice library). */
@property (nonatomic, copy, nullable) NSString *voiceId;
/** Cloned voice (`CreateEffectResource` voice) resource id. */
@property (nonatomic, copy, nullable) NSString *voiceResourceId;
@property (nonatomic, strong, nullable) TCloudAvatarLlmConfig *llmConfig;
@end

NS_ASSUME_NONNULL_END
