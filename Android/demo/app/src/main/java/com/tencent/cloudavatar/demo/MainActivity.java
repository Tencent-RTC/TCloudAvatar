package com.tencent.cloudavatar.demo;

import android.Manifest;
import android.content.pm.PackageManager;
import android.os.Bundle;
import android.graphics.drawable.ColorDrawable;
import android.util.Log;
import android.view.View;
import android.view.inputmethod.EditorInfo;
import android.view.inputmethod.InputMethodManager;
import android.widget.ArrayAdapter;
import android.widget.Button;
import android.widget.EditText;
import android.widget.FrameLayout;
import android.widget.LinearLayout;
import android.widget.Spinner;
import android.widget.TextView;
import android.widget.Toast;

import androidx.annotation.NonNull;
import androidx.appcompat.app.AppCompatActivity;
import androidx.core.app.ActivityCompat;
import androidx.core.content.ContextCompat;

import com.tencent.cloudavatar.TCloudAvatar;
import com.tencent.cloudavatar.TCloudAvatarClient;
import com.tencent.cloudavatar.TCloudAvatarError;
import com.tencent.cloudavatar.TCloudAvatarJoinInfo;
import com.tencent.cloudavatar.TCloudAvatarOptions;
import com.tencent.cloudavatar.TCloudAvatarRtcInfo;
import com.tencent.cloudavatar.TCloudAvatarTaskState;
import com.tencent.cloudavatar.TCloudAvatarTtsModel;
import com.tencent.cloudavatar.TCloudAvatarUpdateResult;

/**
 * 数字人 Avatar Android Demo。
 *
 * 顺序：创建任务 → 等 `ACTIVE` → 用创建响应下发的进房信息加入房间、订阅远端画面、
 * 开本地麦克风 → 用指令驱动数字人 → `stop()` 结束计费。
 *
 * ⚠️ 控制面凭证（SDKAppID + userId + userSig）和进房凭证（JoinInfo）是**两把钥匙**：
 *    前者由本机根据 SecretKey 签出来，只用于控制面请求；后者由服务端下发，只用于进房。
 *
 * ⚠️ **SecretKey 只在本机用于签名，不会上传。** 生产环境请放到业务服务器上算。
 */
public class MainActivity extends AppCompatActivity {

    private static final int REQ_PERMISSION = 1001;
    private static final String[] PROVIDERS = {"doubao", "qwen_omni"};
    /** 留空时按语音模型补推荐音色：服务端要求 TTSConfig 至少提供 VoiceId 或 ResourceId。 */
    private static final String DEFAULT_VOICE_DOUBAO = "zh_female_vv_uranus_bigtts"; // Vivi 2.0
    private static final String DEFAULT_VOICE_QWEN = "Tina";                         // 甜甜 Tina

    private EditText editAppId;
    private EditText editSecret;
    private EditText editPersona;
    private EditText editImage;
    private EditText editVoice;
    private EditText editCommand;
    private Spinner spinnerProvider;
    private Button btnStart;
    private Button btnStop;
    private Button btnSpeak;
    private Button btnText;
    private Button btnAction;
    private Button btnInterrupt;
    private Button btnMic;
    private Button btnCamera;
    private TextView videoPlaceholder;
    private TextView statePill;
    private TextView roomLabel;
    private TextView btnToggleConfig;
    private LinearLayout configFields;
    private FrameLayout remoteContainer;
    private FrameLayout cameraContainer;

    private TCloudAvatarClient client;
    private boolean micMuted;
    private boolean cameraEnabled;

