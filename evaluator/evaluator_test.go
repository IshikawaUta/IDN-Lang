package evaluator

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/IshikawaUta/IDN-Lang/ast"
	"github.com/IshikawaUta/IDN-Lang/lexer"
	"github.com/IshikawaUta/IDN-Lang/object"
	"github.com/IshikawaUta/IDN-Lang/parser"
)

func parseForTest(t *testing.T, filename, src string) *ast.Program {
	t.Helper()
	p := parser.New(lexer.New(src))
	p.SetFilename(filename)
	program := p.ParseProgram()
	if errs := p.Errors(); len(errs) > 0 {
		t.Fatalf("parse error for %q: %s", src, errs[0].Error())
	}
	return program
}

func evalAt(t *testing.T, filename, src string, env *object.Environment) object.Value {
	t.Helper()
	e := New()
	e.SetFilename(filename)
	return e.Eval(parseForTest(t, filename, src), env)
}

func evalSource(t *testing.T, src string) object.Value {
	t.Helper()
	return evalAt(t, "main.idn", src, object.NewEnvironment())
}

func evalWithEnv(t *testing.T, src string, env *object.Environment) object.Value {
	t.Helper()
	return evalAt(t, "main.idn", src, env)
}

func expectValue(t *testing.T, src, want string) {
	t.Helper()
	value := evalSource(t, src)
	if err := runtimeErrorOf(value); err != nil {
		t.Fatalf("unexpected runtime error for %q: %s", src, err.Error())
	}
	if isControlFlow(value) {
		t.Fatalf("unexpected control flow for %q: %#v", src, value)
	}
	if got := object.Inspect(value); got != want {
		t.Fatalf("for %q: got %q, want %q", src, got, want)
	}
}

func runtimeErrorFor(t *testing.T, src string) *RuntimeError {
	t.Helper()
	value := evalSource(t, src)
	err := runtimeErrorOf(value)
	if err == nil {
		t.Fatalf("expected runtime error for %q, got %#v (%s)", src, value, object.Inspect(value))
	}
	return err
}

func envValue(t *testing.T, env *object.Environment, name string) object.Value {
	t.Helper()
	value, ok := env.Get(name)
	if !ok {
		t.Fatalf("variable %q not found", name)
	}
	return value
}

func TestLiteralAndArithmeticExpressions(t *testing.T) {
	cases := []struct {
		name string
		src  string
		want string
	}{
		{"angka", "42", "42"},
		{"teks", `"halo"`, "halo"},
		{"benar", "benar", "benar"},
		{"salah", "salah", "salah"},
		{"kosong", "kosong", "kosong"},
		{"tambah angka", "1 + 2.5", "3.5"},
		{"kurang", "5 - 8", "-3"},
		{"kali", "6 * 7", "42"},
		{"bagi desimal", "5 / 2", "2.5"},
		{"modulus bulat", "5 % 2", "1"},
		{"modulus positif", "7 % 3", "1"},
		{"negatif", "-5 + 2", "-3"},
		{"tambah teks", `"a" + "b"`, "ab"},
		{"tambah daftar", "[1, 2] + [3]", "[1, 2, 3]"},
		{"presedensi", "2 * 3 + 1", "7"},
		{"kurung", "(2 + 3) * 4", "20"},
		{"tidak", "!salah", "benar"},
		{"tidak nol", "!0", "salah"},
		{"tidak kosong", "!kosong", "benar"},
		{"dan short circuit", "salah && (1 / 0)", "salah"},
		{"atau short circuit", "benar || (1 / 0)", "benar"},
		{"dan truthiness", "benar && 1", "benar"},
		{"atau truthiness", "salah || 0", "benar"},
		{"kurang dari angka", "1 < 2", "benar"},
		{"lebih dari teks", `"b" > "a"`, "benar"},
		{"kurang sama dengan", "2 <= 2", "benar"},
		{"lebih sama dengan", `"a" >= "b"`, "salah"},
		{"sama angka", "1 == 1.0", "benar"},
		{"tidak sama teks", `"a" != "b"`, "benar"},
		{"sama kosong", "kosong == kosong", "benar"},
		{"sama daftar referensi", "[1] == [1]", "salah"},
		{"sama peta referensi", "var p = {\"a\": 1}\nvar q = {\"a\": 1}\np == q", "salah"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			expectValue(t, tc.src, tc.want)
		})
	}
}

