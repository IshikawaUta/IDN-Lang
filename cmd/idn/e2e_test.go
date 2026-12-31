package main

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/IshikawaUta/IDN-Lang/version"
)

func buildCLIBinary(t *testing.T) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "idn")
	cmd := exec.Command("go", "build", "-o", bin, ".")
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("go build gagal: %v\n%s", err, output)
	}
	return bin
}

func runBinary(t *testing.T, bin, stdin string, args ...string) (int, string, string) {
	t.Helper()
	cmd := exec.Command(bin, args...)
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
}
