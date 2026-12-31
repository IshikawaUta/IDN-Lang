package parser

import (
	"testing"

	"github.com/IshikawaUta/IDN-Lang/lexer"
)

func FuzzParser(f *testing.F) {
	seeds := []string{
		`cetak("halo")`,
		"var x = 1\njika x > 0 { x = x + 1 } lainnya { x = 0 }",
		"fungsi f(a, b) { kembalikan a + b }",
		"kelas A induk B { fungsi init() { induk.init() } }",
		"coba { lempar 1 } tangkap (e) { cetak(e) }",
		"var p = {\"a\": [1, 2,], \"b\": {\"c\": benar}}",
		"untuk x dalam [1, 2] { jika x == 1 { lanjutkan } berhenti }",
		"var x = (",
		"fungsi f(a { }",
		"}}{){",
		"kelas A campur M { fungsi init() { diri.nilai = 1 } }",
	}
	for _, seed := range seeds {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, input string) {
		p := New(lexer.New(input))
		p.SetFilename("fuzz.idn")
		program := p.ParseProgram()
		if program == nil {
			t.Fatal("ParseProgram mengembalikan nil")
		}
		for _, err := range p.Errors() {
			if err == nil {
				t.Fatal("error sintaks nil")
			}
			if err.Line < 1 || err.Col < 1 || err.Message == "" {
				t.Fatalf("error sintaks tidak valid: %#v", err)
			}
			if err.Error() == "" {
				t.Fatal("format error kosong")
			}
		}
	})
}
