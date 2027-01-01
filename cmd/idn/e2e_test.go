package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/IshikawaUta/IDN-Lang/version"
)

func buildCLIBinary(t *testing.T) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "idn")
	if runtime.GOOS == "windows" {
		bin += ".exe"
	}
	cmd := exec.Command("go", "build", "-o", bin, ".")
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("go build gagal: %v\n%s", err, output)
	}
	return bin
}

func runBinary(t *testing.T, bin, stdin string, args ...string) (int, string, string) {
	t.Helper()
	return runBinaryInDir(t, bin, "", stdin, args...)
}

func runBinaryInDir(t *testing.T, bin, dir, stdin string, args ...string) (int, string, string) {
	t.Helper()
	cmd := exec.Command(bin, args...)
	if dir != "" {
		cmd.Dir = dir
	}
	if stdin != "" {
		cmd.Stdin = strings.NewReader(stdin)
	}
	var out, errOut bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errOut
	err := cmd.Run()
	code := 0
	if err != nil {
		var exitErr *exec.ExitError
		if !errors.As(err, &exitErr) {
			t.Fatalf("gagal menjalankan binary: %v", err)
		}
		code = exitErr.ExitCode()
	}
	return code, out.String(), errOut.String()
}

func lspFrame(payload string) string {
	return fmt.Sprintf("Content-Length: %d\r\n\r\n%s", len(payload), payload)
}

