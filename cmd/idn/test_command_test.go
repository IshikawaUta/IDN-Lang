package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCLITestCommand(t *testing.T) {
	dir := t.TempDir()
	passFile := filepath.Join(dir, "contoh_uji.idn")
	content := `impor "uji"
fungsi uji_satu() { uji.sama(1 + 1, 2) }
fungsi uji_dua() { uji.benar(benar) }
`
	if err := os.WriteFile(passFile, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out, errOut := runCLITest(t, []string{"test", dir}, "", false, false)
	if code != 0 || errOut != "" || !strings.Contains(out, "Lulus: 2, Gagal: 0") {
		t.Fatalf("test lulus: code=%d out=%q err=%q", code, out, errOut)
	}
	code, out, errOut = runCLITest(t, []string{"test", passFile}, "", false, false)
	if code != 0 || !strings.Contains(out, "Lulus: 2, Gagal: 0") {
		t.Fatalf("test file eksplisit: code=%d out=%q err=%q", code, out, errOut)
	}

	failDir := t.TempDir()
	failFile := filepath.Join(failDir, "gagal_uji.idn")
	if err := os.WriteFile(failFile, []byte(`impor "uji"
fungsi uji_gagal() { uji.sama(1, 2) }
`), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out, errOut = runCLITest(t, []string{"test", failDir}, "", false, false)
	if code == 0 || !strings.Contains(out, "asersi gagal") || !strings.Contains(out, "Lulus: 0, Gagal: 1") {
		t.Fatalf("test gagal: code=%d out=%q err=%q", code, out, errOut)
	}

	emptyDir := t.TempDir()
	code, _, errOut = runCLITest(t, []string{"test", emptyDir}, "", false, false)
	if code == 0 || !strings.Contains(errOut, "tidak ada berkas uji") {
		t.Fatalf("test kosong: code=%d err=%q", code, errOut)
	}
	code, _, errOut = runCLITest(t, []string{"test", filepath.Join(emptyDir, "hilang")}, "", false, false)
	if code == 0 || !strings.Contains(errOut, "tidak dapat membaca path uji") {
		t.Fatalf("test path hilang: code=%d err=%q", code, errOut)
	}
}

func TestCLISistemArgsAndExit(t *testing.T) {
	dir := t.TempDir()
	argsFile := filepath.Join(dir, "args.idn")
	if err := os.WriteFile(argsFile, []byte(`impor "sistem"
cetak(sistem.argumen())
`), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out, errOut := runCLITest(t, []string{"run", argsFile, "satu", "dua"}, "", false, false)
	if code != 0 || out != "[\"satu\", \"dua\"]\n" || errOut != "" {
		t.Fatalf("args evaluator: code=%d out=%q err=%q", code, out, errOut)
	}
	code, out, errOut = runCLITest(t, []string{"run", "--vm", argsFile, "tiga"}, "", false, false)
	if code != 0 || out != "[\"tiga\"]\n" || errOut != "" {
		t.Fatalf("args VM: code=%d out=%q err=%q", code, out, errOut)
	}
	exitFile := filepath.Join(dir, "keluar.idn")
	if err := os.WriteFile(exitFile, []byte(`impor "sistem"
sistem.keluar(7)
`), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out, errOut = runCLITest(t, []string{"run", exitFile}, "", false, false)
	if code != 7 || out != "" || errOut != "" {
		t.Fatalf("exit evaluator: code=%d out=%q err=%q", code, out, errOut)
	}
	code, out, errOut = runCLITest(t, []string{"vm", exitFile}, "", false, false)
	if code != 7 || out != "" || errOut != "" {
		t.Fatalf("exit VM: code=%d out=%q err=%q", code, out, errOut)
	}
	code, out, errOut = runCLITest(t, []string{"eval", `impor "sistem"
sistem.keluar(0)`}, "", false, false)
	if code != 0 || out != "" || errOut != "" {
		t.Fatalf("exit 0 eval: code=%d out=%q err=%q", code, out, errOut)
	}
}
