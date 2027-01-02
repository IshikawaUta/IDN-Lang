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

func evalTreeForParityWithBuiltins(t *testing.T, source string) object.Value {
	t.Helper()
	p := parser.New(lexer.New(source))
	p.SetFilename("main.idn")
	program := p.ParseProgram()
	if errs := p.Errors(); len(errs) > 0 {
		t.Fatalf("parse error: %s", errs[0].Error())
	}
	ev := evaluator.New()
	ev.SetFilename("main.idn")
	cfg := stdlib.Config{Out: &bytes.Buffer{}, Call: ev.CallFromBuiltin, Handler: ev.CallHandler, ExecLock: ev.Lock, ExecUnlock: ev.Unlock}
	builtins := stdlib.NewEnvironment(cfg)
	ev.SetGlobalEnvironment(builtins)
	return ev.Eval(program, object.NewEnclosedEnvironment(builtins))
}

func TestVMSyntaxExtensionsParity(t *testing.T) {
	cases := []string{
		`fungsi f(a, b = a + 1, ...sisa) { kembalikan [a, b, sisa] }
[f(3), f(3, b = 10), f(1, 2, 3, 4)]`,
		`kelas K {
	fungsi init(a, b = 2) { diri.v = a + b }
	fungsi tambah(x = 1) { kembalikan diri.v + x }
}
var k = baru K(3, b = 4)
[k.tambah(), k.tambah(x = 5), baru K(a = 1).tambah()]`,
		`var x = 5
x += 3
var d = [10, 20]
d[1] *= 2
kelas K { fungsi init() { diri.v = 1 } }
var k = baru K()
k.v -= 4
[x, d, k.v]`,
		"var nama = \"Dina\"\n[\"Halo, ${nama}!\", \"${1 + 2}\", \"literal \\${x}\", `harga ${1 + 1}`]",
		`var log = []
coba { lempar "x" } tangkap (e) { log = log + ["c", e] } akhirnya { log = log + ["f"] }
log`,
		`var log = []
fungsi f() { coba { kembalikan 1 } akhirnya { log = log + ["fin"] } }
var r = f()
[r, log]`,
		`var log = []
coba { coba { lempar "boom" } akhirnya { log = log + ["f"] } } tangkap (e) { [e, log] }`,
		`coba { coba { lempar "a" } tangkap (e) { } akhirnya { lempar "b" } } tangkap (e) { e }`,
		`var out = []
untuk i dalam [1, 2, 3, 4] {
	pilih i {
	kasus 1, 2 { out = out + ["a"] }
	kasus 3 { out = out + ["b"] }
	lainnya { out = out + ["c"] }
	}
}
out`,
		`var out = []
untuk i dalam [1, 2, 3] {
	pilih i {
	kasus 2 { berhenti }
	lainnya { out = out + [i] }
	}
}
out`,
		`var [a, b, ...sisa] = [1, 2, 3, 4]
var {"x": x, "y": y} = {"x": "X", "y": "Y", "z": 0}
var u = 0
var v = 0
[u, v] = [7, 8]
[a, b, sisa, x, y, u, v]`,
		`var total = 0
untuk n dalam rentang(0, 5) { total += n }
var turun = []
untuk n dalam rentang(10, 0, -2) { turun = turun + [n] }
[total, panjang(rentang(0, 5)), rentang(0, 5)[2], tipe(rentang(0, 5)), turun, petakan(rentang(0, 3), fungsi(v) { kembalikan v * 2 })]`,
	}
	for _, source := range cases {
		t.Run(source, func(t *testing.T) {
			treeValue := evalTreeForParityWithBuiltins(t, source)
			if err, ok := treeValue.(*evaluator.RuntimeError); ok {
				t.Fatalf("evaluator error: %s", err.Error())
			}
			vmValue := evalVM(t, "main.idn", source)
			if err, ok := vmValue.(*evaluator.RuntimeError); ok {
				t.Fatalf("vm error: %s", err.Error())
			}
			if treeInspect, vmInspect := object.Inspect(treeValue), object.Inspect(vmValue); treeInspect != vmInspect {
				t.Fatalf("parity mismatch: evaluator=%q vm=%q", treeInspect, vmInspect)
			}
		})
	}
}

func TestVMSyntaxExtensionErrorsParity(t *testing.T) {
	cases := []string{
		`var [a, b] = [1]`,
		`var {"a": x} = {}`,
		"var x = \"a\"\nx -= 1",
		"fungsi f(a, b = 1) { }\nf()",
		"fungsi f(a) { }\nf(b = 1)",
		"kelas K { }\nbaru K(x = 1)",
		"tetap [a] = [1]\n[a] = [2]",
		`cetak(rentang(0, 5)[9])`,
		`cetak(rentang(0, 5)["x"])`,
		`rentang(0, 5, 0)`,
		`rentang(5, 0)`,
	}
	for _, source := range cases {
		t.Run(source, func(t *testing.T) {
			treeValue := evalTreeForParityWithBuiltins(t, source)
			treeErr, ok := treeValue.(*evaluator.RuntimeError)
			if !ok {
				t.Fatalf("evaluator expected runtime error, got %#v", treeValue)
			}
			vmValue := evalVM(t, "main.idn", source)
			vmErr, ok := vmValue.(*evaluator.RuntimeError)
			if !ok {
				t.Fatalf("vm expected runtime error, got %#v", vmValue)
			}
			if treeErr.Error() != vmErr.Error() {
				t.Fatalf("error mismatch:\nevaluator=%s\nvm=%s", treeErr.Error(), vmErr.Error())
			}
		})
	}
}
