package vm

import (
	"testing"

	"github.com/IshikawaUta/IDN-Lang/evaluator"
	"github.com/IshikawaUta/IDN-Lang/object"
)

func TestVMParityTypeAndOOPFeatures(t *testing.T) {
	cases := []string{
		`var x: Angka = 1
x = 2
x`,
		`fungsi f(a: Angka, b: Teks = "x"): Teks { kembalikan b + "!" }
[f(2), f(3, b = "y")]`,
		`antarmuka Bisa { fungsi bicara(): Teks }
kelas Orang { fungsi bicara(): Teks { kembalikan "hai" } }
fungsi sapa(p: Bisa): Teks { kembalikan p.bicara() }
sapa(baru Orang())`,
		`enum W { A, B }
var w: W = W.B
var out = []
untuk x dalam W { out = out + [x] }
[w, W[0], out, tipe(W)]`,
		`kelas K {
	privat fungsi r(): Angka { kembalikan 2 }
	privat n: Angka
	statis fungsi s(a: Angka): Angka { kembalikan a * 2 }
	statis v: Teks
	fungsi init() { diri.n = 3 }
	fungsi hasil(): Angka { kembalikan diri.n + diri.r() }
}
var k = baru K()
K.v = "x"
[K.s(4), k.hasil(), K.v]`,
		`coba { 1 / 0 } tangkap (e: KesalahanTipe) { "tipe" } tangkap (e: KesalahanNilai) { e }`,
		`coba { lempar "x" } tangkap (e: KesalahanNilai) { "salah" } tangkap (e) { e }`,
		`kelas E induk KesalahanNilai { }
coba { lempar baru E() } tangkap (e: KesalahanNilai) { "turunan" }`,
		`kelas A { statis fungsi s(): Angka { kembalikan 1 } }
kelas B induk A { }
B.s()`,
		`kelas K {
	privat statis fungsi r(): Angka { kembalikan 2 }
	statis fungsi s(): Angka { kembalikan K.r() }
}
K.s()`,
		`kelas K { nilai: Angka }
var k = baru K()
[k.nilai == kosong, tipe(k.nilai)]`,
		`enum W { A, B }
var w: Enum = W.A
w`,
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

func TestVMParityTypeAndOOPErrors(t *testing.T) {
	cases := []string{
		`var x: Angka = "a"`,
		"var x: Angka = 1\nx = \"a\"",
		"fungsi f(a: Angka) { }\nf(\"x\")",
		"fungsi f(): Angka { kembalikan \"x\" }\nf()",
		"fungsi f(): Angka { }\nf()",
		`var x: TidakAda = 1`,
		`antarmuka A { fungsi f(): Teks }
var a: A = 1`,
		`enum W { A, B }
var w: W = 1`,
		`kelas K { privat fungsi r() { } }
baru K().r()`,
		`kelas K { privat nilai: Angka
fungsi init() { diri.nilai = 1 } }
baru K().nilai`,
		`kelas K { statis versi: Teks }
K.versi = 1`,
		`coba { 1 / 0 } tangkap (e: KesalahanTipe) { "tipe" }`,
		`coba { lempar "x" } tangkap (e: KesalahanNilai) { "salah" }`,
		`kelas K { privat statis fungsi r(): Angka { kembalikan 1 } }
K.r()`,
		`kelas K { privat fungsi r(): Angka { kembalikan 1 } }
kelas A induk K { fungsi f() { kembalikan diri.r() } }
baru A().f()`,
		`kelas K { nilai: Angka }
var k = baru K()
k.nilai = "x"`,
		`antarmuka A { fungsi f(): Teks }
kelas K { fungsi f(): Angka { kembalikan 1 } }
var a: A = baru K()`,
		`coba { 1 / 0 } tangkap (e: TidakAda) { "x" }`,
		`fungsi f(): Kosong { kembalikan 1 }
f()`,
		`var x: Angka = 1
x += "a"`,
		`enum W { A }
W.A = W.A`,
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
