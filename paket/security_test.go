package paket

import (
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestInstallURLRequiresChecksum(t *testing.T) {
	archive := registryArchive(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(archive)
	}))
	defer server.Close()
	dir := t.TempDir()
	if err := Init(dir); err != nil {
		t.Fatal(err)
	}
	if err := AddChecksum(dir, "bantu", server.URL+"/bantu.tar.gz", "1.0.0", ""); err != nil {
		t.Fatal(err)
	}
	_, err := InstallWithOptions(dir, InstallOptions{AllowHTTP: true})
	if err == nil || !strings.Contains(err.Error(), "wajib memiliki checksum sha256") || !strings.Contains(err.Error(), "idn paket tambah") {
		t.Fatalf("got %v", err)
	}
	if err := AddChecksum(dir, "bantu", server.URL+"/bantu.tar.gz", "1.0.0", "abc"); err == nil {
		t.Fatal("checksum invalid seharusnya ditolak saat tambah")
	}
}

func TestInstallHTTPRejectedUnlessAllowed(t *testing.T) {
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
	_, err := Install(dir)
	if err == nil || !strings.Contains(err.Error(), "URL http:// ditolak") {
		t.Fatalf("got %v", err)
	}
	if _, err := InstallWithOptions(dir, InstallOptions{AllowHTTP: true}); err != nil {
		t.Fatalf("allow http: %v", err)
	}
}

func TestPackageHTTPClientRedirect(t *testing.T) {
	httpReq, err := http.NewRequest(http.MethodGet, "http://example.invalid/file", nil)
	if err != nil {
		t.Fatal(err)
	}
	client := newPackageHTTPClient(false)
	if err := client.CheckRedirect(httpReq, nil); err == nil || !strings.Contains(err.Error(), "pengalihan ke http:// ditolak") {
		t.Fatalf("got %v", err)
	}
	if err := newPackageHTTPClient(true).CheckRedirect(httpReq, nil); err != nil {
		t.Fatalf("allow http redirect: %v", err)
	}
	httpsReq, err := http.NewRequest(http.MethodGet, "https://example.invalid/file", nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := client.CheckRedirect(httpsReq, nil); err != nil {
		t.Fatalf("https redirect: %v", err)
	}
	if err := client.CheckRedirect(httpsReq, make([]*http.Request, 10)); err == nil {
		t.Fatal("terlalu banyak pengalihan seharusnya ditolak")
	}
	if _, err := installHTTP("http://example.invalid/file", strings.Repeat("a", 64), t.TempDir(), false); err == nil || !strings.Contains(err.Error(), "URL http:// ditolak") {
		t.Fatalf("got %v", err)
	}
	badURL := url.URL{Scheme: "ftp", Host: "example.invalid"}
	if _, err := installHTTP(badURL.String(), strings.Repeat("a", 64), t.TempDir(), true); err == nil || !strings.Contains(err.Error(), "skema URL tidak didukung") {
		t.Fatalf("got %v", err)
	}
}

func TestInstallChecksumMismatchMessage(t *testing.T) {
	archive := registryArchive(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(archive)
	}))
	defer server.Close()
	dir := t.TempDir()
	if err := Init(dir); err != nil {
		t.Fatal(err)
	}
	wrong := strings.Repeat("0", 64)
	if err := AddChecksum(dir, "bantu", server.URL+"/bantu.tar.gz", "1.0.0", wrong); err != nil {
		t.Fatal(err)
	}
	_, err := InstallWithOptions(dir, InstallOptions{AllowHTTP: true})
	if err == nil || !strings.Contains(err.Error(), "checksum tidak cocok") || !strings.Contains(err.Error(), "--sha256") {
		t.Fatalf("got %v", err)
	}
}
