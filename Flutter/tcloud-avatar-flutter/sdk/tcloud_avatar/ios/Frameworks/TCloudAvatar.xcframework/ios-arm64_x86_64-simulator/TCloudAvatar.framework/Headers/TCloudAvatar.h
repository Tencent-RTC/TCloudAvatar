//
//  TCloudAvatar iOS SDK (control plane)
//
//  **One entry point, one call**:
//
//      TCloudAvatarRtcInfo *rtc = [[TCloudAvatarRtcInfo alloc] init];
//      rtc.appId = appId;
//      rtc.userId = userId;
//      rtc.userSig = userSig;
//
//      TCloudAvatarOptions *opts = [[TCloudAvatarOptions alloc] init];
//      opts.rtcInfo = rtc;
//      opts.persona = @"你是甜甜 Tina，声音温暖亲切……";
//      opts.imageUrl = @"https://example.com/avatar.png";   // 或 opts.resourceId = ...
//      opts.welcomeMessage = @"热情打招呼";
//      opts.ttsModel = TCloudAvatarTtsModelDoubao;
//
//      TCloudAvatarClient *client = [TCloudAvatar createAvatarClient:opts];
//      // Attach listeners and the logger, then call start;
//      // live means onStateChangeListener received TCloudAvatarTaskStateActive.
//      client.onErrorListener = ^(NSString *message, TCloudAvatarError *error) {
//          NSLog(@"%@ %@", message, TCloudAvatarErrorCodeName(error.code));
//      };
//      client.onStateChangeListener = ^(TCloudAvatarTaskState state, NSString *endReason) {
//          if (state == TCloudAvatarTaskStateActive) {
//              TCloudAvatarJoinInfo *rtcJoin = client.joinInfo;  // join with your own RTC
//          }
//      };
//      [client start];
//
//  ⚠️ **The SDK covers the control plane only**: creating, updating and ending
//     avatar tasks. Joining the room, publishing, subscribing and rendering are
//     handled by the host app's own RTC stack; the two sides meet at
//     `client.joinInfo`.
//
//  ⚠️ Authentication uses `SdkAppId` + `UserId` + `UserSig` on every request;
//     no additional secret needs to be provisioned.
//

#import <Foundation/Foundation.h>

#import "TCloudAvatarDefines.h"
#import "TCloudAvatarRtcInfo.h"
#import "TCloudAvatarTypes.h"
#import "TCloudAvatarOptions.h"
#import "TCloudAvatarJoinInfo.h"
#import "TCloudAvatarClient.h"

/*
 * Internal headers are pulled in by the test target only, through
 * `TCA_EXPOSE_INTERNAL_HEADERS`; the shipped xcframework contains public
 * headers only.
 */
#ifdef TCA_EXPOSE_INTERNAL_HEADERS
#import "TCAConstants.h"
#import "TCACreateParams.h"
#import "TCAErrorInternal.h"
#import "TCAInternalEnums.h"
#import "TCAErrorTranslator.h"
#import "TCAHttpTransport.h"
#import "TCAScheduler.h"
#import "TCATaskMachine.h"
#import "TCATaskRunner.h"
#import "TCATransport.h"
#import "TCAAvatarBackend.h"
#import "TCloudAvatarClientInternal.h"
#import "TCloudAvatarJoinInfoInternal.h"
#import "TCARtcEngine.h"
#import "TCARoom.h"
#import "TCARoomViewHost.h"
#import "TCAPermissions.h"
#import "TCATrtcEngine.h"
#endif

NS_ASSUME_NONNULL_BEGIN

@interface TCloudAvatar : NSObject

/**
 * Creates an avatar client.
 *
 * Returns a client synchronously; the task is not started yet (creation begins
 * when you call `start`). After this returns, attach your listeners and logger,
 * then call `start`. Returns `nil` if the parameters are invalid.
 *
 * @param options Creation parameters.
 * @return The client, or `nil` if the parameters are invalid. Going live is
 *         signalled by `onStateChangeListener` receiving
 *         `TCloudAvatarTaskStateActive`.
 */
+ (nullable TCloudAvatarClient *)createAvatarClient:(TCloudAvatarOptions *)options;

@end

NS_ASSUME_NONNULL_END
