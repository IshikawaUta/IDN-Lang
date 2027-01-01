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
	runEvaluatorBenchmark(b, source, "6765")
}

func runEvaluatorBenchmark(b *testing.B, source, want string) {
	b.Helper()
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
		if result == nil || result.Inspect() != want {
			b.Fatalf("hasil salah: %#v", result)
		}
	}
}

func BenchmarkFunctionCall(b *testing.B) {
	runEvaluatorBenchmark(b, `fungsi tambah(a, b) {
	kembalikan a + b
}
tambah(2, 3)`, "5")
}

func BenchmarkLoop(b *testing.B) {
	runEvaluatorBenchmark(b, `var total = 0
untuk i dalam [1, 2, 3, 4, 5, 6, 7, 8, 9, 10] {
	total = total + i
}
total`, "55")
}

func BenchmarkList(b *testing.B) {
	runEvaluatorBenchmark(b, `var d = [3, 1, 4, 1, 5]
d[2] = 9
[d[0], d[1], d[3]]`, "[3, 1, 1]")
}

func BenchmarkMap(b *testing.B) {
	runEvaluatorBenchmark(b, `var p = {"a": 1, "b": 2}
p["c"] = 3
[p["a"] + p["b"], p["c"]]`, "[3, 3]")
}

func BenchmarkText(b *testing.B) {
	runEvaluatorBenchmark(b, `var s = "halo dunia"
var hasil = s + "!" + s
hasil`, "halo dunia!halo dunia")
}

func BenchmarkMethod(b *testing.B) {
	runEvaluatorBenchmark(b, `kelas Penghitung {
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
