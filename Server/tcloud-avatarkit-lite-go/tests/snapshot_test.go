package tests

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	avatarkit "github.com/Tencent-RTC/tcloud-avatarkit-lite-go"
	"github.com/Tencent-RTC/tcloud-avatarkit-lite-go/tests/internal/fakeserver"
	"github.com/Tencent-RTC/tcloud-avatarkit-lite-go/wire"
)

// 协议一致性快照（设计文档 §13.3）：把协议文档里的 JSON 示例放在 testdata/*.json，
// 断言「SDK 实际发出的请求与示例字段完全一致（不多不少）」与「SDK 能解析每个示例响应」。
// 这能挡住两类回归：协议加了字段但 SDK 忘了跟，以及 SDK 多发了个字段导致 400。

func loadJSON(t *testing.T, name string) map[string]any {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("testdata", name))
	require.NoError(t, err)
	var m map[string]any
	require.NoError(t, json.Unmarshal(raw, &m))
	return m
}

func mustJSON(t *testing.T, v any) []byte {
	t.Helper()
	b, err := json.Marshal(v)
	require.NoError(t, err)
	return b
}

// stripDynamic 去掉每次请求都会变化的字段，剩下的必须与协议示例逐字段一致。
func stripDynamic(m map[string]any, keys ...string) map[string]any {
	out := make(map[string]any, len(m))
	for k, v := range m {
		out[k] = v
	}
	for _, k := range keys {
		delete(out, k)
	}
	return out
}

func TestSnapshotCreateRequestOwnRTC(t *testing.T) {
	want := loadJSON(t, "create_request_own_rtc.json")["request"].(map[string]any)

	e := newEnv(t)
	e.create(avatarkit.SessionOptions{
		UserID:     "user_001",
		Avatar:     avatarkit.AvatarSpec{Persona: "你是数字人助手", ResourceId: "<avatar-resource-id>"},
		Resolution: avatarkit.Resolution1080P,
		Moderation: avatarkit.ModerationStrict,
		Rtc:        &avatarkit.RtcInfo{RoomId: "room_123", UserId: "effect_user_001"},
		RequestID:  "req-create-001",
	})

	got := e.srv.Creates()[0].Body
	// 动态字段：时间戳与签名。
	gotClean := stripDynamic(got, "Timestamp", "UserSig")
	wantClean := stripDynamic(want, "Timestamp", "UserSig")

	// RtcInfo.Token 由 SDK 现签，同样先剥离再逐字段比对。
	gotRTC := gotClean["Request"].(map[string]any)["RtcInfo"].(map[string]any)
	wantRTC := wantClean["Request"].(map[string]any)["RtcInfo"].(map[string]any)
	gotToken := gotRTC["Token"].(string)
	gotRTC = stripDynamic(gotRTC, "Token")
	wantRTC = stripDynamic(wantRTC, "Token")
	gotClean["Request"].(map[string]any)["RtcInfo"] = gotRTC
	wantClean["Request"].(map[string]any)["RtcInfo"] = wantRTC

	require.Equal(t, wantClean, gotClean, "请求体必须与协议示例字段完全一致")

	// 被剥离的两个字段单独断言：签名是以 UserID 签发的，Token 是以 Rtc.UserId 签发的。
	require.Equal(t, "user_001", decodeUserSig(t, got["UserSig"].(string))["TLS.identifier"])
	require.Equal(t, "effect_user_001", decodeUserSig(t, gotToken)["TLS.identifier"])
}

func TestSnapshotCreateRequestHostedRTC(t *testing.T) {
	want := loadJSON(t, "create_request_hosted_rtc.json")["request"].(map[string]any)

	e := newEnv(t)
	e.create(avatarkit.SessionOptions{
		UserID: "user_001",
		Avatar: avatarkit.AvatarSpec{Persona: "你是数字人助手", ResourceId: "res_001"},
	})
	got := e.srv.Creates()[0].Body["Request"]

	raw := string(mustJSON(t, got))
	require.NotContains(t, raw, "Resolution", "Resolution 为空时该字段省略，服务端按 720p 处理")
	require.NotContains(t, raw, "RtcInfo", "托管 RTC 不带 RtcInfo")
	require.NotContains(t, raw, "Moderation", "Moderation 为空时省略")

	// 协议 §1.4 的示例省略了必填的形象来源，这里只比对它给出的两个字段。
	gotMap := got.(map[string]any)
	require.Equal(t, want["MediaConfig"], gotMap["MediaConfig"], "CallMode 恒为 video")
	require.Equal(t, want["Avatar"].(map[string]any)["Persona"], gotMap["Avatar"].(map[string]any)["Persona"])
	require.Equal(t, "res_001", gotMap["Avatar"].(map[string]any)["ResourceId"], "形象来源必填")
}

