package stdlib

import (
	"bytes"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/IshikawaUta/IDN-Lang/evaluator"
	"github.com/IshikawaUta/IDN-Lang/lexer"
	"github.com/IshikawaUta/IDN-Lang/object"
	"github.com/IshikawaUta/IDN-Lang/parser"
)

func evalProgramAt(t *testing.T, filename, src string, cfg Config) object.Value {
	t.Helper()
	ev := evaluator.New()
	ev.SetFilename(filename)
	if cfg.Call == nil {
		cfg.Call = ev.CallFromBuiltin
	}
	if cfg.Handler == nil {
		cfg.Handler = ev.CallHandler
	}
	cfg.ExecLock = ev.Lock
	cfg.ExecUnlock = ev.Unlock
	env := NewEnvironment(cfg)
	ev.RegisterModules(NewModules(cfg))
	ev.SetGlobalEnvironment(env)
	programEnv := object.NewEnclosedEnvironment(env)

	p := parser.New(lexer.New(src))
	p.SetFilename(filename)
	program := p.ParseProgram()
	if errs := p.Errors(); len(errs) > 0 {
		t.Fatalf("parse error for %q: %s", src, errs[0].Error())
	}
	return ev.Eval(program, programEnv)
}

func evalProgram(t *testing.T, src string, cfg Config) object.Value {
	t.Helper()
	return evalProgramAt(t, "main.idn", src, cfg)
}

func expectResult(t *testing.T, src, want string) {
	t.Helper()
	value := evalProgram(t, src, Config{})
	err, ok := value.(*evaluator.RuntimeError)
	if ok {
		t.Fatalf("unexpected runtime error for %q: %s", src, err.Error())
	}
	if got := object.Inspect(value); got != want {
		t.Fatalf("for %q: got %q, want %q", src, got, want)
	}
}

func expectRuntimeError(t *testing.T, src, wantSubstring string) {
	t.Helper()
	value := evalProgram(t, src, Config{})
	err, ok := value.(*evaluator.RuntimeError)
	if !ok {
		t.Fatalf("expected runtime error for %q, got %#v", src, value)
	}
	if !strings.Contains(err.Message, wantSubstring) {
		t.Fatalf("for %q: got %q, want substring %q", src, err.Message, wantSubstring)
	}
}

func TestCetak(t *testing.T) {
	var out bytes.Buffer
	value := evalProgram(t, `cetak("halo", 42, benar, [1, "a"], {"x": 1})`, Config{Out: &out})
	if err, ok := value.(*evaluator.RuntimeError); ok {
		t.Fatal(err)
	}
	if got := out.String(); got != "halo 42 benar [1, \"a\"] {\"x\": 1}\n" {
		t.Fatalf("output = %q", got)
	}
	if value.Type() != "kosong" {
		t.Fatalf("return type = %s", value.Type())
	}

	out.Reset()
	value = evalProgram(t, `cetak()`, Config{Out: &out})
	if err, ok := value.(*evaluator.RuntimeError); ok {
		t.Fatal(err)
	}
	if out.String() != "\n" {
		t.Fatalf("empty cetak output = %q", out.String())
	}

	expectRuntimeError(t, `var d = [0]
d[0] = d
cetak(d)`, "struktur data merujuk dirinya sendiri")
}

