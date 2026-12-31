package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func copyFixtureDir(t *testing.T, source, target string) {
	t.Helper()
	err := filepath.Walk(source, func(path string, info os.FileInfo, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		relative, err := filepath.Rel(source, path)
		if err != nil {
			return err
		}
		destination := filepath.Join(target, relative)
		if info.IsDir() {
			return os.MkdirAll(destination, 0o755)
		}
		data, err := os.ReadFile(path) //nolint:gosec // fixture test
		if err != nil {
			return err
		}
		return os.WriteFile(destination, data, 0o644) //nolint:gosec // fixture test
	})
	if err != nil {
		t.Fatal(err)
	}
}

func snapshotFixture(t *testing.T, root string) map[string]string {
	t.Helper()
	files := map[string]string{}
	err := filepath.Walk(root, func(path string, info os.FileInfo, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if info.IsDir() {
			return nil
		}
		relative, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		data, err := os.ReadFile(path) //nolint:gosec // fixture test
		if err != nil {
			return err
		}
		files[filepath.ToSlash(relative)] = string(data)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return files
}

func TestV1FixturesMigrasiAndRuntime(t *testing.T) {
	dir := t.TempDir()
	copyFixtureDir(t, filepath.Join("testdata", "v1"), dir)
	before := snapshotFixture(t, dir)

	code, out, errOut := runCLITest(t, []string{"run", filepath.Join(dir, "program.idn")}, "", false, false)
	if code != 0 || out != "v1 6\n" || errOut != "" {
		t.Fatalf("program v1: code=%d out=%q err=%q", code, out, errOut)
	}
	code, out, errOut = runCLITest(t, []string{"run", filepath.Join(dir, "modul", "main.idn")}, "", false, false)
	if code != 0 || out != "modul v1\n" || errOut != "" {
		t.Fatalf("modul v1: code=%d out=%q err=%q", code, out, errOut)
	}

	code, checkOut, errOut := runCLITest(t, []string{"migrasi", "--check", dir}, "", false, false)
	if code != 0 || errOut != "" || !strings.Contains(checkOut, "Selesai: 8 berkas") ||
		!strings.Contains(checkOut, "mode --check") {
		t.Fatalf("migrasi --check: code=%d out=%q err=%q", code, checkOut, errOut)
	}
	if after := snapshotFixture(t, dir); !equalSnapshots(before, after) {
		t.Fatalf("--check mengubah fixture")
	}

	code, firstOut, errOut := runCLITest(t, []string{"migrasi", dir}, "", false, false)
	if code != 0 || errOut != "" || !strings.Contains(firstOut, "Selesai: 8 berkas") ||
		!strings.Contains(firstOut, "0 diubah") {
		t.Fatalf("migrasi: code=%d out=%q err=%q", code, firstOut, errOut)
	}
	if after := snapshotFixture(t, dir); !equalSnapshots(before, after) {
		t.Fatalf("migrasi v2.0.0 mengubah fixture")
	}
	code, secondOut, errOut := runCLITest(t, []string{"migrasi", dir}, "", false, false)
	if code != 0 || errOut != "" || secondOut != firstOut {
		t.Fatalf("migrasi tidak idempoten: code=%d out=%q err=%q", code, secondOut, errOut)
	}

	paketDir := filepath.Join(dir, "paket")
	code, out, errOut = runPaketInDir(t, paketDir, "pasang")
	if code != 0 || out != "Terpasang 1 paket\n" || errOut != "" {
		t.Fatalf("pasang fixture: code=%d out=%q err=%q", code, out, errOut)
	}
	code, out, errOut = runCLITest(t, []string{"run", filepath.Join(paketDir, "main.idn")}, "", false, false)
	if code != 0 || out != "paket v1\n" || errOut != "" {
		t.Fatalf("program paket v1: code=%d out=%q err=%q", code, out, errOut)
	}

	firstLock, err := os.ReadFile(filepath.Join(paketDir, "idn.lock"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(filepath.Join(paketDir, ".idn")); err != nil {
		t.Fatal(err)
	}
	code, out, errOut = runPaketInDir(t, paketDir, "pasang")
	if code != 0 || out != "Terpasang 1 paket\n" || errOut != "" {
		t.Fatalf("pasang ulang fixture: code=%d out=%q err=%q", code, out, errOut)
	}
	secondLock, err := os.ReadFile(filepath.Join(paketDir, "idn.lock"))
	if err != nil {
		t.Fatal(err)
	}
	if string(firstLock) != string(secondLock) {
		t.Fatalf("lock berubah setelah rebuild cache:\n%s\n%s", firstLock, secondLock)
	}
	code, out, errOut = runCLITest(t, []string{"run", filepath.Join(paketDir, "main.idn")}, "", false, false)
	if code != 0 || out != "paket v1\n" || errOut != "" {
		t.Fatalf("program paket setelah rebuild: code=%d out=%q err=%q", code, out, errOut)
	}

	code, afterCacheOut, errOut := runCLITest(t, []string{"migrasi", "--check", dir}, "", false, false)
	if code != 0 || errOut != "" || afterCacheOut != checkOut {
		t.Fatalf("migrasi setelah cache: code=%d out=%q err=%q", code, afterCacheOut, errOut)
	}
}

func equalSnapshots(left, right map[string]string) bool {
	if len(left) != len(right) {
		return false
	}
	for path, content := range left {
		if right[path] != content {
			return false
		}
	}
	return true
}

func TestV1FixtureInvalidFailsBeforeMigration(t *testing.T) {
	dir := t.TempDir()
	copyFixtureDir(t, filepath.Join("testdata", "v1"), dir)
	badPath := filepath.Join(dir, "program.idn")
	badContent := "var x = (\n"
	if err := os.WriteFile(badPath, []byte(badContent), 0o644); err != nil { //nolint:gosec // fixture test
		t.Fatal(err)
	}
	code, out, errOut := runCLITest(t, []string{"migrasi", "--check", dir}, "", false, false)
	if code == 0 || strings.Contains(out, badPath) || !strings.Contains(errOut, "Kesalahan migrasi pada") ||
		!strings.Contains(errOut, badPath) || !strings.Contains(errOut, "Kesalahan Sintaks") {
		t.Fatalf("migrasi fixture invalid: code=%d out=%q err=%q", code, out, errOut)
	}
	data, err := os.ReadFile(badPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != badContent {
		t.Fatalf("berkas invalid berubah: %q", data)
	}
}
