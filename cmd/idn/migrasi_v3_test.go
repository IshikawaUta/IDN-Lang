package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCLIMigrasiV3Warnings(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "lama.idn")
	source := `var x = 5.5 % 2
var t = tipe(1) == "angka"
var y = ke_angka(4)
`
	if err := os.WriteFile(path, []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out, errOut := runCLITest(t, []string{"migrasi", "--check", dir}, "", false, false)
	if code != 0 || errOut != "" {
		t.Fatalf("migrasi v3: code=%d out=%q err=%q", code, out, errOut)
	}
	for _, want := range []string{"potensi v3:", "operator '%'", "tipe literal integer", "ke_angka"} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %q in %q", want, out)
		}
	}
	after, err := os.ReadFile(path)
	if err != nil || string(after) != source {
		t.Fatalf("--check mengubah berkas: %q", after)
	}
}
