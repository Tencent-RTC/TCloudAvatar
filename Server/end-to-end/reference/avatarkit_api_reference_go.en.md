# AvatarKit Go SDK API Reference

> This document is intended for **backend developers**, and provides a complete list of the exported types, functions, and methods of the `avatarkit` package.

## Table of Contents

- [Overview](#overview)
- [Quick Start](#quick-start)
- [Client](#client)
- [Creating a Session](#creating-a-session)
- [Session Methods](#session-methods)
- [Events](#events)
- [State Machine](#state-machine)
- [Result Types](#result-types)
- [Session Management (SessionManager)](#session-management-sessionmanager)
- [Resource Management (ResManager)](#resource-management-resmanager)
- [Error Handling](#error-handling)
- [Configuration Reference](#configuration-reference)
- [Constraints and Limitations](#constraints-and-limitations)

---

## Overview

AvatarKit is a Go SDK for backend developers, wrapping the "Real-Time Avatar component" protocol.

Four roles are involved:

| Role | Description |
| ------------------------ | --------------------------------------------------------- |
| **APP** | The end-user-side application. **Subscribes to and plays** the Real-Time Avatar audio and video stream via RTC |
| **Your backend + AvatarKit SDK** | Your server, with this SDK integrated. Creates tasks, listens for status, sends control/update commands, closes tasks, and hands the room-entry information to the APP |
| **Real-Time Avatar component backend service** | The rendering service. Receives the SDK's HTTP requests, drives the Real-Time Avatar to generate audio and video, and **pushes the stream to the RTC room** |
| **RTC** | The real-time audio/video channel. Carries the downstream transmission of the Real-Time Avatar picture and voice. **This protocol always uses hosted RTC** |

#### Core Flow

- **Control plane** (your backend ⇄ Real-Time Avatar component backend service): pure HTTP requests, wrapped by the AvatarKit SDK; internally the SDK maintains a supervisor goroutine responsible for stream-setup polling and keep-alive heartbeats.
- **Media plane** (Real-Time Avatar component backend service → RTC → APP): Real-Time Avatar audio and video never passes through your backend; the service pushes it directly to RTC and the APP subscribes via the RTC SDK.
- **Room-entry information**: delivered by `Event.LiveInfo.RTC` on the first transition into `StateLive`; your backend passes the client join credentials it contains to the APP.
- **Management plane** (your backend ⇄ Tencent Cloud API 3.0): `Client.GetSessionManager()` returns a `SessionManager` for read-only task information queries; `Client.GetResManager()` returns a `ResManager` for creating/querying/deleting resource-library resources.
- **Resource references**: `ResourceName` / `AvatarResourceName` / `VoiceResourceName` remain opaque strings in the session methods; they can be created with `ResManager`'s `CreateAvatarResource` / `CreateVoiceResource` / `CreateFileResource` and passed in once a query reports `Ready`.

#### Sequence Diagram

```mermaid
sequenceDiagram
    autonumber
    participant APP
    participant BE as Backend (AvatarKit SDK)
    participant AV as Real-Time Avatar Backend Service
    participant RTC as RTC

    BE->>AV: Client.CreateAvatarSession(Avatar / TTSConfig / MediaConfig / Recording?)
    AV-->>BE: *Session (StateConnecting, TaskId returned)
    Note over BE,AV: Stream setup runs asynchronously in the background on the server<br/>The SDK polls the status automatically

    BE->>BE: Session.On(EventStateChanged, handler)
    Note over BE: Call State() / LiveInfo() to align with the current state<br/>and avoid registering after the first state transition
    AV-->>BE: EventStateChanged(StateLive, LiveInfo)
    Note over BE: LiveInfo.RTC always contains hosted RTC join credentials

    BE->>APP: Send APP join credentials (AppId / RoomId / UserId / Token)
    APP->>RTC: Join with the hosted credentials and subscribe to the Real-Time Avatar stream
    AV->>RTC: Push Real-Time Avatar audio/video stream to the room
    RTC-->>APP: Play Real-Time Avatar picture and voice

    loop During the session (StateLive)
        BE->>AV: Session.Speak / Action / Ask (text commands, as needed)
        BE->>AV: Session.Update / Transition / Interrupt / ResetPose (as needed)
        AV-->>BE: Acceptance returns nil immediately, without waiting for the execution result
        AV->>RTC: Continuously push the driven audio and video
        RTC-->>APP: Downstream playback
    end

    Note over BE,AV: The SDK sends keep-alives automatically, no backend call needed<br/>Transient keep-alive failures are reported through EventWarning

    BE->>AV: Session.Close(ctx)
    AV-->>BE: EventStateChanged(StateEnded)
    Note over BE,AV: Close returning nil means ended or the task no longer exists. Retry Close on failure
```

#### Hosted RTC

This protocol **does not support bring-your-own RTC**: `CreateAvatarEffect` has no RTC input parameter, and the `RTCInfo` returned by `DescribeAvatarEffect` is always the server-assigned hosted RTC. Therefore:

- `LiveInfo.RTC` is never `nil`;
- `SessionOptions` does not provide an `Rtc` field;
- `Recording` (the recording switch) is always valid in the hosted RTC scenario, with no extra checks needed.

### Importing the Package

```go
import "github.com/Tencent-RTC/tcloud-avatarkit-go"
```

The package name is `avatarkit`, and the module path is `github.com/Tencent-RTC/tcloud-avatarkit-go`.

#### Option 1: Local Reference ([download the zip package](https://mediacloud-76607.gzc.vod.tencent-cloud.com/cloudeffect/download/TCloudAvatar/latest/tcloud-avatarkit-go-latest.zip) )

**1. Download and unzip**

Extract the SDK to any local directory (below we use `/path/to/tcloud-avatarkit-go` as an example; you should see `go.mod` in that directory):

```bash
unzip tcloud-avatarkit-go.zip -d /path/to/
```

**2. Reference it in your project**

Run the following in your own project root (the directory containing `go.mod`), using `replace` to point the SDK module at the local directory:

```bash
go mod edit -require=github.com/Tencent-RTC/tcloud-avatarkit-go@v0.0.0
go mod edit -replace=github.com/Tencent-RTC/tcloud-avatarkit-go=/path/to/tcloud-avatarkit-go
go mod tidy
```

You can also edit your project's `go.mod` directly for the same effect:

```go
require github.com/Tencent-RTC/tcloud-avatarkit-go v0.0.0

replace github.com/Tencent-RTC/tcloud-avatarkit-go => /path/to/tcloud-avatarkit-go
```

> The right-hand side of `replace` can be an absolute path or a path relative to your project's `go.mod` (for example `../tcloud-avatarkit-go`). The path must be the directory containing `go.mod` and must start with `./`, `../`, or `/`.

#### Option 2 (not supported yet): Remote Reference (`go get`)

```bash
go get github.com/Tencent-RTC/tcloud-avatarkit-go@latest
```

**Import it in code**:

```go
import avatarkit "github.com/Tencent-RTC/tcloud-avatarkit-go"
```

**Notes**

- The first `go mod tidy` needs network access to fetch the SDK's third-party dependency `github.com/tencentyun/tls-sig-api-v2-golang`. For a fully offline environment, configure an internal `GOPROXY` proxy first, or use `go mod vendor`.
- Do not import the SDK's `internal/` directory; Go does not allow it. Only the root `avatarkit` package may be used.
- When switching to a remote reference, delete the `replace` line, change the version in `require` to the actually published version, and then run `go mod tidy`.

### Dependencies and Runtime Environment

| Item | Description |
| ------- | ---------------------------------------------------------------------------------------------------------------- |
| Go version | As declared in the module's `go.mod` |
| Third-party runtime dependencies | `github.com/tencentyun/tls-sig-api-v2-golang`, Go standard library (TC3 signing for `SessionManager` / `ResManager` uses only the standard library and does not pull in the official Tencent Cloud SDK) |
| cgo | Not required |
| Media plane | Not involved. The SDK only wraps control-plane HTTP and does not handle audio/video |

---

## Quick Start

Set `TRTC_SDK_SECRET_KEY` before running the example. `TENCENTCLOUD_SECRET_ID` / `TENCENTCLOUD_SECRET_KEY` in the example are needed only when you additionally use `SessionManager` / `ResManager`; leaving them unset does not affect this example.

```go
package main

import (
	"context"
	"log"
	"os"
	"time"

	avatarkit "github.com/Tencent-RTC/tcloud-avatarkit-go"
)

func main() {
	ctx := context.Background()

	
	client, err := avatarkit.NewClient(avatarkit.ClientOptions{
		Region:                avatarkit.RegionCN,
		// After activating TRTC and creating an application, obtain SDKAppID and SecretKey
		SDKAppID:              1400000000,
		SecretKey:             os.Getenv("TRTC_SDK_SECRET_KEY"),

		// The following two fields are obtained from the Tencent Cloud console and are only used by SessionManager / ResManager (Tencent Cloud API 3.0).
		// Both can be omitted when GetSessionManager / GetResManager are not called
		TencentCloudSecretID:  os.Getenv("TENCENTCLOUD_SECRET_ID"),
		TencentCloudSecretKey: os.Getenv("TENCENTCLOUD_SECRET_KEY"),
	})
	if err != nil {
		log.Print("client initialization failed")
		return
	}

	session, err := client.CreateAvatarSession(ctx, avatarkit.SessionOptions{
		Avatar: avatarkit.AvatarSpec{
			Persona:            "You are Xiao T, the Tencent Cloud TRTC product assistant",
			AvatarResourceName: "<avatar-resource-name>",
		},
		TTSConfig: avatarkit.TTSConfig{
			Model:             avatarkit.TTSModelDoubao,
			VoiceResourceName: "<voice-resource-name>",
		},
		// Whether to enable recording
		Recording: true,
	})
	if err != nil {
		log.Printf("create session failed: %v", err)
		return
	}
	defer func() {
		closeCtx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
		defer cancel()
		if err := session.Close(closeCtx); err != nil {
			log.Print("close session failed")
		}
	}()

	// Option 1: event listener: invoked on state changes; hosted RTC join credentials are available after entering StateLive.
	// Option 2 is WaitLive below (blocking wait). The two are independent; choose either one as needed.
	session.On(avatarkit.EventStateChanged, func(e avatarkit.Event) {
		if e.State == avatarkit.StateLive && e.LiveInfo != nil && e.LiveInfo.RTC != nil {
			// In a real integration, deliver e.LiveInfo.RTC only to the authorized APP.
			log.Print("hosted RTC join credentials are ready")
		}
	})

	// Option 2: blocking wait for going live (synchronous). No registration race; the timeout is controlled by ctx
	// (the SDK also has a 90s stream-setup limit), and a terminal *Error is returned on stream-setup failure or close.
	waitCtx, waitCancel := context.WithTimeout(ctx, 90*time.Second)
	defer waitCancel()
	info, err := session.WaitLive(waitCtx)
	if err != nil {
		log.Printf("wait for session to go live failed: %v", err)
		return
	}
	if info.RTC != nil {
		// In a real integration, deliver info.RTC only to the authorized APP.
		log.Print("hosted RTC join credentials are ready")
	}

	// Control commands are available after StateLive.
	// TTSModelDoubao supports Speak; Ask requires TTSModelQwenOmni.
	if err := session.Speak(ctx, "Welcome to the Real-Time Avatar demo"); err != nil {
		log.Printf("speak failed: %v", err)
	}
	// Action control
	if err := session.Action(ctx, "wave"); err != nil {
		log.Printf("action failed: %v", err)
	}
	// Transition
	if err := session.Transition(ctx, avatarkit.TransitionOptions{
		AvatarResourceName: "<another-avatar-resource-name>",
		VideoResourceNames: []string{"<transition-video-resource-name>"},
	}); err != nil {
		log.Printf("avatar switch failed: %v", err)
	}
}
```

---

## Client

`Client` is an application-level facade: **stateless, concurrency-safe, and reusable over the long term**. One `Client` corresponds to one TRTC application (one `SDKAppID` + one `SecretKey`); if you use `SessionManager` / `ResManager`, add one pair of Tencent Cloud API credentials.

### NewClient

Creates an SDK client. **This is the only place where a configuration error is returned as an `error`**; missing configuration surfaces at startup.

```go
func NewClient(opts ClientOptions) (*Client, error)
```

#### Parameters

| Field | Type | Required | Description |
| ------ | --------------- | ---- | -------------------------------------------------------------------------- |
| `opts` | `ClientOptions` | Yes | Client configuration, passed by value; see [ClientOptions](#clientoptions). `SDKAppID` and `SecretKey` are required |

#### Return Values

| Type | Description |
| --------- | -------------- |
| `*Client` | A reusable client instance |
| `error` | Non-nil when the configuration is invalid; see the table below |

#### Failure Conditions

| Condition | Result |
| ------------------------------------------------- | ---------------- |
| `Region` is an unknown enum value (neither `RegionCN` nor `RegionOverseas`) | Returns an error |
| `SDKAppID` is `0` | Returns an error |
| `SecretKey` is an empty string | Returns an error |
| `UserSigExpire` is less than `0` or greater than `30d` | Returns an error |
| `RequestTimeout` is less than `0` | Uses the default value and logs a warning |

```go
// Region may be omitted; defaults to RegionCN (mainland China)
client, err := avatarkit.NewClient(avatarkit.ClientOptions{
	SDKAppID:  envUint32("TRTC_SDK_APP_ID"),
	SecretKey: os.Getenv("TRTC_SDK_SECRET_KEY"),
})
if err != nil {
	return err
}
```


### ClientOptions

The parameter of `NewClient`, passed by value. **Except for `SDKAppID` and `SecretKey`, the zero value of every other field means "use the default"**; the zero values of `TencentCloudSecretID` / `TencentCloudSecretKey` mean "the Tencent Cloud API 3.0 management plane is not enabled".

```go
type ClientOptions struct {
	Region         Region
	HTTPClient     *http.Client
	RequestTimeout time.Duration

	SDKAppID       uint32
	SecretKey      string
	UserSigExpire  time.Duration

	// The following two fields are only used by SessionManager / ResManager (Tencent Cloud API 3.0).
	// They can be omitted when GetSessionManager / GetResManager are not called
	TencentCloudSecretID  string
	TencentCloudSecretKey string

	CreateRetryMaxAttempts int
	CreateRetryBackoff     []time.Duration

	Logger *slog.Logger
}
```

| Field | Type | Required | Description |
| ------------------------ | ----------------- | ---- | ------------------------------------------------------------------------------------------------ |
| `Region` | `Region` | No | Service deployment region; see [Region](#region). Defaults to `RegionCN` (mainland China); overseas deployments must set `RegionOverseas`. An unknown enum value makes `NewClient` return an error |
| `HTTPClient` | `*http.Client` | No | Overrides the internally constructed HTTP client. By default the SDK constructs one internally and reuses connections |
| `RequestTimeout` | `time.Duration` | No | Timeout for a single HTTP request. Defaults to `10s` |
| `SDKAppID` | `uint32` | Yes | TRTC application ID, in the range `1`–`4294967295`. `NewClient` returns an error when it is `0` |
| `SecretKey` | `string` | Yes | The SDK secret key of that application. `NewClient` returns an error when it is empty |
| `UserSigExpire` | `time.Duration` | No | Signature validity period. Defaults to `24h`, upper limit `30d`; exceeding the limit returns an error |
| `TencentCloudSecretID` | `string` | Conditionally | Tencent Cloud API key `SecretId`, used as the `Credential` in `TC3-HMAC-SHA256` signing. **Required when using the management-plane facades**; not validated by `NewClient` |
| `TencentCloudSecretKey` | `string` | Conditionally | Tencent Cloud API key `SecretKey`, the TC3 signing key. **It is not the same credential as `SecretKey` and cannot replace it**; required when using the management-plane facades; not validated by `NewClient` |
| `CreateRetryMaxAttempts` | `int` | No | Total number of attempts in the HTTP creation phase of `CreateAvatarSession`. Zero or `1` means no retry |
| `CreateRetryBackoff` | `[]time.Duration` | No | List of wait durations before each retry; the last value is reused once the list is exhausted |
| `Logger` | `*slog.Logger` | No | Structured logger. Defaults to `slog.Default()` |

**`ClientOptions` itself is redacted**: it implements `String()` and `GoString()`, so `%v` / `%+v` / `%s` / `%#v` and `slog` output only `ClientOptions{[redacted]}` and never leak `SecretKey` or `TencentCloudSecretKey`. This is only a fallback, though — do not deliberately pass secrets to the logger.

#### Region

**Optional, defaults to `RegionCN` (mainland China)**. `Region` determines the domain of HTTP requests.

```go
// Mainland China: Region may be omitted
avatarkit.ClientOptions{ /* ... */ }

// Overseas: must be set explicitly
avatarkit.ClientOptions{Region: avatarkit.RegionOverseas, /* ... */}
```

> **Backend developers using overseas services must set `RegionOverseas` explicitly**. If you forget, the SDK silently uses the mainland China domain; the symptom is "creates but cannot connect" or authentication failure, and `NewClient` will not report an error.

#### SDKAppID

`SDKAppID` identifies the application and also determines billing ownership and key ownership, so it must be configured together with `SecretKey`.

#### SecretKey

Obtained from the TRTC console at "Application Management → Application Information → Application Overview → SDK Secret Key".

> The key is used to sign `UserSig` (the request body of all 5 session control-plane Actions carries `UserSig` for authentication). Internally the SDK holds it in an unexported type, and `%v` / `%+v` / `%s` / `%#v` always print `[redacted]`; it is never written to logs, metrics, or error messages.
>
> If you also use `SessionManager` / `ResManager`, you must **separately** configure the Tencent Cloud API keys `TencentCloudSecretID` / `TencentCloudSecretKey`; see below. The two credential sets cannot replace each other.

#### UserSigExpire

```go
avatarkit.ClientOptions{UserSigExpire: 2 * time.Hour, /* ... */}
```

> Under this protocol, **every HTTP request body must carry `UserSig`**. The SDK signs it only once, at `CreateAvatarSession`; the subsequent `DescribeAvatarEffect` / `ModifyAvatarEffect` / `KeepAliveAvatarEffect` / `DeleteAvatarEffect` calls **all reuse the same signature value** without re-signing. An expired signature is not renewed automatically, so later requests fail with `UnauthorizedOperation`; during `StateLive`, after 3 consecutive keep-alive failures other than `ResourceNotFound`, the session is locally determined to be `StateFailed`. Therefore make sure `UserSigExpire` is no shorter than the expected session duration (the default `24h` is far longer than a single session).

#### TencentCloudSecretID / TencentCloudSecretKey

**Needed only when using `SessionManager` / `ResManager`**. These two groups of APIs are called via Tencent Cloud API 3.0; `TencentCloudSecretID` / `TencentCloudSecretKey` are the cloud API keys used for `TC3-HMAC-SHA256` signing. **The request body does not need the caller's account ID `AppId`**; account ownership is verified by the signing credential and the server, and `SdkAppId` is filled in automatically from `SDKAppID`.

```go
client, err := avatarkit.NewClient(avatarkit.ClientOptions{
	SDKAppID:              1400000000,
	SecretKey:             os.Getenv("TRTC_SDK_SECRET_KEY"),
	TencentCloudSecretID:  os.Getenv("TENCENTCLOUD_SECRET_ID"),
	TencentCloudSecretKey: os.Getenv("TENCENTCLOUD_SECRET_KEY"),
})
```

| Item | Description |
| ---------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------- |
| `NewClient` validation | **Does not validate** these two fields; zero values are legal (no configuration needed when only `CreateAvatarSession` is used) |
| `GetSessionManager` / `GetResManager` validation | Both must be present (`TencentCloudSecretID != ""`, `TencentCloudSecretKey != ""`); if either is missing, `*Error{Code: CodeInvalidRequest}` is returned and no request is sent |
| Relationship with `Region` | The domain is fixed at `https://trtc.tencentcloudapi.com/`; `X-TC-Region` varies with `Region`: `RegionCN` (default) uses `ap-shanghai`, `RegionOverseas` uses `ap-singapore` |
| Redaction | `TencentCloudSecretKey` is redacted just like `SecretKey`; `TencentCloudSecretID` is not a secret but is not actively printed in logs either |

> **Server clock**: a deviation of more than 5 minutes between `X-TC-Timestamp` and the server time results in `AuthFailure.SignatureExpire`.

#### HTTPClient

Can be used to inject a custom Transport, a proxy, or test-environment domain rewriting. **The session control plane and the cloud API 3.0 management plane share this HTTP client and `RequestTimeout`**, but use different request domains.

#### CreateRetryMaxAttempts / CreateRetryBackoff

Configures retries for the HTTP creation phase of `CreateAvatarSession`. **No retry by default** (creation starts a billable task, and blind retries create duplicate tasks). Retries reuse the same `RequestID`.

```go
client, err := avatarkit.NewClient(avatarkit.ClientOptions{
	Region:                 avatarkit.RegionCN,
	SDKAppID:               envUint32("TRTC_SDK_APP_ID"),
	SecretKey:              os.Getenv("TRTC_SDK_SECRET_KEY"),
	CreateRetryMaxAttempts: 3,
	CreateRetryBackoff:     []time.Duration{0, 500 * time.Millisecond, time.Second},
})
```

**Retries happen only for the following error codes**: `RequestLimitExceeded`, `InternalError`. No other error codes (`MissingParameter`, `InvalidParameter`, `OperationDenied`, `ResourceNotFound`, etc.) are ever retried.

#### Logger

Passing `nil` (the zero value) falls back to `slog.Default()`. The SDK guarantees that sensitive strings such as secrets, `UserSig`, and `Authorization` never appear in logs; `TaskId` is not sensitive and may appear in logs.

### GetSessionManager

Obtains the **task information query** facade. At the same level as `CreateAvatarSession`, stateless, reusable over the long term, concurrency-safe, and does not start background goroutines.

```go
func (c *Client) GetSessionManager() (*SessionManager, error)
```

On failure it returns `*Error{Code: CodeInvalidRequest}` (either `TencentCloudSecretID` or `TencentCloudSecretKey` is missing) and sends no request. See [Session Management (SessionManager)](#session-management-sessionmanager).

### GetResManager

Obtains the **resource management** facade. At the same level as `CreateAvatarSession` and `GetSessionManager`, stateless, reusable over the long term, concurrency-safe, and does not start background goroutines.

```go
func (c *Client) GetResManager() (*ResManager, error)
```

On failure it returns `*Error{Code: CodeInvalidRequest}` (missing credentials) and sends no request. See [Resource Management (ResManager)](#resource-management-resmanager).

```go
client, err := avatarkit.NewClient(avatarkit.ClientOptions{
	SDKAppID:              1400000000,
	SecretKey:             os.Getenv("TRTC_SDK_SECRET_KEY"),
	TencentCloudSecretID:  os.Getenv("TENCENTCLOUD_SECRET_ID"),
	TencentCloudSecretKey: os.Getenv("TENCENTCLOUD_SECRET_KEY"),
})
if err != nil {
	return err
}
sessionMgr, err := client.GetSessionManager()
if err != nil {
	return err
}
resMgr, err := client.GetResManager()
if err != nil {
	return err
}
```

---

## Creating a Session


### CreateAvatarSession

Creates a Real-Time Avatar component task and returns a `*Session` in `StateConnecting`. Before creating a task on behalf of an APP, your backend should authenticate the caller and confirm that they are allowed to use the requested user identity and resources.

Stream setup runs asynchronously in the background on the server; before returning, the SDK has already started its internal polling goroutine (supervisor), so the caller does not need — and should not attempt — to write its own polling loop. Creation means start.

```go
func (c *Client) CreateAvatarSession(ctx context.Context, opts SessionOptions) (*Session, error)
```

#### Parameters

| Field | Type | Required | Description |
| ------ | ----------------- | ---- | ------------ |
| `ctx` | `context.Context` | Yes | Controls this HTTP request |
| `opts` | `SessionOptions` | Yes | Business parameters; see below |

The `SessionOptions` structure:

```go
type SessionOptions struct {
	UserID     string
	Model      Model
	Avatar     AvatarSpec
	TTSConfig  TTSConfig
	MediaConfig MediaConfig
	LLMConfig  *LLMConfig
	VAD        *VADConfig
	Recording  bool
	Moderation Moderation
	RequestID  string
}
```

| Field | Type | Required | Default / Description |
| ------------- | ------------- | ---- | --------------------------------------------------------------------------------------- |
| `UserID` | `string` | No | A business-side user identifier used to sign `UserSig`. When empty, the SDK automatically fills in the fixed placeholder `__avatar_sign_user__` (used only as the signing identifier; no business impact) |
| `Model` | `Model` | No | Backend model. `""` means the server default `avatar_vu_v1`; see [Model](#model) |
| `Avatar` | `AvatarSpec` | Yes | Real-Time Avatar appearance and persona; see [AvatarSpec](#avatarspec) |
| `TTSConfig` | `TTSConfig` | Yes | Speech model and voice; see [TTSConfig](#ttsconfig) |
| `MediaConfig` | `MediaConfig` | No | Media parameters; see [MediaConfig](#mediaconfig) |
| `LLMConfig` | `*LLMConfig` | No | Large-model configuration. `nil` means the field is not sent, leaving it to the server default |
| `VAD` | `*VADConfig` | No | End-of-speech / turn-taking parameters. `nil` means the field is not sent, leaving it to the server default |
| `Recording` | `bool` | No | Whether to enable recording; defaults to `false` |
| `Moderation` | `Moderation` | No | Content moderation mode. Defaults to `""` (the server default policy) |
| `RequestID` | `string` | No | Idempotency identifier. Generated automatically when empty; the same value is reused for retries in the creation phase |

Local validation rules for each nested structure:

| Field | Required | Local Validation |
| --------------------------------------------------- | --- | --------------------------------------------------------------------------------------- |
| `Avatar.Persona` | Yes | Non-empty, ≤ 5000 UTF-8 characters |
| `Avatar.AvatarResourceName` / `Avatar.ImageUrl` | Exactly one | Providing both or neither → `CodeInvalidRequest`, no request sent |
| `Avatar.ImageUrl` | — | Must start with `http://` or `https://`, otherwise `CodeInvalidRequest`. **Prefer `AvatarResourceName`** |
| `TTSConfig.Model` | Yes | Can only be `TTSModelQwenOmni`(0) / `TTSModelDoubao`(1) |
| `TTSConfig.VoiceResourceName` / `TTSConfig.VoiceId` | Exactly one | Providing both or neither → `CodeInvalidRequest`, no request sent |
| `TTSConfig.WelcomeMessage` | No | ≤ 200 UTF-8 characters |
| `MediaConfig.Resolution` | No | `""` / `720p` / `1080p` / `2k` |
| `MediaConfig.CallMode` | No | `""` (= video) / `video` / `audio` |
| `LLMConfig.Temperature` | No | `[0.0, 2.0)` (validated only when `LLMConfig != nil`) |
| `LLMConfig.MaxTokens` | No | `[1, 65536]` (validated only when `LLMConfig != nil`) |
| `VAD.Mode` | No | Can only be `VADModeFilter`(0) / `VADModeInterrupt`(1) (validated only when `VAD != nil`) |
| `VAD.Threshold` | No | `[0, 1.0]`. Takes effect on the server only when `Mode=0`, but the SDK does not skip range validation for `Mode=1` |
| `VAD.AudioFinishDelayMs` | No | `[200, 6000]` |
| `VAD.ProactiveChatDelayMs` | No | `0` or `[500, 30000]` |
| `Recording` | No | No additional validation |
| `Moderation` | No | `""` / `strict` / `disabled` |

#### Return Values

| Type | Description |
| ---------- | ------------------------------------------------- |
| `*Session` | In `StateConnecting`: the task has been created, the server is setting up the stream asynchronously, and the SDK has started internal polling |
| `error` | On failure, an `*Error` with `Phase` set to `"create"` |

#### Failure Conditions

| Condition | Result |
| -------------------------------------------------------------- | ------------------------------------------------------ |
| `Avatar.Persona` is empty or exceeds 5000 UTF-8 characters | `*Error{Code: CodeInvalidRequest}`, no request sent |
| Both or neither of `Avatar.AvatarResourceName` and `Avatar.ImageUrl` are provided | `*Error{Code: CodeInvalidRequest}`, no request sent |
| `Avatar.ImageUrl` does not start with `http://` / `https://` | `*Error{Code: CodeInvalidRequest}`, no request sent |
| `TTSConfig.Model` is neither `0` nor `1` | `*Error{Code: CodeInvalidRequest}`, no request sent |
| Both or neither of `TTSConfig.VoiceResourceName` and `TTSConfig.VoiceId` are provided | `*Error{Code: CodeInvalidRequest}`, no request sent |
| `WelcomeMessage` / `Resolution` / `CallMode` / `Moderation` are invalid | `*Error{Code: CodeInvalidRequest}`, no request sent |
| A field in `LLMConfig` / `VAD` is out of range | `*Error{Code: CodeInvalidRequest}`, no request sent |
| Signature generation fails | `*Error{Code: CodeSigGenerateFailed, Phase: "create"}` |
| The server returns a business error (HTTP is still 200) | `*Error` whose `Code` is the server error code |

```go
session, err := client.CreateAvatarSession(ctx, avatarkit.SessionOptions{
	Avatar: avatarkit.AvatarSpec{
		Persona:            "You are a Real-Time Avatar assistant",
		AvatarResourceName: "res_avatar_001",
	},
	TTSConfig: avatarkit.TTSConfig{
		Model:             avatarkit.TTSModelDoubao,
		VoiceResourceName: "res_voice_001",
	},
})
if err != nil {
	var e *avatarkit.Error
	if errors.As(err, &e) && e.Code == avatarkit.CodeInvalidParameter {
		// Server-side parameter error
	}
	return err
}
defer session.Close(context.Background())
```

> **HTTP always returns 200**: success or failure depends only on the `Error` field in the response body; a non-nil `error` means failure. The SDK has already unpacked it, so you do not need to check the status code.
>
> The `CreateAvatarEffect` response **contains no room-entry information**; join credentials can only be obtained through `EventStateChanged` (first `StateLive`) or `LiveInfo()`.

---

### AvatarSpec

The Real-Time Avatar appearance and persona.

```go
type AvatarSpec struct {
	Persona            string
	AvatarResourceName string
	ImageUrl           string
}
```

| Field | Type | Required | Description |
| -------------------- | -------- | ---- | ------------------------------------------------------------------------------------------------------ |
| `Persona` | `string` | Yes | Persona prompt (character personality/tone, etc.), non-empty, ≤ 5000 UTF-8 characters |
| `AvatarResourceName` | `string` | Conditionally | The **Real-Time Avatar resource name** in the resource library. **Exactly one of** `ImageUrl` and this field. **Recommended**, with lower activation latency |
| `ImageUrl` | `string` | Conditionally | Custom appearance image URL, only `http(s)://` supported. **Exactly one of** `AvatarResourceName` and this field. Triggers **synchronous content moderation** on the server, resulting in higher activation latency; moderation being unavailable or failing may cause the request/task to fail |

```go
// Use a Real-Time Avatar resource from the resource library (recommended)
avatarkit.AvatarSpec{Persona: "You are a Real-Time Avatar assistant", AvatarResourceName: "<avatar-resource-name>"}

// Use a custom image (triggers synchronous moderation)
avatarkit.AvatarSpec{Persona: "You are a Real-Time Avatar assistant", ImageUrl: "https://example.com/avatar.png"}
```

---

### Model

Backend model.

```go
type Model string

const (
	ModelDefault    Model = ""              // Server default
	ModelAvatarVUV1 Model = "avatar_vu_v1"
	ModelAvatarVUV2 Model = "avatar_vu_v2"
)
```

| Constant | Value | Description |
| ----------------- | ---------------- | ------------ |
| `ModelDefault` | `""` | Unset; uses the server default |
| `ModelAvatarVUV1` | `"avatar_vu_v1"` | avatar_vu_v1 |
| `ModelAvatarVUV2` | `"avatar_vu_v2"` | avatar_vu_v2 |

---

### TTSModel

Speech model. **Cannot be changed after creation** (`Update` does not support changing `Model` or `WelcomeMessage`).

```go
type TTSModel int

const (
	TTSModelQwenOmni TTSModel = 0 // qwen_omni
	TTSModelDoubao   TTSModel = 1 // doubao
)
```

Support for text commands differs by model:

| Command | `Model=0` (qwen_omni) | `Model=1` (doubao) |
| -------------------------------- | :------------------: | :---------------: |
| `Ask` (`TextQuery`) | Supported | Not supported |
| `Speak` (`TextControl` + `voice`) | Not supported | Supported |
| `Action` (`TextControl` + `act`) | Supported | Supported |

> The protocol itself **does not block unsupported combinations before sending** (the API still returns success, but nothing actually takes effect). This SDK intercepts unsupported `Speak` / `Ask` combinations locally and returns `CodeUnsupportedOperation`; see [Speak](#speak) and [Ask](#ask). `Action` / `Transition` / `Update` are not subject to this model constraint.

---

### TTSConfig

Speech model and voice.

```go
type TTSConfig struct {
	Model             TTSModel
	VoiceResourceName string
	VoiceId           string
	WelcomeMessage    string
}
```

| Field | Type | Required | Description |
| ------------------- | ---------- | ---- | -------------------------------------------- |
| `Model` | `TTSModel` | Yes | Speech model: `0` = qwen_omni / `1` = doubao. Cannot be changed after creation |
| `VoiceResourceName` | `string` | Conditionally | The **voice resource name** in the resource library. **Exactly one of** `VoiceId` and this field; recommended |
| `VoiceId` | `string` | Conditionally | Name of a **platform public preset voice**. **Exactly one of** `VoiceResourceName` and this field |
| `WelcomeMessage` | `string` | No | Real-Time Avatar opening line command, ≤ 200 UTF-8 characters. Cannot be changed after creation |

---

### MediaConfig

Media parameters.

```go
type MediaConfig struct {
	Resolution Resolution
	CallMode   CallMode
}
```

#### Resolution

Output resolution. All lowercase.

```go
type Resolution string

const (
	ResolutionDefault Resolution = ""      // Omit the field; the server treats it as 720p
	Resolution720P    Resolution = "720p"
	Resolution1080P   Resolution = "1080p"
	Resolution2K      Resolution = "2k"
)
```

| Constant | Value | Description |
| ------------------- | --------- | ------------------ |
| `ResolutionDefault` | `""` | Unset; uses the server default `720p` |
| `Resolution720P` | `"720p"` | 720p |
| `Resolution1080P` | `"1080p"` | 1080p |
| `Resolution2K` | `"2k"` | 2K |

#### CallMode

Session form.

```go
type CallMode string

const (
	CallModeDefault CallMode = ""      // The server treats it as video
	CallModeVideo   CallMode = "video" // Real-Time Avatar on screen + voice
	CallModeAudio   CallMode = "audio" // Voice only, no video track
)
```

| Constant | Value | Description |
| ----------------- | --------- | ---------------------------- |
| `CallModeDefault` | `""` | Unset; the server treats it as `video` |
| `CallModeVideo` | `"video"` | Real-Time Avatar on screen + voice; the client subscribes to the RTC audio/video stream |
| `CallModeAudio` | `"audio"` | Voice only, no video track; the client subscribes to the audio stream only |

---

### LLMConfig

Large-model parameters. **Held as a pointer in `SessionOptions` (`*LLMConfig`)**.

```go
type LLMConfig struct {
	Temperature float64
	MaxTokens   int
}
```

| Field | Type | Required | Description |
| ------------- | --------- | ---- | ---------------------------------------- |
| `Temperature` | `float64` | No | Sampling temperature `[0.0, 2.0)`, server default `0.7` |
| `MaxTokens` | `int` | No | Maximum tokens for a single reply `[1, 65536]`, server default `1024` |

> **Why a pointer**: `Temperature=0` is a valid explicit input (fully deterministic output) and cannot be distinguished from "unset" by the zero value. `nil` means the object is not sent and the server default applies; when non-`nil`, the inner fields are sent as-is and the SDK does not guess at zero values.

---

### VADMode

The strategy for determining end-of-speech / interruption.

```go
type VADMode int

const (
	VADModeFilter    VADMode = 0 // Default: filters backchanneling/background noise so backchannel sounds do not cause false interruptions
	VADModeInterrupt VADMode = 1 // The user speaking interrupts the current response
)
```

### VADConfig

End-of-speech and turn-taking parameters. **Held as a pointer in `SessionOptions` (`*VADConfig`)**.

```go
type VADConfig struct {
	Mode                 VADMode
	Threshold            float64
	AudioFinishDelayMs   int
	ProactiveChatDelayMs int
}
```

| Field | Type | Required | Description |
| ---------------------- | --------- | ---- | --------------------------------------------------------------- |
| `Mode` | `VADMode` | No | Turn-taking mode, default `0` (filters backchanneling and background noise so backchannel sounds do not cause false interruptions); `1` = the user speaking interrupts the current response |
| `Threshold` | `float64` | No | Strength of filtering interjections and noise `[0, 1.0]`, server default `0.5`; **effective only when `Mode=0`** |
| `AudioFinishDelayMs` | `int` | No | How long silence after speech ends triggers a response, in milliseconds `[200, 6000]`, server default `400`; **effective only when `Mode=0`** |
| `ProactiveChatDelayMs` | `int` | No | How long after the user goes silent the avatar proactively starts a conversation, in milliseconds; `0` means no proactive conversation (the default, matching the zero value), otherwise `[500, 30000]` |

> **Why a pointer**: once a non-`nil` `VADConfig` is provided, an unassigned `Threshold` is sent as the Go zero value `0.0` (the strictest filtering strength), not the protocol default `0.5`. The SDK only validates ranges and does not guess whether the caller "forgot to fill it in"; `nil` means the whole block is left to the server defaults.

---

### Moderation

Content moderation mode.

```go
type Moderation string

const (
	ModerationDefault  Moderation = ""         // Server default policy
	ModerationStrict   Moderation = "strict"   // Strict moderation
	ModerationDisabled Moderation = "disabled" // Moderation disabled
)
```

| Constant | Value | Description |
| -------------------- | ------------ | --------- |
| `ModerationDefault` | `""` | Uses the server default policy |
| `ModerationStrict` | `"strict"` | Strict moderation |
| `ModerationDisabled` | `"disabled"` | Moderation disabled |

---

## Session Methods

`Session` represents one Real-Time Avatar component session (one server-side task). It is constructed by `CreateAvatarSession` (`StateConnecting`), and its internal supervisor automatically polls for stream setup and, after entering `StateLive`, automatically sends keep-alives. **It can only be accessed through methods; constructing a literal directly is not possible.**

The control command methods (`Update` / `Transition` / `ResetPose` / `Interrupt` / `Speak` / `Action` / `Ask`) are **available only in `StateLive`**; in other states they return an error locally without sending a request.

### State

Returns the current local state, read atomically, non-blocking, **without sending an HTTP request**.

```go
func (s *Session) State() State
```

> Event registration has a race: after `CreateAvatarSession` returns, the SDK has already started background polling, so if polling finishes quickly, a late `On` registration may miss the first state transition. If you only need to "wait until commands can be sent", use [`WaitLive`](#waitlive) directly, with no need to align anything yourself; if you need to respond at the instant of joining the room, call `State()` / `LiveInfo()` once after registering `On` to align with the current state.

### WaitLive

Blocks until the session enters `StateLive`, then returns the room-entry information (the same data as `LiveInfo()`). **No registration race**: if the session is already live, it returns immediately.

```go
func (s *Session) WaitLive(ctx context.Context) (*LiveInfo, error)
```

| Return | Meaning |
| ---------------- | ---------------------------------------- |
| `info, nil` | Already live |
| `nil, ctx.Err()` | The caller's `ctx` ended first (the session is unaffected; you can keep waiting or `Close`) |
| `nil, *Error` | The session entered a terminal state before going live (stream setup failed / polling timed out / closed); the terminal reason |

```go
info, err := session.WaitLive(ctx)
if err != nil {
	return err
}
deliverToApp(info.RTC)
```

### LiveInfo

Returns the room-entry information; `nil` in `StateConnecting` or on terminal failure. This is the same data read from `Event.LiveInfo` (written on first entering `StateLive`, read-only afterwards), **without sending an HTTP request**.

```go
func (s *Session) LiveInfo() *LiveInfo
```

### TaskID

Returns the protocol `TaskId`. It is not sensitive, may appear in logs, and **does not send an HTTP request**.

```go
func (s *Session) TaskID() string
```

> The SDK **does not expose** a method to actively call `DescribeAvatarEffect`: during stream setup, polling is owned exclusively by the internal supervisor; after entering `StateLive`, it switches to `KeepAliveAvatarEffect` for keep-alive and liveness detection.

---

### Update

Hot-updates the session configuration, **or** adds/applies reference images, **or** clears all reference images.

```go
func (s *Session) Update(ctx context.Context, opts UpdateOptions) error
```

**Available states**: `StateLive`.

#### Parameters

| Field | Type | Required | Description |
| ------ | ----------------- | ---- | ------------ |
| `ctx` | `context.Context` | Yes | Controls this HTTP request |
| `opts` | `UpdateOptions` | Yes | Update content; see below |

```go
type UpdateOptions struct {
	Persona              string
	VoiceResourceName    string
	VoiceId              string
	LLMConfig            *LLMConfig
	ReferenceImages      []ReferenceImage
	ClearReferenceImages bool
}
```

| Field | Type | Description |
| ---------------------- | ------------------ | --------------------------------------------------------------------- |
| `Persona` | `string` | Group A (`UpdateSession`). Optional; `""` = no update; when non-empty, ≤ 5000 UTF-8 characters. **Takes effect after the current playback ends** |
| `VoiceResourceName` | `string` | Group A (`UpdateSession`). Exactly one of `VoiceId` and this field; both empty = do not update the voice |
| `VoiceId` | `string` | Group A (`UpdateSession`). Exactly one of `VoiceResourceName` and this field |
| `LLMConfig` | `*LLMConfig` | Group A (`UpdateSession`). `nil` = no update; takes effect on the next turn |
| `ReferenceImages` | `[]ReferenceImage` | Group B (`ReferenceImageOperation`, `Operation="apply"`). 1–3 reference images |
| `ClearReferenceImages` | `bool` | Group C (`ReferenceImageOperation`, `Operation="clear"`). `true` clears all reference images |

#### The Three Mutually Exclusive Groups

The fields of `UpdateOptions` are divided into three groups; **exactly one group must be provided**, otherwise `CodeInvalidRequest` is returned locally and no request is sent:

| Group | Fields | Corresponding protocol command |
| --- | ------------------------------------------------------------------ | ---------------------------------------------------------- |
| Group A | At least one non-zero value among `Persona` / `VoiceResourceName` / `VoiceId` / `LLMConfig` | `UpdateSession` |
| Group B | `ReferenceImages` non-empty (1–3 images) | `ReferenceImageOperation{Operation:"apply"}` |
| Group C | `ClearReferenceImages=true` | `ReferenceImageOperation{Operation:"clear", RefImages:[]}` |

- None of the three groups provided → blocked;
- Any two groups provided at the same time (e.g. `Persona` and `ReferenceImages`) → blocked; the caller needs to split this into two `Update` calls;
- Within Group A, if either `VoiceResourceName` or `VoiceId` is non-empty, exactly one must be non-empty, otherwise blocked;
- Group C clears everything (the protocol does not support targeted deletion); providing it together with `ReferenceImages` is blocked by the rule above.

#### Field Validation

- Group A: when `Persona` is non-empty, ≤ 5000 UTF-8 characters; when `LLMConfig` is non-`nil`, `Temperature ∈ [0.0, 2.0)` and `MaxTokens ∈ [1, 65536]`.
- Group B: `1 <= len(ReferenceImages) <= 3`; for each reference image see [ReferenceImage](#referenceimage);
- Group C: the request body sent is `Operation="clear"` with `RefImages=[]`.

#### Return Value

`error`:

- `nil` means the server accepted the request and returned `Status=on_live`; it **does not mean the update / reference image rendering has finished** (from the protocol: `ReferenceImageOperation` returns only the acceptance result and does not wait synchronously for the final rendering result);
- `*Error` with `Phase` set to `"modify"`.

```go
// Group A: hot-update persona / voice / large-model parameters
err := session.Update(ctx, avatarkit.UpdateOptions{
	Persona: "Keep answers focused on real-time audio/video scenarios; give the conclusion first, then the details",
	LLMConfig: &avatarkit.LLMConfig{
		Temperature: 0.7,
		MaxTokens:   1024,
	},
})

// Group B: add/apply reference images
err = session.Update(ctx, avatarkit.UpdateOptions{
	ReferenceImages: []avatarkit.ReferenceImage{
		{ResourceName: "<image-resource-name>", ImageId: "cup-1", SceneType: avatarkit.SceneTypeHandheld, Description: "Have the Real-Time Avatar hold a cobalt-blue ceramic cup"},
		{ImageUrl: "https://example.com/jacket.png", ImageId: "jacket-1", SceneType: avatarkit.SceneTypeOutfit},
	},
})

// Group C: clear all reference images
err = session.Update(ctx, avatarkit.UpdateOptions{ClearReferenceImages: true})
```

---

### ReferenceImage

A reference image entry, used by `UpdateOptions.ReferenceImages`.

```go
type ReferenceImage struct {
	ResourceName string
	ImageUrl     string
	ImageId      string
	SceneType    SceneType
	Description  string
}
```

| Field | Type | Required | Description |
| -------------- | ----------- | ---- | ----------------------------------------------------------------- |
| `ResourceName` | `string` | Conditionally | The image resource name in the resource library. **Exactly one of** `ImageUrl` and this field; recommended |
| `ImageUrl` | `string` | Conditionally | Reference image link; the protocol requires an accessible `http(s)://` URL. **Exactly one of** `ResourceName` and this field; triggers synchronous moderation |
| `ImageId` | `string` | Yes | Stable identifier of the reference image, 1–64 characters, **must be unique within a single call** |
| `SceneType` | `SceneType` | Yes | Scene type, one of three enum values |
| `Description` | `string` | No | Natural-language description of the reference image; may be empty, ≤ 1000 UTF-8 characters |

### SceneType

The application scenario of a reference image.

```go
type SceneType string

const (
	SceneTypeHandheld   SceneType = "handheld"   // Handheld object
	SceneTypeOutfit     SceneType = "outfit"     // Outfit change
	SceneTypeBackground SceneType = "background" // Background change
)
```

| Constant | Value | Description |
| --------------------- | -------------- | --- |
| `SceneTypeHandheld` | `"handheld"` | Handheld object |
| `SceneTypeOutfit` | `"outfit"` | Outfit change |
| `SceneTypeBackground` | `"background"` | Background change |

---

### Transition

Switches the Real-Time Avatar appearance, optionally specifying a transition video. **Returns only the acceptance result and does not wait synchronously for rendering to finish**.

```go
func (s *Session) Transition(ctx context.Context, opts TransitionOptions) error
```

**Available states**: `StateLive`.

#### Parameters

```go
type TransitionOptions struct {
	AvatarResourceName string
	ImageUrl           string
	VideoResourceNames []string
}
```

| Field | Type | Required | Description |
| -------------------- | ---------- | ---- | --------------------------------------------------------------------- |
| `AvatarResourceName` | `string` | Conditionally | The **Real-Time Avatar resource name** in the resource library. **Exactly one of** `ImageUrl` and this field; recommended |
| `ImageUrl` | `string` | Conditionally | Link to the target Real-Time Avatar appearance image, only `http(s)://` supported. **Exactly one of** `AvatarResourceName` and this field; triggers synchronous moderation |
| `VideoResourceNames` | `[]string` | No | Array of **transition video resource names** in the resource library, 0–5 items; more than 5 is rejected locally (`CodeInvalidRequest`) |

#### Return Value

`error`: `nil` only means the server accepted the request, **not that the appearance switch or transition video has been played/rendered**; on failure an `*Error` with `Phase` set to `"modify"`.

> **Automatic retry is discouraged**: switching the appearance is usually accompanied by a one-shot transition video, and a retry makes the audience see the transition effect played twice. Callers should judge for themselves before retrying.

```go
err := session.Transition(ctx, avatarkit.TransitionOptions{
	AvatarResourceName: "<another-avatar-resource-name>",
	VideoResourceNames: []string{"<transition-video-resource-name>"},
})
```

---

### ResetPose

Resets the Real-Time Avatar to its closed-mouth resting pose.

```go
func (s *Session) ResetPose(ctx context.Context) error
```

**Available states**: `StateLive`.

| Field | Type | Required | Description |
| ----- | ----------------- | ---- | ------ |
| `ctx` | `context.Context` | Yes | Controls this request |

`nil` only means the server accepted the request, **not that the reset has been performed**. Repeated calls have no side effects, so the caller may safely retry (the SDK has no built-in automatic retry).

---

### Interrupt

Interrupts the Real-Time Avatar's current output.

```go
func (s *Session) Interrupt(ctx context.Context) error
```

**Available states**: `StateLive`.

| Field | Type | Required | Description |
| ----- | ----------------- | ---- | ------ |
| `ctx` | `context.Context` | Yes | Controls this request |

`nil` only means the server accepted the request, **not that the output has stopped**. Repeated calls have no side effects, so the caller may safely retry (the SDK has no built-in automatic retry).

```go
if err := session.Interrupt(ctx); err != nil {
	log.Printf("interrupt not accepted: %v", err)
}
```

---

### Speak

Directly speaks the specified text, **without going through the large model or entering the conversation context**.

```go
func (s *Session) Speak(ctx context.Context, text string) error
```

**Available states**: `StateLive`. **Available only when `TTSConfig.Model == TTSModelDoubao`**.

#### Parameters

| Field | Type | Required | Description |
| ------ | ----------------- | ---- | -------------------------- |
| `ctx` | `context.Context` | Yes | Controls this request |
| `text` | `string` | Yes | Text to speak, non-empty, ≤ 1000 UTF-8 characters |

#### Local Validation and Failure Conditions

| Condition | Result |
| ----------------------------------- | -------------------------------------------------------------------------------- |
| `TTSConfig.Model != TTSModelDoubao` | `*Error{Code: CodeUnsupportedOperation, Phase: "modify", Retry: DispFatal}`, no request sent |
| `text` is empty or exceeds 1000 UTF-8 characters | `*Error{Code: CodeInvalidRequest}`, no request sent |
| Current state is not `StateLive` | Local error, no request sent |

> **Why local interception**: the protocol does not intercept unsupported model combinations; the API still returns success but nothing takes effect (a silent failure). The SDK records the immutable `TTSConfig.Model` at creation, so it fails fast here and avoids the cost of debugging "why isn't the Real-Time Avatar speaking" in production with no error signal at all.

`nil` only means the server accepted the request. **Automatic retry is forbidden**: retrying makes the Real-Time Avatar say the same sentence twice.

---

### Action

Directly triggers a natural-language description of an action, **without going through the large model**.

```go
func (s *Session) Action(ctx context.Context, text string) error
```

**Available states**: `StateLive`. Both `TTSConfig.Model` values are supported; no local model interception is performed.

#### Parameters

| Field | Type | Required | Description |
| ------ | ----------------- | ---- | ----------------------------- |
| `ctx` | `context.Context` | Yes | Controls this request |
| `text` | `string` | Yes | Natural-language description of the action, non-empty, ≤ 1000 UTF-8 characters |

If `text` is empty or exceeds 1000 UTF-8 characters, `CodeInvalidRequest` is returned locally and no request is sent.

`nil` only means the server accepted the request. **Automatic retry is forbidden**: retrying makes the Real-Time Avatar perform the same action twice.

```go
if err := session.Action(ctx, "wave"); err != nil {
	log.Printf("action not accepted: %v", err)
}
```

---

### Ask

Passes the user's text to the large model for an answer. The reply **always produces voice**; `withAction` controls whether an action is triggered at the same time.

```go
func (s *Session) Ask(ctx context.Context, text string, withAction bool) error
```

**Available states**: `StateLive`. **Available only when `TTSConfig.Model == TTSModelQwenOmni`**.

#### Parameters

| Field | Type | Required | Description |
| ------------ | ----------------- | ---- | ---------------------------------------------------------------- |
| `ctx` | `context.Context` | Yes | Controls this request |
| `text` | `string` | Yes | User input text, non-empty, ≤ 1000 UTF-8 characters |
| `withAction` | `bool` | Yes | `false` → `Outputs=["voice"]`; `true` → `Outputs=["voice","act"]` |

#### Local Validation and Failure Conditions

| Condition | Result |
| ------------------------------------- | -------------------------------------------------------------------------------- |
| `TTSConfig.Model != TTSModelQwenOmni` | `*Error{Code: CodeUnsupportedOperation, Phase: "modify", Retry: DispFatal}`, no request sent |
| `text` is empty or exceeds 1000 UTF-8 characters | `*Error{Code: CodeInvalidRequest}`, no request sent |
| Current state is not `StateLive` | Local error, no request sent |

`nil` only means the server accepted the request. **Automatic retry is forbidden**: retrying makes the Real-Time Avatar ask the model the same question twice.

```go
err := session.Ask(ctx, "Which platforms does TRTC support", true)
```

---

### Close

Ends the task. **The only closing interface**, idempotent and safe to call repeatedly.

```go
func (s *Session) Close(ctx context.Context) error
```

**Available states**: any.

#### Behavior (path chosen automatically based on the current state)

| Current state | Behavior |
| ------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------- |
| `StateConnecting` / `StateLive` | Stop the internal supervisor → send `DeleteAvatarEffect` → if the server returns success or `ResourceNotFound` (task no longer exists / already reclaimed, an expected outcome), transition to `StateEnded`; other errors **do not change the local state** and are returned as-is for the caller to retry |
| A close call is already in progress | Wait for it to finish; if this call's `ctx` ends first, this call returns `ctx.Err()` early without aborting the in-progress call |
| `StateEnded` / `StateFailed` | Return `nil` immediately, no request sent |

Calling `Close` stops the internal polling/keep-alive goroutine; after `DeleteAvatarEffect` succeeds, the server ends the session and releases resources, **stopping billing immediately**.

> **When `Close` fails the task may still be running remotely**: for example, a pure network error means `DeleteAvatarEffect` was never delivered, and the SDK has already stopped local keep-alives. If the caller does not retry `Close`, the server reclaims the task on its own once the keep-alive threshold is exhausted, but **billing continues until it is reclaimed**. Retry `Close` on errors other than `ResourceNotFound`.

```go
closeCtx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
defer cancel()
if err := session.Close(closeCtx); err != nil {
	log.Printf("close: %v", err)
}
```

---

### On

Registers an event listener. Multiple handlers may be registered for the same event and are invoked **serially** in registration order.

```go
func (s *Session) On(event EventType, handler EventHandler)
```

#### Parameters

| Field | Type | Required | Description |
| --------- | -------------- | ---- | --------------------------------------------- |
| `event` | `EventType` | Yes | See [Event Types](#event-types) |
| `handler` | `EventHandler` | Yes | `func(Event)`; see [EventHandler](#eventhandler) |

#### Conventions

| Item | Description |
| -------- | ----------------------------------------------------------------------------------------------------- |
| Recommended registration timing | **Immediately after `CreateAvatarSession` returns**. The SDK has already started polling after creation, and the first state transition may occur before registration; after registering, call `State()` / `LiveInfo()` once to align with the current state |
| Execution thread | Invoked **serially** by the SDK's independent dispatcher goroutine, holding no internal locks |
| Panic isolation | Each handler is recovered individually; it does not affect other handlers or interrupt the SDK |
| Unregistration | Not provided. A `Session` has a bounded lifecycle and handlers are released together with the `*Session` |
| Terminal states guaranteed | `StateEnded` / `StateFailed` events are **never dropped** |
| Warning drops | `EventWarning` **may be dropped** when the queue is congested; do not use it for critical logic |

---

## Events

### Event Types

```go
type EventType uint8

const (
	EventStateChanged EventType = iota // State transition; Event.Err is *Error in terminal states
	EventWarning                       // Non-fatal warning: transient keep-alive/polling failures, rate-limit backoff, etc.
)
```

| Constant | Trigger | Description |
| ------------------- | ------- | ------------------------------------------------------------- |
| `EventStateChanged` | Every state transition | `Event.Err` is non-nil in terminal states; `Event.LiveInfo` is non-nil on the first `StateLive` |
| `EventWarning` | A non-fatal problem occurs | Transient stream-setup polling / keep-alive failures, rate-limit backoff, etc.; **may be dropped** when the queue is congested, so do not use it for critical logic |

> There is no "connection" in the protocol, so these are the only two event types; there is no `EventReconnecting` / `EventReconnected`.

### Event

```go
type Event struct {
	Type     EventType
	State    State
	Err      error
	LiveInfo *LiveInfo
	TaskID   string
	Detail   string
	At       time.Time
}
```

| Field | Type | Description |
| ---------- | ----------- | ------------------------------------------ |
| `Type` | `EventType` | Event type |
| `State` | `State` | Valid only for `EventStateChanged` |
| `Err` | `error` | Terminal reason or non-fatal warning (`*Error`), otherwise `nil` |
| `LiveInfo` | `*LiveInfo` | **Non-nil only on first entering `StateLive`**; `nil` for other state changes |
| `TaskID` | `string` | Task ID |
| `Detail` | `string` | Supplementary server information or end reason |
| `At` | `time.Time` | Time the event was produced |

### EventHandler

```go
type EventHandler func(Event)
```

Handlers execute on the SDK's independent dispatcher goroutine; **do not perform long blocking operations inside them**. A panic in a handler is recovered, but you should not rely on this behavior.

```go
session.On(avatarkit.EventStateChanged, func(e avatarkit.Event) {
	switch e.State {
	case avatarkit.StateLive:
		if e.LiveInfo != nil && e.LiveInfo.RTC != nil {
			deliverToApp(e.LiveInfo.RTC) // Hosted RTC: deliver to the APP for joining the room
		}
	case avatarkit.StateEnded, avatarkit.StateFailed:
		log.Printf("session ended: %v taskID=%s", e.Err, e.TaskID)
	}
})

session.On(avatarkit.EventWarning, func(e avatarkit.Event) {
	log.Printf("warning: %v", e.Err)
})
```

---

## State Machine

### State

`State` is the SDK's local session lifecycle state.

```go
type State uint8

const (
	StateConnecting State = iota // Initial state after CreateAvatarSession succeeds; polling
	StateLive                    // on_live, commands can be sent
	StateEnded                   // Terminal state: normal end (including Close, remote expiry/reclaim)
	StateFailed                  // Terminal state: stream setup failed or consecutive keep-alive failures
)
```

| Constant | Description | Terminal |
| ----------------- | ------------------------------------------------------------------------------------------------------------------------------------ | ---- |
| `StateConnecting` | State returned by `CreateAvatarSession`; the server is setting up the stream and the SDK polls every 2s | No |
| `StateLive` | Live; `Update` / `Transition` / `ResetPose` / `Interrupt` / `Speak` / `Action` / `Ask` can be called; the SDK sends keep-alives every 5s | No |
| `StateEnded` | Session ended normally: `Close` succeeded, remote expiry/reclaim (keep-alive hits `ResourceNotFound`), or a direct `ended` during stream setup | Yes |
| `StateFailed` | Session ended abnormally: stream setup failed (`Describe` returns `failed`), stream-setup polling timed out (`CodePollTimeout`), or 3 consecutive keep-alive failures other than `ResourceNotFound` in `StateLive` (`CodeKeepAliveFailed`) | Yes |

### State Transitions

```mermaid
stateDiagram-v2
    [*] --> StateConnecting: CreateAvatarSession succeeds
    StateConnecting --> StateLive: Describe hits on_live (first time, event carries LiveInfo)
    StateConnecting --> StateFailed: Describe hits failed / 90s polling timeout
    StateConnecting --> StateEnded: Describe hits ended (rare) / Close(ctx)
    StateLive --> StateEnded: KeepAlive hits ResourceNotFound / Close(ctx) succeeds
    StateLive --> StateFailed: 3 consecutive keep-alive failures other than ResourceNotFound
    StateFailed --> [*]
    StateEnded --> [*]
```

| Transition | Trigger |
| --------------------- | ------------------------------------------------------------------------- |
| `[*] → Connecting` | `CreateAvatarSession` succeeds |
| `Connecting → Live` | `DescribeAvatarEffect` returns `Status=on_live` (first entry; the event carries `LiveInfo`) |
| `Connecting → Failed` | `DescribeAvatarEffect` returns `Status=failed`; or the 90s stream-setup polling timeout (`CodePollTimeout`) |
| `Connecting → Ended` | `DescribeAvatarEffect` returns `Status=ended` (rare: expiry before stream setup completes); or `Close(ctx)` succeeds |
| `Live → Ended` | Keep-alive returns `ResourceNotFound` (task no longer exists: normal end / expiry reclaim / deleted by other means); or `Close(ctx)` succeeds |
| `Live → Failed` | 3 consecutive keep-alive failures other than `ResourceNotFound` (`CodeKeepAliveFailed`) |
| `Ended` / `Failed` | Terminal; no further transitions |

> The protocol's `Status=failed` refers specifically to "stream setup failed" and only occurs during `StateConnecting`; in protocol semantics, after `StateLive` a task can only end as `ended`. However, if the SDK cannot get a definitive keep-alive response 3 times in a row during `StateLive` (non-`ResourceNotFound`), it also locally determines `StateFailed` (`CodeKeepAliveFailed`) to avoid pretending indefinitely that the session is still healthy.

### Do Not Mix Up Status, State, and ResourceStatus

| Type | Meaning | Values |
| ---------------- | ------------------------------------------------------------- | -------------------------------------------------------------- |
| `Status` | The **task status** delivered by the server, used by `SessionManager` return values (see [Status](#status)) | `connecting` / `on_live` / `ended` / `failed` |
| `State` | The SDK's local **session lifecycle state** | `StateConnecting` / `StateLive` / `StateEnded` / `StateFailed` |
| `ResourceStatus` | **Resource status**, used by `ResManager` return values | `Processing` / `Ready` / `Fail` / `DELETED` |

Both `Status` and `ResourceStatus` are case-sensitive, with different value ranges and purposes; they are deliberately not reused.

---

## Result Types

### LiveInfo

Session room-entry information. **Delivered via `Event.LiveInfo` on first entering `StateLive`, and also queryable via `Session.LiveInfo()`**.

```go
type LiveInfo struct {
	ExpireTime time.Time
	RTC        *RTCInfo
}
```

| Field | Type | Description |
| ------------ | ----------- | ---------------------------------------- |
| `ExpireTime` | `time.Time` | Task expiry time. Zero value when the server does not return it |
| `RTC` | `*RTCInfo` | Hosted RTC room-entry information. **This protocol always uses hosted RTC, so this field is never `nil`** |

> Although `RTC` is defined as a pointer type, this protocol has no bring-your-own RTC branch, so callers can assume it always has a value; the SDK's documentation and test assertions both guarantee this.

### RTCInfo

The APP uses `AppId`, `RoomId`, `UserId`, and `Token` to join the hosted RTC room. `TokenExpireAt` only indicates the expiry time and is not a join parameter.

```go
type RTCInfo struct {
	AppId         string
	RoomId        string
	UserId        string
	Token         string
	TokenExpireAt time.Time
}
```

| Field | Type | Description |
| --------------- | ----------- | ------------------------------------------ |
| `AppId` | `string` | RTC application ID (protocol field `AppId`) |
| `RoomId` | `string` | Room ID (protocol field `ChannelId`) |
| `UserId` | `string` | The user ID the client uses to join the room, not the user ID of the Real-Time Avatar stream |
| `Token` | `string` | Join credential matching `UserId` |
| `TokenExpireAt` | `time.Time` | Credential expiry time. The protocol field `TokenExpireAt` may be an empty string; in that case this is the zero value |

> The SDK maps the protocol JSON field `ChannelId` to the public field `RoomId`. **Do not log the RTC Token.**

---

## Session Management (SessionManager)

`SessionManager` provides 3 **read-only task information query** methods

| SDK Method | Description |
| --------------------- | -------------------- |
| `DescribeSession` | Query a single task's information by `TaskId` |
| `DescribeSessionList` | Query a paginated list of task information by time range and recording switch |
| `DescribeVideoRecord` | Query recording file information by `TaskId` |

### Status

The server task status verbatim, **case-sensitive**. `State` is the SDK's local session state machine and `ResourceStatus` is the resource status; the three are not mixed.

```go
type Status string

const (
	StatusConnecting Status = "connecting" // Setting up the stream
	StatusOnLive     Status = "on_live"    // Live, PLiveId has been written
	StatusEnded      Status = "ended"      // Terminal: ended
	StatusFailed     Status = "failed"     // Terminal: stream setup failed, never went live
)
```

| Constant | Value | Description |
| ------------------ | -------------- | -------------------- |
| `StatusConnecting` | `"connecting"` | Setting up the stream |
| `StatusOnLive` | `"on_live"` | Live |
| `StatusEnded` | `"ended"` | Terminal (corresponds to `StateEnded`) |
| `StatusFailed` | `"failed"` | Terminal (corresponds to `StateFailed`) |

`StatusEnded` / `StatusFailed` are terminal states; a direct `==` comparison with the constants is sufficient.

### SessionInfo

A single task's information and an element of `SessionListResult.List`.

```go
type SessionInfo struct {
	TaskID    string
	Type      string
	Model     Model
	StartTime time.Time
	Status    Status
	Recording bool
}
```

| Field | Type | Description |
| ----------- | ----------- | ------------------------------------- |
| `TaskID` | `string` | The protocol's `TaskId`, an opaque identifier |
| `Type` | `string` | Task type; always returned, may be an empty string (e.g. `realtime`) |
| `Model` | `Model` | Model name; always returned, may be an empty string |
| `StartTime` | `time.Time` | The protocol's `StartTime` (UNIX seconds) converted to UTC time, with second precision |
| `Status` | `Status` | Task status |
| `Recording` | `bool` | Whether recording is enabled |

### DescribeSession

Queries a single task's information by `TaskId`; read-only and does not modify the task.

```go
func (m *SessionManager) DescribeSession(ctx context.Context, taskID string) (*SessionInfo, error)
```

#### Parameters

| Field | Type | Required | Description |
| -------- | ----------------- | ---- | ----------------------------------------------- |
| `ctx` | `context.Context` | Yes | Controls this request |
| `taskID` | `string` | Yes | The protocol's `TaskId`. Non-empty, ≤ 255 characters, only `[0-9A-Za-z\-_+/=.]` allowed |

#### Return Value and Failure Conditions

| Condition | Result |
| ------------------------------- | ---------------------------------------------------------------- |
| `taskID` is empty, too long, or contains illegal characters | `*Error{Code: CodeInvalidRequest}`, no request sent |
| `TaskId` does not exist or does not match the current `SdkAppId` | `*Error{Code: CodeResourceNotFound}` (`task not found`); the protocol does not distinguish the two cases |
| Other server errors | `*Error` with `Phase` set to `"describeSession"` |

On success it returns `*SessionInfo`.

```go
info, err := sessionMgr.DescribeSession(ctx, session.TaskID())
if err != nil {
	var e *avatarkit.Error
	if errors.As(err, &e) && e.Code == avatarkit.CodeResourceNotFound {
		// Task does not exist or does not belong to the current SDKAppID
	}
	return err
}
if info.Status == avatarkit.StatusEnded || info.Status == avatarkit.StatusFailed {
	// Task has ended
}
```

### DescribeSessionList

Queries a paginated list of task information under the current `SdkAppId`.

```go
func (m *SessionManager) DescribeSessionList(ctx context.Context, opts SessionListOptions) (*SessionListResult, error)

type SessionListOptions struct {
	StartTimeFrom time.Time
	StartTimeTo   time.Time
	Recording     *bool
	Offset        uint32
	Limit         uint32
}

type SessionListResult struct {
	TotalCount uint32
	List       []SessionInfo
}
```

#### Parameters

| Field | Type | Required | Default / Description |
| --------------- | ----------- | ---- | --------------------------------------------------------------- |
| `StartTimeFrom` | `time.Time` | No | Lower bound of start time (inclusive). Zero value = do not send this side |
| `StartTimeTo` | `time.Time` | No | Upper bound of start time (inclusive). Zero value = do not send this side |
| `Recording` | `*bool` | No | `nil` = no filter; when non-`nil`, filters by value, and **`false` is still sent** (the pointer distinguishes "not sent" from "sent as false") |
| `Offset` | `uint32` | No | `0`–`10000`, zero value = 0 |
| `Limit` | `uint32` | No | `0` = server default `20`; if non-zero it must be `1`–`100` |

#### Local Validation

Returns `*Error{Code: CodeInvalidRequest}` with no request sent when:

- Both times are non-zero and `StartTimeTo < StartTimeFrom`, or the span exceeds 14 days; either non-zero value is earlier than 1970 (the span is not validated when only one side is provided);
- `Offset` / `Limit` are outside the ranges in the table above.

#### Return Value and Response Semantics

| Field | Description |
| ------------ | ------------------------------------------------------- |
| `TotalCount` | Total number of records satisfying the filter |
| `List` | Current page, sorted by `StartTime` descending and then by `TaskId` descending (sorted by the server; the SDK does not re-sort) |

- When neither time bound is sent, the server queries the **last 24 hours** by default; only data under the current `SdkAppId` is queried;
- When no data matches, a success is returned: `TotalCount=0`, `List` is an empty slice, and **no error** is returned;
- To determine whether there is a next page: `uint64(opts.Offset)+uint64(len(res.List)) < uint64(res.TotalCount)`;
- On failure an `*Error` with `Phase` set to `"describeSessionList"`.

```go
recording := true
res, err := sessionMgr.DescribeSessionList(ctx, avatarkit.SessionListOptions{
	StartTimeFrom: time.Now().Add(-24 * time.Hour),
	StartTimeTo:   time.Now(),
	Recording:     &recording,
	Limit:         20,
})
```

### DescribeVideoRecord

Queries a task's recording file information by `TaskId`.

```go
func (m *SessionManager) DescribeVideoRecord(ctx context.Context, taskID string) (*VideoRecord, error)

type VideoRecord struct {
	TaskID   string
	MediaURL string
	Detail   string
}
```

#### Parameters and Validation

| Field | Type | Required | Description |
| -------- | ----------------- | ---- | --------------------------------------------------- |
| `ctx` | `context.Context` | Yes | Controls this request |
| `taskID` | `string` | Yes | Same as `DescribeSession`: non-empty, ≤ 255, `[0-9A-Za-z\-_+/=.]` |

#### Return Value

| Field | Description |
| ---------- | ------------------------------------------------------- |
| `TaskID` | Task identifier |
| `MediaURL` | The protocol's `MediaUrl`, the recording file address; an empty string when there is no recording file |
| `Detail` | Recording file details; when there is no recording file, an explanatory text (e.g. `"record file not generated yet"`) |

**Three cases must be distinguished** (`Phase` is `"describeVideoRecord"`):

| Case | Return |
| ---------------------------------------------------------- | ------------------------------------------------------------------------------ |
| The task exists but has no recording file yet (not enabled or not generated) | **Success**: `MediaURL=""` and `Detail` is an explanatory text (e.g. `"record file not generated yet"`); not treated as an error |
| Task does not exist / `TaskId` does not match the current `SdkAppId` / `PLiveId` is empty (stream setup not yet complete) | `*Error{Code: CodeResourceNotFound}`; the protocol does not distinguish the reasons |
| Recording file query failed (downstream exception) | `*Error{Code: CodeFailedOperation}`, `Retry=DispBackoff`; can be retried later |

```go
rec, err := sessionMgr.DescribeVideoRecord(ctx, taskID)
if err != nil {
	return err
}
if rec.MediaURL != "" {
	// The recording file has been generated
}
```

> `SessionManager` does no caching, no automatic polling, and no result subscription; to track the state of in-process sessions, use the `Session` events and `State()`.

---

## Resource Management (ResManager)

`ResManager` provides creation, query, and deletion of resource-library resources.

### Resource Enums and Resource

```go
type ResourceStatus string

const (
	ResourceStatusProcessing ResourceStatus = "Processing" // Processing
	ResourceStatusReady      ResourceStatus = "Ready"      // Available
	ResourceStatusFail       ResourceStatus = "Fail"       // Processing failed, unavailable
	ResourceStatusDeleted    ResourceStatus = "DELETED"    // Deleted
)

type ResourceRequestType string

const (
	ResourceRequestTypeVoice  ResourceRequestType = "voice"  // Voice; MediaType can only be audio
	ResourceRequestTypeAvatar ResourceRequestType = "avatar" // Real-Time Avatar appearance; MediaType can only be image
	ResourceRequestTypeFile   ResourceRequestType = "file"   // Media file; image/audio/video all allowed
)

type ResourceMediaType string

const (
	ResourceTypeImage ResourceMediaType = "image"
	ResourceTypeAudio ResourceMediaType = "audio"
	ResourceTypeVideo ResourceMediaType = "video"
)

type Resource struct {
	ResourceName string
	RequestType  ResourceRequestType
	MediaType    ResourceMediaType
	Status       ResourceStatus
}
```

| Type | Values | Description |
| --------------------- | ------------------------------------------- | -------------------------------------------------- |
| `ResourceStatus` | `Processing` / `Ready` / `Fail` / `DELETED` | Resource status verbatim, **case-sensitive**, not mixed with `Status` (task status) or `State` (session state) |
| `ResourceRequestType` | `voice` / `avatar` / `file` | Resource type |
| `ResourceMediaType` | `image` / `audio` / `video` | Media type |


### CreateAvatarResource

Creates a **Real-Time Avatar appearance** resource; `imageURL` is the appearance image URL.

```go
func (m *ResManager) CreateAvatarResource(ctx context.Context, resourceName, imageURL string) (*ResourceResult, error)
```

```go
created, err := resMgr.CreateAvatarResource(
	ctx,
	"my-avatar-01", // Pass "" and the server generates one
	"https://example.com/avatar.png",
)
if err != nil {
	return err
}
_ = created.Status // Processing
```

### CreateVoiceResource

Creates a **voice / voiceprint** resource.

```go
func (m *ResManager) CreateVoiceResource(ctx context.Context, resourceName, audioURL string, ttsModel TTSModel, language string) (*ResourceResult, error)
```

| Parameter | Type | Required | Description |
| ---------- | ---------- | ------- | ------------------------------------------------------- |
| `ttsModel` | `TTSModel` | Yes (zero value allowed) | `0` = qwen_omni / `1` = doubao, reusing [TTSModel](#ttsmodel) |
| `language` | `string` | Yes (empty string allowed) | Language (e.g. `zh` / `en` / `ja` / `ko`), ≤ 16 characters |


```go
created, err := resMgr.CreateVoiceResource(
	ctx,
	"my-voice-01",
	"https://example.com/voice.wav",
	avatarkit.TTSModelDoubao,
	"zh",
)

// Do not pass AiEffectVoiceParams; the server uses the default configuration
created, err = resMgr.CreateVoiceResource(
	ctx,
	"my-voice-02",
	"https://example.com/voice2.wav",
	avatarkit.TTSModelQwenOmni,
	"",
)
```

### CreateFileResource

Creates a **media file** resource, which can be used to create transition video files.

```go
func (m *ResManager) CreateFileResource(ctx context.Context, resourceName, mediaURL string, mediaType ResourceMediaType) (*ResourceResult, error)
```

| Parameter | Type | Required | Description |
| ----------- | ------------------- | ---- | ----------------------------------------------------------------- |
| `mediaType` | `ResourceMediaType` | Yes | One of `image` / `audio` / `video`; invalid or zero value → `CodeInvalidRequest`, no request sent |


```go
created, err := resMgr.CreateFileResource(
	ctx,
	"my-transition-01",
	"https://example.com/transition.mp4",
	avatarkit.ResourceTypeVideo,
)
```

### DescribeResource

Queries a single resource by `ResourceName`.

```go
func (m *ResManager) DescribeResource(ctx context.Context, resourceName string) (*Resource, error)
```

#### Parameters and Local Validation

| Field | Type | Required | Description |
| -------------- | ----------------- | ---- | ---------------------------------------------------------- |
| `ctx` | `context.Context` | Yes | Controls this request |
| `resourceName` | `string` | Yes | Non-empty and must match `[A-Za-z0-9_-]{1,64}`; otherwise `CodeInvalidRequest`, no request sent |

#### Return Value and Failure Conditions

| Condition | Result |
| -------------------------- | --------------------------------------------------------------------- |
| Resource is `Processing` / `Ready` | `*Resource` |
| Resource does not exist, has been deleted, or is in status `Fail` | `*Error{Code: CodeResourceNotFound}`; the protocol does not distinguish; for `Fail`, `Message` contains a brief failure reason |
| Other server errors | `*Error` with `Phase` set to `"describeResource"` |

```go
info, err := resMgr.DescribeResource(ctx, "my-avatar-01")
if err != nil {
	var e *avatarkit.Error
	if errors.As(err, &e) && e.Code == avatarkit.CodeResourceNotFound {
		// Resource does not exist / has been deleted / processing failed and is unavailable
	}
	return err
}
switch info.Status {
case avatarkit.ResourceStatusReady:
	// Can be used in CreateAvatarSession / Transition, etc.
case avatarkit.ResourceStatusProcessing:
	// Query again later
}
```

### DescribeResourceList

Queries a paginated list of resources under the current `SdkAppId`.

```go
func (m *ResManager) DescribeResourceList(ctx context.Context, offset, limit uint32) (*ResourceListResult, error)

type ResourceListResult struct {
	Total uint32
	Items []Resource
}
```

#### Parameters and Local Validation

| Parameter | Type | Required | Description |
| -------- | ----------------- | ------- | -------------------------------- |
| `ctx` | `context.Context` | Yes | Controls this request |
| `offset` | `uint32` | Yes (0 allowed) | `0`–`5000`, `0` means the first page |
| `limit` | `uint32` | Yes (0 allowed) | `0` = server default `20`; if non-zero it must be `1`–`100` |

Out-of-range values return `*Error{Code: CodeInvalidRequest}` with no request sent. **The protocol does not support** filtering by status/type/media type, so the method offers no such parameters.

#### Return Value and Response Semantics

| Field | Description |
| ------- | ---------------------------------------------------------------------- |
| `Total` | Total number of resources under this `SdkAppId`; **excludes `DELETED`**, includes `Processing` / `Ready` / `Fail` |
| `Items` | Resources on the current page (protocol `AiEffectItems`), sorted by creation time descending, with no more than `limit` items |

- Resources with `Status=Fail` are **returned normally** and counted in `Total` (unlike `DescribeResource`, which returns `ResourceNotFound`);
- When there are no resources, a success is returned: `Total=0`, `Items` is an empty slice, and no error is returned;
- To determine whether there is a next page: `uint64(offset)+uint64(len(res.Items)) < uint64(res.Total)`;
- To view resources grouped by `RequestType`, filter `Items` locally and keep in mind that `Total` is the overall total;
- On failure an `*Error` with `Phase` set to `"describeResourceList"`.

```go
list, err := resMgr.DescribeResourceList(ctx, 0, 20)

// Passing 0 for limit means using the server default of 20
list, err = resMgr.DescribeResourceList(ctx, 0, 0)
```

### DeleteResource

Deletes a resource by `ResourceName`; **idempotent**.

```go
func (m *ResManager) DeleteResource(ctx context.Context, resourceName string) (*ResourceResult, error)
```

#### Parameters and Local Validation

| Field | Type | Required | Description |
| -------------- | ----------------- | ---- | ---------------------------------------------------------- |
| `ctx` | `context.Context` | Yes | Controls this request |
| `resourceName` | `string` | Yes | Non-empty and must match `[A-Za-z0-9_-]{1,64}`; otherwise `CodeInvalidRequest`, no request sent |

#### Return Value and Failure Conditions

| Condition | Result |
| ---------------------- | ---------------------------------------------------- |
| Deletion succeeded, or an already-deleted resource was deleted again | `*ResourceResult` with `Status` equal to `ResourceStatusDeleted` |
| The resource was never created under this `SdkAppId` | `*Error{Code: CodeResourceNotFound}` |
| Other server errors | `*Error` with `Phase` set to `"deleteResource"` |

After a successful deletion: the single-item query returns `ResourceNotFound`, and the list neither returns it nor counts it in `Total`; the same name can be reused for creation (while deletion processing is still in progress there may be a brief name conflict; just retry later).

```go
del, err := resMgr.DeleteResource(ctx, "my-avatar-01")
if err != nil {
	return err
}
_ = del.Status // DELETED
```

> **Connecting resource management to sessions**: the `ResourceName` obtained by creating with the three `CreateXxxResource` methods and querying until `Ready` can be passed directly to `AvatarSpec.AvatarResourceName`, `TTSConfig.VoiceResourceName`, `TransitionOptions.AvatarResourceName` / `VideoResourceNames`, and `ReferenceImage.ResourceName`. The SDK does not validate whether a resource is `Ready` before creating a session.

---

## Error Handling

### Error

All errors are uniformly `*Error`, which implements `Unwrap()` and can be consumed with `errors.As` / `errors.Is`.

```go
type Error struct {
	Code            Code
	Phase           string
	Message         string
	Detail          string
	Retry           Disposition
	TaskID          string
	ReqID           string
	ModerationLabel *ModerationLabel
}
```

| Field | Type | Description |
| ----------------- | ------------------ | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `Code` | `Code` | Protocol error code, or an SDK-defined code with the `sdk*` prefix |
| `Phase` | `string` | Failure phase, e.g. `create` / `connecting` / `modify` / `keepalive`; on the management plane: `describeSession` / `describeSessionList` / `describeVideoRecord` / `createAvatarResource` / `createVoiceResource` / `createFileResource` / `describeResource` / `describeResourceList` / `deleteResource` |
| `Message` | `string` | Error summary |
| `Detail` | `string` | Supplementary server information |
| `Retry` | `Disposition` | Disposition suggestion; see [Disposition](#disposition) |
| `TaskID` | `string` | Related task ID |
| `ReqID` | `string` | Related request ID |
| `ModerationLabel` | `*ModerationLabel` | Non-nil only when `Code=InvalidParameter` and `Message` matches the `label:N` pattern; see [ModerationLabel](#moderationlabel) |

Methods:

| Method | Signature | Description |
| ----------- | ---------------------------------- | -------------------- |
| `Error` | `func (e *Error) Error() string` | Implements `error` |
| `Unwrap` | `func (e *Error) Unwrap() error` | Returns the underlying cause |
| `Temporary` | `func (e *Error) Temporary() bool` | `Retry != DispFatal` |

```go
var e *avatarkit.Error
if errors.As(err, &e) {
	log.Printf("code=%s phase=%s taskID=%s retry=%v detail=%s",
		e.Code, e.Phase, e.TaskID, e.Retry, e.Detail)

	switch e.Retry {
	case avatarkit.DispFatal:
		// Parameter, permission, or local validation issue; do not retry
	case avatarkit.DispRetry:
		// Retry with the original parameters
	case avatarkit.DispRecreate:
		// Need to call CreateAvatarSession again
	case avatarkit.DispBackoff:
		// Retry after backoff
	}
}
```

### Code

```go
type Code string
```

**Protocol error codes** (returned by the server, `Response.Error.Code`):

| Constant | Value | Description |
| --------------------------- | ----------------------- | ---------------------------------------------------------------------- |
| `CodeMissingParameter` | `MissingParameter` | A required field is missing (the field was not sent) |
| `CodeInvalidParameter` | `InvalidParameter` | Illegal parameter: empty string, wrong type, out-of-range value, unknown enum, conflicting fields, content that failed safety moderation, `Timestamp` too far from server time, etc. |
| `CodeInvalidAction` | `InvalidAction` | The `Action` field is missing, or the server does not recognize the Action |
| `CodeUnauthorizedOperation` | `UnauthorizedOperation` | `UserSig` validation failed |
| `CodeRequestLimitExceeded` | `RequestLimitExceeded` | Rate limit triggered (by `Action` + `SdkAppId`) |
| `CodeResourceNotFound` | `ResourceNotFound` | Task does not exist, has ended / has been reclaimed; or `ModifyAvatarEffect` / `KeepAliveAvatarEffect` called before the task went live |
| `CodeOperationDenied` | `OperationDenied` | The resource exists but does not belong to the current caller, or the current identity is not allowed to use it |
| `CodeUnsupportedOperation` | `UnsupportedOperation` | The `Action` is registered but currently not allowed (feature switch off, or the operation is not supported). The SDK's local capability checks (`Speak`/`Ask`) reuse this code too |
| `CodeInternalError` | `InternalError` | Internal server error; can be retried briefly, carrying the `RequestId` |
| `CodeFailedOperation` | `FailedOperation` | A downstream dependency rejected it (e.g. rendering not ready, concurrency quota exceeded, room join failed, recording file query failed); **see `Error.Message` for the specific reason** |

**Tencent Cloud API 3.0 authentication errors** (which `SessionManager` / `ResManager` may return): e.g. `AuthFailure.SignatureFailure`, `AuthFailure.SignatureExpire`, `AuthFailure.SecretIdNotFound`, `AuthFailure.UnauthorizedOperation`. The SDK **does not rewrite** `Error.Code` and keeps the complete string as-is, with `Retry` uniformly set to `DispFatal`. Troubleshooting: check whether `TencentCloudSecretID` / `TencentCloudSecretKey` are paired, whether `X-TC-Version` / `X-TC-Region` are correct, and whether the server clock deviation exceeds 5 minutes. These codes have no corresponding `Code` constants, so compare `e.Code` with strings.

**SDK-defined codes** (with the `sdk` prefix, determined locally so the responsible party is obvious at a glance):

| Constant | Value | Description |
| ----------------------- | ---------------------- | ---------------------------------------------------------------------------------------------------------------- |
| `CodeInvalidRequest` | `sdkInvalidRequest` | Local parameter validation failed; the request was not sent |
| `CodeSigGenerateFailed` | `sdkSigGenerateFailed` | Signature generation failed |
| `CodePollTimeout` | `sdkPollTimeout` | Stream-setup polling exceeded the local fallback limit (90s); the session transitions to `StateFailed` |
| `CodeKeepAliveFailed` | `sdkKeepAliveFailed` | Consecutive keep-alive failures (3 non-`ResourceNotFound`); the session is locally determined to be unavailable and transitions to `StateFailed`; `Unwrap()` keeps the last original error (e.g. `UnauthorizedOperation`) for troubleshooting |

### Disposition

Error disposition suggestions. The SDK attaches a fixed disposition policy to each `Code`.

```go
type Disposition uint8

const (
	DispFatal    Disposition = iota // Should not retry: parameter or permission issue
	DispRetry                       // Retry with the original parameters
	DispRecreate                    // Need to call CreateAvatarSession again
	DispBackoff                     // Retry after backoff
)
```

Disposition mapping for protocol error codes:

| Protocol `Code` | `Disposition` |
| -------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------- |
| `MissingParameter` / `InvalidParameter` / `InvalidAction` / `UnauthorizedOperation` / `OperationDenied` / `UnsupportedOperation` | `DispFatal` |
| `RequestLimitExceeded` / `InternalError` | `DispBackoff` |
| `FailedOperation` | `DispBackoff` (see `Message` for the specific reason; the SDK does not perform finer-grained classification) |
| `ResourceNotFound` | `DispRecreate` (except in the `Close` scenario: handled internally as success) |

| Constant | Suggested Action | Typical `Code` |
| -------------- | ------------------------ | ------------------------------------------------------------------------------------ |
| `DispFatal` | Do not retry; fix parameters or permissions | `InvalidParameter`, `OperationDenied`, `CodeInvalidRequest`, `CodeUnsupportedOperation` |
| `DispRetry` | Retry with the original parameters | — |
| `DispRecreate` | Call `CreateAvatarSession` again | `ResourceNotFound`, `CodePollTimeout` |
| `DispBackoff` | Retry after backoff | `RequestLimitExceeded`, `InternalError`, `FailedOperation` |

### ModerationLabel

Content moderation Label parsing (a convenience method, not a new protocol field). The protocol error message format is fixed as `<field name> contains prohibited content, label:<N>`; when constructing an `*Error`, the SDK tries to parse the classification code from `Message` with the regex `label:(\d+)` and writes it into `Error.ModerationLabel`.

```go
type ModerationLabel int

const (
	LabelNormal  ModerationLabel = 0
	LabelAd      ModerationLabel = 1
	LabelAbuse   ModerationLabel = 2
	LabelIllegal ModerationLabel = 3
	LabelPorn    ModerationLabel = 4
	LabelTerror  ModerationLabel = 5
	LabelPolicy  ModerationLabel = 6
	LabelUnknown ModerationLabel = 101
)
```

| Constant | Value | Description |
| -------------- | ----- | -- |
| `LabelNormal` | `0` | Normal |
| `LabelAd` | `1` | Advertisement |
| `LabelAbuse` | `2` | Abuse |
| `LabelIllegal` | `3` | Illegal |
| `LabelPorn` | `4` | Pornography |
| `LabelTerror` | `5` | Terrorism / violence |
| `LabelPolicy` | `6` | Political |
| `LabelUnknown` | `101` | Unknown |

```go
var e *avatarkit.Error
if errors.As(err, &e) && e.ModerationLabel != nil {
	log.Printf("content rejected by moderation, label=%d", *e.ModerationLabel)
}
```

> **This is a "best-effort" feature that parses the server's `Message` string and is not guaranteed to be stable**: if the protocol changes the error message format in the future, `ModerationLabel` remains `nil` when parsing fails and the original `Message` text is unaffected — callers can always fall back to reading the raw `Message`. Do not treat `ModerationLabel` as a strong dependency on a protocol contract.
>
> Field-conflict types of `InvalidParameter` (e.g. `AvatarResourceName` conflicting with `ImageUrl`) do not contain the `label:N` pattern, so the regex does not match; moreover, most such conflicts are already intercepted by the SDK's local "exactly one" validation and never result in a request.

---

## Configuration Reference

### Region

Service deployment region.

```go
type Region uint8

const (
	RegionCN       Region = iota // Mainland China (zero value, default)
	RegionOverseas               // Overseas
)
```

| Constant | HTTP Endpoint |
| ---------------- | ------------------------------------------------ |
| `RegionCN` (default) | `https://aieffect-cn-api.musiclibservice.com/` |
| `RegionOverseas` | `https://aieffect-trtc-api.musiclibservice.com/` |

`ClientOptions.Region` is **optional, with the zero value being `RegionCN`**: leaving it unset is equivalent to setting `RegionCN` explicitly. Passing any value other than the two constants above (e.g. `Region(9)`) makes `NewClient` return an error. This protocol only has HTTP endpoints.

### Tencent Cloud API 3.0 Fixed Values (Not Configurable)

| Item | Fixed Value |
| --------------- | ------------------------------- |
| Request domain | `trtc.tencentcloudapi.com` |
| Request protocol | `https` |
| `X-TC-Version` | `2019-07-22` |
| `X-TC-Region` | `ap-shanghai` |
| Signing algorithm | `TC3-HMAC-SHA256` |
| `SignedHeaders` | `content-type;host;x-tc-action` |
| `Service` (for signing) | `trtc` |

### Default Values and Fixed Values

| Item | Value | Description |
| ------------------------------------ | ---------------------- | ------------------------------------------------------------------------------- |
| `UserSigExpire` default | `24h` | Upper limit `30d` |
| `RequestTimeout` default | `10s` | Timeout for a single HTTP request; a single supervisor call reuses this value too |
| `UserID` default placeholder | `__avatar_sign_user__` | Filled in when `SessionOptions.UserID` is left empty; used only as the signing identifier |
| Stream-setup polling interval | `2s` | `DescribeAvatarEffect` is called during `StateConnecting` |
| Keep-alive interval | `5s` | `KeepAliveAvatarEffect` is called during `StateLive` |
| Stream-setup polling timeout limit | `90s` | If `connecting` does not change within this duration → locally determined `CodePollTimeout`, terminating as `StateFailed` |
| Consecutive keep-alive failure escalation threshold | `3` times | Three consecutive failures of the same kind other than `ResourceNotFound` → locally determined `CodeKeepAliveFailed`, terminating as `StateFailed` |
| `Persona` limit | `5000` UTF-8 characters | Shared by creation and `Update` |
| `WelcomeMessage` limit | `200` UTF-8 characters | Validated at creation |
| Text command limit | `1000` UTF-8 characters | `Speak` / `Action` / `Ask` |
| Number of reference images | `1~3` images | `UpdateOptions.ReferenceImages` |
| `ImageId` length | `1~64` characters | Must be unique within a single call |
| `Description` limit | `1000` UTF-8 characters | `ReferenceImage.Description` |
| Number of transition video resource names | `0~5` | `TransitionOptions.VideoResourceNames` |
| `SessionListOptions.Limit` default | `20` | Zero value means the field is not sent; non-zero values must be `1~100` |
| `SessionListOptions.Offset` limit | `10000` | Zero value is 0 |
| `SessionListOptions` time span limit | `14` days | Validated when both time bounds are non-zero |
| `DescribeResourceList` `limit` default | `20` | Passing `0` means the field is not sent; non-zero values must be `1~100` |
| `DescribeResourceList` `offset` limit | `5000` | `0` means the first page |
| `ResourceName` rule | `[A-Za-z0-9_-]{1,64}` | When left empty, the server generates a 16-character base36 random string |

### Non-Configurable Items

The following behaviors run at SDK fixed values and are **not open to configuration** — they are direct mappings of protocol-recommended values or internal fault-tolerance strategies, and exposing them would only increase the surface for misuse:

| Item | Fixed Value | Description |
| ---------- | --- | ------------------------------------------------------ |
| Stream-setup polling interval | 2s | Protocol-recommended value |
| Keep-alive interval | 5s | Protocol-recommended value; sent only during `StateLive` |
| Stream-setup polling timeout limit | 90s | SDK-side protective fallback to prevent the polling goroutine from spinning indefinitely |
| Consecutive keep-alive failure escalation threshold | 3 times | A retry window of about 15 seconds; `ResourceNotFound` does not wait and terminates immediately as `StateEnded` |

### Retry and Idempotency Strategy

The twelve Actions (5 for the session control plane, 3 for task information queries, 4 for resource management) have different retry semantics, so a single uniform rule cannot be applied:

| Action / Method | Default Retry | Reason |
| ---------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------ |
| `CreateAvatarEffect` (`CreateAvatarSession`) | **No retry** (can be explicitly enabled via `ClientOptions.CreateRetryMaxAttempts`, reusing the same `RequestID`) | Creation starts a billable task; blind retries create duplicate tasks |
| `DescribeAvatarEffect` | The supervisor silently retries network errors internally (retrying naturally on the next tick) | Read-only, no side effects |
| `KeepAliveAvatarEffect` | Same as above; failures count toward the consecutive failure counter | Wait for the next 5s tick instead of an immediate retry within the same tick |
| `ResetPose` / `Interrupt` / `Update` | The caller may safely retry (the SDK has no built-in automatic retry) | Idempotent: "set to a certain state" rather than "trigger a one-shot action" |
| `Transition` | **Automatic retry is discouraged**; callers should judge for themselves before retrying | The transition video is a one-shot visible effect; retries play it repeatedly |
| `Speak` / `Action` / `Ask` | **Automatic retry is forbidden**; callers must judge for themselves before retrying | A retry means repeating the speech / action / Q&A |
| `DeleteAvatarEffect` (`Close`) | The caller may safely retry | Idempotent; `Close` already treats `ResourceNotFound` as success internally |
| `DescribeAiEffectTaskInfo` / `DescribeAiEffectTaskInfoList` / `DescribeAiEffectTaskRecord` | Read-only and idempotent; the SDK has no built-in automatic retry; callers may retry `InternalError` / `FailedOperation` / network errors | No side effects; list/query retries reuse the same pagination and filter parameters; retrying `ResourceNotFound` is pointless |
| `CreateAiEffectResource` (`CreateAvatarResource` / `CreateVoiceResource` / `CreateFileResource`) | No retry | Has side effects; after a timeout, confirm with `DescribeResource` / `DescribeResourceList` before retrying, or reuse the same `ResourceName` (a name conflict returns `InvalidParameter` and does not create a duplicate resource) |
| `DescribeAiEffectResource` / `DescribeAiEffectResourceList` | Read-only and idempotent; the SDK has no built-in automatic retry | No side effects; the SDK does not provide `WaitReady`, so the polling cadence is up to the caller |
| `DeleteAiEffectResource` (`DeleteResource`) | The caller may safely retry | Idempotent; repeated deletion still returns `DELETED` |

---

## Constraints and Limitations

### Concurrency Safety

| Resource | Description |
| ------------------------------- | --------------------------------------------------------------------------------------------------------- |
| `Client` | Stateless; can be called concurrently from multiple goroutines |
| `SessionManager` / `ResManager` | No mutable state of their own; methods can be called concurrently without locking; they start no background goroutines and cache no results |
| `Session` | `State()` / `LiveInfo()` / `TaskID()` are atomic, lock-free reads; control command methods can be called concurrently, but multiple calls for the same `TaskId` are processed serially by the server in receive order, so the client should not rely on the execution order of concurrent requests |
| `Close` | Concurrent calls wait for the in-progress close and do not send `DeleteAvatarEffect` twice; if this call's `ctx` ends first, it returns `ctx.Err()` early |
| `On` registration | Can be concurrent with event delivery; recommended immediately after `CreateAvatarSession` returns |
| Handler execution | Serial on a single goroutine; multiple handlers are never concurrent |

### Threads and Blocking

| Item | Description |
| ------------- | -------------------------------------------------------------------------------------------------------- |
| Background goroutines | Only one long-running background goroutine (the supervisor), responsible for stream-setup polling and keep-alive; `Close` stops it. `SessionManager` / `ResManager` start no goroutines |
| Event dispatcher | An independent goroutine invokes handlers serially; long blocking delays subsequent event delivery |
| `Close` | Waits for `DeleteAvatarEffect` to complete (bounded by `ctx` and `RequestTimeout`); `ctx` can be used to shorten the wait |
| Query methods | `State()` / `LiveInfo()` / `TaskID()` are local read-only, send no HTTP, and do not block |

### Security Notes

- **Secrets and signatures**: the session control plane uses `SecretKey` to sign `UserSig`, and the management plane uses `TencentCloudSecretID` / `TencentCloudSecretKey` to generate TC3 signatures; both `SecretKey`s are secrets that must be safeguarded. `ClientOptions`, `UserSig`, and `Authorization` always print/log as `[redacted]` or are not logged at all, and are never written to logs, metrics, or error messages. Do not write secrets, `UserSig`, or the RTC `Token` to logs yourself.
- **Caller authentication**: your backend must complete its own user authentication before calling `CreateAvatarSession` and confirm that the user is allowed to use the requested identity and resources; the SDK is only responsible for "signing with the key".
- **`ImageUrl` and SSRF**: if `AvatarSpec.ImageUrl` / `TransitionOptions.ImageUrl` / `ReferenceImage.ImageUrl` come from user input, validate that the source is trustworthy to prevent them from being used to access internal network addresses.
- **Prefer `ResourceName`**: `ImageUrl` triggers **synchronous content moderation** on the server, with noticeably higher latency, and moderation being unavailable or failing may directly cause the request/task to fail; `ResourceName` requires creating the resource in the resource library in advance (status `Ready`), has lower activation latency, and is the protocol's recommended default path. The SDK does not forcibly block `ImageUrl`; the trade-off is left to the caller.