func TestArithmeticAndOperatorErrors(t *testing.T) {
	cases := []struct {
		name string
		src  string
		want string
	}{
		{"bagi nol", "1 / 0", "pembagian dengan nol"},
		{"modulus nol", "1 % 0", "modulus dengan nol"},
		{"modulus angka", "5.5 % 2", "operator '%' hanya dapat digunakan untuk Bulat"},
		{"tambah salah tipe", `"a" + 1`, "operator '+' tidak dapat digunakan"},
		{"tambah daftar angka", "[1] + 1", "operator '+' tidak dapat digunakan"},
		{"kurang teks", `"a" - 1`, "operator '-' hanya dapat digunakan untuk Angka"},
		{"kali boolean", "benar * 2", "operator '*' hanya dapat digunakan untuk Angka"},
		{"negatif teks", `-"a"`, "operator '-' hanya dapat digunakan untuk Angka"},
		{"banding salah tipe", `1 < "2"`, "hanya dapat membandingkan sesama Angka atau sesama Teks"},
		{"banding daftar", "[1] < [2]", "hanya dapat membandingkan sesama Angka atau sesama Teks"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := runtimeErrorFor(t, tc.src)
			if !strings.Contains(err.Message, tc.want) {
				t.Fatalf("got %q, want substring %q", err.Message, tc.want)
			}
		})
	}
}

func TestVariablesScopeAndConstants(t *testing.T) {
	env := object.NewEnvironment()
	evalWithEnv(t, "var x = 1\n{ var x = 2; x = 3 }\nx = x + 10\nx", env)
	if got := envValue(t, env, "x").Inspect(); got != "11" {
		t.Fatalf("got %s, want 11", got)
	}

	env = object.NewEnvironment()
	evalWithEnv(t, "tetap d = [1]\nd[0] = 2\nd", env)
	if got := envValue(t, env, "d").Inspect(); got != "[2]" {
		t.Fatalf("const list content not mutable: %s", got)
	}
}

func TestVariableErrors(t *testing.T) {
	cases := []struct {
		name string
		src  string
		want string
	}{
		{"redeclare var", "var x = 1\nvar x = 2", "sudah dideklarasikan"},
		{"redeclare const", "tetap x = 1\ntetap x = 2", "sudah dideklarasikan"},
		{"assign const", "tetap x = 1\nx = 2", "tidak dapat mengubah konstanta"},
		{"assign undeclared", "x = 1", "belum dideklarasikan"},
		{"read undeclared", "x", "identifier 'x' belum dideklarasikan"},
		{"const shadowing block", "tetap x = 1\n{ var x = 2 }", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if tc.want == "" {
				evalSource(t, tc.src)
				return
			}
			err := runtimeErrorFor(t, tc.src)
			if !strings.Contains(err.Message, tc.want) {
				t.Fatalf("got %q, want substring %q", err.Message, tc.want)
			}
		})
	}
}

func TestIfElseIfElse(t *testing.T) {
	src := `fungsi label(n) {
	jika n < 0 { kembalikan "negatif" }
	lainnya jika n == 0 { kembalikan "nol" }
	lainnya { kembalikan "positif" }
}
[label(-1), label(0), label(5)]`
	expectValue(t, src, `["negatif", "nol", "positif"]`)
}

func TestWhileLoopBreakContinue(t *testing.T) {
	src := `var i = 0
var jumlah = 0
selama i < 10 {
	i = i + 1
	jika i == 3 { lanjutkan }
	jika i == 6 { berhenti }
	jumlah = jumlah + i
}
jumlah`
	expectValue(t, src, "12")
}

func TestForListMapText(t *testing.T) {
	expectValue(t, `var hasil = []
untuk x dalam [1, 2, 3] { hasil = hasil + [x * 2] }
hasil`, "[2, 4, 6]")

	expectValue(t, `var p = {"b": 2, "a": 1, 3: benar}
var ks = []
untuk k dalam p { ks = ks + [k] }
ks`, `["b", "a", 3]`)

	expectValue(t, `var cs = []
untuk c dalam "hé" { cs = cs + [c] }
cs`, `["h", "é"]`)
}

func TestForClosureCapturesIterationValue(t *testing.T) {
	src := `var fs = []
untuk x dalam [1, 2, 3] {
	fs = fs + [fungsi() { kembalikan x }]
}
[fs[0](), fs[1](), fs[2]()]`
	expectValue(t, src, "[1, 2, 3]")
}

