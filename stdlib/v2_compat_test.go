package stdlib

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/IshikawaUta/IDN-Lang/evaluator"
)

func TestV2StdlibCompatibility(t *testing.T) {
	var out bytes.Buffer
	var slept time.Duration
	fixed := time.Date(2026, 12, 30, 7, 5, 9, 0, time.Local)
	cfg := Config{
		In:        strings.NewReader("IDN\n"),
		Out:       &out,
		RandFloat: func() float64 { return 0.5 },
		Now:       func() time.Time { return fixed },
		Sleep:     func(d time.Duration) { slept = d },
	}
	value := evalProgram(t, `impor "matematika"
impor "waktu"
var nama = masukan("Nama: ")
waktu.tidur(1)
cetak(nama, matematika.acak(), waktu.format(waktu.sekarang(), "YYYY-MM-DD"))
[nama, matematika.acak(), waktu.format(waktu.sekarang(), "YYYY-MM-DD")]`, cfg)
	if err, ok := value.(*evaluator.RuntimeError); ok {
		t.Fatal(err)
	}
	if got, want := out.String(), "Nama: IDN 0.5 2026-12-30\n"; got != want {
		t.Fatalf("output = %q, want %q", got, want)
	}
	if got, want := value.Inspect(), `["IDN", 0.5, "2026-12-30"]`; got != want {
		t.Fatalf("result = %q, want %q", got, want)
	}
	if slept != time.Second {
		t.Fatalf("slept = %v", slept)
	}
}