func TestMasukan(t *testing.T) {
	cases := []struct {
		name  string
		input string
		src   string
		want  string
	}{
		{"dengan prompt", "Alice\n", `var n = masukan("Nama: "); [n, tipe(n)]`, `["Alice", "teks"]`},
		{"EOF kosong", "", `var x = masukan(); [x == kosong, tipe(x)]`, `[benar, "kosong"]`},
		{"baris kosong", "\n", `var x = masukan(); [x == "", tipe(x)]`, `[benar, "teks"]`},
		{"tanpa newline", "abc", `masukan()`, "abc"},
		{"crlf", "abc\r\n", `masukan()`, "abc"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var out bytes.Buffer
			value := evalProgram(t, tc.src, Config{In: strings.NewReader(tc.input), Out: &out})
			if err, ok := value.(*evaluator.RuntimeError); ok {
				t.Fatal(err)
			}
			if got := object.Inspect(value); got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}

	var out bytes.Buffer
	value := evalProgram(t, `masukan("Nama: ")`, Config{In: strings.NewReader("Budi\n"), Out: &out})
	if err, ok := value.(*evaluator.RuntimeError); ok {
		t.Fatal(err)
	}
	if out.String() != "Nama: " {
		t.Fatalf("prompt output = %q", out.String())
	}
}

func TestMasukanErrors(t *testing.T) {
	expectRuntimeError(t, `masukan(1)`, "harus bertipe Teks")
	expectRuntimeError(t, `masukan("a", "b")`, "paling banyak 1 argumen")
}

func TestTipeAndPanjang(t *testing.T) {
	expectResult(t, `kelas K { }
fungsi f() { }
impor "matematika"
[tipe(1), tipe("a"), tipe(benar), tipe(kosong), tipe([]), tipe({}), tipe(f), tipe(K), tipe(baru K()), tipe(matematika)]`,
		`["bulat", "teks", "boolean", "kosong", "daftar", "peta", "fungsi", "kelas", "instans", "modul"]`)
	expectResult(t, `[panjang("héllo"), panjang([1, 2]), panjang({"a": 1, "b": 2})]`, "[5, 2, 2]")
	expectRuntimeError(t, `panjang(5)`, "tidak mendukung tipe Bulat")
	expectRuntimeError(t, `panjang()`, "membutuhkan 1 argumen")
}

func TestKeTeksDanKeAngkaDanKeBoolean(t *testing.T) {
	expectResult(t, `[ke_teks(benar), ke_teks(kosong), ke_teks([1, "a"]), ke_teks({"a": 1})]`,
		`["benar", "kosong", "[1, \"a\"]", "{\"a\": 1}"]`)
	expectResult(t, `[ke_angka("2.5"), ke_angka(" 3 "), ke_angka(4), ke_angka(benar), ke_angka(salah)]`,
		"[2.5, 3, 4, 1, 0]")
	expectRuntimeError(t, `ke_angka("abc")`, "tidak dapat mengonversi teks")
	expectRuntimeError(t, `ke_angka([1])`, "tidak mendukung tipe Daftar")
	expectResult(t, `[ke_boolean(salah), ke_boolean(kosong), ke_boolean(0), ke_boolean(""), ke_boolean([])]`,
		"[salah, salah, benar, benar, benar]")
	expectRuntimeError(t, `var d = [0]
d[0] = d
ke_teks(d)`, "struktur data merujuk dirinya sendiri")
	expectRuntimeError(t, `ke_teks()`, "membutuhkan 1 argumen")
}

func TestDaftarMutasi(t *testing.T) {
	expectResult(t, `var d = [1]
var r = tambah(d, 2)
[d, r, d == r]`, "[[1, 2], [1, 2], benar]")
	expectResult(t, `var d = [1, 2, 3]
var r = hapus(d, 1)
[r, d]`, "[2, [1, 3]]")
	expectResult(t, `var d = [1, 3]
sisip(d, 1, 2)
sisip(d, 3, 4)
d`, "[1, 2, 3, 4]")
	expectResult(t, `var d = [3, 1, 2]
var s = ["b", "a", "c"]
urutkan(d)
urutkan(s)
[d, s]`, "[[1, 2, 3], [\"a\", \"b\", \"c\"]]")
	expectResult(t, `var d = [1, 2, 3]
balik(d)
d`, "[3, 2, 1]")
	expectResult(t, `var d = []
urutkan(d)
balik(d)
d`, "[]")
}

func TestPetakanDanSaring(t *testing.T) {
	expectResult(t, `var d = [1, 2, 3]
var r = petakan(d, fungsi(x) { kembalikan x * 2 })
[d, r]`, "[[1, 2, 3], [2, 4, 6]]")
	expectResult(t, `var d = [1, 2, 3, 4]
saring(d, fungsi(x) { kembalikan x % 2 == 0 })`, "[2, 4]")
	expectResult(t, `petakan(["a", "b"], besar)`, `["A", "B"]`)
	expectResult(t, `saring([0, "", salah, kosong, 1, "a"], ke_boolean)`, `[0, "", 1, "a"]`)
}

func TestDaftarErrors(t *testing.T) {
	cases := []struct {
		src  string
		want string
	}{
		{`tambah(1, 2)`, "harus bertipe Daftar"},
		{`tambah([1])`, "membutuhkan 2 argumen"},
		{`hapus([1, 2], 2)`, "di luar batas"},
		{`hapus([1, 2], 0.5)`, "harus berupa bilangan bulat"},
		{`hapus([1, 2], -1)`, "di luar batas"},
		{`sisip([1], 2, 3)`, "di luar batas"},
		{`var d = [1, "a"]
urutkan(d)`, "hanya mendukung daftar berisi semua Angka atau semua Teks"},
		{`urutkan([benar])`, "hanya mendukung daftar berisi semua Angka atau semua Teks"},
		{`petakan([1], 5)`, "harus berupa fungsi"},
		{`saring([1], 5)`, "harus berupa fungsi"},
		{`petakan([1], fungsi(x) { kembalikan x / 0 })`, "pembagian dengan nol"},
		{`saring([1], fungsi(x) { kembalikan x / 0 })`, "pembagian dengan nol"},
	}
	for _, tc := range cases {
		t.Run(tc.src, func(t *testing.T) {
			expectRuntimeError(t, tc.src, tc.want)
		})
	}
}

func TestTeksFunctions(t *testing.T) {
	expectResult(t, `[pisah("a,b,c", ","), pisah("hé", "")]`, `[["a", "b", "c"], ["h", "é"]]`)
	expectResult(t, `[gabung(["a", "b"], "-"), gabung([], "-")]`, `["a-b", ""]`)
	expectResult(t, `[potong("héllo", 1, 4), potong("abc", 0, 0)]`, `["éll", ""]`)
	expectResult(t, `[besar("Hé"), kecil("HÉ")]`, `["HÉ", "hé"]`)
	expectResult(t, `ganti("a-b-a", "a", "x")`, "x-b-x")
	expectResult(t, `[cari("héllo", "l"), cari("héllo", "x"), cari("abc", "")]`, "[2, -1, 0]")
}

func TestTeksErrors(t *testing.T) {
	cases := []struct {
		src  string
		want string
	}{
		{`pisah("a", 1)`, "harus bertipe Teks"},
		{`gabung([1], ",")`, "hanya mendukung daftar berisi Teks"},
		{`potong("abc", -1, 2)`, "di luar batas"},
		{`potong("abc", 2, 1)`, "di luar batas"},
		{`potong("abc", 0, 4)`, "di luar batas"},
		{`potong("abc", 0.5, 2)`, "harus berupa bilangan bulat"},
		{`besar(1)`, "harus bertipe Teks"},
		{`kecil()`, "membutuhkan 1 argumen"},
		{`ganti("a", "b", 1)`, "harus bertipe Teks"},
		{`cari("a", 1)`, "harus bertipe Teks"},
	}
	for _, tc := range cases {
		t.Run(tc.src, func(t *testing.T) {
			expectRuntimeError(t, tc.src, tc.want)
		})
	}
}

func TestPetaFunctions(t *testing.T) {
	expectResult(t, `var p = {"b": 2, "a": 1}
[kunci(p), nilai(p), punya(p, "a"), punya(p, "z")]`,
		`[["b", "a"], [2, 1], benar, salah]`)
	expectRuntimeError(t, `punya({"a": 1}, [1])`, "kunci peta harus bertipe")
	expectRuntimeError(t, `kunci([1])`, "harus bertipe Peta")
	expectRuntimeError(t, `nilai()`, "membutuhkan 1 argumen")
}

func TestModulMatematika(t *testing.T) {
	cfg := Config{RandFloat: func() float64 { return 0.25 }}
	value := evalProgram(t, `impor "matematika"
[matematika.akar(9), matematika.pangkat(2, 3), matematika.bulat(2.5), matematika.bulat(-2.5), matematika.acak(), matematika.pi]`,
		cfg)
	if err, ok := value.(*evaluator.RuntimeError); ok {
		t.Fatal(err)
	}
	if got := value.Inspect(); got != "[3, 8, 3, -3, 0.25, 3.141592653589793]" {
		t.Fatalf("got %s", got)
	}
	value = evalProgram(t, `impor "matematika"
matematika.akar(-1)`, cfg)
	if _, ok := value.(*evaluator.RuntimeError); !ok {
		t.Fatalf("expected error, got %#v", value)
	}
	expectRuntimeError(t, `impor "matematika"
matematika.pangkat(2)`, "membutuhkan 2 argumen")
	expectRuntimeError(t, `impor "matematika"
matematika.akar("9")`, "harus bertipe Angka")
	expectRuntimeError(t, `impor "matematika"
matematika.tidak_ada()`, "tidak memiliki 'tidak_ada'")
}

func TestModulWaktu(t *testing.T) {
	fixed := time.Date(2026, 12, 30, 7, 5, 9, 0, time.Local)
	var slept time.Duration
	cfg := Config{
		Now: func() time.Time { return fixed },
		Sleep: func(d time.Duration) {
			slept = d
		},
	}
	value := evalProgram(t, `impor "waktu"
var t = waktu.sekarang()
[t, waktu.format(t, "YYYY-MM-DD HH:mm:ss")]`, cfg)
	if err, ok := value.(*evaluator.RuntimeError); ok {
		t.Fatal(err)
	}
	want := "[" + strconv.FormatInt(fixed.Unix(), 10) + `, "2026-12-30 07:05:09"]`
	if got := value.Inspect(); got != want {
		t.Fatalf("got %s, want %s", got, want)
	}
	value = evalProgram(t, `impor "waktu"
waktu.tidur(1.5)
"ok"`, cfg)
	if err, ok := value.(*evaluator.RuntimeError); ok {
		t.Fatal(err)
	}
	if slept != 1500*time.Millisecond {
		t.Fatalf("slept = %v", slept)
	}
	expectRuntimeError(t, `impor "waktu"
waktu.tidur(-1)`, "tidak negatif")
	expectRuntimeError(t, `impor "waktu"
waktu.format("x", "YYYY")`, "harus bertipe Angka")
	expectRuntimeError(t, `impor "waktu"
waktu.sekarang(1)`, "membutuhkan 0 argumen")
}

func TestModulBerkas(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "data.txt")
	missing := filepath.Join(dir, "hilang.txt")
	src := `impor "berkas"
berkas.tulis(` + strconv.Quote(path) + `, "halo")
var isi = berkas.baca(` + strconv.Quote(path) + `)
berkas.tulis(` + strconv.Quote(path) + `, "ganti")
[isi, berkas.baca(` + strconv.Quote(path) + `), berkas.ada(` + strconv.Quote(path) + `), berkas.ada(` + strconv.Quote(missing) + `)]`
	value := evalProgram(t, src, Config{})
	if err, ok := value.(*evaluator.RuntimeError); ok {
		t.Fatal(err)
	}
	if got := value.Inspect(); got != `["halo", "ganti", benar, salah]` {
		t.Fatalf("got %s", got)
	}
	expectRuntimeError(t, `impor "berkas"
berkas.baca(`+strconv.Quote(missing)+`)`, "tidak dapat membaca berkas")
	expectRuntimeError(t, `impor "berkas"
berkas.tulis(1, "x")`, "harus bertipe Teks")
	expectRuntimeError(t, `impor "berkas"
berkas.ada()`, "membutuhkan 1 argumen")
}

