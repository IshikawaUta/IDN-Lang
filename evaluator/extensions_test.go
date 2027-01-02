package evaluator

import (
	"bytes"
	"strings"
	"testing"

	"github.com/IshikawaUta/IDN-Lang/object"
	"github.com/IshikawaUta/IDN-Lang/stdlib"
)

func evalExtensionSource(t *testing.T, source string) object.Value {
	t.Helper()
	e := New()
	e.SetFilename("main.idn")
	cfg := stdlib.Config{Out: &bytes.Buffer{}, Call: e.CallFromBuiltin, Handler: e.CallHandler, ExecLock: e.Lock, ExecUnlock: e.Unlock}
	builtins := stdlib.NewEnvironment(cfg)
	e.SetGlobalEnvironment(builtins)
	return e.Eval(parseForTest(t, "main.idn", source), object.NewEnclosedEnvironment(builtins))
}

func expectExtensionValue(t *testing.T, source, want string) {
	t.Helper()
	value := evalExtensionSource(t, source)
	if err := runtimeErrorOf(value); err != nil {
		t.Fatalf("unexpected runtime error for %q: %s", source, err.Error())
	}
	if got := object.Inspect(value); got != want {
		t.Fatalf("for %q: got %q, want %q", source, got, want)
	}
}

func extensionRuntimeErrorFor(t *testing.T, source string) *RuntimeError {
	t.Helper()
	value := evalExtensionSource(t, source)
	err := runtimeErrorOf(value)
	if err == nil {
		t.Fatalf("expected runtime error for %q, got %#v", source, value)
	}
	return err
}

func TestEvaluatorSyntaxExtensions(t *testing.T) {
	expectExtensionValue(t, `fungsi f(a, b = a + 1, ...sisa) { kembalikan [a, b, sisa] }
[f(3), f(3, b = 10), f(1, 2, 3, 4)]`, `[[3, 4, []], [3, 10, []], [1, 2, [3, 4]]]`)

	expectExtensionValue(t, `kelas K {
	fungsi init(a, b = 2) { diri.v = a + b }
	fungsi tambah(x = 1) { kembalikan diri.v + x }
}
var k = baru K(3, b = 4)
[k.tambah(), k.tambah(x = 5), baru K(a = 1).tambah()]`, `[8, 12, 4]`)

	expectExtensionValue(t, `var x = 5
x += 3
var d = [10, 20]
d[1] *= 2
kelas K { fungsi init() { diri.v = 1 } }
var k = baru K()
k.v -= 4
[x, d, k.v]`, `[8, [10, 40], -3]`)

	expectValue(t, "var nama = \"Dina\"\n[\"Halo, ${nama}!\", \"${1 + 2}\", \"literal \\${x}\", `harga ${1 + 1}`]",
		`["Halo, Dina!", "3", "literal ${x}", "harga 2"]`)

	expectExtensionValue(t, `var log = []
coba { lempar "x" } tangkap (e) { log = log + ["c", e] } akhirnya { log = log + ["f"] }
log`, `["c", "x", "f"]`)

	expectExtensionValue(t, `var log = []
fungsi f() { coba { kembalikan 1 } akhirnya { log = log + ["fin"] } }
var r = f()
[r, log]`, `[1, ["fin"]]`)

	expectExtensionValue(t, `var log = []
coba { coba { lempar "boom" } akhirnya { log = log + ["f"] } } tangkap (e) { [e, log] }`, `["boom", ["f"]]`)

	expectExtensionValue(t, `coba { coba { lempar "a" } tangkap (e) { } akhirnya { lempar "b" } } tangkap (e) { e }`, `b`)

	expectExtensionValue(t, `var out = []
untuk i dalam [1, 2, 3, 4] {
	pilih i {
	kasus 1, 2 { out = out + ["a"] }
	kasus 3 { out = out + ["b"] }
	lainnya { out = out + ["c"] }
	}
}
out`, `["a", "a", "b", "c"]`)

	expectExtensionValue(t, `var out = []
untuk i dalam [1, 2, 3] {
	pilih i {
	kasus 2 { berhenti }
	lainnya { out = out + [i] }
	}
}
out`, `[1]`)

	expectExtensionValue(t, `var [a, b, ...sisa] = [1, 2, 3, 4]
var {"x": x, "y": y} = {"x": "X", "y": "Y", "z": 0}
var u = 0
var v = 0
[u, v] = [7, 8]
[a, b, sisa, x, y, u, v]`, `[1, 2, [3, 4], "X", "Y", 7, 8]`)

	expectExtensionValue(t, `var total = 0
untuk n dalam rentang(0, 5) { total += n }
var turun = []
untuk n dalam rentang(10, 0, -2) { turun = turun + [n] }
[total, panjang(rentang(0, 5)), rentang(0, 5)[2], tipe(rentang(0, 5)), turun, petakan(rentang(0, 3), fungsi(v) { kembalikan v * 2 })]`,
		`[10, 5, 2, "rentang", [10, 8, 6, 4, 2], [0, 2, 4]]`)
}

func TestEvaluatorSyntaxExtensionErrors(t *testing.T) {
	cases := map[string]string{
		`var [a, b] = [1]`:  "destrukturisasi daftar",
		`var {"a": x} = {}`: "kunci",
		`var x = "a"
x -= 1`: "operator '-'",
		`fungsi f(a, b = 1) { }
f()`: "membutuhkan 2 argumen",
		`fungsi f(a) { }
f(b = 1)`: "parameter bernama",
		`kelas K { }
baru K(x = 1)`: "tidak memiliki konstruktor",
		`tetap [a] = [1]
[a] = [2]`: "konstanta",
		`cetak(rentang(0, 5)[9])`:   "di luar batas",
		`cetak(rentang(0, 5)["x"])`: "indeks rentang",
		`rentang(0, 5, 0)`:          "tidak boleh 0",
		`rentang(5, 0)`:             "langkah rentang",
	}
	for src, want := range cases {
		err := extensionRuntimeErrorFor(t, src)
		if !strings.Contains(err.Message, want) {
			t.Fatalf("source %q: got %q, want substring %q", src, err.Message, want)
		}
	}
}
