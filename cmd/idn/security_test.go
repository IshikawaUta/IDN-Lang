package main

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

const deniedEnvProgram = "impor \"sistem\"\nsistem.lingkungan(\"IDN_TIDAK_ADA\")\n"

func TestCLITolakFlags(t *testing.T) {
	dir := t.TempDir()
	program := filepath.Join(dir, "program.idn")
	if err := os.WriteFile(program, []byte(deniedEnvProgram), 0o644); err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name string
		args []string
	}{
		{"run-vm", []string{"run", "--tolak=lingkungan", program}},
		{"run-evaluator", []string{"run", "--evaluator", "--tolak=lingkungan", program}},
		{"run-space", []string{"run", "--tolak", "lingkungan", program}},
		{"vm", []string{"vm", "--tolak=lingkungan", program}},
		{"eval", []string{"eval", "--tolak=lingkungan", deniedEnvProgram}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			code, out, errOut := runCLITest(t, tc.args, "", false, false)
			if code == 0 || out != "" || !strings.Contains(errOut, "akses lingkungan tidak diizinkan") {
				t.Fatalf("code=%d out=%q err=%q", code, out, errOut)
			}
		})
	}
}

func TestCLITolakAllPermissions(t *testing.T) {
	cases := []struct {
		kind   string
		source string
	}{
		{"berkas", "impor \"berkas\"\nberkas.ada(\"x\")"},
		{"jaringan", "impor \"http\"\nhttp.get(\"http://127.0.0.1:1\")"},
		{"lingkungan", "impor \"sistem\"\nsistem.lingkungan(\"X\")"},
		{"keluar", "impor \"sistem\"\nsistem.keluar(1)"},
	}
	for _, tc := range cases {
		t.Run(tc.kind, func(t *testing.T) {
			code, _, errOut := runCLITest(t, []string{"eval", "--tolak=" + tc.kind, tc.source}, "", false, false)
			if code == 0 || !strings.Contains(errOut, "akses "+tc.kind+" tidak diizinkan") {
				t.Fatalf("code=%d err=%q", code, errOut)
			}
		})
	}
}

func TestCLITolakDefaultAllows(t *testing.T) {
	code, out, errOut := runCLITest(t, []string{"eval", "6 * 7"}, "", false, false)
	if code != 0 || out != "42\n" || errOut != "" {
		t.Fatalf("code=%d out=%q err=%q", code, out, errOut)
	}
}

func TestCLITolakInvalid(t *testing.T) {
	dir := t.TempDir()
	program := filepath.Join(dir, "program.idn")
	if err := os.WriteFile(program, []byte("cetak(1)\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{
		{"run", "--tolak=tidak_ada", program},
		{"run", "--tolak=", program},
		{"run", "--tolak", program},
		{"eval", "--tolak=berkas,", "1"},
		{"repl", "--tolak=salah"},
	} {
		code, _, errOut := runCLITest(t, args, "", false, false)
		if code == 0 || !strings.Contains(errOut, "Kesalahan:") {
			t.Fatalf("args %v: code=%d err=%q", args, code, errOut)
		}
	}
}

func TestCLIReplTolak(t *testing.T) {
	code, _, errOut := runCLITest(t, []string{"repl", "--tolak=lingkungan"}, deniedEnvProgram+"keluar\n", false, false)
	if code != 0 || !strings.Contains(errOut, "akses lingkungan tidak diizinkan") {
		t.Fatalf("code=%d err=%q", code, errOut)
	}
}

func TestCLITestTolak(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "contoh_uji.idn")
	if err := os.WriteFile(file, []byte("impor \"sistem\"\nfungsi uji_x() { sistem.lingkungan(\"X\") }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out, errOut := runCLITest(t, []string{"test", "--tolak=lingkungan", file}, "", false, false)
	if code == 0 || !strings.Contains(out+errOut, "akses lingkungan tidak diizinkan") {
		t.Fatalf("code=%d out=%q err=%q", code, out, errOut)
	}
}

func TestCLIBuildTolakEmbedded(t *testing.T) {
	bin := buildCLIBinary(t)
	dir := t.TempDir()
	sourcePath := filepath.Join(dir, "program.idn")
	if err := os.WriteFile(sourcePath, []byte("impor \"sistem\"\ncetak(sistem.lingkungan(\"IDN_TIDAK_ADA\"))\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	output := filepath.Join(dir, "program-tolak")
	if runtime.GOOS == "windows" {
		output += ".exe"
	}
	code, _, errOut := runBinary(t, bin, "", "build", "--tolak=lingkungan", "-o", output, sourcePath)
	if code != 0 || errOut != "" {
		t.Fatalf("build: code=%d err=%q", code, errOut)
	}
	code, _, errOut = runBinary(t, output, "", "arg")
	if code == 0 || !strings.Contains(errOut, "akses lingkungan tidak diizinkan") {
		t.Fatalf("embedded tolak: code=%d err=%q", code, errOut)
	}
	outputDefault := filepath.Join(dir, "program-bawaan")
	if runtime.GOOS == "windows" {
		outputDefault += ".exe"
	}
	code, _, errOut = runBinary(t, bin, "", "build", "-o", outputDefault, sourcePath)
	if code != 0 || errOut != "" {
		t.Fatalf("build default: code=%d err=%q", code, errOut)
	}
	code, out, errOut := runBinary(t, outputDefault, "", "arg")
	if code != 0 || errOut != "" || out != "kosong\n" {
		t.Fatalf("embedded default: code=%d out=%q err=%q", code, out, errOut)
	}
}