func TestForIterationSnapshot(t *testing.T) {
	env := object.NewEnvironment()
	evalWithEnv(t, `var d = [1, 2, 3]
var out = []
untuk x dalam d {
	out = out + [x]
	d[0] = 99
}
out`, env)
	if got := envValue(t, env, "out").Inspect(); got != "[1, 2, 3]" {
		t.Fatalf("iteration affected: %s", got)
	}
	if got := envValue(t, env, "d").Inspect(); got != "[99, 2, 3]" {
		t.Fatalf("d = %s", got)
	}
}

func TestForErrors(t *testing.T) {
	err := runtimeErrorFor(t, "untuk x dalam 5 { }")
	if !strings.Contains(err.Message, "tidak dapat mengiterasi") {
		t.Fatalf("got %q", err.Message)
	}
}

func TestFunctionsClosuresRecursion(t *testing.T) {
	expectValue(t, `fungsi faktorial(n) {
	jika n <= 1 { kembalikan 1 }
	kembalikan n * faktorial(n - 1)
}
faktorial(6)`, "720")

	expectValue(t, `fungsi buat() {
	var n = 0
	kembalikan fungsi() { n = n + 1; kembalikan n }
}
var c = buat()
[c(), c(), c()]`, "[1, 2, 3]")

	expectValue(t, `fungsi tanpa() { }
tanpa()`, "kosong")

	expectValue(t, `fungsi awal() {
	untuk x dalam [1, 2] { kembalikan x }
}
awal()`, "1")
}

func TestFunctionErrors(t *testing.T) {
	cases := []struct {
		name string
		src  string
		want string
	}{
		{"arity kurang", "fungsi f(a, b) { kembalikan a + b }\nf(1)", "membutuhkan 2 argumen"},
		{"arity lebih", "fungsi f() { }\nf(1)", "membutuhkan 0 argumen"},
		{"call number", "5()", "tidak dapat memanggil nilai bertipe Bulat"},
		{"call kosong", "kosong()", "tidak dapat memanggil nilai bertipe Kosong"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := runtimeErrorFor(t, tc.src)
			if !strings.Contains(err.Message, tc.want) {
				t.Fatalf("got %q, want substring %q", err.Message, tc.want)
			}
		})
	}
}

func TestCollectionsReferenceAndIndexing(t *testing.T) {
	expectValue(t, `fungsi ubah(d) { d[0] = 9 }
var d = [1, 2]
ubah(d)
d`, "[9, 2]")

	expectValue(t, `fungsi ubah(p) { p["a"] = 9 }
var p = {"a": 1}
ubah(p)
p`, `{"a": 9}`)

	expectValue(t, `var a = [1]
var b = a + [2]
[a, b]`, "[[1], [1, 2]]")

	expectValue(t, `var p = {"b": 2, "a": 1}
p["c"] = 3
p["a"] = 0
p`, `{"b": 2, "a": 0, "c": 3}`)

	expectValue(t, `var d = [10, 20, 30]
d[1]`, "20")

	expectValue(t, `var p = {benar: "ya", 2: "dua"}
[p[benar], p[2]]`, `["ya", "dua"]`)
}

func TestCollectionErrors(t *testing.T) {
	cases := []struct {
		name string
		src  string
		want string
	}{
		{"indeks negatif", "[1, 2][-1]", "di luar batas"},
		{"indeks terlalu besar", "[1, 2][2]", "di luar batas"},
		{"indeks pecahan", "[1, 2][0.5]", "bilangan bulat"},
		{"indeks teks", `[1]["0"]`, "indeks daftar harus berupa bilangan bulat"},
		{"kunci hilang", "var p = {\"a\": 1}\np[\"b\"]", "tidak ditemukan pada peta"},
		{"kunci bukan tipe valid", "var p = {[]: 1}", "kunci peta harus bertipe"},
		{"index angka", "5[0]", "tidak dapat mengindeks"},
		{"assign indeks angka", "var x = 5\nx[0] = 1", "tidak dapat mengatur indeks"},
		{"assign indeks hilang", "var d = []\nd[0] = 1", "di luar batas"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := runtimeErrorFor(t, tc.src)
			if !strings.Contains(err.Message, tc.want) {
				t.Fatalf("got %q, want substring %q", err.Message, tc.want)
			}
		})
	}
}

