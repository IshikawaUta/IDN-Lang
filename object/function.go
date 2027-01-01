package object

import (
	"sort"

	"github.com/IshikawaUta/IDN-Lang/ast"
)

type BuiltinFunction func(args []Value) (Value, error)

type Builtin struct {
	Name string
	Fn   BuiltinFunction
}

func (b *Builtin) Type() string { return "fungsi" }

func (b *Builtin) Inspect() string {
	if b.Name == "" {
		return "<fungsi>"
	}
	return "<fungsi " + b.Name + ">"
}

type Fungsi struct {
	Name       string
	Params     []*ast.Identifier
	ParamSpecs []*ast.Param
	Body       *ast.BlockStmt
	Env        *Environment
	Self       *Instans
	Owner      *Kelas
	File       string
	Chunk      any
	Static     bool
	Private    bool
	ReturnType string
}

func (f *Fungsi) Type() string { return "fungsi" }

func (f *Fungsi) Inspect() string {
	if f.Name == "" {
		return "<fungsi>"
	}
	return "<fungsi " + f.Name + ">"
}

func (f *Fungsi) Bind(self *Instans) *Fungsi {
	if f == nil {
		return nil
	}
	bound := *f
	bound.Self = self
	return &bound
}

type Kelas struct {
	Name             string
	Parent           *Kelas
	Mixins           []*Kelas
	Methods          map[string]*Fungsi
	StaticMethods    map[string]*Fungsi
	StaticFields     map[string]Value
	StaticFieldTypes map[string]string
	StaticPrivate    map[string]bool
	FieldTypes       map[string]string
	PrivateFields    map[string]bool
	InstanceFields   []string
}

func NewKelas(name string, parent *Kelas, methods map[string]*Fungsi) *Kelas {
	return NewKelasWithMixins(name, parent, nil, methods)
}

func NewKelasWithMixins(name string, parent *Kelas, mixins []*Kelas, methods map[string]*Fungsi) *Kelas {
	if methods == nil {
		methods = make(map[string]*Fungsi)
	}
	k := &Kelas{
		Name:             name,
		Parent:           parent,
		Mixins:           mixins,
		Methods:          methods,
		StaticMethods:    make(map[string]*Fungsi),
		StaticFields:     make(map[string]Value),
		StaticFieldTypes: make(map[string]string),
		StaticPrivate:    make(map[string]bool),
		FieldTypes:       make(map[string]string),
		PrivateFields:    make(map[string]bool),
	}
	for methodName, method := range methods {
		if method == nil {
			continue
		}
		if method.Name == "" {
			method.Name = methodName
		}
		if method.Owner == nil {
			method.Owner = k
		}
	}
	return k
}

func (k *Kelas) Type() string { return "kelas" }

func (k *Kelas) Inspect() string {
	return "<kelas " + k.Name + ">"
}

func (k *Kelas) LookupMethod(name string) (*Fungsi, bool) {
	return k.lookupMethod(name, make(map[*Kelas]bool))
}

func (k *Kelas) MethodNames() []string {
	seen := make(map[*Kelas]bool)
	names := make(map[string]bool)
	k.collectMethodNames(seen, names)
	result := make([]string, 0, len(names))
	for name := range names {
		result = append(result, name)
	}
	sort.Strings(result)
	return result
}

func (k *Kelas) HasMethod(name string) bool {
	_, ok := k.LookupMethod(name)
	return ok
}

func (k *Kelas) collectMethodNames(seen map[*Kelas]bool, names map[string]bool) {
	if k == nil || seen[k] {
		return
	}
	seen[k] = true
	for name, method := range k.Methods {
		if method != nil && !method.Private && !method.Static {
			names[name] = true
		}
	}
	for _, mixin := range k.Mixins {
		mixin.collectMethodNames(seen, names)
	}
	k.Parent.collectMethodNames(seen, names)
}

func (k *Kelas) lookupMethod(name string, seen map[*Kelas]bool) (*Fungsi, bool) {
	if k == nil || seen[k] {
		return nil, false
	}
	seen[k] = true
	if method, ok := k.Methods[name]; ok && method != nil {
		if method.Owner == nil {
			copyMethod := *method
			copyMethod.Owner = k
			return &copyMethod, true
		}
		return method, true
	}
	for _, mixin := range k.Mixins {
		if method, ok := mixin.lookupMethod(name, seen); ok {
			return method, true
		}
	}
	return k.Parent.lookupMethod(name, seen)
}

type Instans struct {
	Kelas  *Kelas
	Fields map[string]Value
}

func NewInstance(k *Kelas) *Instans {
	fields := make(map[string]Value)
	if k != nil {
		for _, name := range k.allInstanceFields() {
			if _, exists := fields[name]; !exists {
				fields[name] = Kosong{}
			}
		}
	}
	return &Instans{Kelas: k, Fields: fields}
}

func (i *Instans) Type() string { return "instans" }

func (i *Instans) Inspect() string {
	name := ""
	if i.Kelas != nil {
		name = i.Kelas.Name
	}
	return "<instans " + name + ">"
}

func (i *Instans) LookupMethod(name string) (*Fungsi, bool) {
	if i.Kelas == nil {
		return nil, false
	}
	method, ok := i.Kelas.LookupMethod(name)
	if !ok {
		return nil, false
	}
	return method.Bind(i), true
}

type Modul struct {
	Name    string
	Exports map[string]Value
}

func NewModul(name string, exports map[string]Value) *Modul {
	if exports == nil {
		exports = make(map[string]Value)
	}
	return &Modul{Name: name, Exports: exports}
}

func (m *Modul) Type() string { return "modul" }

func (m *Modul) Inspect() string {
	return "<modul " + m.Name + ">"
}

func (m *Modul) Lookup(name string) (Value, bool) {
	value, ok := m.Exports[name]
	return value, ok
}