    @Override
    protected void onCreate(Bundle savedInstanceState) {
        super.onCreate(savedInstanceState);
        setContentView(R.layout.activity_main);

        editAppId = findViewById(R.id.edit_appid);
        editSecret = findViewById(R.id.edit_secret);
        editPersona = findViewById(R.id.edit_persona);
        editImage = findViewById(R.id.edit_image);
        editVoice = findViewById(R.id.edit_voice);
        editCommand = findViewById(R.id.edit_command);
        spinnerProvider = findViewById(R.id.spinner_provider);
        btnStart = findViewById(R.id.btn_start);
        btnStop = findViewById(R.id.btn_stop);
        btnSpeak = findViewById(R.id.btn_speak);
        btnText = findViewById(R.id.btn_text);
        btnAction = findViewById(R.id.btn_action);
        btnInterrupt = findViewById(R.id.btn_interrupt);
        btnMic = findViewById(R.id.btn_mic);
        btnCamera = findViewById(R.id.btn_camera);
        videoPlaceholder = findViewById(R.id.video_placeholder);
        statePill = findViewById(R.id.state_pill);
        roomLabel = findViewById(R.id.room_label);
        btnToggleConfig = findViewById(R.id.btn_toggle_config);
        configFields = findViewById(R.id.config_fields);
        remoteContainer = findViewById(R.id.remote_view);
        cameraContainer = findViewById(R.id.camera_view);

        editPersona.setText(BuildConfig.DEMO_PERSONA.isEmpty()
                ? "你是甜甜 Tina，声音温暖亲切，回答问题简洁有条理。" : BuildConfig.DEMO_PERSONA);
        editCommand.setText(R.string.default_command);

        // 测试配置预填：值来自不入库的 demo.properties，构建时注入
        if (!BuildConfig.DEMO_APP_ID.isEmpty()) editAppId.setText(BuildConfig.DEMO_APP_ID);
        if (!BuildConfig.DEMO_SECRET_KEY.isEmpty()) editSecret.setText(BuildConfig.DEMO_SECRET_KEY);
        if (!BuildConfig.DEMO_IMAGE_URI.isEmpty()) editImage.setText(BuildConfig.DEMO_IMAGE_URI);
        if (!BuildConfig.DEMO_VOICE_ID.isEmpty()) editVoice.setText(BuildConfig.DEMO_VOICE_ID);

        ArrayAdapter<String> adapter = new ArrayAdapter<>(this,
                R.layout.item_spinner, PROVIDERS);
        adapter.setDropDownViewResource(R.layout.item_spinner);
        spinnerProvider.setAdapter(adapter);
        spinnerProvider.setPopupBackgroundDrawable(new ColorDrawable(0xFF22262F));

        boolean showConfig = BuildConfig.DEMO_APP_ID.isEmpty();
        configFields.setVisibility(showConfig ? View.VISIBLE : View.GONE);
        btnToggleConfig.setText(showConfig ? R.string.btn_collapse : R.string.btn_expand);
        btnToggleConfig.setOnClickListener(v -> {
            boolean show = configFields.getVisibility() != View.VISIBLE;
            configFields.setVisibility(show ? View.VISIBLE : View.GONE);
            btnToggleConfig.setText(show ? R.string.btn_collapse : R.string.btn_expand);
        });
        for (int i = 0; i < PROVIDERS.length; i++) {
            if (PROVIDERS[i].equals(BuildConfig.DEMO_TTS_PROVIDER)) {
                spinnerProvider.setSelection(i);
                break;
            }
        }

        setDoneAction(editAppId);
        setDoneAction(editSecret);
        setDoneAction(editImage);
        setDoneAction(editPersona);
        setDoneAction(editVoice);
        setDoneAction(editCommand);
        btnStart.setOnClickListener(v -> startDemo());
        btnStop.setOnClickListener(v -> stopDemo());
        btnSpeak.setOnClickListener(v -> doSpeak());
        btnText.setOnClickListener(v -> doChat());
        btnAction.setOnClickListener(v -> doAction());
        btnInterrupt.setOnClickListener(v -> doInterrupt());
        btnMic.setOnClickListener(v -> doToggleMic());
        btnCamera.setOnClickListener(v -> doToggleCamera());

        setCommandButtonsEnabled(false);
        setButtonEnabled(btnStop, false);
        updateOverlay("idle");

        if (!hasMicPermission() || !hasCameraPermission()) {
            ActivityCompat.requestPermissions(this,
                    new String[]{Manifest.permission.RECORD_AUDIO, Manifest.permission.CAMERA},
                    REQ_PERMISSION);
        }
    }

    private boolean hasMicPermission() {
        return ContextCompat.checkSelfPermission(this, Manifest.permission.RECORD_AUDIO)
                == PackageManager.PERMISSION_GRANTED;
    }

    private boolean hasCameraPermission() {
        return ContextCompat.checkSelfPermission(this, Manifest.permission.CAMERA)
                == PackageManager.PERMISSION_GRANTED;
    }

    @Override
    public void onRequestPermissionsResult(int requestCode, @NonNull String[] permissions,
                                           @NonNull int[] grantResults) {
        super.onRequestPermissionsResult(requestCode, permissions, grantResults);
        if (requestCode == REQ_PERMISSION
                && (!hasMicPermission() || !hasCameraPermission())) {
            toast(getString(R.string.toast_permission_required));
        }
    }

    /* ============================ 开始 ============================ */