func TestOOPBasicClassAndConstructor(t *testing.T) {
	src := `kelas Titik {
	fungsi init(x, y) {
		diri.x = x
		diri.y = y
	}
	fungsi jumlah() { kembalikan diri.x + diri.y }
}
var t = baru Titik(2, 3)
[t.x, t.y, t.jumlah()]`
	expectValue(t, src, "[2, 3, 5]")
}

func TestOOPInitReturnIgnored(t *testing.T) {
	value := evalSource(t, `kelas Kosong { fungsi init() { kembalikan 99 } }
baru Kosong()`)
	if _, ok := value.(*object.Instans); !ok {
		t.Fatalf("got %T, want *object.Instans", value)
	}
	if value.Inspect() != "<instans Kosong>" {
		t.Fatalf("inspect = %q", value.Inspect())
	}
}

func TestOOPInheritanceAndSuper(t *testing.T) {
	src := `kelas Induk {
	fungsi init(n) { diri.n = n }
	fungsi nama() { kembalikan "induk" }
}
kelas Anak induk Induk {
	fungsi init(n) { induk.init(n) }
	fungsi nama() { kembalikan "anak:" + diri.n }
}
var a = baru Anak("x")
[a.n, a.nama()]`
	expectValue(t, src, `["x", "anak:x"]`)

	expectValue(t, `kelas A { fungsi f() { kembalikan "A" } }
kelas B induk A { fungsi f() { kembalikan induk.f() + "B" } }
(baru B()).f()`, "AB")

	expectValue(t, `kelas A { fungsi f() { kembalikan "A" } }
kelas B induk A { }
(baru B()).f()`, "A")

	expectValue(t, `kelas A { fungsi f() { kembalikan "A" } }
kelas B induk A { fungsi f() { kembalikan "B" } }
kelas C induk B { fungsi f() { kembalikan induk.f() + "C" } }
(baru C()).f()`, "BC")
}

func TestOOPBoundMethodAndSelfClosure(t *testing.T) {
	expectValue(t, `kelas A { fungsi f() { kembalikan 7 } }
var a = baru A()
var g = a.f
g()`, "7")

	expectValue(t, `kelas A {
	fungsi init() { diri.x = 5 }
	fungsi f() {
		var g = fungsi() { kembalikan diri.x }
		kembalikan g()
	}
}
(baru A()).f()`, "5")
}

func TestOOPErrors(t *testing.T) {
	cases := []struct {
		name string
		src  string
		want string
	}{
		{"metode pada teks", `"halo".jarak()`, "tidak dapat memanggil metode 'jarak' pada nilai bertipe Teks"},
		{"field pada angka", "var x = 5\nx.a", "tidak dapat mengakses field 'a' pada nilai bertipe Bulat"},
		{"metode hilang", "kelas A { }\n(baru A()).f()", "metode 'f' tidak ditemukan"},
		{"field hilang", "kelas A { }\n(baru A()).x", "field atau metode 'x' tidak ditemukan"},
		{"init kurang argumen", "kelas A { fungsi init(a) {} }\nbaru A()", "membutuhkan 1 argumen"},
		{"init tanpa konstruktor", "kelas A { }\nbaru A(1)", "tidak memiliki konstruktor 'init'"},
		{"baru bukan kelas", "var A = 5\nbaru A()", "baru hanya dapat digunakan dengan kelas"},
		{"induk tidak ada", "kelas A induk B { }", "kelas induk 'B' belum dideklarasikan"},
		{"induk bukan kelas", "var B = 1\nkelas A induk B { }", "bukan kelas"},
		{"diri di luar metode", "diri", "diri hanya dapat digunakan di dalam metode"},
		{"induk di luar metode", "induk", "induk hanya dapat digunakan di dalam metode kelas yang memiliki induk"},
		{"induk tanpa induk", "kelas A { fungsi f() { kembalikan induk } }\n(baru A()).f()", "induk hanya dapat digunakan di dalam metode kelas yang memiliki induk"},
		{"field assign non instans", "var x = 1\nx.a = 2", "tidak dapat mengatur field"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := runtimeErrorFor(t, tc.src)
			if !strings.Contains(err.Message, tc.want) {
				t.Fatalf("got %q, want substring %q", err.Message, tc.want)
			}
		})
	}
}

