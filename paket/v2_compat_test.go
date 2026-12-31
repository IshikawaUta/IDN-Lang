package paket

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestV2PackageSchemaV1AndCacheRebuild(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, ManifestName), `[paket]
nama = "aplikasi"
versi = "0.1.0"
deskripsi = "Proyek v1"
utama = "main.idn"

[dependensi]
bantu = { path = "deps/bantu", versi = "1.0.0" }
`)
	writeFile(t, filepath.Join(root, "main.idn"), "impor \"bantu\"\ncetak(bantu.sapa())\n")
	writeFile(t, filepath.Join(root, "deps", "bantu", ManifestName), `[paket]
nama = "bantu"
versi = "1.0.0"
utama = "index.idn"
`)
	writeFile(t, filepath.Join(root, "deps", "bantu", "index.idn"), "fungsi sapa() { kembalikan \"hai\" }\n")

	manifest, err := LoadManifest(root)
	if err != nil {
		t.Fatal(err)
	}
	if manifest.Nama != "aplikasi" || manifest.Versi != "0.1.0" || len(manifest.Dependensi) != 1 {
		t.Fatalf("manifest v1 tidak terbaca: %#v", manifest)
	}

	lock, err := Install(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(lock.Entries) != 1 || lock.Entries[0].Name != "bantu" {
		t.Fatalf("lock tidak sesuai: %#v", lock)
	}
	modules, err := ModulePaths(root)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(filepath.ToSlash(modules["bantu"]), "/.idn/paket/bantu/index.idn") {
		t.Fatalf("module path tidak sesuai: %q", modules["bantu"])
	}

	if err := os.RemoveAll(filepath.Join(root, CacheDir)); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, CacheDir)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("cache tidak terhapus: %v", err)
	}

	lock2, err := Install(root)
	if err != nil {
		t.Fatalf("install ulang setelah cache dibangun ulang gagal: %v", err)
	}
	if len(lock2.Entries) != 1 || lock2.Entries[0].Name != "bantu" {
		t.Fatalf("lock setelah rebuild tidak sesuai: %#v", lock2)
	}
	modules2, err := ModulePaths(root)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(filepath.ToSlash(modules2["bantu"]), "/.idn/paket/bantu/index.idn") {
		t.Fatalf("module path setelah rebuild tidak sesuai: %q", modules2["bantu"])
	}
}
