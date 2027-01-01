package object

import "sort"

type EnumValue struct {
	Enum    *EnumType
	Name    string
	Ordinal int
}

func (v *EnumValue) Type() string { return "enum" }

func (v *EnumValue) Inspect() string {
	if v == nil || v.Enum == nil {
		return "<enum>"
	}
	return v.Enum.Name + "." + v.Name
}

type EnumType struct {
	Name    string
	Members []*EnumValue
	Lookup  map[string]*EnumValue
}

func NewEnumType(name string, memberNames []string) *EnumType {
	enum := &EnumType{Name: name, Lookup: make(map[string]*EnumValue, len(memberNames))}
	for i, memberName := range memberNames {
		value := &EnumValue{Enum: enum, Name: memberName, Ordinal: i}
		enum.Members = append(enum.Members, value)
		enum.Lookup[memberName] = value
	}
	return enum
}

func (e *EnumType) Type() string { return "enum" }

func (e *EnumType) Inspect() string { return "<enum " + e.Name + ">" }

func (e *EnumType) LookupMember(name string) (*EnumValue, bool) {
	value, ok := e.Lookup[name]
	return value, ok
}

type InterfaceMethod struct {
	Name       string
	Arity      int
	ParamTypes []string
	ReturnType string
}

type Interface struct {
	Name    string
	Methods map[string]InterfaceMethod
	Order   []string
}

func NewInterface(name string) *Interface {
	return &Interface{Name: name, Methods: make(map[string]InterfaceMethod)}
}

func (i *Interface) Type() string { return "antarmuka" }

func (i *Interface) Inspect() string { return "<antarmuka " + i.Name + ">" }

func (i *Interface) AddMethod(method InterfaceMethod) {
	if _, exists := i.Methods[method.Name]; !exists {
		i.Order = append(i.Order, method.Name)
	}
	i.Methods[method.Name] = method
}

func (k *Kelas) LookupStaticMethod(name string) (*Fungsi, bool) {
	return k.lookupStaticMethod(name, make(map[*Kelas]bool))
}

func (k *Kelas) lookupStaticMethod(name string, seen map[*Kelas]bool) (*Fungsi, bool) {
	if k == nil || seen[k] {
		return nil, false
	}
	seen[k] = true
	if method, ok := k.StaticMethods[name]; ok && method != nil {
		return method, true
	}
	for _, mixin := range k.Mixins {
		if method, ok := mixin.lookupStaticMethod(name, seen); ok {
			return method, true
		}
	}
	return k.Parent.lookupStaticMethod(name, seen)
}

func (k *Kelas) allInstanceFields() []string {
	if k == nil {
		return nil
	}
	seen := make(map[string]bool)
	var fields []string
	var walk func(*Kelas)
	walk = func(current *Kelas) {
		if current == nil {
			return
		}
		walk(current.Parent)
		for _, mixin := range current.Mixins {
			walk(mixin)
		}
		for _, name := range current.InstanceFields {
			if !seen[name] {
				seen[name] = true
				fields = append(fields, name)
			}
		}
	}
	walk(k)
	return fields
}

func (k *Kelas) FieldType(name string) (string, bool) {
	for current := k; current != nil; current = current.Parent {
		if typeName, ok := current.FieldTypes[name]; ok && typeName != "" {
			return typeName, true
		}
	}
	return "", false
}

func (k *Kelas) PrivateFieldOwner(name string) *Kelas {
	for current := k; current != nil; current = current.Parent {
		if current.PrivateFields[name] {
			return current
		}
	}
	return nil
}

func (k *Kelas) StaticPrivateOwner(name string) *Kelas {
	for current := k; current != nil; current = current.Parent {
		if current.StaticPrivate[name] {
			return current
		}
	}
	return nil
}

func (k *Kelas) IsPrivateField(name string) bool {
	return k.PrivateFieldOwner(name) != nil
}

func (k *Kelas) Implements(iface *Interface) bool {
	if k == nil || iface == nil {
		return false
	}
	for _, methodName := range iface.Order {
		required := iface.Methods[methodName]
		method, ok := k.LookupMethod(methodName)
		if !ok || method.Static {
			return false
		}
		arity := len(method.Params)
		if len(method.ParamSpecs) > 0 {
			arity = len(method.ParamSpecs)
		}
		if arity != required.Arity {
			return false
		}
		if required.ReturnType != "" && method.ReturnType != "" && required.ReturnType != method.ReturnType {
			return false
		}
		for i := 0; i < required.Arity && i < len(required.ParamTypes); i++ {
			actualType := ""
			if i < len(method.ParamSpecs) {
				actualType = method.ParamSpecs[i].TypeName
			}
			requiredType := required.ParamTypes[i]
			if requiredType != "" && actualType != "" && requiredType != actualType {
				return false
			}
		}
	}
	return true
}

func (k *Kelas) StaticFieldNames() []string {
	seen := make(map[string]bool)
	var names []string
	var walk func(*Kelas)
	walk = func(current *Kelas) {
		if current == nil {
			return
		}
		walk(current.Parent)
		for name := range current.StaticFields {
			if !seen[name] {
				seen[name] = true
				names = append(names, name)
			}
		}
	}
	walk(k)
	sort.Strings(names)
	return names
}

func (k *Kelas) LookupStaticField(name string) (Value, bool) {
	for current := k; current != nil; current = current.Parent {
		if value, ok := current.StaticFields[name]; ok {
			return value, true
		}
	}
	return nil, false
}

func (k *Kelas) StaticFieldType(name string) (string, bool) {
	for current := k; current != nil; current = current.Parent {
		if typeName, ok := current.StaticFieldTypes[name]; ok && typeName != "" {
			return typeName, true
		}
	}
	return "", false
}