func TestClassMixins(t *testing.T) {
	expectValue(t, `kelas Sapa {
	fungsi sapa() { kembalikan "halo" }
}
kelas Nama {
	fungsi nama() { kembalikan "IDN" }
}
kelas Orang campur Sapa, Nama {
	fungsi init(n) { diri.n = n }
	fungsi gabung() { kembalikan diri.sapa() + " " + diri.nama() + " " + diri.n }
}
var o = baru Orang("v1")
[o.sapa(), o.nama(), o.gabung()]`, `["halo", "IDN", "halo IDN v1"]`)

	expectValue(t, `kelas Induk { fungsi nilai() { kembalikan "induk" } }
kelas Mixin { fungsi nilai() { kembalikan "mixin" } }
kelas Anak induk Induk campur Mixin { }
(baru Anak()).nilai()`, "mixin")

	err := runtimeErrorFor(t, `kelas A campur Hilang { }`)
	if !strings.Contains(err.Message, "mixin 'Hilang' belum dideklarasikan") {
		t.Fatalf("got %q", err.Message)
	}
	err = runtimeErrorFor(t, `var B = 1
kelas A campur B { }`)
	if !strings.Contains(err.Message, "bukan kelas") {
		t.Fatalf("got %q", err.Message)
	}
}

func TestTryCatchRuntimeErrorAsText(t *testing.T) {
	env := object.NewEnvironment()
	evalWithEnv(t, `var hasil = ""
coba { var x = 1 / 0 } tangkap (e) { hasil = e }`, env)
	value := envValue(t, env, "hasil")
	if value.Type() != "teks" || value.Inspect() != "pembagian dengan nol" {
		t.Fatalf("got %s %q", value.Type(), value.Inspect())
	}
}

func TestTryCatchThrownValue(t *testing.T) {
	env := object.NewEnvironment()
	evalWithEnv(t, `var hasil = kosong
coba { lempar {"a": 1} } tangkap (e) { hasil = e }`, env)
	value := envValue(t, env, "hasil")
	if value.Type() != "peta" || value.Inspect() != `{"a": 1}` {
		t.Fatalf("got %s %q", value.Type(), value.Inspect())
	}
}

func TestTryCatchReturnAndControlFlow(t *testing.T) {
	expectValue(t, `fungsi f() {
	coba { kembalikan 1 } tangkap (e) { kembalikan 2 }
}
f()`, "1")

	expectValue(t, `fungsi f() {
	coba { lempar 5 } tangkap (e) { kembalikan e }
}
f()`, "5")

	expectValue(t, `var s = 0
untuk x dalam [1, 2, 3] {
	coba {
		jika x == 2 { lanjutkan }
		s = s + x
	} tangkap (e) { }
}
s`, "4")
}

func TestTryRethrowAndNested(t *testing.T) {
	err := runtimeErrorFor(t, `coba { lempar "a" } tangkap (e) { lempar "b" }`)
	if !err.IsThrow || err.Thrown.Inspect() != "b" {
		t.Fatalf("unexpected error: %#v", err)
	}
	err = runtimeErrorFor(t, `coba {
	coba { lempar 1 } tangkap (e) { lempar e + 1 }
} tangkap (e) { lempar e * 10 }`)
	if !err.IsThrow || err.Thrown.Inspect() != "20" {
		t.Fatalf("unexpected nested throw: %#v", err)
	}
}

func TestUncaughtThrow(t *testing.T) {
	err := runtimeErrorFor(t, `lempar "boom"`)
	if !err.IsThrow || err.Thrown.Inspect() != "boom" {
		t.Fatalf("unexpected error: %#v", err)
	}
	if !strings.Contains(err.Error(), "nilai dilempar: boom") {
		t.Fatalf("error = %s", err.Error())
	}
	if !strings.Contains(err.Error(), "Jejak pemanggilan:") {
		t.Fatalf("missing stack: %s", err.Error())
	}
}

