package vm

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/IshikawaUta/IDN-Lang/evaluator"
	"github.com/IshikawaUta/IDN-Lang/lexer"
	"github.com/IshikawaUta/IDN-Lang/object"
	"github.com/IshikawaUta/IDN-Lang/parser"
	"github.com/IshikawaUta/IDN-Lang/stdlib"
)

func newTestVM(t *testing.T, filename string) (*VM, *object.Environment) {
	t.Helper()
	machine := New()
	machine.SetFilename(filename)
	cfg := stdlib.Config{Out: &bytes.Buffer{}, Call: machine.CallFromBuiltin, Handler: machine.CallHandler, ExecLock: machine.Lock, ExecUnlock: machine.Unlock}
	builtins := stdlib.NewEnvironment(cfg)
	machine.RegisterModules(stdlib.NewModules(cfg))
	machine.SetGlobalEnvironment(builtins)
	return machine, object.NewEnclosedEnvironment(builtins)
}

func evalVM(t *testing.T, filename, source string) object.Value {
	t.Helper()
	machine, env := newTestVM(t, filename)
	p := parser.New(lexer.New(source))
	p.SetFilename(filename)
	program := p.ParseProgram()
	if errs := p.Errors(); len(errs) > 0 {
		t.Fatalf("parse error: %s", errs[0].Error())
	}
	return machine.Eval(program, env)
}

