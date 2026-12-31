package paket

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestParseManifestAndSaveRoundTrip(t *testing.T) {
	input := `# manifest
[paket]
nama = "contoh"
versi = "1.2.3"
deskripsi = "paket contoh"
utama = "index.idn"

[dependensi]
bantu = { path = "deps/bantu", versi = "1.0.0" }
gitdep = "git:https://example.invalid/repo.git"
`
	manifest, err := ParseManifest([]byte(input))
	if err != nil {
		t.Fatal(err)
	}
	if manifest.Nama != "contoh" || manifest.Versi != "1.2.3" || manifest.Deskripsi != "paket contoh" || manifest.Utama != "index.idn" {
		t.Fatalf("unexpected manifest: %#v", manifest)
	}
	if manifest.Dependensi["bantu"].Source != "path:deps/bantu" || manifest.Dependensi["bantu"].Version != "1.0.0" {
		t.Fatalf("unexpected bantu dependency: %#v", manifest.Dependensi["bantu"])
	}
	if manifest.Dependensi["gitdep"].Source != "git:https://example.invalid/repo.git" {
		t.Fatalf("unexpected git dependency: %#v", manifest.Dependensi["gitdep"])
	}
	dir := t.TempDir()
	if err := SaveManifest(dir, manifest); err != nil {
		t.Fatal(err)
	}
	loaded, err := LoadManifest(dir)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Nama != manifest.Nama || loaded.Versi != manifest.Versi || len(loaded.Dependensi) != 2 {
		t.Fatalf("roundtrip mismatch: %#v", loaded)
	}
	if err := SaveManifest(dir, nil); err == nil {
		t.Fatal("expected nil manifest error")
	}
}

func TestParseManifestErrors(t *testing.T) {
	cases := map[string]string{
		"nama tanpa versi":        "[paket]\nnama = \"a\"\n",
		"versi tanpa nama":        "[paket]\nversi = \"1\"\n",
		"tabel tidak ditutup":     "[paket\nnama = \"a\"\n",
		"tabel tidak dikenal":     "[lain]\nnama = \"a\"\n",
		"baris tanpa sama":        "[paket]\nnama \"a\"\n",
		"key di luar tabel":       "nama = \"a\"\n",
		"nilai bukan teks":        "[paket]\nnama = 1\n",
		"key tidak dikenal":       "[paket]\nnama = \"a\"\nversi = \"1\"\nfoo = \"x\"\n",
		"dependensi tanpa sumber": "[paket]\nnama = \"a\"\nversi = \"1\"\n[dependensi]\nb = \"bukan:sumber\"\n",
		"inline tanpa penutup":    "[paket]\nnama = \"a\"\nversi = \"1\"\n[dependensi]\nb = { path = \"x\"\n",
		"nama paket tidak valid":  "[paket]\nnama = \"a\"\nversi = \"1\"\n[dependensi]\n/bad = \"path:x\"\n",
	}
	for name, input := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := ParseManifest([]byte(input)); err == nil {
				t.Fatalf("expected error for %q", input)
			}
		})
	}
}

func TestValidateName(t *testing.T) {
	for _, valid := range []string{"a", "_x", "paket-satu", "nama.paket", "A1"} {
		if err := ValidateName(valid); err != nil {
			t.Fatalf("ValidateName(%q) = %v", valid, err)
		}
	}
	for _, invalid := range []string{"", ".", "..", "/x", `a\b`, "1a", "a b"} {
		if err := ValidateName(invalid); err == nil {
			t.Fatalf("ValidateName(%q) should fail", invalid)
		}
	}
}

