package com.tencent.cloudavatar.flutter;

import android.os.Handler;
import android.os.Looper;

import androidx.annotation.NonNull;

import com.tencent.cloudavatar.TCloudAvatar;
import com.tencent.cloudavatar.TCloudAvatarClient;
import com.tencent.cloudavatar.TCloudAvatarError;
import com.tencent.cloudavatar.TCloudAvatarJoinInfo;
import com.tencent.cloudavatar.TCloudAvatarLlmConfig;
import com.tencent.cloudavatar.TCloudAvatarModerationLevel;
import com.tencent.cloudavatar.TCloudAvatarOptions;
import com.tencent.cloudavatar.TCloudAvatarRegion;
import com.tencent.cloudavatar.TCloudAvatarResolution;
import com.tencent.cloudavatar.TCloudAvatarRtcInfo;
import com.tencent.cloudavatar.TCloudAvatarSessionUpdate;
import com.tencent.cloudavatar.TCloudAvatarTaskState;
import com.tencent.cloudavatar.TCloudAvatarTtsModel;
import com.tencent.cloudavatar.TCloudAvatarUpdateResult;

import java.util.ArrayList;
import java.util.HashMap;
import java.util.List;
import java.util.Map;

import io.flutter.embedding.engine.plugins.FlutterPlugin;
import io.flutter.plugin.common.EventChannel;
import io.flutter.plugin.common.MethodCall;
import io.flutter.plugin.common.MethodChannel;

/**
 * Flutter bridge for the TCloud Avatar Android SDK, control plane only.
 *
 * A video container is intentionally never set, so the native SDK never
 * touches TRTC. The host joins the room itself using {@code getJoinInfo()}.
 */
