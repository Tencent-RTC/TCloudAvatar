package tests

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/Tencent-RTC/tcloud-avatarkit-lite-go/internal/clock"
)

func TestFakeClockAfter(t *testing.T) {
	f := clock.NewFake(time.Unix(0, 0))
	ch := f.After(10 * time.Second)
	f.Advance(9 * time.Second)
	select {
	case <-ch:
		t.Fatal("fired early")
	default:
	}
	f.Advance(time.Second)
	select {
	case <-ch:
	default:
		t.Fatal("did not fire")
	}
	require.Equal(t, 0, f.Waiters())
}

func TestFakeClockTicker(t *testing.T) {
	f := clock.NewFake(time.Unix(0, 0))
	tk := f.NewTicker(10 * time.Second)
	require.Equal(t, 1, f.Waiters())
	require.Equal(t, 1, f.Tickers())

	f.Advance(10 * time.Second)
	<-tk.C()
	f.Advance(10 * time.Second)
	<-tk.C()

	tk.Stop()
	require.Equal(t, 0, f.Waiters())
	require.Equal(t, 0, f.Tickers())
	f.Advance(time.Minute)
	select {
	case <-tk.C():
		t.Fatal("stopped ticker fired")
	default:
	}
}

func TestFakeClockNowAdvances(t *testing.T) {
	f := clock.NewFake(time.Unix(100, 0))
	f.Advance(5 * time.Second)
	require.Equal(t, time.Unix(105, 0), f.Now())
}
