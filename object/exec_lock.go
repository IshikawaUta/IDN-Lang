package object

import "sync"

type ExecLock struct {
	mu   sync.Mutex
	held bool
}

func NewExecLock() *ExecLock {
	return &ExecLock{}
}

func (l *ExecLock) Lock() {
	if l == nil {
		return
	}
	l.mu.Lock()
	l.held = true
}

func (l *ExecLock) Unlock() bool {
	if l == nil || !l.held {
		return false
	}
	l.held = false
	l.mu.Unlock()
	return true
}

func (l *ExecLock) IsHeld() bool {
	if l == nil {
		return false
	}
	return l.held
}
