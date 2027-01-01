package vm

import (
	"bytes"
	"testing"

	"github.com/IshikawaUta/IDN-Lang/evaluator"
	"github.com/IshikawaUta/IDN-Lang/lexer"
	"github.com/IshikawaUta/IDN-Lang/object"
	"github.com/IshikawaUta/IDN-Lang/parser"
	"github.com/IshikawaUta/IDN-Lang/stdlib"
)

func evalVMConcurrency(t *testing.T, source string) object.Value {
	t.Helper()
	machine := New()
	machine.SetFilename("main.idn")
	cfg := stdlib.Config{Out: &bytes.Buffer{}, Call: machine.CallFromBuiltin, Spawn: machine.Spawn}
	builtins := stdlib.NewEnvironment(cfg)
	machine.RegisterModules(stdlib.NewModules(cfg))
	machine.SetGlobalEnvironment(builtins)
	p := parser.New(lexer.New(source))
	p.SetFilename("main.idn")
	program := p.ParseProgram()
	if errs := p.Errors(); len(errs) > 0 {
		t.Fatalf("parse: %s", errs[0].Error())
	}
	return machine.Eval(program, object.NewEnclosedEnvironment(builtins))
}

func TestVMConcurrencySpawn(t *testing.T) {
	value := evalVMConcurrency(t, `var t = tugas(fungsi() { kembalikan 7 })
tunggu(t)`)
	if err, ok := value.(*evaluator.RuntimeError); ok {
		t.Fatal(err)
	}
	if object.Inspect(value) != "7" {
		t.Fatalf("got %s", object.Inspect(value))
	}
}
