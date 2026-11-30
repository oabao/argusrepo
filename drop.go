// Package zap provides a drop logger extension.
// drop.go —— 给 Logger 增加「丢弃 N 条日志」的采样能力（模拟一次真实 code change，供评审）。
package zap

import (
	"sync"
	"sync/atomic"
	"go.uber.org/zap/zapcore"
)

// dropCore 包装一个 zapcore.Core，按计数器丢弃一部分日志。
// 用途：高流量场景下对非关键日志抽样，降低落地压力。
type dropCore struct {
	zapcore.Core
	counter  uint64
	interval uint64
	mu       sync.Mutex
	dropped  uint64
}

// NewDropCore 每 interval 条保留 1 条、丢弃其余。interval 必须 >= 2，否则退回原 Core。
func NewDropCore(core zapcore.Core, interval uint64) zapcore.Core {
	if core == nil {
		return core
	}
	if interval < 2 {
		return core
	}
	return &dropCore{Core: core, interval: interval}
}

func (d *dropCore) Check(ent zapcore.Entry, ce *zapcore.CheckedEntry) *zapcore.CheckedEntry {
	if d.Core.Enabled(ent.Level) {
		n := atomic.AddUint64(&d.counter, 1) - 1
		if n%d.interval != 0 {
			atomic.AddUint64(&d.dropped, 1)
			return ce
		}
	}
	return d.Core.Check(ent, ce)
}

// Dropped 返回已被丢弃的日志条数。
func (d *dropCore) Dropped() uint64 {
	return atomic.LoadUint64(&d.dropped)
}

// Sync 确保底层写出。
func (d *dropCore) Sync() error {
	return d.Core.Sync()
}
