package object

import (
	"fmt"
	"sort"
)

type Environment struct {
	values    map[string]Value
	constants map[string]bool
	Outer     *Environment
}

func NewEnvironment() *Environment {
	return &Environment{
		values:    make(map[string]Value),
		constants: make(map[string]bool),
	}
}

func NewEnclosedEnvironment(outer *Environment) *Environment {
	env := NewEnvironment()
	env.Outer = outer
	return env
}

func (e *Environment) Get(name string) (Value, bool) {
	for current := e; current != nil; current = current.Outer {
		if value, ok := current.values[name]; ok {
			return value, true
		}
	}
	return nil, false
}

func (e *Environment) Define(name string, value Value) error {
	if _, exists := e.values[name]; exists {
		return fmt.Errorf("variabel '%s' sudah dideklarasikan di scope ini", name) //nolint:misspell // istilah bahasa Indonesia
	}
	e.values[name] = value
	return nil
}

func (e *Environment) DefineConst(name string, value Value) error {
	if _, exists := e.values[name]; exists {
		return fmt.Errorf("konstanta '%s' sudah dideklarasikan di scope ini", name)
	}
	e.values[name] = value
	e.constants[name] = true
	return nil
}

func (e *Environment) Names() []string {
	names := make([]string, 0, len(e.values))
	for name := range e.values {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// Snapshot mengembalikan salinan nilai yang didefinisikan langsung pada scope ini.
func (e *Environment) Snapshot() map[string]Value {
	result := make(map[string]Value, len(e.values))
	for name, value := range e.values {
		result[name] = value
	}
	return result
}

// IsConst melaporkan apakah nama pada scope ini adalah konstanta.
func (e *Environment) IsConst(name string) bool {
	return e.constants[name]
}

func (e *Environment) Set(name string, value Value) error {
	for current := e; current != nil; current = current.Outer {
		if _, exists := current.values[name]; !exists {
			continue
		}
		if current.constants[name] {
			return fmt.Errorf("tidak dapat mengubah konstanta '%s'", name)
		}
		current.values[name] = value
		return nil
	}
	return fmt.Errorf("variabel '%s' belum dideklarasikan", name) //nolint:misspell // istilah bahasa Indonesia
}