    private void startDemo() {
        String appIdText = editAppId.getText().toString().trim();
        String secret = editSecret.getText().toString().trim();
        String persona = editPersona.getText().toString().trim();
        String imageUri = editImage.getText().toString().trim();
        String avatarId = BuildConfig.DEMO_AVATAR_ID;
        // 形象二选一：页面上填了 URL 就优先用它；否则用配置里的资产库形象 ID
        if (imageUri.isEmpty()) imageUri = "";
        boolean hasImage = !imageUri.isEmpty();
        boolean hasAvatarId = !avatarId.isEmpty();
        if (appIdText.isEmpty() || secret.isEmpty() || persona.isEmpty()
                || (!hasImage && !hasAvatarId)) {
            toast(getString(R.string.toast_credentials_required));
            return;
        }

        int sdkAppId;
        try {
            sdkAppId = Integer.parseInt(appIdText);
        } catch (NumberFormatException e) {
            toast(getString(R.string.toast_credentials_required));
            return;
        }

        // 控制面身份：本机签一把 userSig，只用于控制面请求
        String controlUserId = "user_" + (System.currentTimeMillis() % 1000000);
        String userSig = GenerateTestUserSig.genTestUserSig(sdkAppId, controlUserId, secret);

        TCloudAvatarTtsModel model = "qwen_omni".equals(PROVIDERS[spinnerProvider.getSelectedItemPosition()])
                ? TCloudAvatarTtsModel.QWEN_OMNI : TCloudAvatarTtsModel.DOUBAO;
        TCloudAvatarOptions options = new TCloudAvatarOptions()
                .setRtcInfo(new TCloudAvatarRtcInfo()
                        .setAppId(String.valueOf(sdkAppId))
                        .setUserId(controlUserId)
                        .setUserSig(userSig))
                .setPersona(persona)
                .setWelcomeMessage("热情打招呼")
                .setTtsModel(model)
                .setVideoContainer(remoteContainer)
                .setCameraContainer(cameraContainer);

        if (hasImage) {
            options.setImageUrl(imageUri);
        } else {
            options.setResourceId(avatarId);
        }

        String voiceId = editVoice.getText().toString().trim();
        if (voiceId.isEmpty()) {
            voiceId = model == TCloudAvatarTtsModel.QWEN_OMNI
                    ? DEFAULT_VOICE_QWEN : DEFAULT_VOICE_DOUBAO;
        }
        options.setVoiceId(voiceId);

        TCloudAvatarClient newClient = TCloudAvatar.createAvatarClient(options);
        if (newClient == null) {
            log(getString(R.string.log_create_failed));
            toast(getString(R.string.log_create_failed));
            return;
        }
        client = newClient;

        client.setOnStateChangeListener((state, endReason) -> runOnUiThread(() -> {
            String reason = endReason == null || endReason.isEmpty() ? "" : " (" + endReason + ")";
            log(getString(R.string.log_state, state.getValue(), reason));
            updateOverlay(state.getValue());
            if (state == TCloudAvatarTaskState.ACTIVE) {
                setCommandButtonsEnabled(true);
                setButtonEnabled(btnStop, true);
                videoPlaceholder.setVisibility(View.GONE);
            } else if (state == TCloudAvatarTaskState.ENDED
                    || state == TCloudAvatarTaskState.FAILED) {
                setCommandButtonsEnabled(false);
                setButtonEnabled(btnStop, false);
                setButtonEnabled(btnStart, true);
                videoPlaceholder.setText(R.string.placeholder_waiting);
                videoPlaceholder.setVisibility(View.VISIBLE);
                micMuted = false;
                btnMic.setText(R.string.btn_mic);
                cameraEnabled = false;
                cameraContainer.setVisibility(View.GONE);
                btnCamera.setText(R.string.btn_camera);
                if (state == TCloudAvatarTaskState.ENDED) {
                    log(getString(R.string.log_ended,
                            endReason == null ? "" : endReason));
                }
            }
        }));
        client.setOnErrorListener((message, error) -> runOnUiThread(() -> {
            log(getString(R.string.log_sdk_error,
                    message,
                    error.getCode() == null ? -1 : error.getCode().getCode(),
                    error.isRetryable()));
            toast(message);
        }));
        client.setLogger(message -> runOnUiThread(() ->
                log(getString(R.string.log_sdk_line, message))));

        setButtonEnabled(btnStart, false);
        setButtonEnabled(btnStop, true);
        setCommandButtonsEnabled(false);
        client.start();
    }

    /* ============================ 指令 ============================ */

    private void doSpeak() {
        String text = commandText();
        if (text == null || client == null) return;
        TCloudAvatarUpdateResult r = client.speak(text);
        log(getString(R.string.log_update_result, "speak", r.name()));
        if (r == TCloudAvatarUpdateResult.REJECTED) toast(getString(R.string.log_provider_hint));
    }

