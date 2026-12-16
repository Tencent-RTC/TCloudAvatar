package avatarkit

import (
	"sync"
	"time"
)

// connIDGen 由 *Session 独占持有，不导出、不可注入。
//
// 协议要求同一任务内新连接的 connid 必须大于历史所有值。这个单调性范围就是单个任务，
// 而任务被 *Session 独占（SDK 不提供接管别人建的任务的入口），所以内存计数器足够，
// 不需要任何外部持久化。
type connIDGen struct {
	mu   sync.Mutex
	last uint64
}

// Next 返回「上次值+1」与「当前毫秒时间戳」中的较大者。
// 首次调用 last=0，直接得到毫秒时间戳，足够大且天然递增。
func (g *connIDGen) Next(now time.Time) uint64 {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.last = max(g.last+1, uint64(now.UnixMilli()))
	return g.last
}
