package playground

import (
	"strings"
	"testing"
)

func TestPlaygroundRun(t *testing.T) {
	result := Run(`cetak("halo", 1 + 2)`, "")
	if result.ExitCode != 0 || result.Stderr != "" || result.Stdout != "halo 3\n" {
		t.Fatalf("hasil: %#v", result)
	}
	result = Run(`cetak(masukan())`, "data\n")
	if result.ExitCode != 0 || result.Stdout != "data\n" {
		t.Fatalf("input: %#v", result)
	}
	result = Run(`cetak(1 / 0)`, "")
	if result.ExitCode == 0 || !strings.Contains(result.Stderr, "pembagian dengan nol") {
		t.Fatalf("error: %#v", result)
	}
	result = Run(`impor "berkas"
berkas.baca("x")`, "")
	if result.ExitCode == 0 || !strings.Contains(result.Stderr, "tidak diizinkan") {
		t.Fatalf("izin: %#v", result)
	}
	result = Run(`var x = (1`, "")
	if result.ExitCode == 0 || !strings.Contains(result.Stderr, "Kesalahan Sintaks") {
		t.Fatalf("syntax: %#v", result)
	}
}
