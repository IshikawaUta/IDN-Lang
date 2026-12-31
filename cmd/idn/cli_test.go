package main

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/IshikawaUta/IDN-Lang/version"
)

func runCLITest(t *testing.T, args []string, input string, tty bool, noColor bool) (int, string, string) {
	t.Helper()
	var out, errOut bytes.Buffer
	lookup := func(name string) (string, bool) {
		if name == "NO_COLOR" && noColor {
			return "", true
		}
		return "", false
	}
	ttyFn := func(io.Writer) bool { return tty }
	code := runCLI(args, strings.NewReader(input), &out, &errOut, lookup, ttyFn)
	return code, out.String(), errOut.String()
}

func writeTestFile(t *testing.T, dir, name, content string) string {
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

func TestCLIVersion(t *testing.T) {
	want := "IDN v" + version.Version + "\n"
	code, out, errOut := runCLITest(t, []string{"version"}, "", false, false)
	if code != 0 || out != want || errOut != "" {
		t.Fatalf("code=%d out=%q want=%q err=%q", code, out, want, errOut)
	}
}

func TestCLIHelpAndUnknownCommand(t *testing.T) {
	code, out, errOut := runCLITest(t, []string{"help"}, "", false, false)
	if code != 0 || !strings.Contains(out, "Penggunaan: idn") || errOut != "" {
		t.Fatalf("help: code=%d out=%q err=%q", code, out, errOut)
	}
	code, out, errOut = runCLITest(t, []string{"tidak_ada"}, "", false, false)
	if code == 0 || out != "" || !strings.Contains(errOut, "Perintah tidak dikenal") {
		t.Fatalf("unknown: code=%d out=%q err=%q", code, out, errOut)
	}
	code, _, errOut = runCLITest(t, nil, "", false, false)
	if code == 0 || !strings.Contains(errOut, "Penggunaan: idn") {
		t.Fatalf("no args: code=%d err=%q", code, errOut)
	}
}

func TestCLIRunProgram(t *testing.T) {
	dir := t.TempDir()
	path := writeTestFile(t, dir, "main.idn", `cetak("halo", "dunia")`)
	code, out, errOut := runCLITest(t, []string{"run", path}, "", false, false)
	if code != 0 || out != "halo dunia\n" || errOut != "" {
		t.Fatalf("code=%d out=%q err=%q", code, out, errOut)
	}
}

func TestCLIRunMissingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tidak_ada.idn")
	code, out, errOut := runCLITest(t, []string{"run", path}, "", false, false)
	if code == 0 || out != "" || !strings.Contains(errOut, "tidak dapat membaca berkas") || !strings.Contains(errOut, path) {
		t.Fatalf("code=%d out=%q err=%q", code, out, errOut)
	}
}

func TestCLIRunSyntaxError(t *testing.T) {
	dir := t.TempDir()
	path := writeTestFile(t, dir, "rusak.idn", "var x = (1")
	code, out, errOut := runCLITest(t, []string{"run", path}, "", false, false)
	if code == 0 || out != "" {
		t.Fatalf("code=%d out=%q", code, out)
	}
	if !strings.Contains(errOut, "Kesalahan Sintaks pada") || !strings.Contains(errOut, path) ||
		!strings.Contains(errOut, "diharapkan ')'") {
		t.Fatalf("err=%q", errOut)
	}
}

func TestCLIRunRuntimeError(t *testing.T) {
	dir := t.TempDir()
	path := writeTestFile(t, dir, "main.idn", `fungsi f() { kembalikan 1 / 0 }
f()`)
	code, out, errOut := runCLITest(t, []string{"run", path}, "", false, false)
	if code == 0 || out != "" {
		t.Fatalf("code=%d out=%q", code, out)
	}
	for _, part := range []string{"Kesalahan Runtime pada", "pembagian dengan nol", "Jejak pemanggilan:", "di fungsi f"} {
		if !strings.Contains(errOut, part) {
			t.Fatalf("missing %q in %q", part, errOut)
		}
	}
}

func TestCLIRunWrongArguments(t *testing.T) {
	code, _, errOut := runCLITest(t, []string{"run"}, "", false, false)
	if code == 0 || !strings.Contains(errOut, "Penggunaan: idn run") {
		t.Fatalf("code=%d err=%q", code, errOut)
	}
}

