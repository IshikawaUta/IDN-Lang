package format

import (
	"strings"
	"testing"
)

func TestSourceNewSyntaxIdempotent(t *testing.T) {
	input := "fungsi f(a, b = 1, ...sisa) { x += 1 }\nvar [a, ...sisa] = [1, 2]\nvar {\"a\": x} = p\npilih x { kasus 1, 2 { cetak(1) } lainnya { cetak(2) } }\ncoba { lempar \"x\" } tangkap (e) { cetak(e) } akhirnya { cetak(\"f\") }\ncetak(rentang(0, 5)[2], \"${x}\")\n"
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
	for _, part := range []string{"...sisa", "x += 1", "rentang(0, 5)[2]", "akhirnya {", "kasus 1, 2 {"} {
		if !strings.Contains(string(first), part) {
			t.Fatalf("missing %q in:\n%s", part, first)
		}
	}
}
