package evaluator

import (
	"strings"
	"testing"
)

func TestEvaluatorTypeAndOOPFeatures(t *testing.T) {
	expectValue(t, `var x: Angka = 1
x = 2
x`, "2")
	expectValue(t, `fungsi f(a: Angka, b: Teks = "x"): Teks { kembalikan b + "!" }
[f(2), f(3, b = "y")]`, `["x!", "y!"]`)
	expectValue(t, `antarmuka Bisa { fungsi bicara(): Teks }
kelas Orang { fungsi bicara(): Teks { kembalikan "hai" } }
fungsi sapa(p: Bisa): Teks { kembalikan p.bicara() }
sapa(baru Orang())`, "hai")
	expectExtensionValue(t, `enum W { A, B }
var w: W = W.B
var out = []
untuk x dalam W { out = out + [x] }
[w, W[0], out, tipe(W)]`, `[W.B, W.A, [W.A, W.B], "enum"]`)
	expectValue(t, `kelas K {
	privat fungsi r(): Angka { kembalikan 2 }
	privat n: Angka
	statis fungsi s(a: Angka): Angka { kembalikan a * 2 }
	statis v: Teks
	fungsi init() { diri.n = 3 }
	fungsi hasil(): Angka { kembalikan diri.n + diri.r() }
}
var k = baru K()
K.v = "x"
[K.s(4), k.hasil(), K.v]`, `[8, 5, "x"]`)
	expectValue(t, `coba { 1 / 0 } tangkap (e: KesalahanTipe) { "tipe" } tangkap (e: KesalahanNilai) { e }`, "pembagian dengan nol")
	expectValue(t, `coba { lempar "x" } tangkap (e: KesalahanNilai) { "salah" } tangkap (e) { e }`, "x")
	expectValue(t, `kelas E induk KesalahanNilai { }
coba { lempar baru E() } tangkap (e: KesalahanNilai) { "turunan" }`, "turunan")
}

func TestEvaluatorTypeAndOOPMore(t *testing.T) {
	expectExtensionValue(t, `fungsi f(): Kosong { }
var r = f()
[r, tipe(r)]`, `[kosong, "kosong"]`)
	expectValue(t, `fungsi f(...sisa: Daftar): Daftar { kembalikan sisa }
[f(), f(1, 2)]`, `[[], [1, 2]]`)
	expectValue(t, `kelas A { statis fungsi s(): Angka { kembalikan 1 } }
kelas B induk A { }
B.s()`, "1")
	expectValue(t, `kelas K {
	privat statis fungsi r(): Angka { kembalikan 2 }
	statis fungsi s(): Angka { kembalikan K.r() }
}
K.s()`, "2")
	expectExtensionValue(t, `kelas K { nilai: Angka }
var k = baru K()
[k.nilai == kosong, tipe(k.nilai)]`, `[benar, "kosong"]`)
	expectValue(t, `enum W { A, B }
var w: Enum = W.A
w`, "W.A")
}

func TestEvaluatorTypeAndOOPErrors(t *testing.T) {
	cases := map[string]string{
		`var x: Angka = "a"`: "tidak sesuai anotasi Angka",
		`var x: Angka = 1
x = "a"`: "tidak sesuai anotasi Angka",
		`fungsi f(a: Angka) { }
f("x")`: "tidak sesuai anotasi Angka",
		"fungsi f(): Angka { kembalikan \"x\" }\nf()": "tidak sesuai anotasi Angka",
		`fungsi f(): Angka { }
f()`: "tidak sesuai anotasi Angka",
		`var x: TidakAda = 1`: "tipe anotasi 'TidakAda' tidak dikenal",
		`antarmuka A { fungsi f(): Teks }
var a: A = 1`: "tidak sesuai anotasi A",
		`enum W { A, B }
var w: W = 1`: "tidak sesuai anotasi W",
		`kelas K { privat fungsi r() { } }
baru K().r()`: "bersifat privat",
		`kelas K { privat nilai: Angka
fungsi init() { diri.nilai = 1 } }
baru K().nilai`: "bersifat privat",
		`kelas K { statis versi: Teks }
K.versi = 1`: "tidak sesuai anotasi Teks",
		`kelas K { statis fungsi s() { } }
kelas A induk K { fungsi f() { kembalikan induk.s() } }
baru A().f()`: "tidak ditemukan pada kelas induk",
		`coba { 1 / 0 } tangkap (e: KesalahanTipe) { "tipe" }`:        "pembagian dengan nol",
		`coba { lempar "x" } tangkap (e: KesalahanNilai) { "salah" }`: "nilai dilempar: x",
		`kelas K { privat statis fungsi r(): Angka { kembalikan 1 } }
K.r()`: "bersifat privat",
		`kelas K { privat fungsi r(): Angka { kembalikan 1 } }
kelas A induk K { fungsi f() { kembalikan diri.r() } }
baru A().f()`: "bersifat privat",
		`kelas K { nilai: Angka }
var k = baru K()
k.nilai = "x"`: "tidak sesuai anotasi Angka",
		`antarmuka A { fungsi f(): Teks }
kelas K { fungsi f(): Angka { kembalikan 1 } }
var a: A = baru K()`: "tidak sesuai anotasi A",
		`coba { 1 / 0 } tangkap (e: TidakAda) { "x" }`: "tipe error 'TidakAda' tidak dikenal",
		`fungsi f(): Kosong { kembalikan 1 }
f()`: "tidak sesuai anotasi Kosong",
		`var x: Angka = 1
x += "a"`: "operator '+'",
		`enum W { A }
W.A = W.A`: "tidak dapat mengatur field",
		`enum W { A }
W[1]`: "di luar batas",
		`enum W { A }
W["x"]`: "indeks enum harus berupa bilangan bulat",
		`enum W { A }
W.TIDAK`: "tidak memiliki anggota",
		`antarmuka A { fungsi f(): Teks }
baru A()`: "baru hanya dapat digunakan",
		`kelas K { statis fungsi s(): Angka { kembalikan 1 } }
baru K().s()`: "tidak ditemukan",
		`fungsi f(a: Angka = "x") { }
f()`: "tidak sesuai anotasi Angka",
		`fungsi f(...s: Angka) { }
f()`: "tidak sesuai anotasi Angka",
	}
	for src, want := range cases {
		err := runtimeErrorFor(t, src)
		if !strings.Contains(err.Message, want) {
			t.Fatalf("source %q: got %q, want substring %q", src, err.Message, want)
		}
	}
}
