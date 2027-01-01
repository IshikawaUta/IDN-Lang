package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCLINumbersV3(t *testing.T) {
	code, out, errOut := runCLITest(t, []string{"eval", `cetak(1 + 2, 5 / 2, 5 % 2, 1 == 1.0, tipe(1), tipe(1.0), ke_bulat(2.0))`}, "", false, false)
	if code != 0 || errOut != "" || out != "3 2.5 1 benar bulat angka 2\n" {
		t.Fatalf("numbers: code=%d out=%q err=%q", code, out, errOut)
	}
	code, _, errOut = runCLITest(t, []string{"eval", `cetak(5.5 % 2)`}, "", false, false)
	if code == 0 || !strings.Contains(errOut, "operator '%' hanya dapat digunakan untuk Bulat") {
		t.Fatalf("modulus angka: code=%d err=%q", code, errOut)
	}
	code, _, errOut = runCLITest(t, []string{"eval", `var d = [1]
cetak(d[1.0])`}, "", false, false)
	if code == 0 {
		t.Fatalf("indeks pecahan seharusnya error: %q", errOut)
	}
}

func TestCLIConcurrency(t *testing.T) {
	dir := t.TempDir()
	program := filepath.Join(dir, "tugas.idn")
	source := `var t = tugas(fungsi() { kembalikan 1 + 2 })
cetak(tunggu(t))
var k = kanal(1)
kirim(k, "x")
cetak(terima(k))
tutup(k)
var a = tugas(fungsi() { var n = 0; untuk i dalam rentang(0, 20) { n = n + 1 }; kembalikan n })
var b = tugas(fungsi() { var n = 0; untuk i dalam rentang(0, 20) { n = n + 1 }; kembalikan n })
cetak(tunggu(a) + tunggu(b))
`
	if err := os.WriteFile(program, []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"run", program}, {"vm", program}} {
		code, out, errOut := runCLITest(t, args, "", false, false)
		if code != 0 || errOut != "" || out != "3\nx\n40\n" {
			t.Fatalf("%v: code=%d out=%q err=%q", args, code, out, errOut)
		}
	}
	timeoutFile := filepath.Join(dir, "timeout.idn")
	if err := os.WriteFile(timeoutFile, []byte(`impor "waktu"
var t = tugas(fungsi() { waktu.tidur(0.05); kembalikan 1 })
coba {
    cetak(tunggu(t, 0.001))
} tangkap (e: KesalahanTimeout) {
    cetak("timeout")
}
`), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out, errOut := runCLITest(t, []string{"run", timeoutFile}, "", false, false)
	if code != 0 || errOut != "" || !strings.Contains(out, "timeout") {
		t.Fatalf("timeout: code=%d out=%q err=%q", code, out, errOut)
	}
}
