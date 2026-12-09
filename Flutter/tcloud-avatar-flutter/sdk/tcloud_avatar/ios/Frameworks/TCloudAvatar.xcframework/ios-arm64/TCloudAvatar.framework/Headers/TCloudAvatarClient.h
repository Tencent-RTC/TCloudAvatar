//
//  Avatar task client
//
//  ⚠️ When you get it the task is **not started yet** (you have not called
//     `start`); going live is signalled by `Active` on `onStateChangeListener`.
//

#import <Foundation/Foundation.h>
#import "TCloudAvatarDefines.h"
#import "TCloudAvatarJoinInfo.h"
#import "TCloudAvatarTypes.h"

NS_ASSUME_NONNULL_BEGIN

@class TCloudAvatarError;

/** Result of a room action (microphone / camera). */
typedef void (^TCloudAvatarActionResultCompletion)(TCloudAvatarError * _Nullable error);

@interface TCloudAvatarClient : NSObject

/* ---- Identity ---- */

/** Task id (opaque string; pass it through, do not parse or construct it). */
@property (nonatomic, readonly) NSString *taskId;

/**
 * Seconds remaining for this task.
 *
 * ⚠️ **It is 0 before the task is created** — do not read 0 as "unlimited".
 */
@property (nonatomic, readonly) NSTimeInterval remainingSeconds;

/**
 * RTC join information returned by the describe response.
 *
 * ⚠️ Available for sure only after `Active`. See `TCloudAvatarJoinInfo`.
 */
@property (nonatomic, readonly, nullable) TCloudAvatarJoinInfo *joinInfo;

/** Current state (state transitions come from `onStateChangeListener`). */
@property (nonatomic, readonly) TCloudAvatarTaskState state;

/** End reason (protocol word); empty while the task is not ended. */
@property (nonatomic, readonly) NSString *endReason;

/* ---- Listeners and start ---- */

/** Error listener (the only error channel). **Set it before `start`.** */
@property (nonatomic, copy, nullable) TCloudAvatarOnErrorListener onErrorListener;
/** State listener. **Set it before `start`**; receiving `Active` means live. */
@property (nonatomic, copy, nullable) TCloudAvatarOnStateChangeListener onStateChangeListener;
/** Diagnostic log. **Set it before `start`.** */
@property (nonatomic, copy, nullable) TCloudAvatarLogger logger;

/** Starts creating the task. Repeated calls have no additional effect. */
- (instancetype)start;

/* ---- Built-in room layer: microphone / camera ---- */

/**
 * Whether the microphone is muted. Always `YES` when the room layer is not
 * enabled (`videoContainer` was not set).
 */
@property (nonatomic, readonly, getter=isMicrophoneMuted) BOOL microphoneMuted;

/**
 * Mutes or unmutes the microphone. Requires `videoContainer` and `Active`.
 * Without a completion, errors go to `onErrorListener`.
 */
- (void)setMicrophoneMuted:(BOOL)muted
                completion:(nullable TCloudAvatarActionResultCompletion)completion;

/** Whether the camera is publishing. Always `NO` when the room layer is not enabled. */
@property (nonatomic, readonly, getter=isCameraEnabled) BOOL cameraEnabled;

/**
 * Starts or stops the camera. Requires `videoContainer` and `Active`.
 * Starting requests camera permission through the system APIs.
 */
- (void)setCameraEnabled:(BOOL)enabled
              completion:(nullable TCloudAvatarActionResultCompletion)completion;

/* ---- Group ① session configuration (may be combined) ---- */

- (TCloudAvatarUpdateResult)updateSession:(TCloudAvatarSessionUpdate *)update;
- (TCloudAvatarUpdateResult)updatePersona:(NSString *)persona;
/** Changes the preset voice name. */
- (TCloudAvatarUpdateResult)updateVoice:(NSString *)voiceId;
/** Changes the cloned voice resource id. */
- (TCloudAvatarUpdateResult)updateVoiceResourceId:(NSString *)resourceId;

/* ---- Switch avatar ---- */

- (TCloudAvatarUpdateResult)switchAvatar:(NSString *)resourceId
                                  videos:(NSArray<NSString *> *)videos;

/* ---- Reset ---- */

- (TCloudAvatarUpdateResult)resetPose;

/* ---- Text commands (model capabilities apply) ---- */

/**
 * Sends a dialogue text (**only `TCloudAvatarTtsModelQwenOmni`**).
 *
 * @param action Whether the avatar may also trigger a motion; pass `nil` to leave it unset.
 */
- (TCloudAvatarUpdateResult)sendText:(NSString *)text action:(nullable NSNumber *)action;

/** Speaks the given text (**only `TCloudAvatarTtsModelDoubao`**). */
- (TCloudAvatarUpdateResult)speak:(NSString *)text;

/** Triggers a motion (`QwenOmni` and `Doubao` both support it). */
- (TCloudAvatarUpdateResult)action:(NSString *)prompt;

/** Interrupts the current output. */
- (TCloudAvatarUpdateResult)interrupt;

/* ---- Stop ---- */

/**
 * Ends the task and **stops billing**. Idempotent.
 *
 * ⚠️ **No completion callback**: ending is observed through
 *    `onStateChangeListener` receiving `Ended`. `stop` only sends the request; the
 *    real backstop is the server heartbeat timing out after 30 seconds.
 */
- (void)stop;

@end

NS_ASSUME_NONNULL_END