func TestSnapshotConnInit(t *testing.T) {
	snap := loadJSON(t, "ws_conn_init.json")

	// ① 请求：SDK 序列化的信封与示例逐字段一致。
	wantReq := snap["request"].(map[string]any)
	raw, err := wire.NewEnvelope(222, 1, wire.TypeConnInit, "<opaque-task-id>",
		wire.ConnInitPayload{RequestID: "req-init-001"})
	require.NoError(t, err)
	var gotReq map[string]any
	require.NoError(t, json.Unmarshal(raw, &gotReq))
	require.Equal(t, wantReq, gotReq)

	// ② 回执：把示例原样回放给 SDK，断言公开类型 LiveInfo 的字段与换算。
	ack := snap["ack"].(map[string]any)
	ackPayload := ack["Payload"].(map[string]any)

	e := newEnv(t)
	e.srv.Hook = func(c *fakeserver.Conn, env wire.Envelope) bool {
		if env.Type != wire.TypeConnInit {
			return false
		}
		_ = c.Reply(env, wire.TypeConnInitAck, ackPayload)
		return true
	}
	s, r := e.startLive()
	live := r.waitState(t, avatarkit.StateLive)
	require.NotNil(t, live.LiveInfo)
	require.Equal(t, time.Unix(1793010800, 0), live.LiveInfo.ExpireTime)
	require.Equal(t, &avatarkit.HostedRtcInfo{
		AppId: "1400000000", RoomId: "room-001", UserId: "rtc-user-001",
		Token: "<rtc-token>", TokenExpireAt: time.Unix(1793010800, 0),
	}, live.LiveInfo.RTC)
	require.NoError(t, s.Close(testCtx(t)))
}

func TestSnapshotModify(t *testing.T) {
	snap := loadJSON(t, "ws_modify.json")

	raw, err := json.Marshal(wire.ResetPoseCmd("req-modify-001"))
	require.NoError(t, err)
	require.JSONEq(t, string(mustJSON(t, snap["reset_pose_request"].(map[string]any)["Payload"])), string(raw))

	raw, err = json.Marshal(wire.TextCmd("req-modify-002", "欢迎来到直播间", wire.OutputVoice))
	require.NoError(t, err)
	require.JSONEq(t, string(mustJSON(t, snap["text_control_request"].(map[string]any)["Payload"])), string(raw))

	// 回执：成功与 OperationTimeout 两种都能解析。
	for _, key := range []string{"reset_pose_ack", "operation_timeout_ack"} {
		var env wire.Envelope
		require.NoError(t, json.Unmarshal(mustJSON(t, snap[key]), &env))
		require.Equal(t, wire.TypeModifyAck, env.Type)
		var p wire.ModifyAckPayload
		require.NoError(t, env.DecodePayload(&p))
		if key == "reset_pose_ack" {
			require.Nil(t, p.Error)
			require.Equal(t, wire.StatusOnLive, p.Status)
		} else {
			require.NotNil(t, p.Error)
			require.Equal(t, "OperationTimeout", p.Error.Code)
			require.Equal(t, "command timeout", p.Error.Message)
		}
	}
}

func TestSnapshotDeleteAndServerPush(t *testing.T) {
	snap := loadJSON(t, "ws_delete_and_push.json")

	raw, err := wire.NewEnvelope(222, 7, wire.TypeDelete, "<opaque-task-id>",
		wire.DeletePayload{RequestID: "req-delete-001"})
	require.NoError(t, err)
	var got map[string]any
	require.NoError(t, json.Unmarshal(raw, &got))
	require.Equal(t, snap["delete_request"], got)

	var ack wire.Envelope
	require.NoError(t, json.Unmarshal(mustJSON(t, snap["delete_ack"]), &ack))
	var da wire.DeleteAckPayload
	require.NoError(t, ack.DecodePayload(&da))
	require.Equal(t, wire.StatusEnding, da.Status)

	for _, key := range []string{"svr_hangup", "svr_close_ws"} {
		var env wire.Envelope
		require.NoError(t, json.Unmarshal(mustJSON(t, snap[key]), &env))
		spec, ok := wire.Lookup(env.Type)
		require.True(t, ok)
		require.True(t, spec.ServerPush, key)
		var p wire.SvrPushPayload
		require.NoError(t, env.DecodePayload(&p))
		require.NotEmpty(t, p.Status)
	}
}

func TestEnvelopeHasNoExtraFields(t *testing.T) {
	raw, err := wire.NewEnvelope(1, 2, wire.TypeModify, "t", wire.InterruptCmd("r"))
	require.NoError(t, err)
	var m map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(raw, &m))
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	require.ElementsMatch(t, []string{"ConnId", "Name", "Payload", "SeqId", "TaskId", "Type"}, keys,
		"信封只允许协议规定的 6 个字段")
}

// Status（协议任务状态）与 State（SDK 连接生命周期）是两套类型，不可混用。
func TestStatusAndStateAreDisjoint(t *testing.T) {
	require.False(t, reflect.TypeOf(wire.Status("")).AssignableTo(reflect.TypeOf(avatarkit.State(0))))
	require.Equal(t, avatarkit.StatusOnLive, avatarkit.Status(wire.StatusOnLive))
	require.Equal(t, "on_live", string(avatarkit.StatusOnLive))
	require.Equal(t, "ending", string(avatarkit.StatusEnding))
}
