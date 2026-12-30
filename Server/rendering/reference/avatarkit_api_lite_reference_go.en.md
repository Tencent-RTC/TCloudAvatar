# AvatarKit Go SDK API Reference

> This document is intended for **backend developers integrating the `avatarkit` package**, and provides a complete list of its exported types, functions, and methods.

## Table of Contents

- [Overview](#overview)
- [Quick Start](#quick-start)
- [Client](#client)
- [Creating a Session](#creating-a-session)
- [Session Methods](#session-methods)
- [Events](#events)
- [State Machine](#state-machine)
- [Result Types](#result-types)
- [Resource Management (ResManager)](#resource-management-resmanager)
- [Error Handling](#error-handling)
- [Configuration Reference](#configuration-reference)
- [Constraints and Limitations](#constraints-and-limitations)

---

## Overview

AvatarKit is a Go SDK for backend developers, wrapping the "Real-Time Avatar component" protocol. The protocol itself consists of two phases:

1. **HTTP**: create a task and obtain the `TaskId` and a WebSocket session ticket;
2. **WebSocket**: establish a long-lived connection to exchange signaling messages and send upstream PCM audio. The avatar's generated audio and video are delivered through RTC.

The SDK provides two explicit calls that correspond to these phases:

| Step | API | What it produces | 
| ------ | ---------------------------- | ---------------------------- | 
| ① Create a task | `Client.CreateAvatarSession` | A **session task** (`connecting` on the server) |
| ② Start the session | `Session.Start` | A **long-lived WebSocket connection** |

> Note: `Start` must be called within 30 seconds after the task is created; otherwise the session is closed automatically.

Four roles are involved:

| Role | Description |
| ------------------- | ----------------------------------------------------------------------------------- |
| **APP client** | The end-user-side application. **Subscribes to and plays** the Real-Time Avatar audio and video stream via RTC |
| **Your backend + AvatarKit SDK** | Your server, with this SDK integrated. Creates tasks, establishes the WebSocket connection, sends upstream audio and control commands, and hands the room-entry information to the APP client |
| **Avatar backend service** | The Real-Time Avatar rendering service. Receives the SDK's HTTP / WebSocket requests, drives the Real-Time Avatar to generate audio and video, and **pushes the stream to the RTC room** |
| **RTC** | The real-time audio/video channel. Carries the downstream transmission of the Real-Time Avatar picture and voice. Split into **hosted RTC** (the room is assigned by the Avatar service) and **bring-your-own RTC** (you supply the room information) |

#### Core Flow

- **Control plane** (your backend ⇄ Avatar backend service): HTTP task creation + long-lived WebSocket connection, wrapped by the AvatarKit SDK.
- **Media plane** (Avatar backend service → RTC → APP client): Real-Time Avatar audio and video never passes through your backend; the Avatar service pushes it directly to RTC and the APP client subscribes via the RTC SDK.
- **RTC join details**: For hosted RTC, your backend passes the client's own join credentials from `LiveInfo.RTC`. For bring-your-own RTC, the client joins with its own credentials; `SessionOptions.Rtc` configures the avatar publisher, not the client's identity.
- **Management plane** (your backend ⇄ Tencent Cloud API 3.0): `Client.GetResManager()` returns `ResManager`, which provides creation, query, and deletion of resource-library resources (Real-Time Avatar appearances / voices / media files); see [Resource Management (ResManager)](#resource-management-resmanager). This facade uses different authentication and a different domain from session creation, and requires an extra set of Tencent Cloud API keys.
- **Resource references**: `AvatarSpec.ResourceName` is an avatar resource name in the resource library; create it with `ResManager.CreateAvatarResource`, query it until `Ready`, then pass it in.

#### Sequence Diagram

```mermaid
sequenceDiagram
    autonumber
    participant APP as APP Client
    participant BE as Backend (AvatarKit SDK)
    participant AV as Avatar Backend Service
    participant RTC as RTC

    BE->>AV: HTTP CreateAvatarSession(Avatar / Resolution / Rtc?)
    AV-->>BE: TaskId + WebSocket session ticket (Session: StateIdle)
    Note over BE,AV: Start must be called within 30s, otherwise the task closes automatically

    BE->>AV: Session.Start (WebSocket handshake + initialization)
    AV-->>BE: Initialization ack (Session: StateLive)
    Note over BE: EventStateChanged carries LiveInfo<br/>Hosted RTC: contains HostedRtcInfo<br/>Bring-your-own RTC: RTC is nil

    alt Hosted RTC
        BE->>APP: Send client join credentials (AppId / RoomId / UserId / Token)
        APP->>RTC: Join with the hosted credentials and subscribe to the avatar stream
    else Bring-your-own RTC
        APP->>RTC: Join with own credentials and subscribe to the avatar stream under Rtc.UserId
    end
    AV->>RTC: Push Real-Time Avatar audio/video stream to the room
    RTC-->>APP: Play Real-Time Avatar picture and voice

    loop During the session
        BE->>AV: SendAudio (24kHz / mono / s16le PCM)
        BE->>AV: Action / Interrupt / ResetPose (as needed)
        AV->>RTC: Stream the audio and video generated by the avatar
        RTC-->>APP: Downstream playback
    end

    BE->>AV: Session.Close sends Delete (when connected)
    AV-->>BE: DeleteAck (deletion accepted)
    Note over BE,AV: The SDK waits for WebSocket closure or finishes locally. DeleteAck does not mean the stream has stopped
```

#### Hosted RTC vs. Bring-Your-Own RTC

| Item | Hosted RTC | Bring-your-own RTC |
| ----------- | -------------------------------------- | -------------------------------------------- |
| Who creates the room | Assigned by the Avatar backend service | You specify `RoomId` / `UserId`, and the Real-Time Avatar joins your room |
| Source of room-entry info | `LiveInfo.RTC` in `EventStateChanged` | You already hold it; `LiveInfo.RTC` is `nil` |
| How the client app joins | Uses `AppId`, `RoomId`, `UserId`, and `Token` from `HostedRtcInfo` | Uses its own RTC credentials and subscribes to the avatar stream published under `Rtc.UserId` |

### Importing the Package

```go
import "github.com/Tencent-RTC/tcloud-avatarkit-lite-go"
```

The package name is `avatarkit`.

#### Option 1: Local Reference ([download the zip package](https://mediacloud-76607.gzc.vod.tencent-cloud.com/cloudeffect/download/TCloudAvatar/latest/tcloud-avatarkit-lite-go-latest.zip))

**1. Download and unzip**

Download `tcloud-avatarkit-lite-go.zip` and extract it to any local directory (below we use `/path/to/tcloud-avatarkit-lite-go` as an example; you should see `go.mod` in that directory):

```bash
unzip tcloud-avatarkit-lite-go.zip -d /path/to/
```

**2. Reference it in your project**

Run the following in your own project root (the directory containing `go.mod`), using `replace` to point the SDK module at the local directory:

```bash
go mod edit -require=github.com/Tencent-RTC/tcloud-avatarkit-lite-go@v0.0.0
go mod edit -replace=github.com/Tencent-RTC/tcloud-avatarkit-lite-go=/path/to/tcloud-avatarkit-lite-go
go mod tidy
```

You can also edit your project's `go.mod` directly for the same effect:

```go
require github.com/Tencent-RTC/tcloud-avatarkit-lite-go v0.0.0

replace github.com/Tencent-RTC/tcloud-avatarkit-lite-go => /path/to/tcloud-avatarkit-lite-go
```

> The right-hand side of `replace` can be an absolute path or a path relative to your project's `go.mod` (for example `../tcloud-avatarkit-lite-go`). The path must be the directory containing `go.mod` and must start with `./`, `../`, or `/`.

#### Option 2 (not supported yet): Remote Reference (`go get`)

```bash
go get github.com/Tencent-RTC/tcloud-avatarkit-lite-go@latest
```

**3. Import it in code**

The import path is exactly the same as for a remote reference; no changes to business code are needed:

```go
import avatarkit "github.com/Tencent-RTC/tcloud-avatarkit-lite-go"
```

**Optional: use a Go workspace (without modifying your project's `go.mod`)**

```bash
cd /path/to/your-project
go work init . /path/to/tcloud-avatarkit-lite-go
```

This command generates `go.work`, which is for local development only and should not be committed to version control.

**Notes**

- The first `go mod tidy` still needs network access to fetch the SDK's third-party dependencies (such as `github.com/gorilla/websocket`). For a fully offline environment, configure an internal `GOPROXY` proxy first, or use `go mod vendor`.
- Do not import the SDK's `internal/` directory; Go does not allow it. Only the root `avatarkit` package and the `wire` package may be used.
- When switching to a remote reference, delete the `replace` line, change the version in `require` to the actually published version, and then run `go mod tidy`.

### Dependencies and Runtime Environment

| Item | Description |
| ----- | ------------------------------------- |
| Go version | 1.23 or later |
| Third-party runtime dependencies | `github.com/gorilla/websocket`, `github.com/tencentyun/tls-sig-api-v2-golang` (`ResManager`'s `TC3-HMAC-SHA256` signing uses only the standard library, with no official Tencent Cloud SDK) |
| cgo | Not required |
| Audio encoding | Not provided. The SDK accepts raw PCM bytes only |

---

## Quick Start

Set `TRTC_SDK_SECRET_KEY` before running this hosted RTC example. It sends a silent PCM frame to demonstrate `SendAudio` and does not deliver RTC credentials. In a backend, authenticate the caller and authorize the requested identity and resources before creating the session; if `ImageUrl` comes from user input, validate that it originates from a trusted source to avoid SSRF (e.g. requests to internal network addresses). This example omits the optional `SessionOptions.UserID` and uses the SDK default. `TENCENTCLOUD_SECRET_ID` / `TENCENTCLOUD_SECRET_KEY` in the example are needed only when `ResManager` is also used; leaving them unset does not affect this example.

```go
package main

import (
	"context"
	"log"
	"os"
	"time"

	avatarkit "github.com/Tencent-RTC/tcloud-avatarkit-lite-go"
)

func main() {
	ctx := context.Background()

	client, err := avatarkit.NewClient(avatarkit.ClientOptions{
		Region:    avatarkit.RegionCN,
		SDKAppID:  1400000000,
		SecretKey: os.Getenv("TRTC_SDK_SECRET_KEY"),

		// The following two fields are obtained from the Tencent Cloud console and are only used by ResManager (Tencent Cloud API 3.0).
		// Both can be omitted when GetResManager is not called.
		TencentCloudSecretID:  os.Getenv("TENCENTCLOUD_SECRET_ID"),
		TencentCloudSecretKey: os.Getenv("TENCENTCLOUD_SECRET_KEY"),
	})
	if err != nil {
		log.Printf("ERROR: new client failed: %v", err)
		return
	}

	session, err := client.CreateAvatarSession(ctx, avatarkit.SessionOptions{
		Avatar: avatarkit.AvatarSpec{Persona: "You are a real-time avatar assistant", ImageUrl: "https://example.com/avatar.png"},
	})
	if err != nil {
		log.Print("create session failed")
		return
	}
	defer func() {
		closeCtx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
		defer cancel()
		if err := session.Close(closeCtx); err != nil {
			log.Print("close session failed")
		}
	}()

	session.On(avatarkit.EventStateChanged, func(e avatarkit.Event) {
		if e.State == avatarkit.StateLive && e.LiveInfo != nil && e.LiveInfo.RTC != nil {
			// In a backend, deliver e.LiveInfo.RTC only to the authorized client app.
			log.Print("hosted RTC credentials are ready")
		}
	})
	if err := session.Start(ctx); err != nil {
		log.Print("start session failed")
		return
	}

	// A 20 ms silent frame: 24 kHz, mono, signed 16-bit little-endian PCM.
	pcmChunk := make([]byte, 960)
	if err := session.SendAudio(pcmChunk); err != nil {
		log.Print("send audio failed")
		return
	}
	if err := session.Action(ctx, "wave"); err != nil {
		log.Print("send action failed")
	}
}
```

---

## Client

`Client` is an application-level facade: **stateless, concurrency-safe, and reusable over the long term**. One `Client` corresponds to one TRTC application (one `SDKAppID` + one secret key); if you use `ResManager`, configure a separate set of Tencent Cloud API keys as well.

### NewClient

Creates an SDK client. **This is the only place where a configuration error is returned as an `error`**; missing configuration surfaces at startup.

```go
func NewClient(opts ClientOptions) (*Client, error)
```

#### Parameters

| Field | Type | Required | Description |
| ------ | --------------- | ---- | ----------------------------------------------------------------------- |
| `opts` | `ClientOptions` | Yes | Client configuration, passed by value; see [ClientOptions](#clientoptions). `SDKAppID` and `SecretKey` are required |

#### Return Values

| Type | Description |
| --------- | -------------- |
| `*Client` | A reusable client instance |
| `error` | Non-nil when the configuration is invalid; see the table below |

#### Failure Conditions

| Condition | Result |
| -------------------------------------- | ---------------- |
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

The parameter of `NewClient`, passed by value. **Except for `SDKAppID` and `SecretKey`, the zero value of every field means "use the default"**; the zero value of `TencentCloudSecretID` / `TencentCloudSecretKey` means "the Tencent Cloud API 3.0 management plane is not enabled".

```go
type ClientOptions struct {
	Region                 Region
	SDKAppID               uint32
	SecretKey              string
	UserSigExpire          time.Duration
	RequestTimeout         time.Duration
	HTTPClient             *http.Client

	// The following two fields are only used by ResManager (Tencent Cloud API 3.0).
	// They can be omitted when GetResManager is not called.
	TencentCloudSecretID  string
	TencentCloudSecretKey string

	CreateRetryMaxAttempts int
	CreateRetryBackoff     []time.Duration
	Logger                 *slog.Logger
}
```

| Field | Type | Required | Description |
| ------------------------ | ----------------- | ---- | ----------------------------------------------------------------------------------- |
| `Region` | `Region` | No | Service deployment region; see [Region](#region). Defaults to `RegionCN` (mainland China); overseas deployments must set `RegionOverseas`. An unknown enum value makes `NewClient` return an error |
| `SDKAppID` | `uint32` | Yes | TRTC application ID, in the range `1`–`4294967295`. `NewClient` returns an error when it is `0` |
| `SecretKey` | `string` | Yes | The SDK secret key of that application. `NewClient` returns an error when it is empty |
| `UserSigExpire` | `time.Duration` | No | Signature validity period. Defaults to `24h`, upper limit `30d`; exceeding the limit returns an error |
| `RequestTimeout` | `time.Duration` | No | Timeout for a single HTTP request. Defaults to `15s` |
| `HTTPClient` | `*http.Client` | No | Overrides the internally constructed HTTP client. By default the SDK constructs one internally and reuses connections |
| `TencentCloudSecretID` | `string` | Conditionally required | Tencent Cloud API key `SecretId`, used as the `Credential` in `TC3-HMAC-SHA256` signing. **Required when using `ResManager`**; not validated by `NewClient` |
| `TencentCloudSecretKey` | `string` | Conditionally required | Tencent Cloud API key `SecretKey`, the TC3 signing key. **It is not the same credential as `SecretKey` and cannot replace it**; required when using `ResManager`; not validated by `NewClient` |
| `CreateRetryMaxAttempts` | `int` | No | Total number of attempts in the HTTP creation phase of `CreateAvatarSession`. Zero or `1` means no retry |
| `CreateRetryBackoff` | `[]time.Duration` | No | List of wait durations before each retry; the last value is reused once the list is exhausted |
| `Logger` | `*slog.Logger` | No | Structured logger. Defaults to `slog.Default()` |

**`ClientOptions` itself is redacted**: it implements `String()` and `GoString()`, so `%v` / `%+v` / `%s` / `%#v` and `slog` output only `ClientOptions{[redacted]}` and never leak `SecretKey` or `TencentCloudSecretKey`. This is only a fallback, though — do not deliberately pass the secret key to the logger.

#### Region

**Optional, defaults to `RegionCN` (mainland China)**. `Region` determines both the HTTP and WebSocket domains; both are derived from the same value, so there is no half-configured state where "only one was changed".

```go
// Mainland China: Region may be omitted
avatarkit.ClientOptions{ /* ... */ }

// Overseas: must be set explicitly
avatarkit.ClientOptions{Region: avatarkit.RegionOverseas, /* ... */}
```

> **Overseas integrators must set `RegionOverseas` explicitly**. If you forget, the SDK silently uses the mainland China domain; the symptom is "starts but cannot connect" or authentication failure, and `NewClient` will not report an error.

#### SDKAppID

`SDKAppID` identifies the application and also determines billing ownership and key ownership, so it must be configured together with `SecretKey`. It is also used to auto-fill `RtcInfo.AppId` in bring-your-own RTC scenarios, so the two cannot be mismatched.

#### SecretKey

Obtained from the TRTC console at "Application Management → Application Information → Application Overview → SDK Secret Key".

> **This is the only secret in the entire SDK that you need to safeguard**. The key is used to sign `UserSig` (HTTP and WebSocket authentication) and the room-entry `Token` in bring-your-own RTC scenarios. Internally the SDK holds it in an unexported type, and `%v` / `%+v` / `%s` / `%#v` always print `[redacted]`; it is never written to logs, metrics, or error messages.
>
> If you also use `ResManager`, you must **separately** configure the Tencent Cloud API keys `TencentCloudSecretID` / `TencentCloudSecretKey`; see below. The two credential sets cannot replace each other.

#### UserSigExpire

```go
avatarkit.ClientOptions{UserSigExpire: 2 * time.Hour, /* ... */}
```

> The longer the signature validity period, the longer the window in which an intercepted signature can be exploited. A short validity period is better practice. Signature expiry **does not affect** already established sessions: WebSocket connection establishment does not validate signature contents, and reconnection works as usual.

#### HTTPClient

Can be used to inject a custom Transport, a proxy, or test-environment domain rewriting. **Session creation and `ResManager` share this HTTP client and `RequestTimeout`**, but use different request domains.

#### TencentCloudSecretID / TencentCloudSecretKey

**Needed only when using `ResManager`**. `ResManager` calls the Tencent Cloud API 3.0; `TencentCloudSecretID` / `TencentCloudSecretKey` are the cloud API keys used for `TC3-HMAC-SHA256` signing. **The request body does not need the caller's account ID `AppId`**; account ownership is verified by the signing credential and the server, and `SdkAppId` is filled in automatically from `SDKAppID`.

```go
client, err := avatarkit.NewClient(avatarkit.ClientOptions{
	SDKAppID:              1400000000,
	SecretKey:             os.Getenv("TRTC_SDK_SECRET_KEY"),
	TencentCloudSecretID:  os.Getenv("TENCENTCLOUD_SECRET_ID"),
	TencentCloudSecretKey: os.Getenv("TENCENTCLOUD_SECRET_KEY"),
})
```

| Item | Description |
|---|---|
| `NewClient` validation | **Does not validate** these two fields; the zero value is legal (no configuration needed when only `CreateAvatarSession` is used) |
| `GetResManager` validation | Both must be present (`TencentCloudSecretID != ""`, `TencentCloudSecretKey != ""`); if either is missing, `*Error{Code: CodeInvalidRequest}` is returned and no request is sent |
| Relationship with `Region` | The domain is fixed at `https://trtc.tencentcloudapi.com/`; `X-TC-Region` varies with `Region`: `RegionCN` (default) uses `ap-shanghai`, `RegionOverseas` uses `ap-singapore` |
| Redaction | `TencentCloudSecretKey` is redacted just like `SecretKey`; `TencentCloudSecretID` is not a secret but is not actively printed in logs either |

> **Server clock**: a deviation of more than 5 minutes between `X-TC-Timestamp` and the server time results in `AuthFailure.SignatureExpire`.

#### CreateRetryMaxAttempts / CreateRetryBackoff

Configures retries for the HTTP creation phase of `CreateAvatarSession`. **No retry by default**.

```go
client, err := avatarkit.NewClient(avatarkit.ClientOptions{
	Region:                 avatarkit.RegionCN,
	SDKAppID:               envUint32("TRTC_SDK_APP_ID"),
	SecretKey:              os.Getenv("TRTC_SDK_SECRET_KEY"),
	CreateRetryMaxAttempts: 3,
	CreateRetryBackoff:     []time.Duration{0, 500 * time.Millisecond, time.Second},
})
```

**Retries happen only for the following error codes**: `RequestLimitExceeded`, `InternalError`. All other error codes (`MissingParameter`, `InvalidParameter`, `OperationDenied`, `ResourceNotFound`, etc.) are never retried.

#### Logger

Passing `nil` (the zero value) falls back to `slog.Default()`. The SDK guarantees that secret keys, `UserSig`, session tickets, and full connection URLs do not appear in logs.

### GetResManager

Obtains the **resource management** facade. At the same level as `CreateAvatarSession`, stateless, reusable over the long term, and concurrency-safe; it starts no background goroutines and caches no results.

```go
func (c *Client) GetResManager() (*ResManager, error)
```

On failure it returns `*Error{Code: CodeInvalidRequest}` (either `TencentCloudSecretID` or `TencentCloudSecretKey` is missing) and no request is sent. See [Resource Management (ResManager)](#resource-management-resmanager).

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
resMgr, err := client.GetResManager()
if err != nil {
	return err
}
```

---

## Creating a Session

### CreateAvatarSession

Creates a Real-Time Avatar task (HTTP phase) and returns a `*Session` in `StateIdle`. Before creating a task on behalf of a client app, authenticate the caller and verify that they are authorized to use the requested identity and resources.

```go
func (c *Client) CreateAvatarSession(ctx context.Context, opts SessionOptions) (*Session, error)
```

#### Parameters

| Field | Type | Required | Description |
| ------ | ----------------- | ---- | ------------ |
| `ctx` | `context.Context` | Yes | Controls this HTTP request |
| `opts` | `SessionOptions` | Yes | Business parameters; see below |

`SessionOptions` fields:

| Field | Type | Required | Description |
| ------------ | ------------ | ---- | ------------------------------------------------- |
| `UserID` | `string` | No | Business-side user identifier. Used to sign `UserSig`; **do not confuse it with `Rtc.UserId`**. When empty, the SDK auto-fills the fixed value `__avatar_sign_user__` |
| `Avatar` | `AvatarSpec` | Yes | Real-Time Avatar appearance and persona; see [AvatarSpec](#avatarspec) |
| `Resolution` | `Resolution` | No | Output resolution. Defaults to `""`, handled by the server as `720p` |
| `Moderation` | `Moderation` | No | Content moderation mode. Defaults to `""` (server default policy) |
| `Rtc` | `*RtcInfo` | No | Room-entry information for bring-your-own RTC. `nil` means hosted RTC |
| `RequestID` | `string` | No | Idempotency identifier. Auto-generated when empty; the same one is reused on retries |

#### Return Values

| Type | Description |
| ---------- | ----------------------------------------------------- |
| `*Session` | In `StateIdle`: the task is created, but no WebSocket connection yet. **`Start` must then be called** |
| `error` | `*Error` with `Phase` `"create"` |

#### Failure Conditions

| Condition | Result |
| ------------------------------------------------- | ------------------------------------------------------ |
| `Avatar.Persona` is empty | `*Error{Code: CodeMissingParameter, Phase: "create"}` |
| Both or neither of `Avatar.ResourceName` and `Avatar.ImageUrl` are provided | `*Error{Code: CodeInvalidRequest}`; no request sent |
| `Resolution` is not `""` / `720p` / `1080p` / `2k` | `*Error{Code: CodeInvalidRequest}`; no request sent |
| `Rtc` is non-nil but `RoomId` or `UserId` is empty | `*Error{Code: CodeInvalidRequest}`; no request sent |
| Server returns a business error (HTTP is still 200) | `*Error` whose `Code` is the server error code |
| Signature generation fails | `*Error{Code: CodeSigGenerateFailed, Phase: "create"}` |
| Server rejects the signature | `*Error{Code: CodeAuthRejected, Phase: "create"}`; not retryable |

```go
session, err := client.CreateAvatarSession(ctx, avatarkit.SessionOptions{
	UserID:     "user_001",
	Avatar:     avatarkit.AvatarSpec{Persona: "You are a Real-Time Avatar assistant", ResourceName: "my-avatar-01"},
	Resolution: avatarkit.Resolution720P,
	Moderation: avatarkit.ModerationStrict,
})
if err != nil {
	var e *avatarkit.Error
	if errors.As(err, &e) && e.Code == avatarkit.CodeAuthRejected {
		// Incorrect secret key: rebuild the Client with a new key; retrying is pointless
	}
	return err
}
defer session.Close(ctx)
```

> **HTTP always returns 200**: success or failure is determined solely by the `Error` field in the response body; a non-nil `error` means failure. The SDK already unwraps it, so you do not need to check the status code.

---

### AvatarSpec

The appearance and persona of the Real-Time Avatar.

```go
type AvatarSpec struct {
	Persona      string
	ResourceName string
	ImageUrl     string
}
```

| Field | Type | Required | Description |
| ------------ | -------- | ---- | -------------------------------- |
| `Persona` | `string` | Yes | Persona prompt, non-empty; a 5000-character limit is recommended |
| `ResourceName` | `string` | Conditionally required | Avatar resource name in the resource library; only avatar-type resources are supported. **Choose exactly one** of this and `ImageUrl` |
| `ImageUrl` | `string` | Conditionally required | Custom appearance image URL. **Choose exactly one** of this and `ResourceName` |

```go
// Use a resource-library appearance
avatarkit.AvatarSpec{Persona: "You are a Real-Time Avatar assistant", ResourceName: "my-avatar-01"}

// Use a custom image
avatarkit.AvatarSpec{Persona: "You are a Real-Time Avatar assistant", ImageUrl: "https://example.com/avatar.png"}
```

> `ResourceName` can be created with [ResManager](#resource-management-resmanager)'s `CreateAvatarResource`; query it until `Ready`, then pass its `ResourceName` here. The SDK only performs the local "choose exactly one of `ImageUrl`" validation and does not validate the resource name format or status; the server passes through the error codes below (`Phase` is `"create"`):
>
> | Case | Server `Code` |
> | --- | --- |
> | Invalid resource name format or mismatched resource type | `CodeInvalidParameter` |
> | Resource does not exist | `CodeResourceNotFound` |
> | Resource is not `Ready` | `FailedOperation` (no corresponding `Code` constant; compare `e.Code` with the string) |
> | Resource ownership mismatch (a private resource does not belong to the current application and user, or a public resource does not belong to the current application) | `CodeOperationDenied` |

---

### Resolution

Output resolution. All values are lowercase.

```go
type Resolution string

const (
	ResolutionDefault Resolution = ""      // Omit this field; the server handles it as 720p
	Resolution720P    Resolution = "720p"
	Resolution1080P   Resolution = "1080p"
	Resolution2K      Resolution = "2k"
)
```

| Constant | Value | Description |
| ------------------- | --------- | ------------------ |
| `ResolutionDefault` | `""` | Not set; uses the server default `720p` |
| `Resolution720P` | `"720p"` | 720p |
| `Resolution1080P` | `"1080p"` | 1080p |
| `Resolution2K` | `"2k"` | 2K |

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

### RtcInfo

Input for bring-your-own RTC: specify the room ID and the avatar's publishing identity.

```go
type RtcInfo struct {
	RoomId string
	UserId string
}
```

| Field | Type | Required | Description |
| ----------- | -------- | ---- | --------------------------- |
| `RoomId` | `string` | Yes | Room ID shared by the avatar publisher and the client app |
| `UserId` | `string` | Yes | Publishing identity of the avatar stream that the client app subscribes to |

The SDK fills in `AppId` and signs `Token` for the avatar publisher. This token is not the client app's join credential.

| Protocol field | Who provides it |
| ----------- | ------------------------------ |
| `AppId` | SDK, from `ClientOptions.SDKAppID` |
| `ChannelId` | Caller (`RtcInfo.RoomId`) |
| `UserId` | Caller |
| `Token` | SDK, freshly signed with your key using `Rtc.UserId` as the identity |

> The SDK maps its public `RoomId` field to the protocol's JSON field `ChannelId`.

```go
session, err := client.CreateAvatarSession(ctx, avatarkit.SessionOptions{
	UserID: "user_001",
	Avatar: avatarkit.AvatarSpec{Persona: "You are a Real-Time Avatar assistant", ResourceName: "my-avatar-01"},
	Rtc: &avatarkit.RtcInfo{
		RoomId: "room_8888",
		UserId: "avatar_stream",
	},
})
```

> **Do not confuse the two `UserId`s**: `SessionOptions.UserID` is **your backend's identity**, used for HTTP and WebSocket authentication; `Rtc.UserId` is the **Real-Time Avatar video stream identity**, used for the room-entry Token. The SDK signs each of the two separately and never reuses a single signature.
>
> With bring-your-own RTC, `LiveInfo.RTC` is `nil`. Provide the client app with its own join credentials and use `Rtc.UserId` only to identify the avatar stream it subscribes to.

---

## Session Methods

`Session` represents one Real-Time Avatar session: the "task" in the protocol plus the state machine of one WebSocket connection. It is constructed by `CreateAvatarSession` (`StateIdle`) and started by `Start` (`StateLive`). **It can only be accessed through methods; you cannot construct a literal directly**.

### Start

Starts the session: establishes the WebSocket connection and completes the initialization handshake.

```go
func (s *Session) Start(ctx context.Context) error
```

**Available states**: `StateIdle` starts the session; `StateLive` is an idempotent no-op.

#### Parameters

| Field | Type | Required | Description |
| ----- | ----------------- | ---- | --------- |
| `ctx` | `context.Context` | Yes | Controls the connection and handshake phases |

#### Return Value

`error`: on failure it is an `*Error` with `Phase` `"handshake"` or `"init"`.

#### Behavior

1. Establish the WebSocket connection (handshake timeout 5s);
2. Send the initialization request and wait for the ack (wait limit 35s);
3. On success, transition to `StateLive` and **synchronously dispatch** an `EventStateChanged` whose `Event.LiveInfo` is non-nil.

#### Failure Conditions

| Condition | Result |
| ------------------------------------------------------------------- | ----------------------------------------------------------- |
| Current state is `StateLive` | Idempotently returns `nil`; no duplicate event dispatched |
| Current state is `StateEnding` / `StateEnded` / `StateFailed` | `CodeNotLive` |
| Current state is `StateStarting` / `StateInitializing` | `CodeStarting` (`sdkStarting`, `DispBackoff`); no duplicate connection is opened |
| Handshake returns HTTP 502 / 503 or a recognizable misrouted HTTP 200 response, or the server returns `InitTimeout` | At most two attempts in total: the SDK waits 1s and opens a new connection for its only retry. If that attempt fails, `Start` returns an error. |
| The SDK times out waiting for the initialization acknowledgement | `CodeTimeout`; no automatic retry |
| Handshake returns HTTP 400 / 401 | No automatic retry. HTTP 400 → `DispFatal`; HTTP 401 → `DispRecreate`. |
| Server returns `UpstreamUnavailable` / `ResourceUnavailable` | No automatic retry; returns `DispRecreate` |

```go
if err := session.Start(ctx); err != nil {
	var e *avatarkit.Error
	if errors.As(err, &e) {
		log.Printf("start failed: phase=%s code=%s retry=%s", e.Phase, e.Code, e.Retry)
	}
	return err
}
```

> A failed initial startup normally returns the local session to `StateIdle`. This does not guarantee the task or ticket is still valid. Check the error's `Retry` disposition before trying again; use `Close(ctx)` to abandon the local session.

---

### SendAudio

Upstream audio. The input is **raw PCM**; the SDK does not resample or encode.

```go
func (s *Session) SendAudio(p []byte) error
```

**Available states**: `StateLive`

#### Parameters

| Field | Type | Required | Description |
| --- | -------- | ---- | ----------------------------------------------------------- |
| `p` | `[]byte` | Yes | PCM data at 24 kHz / mono / s16le little-endian. The SDK internally splits it into 960-byte (20 ms) frames and adds frame headers |

#### Return Value and Backpressure

| Condition | Result |
| --------------------- | --------------------------------- |
| Normally accepted | `nil` |
| Write queue full; still cannot write after blocking until the write timeout (3s) | `*Error{Code: CodeBackpressure}` |
| A single payload exceeds 1 MiB | `*Error{Code: CodeFrameTooLarge}` |
| Current state is not `StateLive` | `*Error{Code: CodeNotLive}` |
| Reconnecting | `*Error{Code: CodeReconnecting}` |

```go
for {
	select {
	case chunk := <-pcmCh:
		if err := session.SendAudio(chunk); err != nil {
			var e *avatarkit.Error
			if errors.As(err, &e) && e.Code == avatarkit.CodeBackpressure {
				// Sending too fast: control the rate yourself; the SDK never silently drops frames
			}
		}
	case <-ctx.Done():
		return
	}
}
```

> **Backpressure means blocking, not dropping frames**. An error from `SendAudio` means this piece of audio was **not** sent out; you decide whether to retry or discard it. If you need "drop old, keep new", implement it on your streaming side rather than relying on the SDK.

---

### Action

Drives the Real-Time Avatar to perform an action. **Only guarantees acceptance, not completion of the action**; the output channel is action (`Outputs=["act"]`) rather than speech.

```go
func (s *Session) Action(ctx context.Context, text string) error
```

**Available states**: `StateLive`

#### Parameters

| Field | Type | Required | Description |
| ------ | ----------------- | ---- | ------ |
| `ctx` | `context.Context` | Yes | Controls this request |
| `text` | `string` | Yes | Action description text |

> `Action` here is a method name and is unrelated to the `Action` in the protocol's common parameters (fixed as `CreateAvatarComponent`).

---

### Interrupt

Interrupts the current output. **Only guarantees acceptance, not that output has stopped**.

```go
func (s *Session) Interrupt(ctx context.Context) error
```

**Available states**: `StateLive`

| Field | Type | Required | Description |
| ----- | ----------------- | ---- | ------ |
| `ctx` | `context.Context` | Yes | Controls this request |

```go
if err := session.Interrupt(ctx); err != nil {
	log.Printf("interrupt not accepted: %v", err)
}
```

---

### ResetPose

Resets the Real-Time Avatar pose and **waits for the final execution result** (up to 10s).

```go
func (s *Session) ResetPose(ctx context.Context) error
```

**Available states**: `StateLive`

| Field | Type | Required | Description |
| ----- | ----------------- | ---- | ------------- |
| `ctx` | `context.Context` | Yes | Can be used to tighten the 10s limit |

`nil` means the reset **has completed**, unlike the "acceptance only" semantics of `Interrupt` / `Action`.

---

### Close

Closes the session. **The only close API**, idempotent.

```go
func (s *Session) Close(ctx context.Context) error
```

**Available states**: any

#### Behavior (path chosen automatically based on the current state)

| Current state | Behavior |
| --- | --- |
| `StateLive` with an available connection | Sends `Delete` and waits up to 10s for `DeleteAck`. If accepted, waits up to another 10s for the server to close the WebSocket or the local session to reach a terminal state. If the second wait expires or `ctx` is canceled, the SDK closes locally. |
| Close already in progress, including `StateEnding` | Waits for the local terminal state. If this call's `ctx` ends first, it returns `nil` early without stopping the close already in progress. |
| `StateEnded` / `StateFailed` | Returns `nil` immediately. |
| `StateIdle` / `StateStarting` / `StateInitializing`, or no available connection | Closes locally without sending `Delete`. |

Use `ctx` to shorten the waits; there is no single 10-second limit for the whole call. If the server rejects `Delete` or the acknowledgement times out, the SDK closes locally and returns the error. Loss of the connection or a `ResourceNotFound` / `ResourceUnavailable` response can result in local cleanup and a `nil` return without a successful `DeleteAck`.

```go
closeCtx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
defer cancel()
if err := session.Close(closeCtx); err != nil {
	log.Printf("close: %v", err)
}
```

> A successful `DeleteAck` confirms only that the server accepted deletion. Neither a `nil` return nor a local terminal state proves that the remote task has stopped.

---

### On

Registers an event listener. Multiple handlers can be registered for the same event and are called **serially** in registration order.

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
| -------- | --------------------------------------------------- |
| Recommended registration time | After `CreateAvatarSession` and before `Start`, to avoid missing the first state transition and room-entry info |
| Execution goroutine | Called serially by the SDK's dedicated dispatch goroutine; **does not block the read loop** and holds no internal locks |
| Panic isolation | Each handler is recovered and counted individually; other handlers and the SDK are unaffected |
| Deregistration | Not provided. A `Session` has a bounded lifetime; handlers are released together with `*Session` |
| Terminal state delivery | `StateEnded` / `StateFailed` events are **never dropped** |

> **`On` is the only way to obtain `TaskID` and `ConnID`**: events carry these two fields, and the SDK provides no getters such as `TaskID()` / `ConnID()`. `ConnID` changes on every reconnect, so do not use it as a stable identifier.

---

## Events

### Event Types

```go
type EventType uint8

const (
	EventStateChanged EventType = iota // State transition; Event.Err is *Error in terminal states
	EventReconnecting                  // Reconnection after disconnect begins
	EventReconnected                   // Reconnection succeeded, back to StateLive
	EventWarning                       // Non-fatal warning (backpressure, keepalive injection failure, etc.)
)
```

| Constant | Trigger | Description |
| ------------------- | ----------- | ------------------------------------------------------------- |
| `EventStateChanged` | Every state transition | `Event.Err` is non-nil in terminal states; `Event.LiveInfo` is non-nil on the first `StateLive` |
| `EventReconnecting` | A disconnect is detected and deemed reconnectable | Appears in pairs with `EventReconnected` |
| `EventReconnected` | Reconnection succeeded | `Event.LiveInfo` is `nil` at this point (the room has not changed) |
| `EventWarning` | A non-fatal problem occurs | **May be dropped** when the queue is congested; do not use for critical logic |

### Event

```go
type Event struct {
	Type     EventType
	State    State
	Err      error
	LiveInfo *LiveInfo
	TaskID   string
	ConnID   uint64
	Detail   string
	At       time.Time
}
```

| Field | Type | Description |
| ---------- | ----------- | --------------------------------------- |
| `Type` | `EventType` | Event type |
| `State` | `State` | Valid only for `EventStateChanged` |
| `Err` | `error` | Terminal-state reason or non-fatal warning (`*Error`); otherwise `nil` |
| `LiveInfo` | `*LiveInfo` | **Non-nil only on the first entry into `StateLive`**; nil after a successful reconnect |
| `TaskID` | `string` | Task ID |
| `ConnID` | `uint64` | Current connection sequence number; increments on every reconnect |
| `Detail` | `string` | Server supplementary information or termination reason (redacted) |
| `At` | `time.Time` | Time the event was produced |

### EventHandler

```go
type EventHandler func(Event)
```

Handlers execute in the SDK's dedicated dispatch goroutine; **do not perform long blocking operations inside them**. A panic inside a handler is recovered, but you should not rely on this behavior.

```go
session.On(avatarkit.EventStateChanged, func(e avatarkit.Event) {
	switch e.State {
	case avatarkit.StateLive:
		if e.LiveInfo != nil && e.LiveInfo.RTC != nil {
			deliverToApp(e.LiveInfo.RTC) // Hosted RTC: deliver room-entry info to the APP
		}
		// LiveInfo == nil means a successful reconnect; the room is unchanged, no need to re-deliver
	case avatarkit.StateEnded, avatarkit.StateFailed:
		log.Printf("session ended: %v taskID=%s", e.Err, e.TaskID)
	}
})

session.On(avatarkit.EventReconnecting, func(e avatarkit.Event) {
	log.Printf("reconnecting, connID=%d", e.ConnID)
})

session.On(avatarkit.EventWarning, func(e avatarkit.Event) {
	log.Printf("warning: %v", e.Err)
})
```

---

## State Machine

### State

`State` is the SDK's local **connection lifecycle state**. It appears only as the `Event.State` payload; the SDK provides no `State()` query method.

```go
type State uint8

const (
	StateIdle         State = iota // Task created (HTTP succeeded), WebSocket not yet connected
	StateStarting                  // WebSocket connection in progress
	StateInitializing              // Initialization request sent, waiting for ack
	StateLive                      // Session ready; commands and audio can be sent
	StateEnding                    // Termination request accepted
	StateEnded                     // Terminal state
	StateFailed                    // Terminal state
)
```

| Constant | Description | Terminal? |
|---|---|---|
| `StateIdle` | The state returned by `CreateAvatarSession`. Task created, not yet started | No |
| `StateStarting` | WebSocket connection in progress (including reconnection) | No |
| `StateInitializing` | Initialization request sent, waiting for ack | No |
| `StateLive` | Session ready; `SendAudio` / `Action` / `Interrupt` / `ResetPose` can be called | No |
| `StateEnding` | Deletion accepted; the SDK is waiting for the server to close the WebSocket or for a local terminal state | No |
| `StateEnded` | Session ended without entering the failed state; may result from local cleanup | Yes |
| `StateFailed` | The session ended abnormally, for example after a server-reported failure or exhausted reconnection attempts | Yes |

### State Transitions

```text
[*] ──CreateAvatarSession──▶ Idle
                              │
                 Start ───────┼──────────────────▶ Starting
                              │                       │
                              │            handshake succeeds
                              │                       ▼
                              │                  Initializing
                              │                       │
                              │           init ack on_live
                              │                       ▼
                              │                     Live ◀──┐
                              │                       │      │ reconnect succeeded
                              │              disconnect │     │
                              │                       ▼      │
                              │                   Starting ──┘
                              │                       │
                              │      reconnect exhausted ▼
                              └──Close──▶ [*]      Failed
```

| Transition | Trigger |
|---|---|
| `[*] → Idle` | `CreateAvatarSession` succeeds |
| `Idle → Starting` | `Start(ctx)` is called |
| `Starting → Initializing` | WebSocket handshake succeeds (101) |
| `Initializing → Live` | Init ack is `on_live`, `Start` returns `nil`, event carries `LiveInfo` |
| `Initializing → Starting` | Initialization fails; the SDK discards the connection. A retry, if eligible, opens a new connection. |
| `Starting / Initializing → Idle` | Initial startup fails and no further attempt will be made; `Start` returns an error |
| `Live → Ending` | A successful `DeleteAck` confirms that the server accepted deletion |
| `Live → Ended` | The server ends the task normally, or `Close` falls back to local cleanup |
| `Live → Starting` | Reconnection after disconnect (within the window) |
| `Live → Failed` | The server reports task failure |
| `Starting / Initializing → Failed` | Reconnection attempts or the 25s window are exhausted |
| `Ending → Ended` | The server closes the WebSocket, or `Close` stops waiting and finishes locally |
| `Idle → Ended` | `Close(ctx)` closes the session locally |

> Returning to `Idle` after initial startup fails does not guarantee that the remote task or ticket is still valid.

### Do Not Confuse Status with State

| Type | Meaning | Values |
|---|---|---|
| `Status` | **Task status** delivered by the protocol | `on_live` / `ending` / `ended` / `failed` / `connecting` |
| `State` | SDK-local **connection lifecycle state** | `StateIdle` / `StateLive` / `StateEnded` … |

---

## Result Types

### LiveInfo

The session initialization result. **Delivered only via `Event.LiveInfo`; it is not the return value of any method**.

```go
type LiveInfo struct {
	ExpireTime time.Time
	RTC        *HostedRtcInfo
}
```

| Field | Type | Description |
|---|---|---|
| `ExpireTime` | `time.Time` | Task expiry time. The zero value means no duration limit |
| `RTC` | `*HostedRtcInfo` | **Hosted RTC only**; `nil` for bring-your-own RTC (when `RtcInfo` was passed) |

> `LiveInfo` is non-nil only on the **first** `StateLive` event. It is `nil` after a successful reconnect. The room does not change on reconnect, so **do not send the RTC join details again**.

### HostedRtcInfo

The client app uses `AppId`, `RoomId`, `UserId`, and `Token` to join a hosted RTC room. `TokenExpireAt` is expiry metadata, not a join parameter.

```go
type HostedRtcInfo struct {
	AppId         string
	RoomId        string
	UserId        string
	Token         string
	TokenExpireAt time.Time
}
```

| Field | Type | Description |
|---|---|---|
| `AppId` | `string` | RTC application ID |
| `RoomId` | `string` | Room ID |
| `UserId` | `string` | The client app's own identity for joining the room; not the avatar's stream ID |
| `Token` | `string` | Token for the client app's `UserId` |
| `TokenExpireAt` | `time.Time` | Token expiry time; zero when not provided by the server |

`HostedRtcInfo` contains credentials for the client app. By contrast, bring-your-own `RtcInfo` identifies the room and the avatar's publishing identity. The client app joins that room with its own credentials and subscribes to the avatar stream under `Rtc.UserId`. **Do not log RTC tokens.**

---

## Resource Management (ResManager)

`ResManager` provides creation, query, and deletion of resources in the resource library. Creation is handled asynchronously; poll `DescribeResource` until the status becomes `Ready`.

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
|---|---|---|
| `ResourceStatus` | `Processing` / `Ready` / `Fail` / `DELETED` | Resource status verbatim, **case-sensitive**, not to be confused with `State` (session state) |
| `ResourceRequestType` | `voice` / `avatar` / `file` | Resource type |
| `ResourceMediaType` | `image` / `audio` / `video` | Media type |

### CreateAvatarResource

Creates a **Real-Time Avatar appearance** resource; `imageURL` is the appearance image URL.

```go
func (m *ResManager) CreateAvatarResource(ctx context.Context, resourceName, imageURL string) (*ResourceResult, error)
```

Example code:

```go
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
defer cancel()

client, err := avatarkit.NewClient(avatarkit.ClientOptions{
	SDKAppID:  1400000000,
	SecretKey: os.Getenv("TRTC_SDK_SECRET_KEY"),

	// Only needed by ResManager (Tencent Cloud API 3.0); not the same credential as SecretKey.
	TencentCloudSecretID:  os.Getenv("TENCENTCLOUD_SECRET_ID"),
	TencentCloudSecretKey: os.Getenv("TENCENTCLOUD_SECRET_KEY"),
})
if err != nil {
	return err
}
resMgr, err := client.GetResManager() // Returns CodeInvalidRequest when cloud API keys are missing; no request sent
if err != nil {
	return err
}

created, err := resMgr.CreateAvatarResource(
	ctx,
	"my-avatar-01", // Pass "" and the server generates it; use created.ResourceName to retrieve it
	"https://example.com/avatar.png",
)
if err != nil {
	return err
}
_ = created.Status // Always Processing: asynchronous acceptance, not yet usable

// Creation completes asynchronously: poll until Ready before using it for AvatarSpec.ResourceName.
// DescribeResource returns CodeResourceNotFound when processing fails or the resource does not exist.
for {
	info, err := resMgr.DescribeResource(ctx, created.ResourceName)
	if err != nil {
		return err
	}
	if info.Status == avatarkit.ResourceStatusReady {
		// Creation succeeded
		break
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(2 * time.Second):
	}
}
```

> `resourceName` may be `""`: the server generates a 16-character base36 random string; a non-empty value must match `[A-Za-z0-9_-]{1,64}`. `imageURL` must be `http(s)://`, ≤ 2048 characters, port 80/443 only, and must not be a private/loopback/reserved IP literal (SSRF protection; domain resolution and public reachability are validated by the server). Once creation succeeds and the resource is queried as `Ready`, `ResourceName` can be passed directly to `AvatarSpec.ResourceName`.

### CreateVoiceResource

Creates a **voice / voiceprint** resource.

```go
func (m *ResManager) CreateVoiceResource(ctx context.Context, resourceName, audioURL string, ttsModel TTSModel, language string) (*ResourceResult, error)
```

```go
type TTSModel int

const (
	TTSModelQwenOmni TTSModel = 0 // qwen_omni
	TTSModelDoubao   TTSModel = 1 // doubao
)
```

| Parameter | Type | Required | Description |
|---|---|---|---|
| `ttsModel` | `TTSModel` | Yes (zero value allowed) | `0` = `TTSModelQwenOmni` / `1` = `TTSModelDoubao` |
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

Creates a **media file** resource, which can be used for subsequent capabilities such as transitions and reference images.

```go
func (m *ResManager) CreateFileResource(ctx context.Context, resourceName, mediaURL string, mediaType ResourceMediaType) (*ResourceResult, error)
```

| Parameter | Type | Required | Description |
|---|---|---|---|
| `mediaType` | `ResourceMediaType` | Yes | One of `image` / `audio` / `video`; invalid or zero value → `CodeInvalidRequest`, no request sent |

```go
created, err := resMgr.CreateFileResource(
	ctx,
	"my-file-01",
	"https://example.com/file.mp4",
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
|---|---|---|---|
| `ctx` | `context.Context` | Yes | Controls this request |
| `resourceName` | `string` | Yes | Non-empty and must match `[A-Za-z0-9_-]{1,64}`; otherwise `CodeInvalidRequest`, no request sent |

#### Return Value and Failure Conditions

| Condition | Result |
|---|---|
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
	// Can be used in CreateAvatarSession, etc.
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
|---|---|---|---|
| `ctx` | `context.Context` | Yes | Controls this request |
| `offset` | `uint32` | Yes (0 allowed) | `0`–`5000`, `0` means the first page |
| `limit` | `uint32` | Yes (0 allowed) | `0` = server default `20`; if non-zero it must be `1`–`100` |

#### Return Value and Response Semantics

| Field | Description |
|---|---|
| `Total` | Total number of resources under this `SdkAppId`; **excludes `DELETED`**, includes `Processing` / `Ready` / `Fail` |
| `Items` | Resources on the current page, sorted by creation time descending, with no more than `limit` items |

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
|---|---|---|---|
| `ctx` | `context.Context` | Yes | Controls this request |
| `resourceName` | `string` | Yes | Non-empty and must match `[A-Za-z0-9_-]{1,64}`; otherwise `CodeInvalidRequest`, no request sent |

#### Return Value and Failure Conditions

| Condition | Result |
|---|---|
| Deletion succeeded, or an already-deleted resource was deleted again | `*ResourceResult` with `Status` equal to `ResourceStatusDeleted` |
| The resource was never created under this `SdkAppId` | `*Error{Code: CodeResourceNotFound}` |
| Other server errors | `*Error` with `Phase` set to `"deleteResource"` |

```go
del, err := resMgr.DeleteResource(ctx, "my-avatar-01")
if err != nil {
	return err
}
_ = del.Status // DELETED
```

---

## Error Handling

### Error

All errors are uniformly `*Error`, which implements `Unwrap()` and can be consumed with `errors.As` / `errors.Is`.

```go
type Error struct {
	Code        Code
	Phase       string
	Message     string
	Detail      string
	Retry       Disposition
	HTTPStatus  int
	CloseCode   int
	CloseReason string
	TaskID      string
	ConnID      uint64
	ReqID       string
}
```

| Field | Type | Description |
|---|---|---|
| `Code` | `Code` | Protocol error code, or an SDK-defined code with the `sdk*` prefix |
| `Phase` | `string` | Failure phase: `create` / `handshake` / `init` / `modify` / `delete` / `transport` / `keepalive`; for `ResManager`: `createAvatarResource` / `createVoiceResource` / `createFileResource` / `describeResource` / `describeResourceList` / `deleteResource` |
| `Message` | `string` | Error summary |
| `Detail` | `string` | Server supplementary information (redacted) |
| `Retry` | `Disposition` | Suggested handling; see [Disposition](#disposition) |
| `HTTPStatus` | `int` | Set only for handshake errors |
| `CloseCode` | `int` | Set only for connection errors |
| `CloseReason` | `string` | Set only for connection errors |
| `TaskID` | `string` | Related task ID |
| `ConnID` | `uint64` | Related connection sequence number |
| `ReqID` | `string` | Related request ID |

Methods:

| Method | Signature | Description |
|---|---|---|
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
		// Parameter or permission problem; do not retry
	case avatarkit.DispRetry:
		// Retry on the same connection
	case avatarkit.DispRecreate:
		// Need to call CreateAvatarSession again
	case avatarkit.DispBackoff:
		// Back off and retry
	}
}
```

### Code

```go
type Code string
```

**Protocol error codes** (returned by the server, in `Payload.Error.Code`):

| Constant | Value | Description |
|---|---|---|
| `CodeMissingParameter` | `MissingParameter` | A required parameter is missing |
| `CodeInvalidParameter` | `InvalidParameter` | Invalid parameter |
| `CodeOperationDenied` | `OperationDenied` | Operation denied (commonly authentication failure) |
| `CodeResourceNotFound` | `ResourceNotFound` | Resource does not exist |
| `CodeResourceUnavailable` | `ResourceUnavailable` | Resource unavailable |
| `CodeUnsupportedOperation` | `UnsupportedOperation` | Unsupported operation |
| `CodeOperationFailed` | `OperationFailed` | Operation failed |
| `CodeOperationTimeout` | `OperationTimeout` | Operation timed out |
| `CodeRequestLimitExceeded` | `RequestLimitExceeded` | Request rate limit exceeded |
| `CodeInternalError` | `InternalError` | Internal server error |
| `CodeInitTimeout` | `InitTimeout` | Initialization timed out (init ack only) |
| `CodeUpstreamUnavailable` | `UpstreamUnavailable` | Upstream unavailable (init ack only) |
| `CodeSuperseded` | `Superseded` | Superseded by a new connection (currently not sent by the server; retained) |
| `CodeInvalidRequest` | `sdkInvalidRequest` | Local parameter validation failed; no request sent |

> In the `ResManager` scenario, `CodeResourceNotFound` likewise means "the resource does not exist, has been deleted, or processing failed and it is unusable"; the protocol does not distinguish the three.

**Tencent Cloud API 3.0 authentication errors** (which `ResManager` may return): e.g. `AuthFailure.SignatureFailure`, `AuthFailure.SignatureExpire`, `AuthFailure.SecretIdNotFound`, `AuthFailure.UnauthorizedOperation`. The SDK **does not rewrite** `Error.Code`; the full string is preserved and `Retry` is always `DispFatal`. Troubleshooting: check whether `TencentCloudSecretID` / `TencentCloudSecretKey` are paired, whether `X-TC-Version` / `X-TC-Region` are correct, and whether the server clock deviation exceeds 5 minutes. These codes have no corresponding `Code` constant; compare `e.Code` with the string.

**SDK-defined codes** (`sdk` prefix, determined locally, so the responsible party is obvious at a glance):

| Constant | Value | Description |
|---|---|---|
| `CodeNotLive` | `sdkNotLive` | The current state does not allow this operation |
| `CodeStarting` | `sdkStarting` | A startup or reconnection is already in progress (`DispBackoff`) |
| `CodeBackpressure` | `sdkBackpressure` | Write queue full; this audio was not sent |
| `CodeReconnecting` | `sdkReconnecting` | Reconnecting; audio not accepted |
| `CodeConnIDStale` | `sdkConnIDStale` | Connection has been superseded by a new one |
| `CodePongTimeout` | `sdkPongTimeout` | Heartbeat timed out; connection is invalid |
| `CodeFrameTooLarge` | `sdkFrameTooLarge` | A single frame exceeds 1 MiB |
| `CodeMalformedEnvelope` | `sdkMalformedEnvelope` | An unparseable signaling message was received |
| `CodeInvalidCommand` | `sdkInvalidCommand` | Invalid control command construction |
| `CodeTimeout` | `sdkTimeout` | Timed out waiting for an ack |
| `CodeClosed` | `sdkClosed` | Session already closed |
| `CodeSigSecretMissing` | `sdkSigSecretMissing` | SDK secret key not configured |
| `CodeSigGenerateFailed` | `sdkSigGenerateFailed` | Signature generation failed |
| `CodeSigExpireInvalid` | `sdkSigExpireInvalid` | Signature validity out of range (over 30 days) |
| `CodeAuthRejected` | `sdkAuthRejected` | Server rejected the signature; retrying is pointless, rebuild `Client` |

### Disposition

Suggested handling for errors. The SDK attaches a fixed disposition policy to every `Code`.

```go
type Disposition uint8

const (
	DispFatal    Disposition = iota // Should not retry: parameter or permission problem
	DispRetry                       // Retry on the same connection
	DispRecreate                    // Need to call CreateAvatarSession again
	DispBackoff                     // Back off and retry
)
```

| Constant | Suggested action | Typical `Code` |
|---|---|---|
| `DispFatal` | Do not retry; fix the parameters or key | `InvalidParameter`, `OperationDenied`, `CodeAuthRejected` |
| `DispRetry` | Retry on the same connection | `InitTimeout` |
| `DispRecreate` | Call `CreateAvatarSession` again | `UpstreamUnavailable`, `ResourceNotFound` |
| `DispBackoff` | Back off and retry | `RequestLimitExceeded`, `InternalError` |

> **`CodeAuthRejected` has no local self-healing path**: every creation signs freshly with the current `Client`'s key, so retrying with the same `Client` only produces the same invalid signature. The correct action is to **rebuild `Client` with a new key**.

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

| Constant | `String()` | HTTP endpoint | WebSocket endpoint |
|---|---|---|---|
| `RegionCN` (default) | `"cn"` | `https://aieffect-cn-api.musiclibservice.com/` | `wss://aieffect-cn-api.musiclibservice.com/ws-conn/` |
| `RegionOverseas` | `"overseas"` | `https://aieffect-trtc-api.musiclibservice.com/` | `wss://aieffect-trtc-api.musiclibservice.com/ws-conn/` |

`ClientOptions.Region` is **optional; the zero value is `RegionCN`**: leaving it unset is equivalent to setting `RegionCN` explicitly. Passing any value other than the two constants above (such as `Region(9)`) makes `NewClient` return an error.

### Constants

| Constant | Value | Description |
|---|---|---|
| Audio sample format | 24 kHz / mono / s16le | Input format for `SendAudio` |
| Audio frame size | 960 bytes | 20 ms; the SDK's internal splitting granularity; 1 MiB is the single-frame limit |
| WebSocket handshake timeout | 5s | Hard protocol constraint |
| Initialization wait limit | 35s | Waiting for the initialization ack |
| `ResetPose` wait limit | 10s | Hard protocol constraint |
| Control command wait limit | 15s | `Action` / `Interrupt` |
| `Close` wait limits | 10s per phase | First wait for `DeleteAck`; after acceptance, wait separately for WebSocket closure or a local terminal state |
| Single-message write timeout | 3s | Hard protocol constraint |
| `ResourceName` rule | `[A-Za-z0-9_-]{1,64}` | `ResManager` creation methods: when left empty, the server generates a 16-character base36 random string |
| Resource media URL length limit | 2048 characters | URL parameters of `CreateAvatarResource` / `CreateVoiceResource` / `CreateFileResource`; only `http(s)://` with port 80/443 is allowed, and private/loopback/reserved IP literals are rejected (SSRF protection) |
| Voice language length limit | 16 characters | `CreateVoiceResource`'s `language` |
| `DescribeResourceList` `limit` default | 20 | Passing `0` means the field is not sent; non-zero values must be `1`–`100` |
| `DescribeResourceList` `offset` limit | 5000 | `0` means the first page |

### Non-Configurable Items

The following behaviors run at fixed values chosen by the SDK and **cannot be configured** — they are direct consequences of protocol constraints, and making them configurable would only increase the surface for misuse:

| Item | Fixed value | Description |
|---|---|---|
| Business-frame keepalive | Inject a silence frame after 20s with no upstream traffic | Protocol limit is 30s, leaving headroom; silence is the only side-effect-free business frame |
| Reconnection | 3 attempts / 25s window / `[0, 500ms, 2s]` backoff | Always on, cannot be disabled |
| Initial startup retry | At most 2 attempts total, with a 1s wait before the retry | Only for handshake HTTP 502/503, a recognizable misrouted HTTP 200, or server `InitTimeout` |
| Backpressure policy | Block until write timeout | No frame-dropping mode provided |
| Audio splitting | 960 bytes | 20 ms @ 24 kHz |
| Media mode | Fixed to `video` | The protocol has no second legal value |

---

## Constraints and Limitations

### Concurrency Safety

| Resource | Description |
|---|---|
| `Client` | Stateless; can be called concurrently from multiple goroutines |
| `ResManager` | No mutable state of its own; methods can be called concurrently without locking; it starts no background goroutines and caches no results |
| `Session` | Methods can be called concurrently; `SendAudio` backpressure semantics still hold under concurrency |
| `On` registration | Can run concurrently with event delivery; registering everything before `Start` is recommended |
| Handler execution | Serial on a single goroutine; multiple handlers do not run concurrently |

### Threads and Blocking

| Item | Description |
|---|---|
| `SendAudio` | Under backpressure, blocks until the write timeout (3s) and then returns an error |
| `Close` | May wait separately for `DeleteAck` and WebSocket closure (up to 10s each); use `ctx` to shorten the waits |
| handler | Runs in the SDK's dispatch goroutine; long blocking delays delivery of subsequent events |




