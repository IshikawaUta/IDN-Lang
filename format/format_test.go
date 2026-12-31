package format

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSourceCanonical(t *testing.T) {
	input := "var x=1;var y=[1,2]\njika x>0{cetak(x)}lainnya{cetak(y)}\n"
	want := "var x = 1\nvar y = [1, 2]\njika x > 0 {\n    cetak(x)\n}\nlainnya {\n    cetak(y)\n}\n"
	got, err := Source([]byte(input))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != want {
		t.Fatalf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestSourceSemicolonNewline(t *testing.T) {
	input := "var x = 1;\nvar x = [1]\n"
	want := "var x = 1\nvar x = [1]\n"
	got, err := Source([]byte(input))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != want {
		t.Fatalf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestSourceCommentsAndBlankLines(t *testing.T) {
	input := "# komentar\nvar x=1 # inline\n\n\n// lain\ncetak(x)\n"
	want := "# komentar\nvar x = 1 # inline\n\n// lain\ncetak(x)\n"
	got, err := Source([]byte(input))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != want {
		t.Fatalf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestSourceMapAndClassIdempotent(t *testing.T) {
	input := `kelas Orang induk Makhluk campur Sapa {
fungsi sapa(nama){
var p={"a":1,"b":[2,3]}
kembalikan "hai " + nama
}
}`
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
	for _, part := range []string{"kelas Orang induk Makhluk campur Sapa {", "fungsi sapa(nama) {", "        var p = {"} {
		if !strings.Contains(string(first), part) {
			t.Fatalf("missing %q in:\n%s", part, first)
		}
	}
}

func TestFileAndCheck(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "contoh.idn")
	if err := os.WriteFile(path, []byte("var x=1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	ok, err := Check(path)
	if err != nil {
		t.Fatal(err)
	}
	if ok {
		t.Fatal("file should not be formatted yet")
	}
	formatted, err := File(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(formatted) != "var x = 1\n" {
		t.Fatalf("got %q", formatted)
	}
	if err := os.WriteFile(path, formatted, 0o644); err != nil {
		t.Fatal(err)
	}
	ok, err = Check(path)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("file should be formatted")
	}
}

func TestSourceErrors(t *testing.T) {
	cases := map[string]string{
		`"abc`: "teks tidak ditutup",
		"@":    "karakter tidak dikenal",
	}
	for input, want := range cases {
		_, err := Source([]byte(input))
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Fatalf("input %q: got %v, want substring %q", input, err, want)
		}
	}
}