func TestCLIRunWithImportAndInput(t *testing.T) {
	dir := t.TempDir()
	writeTestFile(t, dir, "bantu.idn", `fungsi sapa(nama) { kembalikan "hai " + nama }`)
	path := writeTestFile(t, dir, "main.idn", `impor "./bantu"
cetak(bantu.sapa(masukan("Nama: ")))`)
	code, out, errOut := runCLITest(t, []string{"run", path}, "Budi\n", false, false)
	if code != 0 || out != "Nama: hai Budi\n" || errOut != "" {
		t.Fatalf("code=%d out=%q err=%q", code, out, errOut)
	}
}

func TestCLIEvalExpression(t *testing.T) {
	code, out, errOut := runCLITest(t, []string{"eval", "1 + 2 * 3"}, "", false, false)
	if code != 0 || out != "7\n" || errOut != "" {
		t.Fatalf("code=%d out=%q err=%q", code, out, errOut)
	}
}

func TestCLIEvalDeclarationNoOutput(t *testing.T) {
	code, out, errOut := runCLITest(t, []string{"eval", "var x = 1"}, "", false, false)
	if code != 0 || out != "" || errOut != "" {
		t.Fatalf("code=%d out=%q err=%q", code, out, errOut)
	}
	code, out, _ = runCLITest(t, []string{"eval", `cetak("halo")`}, "", false, false)
	if code != 0 || out != "halo\n" {
		t.Fatalf("cetak eval: code=%d out=%q", code, out)
	}
}

func TestCLIEvalErrors(t *testing.T) {
	code, out, errOut := runCLITest(t, []string{"eval", "1 / 0"}, "", false, false)
	if code == 0 || out != "" || !strings.Contains(errOut, "Kesalahan Runtime pada eval.idn") ||
		!strings.Contains(errOut, "pembagian dengan nol") {
		t.Fatalf("runtime: code=%d out=%q err=%q", code, out, errOut)
	}
	code, out, errOut = runCLITest(t, []string{"eval", "var x ="}, "", false, false)
	if code == 0 || out != "" || !strings.Contains(errOut, "Kesalahan Sintaks pada eval.idn") {
		t.Fatalf("syntax: code=%d out=%q err=%q", code, out, errOut)
	}
	code, _, errOut = runCLITest(t, []string{"eval"}, "", false, false)
	if code == 0 || !strings.Contains(errOut, "Penggunaan: idn eval") {
		t.Fatalf("usage: code=%d err=%q", code, errOut)
	}
}

func TestCLIRepSimpleAndExit(t *testing.T) {
	for _, exitCommand := range []string{"keluar", "exit", "quit"} {
		t.Run(exitCommand, func(t *testing.T) {
			code, out, errOut := runCLITest(t, []string{"repl"}, "1 + 2\n"+exitCommand+"\n", false, false)
			if code != 0 || errOut != "" {
				t.Fatalf("code=%d err=%q", code, errOut)
			}
			if !strings.Contains(out, "idn> ") || !strings.Contains(out, "3\n") {
				t.Fatalf("out=%q", out)
			}
		})
	}
}

func TestCLIRepMultiline(t *testing.T) {
	input := "fungsi tambah(a, b) {\n\tkembalikan a + b\n}\ntambah(2, 3)\nkeluar\n"
	code, out, errOut := runCLITest(t, []string{"repl"}, input, false, false)
	if code != 0 || errOut != "" {
		t.Fatalf("code=%d err=%q", code, errOut)
	}
	if !strings.Contains(out, "...> ") || !strings.Contains(out, "5\n") {
		t.Fatalf("out=%q", out)
	}
}

func TestCLIRepErrorsContinue(t *testing.T) {
	code, out, errOut := runCLITest(t, []string{"repl"}, "1 / 0\n2 + 2\nkeluar\n", false, false)
	if code != 0 {
		t.Fatalf("code=%d", code)
	}
	if !strings.Contains(errOut, "pembagian dengan nol") || !strings.Contains(errOut, "Jejak pemanggilan:") {
		t.Fatalf("err=%q", errOut)
	}
	if !strings.Contains(out, "4\n") {
		t.Fatalf("out=%q", out)
	}

	code, out, errOut = runCLITest(t, []string{"repl"}, "var x = )\n1 + 1\nkeluar\n", false, false)
	if code != 0 || !strings.Contains(errOut, "Kesalahan Sintaks") || !strings.Contains(out, "2\n") {
		t.Fatalf("syntax continue: code=%d out=%q err=%q", code, out, errOut)
	}
}

