package tests

import (
	"encoding/binary"
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/Tencent-RTC/tcloud-avatarkit-lite-go/wire"
)

func TestFlexIntUnmarshal(t *testing.T) {
	cases := []struct {
		in      string
		want    uint64
		wantErr bool
	}{
		{`222`, 222, false},
		{`"222"`, 222, false},
		{`0`, 0, false},
		{`9007199254740991`, 9007199254740991, false},
		{`"9007199254740992"`, 9007199254740992, false},
		{`"9223372036854775807"`, 9223372036854775807, false},
		{`+1`, 0, true},
		{`"+1"`, 0, true},
		{`-1`, 0, true},
		{`1.5`, 0, true},
		{`1e3`, 0, true},
		{`" 1"`, 0, true},
		{`""`, 0, true},
		{`"abc"`, 0, true},
		{`"18446744073709551616"`, 0, true}, // 溢出 uint64
	}
	for _, c := range cases {
		var f wire.FlexInt
		err := json.Unmarshal([]byte(c.in), &f)
		if c.wantErr {
			require.Error(t, err, c.in)
			continue
		}
		require.NoError(t, err, c.in)
		require.Equal(t, c.want, uint64(f), c.in)
	}
}

func TestFlexIntMarshalBoundary(t *testing.T) {
	b, err := json.Marshal(wire.FlexInt(1<<53 - 1))
	require.NoError(t, err)
	require.Equal(t, `9007199254740991`, string(b), "2^53-1 仍输出 number")

	b, err = json.Marshal(wire.FlexInt(1 << 53))
	require.NoError(t, err)
	require.Equal(t, `"9007199254740992"`, string(b), "2^53 起必须输出字符串")
}

func TestEnvelopeRoundTrip(t *testing.T) {
	// 协议 §1.4 ② 的成功回执
	const ack = `{"ConnId":222,"SeqId":1,"Type":6,"Name":"ConnInitAck","TaskId":"<opaque-task-id>","Payload":{"RequestId":"req-init-001","Status":"on_live","ExpireTime":1793010800,"RTCInfo":{"AppId":"1400000000","ChannelId":"room-001","UserId":"rtc-user-001","Token":"<rtc-token>","TokenExpireAt":"1793010800"}}}`
	var env wire.Envelope
	require.NoError(t, json.Unmarshal([]byte(ack), &env))
	require.EqualValues(t, 222, env.ConnID)
	require.Equal(t, wire.TypeConnInitAck, env.Type)

	var p wire.InitAckPayload
	require.NoError(t, env.DecodePayload(&p))
	require.Equal(t, wire.StatusOnLive, p.Status)
	require.EqualValues(t, 1793010800, p.ExpireTime)
	require.NotNil(t, p.RTC)
	require.Equal(t, "rtc-user-001", p.RTC.UserId)
	require.Equal(t, "1793010800", p.RTC.TokenExpireAt)
	require.Nil(t, p.Error)
	require.False(t, env.PayloadIsError())

	b, err := wire.NewEnvelope(222, 1, wire.TypeConnInit, "<opaque-task-id>", wire.ConnInitPayload{RequestID: "req-init-001"})
	require.NoError(t, err)
	require.JSONEq(t, `{"ConnId":222,"SeqId":1,"Type":5,"Name":"ConnInit","TaskId":"<opaque-task-id>","Payload":{"RequestId":"req-init-001"}}`, string(b))
}

func TestEnvelopeStringIDsAndError(t *testing.T) {
	const raw = `{"ConnId":"222","SeqId":"3","Type":22,"Name":"ModifyAck","TaskId":"t","Payload":{"RequestId":"r","Error":{"Code":"OperationTimeout","Message":"command timeout"}}}`
	var env wire.Envelope
	require.NoError(t, json.Unmarshal([]byte(raw), &env))
	require.EqualValues(t, 222, env.ConnID)
	require.EqualValues(t, 3, env.SeqID)
	require.True(t, env.PayloadIsError())
	require.Equal(t, "OperationTimeout", env.PayloadError().Code)
}

func TestNewEnvelopeNilPayload(t *testing.T) {
	b, err := wire.NewEnvelope(1, 0, wire.TypeDelete, "t", nil)
	require.NoError(t, err)
	require.Contains(t, string(b), `"Payload":{}`)
}

func TestLookup(t *testing.T) {
	for _, typ := range []int{5, 6, 21, 22, 31, 32, 42, 44} {
		_, ok := wire.Lookup(typ)
		require.True(t, ok, typ)
	}
	_, ok := wire.Lookup(34) // 已废弃
	require.False(t, ok)
	s, _ := wire.Lookup(wire.TypeConnInitAck)
	require.Equal(t, wire.TypeConnInit, s.AckOf)
	s, _ = wire.Lookup(wire.TypeSvrHangupTask)
	require.True(t, s.Terminal && s.ServerPush)
}

