package paket

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRegistryValidationAndHTTPError(t *testing.T) {
	dir := t.TempDir()
	if err := Init(dir); err != nil {
		t.Fatal(err)
	}
	if err := AddChecksum(dir, "a", "http://x", "", "zz"); err == nil {
		t.Fatal("checksum tidak valid harus error")
	}
	if err := AddChecksum(dir, "b", "ftp://x", "", ""); err == nil {
		t.Fatal("sumber tidak dikenal harus error")
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()
	if err := AddChecksum(dir, "c", server.URL+"/x.tar.gz", "", ""); err != nil {
		t.Fatal(err)
	}
	if _, err := Install(dir); err == nil {
		t.Fatal("HTTP 404 harus error")
	}
}
