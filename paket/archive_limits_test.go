package paket

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func buildArchive(t *testing.T, files map[string]int) []byte {
	t.Helper()
	var buffer bytes.Buffer
	gz := gzip.NewWriter(&buffer)
	writer := tar.NewWriter(gz)
	for name, size := range files {
		header := &tar.Header{Name: name, Mode: 0o644, Size: int64(size)}
		if err := writer.WriteHeader(header); err != nil {
			t.Fatal(err)
		}
		if _, err := writer.Write(bytes.Repeat([]byte("a"), size)); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	return buffer.Bytes()
}

func archiveServer(t *testing.T, data []byte) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(data)
	}))
	t.Cleanup(server.Close)
	return server
}

func TestInstallHTTPExtractLimits(t *testing.T) {
	oldFile, oldTotal, oldFiles, oldArchive := maxExtractFileSize, maxExtractTotal, maxExtractFiles, maxArchiveSize
	defer func() {
		maxExtractFileSize, maxExtractTotal, maxExtractFiles, maxArchiveSize = oldFile, oldTotal, oldFiles, oldArchive
	}()
	maxExtractFileSize = 16
	maxExtractTotal = 32
	maxExtractFiles = 3
	maxArchiveSize = 1024 * 1024

	cases := []struct {
		name    string
		files   map[string]int
		wantErr string
	}{
		{name: "file tepat batas", files: map[string]int{"a.idn": 16}},
		{name: "file di atas batas", files: map[string]int{"a.idn": 17}, wantErr: "berkas dalam arsip terlalu besar"},
		{name: "total tepat batas", files: map[string]int{"a.idn": 16, "b.idn": 16}},
		{name: "total di atas batas", files: map[string]int{"a.idn": 16, "b.idn": 16, "c.idn": 1}, wantErr: "total ukuran ekstraksi arsip terlalu besar"},
		{name: "jumlah berkas tepat batas", files: map[string]int{"a.idn": 1, "b.idn": 1, "c.idn": 1}},
		{name: "jumlah berkas di atas batas", files: map[string]int{"a.idn": 1, "b.idn": 1, "c.idn": 1, "d.idn": 1}, wantErr: "terlalu banyak berkas"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			data := buildArchive(t, tc.files)
			sum := sha256.Sum256(data)
			server := archiveServer(t, data)
			_, err := installHTTP(server.URL, hex.EncodeToString(sum[:]), t.TempDir(), true)
			if tc.wantErr == "" {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("got %v, want %q", err, tc.wantErr)
			}
		})
	}
}

func TestInstallHTTPArchiveSizeLimit(t *testing.T) {
	oldArchive := maxArchiveSize
	defer func() { maxArchiveSize = oldArchive }()
	small := buildArchive(t, map[string]int{"a.idn": 1})
	maxArchiveSize = int64(len(small))
	smallSum := sha256.Sum256(small)
	server := archiveServer(t, small)
	if _, err := installHTTP(server.URL, hex.EncodeToString(smallSum[:]), t.TempDir(), true); err != nil {
		t.Fatalf("archive at limit should pass: %v", err)
	}
	big := buildArchive(t, map[string]int{"a.idn": 1000})
	if len(big) <= len(small) {
		t.Fatalf("test archive size %d not above limit %d", len(big), len(small))
	}
	bigSum := sha256.Sum256(big)
	serverBig := archiveServer(t, big)
	_, err := installHTTP(serverBig.URL, hex.EncodeToString(bigSum[:]), t.TempDir(), true)
	if err == nil || !strings.Contains(err.Error(), fmt.Sprintf("maksimum %d byte", maxArchiveSize)) {
		t.Fatalf("got %v", err)
	}
}
