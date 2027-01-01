package object

import (
	"fmt"
	"sort"
)

type binding struct {
	name     string
	value    Value
	constant bool
}

type Environment struct {
	bindings []binding
	index    map[string]int
	types    map[string]string
	Outer    *Environment
}

const envIndexThreshold = 16

func NewEnvironment() *Environment {
	return &Environment{}
}

func NewEnclosedEnvironment(outer *Environment) *Environment {
	return &Environment{Outer: outer}
}

func NewEnclosedEnvironmentWithCapacity(outer *Environment, capacity int) *Environment {
	if capacity < 0 {
		capacity = 0
	}
	return &Environment{
		bindings: make([]binding, 0, capacity),
		Outer:    outer,
	}
}

func (e *Environment) find(name string) int {
	if e.index != nil {
		if position, ok := e.index[name]; ok {
			return position
		}
		return -1
	}
	for i := len(e.bindings) - 1; i >= 0; i-- {
		if e.bindings[i].name == name {
			return i
		}
	}
	return -1
}

func (e *Environment) addBinding(entry binding) {
	e.bindings = append(e.bindings, entry)
	if e.index != nil {
		e.index[entry.name] = len(e.bindings) - 1
		return
	}
	if len(e.bindings) >= envIndexThreshold {
		e.index = make(map[string]int, len(e.bindings))
		for i, existing := range e.bindings {
			e.index[existing.name] = i
		}
	}
}

func (e *Environment) Get(name string) (Value, bool) {
	for current := e; current != nil; current = current.Outer {
		if position := current.find(name); position >= 0 {
			return current.bindings[position].value, true
		}
	}
	return nil, false
}

func (e *Environment) Define(name string, value Value) error {
	if e.find(name) >= 0 {
		return fmt.Errorf("variabel '%s' sudah dideklarasikan di scope ini", name) //nolint:misspell // istilah bahasa Indonesia
	}
	e.addBinding(binding{name: name, value: value})
	return nil
}

func (e *Environment) DefineConst(name string, value Value) error {
	if e.find(name) >= 0 {
		return fmt.Errorf("konstanta '%s' sudah dideklarasikan di scope ini", name)
	}
	e.addBinding(binding{name: name, value: value, constant: true})
	return nil
}

func (e *Environment) DefineTyped(name string, value Value, typeName string) error {
	if typeName == "" {
		return e.Define(name, value)
	}
	if err := e.Define(name, value); err != nil {
		return err
	}
	if e.types == nil {
		e.types = make(map[string]string)
	}
	e.types[name] = typeName
	return nil
}

func (e *Environment) DefineConstTyped(name string, value Value, typeName string) error {
	if typeName == "" {
		return e.DefineConst(name, value)
	}
	if err := e.DefineConst(name, value); err != nil {
		return err
	}
	if e.types == nil {
		e.types = make(map[string]string)
	}
	e.types[name] = typeName
	return nil
}

func (e *Environment) HasTypes() bool {
	for current := e; current != nil; current = current.Outer {
		if current.types != nil {
			return true
		}
	}
	return false
}

func (e *Environment) TypeOf(name string) (string, bool) {
	for current := e; current != nil; current = current.Outer {
		if position := current.find(name); position >= 0 {
			if current.types != nil {
				return current.types[name], true
			}
			return "", true
		}
	}
	return "", false
}

func (e *Environment) Names() []string {
	names := make([]string, 0, len(e.bindings))
	for _, entry := range e.bindings {
		names = append(names, entry.name)
	}
	sort.Strings(names)
	return names
}

// Snapshot mengembalikan salinan nilai yang didefinisikan langsung pada scope ini.
func (e *Environment) Snapshot() map[string]Value {
	result := make(map[string]Value, len(e.bindings))
	for _, entry := range e.bindings {
		result[entry.name] = entry.value
	}
	return result
}

// IsConst melaporkan apakah nama pada scope ini adalah konstanta.
func (e *Environment) IsConst(name string) bool {
	position := e.find(name)
	return position >= 0 && e.bindings[position].constant
}

func (e *Environment) Set(name string, value Value) error {
	for current := e; current != nil; current = current.Outer {
		position := current.find(name)
		if position < 0 {
			continue
		}
		if current.bindings[position].constant {
			return fmt.Errorf("tidak dapat mengubah konstanta '%s'", name)
		}
		current.bindings[position].value = value
		return nil
	}
	return fmt.Errorf("variabel '%s' belum dideklarasikan", name) //nolint:misspell // istilah bahasa Indonesia
}
