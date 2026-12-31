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

func BenchmarkVMFibonacci(b *testing.B) {
	source := `fungsi fib(n) {
	jika n <= 2 { kembalikan 1 }
	kembalikan fib(n - 1) + fib(n - 2)
}
fib(20)`
	p := parser.New(lexer.New(source))
	p.SetFilename("bench.idn")
	program := p.ParseProgram()
	if errs := p.Errors(); len(errs) > 0 {
		b.Fatal(errs[0].Error())
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		machine := New()
		machine.SetFilename("bench.idn")
		cfg := stdlib.Config{Out: &bytes.Buffer{}, Call: machine.CallFromBuiltin}
		builtins := stdlib.NewEnvironment(cfg)
		machine.RegisterModules(stdlib.NewModules(cfg))
		machine.SetGlobalEnvironment(builtins)
		result := machine.Eval(program, object.NewEnclosedEnvironment(builtins))
		if err, ok := result.(*evaluator.RuntimeError); ok {
			b.Fatal(err)
		}
		if result == nil || result.Inspect() != "6765" {
			b.Fatalf("hasil salah: %#v", result)
		}
	}
}
