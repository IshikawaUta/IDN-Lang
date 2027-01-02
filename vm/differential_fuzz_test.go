package vm

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/IshikawaUta/IDN-Lang/ast"
	"github.com/IshikawaUta/IDN-Lang/evaluator"
	"github.com/IshikawaUta/IDN-Lang/lexer"
	"github.com/IshikawaUta/IDN-Lang/object"
	"github.com/IshikawaUta/IDN-Lang/parser"
	"github.com/IshikawaUta/IDN-Lang/stdlib"
)

const (
	fuzzMaxSteps      = 100
	fuzzStepLimitText = "batas langkah eksekusi terlampaui"
)

type fuzzOutcome struct {
	stdout       string
	runtimeError string
	valueType    string
	value        string
	formatError  string
	panicValue   string
}

var differentialSeeds = []string{
	`1 + 2 * 3`,
	`var x = [1, 2, 3]
x[1] = 9
x`,
	`var p = {"a": 1, "b": 2}
p["c"] = 3
p["a"] = 0
p`,
	`fungsi tambah(a, b) { kembalikan a + b }
tambah(2, 3)`,
	`fungsi buat() {
	var n = 0
	kembalikan fungsi() {
		n = n + 1
		kembalikan n
	}
}
var f = buat()
[f(), f(), f()]`,
	`var hasil = []
untuk x dalam [1, 2, 3] {
	hasil = hasil + [x * 2]
}
hasil`,
	`var hasil = []
untuk c dalam "abc" {
	hasil = hasil + [c]
}
hasil`,
	`var p = {"a": 1, "b": 2}
var k = []
untuk x dalam p {
	k = k + [x]
}
k`,
	`var i = 0
var total = 0
selama i < 5 {
	total = total + i
	i = i + 1
}
total`,
	`coba {
		var x = 1 / 0
	} tangkap (e) {
		cetak("tangkap:", e)
	}`,
	`fungsi f() { lempar "boom" }
coba { f() } tangkap (e) { cetak(e) }`,
	`kelas Hewan {
	fungsi init(nama) { diri.nama = nama }
	fungsi suara() { kembalikan diri.nama + " bersuara" }
}
kelas Kucing induk Hewan {
	fungsi suara() { kembalikan induk.suara() + " meong" }
}
(baru Kucing("Milo")).suara()`,
	`kelas A { fungsi nilai() { kembalikan 1 } }
kelas B { fungsi nilai() { kembalikan 2 } }
kelas C induk A campur B { }
(baru C()).nilai()`,
	`var d = [1, 2, 3]
[d[0], d[1], d[2]]`,
	`var x = 5
x.a = 1`,
	`var x = 5
x[0] = 1`,
	`var d = [1]
d[9] = 1`,
	`var p = {"a": 1}
p[[]] = 2`,
	`fungsi efek() { cetak("efek"); kembalikan 1 }
var x = 5
x[efek()] = efek()`,
	`fungsi efek() { cetak("efek"); kembalikan 1 }
var x = 5
baru x(efek())`,
	`fungsi efek() { cetak("efek"); kembalikan 1 }
var p = {[]: efek(), "x": efek()}`,
	`var d = [1]
d[
	5
]`,
	`var p = {"a": 1}
p[
	[]
]`,
	`var p = {"a": 1}
p[
	"b"
]`,
	`var d = []
d[
	0
] = 1`,
	`var p = {}
p[
	[]
] = 1`,
	`var Bukan = 5
kelas Anak induk Bukan { }`,
	`var Bukan = 5
kelas Anak campur Bukan { }`,
	`var x = 5
(x).m()`,
	`kelas A { }
var a = baru A()
a.f = fungsi(x) { cetak("lama") }
fungsi ubah() {
	a.f = fungsi(x) { cetak("baru") }
	kembalikan 1
}
a.f(ubah())`,
	`cetak(petakan([1, 2, 3], fungsi(x) { kembalikan x * 2 }))`,
	`cetak(saring([1, 2, 3], fungsi(x) { kembalikan x > 1 }))`,
	`var d = [3, 1, 2]
urutkan(d)
d`,
	`var p = {"b": 2, "a": 1}
[kunci(p), nilai(p), punya(p, "a")]`,
	`cetak(tipe(kosong), ke_teks(salah), ke_boolean([]))`,
	`var s = "Halo, IDN"
[pisah(s, ", "), besar(s), kecil(s), potong(s, 0, 4), cari(s, "IDN")]`,
	`var f = fungsi() { }
f()`,
	`cetak(1 == 1, 1 != 2, "a" < "b")`,
	`untuk A dalam!""{}`,
	`0[A]%=0`,
	`var nama = "Dina"
["Halo, ${nama}!", "${1 + 2}", "literal \${x}", ` + "`harga ${1 + 1}`" + `]`,
	`fungsi f(a, b = a + 1, ...sisa) { kembalikan [a, b, sisa] }
[f(3), f(3, b = 10), f(1, 2, 3, 4)]`,
	`var x = 5
x += 3
var d = [10, 20]
d[1] *= 2
var s = "a"
s += "b"
[x, d, s]`,
	`coba { lempar "a" } tangkap (e) { cetak(e) } akhirnya { cetak("f") }`,
	`var out = []
untuk i dalam [1, 2, 3] {
	pilih i {
	kasus 1, 2 { out = out + ["a"] }
	lainnya { out = out + ["b"] }
	}
}
out`,
	`var [a, b, ...sisa] = [1, 2, 3, 4]
var {"x": x} = {"x": "X"}
[a, b, sisa, x]`,
	`var total = 0
untuk n dalam rentang(0, 5) { total += n }
[total, panjang(rentang(0, 5)), rentang(0, 5)[2]]`,
	`var x: Angka = 1
x = 2
x`,
	`antarmuka Bisa { fungsi f(): Teks }
kelas K { fungsi f(): Teks { kembalikan "hai" } }
fungsi sapa(p: Bisa): Teks { kembalikan p.f() }
sapa(baru K())`,
	`enum W { A, B }
var out = []
untuk w dalam W { out = out + [w] }
[W.A, W[1], out]`,
	`kelas K {
	privat fungsi r(): Angka { kembalikan 1 }
	privat n: Angka
	statis fungsi s(a: Angka): Angka { kembalikan a * 2 }
	statis v: Teks
	fungsi init() { diri.n = 2 }
	fungsi hasil(): Angka { kembalikan diri.n + diri.r() }
}
var k = baru K()
K.v = "x"
[K.s(3), k.hasil(), K.v]`,
	`coba { 1 / 0 } tangkap (e: KesalahanTipe) { "tipe" } tangkap (e: KesalahanNilai) { e }`,
	`kelas E induk KesalahanNilai { }
coba { lempar baru E() } tangkap (e: KesalahanNilai) { "turunan" }`,
}

