package token

import "testing"

func TestLookupIdent(t *testing.T) {
	keywords := map[string]TokenType{
		"var":        VAR,
		"tetap":      CONST,
		"fungsi":     FUNCTION,
		"kembalikan": RETURN,
		"jika":       IF,
		"lainnya":    ELSE,
		"selama":     WHILE,
		"untuk":      FOR,
		"dalam":      IN,
		"berhenti":   BREAK,
		"lanjutkan":  CONTINUE,
		"kelas":      CLASS,
		"induk":      SUPER,
		"baru":       NEW,
		"diri":       SELF,
		"coba":       TRY,
		"tangkap":    CATCH,
		"lempar":     THROW,
		"impor":      IMPORT,
		"benar":      TRUE,
		"salah":      FALSE,
		"kosong":     NIL,
	}
	for word, want := range keywords {
		if got := LookupIdent(word); got != want {
			t.Errorf("LookupIdent(%q) = %q, want %q", word, got, want)
		}
	}
	for _, ident := range []string{"nama", "x", "cetak", "nilai_é"} {
		if got := LookupIdent(ident); got != IDENT {
			t.Errorf("LookupIdent(%q) = %q, want IDENT", ident, got)
		}
	}
}