func expectVMValue(t *testing.T, source, want string) {
	t.Helper()
	value := evalVM(t, "main.idn", source)
	if err, ok := value.(*evaluator.RuntimeError); ok {
		t.Fatalf("unexpected runtime error: %s", err.Error())
	}
	if got := object.Inspect(value); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func expectVMError(t *testing.T, source, want string) {
	t.Helper()
	value := evalVM(t, "main.idn", source)
	err, ok := value.(*evaluator.RuntimeError)
	if !ok {
		t.Fatalf("expected runtime error, got %#v", value)
	}
	if !strings.Contains(err.Error(), want) {
		t.Fatalf("error %q does not contain %q", err.Error(), want)
	}
}

func TestVMLiteralsAndOperators(t *testing.T) {
	expectVMValue(t, `[1, "a", benar, kosong]`, `[1, "a", benar, kosong]`)
	expectVMValue(t, `5 / 2`, `2.5`)
	expectVMValue(t, `5 % 2`, `1`)
	expectVMValue(t, `1 < 2 && 3 >= 3`, `benar`)
	expectVMValue(t, `salah || 0`, `benar`)
	expectVMValue(t, `"a" + "b"`, `ab`)
	expectVMValue(t, `[1] + [2]`, `[1, 2]`)
	expectVMValue(t, `!kosong`, `benar`)
	expectVMValue(t, `-3`, `-3`)
}

func TestVMVariablesAndScope(t *testing.T) {
	expectVMValue(t, `var x = 1
x = x + 2
x`, `3`)
	expectVMValue(t, `var x = 1
{
    var x = 2
}
x`, `1`)
	expectVMValue(t, `tetap x = 1
x`, `1`)
	expectVMError(t, `tetap x = 1
x = 2`, "tidak dapat mengubah konstanta")
	expectVMError(t, `x = 1`, "belum dideklarasikan")
}

func TestVMControlFlow(t *testing.T) {
	expectVMValue(t, `jika benar { 1 } lainnya { 2 }`, `1`)
	expectVMValue(t, `jika salah { 1 } lainnya jika benar { 2 } lainnya { 3 }`, `2`)
	expectVMValue(t, `var x = 0
selama x < 3 {
    x = x + 1
}
x`, `3`)
	expectVMValue(t, `var hasil = []
untuk x dalam [1, 2, 3] {
    jika x == 2 { lanjutkan }
    tambah(hasil, x)
}
hasil`, `[1, 3]`)
	expectVMValue(t, `var hasil = []
untuk x dalam [1, 2, 3] {
    jika x == 3 { berhenti }
    tambah(hasil, x)
}
hasil`, `[1, 2]`)
}

func TestVMForSnapshotAndClosure(t *testing.T) {
	expectVMValue(t, `var d = [1, 2]
var fs = []
untuk x dalam d {
    tambah(fs, fungsi() { kembalikan x })
    tambah(d, 3)
}
[fs[0](), fs[1](), d]`, `[1, 2, [1, 2, 3, 3]]`)
	expectVMValue(t, `var hasil = []
untuk k dalam {"a": 1, "b": 2} { tambah(hasil, k) }
hasil`, `["a", "b"]`)
	expectVMValue(t, `var hasil = []
untuk c dalam "hé" { tambah(hasil, c) }
hasil`, `["h", "é"]`)
}

func TestVMFunctions(t *testing.T) {
	expectVMValue(t, `fungsi tambah(a, b) { kembalikan a + b }
tambah(2, 3)`, `5`)
	expectVMValue(t, `fungsi faktorial(n) {
    jika n <= 1 { kembalikan 1 }
    kembalikan n * faktorial(n - 1)
}
faktorial(5)`, `120`)
	expectVMValue(t, `var f = fungsi(x) { kembalikan x * 2 }
f(4)`, `8`)
	expectVMValue(t, `fungsi luar() {
    var x = 1
    kembalikan fungsi() { x = x + 1
        kembalikan x }
}
var f = luar()
[f(), f()]`, `[2, 3]`)
	expectVMError(t, `fungsi f(a) { kembalikan a }
f()`, "membutuhkan 1 argumen")
}

func TestVMCollections(t *testing.T) {
	expectVMValue(t, `var d = [1, 2]
d[1] = 5
d`, `[1, 5]`)
	expectVMValue(t, `var p = {"a": 1}
p["b"] = 2
[p["a"], p["b"], punya(p, "a")]`, `[1, 2, benar]`)
	expectVMError(t, `var d = [1]
d[2]`, "di luar batas")
	expectVMError(t, `var p = {}
p["x"]`, "tidak ditemukan")
	expectVMValue(t, `var d = [1]
var x = d
tambah(x, 2)
d`, `[1, 2]`)
}

func TestVMClasses(t *testing.T) {
	expectVMValue(t, `kelas Titik {
    fungsi init(x, y) { diri.x = x
        diri.y = y }
    fungsi jumlah() { kembalikan diri.x + diri.y }
}
var t = baru Titik(2, 3)
t.jumlah()`, `5`)
	expectVMValue(t, `kelas Induk {
    fungsi init(x) { diri.x = x }
    fungsi nilai() { kembalikan diri.x }
}
kelas Anak induk Induk {
    fungsi init(x) { induk.init(x) }
    fungsi nilai() { kembalikan induk.nilai() * 2 }
}
baru Anak(4).nilai()`, `8`)
	expectVMValue(t, `kelas A {
    fungsi sapa() { kembalikan "a" }
}
var a = baru A()
var f = a.sapa
f()`, `a`)
}

func TestVMMixins(t *testing.T) {
	expectVMValue(t, `kelas Sapa {
    fungsi sapa() { kembalikan "halo" }
}
kelas Orang campur Sapa {
    fungsi init(nama) { diri.nama = nama }
    fungsi nama_sapa() { kembalikan diri.sapa() + " " + diri.nama }
}
baru Orang("IDN").nama_sapa()`, `halo IDN`)
}

func TestVMErrors(t *testing.T) {
	expectVMValue(t, `coba { lempar "x" } tangkap (e) { e }`, `x`)
	expectVMValue(t, `coba { 1 / 0 } tangkap (e) { e }`, `pembagian dengan nol`)
	expectVMValue(t, `coba { lempar {"kode": 1} } tangkap (e) { e["kode"] }`, `1`)
	expectVMError(t, `lempar "x"`, "nilai dilempar: x")
	expectVMError(t, `fungsi f() { kembalikan 1 / 0 }
f()`, "pembagian dengan nol")
}

func TestVMStackAndRecursionLimit(t *testing.T) {
	value := evalVM(t, "main.idn", `fungsi f() { kembalikan f() }
f()`)
	err, ok := value.(*evaluator.RuntimeError)
	if !ok || !strings.Contains(err.Error(), "batas kedalaman rekursi") {
		t.Fatalf("unexpected result: %#v", value)
	}
	machine, env := newTestVM(t, "main.idn")
	machine.SetMaxDepth(20)
	p := parser.New(lexer.New(`fungsi f(n) { kembalikan f(n + 1) }
f(0)`))
	program := p.ParseProgram()
	result := machine.Eval(program, env)
	if err, ok := result.(*evaluator.RuntimeError); !ok || !strings.Contains(err.Error(), "maksimum 20") {
		t.Fatalf("unexpected result: %#v", result)
	}
}

func TestVMStepLimit(t *testing.T) {
	machine, env := newTestVM(t, "main.idn")
	machine.SetMaxSteps(20)
	p := parser.New(lexer.New(`var i = 0
selama benar {
	i = i + 1
}`))
	program := p.ParseProgram()
	result := machine.Eval(program, env)
	if err, ok := result.(*evaluator.RuntimeError); !ok || !strings.Contains(err.Error(), "batas langkah eksekusi terlampaui") {
		t.Fatalf("unexpected result: %#v", result)
	}
}

func TestVMBuiltinsAndCallbacks(t *testing.T) {
	expectVMValue(t, `petakan([1, 2], fungsi(x) { kembalikan x * 2 })`, `[2, 4]`)
	expectVMValue(t, `saring([1, 2, 3], fungsi(x) { kembalikan x > 1 })`, `[2, 3]`)
	expectVMValue(t, `panjang("héllo")`, `5`)
	expectVMValue(t, `impor "matematika"
matematika.akar(9)`, `3`)
}

func TestVMReflection(t *testing.T) {
	expectVMValue(t, `impor "refleksi"
kelas A {
    fungsi init() { diri.x = 1 }
    fungsi f() { kembalikan 1 }
}
var a = baru A()
[refleksi.nama_kelas(a), refleksi.metode(a), refleksi.field(a), refleksi.punya_metode(a, "f"), refleksi.panggil(a, "f")]`,
		`["A", ["f", "init"], ["x"], benar, 1]`)
}

func TestVMImports(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "bantu.idn"), []byte(`fungsi sapa(n) { kembalikan "halo " + n }`), 0o644); err != nil {
		t.Fatal(err)
	}
	machine, env := newTestVM(t, filepath.Join(dir, "main.idn"))
	p := parser.New(lexer.New(`impor "./bantu"
bantu.sapa("IDN")`))
	p.SetFilename(filepath.Join(dir, "main.idn"))
	program := p.ParseProgram()
	if errs := p.Errors(); len(errs) > 0 {
		t.Fatal(errs[0].Error())
	}
	value := machine.Eval(program, env)
	if err, ok := value.(*evaluator.RuntimeError); ok {
		t.Fatal(err.Error())
	}
	if got := object.Inspect(value); got != "halo IDN" {
		t.Fatalf("got %q", got)
	}
}

