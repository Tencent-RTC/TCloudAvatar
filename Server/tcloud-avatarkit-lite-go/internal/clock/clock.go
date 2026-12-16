// Package clock 提供可注入的时钟，使 SDK 内所有时序逻辑（保活、重连、超时）可用假时钟测试。
package clock

import (
	"sort"
	"sync"
	"time"
)

// Ticker 是 time.Ticker 的接口化形态。
type Ticker interface {
	C() <-chan time.Time
	Stop()
}

// Clock 抽象了 SDK 用到的全部时间能力。
type Clock interface {
	Now() time.Time
	NewTicker(d time.Duration) Ticker
	After(d time.Duration) <-chan time.Time
}

// Real 是生产用的真实时钟。
var Real Clock = realClock{}

type realClock struct{}

func (realClock) Now() time.Time                         { return time.Now() }
func (realClock) After(d time.Duration) <-chan time.Time { return time.After(d) }
func (realClock) NewTicker(d time.Duration) Ticker       { return realTicker{time.NewTicker(d)} }

type realTicker struct{ t *time.Ticker }

func (r realTicker) C() <-chan time.Time { return r.t.C }
func (r realTicker) Stop()               { r.t.Stop() }

// Fake 是手动推进的假时钟，仅用于测试。
type Fake struct {
	mu      sync.Mutex
	now     time.Time
	waiters []*waiter
}

type waiter struct {
	when    time.Time
	period  time.Duration // >0 表示 ticker
	ch      chan time.Time
	stopped bool
}

// NewFake 创建起点为 start 的假时钟。
func NewFake(start time.Time) *Fake { return &Fake{now: start} }

// Now 返回假时钟当前时间。
func (f *Fake) Now() time.Time {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.now
}

// After 返回在假时钟推进 d 后收到一次时间的通道。
func (f *Fake) After(d time.Duration) <-chan time.Time {
	f.mu.Lock()
	defer f.mu.Unlock()
	w := &waiter{when: f.now.Add(d), ch: make(chan time.Time, 1)}
	f.waiters = append(f.waiters, w)
	return w.ch
}

// NewTicker 创建按假时钟推进的 ticker。
func (f *Fake) NewTicker(d time.Duration) Ticker {
	if d <= 0 {
		panic("clock: non-positive ticker interval")
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	w := &waiter{when: f.now.Add(d), period: d, ch: make(chan time.Time, 1)}
	f.waiters = append(f.waiters, w)
	return &fakeTicker{f: f, w: w}
}

type fakeTicker struct {
	f *Fake
	w *waiter
}

func (t *fakeTicker) C() <-chan time.Time { return t.w.ch }
func (t *fakeTicker) Stop() {
	t.f.mu.Lock()
	defer t.f.mu.Unlock()
	t.w.stopped = true
}

// Waiters 返回当前尚未触发的 timer 与未停止的 ticker 数量。
func (f *Fake) Waiters() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.pruneLocked()
	return len(f.waiters)
}

// Tickers 返回尚未停止的 ticker 数量（不含一次性 timer）。
func (f *Fake) Tickers() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.pruneLocked()
	n := 0
	for _, w := range f.waiters {
		if w.period > 0 {
			n++
		}
	}
	return n
}

// BlockUntil 轮询等待，直到 Waiters() >= n 或超时（返回是否满足）。
func (f *Fake) BlockUntil(n int, timeout time.Duration) bool {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if f.Waiters() >= n {
			return true
		}
		time.Sleep(time.Millisecond)
	}
	return f.Waiters() >= n
}

func (f *Fake) pruneLocked() {
	kept := f.waiters[:0]
	for _, w := range f.waiters {
		if !w.stopped {
			kept = append(kept, w)
		}
	}
	f.waiters = kept
}

// Advance 把假时钟推进 d，并按时间顺序触发期间到期的 timer 与 ticker。
func (f *Fake) Advance(d time.Duration) {
	f.mu.Lock()
	defer f.mu.Unlock()
	target := f.now.Add(d)
	for {
		f.pruneLocked()
		sort.SliceStable(f.waiters, func(i, j int) bool { return f.waiters[i].when.Before(f.waiters[j].when) })
		if len(f.waiters) == 0 || f.waiters[0].when.After(target) {
			break
		}
		w := f.waiters[0]
		f.now = w.when
		select {
		case w.ch <- f.now:
		default: // 与真实 ticker 一致：消费者慢时丢 tick
		}
		if w.period > 0 {
			w.when = w.when.Add(w.period)
		} else {
			f.waiters = f.waiters[1:]
		}
	}
	f.now = target
}
