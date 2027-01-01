package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCLICekCommand(t *testing.T) {
	dir := t.TempDir()
	valid := filepath.Join(dir, "valid.idn")
	if err := os.WriteFile(valid, []byte(`antarmuka Bisa { fungsi f(): Teks }
kelas K { fungsi f(): Teks { kembalikan "x" } }
var a: Bisa = baru K()
fungsi jumlah(a: Angka, b: Angka = 1): Angka { kembalikan a + b }
`), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out, errOut := runCLITest(t, []string{"cek", valid}, "", false, false)
	if code != 0 || errOut != "" || !strings.Contains(out, "Diperiksa: 1 berkas, Kesalahan: 0") {
		t.Fatalf("valid: code=%d out=%q err=%q", code, out, errOut)
	}
	bad := filepath.Join(dir, "bad.idn")
	if err := os.WriteFile(bad, []byte(`var x: TidakAda = 1
fungsi f(a: Angka, a: Angka): Angka { kembalikan a }
`), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out, errOut = runCLITest(t, []string{"cek", dir}, "", false, false)
	if code != 1 || errOut != "" || !strings.Contains(out, "tipe anotasi 'TidakAda' tidak dikenal") || !strings.Contains(out, "parameter 'a' duplikat") {
		t.Fatalf("invalid: code=%d out=%q err=%q", code, out, errOut)
	}
	moduleDir := t.TempDir()
	moduleFile := filepath.Join(moduleDir, "modul.idn")
	if err := os.WriteFile(moduleFile, []byte(`kelas T { }
`), 0o644); err != nil {
		t.Fatal(err)
	}
	mainFile := filepath.Join(moduleDir, "main.idn")
	if err := os.WriteFile(mainFile, []byte(`impor "./modul"
var x: T = baru T()
`), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out, errOut = runCLITest(t, []string{"cek", mainFile}, "", false, false)
	if code != 0 || !strings.Contains(out, "Kesalahan: 0") {
		t.Fatalf("module: code=%d out=%q err=%q", code, out, errOut)
	}
	syntax := filepath.Join(dir, "syntax.idn")
	if err := os.WriteFile(syntax, []byte("var x = (1"), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out, _ = runCLITest(t, []string{"cek", syntax}, "", false, false)
	if code != 1 || !strings.Contains(out, "Kesalahan Sintaks") || !strings.Contains(out, "Diperiksa: 0 berkas, Kesalahan: 1") {
		t.Fatalf("syntax: code=%d out=%q", code, out)
	}
	emptyDir := t.TempDir()
	code, _, errOut = runCLITest(t, []string{"cek", emptyDir}, "", false, false)
	if code != 1 || !strings.Contains(errOut, "tidak ada berkas .idn ditemukan") {
		t.Fatalf("empty: code=%d err=%q", code, errOut)
	}
	code, out, _ = runCLITest(t, []string{"cek", "--help"}, "", false, false)
	if code != 0 || !strings.Contains(out, "Penggunaan: idn cek") {
		t.Fatalf("help: code=%d out=%q", code, out)
	}

	cycleDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(cycleDir, "a.idn"), []byte("impor \"./b\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(cycleDir, "b.idn"), []byte("impor \"./a\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out, _ = runCLITest(t, []string{"cek", cycleDir}, "", false, false)
	if code != 1 || !strings.Contains(out, "impor melingkar") {
		t.Fatalf("cycle: code=%d out=%q", code, out)
	}
	missingDir := t.TempDir()
	missingFile := filepath.Join(missingDir, "main.idn")
	if err := os.WriteFile(missingFile, []byte("impor \"./tidak_ada\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out, _ = runCLITest(t, []string{"cek", missingFile}, "", false, false)
	if code != 1 || !strings.Contains(out, "tidak dapat membaca berkas") {
		t.Fatalf("missing import: code=%d out=%q", code, out)
	}
	catchFile := filepath.Join(missingDir, "catch.idn")
	if err := os.WriteFile(catchFile, []byte("coba { lempar \"x\" } tangkap (e: TidakAda) { cetak(e) }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out, _ = runCLITest(t, []string{"cek", catchFile}, "", false, false)
	if code != 1 || !strings.Contains(out, "tipe anotasi 'TidakAda' tidak dikenal") {
		t.Fatalf("catch type: code=%d out=%q", code, out)
	}
}
