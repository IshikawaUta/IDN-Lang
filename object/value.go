package object

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

const MaxInspectDepth = 1000

var (
	ErrCyclicValue  = errors.New("struktur data merujuk dirinya sendiri")
	ErrInspectDepth = errors.New("struktur data terlalu dalam")
)

type Value interface {
	Type() string
	Inspect() string
}

type Bulat int64

func (b Bulat) Type() string { return "bulat" }

func (b Bulat) Inspect() string { return strconv.FormatInt(int64(b), 10) }

type Angka float64

func (a Angka) Type() string { return "angka" }

func (a Angka) Inspect() string {
	if float64(a) == 0 {
		return "0"
	}
	return strconv.FormatFloat(float64(a), 'f', -1, 64)
}

type Teks string

func (t Teks) Type() string { return "teks" }

func (t Teks) Inspect() string { return string(t) }

type Boolean bool

const (
	TRUE  Boolean = true
	FALSE Boolean = false
)

func (b Boolean) Type() string { return "boolean" }

func (b Boolean) Inspect() string {
	if b {
		return "benar"
	}
	return "salah"
}

type Kosong struct{}

func (Kosong) Type() string { return "kosong" }

func (Kosong) Inspect() string { return "kosong" }

type Daftar struct {
	Elements []Value
}

func NewDaftar(elements ...Value) *Daftar {
	if elements == nil {
		elements = []Value{}
	}
	return &Daftar{Elements: elements}
}

func (d *Daftar) Type() string { return "daftar" }

func (d *Daftar) Inspect() string {
	s, err := Format(d)
	if err != nil {
		return "<siklus>"
	}
	return s
}

func Format(v Value) (string, error) {
	return formatValue(v, false, make(map[Value]bool), 0)
}

func formatValue(v Value, nested bool, stack map[Value]bool, depth int) (string, error) {
	if depth > MaxInspectDepth {
		return "", ErrInspectDepth
	}
	switch val := v.(type) {
	case nil:
		return "kosong", nil
	case Teks:
		if nested {
			return strconv.Quote(string(val)), nil
		}
		return string(val), nil
	case *Daftar:
		if stack[val] {
			return "", ErrCyclicValue
		}
		stack[val] = true
		defer delete(stack, val)
		parts := make([]string, len(val.Elements))
		for i, elem := range val.Elements {
			part, err := formatValue(elem, true, stack, depth+1)
			if err != nil {
				return "", err
			}
			parts[i] = part
		}
		return "[" + strings.Join(parts, ", ") + "]", nil
	case *Peta:
		if stack[val] {
			return "", ErrCyclicValue
		}
		stack[val] = true
		defer delete(stack, val)
		entries := val.Entries()
		parts := make([]string, len(entries))
		for i, entry := range entries {
			key, err := formatValue(entry.Key, true, stack, depth+1)
			if err != nil {
				return "", err
			}
			value, err := formatValue(entry.Value, true, stack, depth+1)
			if err != nil {
				return "", err
			}
			parts[i] = key + ": " + value
		}
		return "{" + strings.Join(parts, ", ") + "}", nil
	default:
		return v.Inspect(), nil
	}
}

func IsTruthy(v Value) bool {
	if v == nil {
		return false
	}
	switch val := v.(type) {
	case Boolean:
		return bool(val)
	case Kosong:
		return false
	default:
		return true
	}
}

func Equals(left, right Value) bool {
	switch l := left.(type) {
	case Bulat:
		switch r := right.(type) {
		case Bulat:
			return l == r
		case Angka:
			return float64(l) == float64(r)
		default:
			return false
		}
	case Angka:
		switch r := right.(type) {
		case Angka:
			return l == r
		case Bulat:
			return float64(l) == float64(r)
		default:
			return false
		}
	case Teks:
		r, ok := right.(Teks)
		return ok && l == r
	case Boolean:
		r, ok := right.(Boolean)
		return ok && l == r
	case Kosong:
		_, ok := right.(Kosong)
		return ok
	default:
		return left == right
	}
}

func TypeName(v Value) string {
	if v == nil {
		return "kosong"
	}
	return v.Type()
}

func Inspect(v Value) string {
	s, err := Format(v)
	if err != nil {
		return fmt.Sprintf("<%s>", err.Error())
	}
	return s
}