func TestInitAddListRemove(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "123-proyek")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := Init(dir); err != nil {
		t.Fatal(err)
	}
	if err := Init(dir); err == nil {
		t.Fatal("expected duplicate init error")
	}
	manifest, err := LoadManifest(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := ValidateName(manifest.Nama); err != nil {
		t.Fatalf("generated name %q invalid: %v", manifest.Nama, err)
	}
	if err := Add(dir, "zeta", "path:deps/zeta", "1.0.0"); err != nil {
		t.Fatal(err)
	}
	if err := Add(dir, "alpha", "git:https://example.invalid/alpha.git", ""); err != nil {
		t.Fatal(err)
	}
	if err := Add(dir, "bad", "ftp://x", ""); err == nil {
		t.Fatal("expected invalid source error")
	}
	dependencies, err := List(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(dependencies) != 2 || dependencies[0].Name != "alpha" || dependencies[1].Name != "zeta" {
		t.Fatalf("unexpected dependencies: %#v", dependencies)
	}
	if err := Remove(dir, "alpha"); err != nil {
		t.Fatal(err)
	}
	if err := Remove(dir, "alpha"); err == nil {
		t.Fatal("expected missing dependency error")
	}
	dependencies, err = List(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(dependencies) != 1 || dependencies[0].Name != "zeta" {
		t.Fatalf("unexpected remaining dependencies: %#v", dependencies)
	}
}

func TestInstallPathDependencyAndModulePaths(t *testing.T) {
	root := t.TempDir()
	if err := Init(root); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(root, "deps", "bantu", ManifestName), "[paket]\nnama = \"bantu\"\nversi = \"1.0.0\"\nutama = \"index.idn\"\n")
	writeFile(t, filepath.Join(root, "deps", "bantu", "index.idn"), "fungsi sapa() { kembalikan \"hai\" }\n")
	if err := Add(root, "bantu", "path:deps/bantu", "1.0.0"); err != nil {
		t.Fatal(err)
	}
	modules, err := ModulePaths(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(modules) != 0 {
		t.Fatalf("expected no installed modules before install: %#v", modules)
	}
	lock, err := Install(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(lock.Entries) != 1 {
		t.Fatalf("unexpected lock: %#v", lock)
	}
	entry := lock.Entries[0]
	if entry.Name != "bantu" || entry.Source != "path:deps/bantu" || entry.Version != "1.0.0" || entry.Revision == "" {
		t.Fatalf("unexpected lock entry: %#v", entry)
	}
	if entry.Path != filepath.ToSlash(filepath.Join(CacheDir, PackageDir, "bantu")) {
		t.Fatalf("unexpected cache path: %q", entry.Path)
	}
	modules, err = ModulePaths(root)
	if err != nil {
		t.Fatal(err)
	}
	entryFile := modules["bantu"]
	if !strings.HasSuffix(filepath.ToSlash(entryFile), "/.idn/paket/bantu/index.idn") {
		t.Fatalf("unexpected module entry: %q", entryFile)
	}
	if err := Remove(root, "bantu"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, CacheDir, PackageDir, "bantu")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("cache not removed: %v", err)
	}
}

func TestInstallTransitiveAndCycle(t *testing.T) {
	root := t.TempDir()
	if err := Init(root); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(root, "deps", "a", ManifestName), "[paket]\nnama = \"a\"\nversi = \"1.0.0\"\nutama = \"a.idn\"\n\n[dependensi]\nb = { path = \"deps/b\" }\n")
	writeFile(t, filepath.Join(root, "deps", "a", "a.idn"), `impor "b"`+"\n")
	writeFile(t, filepath.Join(root, "deps", "b", ManifestName), "[paket]\nnama = \"b\"\nversi = \"1.0.0\"\nutama = \"b.idn\"\n")
	writeFile(t, filepath.Join(root, "deps", "b", "b.idn"), "var x = 1\n")
	if err := Add(root, "a", "path:deps/a", ""); err != nil {
		t.Fatal(err)
	}
	lock, err := Install(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(lock.Entries) != 2 || lock.Entries[0].Name != "a" || lock.Entries[1].Name != "b" {
		t.Fatalf("unexpected transitive lock: %#v", lock)
	}
	if len(lock.Entries[0].Depends) != 1 || lock.Entries[0].Depends[0] != "b" {
		t.Fatalf("unexpected depends: %#v", lock.Entries[0])
	}

	cycleRoot := t.TempDir()
	if err := Init(cycleRoot); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(cycleRoot, "deps", "x", ManifestName), "[paket]\nnama = \"x\"\nversi = \"1.0.0\"\n[dependensi]\ny = { path = \"deps/y\" }\n")
	writeFile(t, filepath.Join(cycleRoot, "deps", "y", ManifestName), "[paket]\nnama = \"y\"\nversi = \"1.0.0\"\n[dependensi]\nx = { path = \"deps/x\" }\n")
	if err := Add(cycleRoot, "x", "path:deps/x", ""); err != nil {
		t.Fatal(err)
	}
	if _, err := Install(cycleRoot); err == nil || !strings.Contains(err.Error(), "siklus dependensi") {
		t.Fatalf("expected cycle error, got %v", err)
	}
}

func TestInstallGitDependency(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git tidak tersedia")
	}
	repo := t.TempDir()
	writeFile(t, filepath.Join(repo, ManifestName), "[paket]\nnama = \"gitpkg\"\nversi = \"1.0.0\"\nutama = \"index.idn\"\n")
	writeFile(t, filepath.Join(repo, "index.idn"), "var x = 1\n")
	runGit(t, repo, "init", "--quiet")
	runGit(t, repo, "config", "user.email", "test@example.invalid")
	runGit(t, repo, "config", "user.name", "Test")
	runGit(t, repo, "add", ".")
	runGit(t, repo, "commit", "--quiet", "-m", "awal")

	root := t.TempDir()
	if err := Init(root); err != nil {
		t.Fatal(err)
	}
	if err := Add(root, "gitpkg", "git:"+repo, ""); err != nil {
		t.Fatal(err)
	}
	lock, err := Install(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(lock.Entries) != 1 || lock.Entries[0].Revision == "" {
		t.Fatalf("unexpected git lock: %#v", lock)
	}
}

func runGit(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, output)
	}
}

func TestLockErrorsAndProjectPackages(t *testing.T) {
	dir := t.TempDir()
	if err := SaveLock(dir, nil); err == nil {
		t.Fatal("expected nil lock error")
	}
	if err := os.WriteFile(filepath.Join(dir, LockName), []byte("rusak\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadLock(dir); err == nil {
		t.Fatal("expected malformed lock error")
	}
	if _, err := ModulePaths(dir); err == nil {
		t.Fatal("expected invalid lock error in ModulePaths")
	}
}

func TestCopyTreeRejectsSymlink(t *testing.T) {
	source := t.TempDir()
	target := t.TempDir()
	if err := os.Symlink(filepath.Join(source, "tidak_ada"), filepath.Join(source, "tautan")); err != nil {
		t.Skip("symlink tidak tersedia")
	}
	if _, err := copyTree(source, target); err == nil || !strings.Contains(err.Error(), "symlink") {
		t.Fatalf("expected symlink error, got %v", err)
	}
}
