package lexer

import (
	"testing"

	"github.com/IshikawaUta/IDN-Lang/token"
)

func lexAll(input string) []token.Token {
	l := New(input)
	var tokens []token.Token
	for {
		tok := l.NextToken()
		if tok.Type == token.EOF {
			return tokens
		}
		tokens = append(tokens, tok)
	}
}

func assertTokens(t *testing.T, input string, want []token.Token) {
	t.Helper()
	got := lexAll(input)
	if len(got) != len(want) {
		t.Fatalf("jumlah token salah untuk %q: got %d, want %d\ngot=%#v", input, len(got), len(want), got)
	}
	for i := range want {
		if got[i].Type != want[i].Type || got[i].Literal != want[i].Literal {
			t.Errorf("token %d untuk %q: got %s(%q), want %s(%q)",
				i, input, got[i].Type, got[i].Literal, want[i].Type, want[i].Literal)
		}
	}
}

func TestKeywords(t *testing.T) {
	cases := map[string]token.TokenType{
		"var":        token.VAR,
		"tetap":      token.CONST,
		"fungsi":     token.FUNCTION,
		"kembalikan": token.RETURN,
		"jika":       token.IF,
		"lainnya":    token.ELSE,
		"selama":     token.WHILE,
		"untuk":      token.FOR,
		"dalam":      token.IN,
		"berhenti":   token.BREAK,
		"lanjutkan":  token.CONTINUE,
		"kelas":      token.CLASS,
		"induk":      token.SUPER,
		"campur":     token.CAMPUR,
		"baru":       token.NEW,
		"diri":       token.SELF,
		"coba":       token.TRY,
		"tangkap":    token.CATCH,
		"lempar":     token.THROW,
		"impor":      token.IMPORT,
		"benar":      token.TRUE,
		"salah":      token.FALSE,
		"kosong":     token.NIL,
	}
	for word, want := range cases {
		t.Run(word, func(t *testing.T) {
			assertTokens(t, word, []token.Token{{Type: want, Literal: word}})
		})
	}
}

func TestOperators(t *testing.T) {
	cases := map[string]token.TokenType{
		"=":  token.ASSIGN,
		"+":  token.PLUS,
		"-":  token.MINUS,
		"*":  token.ASTERISK,
		"/":  token.SLASH,
		"%":  token.PERCENT,
		"!":  token.BANG,
		"==": token.EQ,
		"!=": token.NOT_EQ,
		"<":  token.LT,
		">":  token.GT,
		"<=": token.LE,
		">=": token.GE,
		"&&": token.AND,
		"||": token.OR,
	}
	for src, want := range cases {
		t.Run(src, func(t *testing.T) {
			assertTokens(t, src, []token.Token{{Type: want, Literal: src}})
		})
	}
}

func TestDelimiters(t *testing.T) {
	cases := map[string]token.TokenType{
		"(": token.LPAREN,
		")": token.RPAREN,
		"{": token.LBRACE,
		"}": token.RBRACE,
		"[": token.LBRACKET,
		"]": token.RBRACKET,
		",": token.COMMA,
		";": token.SEMI,
		".": token.DOT,
		":": token.COLON,
	}
	for src, want := range cases {
		t.Run(src, func(t *testing.T) {
			assertTokens(t, src, []token.Token{{Type: want, Literal: src}})
		})
	}
}

func TestNumbers(t *testing.T) {
	assertTokens(t, "0 123 5.5 12.34 1.", []token.Token{
		{Type: token.NUMBER, Literal: "0"},
		{Type: token.NUMBER, Literal: "123"},
		{Type: token.NUMBER, Literal: "5.5"},
		{Type: token.NUMBER, Literal: "12.34"},
		{Type: token.NUMBER, Literal: "1"},
		{Type: token.DOT, Literal: "."},
	})
	assertTokens(t, ".5", []token.Token{
		{Type: token.DOT, Literal: "."},
		{Type: token.NUMBER, Literal: "5"},
	})
}

func TestStrings(t *testing.T) {
	assertTokens(t, `"halo\n\"dunia\"\t!"`, []token.Token{
		{Type: token.STRING, Literal: "halo\n\"dunia\"\t!"},
	})
	assertTokens(t, `'a\'b\\c'`, []token.Token{
		{Type: token.STRING, Literal: "a'b\\c"},
	})
	assertTokens(t, "`baris1\nbaris2`", []token.Token{
		{Type: token.STRING, Literal: "baris1\nbaris2"},
	})
}