func TestVMPackageModuleAndComparisons(t *testing.T) {
	dir := t.TempDir()
	entry := filepath.Join(dir, "paket.idn")
	if err := os.WriteFile(entry, []byte(`fungsi nilai() { kembalikan "dari vm" }`), 0o644); err != nil {
		t.Fatal(err)
	}
	machine, env := newTestVM(t, filepath.Join(dir, "main.idn"))
	machine.RegisterPackageModule("paket", entry)
	p := parser.New(lexer.New(`impor "paket"
paket.nilai()`))
	p.SetFilename(filepath.Join(dir, "main.idn"))
	program := p.ParseProgram()
	if errs := p.Errors(); len(errs) > 0 {
		t.Fatal(errs[0].Error())
	}
	value := machine.Eval(program, env)
	if err, ok := value.(*evaluator.RuntimeError); ok {
		t.Fatal(err.Error())
	}
	if got := object.Inspect(value); got != "dari vm" {
		t.Fatalf("got %q", got)
	}
	expectVMValue(t, `"b" > "a"`, `benar`)
	expectVMValue(t, `jika salah { 1 } lainnya jika benar { 2 }`, `2`)
	expectVMError(t, `5.a`, "tidak dapat mengakses field")
	expectVMError(t, `"a" - 1`, "hanya dapat digunakan untuk Angka")
}

func TestVMCyclicImports(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a.idn"), []byte(`impor "./b"`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "b.idn"), []byte(`impor "./a"`), 0o644); err != nil {
		t.Fatal(err)
	}
	machine, env := newTestVM(t, filepath.Join(dir, "a.idn"))
	p := parser.New(lexer.New(`impor "./a"`))
	p.SetFilename(filepath.Join(dir, "main.idn"))
	program := p.ParseProgram()
	value := machine.Eval(program, env)
	err, ok := value.(*evaluator.RuntimeError)
	if !ok || !strings.Contains(err.Error(), "impor melingkar") {
		t.Fatalf("unexpected result: %#v", value)
	}
}