func TestModifyPayloadSnapshots(t *testing.T) {
	cases := map[string]wire.ModifyPayload{
		`{"RequestId":"r","ResetPose":{}}`: wire.ResetPoseCmd("r"),
		`{"RequestId":"r","Interrupt":{}}`: wire.InterruptCmd("r"),
		`{"RequestId":"r","TextControl":{"Text":"欢迎来到直播间","Outputs":["voice"]}}`: wire.TextCmd("r", "欢迎来到直播间", wire.OutputVoice),
		`{"RequestId":"r","TextControl":{"Text":"挥手","Outputs":["act"]}}`:        wire.TextCmd("r", "挥手", wire.OutputAct),
	}
	for want, p := range cases {
		require.NoError(t, p.Validate())
		b, err := json.Marshal(p)
		require.NoError(t, err)
		require.JSONEq(t, want, string(b))
	}
}

func TestModifyPayloadValidate(t *testing.T) {
	require.ErrorIs(t, wire.ModifyPayload{}.Validate(), wire.ErrInvalidCommand, "零个指令")
	both := wire.ResetPoseCmd("r")
	both.Interrupt = &struct{}{}
	require.ErrorIs(t, both.Validate(), wire.ErrInvalidCommand, "两个指令")
	require.ErrorIs(t, wire.TextCmd("r", "", wire.OutputVoice).Validate(), wire.ErrEmptyText, "空文本")
	require.ErrorIs(t, wire.TextCmd("r", strings.Repeat("好", wire.MaxTextLen+1), wire.OutputVoice).Validate(), wire.ErrTextTooLong, "超长")
	require.NoError(t, wire.TextCmd("r", strings.Repeat("好", wire.MaxTextLen), wire.OutputVoice).Validate(), "恰好上限")
	require.ErrorIs(t, wire.TextCmd("r", "x", wire.OutputKind("video")).Validate(), wire.ErrInvalidOutputs, "非法 Outputs")
}

func TestFrameByteLayout(t *testing.T) {
	var enc wire.FrameEncoder
	pcm := []byte{1, 2, 3, 4, 5}
	f, err := enc.Encode(pcm)
	require.NoError(t, err)
	require.Len(t, f, wire.FrameOverhead+len(pcm))

	require.Equal(t, byte(0x28), f[0], "magic")
	require.Equal(t, byte(1), f[1], "version")
	require.Equal(t, byte(2), f[2], "type=audio")
	require.Equal(t, []byte{0, 0}, f[3:5], "flags")
	require.Equal(t, []byte{0, 0, 0, 0}, f[5:9], "stream_id")
	require.EqualValues(t, 0, binary.BigEndian.Uint32(f[9:13]), "seq")
	require.EqualValues(t, len(pcm), binary.BigEndian.Uint32(f[13:17]), "blen 大端")
	require.Equal(t, pcm, f[17:22])
	require.Equal(t, byte(0x37), f[len(f)-1], "trailer")

	f2, err := enc.Encode(pcm)
	require.NoError(t, err)
	require.EqualValues(t, 1, binary.BigEndian.Uint32(f2[9:13]), "seq 自增")

	got, err := wire.DecodeFrame(f)
	require.NoError(t, err)
	require.Equal(t, pcm, got)
}

func TestFrameSizeLimit(t *testing.T) {
	var enc wire.FrameEncoder
	f, err := enc.Encode(make([]byte, wire.MaxMessageSize-wire.FrameOverhead))
	require.NoError(t, err)
	require.Len(t, f, wire.MaxMessageSize, "整帧恰好 1 MiB 允许")

	_, err = enc.Encode(make([]byte, wire.MaxMessageSize-wire.FrameOverhead+1))
	require.ErrorIs(t, err, wire.ErrFrameTooLarge, "超 1 字节拒绝")
}

func TestDecodeFrameRejectsMalformed(t *testing.T) {
	var enc wire.FrameEncoder
	good, _ := enc.Encode([]byte{1, 2, 3})

	mutate := func(fn func(b []byte) []byte) []byte {
		b := append([]byte(nil), good...)
		return fn(b)
	}
	bad := map[string][]byte{
		"too short":    good[:wire.FrameOverhead-1],
		"bad magic":    mutate(func(b []byte) []byte { b[0] = 0; return b }),
		"bad version":  mutate(func(b []byte) []byte { b[1] = 9; return b }),
		"bad trailer":  mutate(func(b []byte) []byte { b[len(b)-1] = 0; return b }),
		"blen larger":  mutate(func(b []byte) []byte { binary.BigEndian.PutUint32(b[13:17], 99); return b }),
		"blen smaller": mutate(func(b []byte) []byte { binary.BigEndian.PutUint32(b[13:17], 1); return b }),
	}
	for name, b := range bad {
		_, err := wire.DecodeFrame(b)
		require.ErrorIs(t, err, wire.ErrMalformedFrame, name)
	}
}