func TestRuntimeErrorFormatAndStack(t *testing.T) {
	err := runtimeErrorFor(t, `fungsi batin() { kembalikan 1 / 0 }
fungsi tengah() { kembalikan batin() }
tengah()`)
	text := err.Error()
	prefix := "Kesalahan Runtime pada main.idn baris 1, kolom "
	if !strings.HasPrefix(text, prefix) {
		t.Fatalf("bad prefix: %s", text)
	}
	if !strings.Contains(text, "pembagian dengan nol") {
		t.Fatalf("missing message: %s", text)
	}
	for _, line := range []string{
		"di fungsi batin (main.idn:1)",
		"di fungsi tengah (main.idn:2)",
		"di program utama (main.idn:3)",
	} {
		if !strings.Contains(text, line) {
			t.Fatalf("missing stack line %q in:\n%s", line, text)
		}
	}
	if strings.Index(text, "di fungsi batin") > strings.Index(text, "di fungsi tengah") ||
		strings.Index(text, "di fungsi tengah") > strings.Index(text, "di program utama") {
		t.Fatalf("stack order wrong:\n%s", text)
	}
}

func TestMethodErrorMessageAndStack(t *testing.T) {
	err := runtimeErrorFor(t, `kelas Titik { fungsi hitung() { kembalikan "x".jarak() } }
var t = baru Titik()
t.hitung()`)
	text := err.Error()
	if !strings.Contains(text, "tidak dapat memanggil metode 'jarak' pada nilai bertipe Teks") {
		t.Fatalf("message wrong: %s", text)
	}
	if !strings.Contains(text, "di metode Titik.hitung (main.idn:1)") ||
		!strings.Contains(text, "di program utama (main.idn:3)") {
		t.Fatalf("stack wrong: %s", text)
	}
}

func TestStepHookAndFrames(t *testing.T) {
	ev := New()
	ev.SetFilename("main.idn")
	program := parseForTest(t, "main.idn", "var x = 1\nx = x + 1\nx")
	var visited []int
	ev.SetStepHook(func(node ast.Node, _ *object.Environment) bool {
		line, _ := node.Pos()
		visited = append(visited, line)
		return line != 2
	})
	value := ev.Eval(program, object.NewEnvironment())
	err := runtimeErrorOf(value)
	if err == nil || !strings.Contains(err.Message, "eksekusi dihentikan oleh debugger") {
		t.Fatalf("unexpected result: %#v", value)
	}
	if len(visited) != 2 || visited[0] != 1 || visited[1] != 2 {
		t.Fatalf("visited lines = %#v", visited)
	}

	frames := ev.Frames()
	if len(frames) == 0 || frames[0].File != "main.idn" {
		t.Fatalf("unexpected frames: %#v", frames)
	}
	frames = ev.FramesAt(9)
	if len(frames) == 0 || frames[0].Line != 9 {
		t.Fatalf("unexpected frames at line: %#v", frames)
	}
	frames = ev.FramesAt(0)
	if len(frames) == 0 || frames[0].Line != 1 {
		t.Fatalf("unexpected frames at line 0: %#v", frames)
	}
}

func TestPackageModuleImport(t *testing.T) {
	dir := t.TempDir()
	writeModule(t, dir, filepath.Join("packages", "bantu.idn"), `fungsi sapa() { kembalikan "dari paket" }`)
	ev := New()
	mainPath := filepath.Join(dir, "main.idn")
	ev.SetFilename(mainPath)
	ev.RegisterPackageModule("bantu", filepath.Join("packages", "bantu.idn"))
	value := ev.Eval(parseForTest(t, mainPath, `impor "bantu"
bantu.sapa()`), object.NewEnvironment())
	if err := runtimeErrorOf(value); err != nil {
		t.Fatal(err)
	}
	if value.Inspect() != "dari paket" {
		t.Fatalf("got %s", value.Inspect())
	}
}

func TestRecursionLimit(t *testing.T) {
	if DefaultMaxDepth != 10000 {
		t.Fatalf("DefaultMaxDepth = %d, want 10000", DefaultMaxDepth)
	}
	e := New()
	e.SetFilename("main.idn")
	e.SetMaxDepth(50)
	program := parseForTest(t, "main.idn", `fungsi f(n) { kembalikan f(n + 1) }
f(0)`)
	value := e.Eval(program, object.NewEnvironment())
	err := runtimeErrorOf(value)
	if err == nil || !strings.Contains(err.Message, "batas kedalaman rekursi") {
		t.Fatalf("got %#v, want recursion error", value)
	}
}

