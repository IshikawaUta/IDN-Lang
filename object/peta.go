package object

import (
	"fmt"
	"sync"
)

type petaKey struct {
	kind    byte
	text    string
	number  float64
	boolean bool
}

const (
	keyText    byte = 1
	keyNumber  byte = 2
	keyBoolean byte = 3
)

func keyFromValue(v Value) (petaKey, error) {
	switch val := v.(type) {
	case Teks:
		return petaKey{kind: keyText, text: string(val)}, nil
	case Angka:
		return petaKey{kind: keyNumber, number: float64(val)}, nil
	case Bulat:
		return petaKey{kind: keyNumber, number: float64(val)}, nil
	case Boolean:
		return petaKey{kind: keyBoolean, boolean: bool(val)}, nil
	default:
		return petaKey{}, fmt.Errorf("kunci peta harus bertipe Teks, Angka, Bulat, atau Boolean, bukan %s", TypeName(v))
	}
}

type PetaEntry struct {
	Key   Value
	Value Value
}

type Peta struct {
	mu      sync.RWMutex
	entries []PetaEntry
	index   map[petaKey]int
}

func NewPeta() *Peta {
	return &Peta{entries: []PetaEntry{}, index: make(map[petaKey]int)}
}

func (p *Peta) ensure() {
	if p.index == nil {
		p.index = make(map[petaKey]int)
	}
	if p.entries == nil {
		p.entries = []PetaEntry{}
	}
}

func (p *Peta) Type() string { return "peta" }

func (p *Peta) Inspect() string {
	s, err := Format(p)
	if err != nil {
		return "<siklus>"
	}
	return s
}

func (p *Peta) Set(key, value Value) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	k, err := keyFromValue(key)
	if err != nil {
		return err
	}
	p.ensure()
	if idx, ok := p.index[k]; ok {
		p.entries[idx].Value = value
		return nil
	}
	p.index[k] = len(p.entries)
	p.entries = append(p.entries, PetaEntry{Key: key, Value: value})
	return nil
}

func (p *Peta) Get(key Value) (Value, bool, error) {
	p.mu.RLock()
	defer p.mu.RUnlock()
	k, err := keyFromValue(key)
	if err != nil {
		return nil, false, err
	}
	if p.index == nil {
		return nil, false, nil
	}
	idx, ok := p.index[k]
	if !ok {
		return nil, false, nil
	}
	return p.entries[idx].Value, true, nil
}

func (p *Peta) Has(key Value) (bool, error) {
	_, ok, err := p.Get(key)
	return ok, err
}

func (p *Peta) Len() int {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return len(p.entries)
}

func (p *Peta) Keys() []Value {
	p.mu.RLock()
	defer p.mu.RUnlock()
	keys := make([]Value, len(p.entries))
	for i, entry := range p.entries {
		keys[i] = entry.Key
	}
	return keys
}

func (p *Peta) Values() []Value {
	p.mu.RLock()
	defer p.mu.RUnlock()
	values := make([]Value, len(p.entries))
	for i, entry := range p.entries {
		values[i] = entry.Value
	}
	return values
}

func (p *Peta) Entries() []PetaEntry {
	p.mu.RLock()
	defer p.mu.RUnlock()
	entries := make([]PetaEntry, len(p.entries))
	copy(entries, p.entries)
	return entries
}
