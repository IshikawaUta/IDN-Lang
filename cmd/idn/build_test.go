package main

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestCLIBuildAndDefaultVM(t *testing.T) {
	bin := buildCLIBinary(t)
	dir := t.TempDir()
	sourcePath := filepath.Join(dir, "program.idn")
	if err := os.WriteFile(sourcePath, []byte(`impor "sistem"
cetak("dari-build", sistem.argumen())`), 0o644); err != nil {
		t.Fatal(err)
	}
	output := filepath.Join(dir, "program")
	if runtime.GOOS == "windows" {
		output += ".exe"
	}
	code, out, errOut := runBinary(t, bin, "", "build", "-o", output, sourcePath)
	if code != 0 || out != "" || errOut != "" {
		t.Fatalf("build: code=%d out=%q err=%q", code, out, errOut)
	}
	code, out, errOut = runBinary(t, output, "", "a", "b")
	if code != 0 || errOut != "" || out != "dari-build [\"a\", \"b\"]\n" {
		t.Fatalf("embedded: code=%d out=%q err=%q", code, out, errOut)
	}
	// Default run memakai VM; --evaluator tetap tersedia.
	for _, flags := range [][]string{{}, {"--vm"}, {"--evaluator"}} {
		args := append(append([]string{}, flags...), sourcePath)
		code, out, errOut = runBinary(t, bin, "", append([]string{"run"}, args...)...)
		if code != 0 || errOut != "" || !strings.Contains(out, "dari-build []") {
			t.Fatalf("run %v: code=%d out=%q err=%q", flags, code, out, errOut)
		}
	}
}

func TestCLIBuildErrors(t *testing.T) {
	bin := buildCLIBinary(t)
	code, _, errOut := runBinary(t, bin, "", "build")
	if code == 0 || !strings.Contains(errOut, "Penggunaan: idn build") {
		t.Fatalf("no args: %d %q", code, errOut)
	}
	code, out, errOut := runBinary(t, bin, "", "build", "--help")
	if code != 0 || !strings.Contains(out, "Penggunaan: idn build") || errOut != "" {
		t.Fatalf("help: %d %q %q", code, out, errOut)
	}
	code, _, errOut = runBinary(t, bin, "", "build", "-o")
	if code == 0 || !strings.Contains(errOut, "Penggunaan: idn build") {
		t.Fatalf("missing output: %d %q", code, errOut)
	}
	code, _, errOut = runBinary(t, bin, "", "build", "a.idn", "b.idn")
	if code == 0 || !strings.Contains(errOut, "Penggunaan: idn build") {
		t.Fatalf("two inputs: %d %q", code, errOut)
	}
	code, _, errOut = runBinary(t, bin, "", "build", "--salah", "x.idn")
	if code == 0 || !strings.Contains(errOut, "Penggunaan: idn build") {
		t.Fatalf("bad flag: %d %q", code, errOut)
	}
	dir := t.TempDir()
	source := filepath.Join(dir, "a.idn")
	if err := os.WriteFile(source, []byte("cetak(1)\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	code, _, errOut = runBinary(t, bin, "", "build", "-o", source, source)
	if code == 0 || !strings.Contains(errOut, "tidak boleh menimpa") {
		t.Fatalf("overwrite: %d %q", code, errOut)
	}
	code, _, errOut = runBinary(t, bin, "", "build", filepath.Join(dir, "hilang.idn"))
	if code == 0 || !strings.Contains(errOut, "tidak dapat membaca") {
		t.Fatalf("missing: %d %q", code, errOut)
	}
}

func TestReadEmbeddedProgramAbsent(t *testing.T) {
	if source, _, ok := readEmbeddedProgram(); ok || source != "" {
		t.Fatalf("test binary tidak memiliki payload: %q %v", source, ok)
	}
}