func TestEvaluatorStepLimit(t *testing.T) {
	e := New()
	e.SetFilename("main.idn")
	e.SetMaxSteps(20)
	value := e.Eval(parseForTest(t, "main.idn", `var i = 0
selama benar {
	i = i + 1
}`), object.NewEnvironment())
	err := runtimeErrorOf(value)
	if err == nil || !strings.Contains(err.Message, "batas langkah eksekusi terlampaui") {
		t.Fatalf("got %#v, want step limit error", value)
	}
}

func TestSelfReferentialStructuresDoNotCrash(t *testing.T) {
	value := evalSource(t, `var d = [0]
d[0] = d
d`)
	if err := runtimeErrorOf(value); err != nil {
		t.Fatal(err)
	}
	if _, err := object.Format(value); !errors.Is(err, object.ErrCyclicValue) {
		t.Fatalf("got %v, want ErrCyclicValue", err)
	}
	if value.Inspect() != "<siklus>" {
		t.Fatalf("inspect = %q", value.Inspect())
	}

	peta := evalSource(t, `var p = {"a": 0}
p["a"] = p
p`)
	if _, err := object.Format(peta); !errors.Is(err, object.ErrCyclicValue) {
		t.Fatalf("got %v, want ErrCyclicValue", err)
	}

	err := runtimeErrorFor(t, `var p = {"a": 0}
p["a"] = p
lempar p`)
	if !strings.Contains(err.Message, "struktur data merujuk dirinya sendiri") {
		t.Fatalf("got %q", err.Message)
	}
}

