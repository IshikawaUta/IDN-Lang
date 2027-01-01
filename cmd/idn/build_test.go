package main

import (
	"os"
	"path/filepath"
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
