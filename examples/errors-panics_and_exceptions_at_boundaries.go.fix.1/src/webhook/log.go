package webhook

import (
	"fmt"
	"sync"
)

// Logger is the logging surface the receiver needs.
type Logger interface {
	Errorf(format string, args ...any)
}

// MemLog collects log lines in memory.
type MemLog struct {
	mu    sync.Mutex
	lines []string
}

func (l *MemLog) Errorf(format string, args ...any) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.lines = append(l.lines, fmt.Sprintf(format, args...))
}

func (l *MemLog) Lines() []string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return append([]string(nil), l.lines...)
}