    private void doChat() {
        String text = commandText();
        if (text == null || client == null) return;
        TCloudAvatarUpdateResult r = client.sendText(text);
        log(getString(R.string.log_update_result, "sendText", r.name()));
        if (r == TCloudAvatarUpdateResult.REJECTED) toast(getString(R.string.log_provider_hint));
    }

    private void doAction() {
        String text = commandText();
        if (text == null || client == null) return;
        TCloudAvatarUpdateResult r = client.action(text);
        log(getString(R.string.log_update_result, "action", r.name()));
    }

    private void doInterrupt() {
        if (client == null) return;
        TCloudAvatarUpdateResult r = client.interrupt();
        log(getString(R.string.log_update_result, "interrupt", r.name()));
    }

    private String commandText() {
        String text = editCommand.getText().toString().trim();
        if (text.isEmpty()) {
            toast(getString(R.string.toast_command_required));
            return null;
        }
        return text;
    }

    /* ============================ 结束 ============================ */

    private void stopDemo() {
        if (client != null) {
            client.stop();
            log(getString(R.string.log_stop_requested));
        }
        setButtonEnabled(btnStop, false);
        setCommandButtonsEnabled(false);
    }

    private void doToggleMic() {
        if (client == null) return;
        micMuted = !micMuted;
        client.setMicrophoneMuted(micMuted, new com.tencent.cloudavatar.TCloudAvatarActionResultListener() {
            @Override
            public void onSuccess() {
                btnMic.setText(micMuted ? R.string.btn_mic_unmute : R.string.btn_mic);
                toast(micMuted ? "已静音" : "麦克风已开启");
            }

            @Override
            public void onError(String message, TCloudAvatarError error) {
                micMuted = !micMuted;
                toast(message);
            }
        });
    }

    private void doToggleCamera() {
        if (client == null) return;
        cameraEnabled = !cameraEnabled;
        client.setCameraEnabled(cameraEnabled, new com.tencent.cloudavatar.TCloudAvatarActionResultListener() {
            @Override
            public void onSuccess() {
                cameraContainer.setVisibility(cameraEnabled ? View.VISIBLE : View.GONE);
                btnCamera.setText(cameraEnabled ? R.string.btn_camera_off : R.string.btn_camera);
                toast(cameraEnabled ? "摄像头已开启" : "摄像头已关闭");
            }

            @Override
            public void onError(String message, TCloudAvatarError error) {
                cameraEnabled = !cameraEnabled;
                toast(message);
            }
        });
    }

    /* ============================ 工具 ============================ */

    private void setCommandButtonsEnabled(boolean enabled) {
        setButtonEnabled(btnSpeak, enabled);
        setButtonEnabled(btnText, enabled);
        setButtonEnabled(btnAction, enabled);
        setButtonEnabled(btnInterrupt, enabled);
    }

    private void setButtonEnabled(Button button, boolean enabled) {
        button.setEnabled(enabled);
        button.setAlpha(enabled ? 1.0f : 0.42f);
    }

    private void updateOverlay(String state) {
        String room = "-";
        if (client != null && client.getJoinInfo() != null) {
            room = client.getJoinInfo().getChannelId();
        }
        statePill.setText(state);
        roomLabel.setText(getString(R.string.room_format, room));

        int pillBackground = R.drawable.bg_pill_state;
        int pillText = 0xFF3DDC97;
        if ("active".equals(state)) {
            pillBackground = R.drawable.bg_pill_active;
            pillText = 0xFF0B0F0C;
        } else if ("failed".equals(state) || "ended".equals(state)) {
            pillBackground = R.drawable.bg_pill_ended;
            pillText = 0xFFFF7A85;
        }
        statePill.setBackgroundResource(pillBackground);
        statePill.setTextColor(pillText);
    }

    /** 诊断日志只进 Logcat，不再显示在界面上。 */
    private void log(String line) {
        Log.i("AvatarDemo", line);
    }

    private void toast(String msg) {
        runOnUiThread(() -> Toast.makeText(this, msg, Toast.LENGTH_SHORT).show());
    }

    @Override
    protected void onDestroy() {
        super.onDestroy();
        if (client != null) client.stop();
    }

    private void setDoneAction(EditText field) {
        if (field == null) return;
        field.setImeOptions(EditorInfo.IME_ACTION_DONE);
        field.setOnEditorActionListener((v, actionId, event) -> {
            if (actionId == EditorInfo.IME_ACTION_DONE) {
                v.clearFocus();
                InputMethodManager imm = (InputMethodManager) getSystemService(INPUT_METHOD_SERVICE);
                if (imm != null) imm.hideSoftInputFromWindow(v.getWindowToken(), 0);
                return true;
            }
            return false;
        });
    }
}
