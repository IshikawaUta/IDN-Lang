package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writePhaseFile(t *testing.T, dir, name, content string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestCLIFmt(t *testing.T) {
	dir := t.TempDir()
	path := writePhaseFile(t, dir, "contoh.idn", "var x=1;cetak(x)\n")
	code, out, errOut := runCLITest(t, []string{"fmt", "--check", path}, "", false, false)
	if code != 1 || !strings.Contains(out, path) || errOut != "" {
		t.Fatalf("check unformatted: code=%d out=%q err=%q", code, out, errOut)
	}
	code, out, errOut = runCLITest(t, []string{"fmt", path}, "", false, false)
	if code != 0 || out != "" || errOut != "" {
		t.Fatalf("fmt: code=%d out=%q err=%q", code, out, errOut)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "var x = 1\ncetak(x)\n" {
		t.Fatalf("formatted = %q", data)
	}
	code, out, errOut = runCLITest(t, []string{"fmt", "--check", path}, "", false, false)
	if code != 0 || out != "" || errOut != "" {
		t.Fatalf("check formatted: code=%d out=%q err=%q", code, out, errOut)
	}
	code, out, errOut = runCLITest(t, []string{"fmt"}, "var x=1\n", false, false)
	if code != 0 || out != "var x = 1\n" || errOut != "" {
		t.Fatalf("stdin fmt: code=%d out=%q err=%q", code, out, errOut)
	}
	code, out, errOut = runCLITest(t, []string{"fmt", "--check"}, "var x=1\n", false, false)
	if code != 1 || out != "" || errOut != "" {
		t.Fatalf("stdin check: code=%d out=%q err=%q", code, out, errOut)
	}
	code, _, errOut = runCLITest(t, []string{"fmt", "--check", path}, "", false, false)
	if code != 0 || errOut != "" {
		t.Fatalf("check after stdin: code=%d err=%q", code, errOut)
	}
	code, _, errOut = runCLITest(t, []string{"fmt", "--salah"}, "", false, false)
	if code == 0 || !strings.Contains(errOut, "opsi tidak dikenal") {
		t.Fatalf("unknown option: code=%d err=%q", code, errOut)
	}
	code, _, errOut = runCLITest(t, []string{"fmt", filepath.Join(dir, "hilang.idn")}, "", false, false)
	if code == 0 || !strings.Contains(errOut, "tidak dapat membaca") {
		t.Fatalf("missing file: code=%d err=%q", code, errOut)
	}
	bad := writePhaseFile(t, dir, "rusak.idn", "var x = \"abc\n")
	code, _, errOut = runCLITest(t, []string{"fmt", bad}, "", false, false)
	if code == 0 || !strings.Contains(errOut, "teks tidak ditutup") {
		t.Fatalf("bad file: code=%d err=%q", code, errOut)
	}
	code, out, errOut = runCLITest(t, []string{"fmt", "--help"}, "", false, false)
	if code != 0 || !strings.Contains(out, "Penggunaan") || errOut != "" {
		t.Fatalf("fmt help: code=%d out=%q err=%q", code, out, errOut)
	}
}

func TestCLIVM(t *testing.T) {
	dir := t.TempDir()
	path := writePhaseFile(t, dir, "vm.idn", `kelas Sapa { fungsi halo() { kembalikan "vm" } }
var s = baru Sapa()
cetak(s.halo(), 1 + 2)
`)
	code, out, errOut := runCLITest(t, []string{"vm", path}, "", false, false)
	if code != 0 || out != "vm 3\n" || errOut != "" {
		t.Fatalf("vm: code=%d out=%q err=%q", code, out, errOut)
	}
	code, out, errOut = runCLITest(t, []string{"run", "--vm", path}, "", false, false)
	if code != 0 || out != "vm 3\n" || errOut != "" {
		t.Fatalf("run --vm: code=%d out=%q err=%q", code, out, errOut)
	}
	runtimeErrPath := writePhaseFile(t, dir, "error.idn", "1 / 0\n")
	code, _, errOut = runCLITest(t, []string{"vm", runtimeErrPath}, "", false, false)
	if code == 0 || !strings.Contains(errOut, "pembagian dengan nol") {
		t.Fatalf("vm runtime error: code=%d err=%q", code, errOut)
	}
	syntaxErrPath := writePhaseFile(t, dir, "sintaks.idn", "var x = (1\n")
	code, _, errOut = runCLITest(t, []string{"vm", syntaxErrPath}, "", false, false)
	if code == 0 || !strings.Contains(errOut, "Kesalahan Sintaks") {
		t.Fatalf("vm syntax error: code=%d err=%q", code, errOut)
	}
	code, _, errOut = runCLITest(t, []string{"vm"}, "", false, false)
	if code == 0 || !strings.Contains(errOut, "Penggunaan: idn vm") {
		t.Fatalf("vm usage: code=%d err=%q", code, errOut)
	}
	code, _, errOut = runCLITest(t, []string{"vm", filepath.Join(dir, "hilang.idn")}, "", false, false)
	if code == 0 || !strings.Contains(errOut, "tidak dapat membaca") {
		t.Fatalf("vm missing: code=%d err=%q", code, errOut)
	}
}

func runPaketInDir(t *testing.T, dir string, args ...string) (int, string, string) {
	t.Helper()
	var out, errOut strings.Builder
	code := paketCommandInDir(args, dir, &out, &errOut, func(string) (string, bool) { return "", false }, func(io.Writer) bool { return false })
	return code, out.String(), errOut.String()
}

func TestCLIPaketAndRuntimeImport(t *testing.T) {
	code, out, errOut := runCLITest(t, []string{"paket", "help"}, "", false, false)
	if code != 0 || !strings.Contains(out, "Penggunaan: idn paket") || errOut != "" {
		t.Fatalf("paket help via CLI: code=%d out=%q err=%q", code, out, errOut)
	}
	code, _, errOut = runCLITest(t, []string{"paket"}, "", false, false)
	if code == 0 || !strings.Contains(errOut, "Penggunaan: idn paket") {
		t.Fatalf("paket no args via CLI: code=%d err=%q", code, errOut)
	}
	root := t.TempDir()
	writePhaseFile(t, root, filepath.Join("deps", "bantu", "idn.toml"), "[paket]\nnama = \"bantu\"\nversi = \"1.0.0\"\nutama = \"index.idn\"\n")
	writePhaseFile(t, root, filepath.Join("deps", "bantu", "index.idn"), "fungsi sapa() { kembalikan \"hai paket\" }\n")
	writePhaseFile(t, root, "main.idn", "impor \"bantu\"\ncetak(bantu.sapa())\n")
	code, out, errOut = runPaketInDir(t, root, "init")
	if code != 0 || !strings.Contains(out, "idn.toml dibuat") || errOut != "" {
		t.Fatalf("init: code=%d out=%q err=%q", code, out, errOut)
	}
	code, _, errOut = runPaketInDir(t, root)
	if code == 0 || !strings.Contains(errOut, "Penggunaan: idn paket") {
		t.Fatalf("no args: code=%d err=%q", code, errOut)
	}
	code, out, errOut = runPaketInDir(t, root, "tambah", "bantu", "path:deps/bantu", "1.0.0")
	if code != 0 || !strings.Contains(out, "ditambahkan") || errOut != "" {
		t.Fatalf("tambah: code=%d out=%q err=%q", code, out, errOut)
	}
	code, out, errOut = runPaketInDir(t, root, "daftar")
	if code != 0 || !strings.Contains(out, "bantu") || !strings.Contains(out, "path:deps/bantu") || errOut != "" {
		t.Fatalf("daftar: code=%d out=%q err=%q", code, out, errOut)
	}
	code, out, errOut = runPaketInDir(t, root, "pasang")
	if code != 0 || !strings.Contains(out, "Terpasang 1 paket") || errOut != "" {
		t.Fatalf("pasang: code=%d out=%q err=%q", code, out, errOut)
	}
	mainPath := filepath.Join(root, "main.idn")
	code, out, errOut = runCLITest(t, []string{"run", mainPath}, "", false, false)
	if code != 0 || out != "hai paket\n" || errOut != "" {
		t.Fatalf("run package: code=%d out=%q err=%q", code, out, errOut)
	}
	code, out, errOut = runCLITest(t, []string{"vm", mainPath}, "", false, false)
	if code != 0 || out != "hai paket\n" || errOut != "" {
		t.Fatalf("vm package: code=%d out=%q err=%q", code, out, errOut)
	}
	code, out, errOut = runPaketInDir(t, root, "hapus", "bantu")
	if code != 0 || !strings.Contains(out, "dihapus") || errOut != "" {
		t.Fatalf("hapus: code=%d out=%q err=%q", code, out, errOut)
	}
	code, out, errOut = runPaketInDir(t, root, "tambah", "rusak", "http://x")
	if code == 0 || !strings.Contains(errOut, "diawali") {
		t.Fatalf("invalid tambah: code=%d out=%q err=%q", code, out, errOut)
	}
	code, _, errOut = runPaketInDir(t, root, "entah")
	if code == 0 || !strings.Contains(errOut, "tidak dikenal") {
		t.Fatalf("unknown: code=%d err=%q", code, errOut)
	}
	code, out, errOut = runPaketInDir(t, root, "help")
	if code != 0 || !strings.Contains(out, "Penggunaan") || errOut != "" {
		t.Fatalf("help: code=%d out=%q err=%q", code, out, errOut)
	}
	code, _, errOut = runPaketInDir(t, root, "init", "extra")
	if code == 0 || !strings.Contains(errOut, "Penggunaan") {
		t.Fatalf("init extra: code=%d err=%q", code, errOut)
	}
	code, _, errOut = runPaketInDir(t, root, "tambah", "x")
	if code == 0 || !strings.Contains(errOut, "Penggunaan") {
		t.Fatalf("tambah kurang: code=%d err=%q", code, errOut)
	}
	code, _, errOut = runPaketInDir(t, root, "hapus")
	if code == 0 || !strings.Contains(errOut, "Penggunaan") {
		t.Fatalf("hapus kurang: code=%d err=%q", code, errOut)
	}
	code, _, errOut = runPaketInDir(t, root, "daftar", "extra")
	if code == 0 || !strings.Contains(errOut, "Penggunaan") {
		t.Fatalf("daftar extra: code=%d err=%q", code, errOut)
	}
	code, _, errOut = runPaketInDir(t, root, "pasang", "extra")
	if code == 0 || !strings.Contains(errOut, "Penggunaan") {
		t.Fatalf("pasang extra: code=%d err=%q", code, errOut)
	}
}

func TestCLIDebug(t *testing.T) {
	dir := t.TempDir()
	path := writePhaseFile(t, dir, "debug.idn", "var x = 1\nx = x + 2\ncetak(x)\n")
	code, out, errOut := runCLITest(t, []string{"debug", path}, "langkah\nlangkah\nlanjut\n", false, false)
	if code != 0 || errOut != "" {
		t.Fatalf("debug step: code=%d err=%q", code, errOut)
	}
	for _, part := range []string{"Berhenti di", "var x = 1", "x = x + 2", "cetak(x)", "3\n", "Program selesai."} {
		if !strings.Contains(out, part) {
			t.Fatalf("debug output missing %q: %q", part, out)
		}
	}
	code, out, errOut = runCLITest(t, []string{"debug", path}, "b 3\nlanjut\nlanjut\n", false, false)
	if code != 0 || errOut != "" {
		t.Fatalf("debug breakpoint: code=%d err=%q", code, errOut)
	}
	if !strings.Contains(out, "Breakpoint dipasang di baris 3") || !strings.Contains(out, "Berhenti di") || !strings.Contains(out, ":3:1") {
		t.Fatalf("breakpoint output: %q", out)
	}
	code, out, errOut = runCLITest(t, []string{"debug", path}, "b 2\ninfo\nhapus 2\ninfo\nkeluar\n", false, false)
	if code != 0 || errOut != "" {
		t.Fatalf("debug info: code=%d err=%q", code, errOut)
	}
	for _, part := range []string{"Jejak:", "Breakpoint: baris 2", "Breakpoint dihapus", "Tidak ada breakpoint"} {
		if !strings.Contains(out, part) {
			t.Fatalf("info output missing %q: %q", part, out)
		}
	}
	if strings.Contains(out, "Program selesai.") {
		t.Fatalf("quit should not print finish: %q", out)
	}
	code, out, errOut = runCLITest(t, []string{"debug", path}, "salah\nb\nb x\nhapus\nhapus x\nbantuan\ni\nq\n", false, false)
	if code != 0 || errOut != "" || !strings.Contains(out, "Perintah tidak dikenal") || !strings.Contains(out, "Nomor baris tidak valid") || !strings.Contains(out, "Perintah debugger:") {
		t.Fatalf("debug misc: code=%d out=%q err=%q", code, out, errOut)
	}
	code, _, errOut = runCLITest(t, []string{"debug", path}, "", false, false)
	if code != 0 || errOut != "" {
		t.Fatalf("debug EOF: code=%d err=%q", code, errOut)
	}
	inputPath := writePhaseFile(t, dir, "input.idn", "var n = masukan()\ncetak(n)\n")
	code, out, errOut = runCLITest(t, []string{"debug", inputPath}, "lanjut\nBudi\n", false, false)
	if code != 0 || errOut != "" || !strings.Contains(out, "Budi\n") {
		t.Fatalf("debug shared input: code=%d out=%q err=%q", code, out, errOut)
	}
	errorPath := writePhaseFile(t, dir, "error.idn", "1 / 0\n")
	code, _, errOut = runCLITest(t, []string{"debug", errorPath}, "lanjut\n", false, false)
	if code == 0 || !strings.Contains(errOut, "pembagian dengan nol") {
		t.Fatalf("debug runtime error: code=%d err=%q", code, errOut)
	}
	badPath := writePhaseFile(t, dir, "salah.idn", "var x = (1\n")
	code, _, errOut = runCLITest(t, []string{"debug", badPath}, "", false, false)
	if code == 0 || !strings.Contains(errOut, "Kesalahan Sintaks") {
		t.Fatalf("debug parse error: code=%d err=%q", code, errOut)
	}
	code, _, errOut = runCLITest(t, []string{"debug"}, "", false, false)
	if code == 0 || !strings.Contains(errOut, "Penggunaan: idn debug") {
		t.Fatalf("debug usage: code=%d err=%q", code, errOut)
	}
	code, _, errOut = runCLITest(t, []string{"debug", filepath.Join(dir, "hilang.idn")}, "", false, false)
	if code == 0 || !strings.Contains(errOut, "tidak dapat membaca") {
		t.Fatalf("debug missing: code=%d err=%q", code, errOut)
	}
}

func encodeLSPMessage(t *testing.T, message any) string {
	t.Helper()
	payload, err := json.Marshal(message)
	if err != nil {
		t.Fatal(err)
	}
	return fmt.Sprintf("Content-Length: %d\r\n\r\n%s", len(payload), payload)
}

func TestCLILSP(t *testing.T) {
	input := encodeLSPMessage(t, map[string]any{"jsonrpc": "2.0", "id": 1, "method": "initialize", "params": map[string]any{}}) +
		encodeLSPMessage(t, map[string]any{"jsonrpc": "2.0", "id": 2, "method": "shutdown"}) +
		encodeLSPMessage(t, map[string]any{"jsonrpc": "2.0", "method": "exit"})
	code, out, errOut := runCLITest(t, []string{"lsp"}, input, false, false)
	if code != 0 || errOut != "" || !strings.Contains(out, "Content-Length:") || !strings.Contains(out, "capabilities") {
		t.Fatalf("lsp: code=%d out=%q err=%q", code, out, errOut)
	}
	code, _, errOut = runCLITest(t, []string{"lsp"}, "header rusak\n", false, false)
	if code == 0 || !strings.Contains(errOut, "LSP") {
		t.Fatalf("lsp bad header: code=%d err=%q", code, errOut)
	}
}
