import Flutter
import UIKit
import TCloudAvatar

/// Flutter bridge for the TCloud Avatar iOS SDK, control plane only.
///
/// A `videoContainer` is intentionally never set, so the native SDK never
/// touches TRTC. The host joins the room with `joinInfo`.
public class TCloudAvatarPlugin: NSObject, FlutterPlugin, FlutterStreamHandler {
  private static var shared: TCloudAvatarPlugin?

  private var methodChannel: FlutterMethodChannel?
  private var eventChannel: FlutterEventChannel?
  private var eventSink: FlutterEventSink?
  private var client: TCloudAvatarClient?
  private var generation: Int = 0

  public static func register(with registrar: FlutterPluginRegistrar) {
    let instance = TCloudAvatarPlugin()
    shared = instance

    let methods = FlutterMethodChannel(
      name: "tcloud_avatar/methods",
      binaryMessenger: registrar.messenger()
    )
    let events = FlutterEventChannel(
      name: "tcloud_avatar/events",
      binaryMessenger: registrar.messenger()
    )
    instance.methodChannel = methods
    instance.eventChannel = events
    methods.setMethodCallHandler { [weak instance] call, result in
      instance?.handle(call, result: result)
    }
    events.setStreamHandler(instance)
  }

  public func onListen(
    withArguments arguments: Any?,
    eventSink events: @escaping FlutterEventSink
  ) -> FlutterError? {
    eventSink = events
    return nil
  }

  public func onCancel(withArguments arguments: Any?) -> FlutterError? {
    eventSink = nil
    return nil
  }

  /// Stops the native task when the Flutter engine is detached, so a killed
  /// or detached app does not keep billing.
  public func detachFromEngine(for registrar: FlutterPluginRegistrar) {
    generation += 1
    client?.stop()
    client = nil
    eventSink = nil
  }

  public func handle(_ call: FlutterMethodCall, result: @escaping FlutterResult) {
    switch call.method {
    case "start":
      start(call.arguments, result: result)
    case "stop":
      client?.stop()
      result(nil)
    case "dispose":
      disposeClient()
      result(nil)
    case "speak", "sendText", "action", "interrupt",
         "updatePersona", "updateVoice", "resetPose":
      command(call.method, arguments: call.arguments, result: result)
    case "updateSession":
      updateSession(call.arguments, result: result)
    case "switchAvatar":
      switchAvatar(call.arguments, result: result)
    case "getJoinInfo":
      if let join = client?.joinInfo {
        result(joinMap(join))
      } else {
        result(nil)
      }
    case "getState":
      result(client?.state.rawValue ?? 0)
    case "getTaskId":
      result(client?.taskId)
    case "getRemainingSeconds":
      result(Int(client?.remainingSeconds ?? 0))
    case "getEndReason":
      result(client?.endReason)
    default:
      result(FlutterMethodNotImplemented)
    }
  }

  private func start(_ arguments: Any?, result: @escaping FlutterResult) {
    guard let config = arguments as? [String: Any] else {
      result(FlutterError(
        code: "INVALID_OPTIONS",
        message: "arguments must be a map",
        details: nil
      ))
      return
    }

    do {
      generation += 1
      client?.stop()
      client = nil

      guard
        let rtcMap = config["rtcInfo"] as? [String: Any],
        let appId = asString(rtcMap["appId"]), !appId.isEmpty,
        let userId = asString(rtcMap["userId"]), !userId.isEmpty,
        let userSig = asString(rtcMap["userSig"]), !userSig.isEmpty,
        let persona = asString(config["persona"]), !persona.isEmpty
      else {
        result(FlutterError(
          code: "INVALID_OPTIONS",
          message: "rtcInfo and persona are required",
          details: nil
        ))
        return
      }

      let rtcInfo = TCloudAvatarRtcInfo(
        appId: appId,
        userId: userId,
        userSig: userSig
      )
      let ttsCode = (config["ttsModel"] as? NSNumber)?.intValue ?? 0
      let ttsModel: TCloudAvatarTtsModel = ttsCode == 1 ? .doubao : .qwenOmni
      let options = TCloudAvatarOptions(
        rtcInfo: rtcInfo,
        persona: persona,
        ttsModel: ttsModel
      )

      if let resourceId = asString(config["resourceId"]), !resourceId.isEmpty {
        options.resourceId = resourceId
      } else if let imageUrl = asString(config["imageUrl"]), !imageUrl.isEmpty {
        options.imageUrl = imageUrl
      }
      if let welcome = asString(config["welcomeMessage"]), !welcome.isEmpty {
        options.welcomeMessage = welcome
      }
      if let voiceId = asString(config["voiceId"]), !voiceId.isEmpty {
        options.voiceId = voiceId
      }
      if let voiceResourceId = asString(config["voiceResourceId"]),
         !voiceResourceId.isEmpty {
        options.voiceResourceId = voiceResourceId
      }
      if let temperature = config["llmTemperature"] as? NSNumber {
        options.llmTemperature = temperature
      }
      if let maxTokens = config["llmMaxTokens"] as? NSNumber {
        options.llmMaxTokens = maxTokens
      }
      if let resolution = asString(config["resolution"]), !resolution.isEmpty {
        options.resolution = nativeResolution(resolution)
      }
      let moderation = asString(config["moderationLevel"]) ?? "STRICT"
      options.moderationLevel = moderation == "OFF" ? .off : .strict
      let region = (config["region"] as? NSNumber)?.intValue ?? 0
      options.region =
        TCloudAvatarRegion(rawValue: region) ?? TCloudAvatarRegion(rawValue: 0)!
      options.callbackQueue = DispatchQueue.main

      guard let newClient = TCloudAvatar.createAvatarClient(options) else {
        result(FlutterError(
          code: "INVALID_OPTIONS",
          message: "createAvatarClient returned nil",
          details: nil
        ))
        return
      }
      client = newClient

      let taskGeneration = generation
      newClient.onStateChangeListener = { [weak self, weak newClient] state, endReason in
        guard let self = self,
              let newClient = newClient,
              taskGeneration == self.generation
        else { return }
        self.emit([
          "type": "state",
          "state": state.rawValue,
          "endReason": endReason,
        ])
        if state == .active, let join = newClient.joinInfo {
          self.emit(self.joinMap(join))
        }
      }
      newClient.onErrorListener = { [weak self] message, error in
        guard let self = self, taskGeneration == self.generation else { return }
        var event: [String: Any] = ["type": "error", "message": message]
        event["code"] = error.code.rawValue
        event["retryable"] = error.isRetryable
        if let detail = error.detail {
          event["detail"] = detail
        }
        self.emit(event)
      }
      if (config["enableLog"] as? Bool) == true {
        newClient.logger = { [weak self] line in
          guard let self = self, taskGeneration == self.generation else { return }
          self.emit(["type": "log", "message": line])
        }
      }

      newClient.start()
      result(nil)
    } catch {
      result(FlutterError(
        code: "START_FAILED",
        message: error.localizedDescription,
        details: nil
      ))
    }
  }

