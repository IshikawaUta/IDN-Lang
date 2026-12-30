package object

import "github.com/IshikawaUta/IDN-Lang/ast"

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
	Name   string
	Params []*ast.Identifier
	Body   *ast.BlockStmt
	Env    *Environment
	Self   *Instans
	Owner  *Kelas
	File   string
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
	Name    string
	Parent  *Kelas
	Methods map[string]*Fungsi
}

func NewKelas(name string, parent *Kelas, methods map[string]*Fungsi) *Kelas {
	if methods == nil {
		methods = make(map[string]*Fungsi)
	}
	k := &Kelas{Name: name, Parent: parent, Methods: methods}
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
	seen := make(map[*Kelas]bool)
	for current := k; current != nil; current = current.Parent {
		if seen[current] {
			return nil, false
		}
		seen[current] = true
		method, ok := current.Methods[name]
		if !ok || method == nil {
			continue
		}
		if method.Owner == nil {
			copyMethod := *method
			copyMethod.Owner = current
			return &copyMethod, true
		}
		return method, true
	}
	return nil, false
}

type Instans struct {
	Kelas  *Kelas
	Fields map[string]Value
}

func NewInstance(k *Kelas) *Instans {
	return &Instans{Kelas: k, Fields: make(map[string]Value)}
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
