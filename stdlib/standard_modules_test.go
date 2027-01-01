package stdlib

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"

	"github.com/IshikawaUta/IDN-Lang/evaluator"
	"github.com/IshikawaUta/IDN-Lang/object"
)

func runtimeErrorForConfig(t *testing.T, src string, cfg Config) *evaluator.RuntimeError {
	t.Helper()
	value := evalProgram(t, src, cfg)
	err, ok := value.(*evaluator.RuntimeError)
	if !ok {
		t.Fatalf("expected runtime error for %q, got %#v", src, value)
	}
	return err
}

func TestJSONModule(t *testing.T) {
	expectResult(t, `impor "json"
var nilai = json.urai("{\"b\": 1, \"a\": [true, null, \"x\"]}")
[json.susun(nilai), json.urai("2"), json.urai("null"), json.urai("false")]`,
		`["{\"b\":1,\"a\":[true,null,\"x\"]}", 2, kosong, salah]`)
	expectResult(t, `impor "json"
json.susun({"x": "a\"b\n", "y": [1, 2.5]})`, `{"x":"a\"b\n","y":[1,2.5]}`)
	expectRuntimeError(t, `impor "json"
json.urai("{")`, "JSON tidak valid")
	expectRuntimeError(t, `impor "json"
json.urai("1 2")`, "data tambahan")
	expectRuntimeError(t, `impor "json"
json.susun({1: 2})`, "kunci peta JSON harus bertipe Teks")
	expectRuntimeError(t, `impor "json"
json.susun(fungsi() { })`, "tidak dapat disusun ke JSON")
	expectRuntimeError(t, `impor "json"
var d = [0]
d[0] = d
json.susun(d)`, "merujuk dirinya sendiri")
	expectRuntimeError(t, `impor "json"
json.urai(1)`, "harus bertipe Teks")
}

func TestSistemModule(t *testing.T) {
	env := map[string]string{"IDN_UJI": "nilai"}
	setValues := make(map[string]string)
	cfg := Config{
		Args: []string{"satu", "dua"},
		LookupEnv: func(name string) (string, bool) {
			value, ok := env[name]
			return value, ok
		},
		SetEnv: func(name, value string) error {
			setValues[name] = value
			env[name] = value
			return nil
		},
	}
	value := evalProgram(t, `impor "sistem"
[sistem.argumen(), sistem.lingkungan("IDN_UJI"), sistem.lingkungan("TIDAK_ADA")]`, cfg)
	if err, ok := value.(*evaluator.RuntimeError); ok {
		t.Fatal(err)
	}
	if got := object.Inspect(value); got != `[["satu", "dua"], "nilai", kosong]` {
		t.Fatalf("got %s", got)
	}
	value = evalProgram(t, `impor "sistem"
sistem.atur_lingkungan("BARU", "isi")
[sistem.lingkungan("BARU")]`, cfg)
	if err, ok := value.(*evaluator.RuntimeError); ok {
		t.Fatal(err)
	}
	if setValues["BARU"] != "isi" || env["BARU"] != "isi" {
		t.Fatalf("env tidak berubah: %#v", setValues)
	}
	expectRuntimeError(t, `impor "sistem"
sistem.lingkungan(1)`, "harus bertipe Teks")
	expectRuntimeError(t, `impor "sistem"
sistem.atur_lingkungan("X", 1)`, "harus bertipe Teks")
	expectRuntimeError(t, `impor "sistem"
sistem.keluar(256)`, "0..255")
	expectRuntimeError(t, `impor "sistem"
sistem.argumen(1)`, "membutuhkan 0 argumen")

	value = evalProgram(t, `impor "sistem"
sistem.keluar(7)`, Config{})
	exitErr, ok := value.(*evaluator.RuntimeError)
	if !ok || !exitErr.IsExit || exitErr.ExitCode != 7 {
		t.Fatalf("got %#v, want exit 7", value)
	}
	value = evalProgram(t, `impor "sistem"
coba { sistem.keluar(5) } tangkap (e) { "tertangkap" }`, Config{})
	if err, ok := value.(*evaluator.RuntimeError); !ok || !err.IsExit || err.ExitCode != 5 {
		t.Fatalf("keluar tidak boleh tertangkap: %#v", value)
	}

	denyCfg := Config{Permissions: &Permissions{}}
	err := runtimeErrorForConfig(t, `impor "sistem"
sistem.lingkungan("X")`, denyCfg)
	if !strings.Contains(err.Message, "akses lingkungan tidak diizinkan") {
		t.Fatalf("got %q", err.Message)
	}
	err = runtimeErrorForConfig(t, `impor "sistem"
sistem.keluar(1)`, denyCfg)
	if !strings.Contains(err.Message, "akses keluar tidak diizinkan") {
		t.Fatalf("got %q", err.Message)
	}
}

func TestPathModule(t *testing.T) {
	joined := filepath.Join("a", "b", "c.txt")
	expectResult(t, "impor \"path\"\npath.gabung(\"a\", \"b\")", filepath.Join("a", "b"))
	expectResult(t, "impor \"path\"\n[path.nama("+strconv.Quote(joined)+"), path.direktori("+strconv.Quote(joined)+"), path.ekstensi("+strconv.Quote(joined)+")]",
		`["c.txt", `+strconv.Quote(filepath.Dir(joined))+`, ".txt"]`)
	expectRuntimeError(t, `impor "path"
path.nama(1)`, "harus bertipe Teks")
	expectRuntimeError(t, `impor "path"
path.gabung()`, "minimal 1 argumen")
	if runtime.GOOS == "windows" {
		expectResult(t, "impor \"path\"\npath.gabung(\"a\", \"b\")", `a\b`)
	}
}

