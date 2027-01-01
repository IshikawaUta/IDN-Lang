package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCLIDocCommand(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "contoh.idn")
	source := "# Menghitung jumlah\nfungsi jumlah(a, b) {\n    kembalikan a + b\n}\n\n// Kelas titik\nkelas Titik {\n    # Koordinat x\n    fungsi init(x) { diri.x = x }\n}\n\n# Nilai\nvar nilai = 1\n"
	if err := os.WriteFile(path, []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out, errOut := runCLITest(t, []string{"doc", path}, "", false, false)
	if code != 0 || errOut != "" {
		t.Fatalf("doc: code=%d out=%q err=%q", code, out, errOut)
	}
	//nolint:misspell // istilah bahasa Indonesia
	for _, want := range []string{"# Dokumentasi contoh.idn", "## fungsi jumlah", "Menghitung jumlah", "## kelas Titik", "Kelas titik", "## metode init", "Koordinat x", "## variabel nilai", "Nilai"} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %q in %q", want, out)
		}
	}
	code, _, errOut = runCLITest(t, []string{"doc", filepath.Join(dir, "hilang.idn")}, "", false, false)
	if code == 0 || !strings.Contains(errOut, "tidak dapat membaca path") {
		t.Fatalf("missing: code=%d err=%q", code, errOut)
	}
	code, out, _ = runCLITest(t, []string{"doc", "--help"}, "", false, false)
	if code != 0 || !strings.Contains(out, "Penggunaan: idn doc") {
		t.Fatalf("help: code=%d out=%q", code, out)
	}
	bad := filepath.Join(dir, "bad.idn")
	if err := os.WriteFile(bad, []byte("var x = (1"), 0o644); err != nil {
		t.Fatal(err)
	}
	code, _, errOut = runCLITest(t, []string{"doc", bad}, "", false, false)
	if code == 0 || !strings.Contains(errOut, "Kesalahan Sintaks") {
		t.Fatalf("bad: code=%d err=%q", code, errOut)
	}
}

func TestCLIDocDirectoryAndKinds(t *testing.T) {
	dir := t.TempDir()
	source := `# konstanta penting
tetap nilai = 1

// antarmuka sapa
antarmuka Sapa {
    # method sapa
    fungsi sapa(): Teks
}

# warna
enum Warna { MERAH }

# tidak dikomentari
fungsi lain() { }
`
	if err := os.WriteFile(filepath.Join(dir, "semua.idn"), []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out, errOut := runCLITest(t, []string{"doc", dir}, "", false, false)
	if code != 0 || errOut != "" {
		t.Fatalf("doc dir: code=%d out=%q err=%q", code, out, errOut)
	}
	for _, want := range []string{"## konstanta nilai", "## antarmuka Sapa", "## enum Warna", "## fungsi lain"} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %q in %q", want, out)
		}
	}
	if code, _, errOut := runCLITest(t, []string{"doc", filepath.Join(dir, "kosong")}, "", false, false); code == 0 {
		t.Fatalf("path hilang: %d %q", code, errOut)
	}
}
