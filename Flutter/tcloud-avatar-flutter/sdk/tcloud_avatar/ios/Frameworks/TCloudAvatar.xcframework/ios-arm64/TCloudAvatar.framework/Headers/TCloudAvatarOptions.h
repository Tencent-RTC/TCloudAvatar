//
//  Parameters for creating an avatar task
//

#import <Foundation/Foundation.h>
#import "TCloudAvatarDefines.h"
#import "TCloudAvatarRtcInfo.h"
#import "TCloudAvatarTypes.h"

NS_ASSUME_NONNULL_BEGIN

@class UIView;

/**
 * Parameters for creating an avatar task.
 *
 * ⚠️ Set `videoContainer` to enable the built-in room layer: after going live the
 *    SDK joins the room, subscribes and renders the avatar, and turns the
 *    microphone on. Without it the SDK keeps the control-plane-only behaviour and
 *    integrators use `TCloudAvatarClient.joinInfo` with their own RTC stack.
 */
@interface TCloudAvatarOptions : NSObject

/** Build by assigning properties. */
- (instancetype)init;

/** Most common form: required fields only. */
- (instancetype)initWithRtcInfo:(TCloudAvatarRtcInfo *)rtcInfo
                        persona:(NSString *)persona
                       ttsModel:(TCloudAvatarTtsModel)ttsModel;

/* ---- Control-plane auth ---- */
@property (nonatomic, strong) TCloudAvatarRtcInfo *rtcInfo;

/* ---- Avatar ---- */
/** Persona description. **Required**; at most 5,000 characters. */
@property (nonatomic, copy) NSString *persona;
/** Generated avatar resource id (from `CreateEffectResource` avatar). Mutually exclusive with `imageUrl`. */
@property (nonatomic, copy, nullable) NSString *resourceId;
/** Avatar image URL (public `http(s)`). Mutually exclusive with `resourceId`. */
@property (nonatomic, copy, nullable) NSString *imageUrl;
/** Opening-line instruction, ≤200 characters. */
@property (nonatomic, copy, nullable) NSString *welcomeMessage;

/* ---- TTS ---- */
/** **Required**; use `TCloudAvatarTtsModelQwenOmni` / `...Doubao`. Cannot be changed after creation. */
@property (nonatomic) TCloudAvatarTtsModel ttsModel;
/** Preset voice name (platform built-in voice library). */
@property (nonatomic, copy, nullable) NSString *voiceId;
/** Cloned voice resource id (from `CreateEffectResource` voice). */
@property (nonatomic, copy, nullable) NSString *voiceResourceId;

/* ---- LLM ---- */
@property (nonatomic, strong, nullable) NSNumber *llmTemperature;
@property (nonatomic, strong, nullable) NSNumber *llmMaxTokens;

/* ---- Misc ---- */
/** Use `TCloudAvatarResolution720p` / `...1080p` / `...2K`. */
@property (nonatomic, copy, nullable) NSString *resolution;
/** Default `TCloudAvatarModerationLevelStrict`. */
@property (nonatomic) TCloudAvatarModerationLevel moderationLevel;
/**
 * Service region: `TCloudAvatarRegionCN` (default) / `TCloudAvatarRegionGlobal`.
 *
 * The region only selects which backend the SDK talks to; it is not a request field.
 */
@property (nonatomic) TCloudAvatarRegion region;

/* ---- Built-in room layer ---- */

/**
 * Container for the remote avatar picture. **Set it to enable the room layer.**
 *
 * The SDK joins the room, subscribes every remote video and lays the pictures
 * out inside this view. The view must stay alive for the whole session.
 */
@property (nonatomic, strong, nullable) UIView *videoContainer;

/** Container for the local camera preview. `nil` publishes without a preview. */
@property (nonatomic, strong, nullable) UIView *cameraContainer;

/** Filling mode; defaults to `TCloudAvatarVideoFitFit`. */
@property (nonatomic) TCloudAvatarVideoFit videoFit;

/** Queue used to deliver callbacks. **Defaults to the main queue.** */
@property (nonatomic, strong, nullable) dispatch_queue_t callbackQueue;

@end

NS_ASSUME_NONNULL_END
