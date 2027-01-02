package paket

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func registryArchive(t *testing.T) []byte {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	add := func(name, content string) {
		data := []byte(content)
		if err := tw.WriteHeader(&tar.Header{Name: name, Mode: 0o644, Size: int64(len(data)), Typeflag: tar.TypeReg}); err != nil {
			t.Fatal(err)
		}
		if _, err := tw.Write(data); err != nil {
			t.Fatal(err)
		}
	}
	add("idn.toml", "[paket]\nnama = \"bantu\"\nversi = \"1.0.0\"\nutama = \"index.idn\"\n")
	add("index.idn", "fungsi sapa() { kembalikan \"hai\" }\n")
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestHTTPRegistryChecksum(t *testing.T) {
	archive := registryArchive(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(archive)
	}))
	defer server.Close()
	sum := sha256.Sum256(archive)
	checksum := hex.EncodeToString(sum[:])
	dir := t.TempDir()
	if err := Init(dir); err != nil {
		t.Fatal(err)
	}
	if err := AddChecksum(dir, "bantu", server.URL+"/bantu.tar.gz", "1.0.0", checksum); err != nil {
		t.Fatal(err)
	}
	lock, err := InstallWithOptions(dir, InstallOptions{AllowHTTP: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(lock.Entries) != 1 || lock.Entries[0].Checksum != checksum || lock.Entries[0].Revision != checksum {
		t.Fatalf("lock: %#v", lock.Entries)
	}
	modules, err := ModulePaths(dir)
	if err != nil || modules["bantu"] == "" {
		t.Fatalf("modules: %v %v", modules, err)
	}
	if _, err := os.Stat(modules["bantu"]); err != nil {
		t.Fatal(err)
	}
	if err := AddChecksum(dir, "salah", server.URL+"/x.tar.gz", "", "0000000000000000000000000000000000000000000000000000000000000000"); err != nil {
		t.Fatal(err)
	}
	if _, err := InstallWithOptions(dir, InstallOptions{AllowHTTP: true}); err == nil {
		t.Fatal("checksum salah seharusnya gagal")
	}
}
