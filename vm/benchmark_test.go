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
	runVMBenchmark(b, source, "6765")
}

func runVMBenchmark(b *testing.B, source, want string) {
	b.Helper()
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
		cfg := stdlib.Config{Out: &bytes.Buffer{}, Call: machine.CallFromBuiltin, Handler: machine.CallHandler, ExecLock: machine.Lock, ExecUnlock: machine.Unlock}
		builtins := stdlib.NewEnvironment(cfg)
		machine.RegisterModules(stdlib.NewModules(cfg))
		machine.SetGlobalEnvironment(builtins)
		result := machine.Eval(program, object.NewEnclosedEnvironment(builtins))
		if err, ok := result.(*evaluator.RuntimeError); ok {
			b.Fatal(err)
		}
		if result == nil || result.Inspect() != want {
			b.Fatalf("hasil salah: %#v", result)
		}
	}
}

func BenchmarkVMFunctionCall(b *testing.B) {
	runVMBenchmark(b, `fungsi tambah(a, b) {
	kembalikan a + b
}
tambah(2, 3)`, "5")
}

func BenchmarkVMLoop(b *testing.B) {
	runVMBenchmark(b, `var total = 0
untuk i dalam [1, 2, 3, 4, 5, 6, 7, 8, 9, 10] {
	total = total + i
}
total`, "55")
}

func BenchmarkVMList(b *testing.B) {
	runVMBenchmark(b, `var d = [3, 1, 4, 1, 5]
d[2] = 9
[d[0], d[1], d[3]]`, "[3, 1, 1]")
}

func BenchmarkVMMap(b *testing.B) {
	runVMBenchmark(b, `var p = {"a": 1, "b": 2}
p["c"] = 3
[p["a"] + p["b"], p["c"]]`, "[3, 3]")
}

func BenchmarkVMText(b *testing.B) {
	runVMBenchmark(b, `var s = "halo dunia"
var hasil = s + "!" + s
hasil`, "halo dunia!halo dunia")
}

func BenchmarkVMMethod(b *testing.B) {
	runVMBenchmark(b, `kelas Penghitung {
	fungsi init(nilai) {
		diri.nilai = nilai
	}
	fungsi tambah(n) {
		diri.nilai = diri.nilai + n
	}
	fungsi hasil() {
		kembalikan diri.nilai
	}
}
var p = baru Penghitung(2)
p.tambah(3)
p.hasil()`, "5")
}
