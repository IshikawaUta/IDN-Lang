package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCLICekCoversASTShapes(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "bantu.idn"), []byte(`kelas B { }
antarmuka I { fungsi g(): Teks }
enum E { X, Y }
`), 0o644); err != nil {
		t.Fatal(err)
	}
	source := `impor "./bantu"
antarmuka A { fungsi f(a: Angka): Teks }
enum W { MERAH, HIJAU }
kelas K induk B {
	privat nilai: Angka
	statis fungsi s(a: Angka = 1): Angka { kembalikan a }
	fungsi init() { diri.nilai = 1 }
	fungsi f(a: Angka): Teks {
		var x: Angka = 1
		tetap y: Teks = "a"
		jika x > 0 { x = 2 } lainnya { x = 3 }
		selama x < 5 { x += 1 }
		untuk i dalam [1, 2] { x = x + i }
		pilih x {
		kasus 1 { x = 2 }
		lainnya { x = 3 }
		}
		var fn = fungsi(a: Angka): Angka { kembalikan a }
		var arr = [x, fn(1)]
		var p = {"a": x}
		coba { lempar "x" } tangkap (e) { x = 1 } akhirnya { x = 2 }
		coba { x = 3 } tangkap (e: KesalahanNilai) { x = 4 }
		[x, y, arr, p]
		kembalikan "ok"
	}
}
var b: B = baru B()
var i: I = baru B()
var e: E = E.X
`
	mainFile := filepath.Join(dir, "main.idn")
	if err := os.WriteFile(mainFile, []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out, errOut := runCLITest(t, []string{"cek", mainFile}, "", false, false)
	if code != 0 || errOut != "" || !strings.Contains(out, "Diperiksa: 2 berkas, Kesalahan: 0") {
		t.Fatalf("cek broad: code=%d out=%q err=%q", code, out, errOut)
	}

	badDir := t.TempDir()
	badSource := `antarmuka A { fungsi f(a: SalahTipe): SalahReturn }
enum W { X }
kelas K {
	field: SalahField
	statis fungsi s(a: Angka): SalahFungsi { kembalikan a }
	fungsi f() {
		var fn = fungsi(x: SalahParam): SalahLocal { kembalikan x }
		coba { lempar "x" } tangkap (e: SalahCatch) { cetak(e) }
		var a: Angka = 1
		var b: Angka = 2
		jika a > 0 { a = 1 }
		selama a < 2 { a += 1 }
		untuk i dalam [1, 2] { a = i }
		pilih a { kasus 1 { a = 1 } lainnya { a = 2 } }
		kembalikan kosong
	}
	fungsi g() { }
}
`
	badFile := filepath.Join(badDir, "bad.idn")
	if err := os.WriteFile(badFile, []byte(badSource), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out, _ = runCLITest(t, []string{"cek", badFile}, "", false, false)
	if code != 1 {
		t.Fatalf("bad: code=%d out=%q", code, out)
	}
	for _, want := range []string{"SalahTipe", "SalahReturn", "SalahField", "SalahFungsi", "SalahParam", "SalahLocal", "SalahCatch"} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %q in %q", want, out)
		}
	}
}
