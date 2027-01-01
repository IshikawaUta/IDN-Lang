package format

import (
	"strings"
	"testing"
)

func TestSourceTypeOOPIdempotent(t *testing.T) {
	input := "antarmuka Bisa { fungsi f(): Teks }\nenum W { A, B }\nkelas K { privat nilai: Angka\nstatis fungsi s(a: Angka): Angka { kembalikan a }\nprivat fungsi r(): Angka { kembalikan 1 } }\nvar x: Angka = 1\ncoba { lempar \"x\" } tangkap (e: KesalahanNilai) { cetak(e) } akhirnya { cetak(\"f\") }\n"
	first, err := Source([]byte(input))
	if err != nil {
		t.Fatal(err)
	}
	second, err := Source(first)
	if err != nil {
		t.Fatal(err)
	}
	if string(first) != string(second) {
		t.Fatalf("formatter not idempotent:\nfirst:\n%s\nsecond:\n%s", first, second)
	}
	for _, part := range []string{"antarmuka Bisa", "enum W", "privat nilai: Angka", "statis fungsi s(a: Angka): Angka", "var x: Angka = 1", "tangkap (e: KesalahanNilai)"} {
		if !strings.Contains(string(first), part) {
			t.Fatalf("missing %q in:\n%s", part, first)
		}
	}
}
