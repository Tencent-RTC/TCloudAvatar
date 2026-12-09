//
//  测试配置（编译期）。
//
//  测试机不方便手输凭证：复制 `DemoConfig.local.h.example` 为 `DemoConfig.local.h`
//  （已被 gitignore），填上测试值后重新编译即可预填。
//
//  ⚠️ 只用于测试包：SecretKey 会被编进二进制，反编译可见。正式接入请由业务服务器签发
//     userSig，客户端通过 `userSigProvider` 取。
//

#ifndef DemoConfig_h
#define DemoConfig_h

#if __has_include("DemoConfig.local.h")
#import "DemoConfig.local.h"
#endif

#ifndef DEMO_APP_ID
#define DEMO_APP_ID @""
#endif

#ifndef DEMO_SECRET_KEY
#define DEMO_SECRET_KEY @""
#endif

// 形象二选一：资产库形象 ID（纯数字串）或公网形象图 URL
#ifndef DEMO_AVATAR_ID
#define DEMO_AVATAR_ID @""
#endif

#ifndef DEMO_IMAGE_URI
#define DEMO_IMAGE_URI @""
#endif

#ifndef DEMO_PERSONA
#define DEMO_PERSONA @"你是甜甜 Tina，声音温暖亲切，回答问题简洁有条理。"
#endif

#ifndef DEMO_TTS_PROVIDER
#define DEMO_TTS_PROVIDER @"qwen_omni"
#endif

#ifndef DEMO_VOICE_ID
#define DEMO_VOICE_ID @""
#endif

#endif /* DemoConfig_h */
