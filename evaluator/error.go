package evaluator

import (
	"fmt"
	"strings"

	"github.com/IshikawaUta/IDN-Lang/object"
)

type StackFrame struct {
	Kind string
	Name string
	File string
	Line int
}

type RuntimeError struct {
	Filename   string
	Line       int
	Col        int
	Message    string
	Thrown     object.Value
	IsThrow    bool
	IsExit     bool
	ExitCode   int
	ErrorClass string
	Stack      []StackFrame
}

func (e *RuntimeError) Error() string {
	filename := e.Filename
	if filename == "" {
		filename = "<input>"
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Kesalahan Runtime pada %s baris %d, kolom %d:\n  %s",
		filename, e.Line, e.Col, e.Message)
	if len(e.Stack) > 0 {
		b.WriteString("\nJejak pemanggilan:")
		for _, frame := range e.Stack {
			b.WriteString("\n  ")
			b.WriteString(formatStackFrame(frame))
		}
	}
	return b.String()
}

func formatStackFrame(frame StackFrame) string {
	switch frame.Kind {
	case "program":
		return fmt.Sprintf("di program utama (%s:%d)", frame.File, frame.Line)
	case "metode":
		return fmt.Sprintf("di metode %s (%s:%d)", frame.Name, frame.File, frame.Line)
	case "modul":
		return fmt.Sprintf("di modul %s (%s:%d)", frame.Name, frame.File, frame.Line)
	default:
		return fmt.Sprintf("di fungsi %s (%s:%d)", frame.Name, frame.File, frame.Line)
	}
}

func (e *RuntimeError) Type() string { return "error" }

func (e *RuntimeError) Inspect() string { return e.Message }

func runtimeErrorOf(v object.Value) *RuntimeError {
	if v == nil {
		return nil
	}
	err, _ := v.(*RuntimeError)
	return err
}

type returnSignal struct {
	Value object.Value
}

func (*returnSignal) Type() string    { return "return" }
func (*returnSignal) Inspect() string { return "<kembalikan>" }

type breakSignal struct{}

func (*breakSignal) Type() string    { return "break" }
func (*breakSignal) Inspect() string { return "<berhenti>" }

type continueSignal struct{}

func (*continueSignal) Type() string    { return "continue" }
func (*continueSignal) Inspect() string { return "<lanjutkan>" }

var (
	breakValue    = &breakSignal{}
	continueValue = &continueSignal{}
)

func isControlFlow(v object.Value) bool {
	switch v.(type) {
	case *returnSignal, *breakSignal, *continueSignal:
		return true
	default:
		return false
	}
}

func isAbrupt(v object.Value) bool {
	return runtimeErrorOf(v) != nil || isControlFlow(v)
}

type superProxy struct {
	parent *object.Kelas
	self   *object.Instans
}

func (*superProxy) Type() string { return "kelas" }

func (s *superProxy) Inspect() string {
	return "<kelas " + s.parent.Name + ">"
}

type callFrame struct {
	kind       string
	name       string
	file       string
	callFile   string
	callLine   int
	owner      *object.Kelas
	returnType string
}
