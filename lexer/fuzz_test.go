package lexer

import (
	"testing"

	"github.com/IshikawaUta/IDN-Lang/token"
)

func FuzzLexer(f *testing.F) {
	seeds := []string{
		`cetak("halo")`,
		"var x = 1\njika x > 0 { x = x + 1 }",
		`"abc\q"`,
		"`multi\nline`",
		"1.5 2. 3",
		"# komentar\n// lain\nx",
		"é λ 变量",
		"&& || & | @",
		"}\n){[;",
		"cetak(\"IDN v2\") # kompatibel",
	}
	for _, seed := range seeds {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, input string) {
		l := New(input)
		limit := len(input)*4 + 100
		for step := 0; step < limit; step++ {
			tok := l.NextToken()
			if tok.Type == token.EOF {
				return
			}
			if tok.Line < 1 || tok.Col < 1 {
				t.Fatalf("posisi token tidak valid: %#v", tok)
			}
			if tok.Type == token.ILLEGAL && tok.Literal == "" {
				t.Fatalf("token ILLEGAL tanpa pesan untuk %q", input)
			}
		}
		t.Fatalf("lexer tidak mencapai EOF untuk %q", input)
	})
}