public class TCloudAvatarPlugin
        implements FlutterPlugin, MethodChannel.MethodCallHandler, EventChannel.StreamHandler {

    private MethodChannel methodChannel;
    private EventChannel eventChannel;
    private EventChannel.EventSink eventSink;

    private TCloudAvatarClient client;
    private volatile long generation = 0;

    private final Handler mainHandler = new Handler(Looper.getMainLooper());

    @Override
    public void onAttachedToEngine(@NonNull FlutterPluginBinding binding) {
        methodChannel =
                new MethodChannel(binding.getBinaryMessenger(), "tcloud_avatar/methods");
        methodChannel.setMethodCallHandler(this);

        eventChannel =
                new EventChannel(binding.getBinaryMessenger(), "tcloud_avatar/events");
        eventChannel.setStreamHandler(this);
    }

    @Override
    public void onDetachedFromEngine(@NonNull FlutterPluginBinding binding) {
        generation++;
        if (client != null) {
            client.stop();
            client = null;
        }
        if (methodChannel != null) {
            methodChannel.setMethodCallHandler(null);
            methodChannel = null;
        }
        if (eventChannel != null) {
            eventChannel.setStreamHandler(null);
            eventChannel = null;
        }
        eventSink = null;
    }

    @Override
    public void onListen(Object arguments, EventChannel.EventSink events) {
        eventSink = events;
    }

    @Override
    public void onCancel(Object arguments) {
        eventSink = null;
    }

    @Override
    public void onMethodCall(@NonNull MethodCall call, @NonNull MethodChannel.Result result) {
        switch (call.method) {
            case "start":
                start(call.arguments, result);
                break;
            case "stop":
                stopTask(result);
                break;
            case "dispose":
                disposeTask(result);
                break;
            case "speak":
            case "sendText":
            case "action":
            case "interrupt":
            case "updatePersona":
            case "updateVoice":
            case "resetPose":
                command(call.method, call.arguments, result);
                break;
            case "updateSession":
                updateSession(call.arguments, result);
                break;
            case "switchAvatar":
                switchAvatar(call.arguments, result);
                break;
            case "getJoinInfo":
                result.success(joinInfoMap(client == null ? null : client.getJoinInfo()));
                break;
            case "getState":
                result.success(client == null || client.getState() == null
                        ? TCloudAvatarTaskState.IDLE.getCode()
                        : client.getState().getCode());
                break;
            case "getTaskId":
                result.success(client == null ? null : client.getTaskId());
                break;
            case "getRemainingSeconds":
                result.success(client == null ? 0L : client.getRemainingSeconds());
                break;
            case "getEndReason":
                result.success(client == null ? null : client.getEndReason());
                break;
            default:
                result.notImplemented();
                break;
        }
    }

    private void start(Object arguments, MethodChannel.Result result) {
        if (!(arguments instanceof Map)) {
            result.error("INVALID_OPTIONS", "arguments must be a map", null);
            return;
        }
        final Map<?, ?> config = (Map<?, ?>) arguments;
        try {
            // Make sure a previous task from a hot restart does not keep billing.
            generation++;
            if (client != null) {
                client.stop();
                client = null;
            }

            final TCloudAvatarOptions options = buildOptions(config);
            final TCloudAvatarClient newClient = TCloudAvatar.createAvatarClient(options);
            if (newClient == null) {
                result.error("INVALID_OPTIONS", "createAvatarClient returned null", null);
                return;
            }

            final long taskGeneration = ++generation;
            client = newClient;

            newClient.setOnStateChangeListener((state, endReason) -> {
                if (taskGeneration != generation) return;
                Map<String, Object> event = new HashMap<>();
                event.put("type", "state");
                event.put("state", state == null ? 0 : state.getCode());
                event.put("endReason", endReason);
                emit(event);

                if (state == TCloudAvatarTaskState.ACTIVE) {
                    TCloudAvatarJoinInfo joinInfo =
                            newClient.getJoinInfo();
                    if (joinInfo != null) {
                        emit(joinInfoMapInternal(joinInfo));
                    }
                }
            });

            newClient.setOnErrorListener((message, error) -> {
                if (taskGeneration != generation) return;
                Map<String, Object> event = new HashMap<>();
                event.put("type", "error");
                event.put("message", message);
                if (error != null) {
                    event.put("code", error.getCode() == null ? -1 : error.getCode().getCode());
                    event.put("retryable", error.isRetryable());
                    event.put("detail", error.getDetail());
                } else {
                    event.put("code", -1);
                    event.put("retryable", false);
                }
                emit(event);
            });

            if (asBoolean(config.get("enableLog"))) {
                newClient.setLogger(line -> {
                    if (taskGeneration != generation) return;
                    Map<String, Object> event = new HashMap<>();
                    event.put("type", "log");
                    event.put("message", line);
                    emit(event);
                });
            }

            newClient.start();
            result.success(null);
        } catch (Throwable t) {
            result.error("START_FAILED", String.valueOf(t.getMessage()), null);
        }
    }

    private TCloudAvatarOptions buildOptions(Map<?, ?> config) {
        Map<?, ?> rtc = config.get("rtcInfo") instanceof Map
                ? (Map<?, ?>) config.get("rtcInfo")
                : new HashMap<>();

        TCloudAvatarRtcInfo rtcInfo = new TCloudAvatarRtcInfo()
                .setAppId(asString(rtc.get("appId")))
                .setUserId(asString(rtc.get("userId")))
                .setUserSig(asString(rtc.get("userSig")));

        int ttsModelCode = asInt(config.get("ttsModel"), 0);
        TCloudAvatarTtsModel ttsModel = ttsModelCode == 1
                ? TCloudAvatarTtsModel.DOUBAO
                : TCloudAvatarTtsModel.QWEN_OMNI;

        TCloudAvatarOptions options = new TCloudAvatarOptions()
                .setRtcInfo(rtcInfo)
                .setPersona(asString(config.get("persona")))
                .setTtsModel(ttsModel);

        String resourceId = asString(config.get("resourceId"));
        String imageUrl = asString(config.get("imageUrl"));
        if (resourceId != null && !resourceId.isEmpty()) {
            options.setResourceId(resourceId);
        } else if (imageUrl != null && !imageUrl.isEmpty()) {
            options.setImageUrl(imageUrl);
        }

        String welcome = asString(config.get("welcomeMessage"));
        if (welcome != null && !welcome.isEmpty()) {
            options.setWelcomeMessage(welcome);
        }

        String voiceId = asString(config.get("voiceId"));
        if (voiceId != null && !voiceId.isEmpty()) {
            options.setVoiceId(voiceId);
        }
        String voiceResourceId = asString(config.get("voiceResourceId"));
        if (voiceResourceId != null && !voiceResourceId.isEmpty()) {
            options.setVoiceResourceId(voiceResourceId);
        }

        Object temperature = config.get("llmTemperature");
        if (temperature instanceof Number) {
            options.setLlmTemperature(((Number) temperature).doubleValue());
        }
        Object maxTokens = config.get("llmMaxTokens");
        if (maxTokens instanceof Number) {
            options.setLlmMaxTokens(((Number) maxTokens).intValue());
        }

        String resolution = asString(config.get("resolution"));
        if (resolution != null && !resolution.isEmpty()) {
            options.setResolution(TCloudAvatarResolution.valueOf(resolution));
        }

        String moderation = asString(config.get("moderationLevel"));
        if (moderation != null && !moderation.isEmpty()) {
            options.setModerationLevel(
                    TCloudAvatarModerationLevel.valueOf(moderation));
        }

        options.setRegion(asInt(config.get("region"), 0) == 1
                ? TCloudAvatarRegion.GLOBAL
                : TCloudAvatarRegion.CN);

        return options;
    }

    private void command(String method, Object arguments, MethodChannel.Result result) {
        if (client == null) {
            result.error("NOT_STARTED", "avatar client is not started", null);
            return;
        }
        try {
            TCloudAvatarUpdateResult updateResult;
            switch (method) {
                case "speak":
                    updateResult = client.speak(asString(arguments));
                    break;
                case "sendText": {
                    Boolean action = null;
                    String text;
                    if (arguments instanceof Map) {
                        Map<?, ?> map = (Map<?, ?>) arguments;
                        text = asString(map.get("text"));
                        Object a = map.get("action");
                        if (a instanceof Boolean) action = (Boolean) a;
                    } else {
                        text = asString(arguments);
                    }
                    updateResult = client.sendText(text, action);
                    break;
                }
                case "action":
                    updateResult = client.action(asString(arguments));
                    break;
                case "interrupt":
                    updateResult = client.interrupt();
                    break;
                case "updatePersona":
                    updateResult = client.updatePersona(asString(arguments));
                    break;
                case "updateVoice":
                    updateResult = client.updateVoice(asString(arguments));
                    break;
                case "resetPose":
                    updateResult = client.resetPose();
                    break;
                default:
                    result.notImplemented();
                    return;
            }
            result.success(updateResult == null ? null : updateResult.name());
        } catch (Throwable t) {
            result.error("COMMAND_FAILED", String.valueOf(t.getMessage()), null);
        }
    }

    private void updateSession(Object arguments, MethodChannel.Result result) {
        if (client == null) {
            result.error("NOT_STARTED", "avatar client is not started", null);
            return;
        }
        if (!(arguments instanceof Map)) {
            result.error("INVALID_ARGUMENTS", "updateSession expects a map", null);
            return;
        }
        try {
            Map<?, ?> map = (Map<?, ?>) arguments;
            TCloudAvatarSessionUpdate update = new TCloudAvatarSessionUpdate();
            update.setPersona(asString(map.get("persona")));
            update.setVoiceId(asString(map.get("voiceId")));
            update.setVoiceResourceId(asString(map.get("voiceResourceId")));
            Object llm = map.get("llmConfig");
            if (llm instanceof Map) {
                Map<?, ?> llmMap = (Map<?, ?>) llm;
                TCloudAvatarLlmConfig config = new TCloudAvatarLlmConfig();
                Object temperature = llmMap.get("temperature");
                if (temperature instanceof Number) {
                    config.setTemperature(((Number) temperature).doubleValue());
                }
                Object maxTokens = llmMap.get("maxTokens");
                if (maxTokens instanceof Number) {
                    config.setMaxTokens(((Number) maxTokens).intValue());
                }
                update.setLlmConfig(config);
            }
            TCloudAvatarUpdateResult updateResult = client.updateSession(update);
            result.success(updateResult == null ? null : updateResult.name());
        } catch (Throwable t) {
            result.error("COMMAND_FAILED", String.valueOf(t.getMessage()), null);
        }
    }

    private void switchAvatar(Object arguments, MethodChannel.Result result) {
        if (client == null) {
            result.error("NOT_STARTED", "avatar client is not started", null);
            return;
        }
        if (!(arguments instanceof Map)) {
            result.error("INVALID_ARGUMENTS", "arguments must be a map", null);
            return;
        }
        try {
            Map<?, ?> args = (Map<?, ?>) arguments;
            String resourceId = asString(args.get("resourceId"));
            List<String> videoUrls = new ArrayList<>();
            Object rawUrls = args.get("videoUrls");
            if (rawUrls instanceof List) {
                for (Object item : (List<?>) rawUrls) {
                    if (item != null) videoUrls.add(String.valueOf(item));
                }
            }
            TCloudAvatarUpdateResult updateResult =
                    client.switchAvatar(resourceId, videoUrls);
            result.success(updateResult == null ? null : updateResult.name());
        } catch (Throwable t) {
            result.error("COMMAND_FAILED", String.valueOf(t.getMessage()), null);
        }
    }

    private void stopTask(MethodChannel.Result result) {
        if (client != null) {
            client.stop();
        }
        result.success(null);
    }

    private void disposeTask(MethodChannel.Result result) {
        generation++;
        if (client != null) {
            client.stop();
            client = null;
        }
        result.success(null);
    }

    private void emit(Map<String, Object> event) {
        mainHandler.post(() -> {
            if (eventSink != null) {
                eventSink.success(event);
            }
        });
    }

    private static Map<String, Object> joinInfoMap(TCloudAvatarJoinInfo joinInfo) {
        if (joinInfo == null) return null;
        return joinInfoMapInternal(joinInfo);
    }

    private static Map<String, Object> joinInfoMapInternal(TCloudAvatarJoinInfo joinInfo) {
        Map<String, Object> map = new HashMap<>();
        map.put("type", "joinInfo");
        map.put("appId", joinInfo.getAppId());
        map.put("channelId", joinInfo.getChannelId());
        map.put("userId", joinInfo.getUserId());
        map.put("token", joinInfo.getToken());
        map.put("tokenExpireAt", joinInfo.getTokenExpireAt());
        return map;
    }

    private static String asString(Object value) {
        return value == null ? null : String.valueOf(value);
    }

    private static int asInt(Object value, int fallback) {
        return value instanceof Number ? ((Number) value).intValue() : fallback;
    }

    private static boolean asBoolean(Object value) {
        return value instanceof Boolean && (Boolean) value;
    }
}