  private func command(
    _ method: String,
    arguments: Any?,
    result: @escaping FlutterResult
  ) {
    guard let client = client else {
      result(FlutterError(
        code: "NOT_STARTED",
        message: "avatar client is not started",
        details: nil
      ))
      return
    }
    let text = asString(arguments) ?? ""
    let update: TCloudAvatarUpdateResult
    switch method {
    case "speak":
      update = client.speak(text)
    case "sendText":
      if let map = arguments as? [String: Any] {
        let text = asString(map["text"]) ?? ""
        let action = map["action"] as? NSNumber
        update = client.sendText(text, action: action)
      } else {
        update = client.sendText(asString(arguments) ?? "", action: nil)
      }
    case "action":
      update = client.action(text)
    case "interrupt":
      update = client.interrupt()
    case "updatePersona":
      update = client.updatePersona(text)
    case "updateVoice":
      update = client.updateVoice(text)
    case "resetPose":
      update = client.resetPose()
    default:
      result(FlutterMethodNotImplemented)
      return
    }
    result(updateResultName(update))
  }

  private func updateSession(_ arguments: Any?, result: @escaping FlutterResult) {
    guard let client = client else {
      result(FlutterError(
        code: "NOT_STARTED",
        message: "avatar client is not started",
        details: nil
      ))
      return
    }
    guard let map = arguments as? [String: Any] else {
      result(FlutterError(
        code: "INVALID_ARGUMENTS",
        message: "updateSession expects a map",
        details: nil
      ))
      return
    }
    let update = TCloudAvatarSessionUpdate()
    update.persona = asString(map["persona"])
    update.voiceId = asString(map["voiceId"])
    update.voiceResourceId = asString(map["voiceResourceId"])
    if let llm = map["llmConfig"] as? [String: Any] {
      let config = TCloudAvatarLlmConfig()
      config.temperature = llm["temperature"] as? NSNumber
      config.maxTokens = llm["maxTokens"] as? NSNumber
      update.llmConfig = config
    }
    result(updateResultName(client.updateSession(update)))
  }

  private func switchAvatar(_ arguments: Any?, result: @escaping FlutterResult) {
    guard let client = client else {
      result(FlutterError(
        code: "NOT_STARTED",
        message: "avatar client is not started",
        details: nil
      ))
      return
    }
    guard
      let args = arguments as? [String: Any],
      let resourceId = asString(args["resourceId"])
    else {
      result(FlutterError(
        code: "INVALID_ARGUMENTS",
        message: "resourceId is required",
        details: nil
      ))
      return
    }
    let videos = (args["videoUrls"] as? [String]) ?? []
    let update = client.switchAvatar(resourceId, videos: videos)
    result(updateResultName(update))
  }

  private func disposeClient() {
    generation += 1
    client?.stop()
    client = nil
  }

  private func emit(_ event: [String: Any]) {
    let send: () -> Void = { [weak self] in
      _ = self?.eventSink?(event)
    }
    if Thread.isMainThread {
      send()
    } else {
      DispatchQueue.main.async(execute: send)
    }
  }

  private func joinMap(_ join: TCloudAvatarJoinInfo) -> [String: Any] {
    return [
      "type": "joinInfo",
      "appId": join.appId,
      "channelId": join.channelId,
      "userId": join.userId,
      "token": join.token,
      "tokenExpireAt": Int(join.tokenExpireAt),
    ]
  }

  private func updateResultName(_ update: TCloudAvatarUpdateResult) -> String {
    switch update {
    case .accepted:
      return "ACCEPTED"
    case .notReady:
      return "NOT_READY"
    case .rejected:
      return "REJECTED"
    case .released:
      return "RELEASED"
    @unknown default:
      return "REJECTED"
    }
  }

  private func nativeResolution(_ value: String) -> String {
    switch value {
    case "P720":
      return TCloudAvatarResolution720p
    case "P1080":
      return TCloudAvatarResolution1080p
    case "P2K":
      return TCloudAvatarResolution2K
    default:
      return value
    }
  }

  private func asString(_ value: Any?) -> String? {
    if let string = value as? String {
      return string
    }
    if let number = value as? NSNumber {
      return number.stringValue
    }
    return nil
  }
}
