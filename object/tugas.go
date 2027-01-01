package object

import (
	"errors"
	"sync"
	"time"
)

var (
	ErrTaskTimeout  = errors.New("waktu tunggu tugas habis (timeout)")
	ErrTaskCanceled = errors.New("tugas dibatalkan")
)

type Tugas struct {
	mu       sync.Mutex
	done     chan struct{}
	cancel   chan struct{}
	canceled bool
	result   Value
	err      error
}

func NewTugas(run func() (Value, error)) *Tugas {
	task := &Tugas{
		done:   make(chan struct{}),
		cancel: make(chan struct{}),
	}
	go func() {
		result, err := run()
		task.mu.Lock()
		task.result = result
		task.err = err
		task.mu.Unlock()
		close(task.done)
	}()
	return task
}

func (t *Tugas) Type() string { return "tugas" }

func (t *Tugas) Inspect() string { return "<tugas>" }

func (t *Tugas) Batalkan() {
	t.mu.Lock()
	if !t.canceled {
		t.canceled = true
		close(t.cancel)
	}
	t.mu.Unlock()
}

func (t *Tugas) Wait(timeout time.Duration) (Value, error) {
	t.mu.Lock()
	if t.canceled {
		t.mu.Unlock()
		return nil, ErrTaskCanceled
	}
	done := t.done
	cancel := t.cancel
	t.mu.Unlock()
	if timeout > 0 {
		timer := time.NewTimer(timeout)
		defer timer.Stop()
		select {
		case <-done:
		case <-cancel:
			return nil, ErrTaskCanceled
		case <-timer.C:
			return nil, ErrTaskTimeout
		}
	} else {
		select {
		case <-done:
		case <-cancel:
			return nil, ErrTaskCanceled
		}
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.canceled {
		return nil, ErrTaskCanceled
	}
	if t.err != nil {
		return nil, t.err
	}
	if t.result == nil {
		return Kosong{}, nil
	}
	return t.result, nil
}

type Kanal struct {
	mu     sync.Mutex
	ch     chan Value
	closed bool
}

func NewKanal(capacity int) *Kanal {
	if capacity < 0 {
		capacity = 0
	}
	return &Kanal{ch: make(chan Value, capacity)}
}

func (k *Kanal) Type() string { return "kanal" }

func (k *Kanal) Inspect() string { return "<kanal>" }

func (k *Kanal) Kirim(value Value) error {
	k.mu.Lock()
	if k.closed {
		k.mu.Unlock()
		return errors.New("kanal sudah ditutup")
	}
	ch := k.ch
	k.mu.Unlock()
	ch <- value
	return nil
}

func (k *Kanal) Terima() Value {
	value, ok := <-k.ch
	if !ok || value == nil {
		return Kosong{}
	}
	return value
}

func (k *Kanal) Tutup() error {
	k.mu.Lock()
	defer k.mu.Unlock()
	if k.closed {
		return errors.New("kanal sudah ditutup")
	}
	k.closed = true
	close(k.ch)
	return nil
}