func FuzzDifferential(f *testing.F) {
	for _, seed := range differentialSeeds {
		f.Add([]byte(seed))
	}
	f.Fuzz(func(t *testing.T, input []byte) {
		if len(input) > 64*1024 {
			t.Skip()
		}
		source := string(input)
		program := parseDifferentialProgram(source)
		if program == nil {
			return
		}
		evalResult := runDifferentialEvaluator(program)
		vmResult := runDifferentialVM(program)
		if evalResult.panicValue != "" || vmResult.panicValue != "" {
			t.Fatalf("panic saat menjalankan program %q:\nevaluator=%+v\nvm=%+v", source, evalResult, vmResult)
		}
		evalLimited := strings.Contains(evalResult.runtimeError, fuzzStepLimitText)
		vmLimited := strings.Contains(vmResult.runtimeError, fuzzStepLimitText)
		if evalLimited || vmLimited {
			return
		}
		if evalResult != vmResult {
			t.Fatalf("hasil evaluator dan VM berbeda untuk program %q:\nevaluator=%+v\nvm=%+v", source, evalResult, vmResult)
		}
	})
}

func parseDifferentialProgram(source string) *ast.Program {
	p := parser.New(lexer.New(source))
	p.SetFilename("fuzz.idn")
	program := p.ParseProgram()
	if len(p.Errors()) > 0 {
		return nil
	}
	for _, stmt := range program.Statements {
		if _, ok := stmt.(*ast.ImportStmt); ok {
			return nil
		}
	}
	return program
}

func differentialConfig(out *bytes.Buffer, call stdlib.CallFunc) stdlib.Config {
	return stdlib.Config{
		In:          strings.NewReader(""),
		Out:         out,
		Call:        call,
		RandFloat:   func() float64 { return 0 },
		Now:         func() time.Time { return time.Unix(0, 0).UTC() },
		Sleep:       func(time.Duration) {},
		Permissions: &stdlib.Permissions{},
	}
}

func recordDifferentialValue(out *fuzzOutcome, value object.Value) {
	out.valueType = object.TypeName(value)
	formatted, err := object.Format(value)
	if err != nil {
		out.formatError = err.Error()
		return
	}
	out.value = formatted
}

func runDifferentialEvaluator(program *ast.Program) (out fuzzOutcome) {
	defer func() {
		if recovered := recover(); recovered != nil {
			out.panicValue = fmt.Sprintf("%T: %v", recovered, recovered)
		}
	}()
	var output bytes.Buffer
	ev := evaluator.New()
	ev.SetFilename("fuzz.idn")
	ev.SetMaxSteps(fuzzMaxSteps)
	cfg := differentialConfig(&output, ev.CallFromBuiltin)
	cfg.Handler = ev.CallHandler
	cfg.ExecLock = ev.Lock
	cfg.ExecUnlock = ev.Unlock
	builtins := stdlib.NewEnvironment(cfg)
	modules := stdlib.NewModules(cfg)
	delete(modules, "berkas")
	ev.RegisterModules(modules)
	ev.SetGlobalEnvironment(builtins)
	env := object.NewEnclosedEnvironment(builtins)
	value := ev.Eval(program, env)
	out.stdout = output.String()
	if runtimeErr, ok := value.(*evaluator.RuntimeError); ok {
		out.runtimeError = runtimeErr.Error()
		return out
	}
	recordDifferentialValue(&out, value)
	return out
}

func runDifferentialVM(program *ast.Program) (out fuzzOutcome) {
	defer func() {
		if recovered := recover(); recovered != nil {
			out.panicValue = fmt.Sprintf("%T: %v", recovered, recovered)
		}
	}()
	var output bytes.Buffer
	machine := New()
	machine.SetFilename("fuzz.idn")
	machine.SetMaxSteps(fuzzMaxSteps)
	cfg := differentialConfig(&output, machine.CallFromBuiltin)
	cfg.Handler = machine.CallHandler
	cfg.ExecLock = machine.Lock
	cfg.ExecUnlock = machine.Unlock
	builtins := stdlib.NewEnvironment(cfg)
	modules := stdlib.NewModules(cfg)
	delete(modules, "berkas")
	machine.RegisterModules(modules)
	machine.SetGlobalEnvironment(builtins)
	env := object.NewEnclosedEnvironment(builtins)
	value := machine.Eval(program, env)
	out.stdout = output.String()
	if runtimeErr, ok := value.(*evaluator.RuntimeError); ok {
		out.runtimeError = runtimeErr.Error()
		return out
	}
	recordDifferentialValue(&out, value)
	return out
}