func TestBerkasExtendedModule(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "data.txt")
	src := `impor "berkas"
berkas.tambah(` + strconv.Quote(path) + `, "satu\n")
berkas.tambah(` + strconv.Quote(path) + `, "dua\n")
var lines = berkas.baris(` + strconv.Quote(path) + `)
var entries = berkas.direktori(` + strconv.Quote(dir) + `)
[lines, entries]`
	value := evalProgram(t, src, Config{})
	if err, ok := value.(*evaluator.RuntimeError); ok {
		t.Fatal(err)
	}
	if got := object.Inspect(value); got != `[["satu", "dua"], ["data.txt"]]` {
		t.Fatalf("got %s", got)
	}
	expectResult(t, `impor "berkas"
berkas.hapus(`+strconv.Quote(path)+`)
berkas.ada(`+strconv.Quote(path)+`)`, "salah")
	expectRuntimeError(t, `impor "berkas"
berkas.baris(`+strconv.Quote(path)+`)`, "tidak dapat membaca berkas")
	denyCfg := Config{Permissions: &Permissions{}}
	err := runtimeErrorForConfig(t, `impor "berkas"
berkas.baca(`+strconv.Quote(path)+`)`, denyCfg)
	if !strings.Contains(err.Message, "akses berkas tidak diizinkan") {
		t.Fatalf("got %q", err.Message)
	}
	err = runtimeErrorForConfig(t, `impor "berkas"
berkas.direktori(`+strconv.Quote(dir)+`)`, denyCfg)
	if !strings.Contains(err.Message, "akses berkas tidak diizinkan") {
		t.Fatalf("got %q", err.Message)
	}
}

func TestRegexModule(t *testing.T) {
	expectResult(t, `impor "regex"
[regex.cocok("^a.*z$", "abcz"), regex.cari("[0-9]+", "abc123def"), regex.cari("x", "abc"), regex.ganti("[0-9]+", "a1b22", "#"), regex.pisah("\\s+", "a b\tc")]`,
		`[benar, "123", kosong, "a#b#", ["a", "b", "c"]]`)
	expectRuntimeError(t, `impor "regex"
regex.cocok("(", "abc")`, "pola regex tidak valid")
	expectRuntimeError(t, `impor "regex"
regex.cari(1, "abc")`, "harus bertipe Teks")
}

func TestHTTPModule(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		if r.Method == http.MethodPost {
			w.WriteHeader(http.StatusCreated)
			_, _ = fmt.Fprintf(w, "terima:%s", body)
			return
		}
		_, _ = io.WriteString(w, "halo")
	}))
	defer server.Close()
	url := strconv.Quote(server.URL)
	value := evalProgram(t, "impor \"http\"\nvar g = http.get("+url+")\nvar p = http.post("+url+", \"isi\")\n[g[\"status\"], g[\"isi\"], p[\"status\"], p[\"isi\"]]", Config{})
	if err, ok := value.(*evaluator.RuntimeError); ok {
		t.Fatal(err)
	}
	if got := object.Inspect(value); got != `[200, "halo", 201, "terima:isi"]` {
		t.Fatalf("got %s", got)
	}
	expectRuntimeError(t, `impor "http"
http.get(`+url+`, 0)`, "timeout positif")
	expectRuntimeError(t, `impor "http"
http.server(70000, fungsi(r) { kembalikan "" })`, "0..65535")
	expectRuntimeError(t, `impor "http"
http.server(0, 1)`, "harus berupa fungsi")
	denyCfg := Config{Permissions: &Permissions{}}
	err := runtimeErrorForConfig(t, `impor "http"
http.get(`+url+`)`, denyCfg)
	if !strings.Contains(err.Message, "akses jaringan tidak diizinkan") {
		t.Fatalf("got %q", err.Message)
	}
	err = runtimeErrorForConfig(t, `impor "http"
http.server(0, fungsi(r) { kembalikan "" })`, denyCfg)
	if !strings.Contains(err.Message, "akses jaringan tidak diizinkan") {
		t.Fatalf("got %q", err.Message)
	}
}

func TestUjiModule(t *testing.T) {
	expectResult(t, `impor "uji"
uji.sama(1 + 1, 2)
uji.tidak_sama(1, 2)
uji.benar(benar)
uji.salah(salah)`, "kosong")
	expectRuntimeError(t, `impor "uji"
uji.sama(1, 2)`, "asersi gagal: diharapkan 2, didapat 1")
	expectRuntimeError(t, `impor "uji"
uji.tidak_sama(1, 1)`, "asersi gagal")
	expectRuntimeError(t, `impor "uji"
uji.benar(salah)`, "kondisi tidak bernilai benar")
	expectRuntimeError(t, `impor "uji"
uji.salah(benar)`, "kondisi tidak bernilai salah")
	expectRuntimeError(t, `impor "uji"
uji.gagal("rusak")`, "asersi gagal: rusak")
}

func TestKriptoModule(t *testing.T) {
	expectResult(t, `impor "kripto"
kripto.sha256("abc")`, "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad")
	value := evalProgram(t, `impor "kripto"
var h = kripto.sha512("abc")
var a = kripto.acak(4)
var n = kripto.acak_angka(10)
[panjang(h), panjang(a), n >= 0 && n < 10]`, Config{})
	if err, ok := value.(*evaluator.RuntimeError); ok {
		t.Fatal(err)
	}
	if got := object.Inspect(value); got != "[128, 8, benar]" {
		t.Fatalf("got %s", got)
	}
	expectRuntimeError(t, `impor "kripto"
kripto.acak(-1)`, "tidak boleh negatif")
	expectRuntimeError(t, `impor "kripto"
kripto.acak_angka(0)`, "lebih besar dari 0")
	expectRuntimeError(t, `impor "kripto"
kripto.sha256(1)`, "harus bertipe Teks")
}