func TestStringErrors(t *testing.T) {
	cases := map[string]string{
		`"abc`:        "teks tidak ditutup",
		`"abc` + "\n": "teks tidak ditutup",
		"`abc":        "teks tidak ditutup",
		`"a\x"`:       "escape tidak dikenal '\\x'",
		`'a\q'`:       "escape tidak dikenal '\\q'",
		`"a\`:         "teks tidak ditutup",
	}
	for src, msg := range cases {
		t.Run(src, func(t *testing.T) {
			tok := New(src).NextToken()
			if tok.Type != token.ILLEGAL || tok.Literal != msg {
				t.Fatalf("got %#v, want ILLEGAL(%q)", tok, msg)
			}
		})
	}
}

func TestCommentsAndWhitespace(t *testing.T) {
	assertTokens(t, "# komentar\nvar\t// lain\nx", []token.Token{
		{Type: token.NEWLINE, Literal: "\n"},
		{Type: token.VAR, Literal: "var"},
		{Type: token.NEWLINE, Literal: "\n"},
		{Type: token.IDENT, Literal: "x"},
	})
	assertTokens(t, "x # akhir baris", []token.Token{{Type: token.IDENT, Literal: "x"}})
	assertTokens(t, "// komentar", nil)
}

func TestIdentifiers(t *testing.T) {
	assertTokens(t, "nama_é1 _x datos", []token.Token{
		{Type: token.IDENT, Literal: "nama_é1"},
		{Type: token.IDENT, Literal: "_x"},
		{Type: token.IDENT, Literal: "datos"},
	})
}

func TestIllegalCharacters(t *testing.T) {
	cases := map[string]string{
		"@": "karakter tidak dikenal '@'",
		"&": "operator tidak dikenal '&'",
		"|": "operator tidak dikenal '|'",
	}
	for src, msg := range cases {
		t.Run(src, func(t *testing.T) {
			assertTokens(t, src, []token.Token{{Type: token.ILLEGAL, Literal: msg}})
		})
	}
}

func TestLineAndColumn(t *testing.T) {
	input := "var x = 1\njika x > 0 {\n  cetak(x)\n}"
	want := []token.Token{
		{Type: token.VAR, Literal: "var", Line: 1, Col: 1},
		{Type: token.IDENT, Literal: "x", Line: 1, Col: 5},
		{Type: token.ASSIGN, Literal: "=", Line: 1, Col: 7},
		{Type: token.NUMBER, Literal: "1", Line: 1, Col: 9},
		{Type: token.NEWLINE, Literal: "\n", Line: 1, Col: 10},
		{Type: token.IF, Literal: "jika", Line: 2, Col: 1},
		{Type: token.IDENT, Literal: "x", Line: 2, Col: 6},
		{Type: token.GT, Literal: ">", Line: 2, Col: 8},
		{Type: token.NUMBER, Literal: "0", Line: 2, Col: 10},
		{Type: token.LBRACE, Literal: "{", Line: 2, Col: 12},
		{Type: token.NEWLINE, Literal: "\n", Line: 2, Col: 13},
		{Type: token.IDENT, Literal: "cetak", Line: 3, Col: 3},
		{Type: token.LPAREN, Literal: "(", Line: 3, Col: 8},
		{Type: token.IDENT, Literal: "x", Line: 3, Col: 9},
		{Type: token.RPAREN, Literal: ")", Line: 3, Col: 10},
		{Type: token.NEWLINE, Literal: "\n", Line: 3, Col: 11},
		{Type: token.RBRACE, Literal: "}", Line: 4, Col: 1},
	}
	got := lexAll(input)
	if len(got) != len(want) {
		t.Fatalf("jumlah token salah: got %d, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("token %d: got %#v, want %#v", i, got[i], want[i])
		}
	}
}

func TestEOFPosition(t *testing.T) {
	l := New("var x\n")
	for {
		tok := l.NextToken()
		if tok.Type == token.EOF {
			if tok.Line != 2 || tok.Col != 1 {
				t.Fatalf("posisi EOF salah: baris %d kolom %d", tok.Line, tok.Col)
			}
			return
		}
	}
}