func writeModule(t *testing.T, dir, rel, content string) string {
	t.Helper()
	path := filepath.Join(dir, rel)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestLocalModuleImport(t *testing.T) {
	dir := t.TempDir()
	writeModule(t, dir, "bantu.idn", `var nilai = 10
fungsi kali(a, b) { kembalikan a * b }
kelas Kotak {
	fungsi init(x) { diri.x = x }
	fungsi isi() { kembalikan diri.x }
}`)
	mainPath := filepath.Join(dir, "main.idn")
	src := `impor "./bantu"
[bantu.kali(bantu.nilai, 3), (baru bantu.Kotak(4)).isi()]`
	value := evalAt(t, mainPath, src, object.NewEnvironment())
	if err := runtimeErrorOf(value); err != nil {
		t.Fatal(err)
	}
	if got := value.Inspect(); got != "[30, 4]" {
		t.Fatalf("got %s", got)
	}
}

func TestNestedRelativeImport(t *testing.T) {
	dir := t.TempDir()
	writeModule(t, dir, filepath.Join("lib", "b.idn"), `fungsi nilai() { kembalikan 7 }`)
	writeModule(t, dir, filepath.Join("lib", "a.idn"), `impor "./b"
fungsi ambil() { kembalikan b.nilai() }`)
	mainPath := filepath.Join(dir, "main.idn")
	value := evalAt(t, mainPath, `impor "./lib/a"
a.ambil()`, object.NewEnvironment())
	if err := runtimeErrorOf(value); err != nil {
		t.Fatal(err)
	}
	if value.Inspect() != "7" {
		t.Fatalf("got %s", value.Inspect())
	}
}

func TestModuleCacheIdentity(t *testing.T) {
	dir := t.TempDir()
	writeModule(t, dir, "shared.idn", `var data = [1]`)
	writeModule(t, dir, "a.idn", `impor "./shared"
fungsi ambil() { kembalikan shared.data }`)
	writeModule(t, dir, "b.idn", `impor "./shared"
fungsi ambil() { kembalikan shared.data }`)
	mainPath := filepath.Join(dir, "main.idn")
	value := evalAt(t, mainPath, `impor "./a"
impor "./b"
a.ambil() == b.ambil()`, object.NewEnvironment())
	if err := runtimeErrorOf(value); err != nil {
		t.Fatal(err)
	}
	if value.Inspect() != "benar" {
		t.Fatalf("cache not shared: %s", value.Inspect())
	}
}

func TestModuleImportErrors(t *testing.T) {
	dir := t.TempDir()
	mainPath := filepath.Join(dir, "main.idn")
	value := evalAt(t, mainPath, `impor "./tidak_ada"`, object.NewEnvironment())
	err := runtimeErrorOf(value)
	if err == nil || !strings.Contains(err.Message, "tidak dapat membaca modul") {
		t.Fatalf("got %#v", value)
	}

	writeModule(t, dir, "bad-name.idn", `var x = 1`)
	value = evalAt(t, mainPath, `impor "./bad-name"`, object.NewEnvironment())
	err = runtimeErrorOf(value)
	if err == nil || !strings.Contains(err.Message, "bukan identifier yang valid") {
		t.Fatalf("got %#v", value)
	}

	writeModule(t, dir, "rusak.idn", `fungsi (`)
	value = evalAt(t, mainPath, `impor "./rusak"`, object.NewEnvironment())
	err = runtimeErrorOf(value)
	if err == nil || !strings.Contains(err.Message, "kesalahan sintaks pada modul") {
		t.Fatalf("got %#v", value)
	}

	value = evalAt(t, mainPath, `impor "tidak_terdaftar"`, object.NewEnvironment())
	err = runtimeErrorOf(value)
	if err == nil || !strings.Contains(err.Message, "modul 'tidak_terdaftar' tidak ditemukan") {
		t.Fatalf("got %#v", value)
	}
}

func TestCircularImport(t *testing.T) {
	dir := t.TempDir()
	writeModule(t, dir, "a.idn", `impor "./b"`)
	writeModule(t, dir, "b.idn", `impor "./a"`)
	mainPath := filepath.Join(dir, "main.idn")
	value := evalAt(t, mainPath, `impor "./a"`, object.NewEnvironment())
	err := runtimeErrorOf(value)
	if err == nil {
		t.Fatal("expected circular import error")
	}
	if !strings.Contains(err.Message, "impor melingkar terdeteksi: a -> b -> a") {
		t.Fatalf("got %q", err.Message)
	}
}

func TestModuleRuntimeErrorsAndStack(t *testing.T) {
	dir := t.TempDir()
	writeModule(t, dir, "bantu.idn", `fungsi gagal() { kembalikan 1 / 0 }`)
	mainPath := filepath.Join(dir, "main.idn")
	value := evalAt(t, mainPath, `impor "./bantu"
bantu.gagal()`, object.NewEnvironment())
	err := runtimeErrorOf(value)
	if err == nil || !strings.Contains(err.Message, "pembagian dengan nol") {
		t.Fatalf("got %#v", value)
	}
	if !strings.Contains(err.Error(), "di fungsi gagal") || !strings.Contains(err.Error(), "di program utama") {
		t.Fatalf("stack missing:\n%s", err.Error())
	}

	writeModule(t, dir, "top.idn", `var x = 1 / 0`)
	value = evalAt(t, mainPath, `impor "./top"`, object.NewEnvironment())
	err = runtimeErrorOf(value)
	if err == nil || !strings.Contains(err.Error(), "di modul top") || !strings.Contains(err.Error(), "di program utama") {
		t.Fatalf("module top-level stack wrong:\n%v", value)
	}
}

func TestModuleSeesGlobalEnvButNotCallerLocals(t *testing.T) {
	dir := t.TempDir()
	writeModule(t, dir, "bantu.idn", `fungsi hitung() { kembalikan ganda(4) }`)
	mainPath := filepath.Join(dir, "main.idn")

	global := object.NewEnvironment()
	_ = global.Define("ganda", &object.Builtin{
		Name: "ganda",
		Fn: func(args []object.Value) (object.Value, error) {
			switch value := args[0].(type) {
			case object.Angka:
				return object.Angka(float64(value) * 2), nil
			case object.Bulat:
				return object.Bulat(int64(value) * 2), nil
			default:
				return nil, errors.New("tipe argumen tidak didukung")
			}
		},
	})
	e := New()
	e.SetFilename(mainPath)
	e.SetGlobalEnvironment(global)
	value := e.Eval(parseForTest(t, mainPath, `impor "./bantu"
bantu.hitung()`), object.NewEnvironment())
	if err := runtimeErrorOf(value); err != nil {
		t.Fatal(err)
	}
	if value.Inspect() != "8" {
		t.Fatalf("got %s", value.Inspect())
	}

	writeModule(t, dir, "rahasia.idn", `fungsi ambil() { kembalikan lokal }`)
	callerEnv := object.NewEnvironment()
	_ = callerEnv.Define("lokal", object.Angka(5))
	value = evalAt(t, mainPath, `impor "./rahasia"
rahasia.ambil()`, callerEnv)
	err := runtimeErrorOf(value)
	if err == nil || !strings.Contains(err.Message, "identifier 'lokal' belum dideklarasikan") {
		t.Fatalf("module saw caller local: %#v", value)
	}
}
