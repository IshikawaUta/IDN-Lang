package evaluator

import (
	"testing"

	"github.com/IshikawaUta/IDN-Lang/lexer"
	"github.com/IshikawaUta/IDN-Lang/object"
	"github.com/IshikawaUta/IDN-Lang/parser"
)

func BenchmarkFibonacci(b *testing.B) {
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

	ev := New()
	ev.SetFilename("bench.idn")
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		env := object.NewEnvironment()
		result := ev.Eval(program, env)
		if err, ok := result.(*RuntimeError); ok {
			b.Fatal(err)
		}
		if result == nil || result.Inspect() != "6765" {
			b.Fatalf("hasil salah: %#v", result)
		}
	}
}