func TestCLIRepHistoryAndReplay(t *testing.T) {
	input := "1 + 1\nriwayat\nulang 1\nulang 99\nkeluar\n"
	code, out, errOut := runCLITest(t, []string{"repl"}, input, false, false)
	if code != 0 {
		t.Fatalf("code=%d err=%q", code, errOut)
	}
	if !strings.Contains(out, "1. 1 + 1") {
		t.Fatalf("history missing: %q", out)
	}
	if strings.Count(out, "2\n") < 2 {
		t.Fatalf("replay result missing: %q", out)
	}
	if !strings.Contains(errOut, "riwayat '99' tidak ditemukan") {
		t.Fatalf("missing replay error: %q", errOut)
	}
}

func TestCLIRepVariablePersistence(t *testing.T) {
	input := "var d = [3, 1, 2]\nurutkan(d)\nd\nkeluar\n"
	code, out, errOut := runCLITest(t, []string{"repl"}, input, false, false)
	if code != 0 || errOut != "" {
		t.Fatalf("code=%d err=%q", code, errOut)
	}
	if strings.Count(out, "[1, 2, 3]") < 2 {
		t.Fatalf("persistence failed: %q", out)
	}
}

func TestCLIRepEOF(t *testing.T) {
	code, out, errOut := runCLITest(t, []string{"repl"}, "", false, false)
	if code != 0 || errOut != "" || !strings.Contains(out, "idn> ") {
		t.Fatalf("empty EOF: code=%d out=%q err=%q", code, out, errOut)
	}
	code, out, errOut = runCLITest(t, []string{"repl"}, "1 + 1", false, false)
	if code != 0 || errOut != "" || !strings.Contains(out, "2\n") {
		t.Fatalf("non-newline EOF: code=%d out=%q err=%q", code, out, errOut)
	}
	code, _, errOut = runCLITest(t, []string{"repl"}, "fungsi f() {", false, false)
	if code != 0 || !strings.Contains(errOut, "Kesalahan Sintaks") {
		t.Fatalf("incomplete EOF: code=%d err=%q", code, errOut)
	}
}

func TestCLIColors(t *testing.T) {
	code, out, errOut := runCLITest(t, []string{"eval", "1 + 2"}, "", true, false)
	if code != 0 || errOut != "" || !strings.Contains(out, "\x1b[32m3\x1b[0m") {
		t.Fatalf("green result: code=%d out=%q err=%q", code, out, errOut)
	}
	code, out, errOut = runCLITest(t, []string{"eval", "1 / 0"}, "", true, false)
	if code == 0 || out != "" || !strings.Contains(errOut, "\x1b[31m") || !strings.Contains(errOut, "\x1b[0m") {
		t.Fatalf("red error: code=%d out=%q err=%q", code, out, errOut)
	}
	code, out, errOut = runCLITest(t, []string{"eval", "1 + 2"}, "", true, true)
	if code != 0 || out != "3\n" || errOut != "" {
		t.Fatalf("NO_COLOR result: code=%d out=%q err=%q", code, out, errOut)
	}
	code, out, errOut = runCLITest(t, []string{"eval", "1 / 0"}, "", true, true)
	if code == 0 || out != "" || strings.Contains(errOut, "\x1b[") {
		t.Fatalf("NO_COLOR error: code=%d out=%q err=%q", code, out, errOut)
	}
	code, out, errOut = runCLITest(t, []string{"eval", "1 + 2"}, "", false, false)
	if code != 0 || strings.Contains(out, "\x1b[") || out != "3\n" {
		t.Fatalf("non-TTY result: code=%d out=%q err=%q", code, out, errOut)
	}
}

func TestCLIRepColors(t *testing.T) {
	code, out, errOut := runCLITest(t, []string{"repl"}, "1 + 2\nkeluar\n", true, false)
	if code != 0 || !strings.Contains(out, "\x1b[32m3\x1b[0m") || errOut != "" {
		t.Fatalf("code=%d out=%q err=%q", code, out, errOut)
	}
	code, _, errOut = runCLITest(t, []string{"repl"}, "1 / 0\nkeluar\n", true, false)
	if code != 0 || !strings.Contains(errOut, "\x1b[31m") {
		t.Fatalf("code=%d err=%q", code, errOut)
	}
	code, out, errOut = runCLITest(t, []string{"repl"}, "1 + 2\n1 / 0\nkeluar\n", true, true)
	if code != 0 || strings.Contains(out, "\x1b[") || strings.Contains(errOut, "\x1b[") {
		t.Fatalf("NO_COLOR: code=%d out=%q err=%q", code, out, errOut)
	}
}
