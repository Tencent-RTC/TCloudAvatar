//
//  TCloudAvatar iOS SDK · public enums, listeners and errors
//

#import <Foundation/Foundation.h>

NS_ASSUME_NONNULL_BEGIN

/* ============================ Task state ============================ */

/** Client task state. Numeric values are identical across Web / Android / iOS. */
typedef NS_ENUM(NSInteger, TCloudAvatarTaskState) {
    TCloudAvatarTaskStateIdle = 0,
    TCloudAvatarTaskStateCreating = 1,
    /** The task exists but is not live yet — polling in progress */
    TCloudAvatarTaskStateInitializing = 2,
    /** Live and **being billed** */
    TCloudAvatarTaskStateActive = 3,
    TCloudAvatarTaskStateEnding = 4,
    TCloudAvatarTaskStateEnded = 5,
    TCloudAvatarTaskStateFailed = 6,
};

/** State → state name (`idle` / `creating` / ...), for logging. */
FOUNDATION_EXPORT NSString *TCloudAvatarTaskStateName(TCloudAvatarTaskState state);

/* ============================ TTS model ============================ */

/**
 * TTS model (protocol `TTSConfig.Model`, int). **Cannot be changed after creation.**
 * · `QwenOmni` (0) supports `TextQuery`;
 * · `Doubao` (1) supports `TextControl` broadcast (speak).
 */
typedef NS_ENUM(NSInteger, TCloudAvatarTtsModel) {
    TCloudAvatarTtsModelQwenOmni = 0,
    TCloudAvatarTtsModelDoubao = 1,
};

/* ============================ Public string values ============================ */

/** Resolution values. */
FOUNDATION_EXPORT NSString *const TCloudAvatarResolution720p;
FOUNDATION_EXPORT NSString *const TCloudAvatarResolution1080p;
FOUNDATION_EXPORT NSString *const TCloudAvatarResolution2K;

/** End reasons (delivered on `ENDED`, otherwise an empty string). */
FOUNDATION_EXPORT NSString *const TCloudAvatarEndReasonUserEnd;
FOUNDATION_EXPORT NSString *const TCloudAvatarEndReasonTimeout;
FOUNDATION_EXPORT NSString *const TCloudAvatarEndReasonClientReconnectTimeout;
FOUNDATION_EXPORT NSString *const TCloudAvatarEndReasonAuditViolation;
FOUNDATION_EXPORT NSString *const TCloudAvatarEndReasonCreditInsufficient;

/* ============================ Video fit ============================ */

/**
 * Filling mode of the remote avatar picture. Same meaning as Web / Android.
 *
 * `Cover` maps to TRTC `Fill` (fills the view, may crop); `Fill` maps to
 * `ScaleFill` (stretches, ignores aspect ratio).
 */
typedef NS_ENUM(NSInteger, TCloudAvatarVideoFit) {
    TCloudAvatarVideoFitFit = 0,
    TCloudAvatarVideoFitCover = 1,
    TCloudAvatarVideoFitFill = 2,
};

/* ============================ Moderation level ============================ */

/**
 * Content moderation level.
 *
 * `Off` may be raised to `Strict` by the server; the policy that actually applies
 * is the server's.
 */
typedef NS_ENUM(NSInteger, TCloudAvatarModerationLevel) {
    /** Strict moderation (default) */
    TCloudAvatarModerationLevelStrict = 0,
    /** Moderation off (the server policy still wins) */
    TCloudAvatarModerationLevelOff = 1,
};

FOUNDATION_EXPORT NSString * _Nullable TCloudAvatarModerationLevelName(TCloudAvatarModerationLevel level);

/* ============================ Region ============================ */

/**
 * Service region. Numeric values are identical across Web / Android / iOS.
 *
 * The region only selects which backend the SDK talks to; it is not a request field.
 * Unset means `TCloudAvatarRegionCN`.
 */