func TestEndToEndBinary(t *testing.T) {
	bin := buildCLIBinary(t)
	dir := t.TempDir()
	write := func(name, content string) string {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		return path
	}

	t.Run("version", func(t *testing.T) {
		code, out, errOut := runBinary(t, bin, "")
		if code == 0 || !strings.Contains(errOut, "Penggunaan") || out != "" {
			t.Fatalf("no args: code=%d out=%q err=%q", code, out, errOut)
		}
		code, out, errOut = runBinary(t, bin, "", "version")
		if code != 0 || out != "IDN v"+version.Version+"\n" || errOut != "" {
			t.Fatalf("version: code=%d out=%q err=%q", code, out, errOut)
		}
	})

	t.Run("run program", func(t *testing.T) {
		path := write("halo.idn", `cetak("halo dari IDN")`)
		code, out, errOut := runBinary(t, bin, "", "run", path)
		if code != 0 || out != "halo dari IDN\n" || errOut != "" {
			t.Fatalf("code=%d out=%q err=%q", code, out, errOut)
		}
	})

	t.Run("eval", func(t *testing.T) {
		code, out, errOut := runBinary(t, bin, "", "eval", "6 * 7")
		if code != 0 || out != "42\n" || errOut != "" {
			t.Fatalf("code=%d out=%q err=%q", code, out, errOut)
		}
	})

	t.Run("missing file", func(t *testing.T) {
		path := filepath.Join(dir, "tidak_ada.idn")
		code, out, errOut := runBinary(t, bin, "", "run", path)
		if code == 0 || out != "" || !strings.Contains(errOut, "tidak dapat membaca berkas") {
			t.Fatalf("code=%d out=%q err=%q", code, out, errOut)
		}
	})

	t.Run("syntax error", func(t *testing.T) {
		path := write("salah.idn", "var x = (1")
		code, out, errOut := runBinary(t, bin, "", "run", path)
		if code == 0 || out != "" || !strings.Contains(errOut, "Kesalahan Sintaks pada") || !strings.Contains(errOut, path) {
			t.Fatalf("code=%d out=%q err=%q", code, out, errOut)
		}
	})

	t.Run("runtime error", func(t *testing.T) {
		path := write("runtime.idn", "fungsi f() { kembalikan 1 / 0 }\nf()")
		code, out, errOut := runBinary(t, bin, "", "run", path)
		if code == 0 || out != "" {
			t.Fatalf("code=%d out=%q", code, out)
		}
		for _, part := range []string{"Kesalahan Runtime pada", "pembagian dengan nol", "Jejak pemanggilan:", "di fungsi f"} {
			if !strings.Contains(errOut, part) {
				t.Fatalf("missing %q in %q", part, errOut)
			}
		}
	})

	t.Run("repl", func(t *testing.T) {
		input := "fungsi ganda(x) {\n\tkembalikan x * 2\n}\nganda(21)\nkeluar\n"
		code, out, errOut := runBinary(t, bin, input, "repl")
		if code != 0 || errOut != "" {
			t.Fatalf("code=%d err=%q", code, errOut)
		}
		if !strings.Contains(out, "idn> ") || !strings.Contains(out, "42\n") {
			t.Fatalf("out=%q", out)
		}
	})

	t.Run("example with local module", func(t *testing.T) {
		path := filepath.Join("..", "..", "examples", "modul", "main.idn")
		code, out, errOut := runBinary(t, bin, "", "run", path)
		want := "Halo, IDN!\nKuadrat 7: 49\nVersi modul: 1.0\n"
		if code != 0 || out != want || errOut != "" {
			t.Fatalf("code=%d out=%q err=%q", code, out, errOut)
		}
	})

	t.Run("vm", func(t *testing.T) {
		path := write("vm.idn", "cetak(2 + 3)\n")
		code, out, errOut := runBinary(t, bin, "", "vm", path)
		if code != 0 || out != "5\n" || errOut != "" {
			t.Fatalf("code=%d out=%q err=%q", code, out, errOut)
		}
	})

	t.Run("fmt", func(t *testing.T) {
		path := write("format.idn", "var x=1;cetak(x)\n")
		code, out, errOut := runBinary(t, bin, "", "fmt", "--check", path)
		if code != 1 || !strings.Contains(out, path) || errOut != "" {
			t.Fatalf("check: code=%d out=%q err=%q", code, out, errOut)
		}
		code, out, errOut = runBinary(t, bin, "", "fmt", path)
		if code != 0 || out != "" || errOut != "" {
			t.Fatalf("fmt: code=%d out=%q err=%q", code, out, errOut)
		}
		code, out, errOut = runBinary(t, bin, "", "fmt", "--check", path)
		if code != 0 || out != "" || errOut != "" {
			t.Fatalf("check ulang: code=%d out=%q err=%q", code, out, errOut)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if string(data) != "var x = 1\ncetak(x)\n" {
			t.Fatalf("hasil fmt = %q", data)
		}
	})

	t.Run("debug", func(t *testing.T) {
		path := write("debug.idn", "var x = 1\ncetak(x)\n")
		code, out, errOut := runBinary(t, bin, "lanjut\n", "debug", path)
		if code != 0 || errOut != "" {
			t.Fatalf("code=%d err=%q", code, errOut)
		}
		for _, part := range []string{"Berhenti di", "1\n", "Program selesai."} {
			if !strings.Contains(out, part) {
				t.Fatalf("debug output tidak memuat %q: %q", part, out)
			}
		}
	})

	t.Run("lsp", func(t *testing.T) {
		input := lspFrame(`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}`) +
			lspFrame(`{"jsonrpc":"2.0","id":2,"method":"shutdown"}`) +
			lspFrame(`{"jsonrpc":"2.0","method":"exit"}`)
		code, out, errOut := runBinary(t, bin, input, "lsp")
		if code != 0 || errOut != "" {
			t.Fatalf("code=%d err=%q", code, errOut)
		}
		for _, part := range []string{"Content-Length:", "serverInfo", `"version":"` + version.Version + `"`} {
			if !strings.Contains(out, part) {
				t.Fatalf("lsp output tidak memuat %q: %q", part, out)
			}
		}
	})

	t.Run("paket", func(t *testing.T) {
		project := t.TempDir()
		writeFile := func(relative, content string) {
			path := filepath.Join(project, relative)
			if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		writeFile("deps/bantu/idn.toml", "[paket]\nnama = \"bantu\"\nversi = \"1.0.0\"\nutama = \"index.idn\"\n")
		writeFile("deps/bantu/index.idn", "fungsi sapa() { kembalikan \"hai e2e\" }\n")
		writeFile("main.idn", "impor \"bantu\"\ncetak(bantu.sapa())\n")
		for _, args := range [][]string{
			{"paket", "init"},
			{"paket", "tambah", "bantu", "path:deps/bantu", "1.0.0"},
			{"paket", "pasang"},
		} {
			code, _, errOut := runBinaryInDir(t, bin, project, "", args...)
			if code != 0 || errOut != "" {
				t.Fatalf("%v: code=%d err=%q", args, code, errOut)
			}
		}
		code, out, errOut := runBinaryInDir(t, bin, project, "", "run", "main.idn")
		if code != 0 || out != "hai e2e\n" || errOut != "" {
			t.Fatalf("run paket: code=%d out=%q err=%q", code, out, errOut)
		}
	})

	t.Run("migrasi", func(t *testing.T) {
		project := t.TempDir()
		writeFile := func(relative, content string) {
			path := filepath.Join(project, relative)
			if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		writeFile("main.idn", "cetak(\"migrasi\")\n")
		code, out, errOut := runBinaryInDir(t, bin, project, "", "migrasi", "--check", ".")
		if code != 0 || errOut != "" || !strings.Contains(out, "kompatibel: ") ||
			!strings.Contains(out, "mode --check") {
			t.Fatalf("check: code=%d out=%q err=%q", code, out, errOut)
		}
		code, out, errOut = runBinaryInDir(t, bin, project, "", "migrasi", ".")
		if code != 0 || errOut != "" || !strings.Contains(out, "0 diubah") {
			t.Fatalf("migrasi: code=%d out=%q err=%q", code, out, errOut)
		}
	})

	t.Run("import cycle", func(t *testing.T) {
		cycleDir := t.TempDir()
		for name, content := range map[string]string{
			"a.idn": "impor \"./b\"\n",
			"b.idn": "impor \"./a\"\n",
		} {
			if err := os.WriteFile(filepath.Join(cycleDir, name), []byte(content), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		code, out, errOut := runBinaryInDir(t, bin, cycleDir, "", "run", "a.idn")
		if code == 0 || out != "" || !strings.Contains(errOut, "impor melingkar") {
			t.Fatalf("code=%d out=%q err=%q", code, out, errOut)
		}
	})

	t.Run("package error", func(t *testing.T) {
		project := t.TempDir()
		if err := os.WriteFile(filepath.Join(project, "idn.toml"), []byte("[paket]\nnama = \"x\"\nrusak\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		code, out, errOut := runBinaryInDir(t, bin, project, "", "paket", "pasang")
		if code == 0 || out != "" || !strings.Contains(errOut, "gagal memasang dependensi") {
			t.Fatalf("code=%d out=%q err=%q", code, out, errOut)
		}
	})

	t.Run("input EOF", func(t *testing.T) {
		path := write("eof.idn", "var x = masukan()\ncetak(tipe(x))\n")
		code, out, errOut := runBinary(t, bin, "", "run", path)
		if code != 0 || out != "kosong\n" || errOut != "" {
			t.Fatalf("code=%d out=%q err=%q", code, out, errOut)
		}
	})
}
