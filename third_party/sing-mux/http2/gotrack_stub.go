//go:build !debug

package http2

// DebugGoroutines only takes effect in builds with the debug tag.
var DebugGoroutines bool

type goroutineLock struct{}

func newGoroutineLock() goroutineLock { return goroutineLock{} }
func (goroutineLock) check()          {}
func (goroutineLock) checkNotOn()     {}