typedef NS_ENUM(NSInteger, TCloudAvatarRegion) {
    /** Mainland China (default) */
    TCloudAvatarRegionCN = 0,
    /** Global */
    TCloudAvatarRegionGlobal = 1,
};

/** Region → name (`cn` / `global`), for logging; returns `nil` for unknown values. */
FOUNDATION_EXPORT NSString * _Nullable TCloudAvatarRegionName(TCloudAvatarRegion region);

/* ============================ Listeners ============================ */

@class TCloudAvatarError;

/** Error listener (creation time and runtime). */
typedef void (^TCloudAvatarOnErrorListener)(NSString *message, TCloudAvatarError *error);

/**
 * State listener — receiving `TCloudAvatarTaskStateActive` means live (billing
 * starts there).
 *
 * `endReason` is a protocol word such as `timeout` / `credit_insufficient`; it
 * is an empty string except when `state == TCloudAvatarTaskStateEnded`.
 */
typedef void (^TCloudAvatarOnStateChangeListener)(TCloudAvatarTaskState state, NSString *endReason);

/** Diagnostic log. */
typedef void (^TCloudAvatarLogger)(NSString *message);

/* ============================ Update result ============================ */

/**
 * Return value of every update command.
 *
 * ⚠️ **This is a synchronous return value. It can only mean "accepted locally and
 *    sent", and must never be read as "applied on the server".** Failures arrive
 *    asynchronously through `onErrorListener`.
 */
typedef NS_ENUM(NSInteger, TCloudAvatarUpdateResult) {
    /** Request sent. **⚠ Does not mean the server accepted it, let alone applied it** */
    TCloudAvatarUpdateResultAccepted = 0,
    /** The task is not `active` (creating / ended) → queue and retry, **do not drop it** */
    TCloudAvatarUpdateResultNotReady = 1,
    /** Local validation failed */
    TCloudAvatarUpdateResultRejected = 2,
    /** The task ended or is in a terminal state */
    TCloudAvatarUpdateResultReleased = 3,
};

FOUNDATION_EXPORT NSString *TCloudAvatarUpdateResultName(TCloudAvatarUpdateResult result);

/* ============================ Error codes ============================ */

/**
 * Public error codes. Identical to the cloud-effect SDK vocabulary; you can write
 * exhaustive branches against them.
 */
typedef NS_ENUM(NSInteger, TCloudAvatarErrorCode) {
    /** Service temporarily unavailable / unrecognized error. **The catch-all** */
    TCloudAvatarErrorCodeServiceUnavailable = 0,
    /** Authentication failed (bad signature / clock skew out of range) */
    TCloudAvatarErrorCodeSignatureInvalid = 1,
    /** Invalid request parameters (missing required field, out of range, unknown enum) */
    TCloudAvatarErrorCodeInvalidRequest = 2,
    /** Concurrency limit exceeded */
    TCloudAvatarErrorCodeConcurrencyLimit = 3,
    /** Server-side resource unavailable, **retryable** */
    TCloudAvatarErrorCodeResourceUnavailable = 4,
    /** Task not found (reclaimed / never created / already ended) */
    TCloudAvatarErrorCodeSessionNotFound = 5,
};

FOUNDATION_EXPORT NSString *TCloudAvatarErrorCodeName(TCloudAvatarErrorCode code);

/* ============================ Public error object ============================ */

/**
 * Public error object.
 *
 * Subclasses `NSError` to keep Swift / `NSError` interop and log formats while
 * offering a uniform name and accessors.
 *
 * ⚠️ `detail` is for **your own** troubleshooting logs; **do not show it to end
 *    users** — it may contain raw server text.
 */
@interface TCloudAvatarError : NSError

@property (nonatomic, readonly) TCloudAvatarErrorCode code;
@property (nonatomic, copy, readonly) NSString *message;
@property (nonatomic, copy, readonly, nullable) NSString *detail;
@property (nonatomic, readonly, getter=isRetryable) BOOL retryable;

@end

NS_ASSUME_NONNULL_END