func TestModulRefleksi(t *testing.T) {
	expectResult(t, `impor "refleksi"
kelas Contoh {
	fungsi init() { diri.x = 1 }
	fungsi halo(nama) { kembalikan "hai " + nama }
}
var c = baru Contoh()
refleksi.atur_field(c, "y", 2)
[refleksi.nama_kelas(c), refleksi.metode(c), refleksi.field(c), refleksi.punya_metode(c, "halo"), refleksi.panggil(c, "halo", "IDN")]`,
		`["Contoh", ["halo", "init"], ["x", "y"], benar, "hai IDN"]`)
	expectRuntimeError(t, `impor "refleksi"
refleksi.nama_kelas(1)`, "harus bertipe Instans")
	expectRuntimeError(t, `impor "refleksi"
kelas A { }
refleksi.panggil(baru A(), "tidak_ada")`, "tidak ditemukan")
	expectRuntimeError(t, `impor "refleksi"
kelas A { fungsi f() { kembalikan 1 / 0 } }
refleksi.panggil(baru A(), "f")`, "pembagian dengan nol")
}

func TestCallableBuiltinsAndShadowing(t *testing.T) {
	expectResult(t, `var cetak = 5
cetak`, "5")
	expectResult(t, `petakan([1, 2], fungsi(x) { kembalikan x + 1 })`, "[2, 3]")
}

func TestDirectEnvironment(t *testing.T) {
	env := NewEnvironment(Config{In: strings.NewReader("x\n"), Out: &bytes.Buffer{}})
	if _, ok := env.Get("cetak"); !ok {
		t.Fatal("cetak missing")
	}
	if _, ok := env.Get("petakan"); !ok {
		t.Fatal("petakan missing")
	}
	mods := NewModules(Config{})
	for _, name := range []string{"matematika", "waktu", "berkas", "refleksi"} {
		if _, ok := mods[name]; !ok {
			t.Fatalf("module %s missing", name)
		}
	}
}
