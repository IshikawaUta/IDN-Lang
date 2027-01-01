package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCLIMigrasiCheckAndReport(t *testing.T) {
	dir := t.TempDir()
	idnPath := writePhaseFile(t, dir, "main.idn", "cetak(\"halo\")\n")
	manifestPath := writePhaseFile(t, dir, "idn.toml", "[paket]\nnama = \"contoh\"\nversi = \"1.0.0\"\nutama = \"main.idn\"\n")
	lockPath := writePhaseFile(t, dir, "idn.lock", "# idn.lock\nbantu\tpath:deps/bantu\t1.0.0\trev\t.idn/paket/bantu\t\n")
	original := map[string]string{}
	for _, path := range []string{idnPath, manifestPath, lockPath} {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		original[path] = string(data)
	}

	code, out, errOut := runCLITest(t, []string{"migrasi", "--check", dir}, "", false, false)
	if code != 0 || errOut != "" {
		t.Fatalf("check: code=%d out=%q err=%q", code, out, errOut)
	}
	for _, want := range []string{
		"kompatibel: " + idnPath,
		"kompatibel: " + manifestPath,
		"kompatibel: " + lockPath,
		"3 berkas",
		"mode --check",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("output missing %q: %q", want, out)
		}
	}
	for path, before := range original {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if string(data) != before {
			t.Fatalf("file %s berubah saat --check", path)
		}
	}

	code, out, errOut = runCLITest(t, []string{"migrasi", dir}, "", false, false)
	if code != 0 || errOut != "" || !strings.Contains(out, "0 diubah") {
		t.Fatalf("migrasi: code=%d out=%q err=%q", code, out, errOut)
	}
	for path, before := range original {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if string(data) != before {
			t.Fatalf("file %s berubah pada migrasi v2.0.0", path)
		}
	}

	emptyDir := t.TempDir()
	code, out, errOut = runCLITest(t, []string{"migrasi", emptyDir}, "", false, false)
	if code != 0 || errOut != "" || !strings.Contains(out, "Tidak ada berkas") {
		t.Fatalf("empty dir: code=%d out=%q err=%q", code, out, errOut)
	}
}

func TestCLIMigrasiExplicitFileAndHelp(t *testing.T) {
	dir := t.TempDir()
	valid := writePhaseFile(t, dir, "a.idn", "var x = 1\n")
	code, out, errOut := runCLITest(t, []string{"migrasi", valid}, "", false, false)
	if code != 0 || errOut != "" || !strings.Contains(out, "1 berkas") {
		t.Fatalf("explicit file: code=%d out=%q err=%q", code, out, errOut)
	}
	code, out, errOut = runCLITest(t, []string{"migrasi", "--help"}, "", false, false)
	if code != 0 || errOut != "" || !strings.Contains(out, "Penggunaan: idn migrasi") {
		t.Fatalf("help: code=%d out=%q err=%q", code, out, errOut)
	}
	other := writePhaseFile(t, dir, "catatan.txt", "bukan idn")
	code, _, errOut = runCLITest(t, []string{"migrasi", other}, "", false, false)
	if code == 0 || !strings.Contains(errOut, "berkas tidak didukung") {
		t.Fatalf("unsupported file: code=%d err=%q", code, errOut)
	}
}

func TestCLIMigrasiErrors(t *testing.T) {
	dir := t.TempDir()
	badIDN := writePhaseFile(t, dir, "rusak.idn", "var x = (1\n")
	code, out, errOut := runCLITest(t, []string{"migrasi", badIDN}, "", false, false)
	if code == 0 || out != "" || !strings.Contains(errOut, "Kesalahan migrasi pada") ||
		!strings.Contains(errOut, badIDN) || !strings.Contains(errOut, "diharapkan") {
		t.Fatalf("bad idn: code=%d out=%q err=%q", code, out, errOut)
	}

	badManifest := writePhaseFile(t, dir, "idn.toml", "[paket]\nnama = \"a\"\n")
	code, _, errOut = runCLITest(t, []string{"migrasi", badManifest}, "", false, false)
	if code == 0 || !strings.Contains(errOut, "manifest") {
		t.Fatalf("bad manifest: code=%d err=%q", code, errOut)
	}

	badLock := writePhaseFile(t, dir, "idn.lock", "baris\tkurang\n")
	code, _, errOut = runCLITest(t, []string{"migrasi", badLock}, "", false, false)
	if code == 0 || !strings.Contains(errOut, "format lock tidak valid") {
		t.Fatalf("bad lock: code=%d err=%q", code, errOut)
	}

	code, _, errOut = runCLITest(t, []string{"migrasi", "--salah"}, "", false, false)
	if code == 0 || !strings.Contains(errOut, "opsi tidak dikenal") {
		t.Fatalf("unknown option: code=%d err=%q", code, errOut)
	}
	code, _, errOut = runCLITest(t, []string{"migrasi", "--kompatibel-v1"}, "", false, false)
	if code == 0 || !strings.Contains(errOut, "opsi tidak dikenal") {
		t.Fatalf("kompatibel-v1 harus ditolak: code=%d err=%q", code, errOut)
	}
	code, _, errOut = runCLITest(t, []string{"migrasi", filepath.Join(dir, "hilang.idn")}, "", false, false)
	if code == 0 || !strings.Contains(errOut, "tidak dapat membaca") {
		t.Fatalf("missing path: code=%d err=%q", code, errOut)
	}
}
