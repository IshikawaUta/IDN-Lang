package token

type TokenType string

const (
	ILLEGAL TokenType = "ILLEGAL"
	EOF     TokenType = "EOF"
	NEWLINE TokenType = "NEWLINE"

	IDENT  TokenType = "IDENT"
	NUMBER TokenType = "NUMBER"
	STRING TokenType = "STRING"

	ASSIGN   TokenType = "="
	PLUS     TokenType = "+"
	MINUS    TokenType = "-"
	ASTERISK TokenType = "*"
	SLASH    TokenType = "/"
	PERCENT  TokenType = "%"
	BANG     TokenType = "!"
	EQ       TokenType = "=="
	NOT_EQ   TokenType = "!="
	LT       TokenType = "<"
	GT       TokenType = ">"
	LE       TokenType = "<="
	GE       TokenType = ">="
	AND      TokenType = "&&"
	OR       TokenType = "||"

	PLUS_ASSIGN  TokenType = "+="
	MINUS_ASSIGN TokenType = "-="
	MUL_ASSIGN   TokenType = "*="
	DIV_ASSIGN   TokenType = "/="
	MOD_ASSIGN   TokenType = "%="

	LPAREN   TokenType = "("
	RPAREN   TokenType = ")"
	LBRACE   TokenType = "{"
	RBRACE   TokenType = "}"
	LBRACKET TokenType = "["
	RBRACKET TokenType = "]"
	COMMA    TokenType = ","
	SEMI     TokenType = ";"
	DOT      TokenType = "."
	COLON    TokenType = ":"

	VAR      TokenType = "var"
	CONST    TokenType = "tetap"
	FUNCTION TokenType = "fungsi"
	RETURN   TokenType = "kembalikan"
	IF       TokenType = "jika"
	ELSE     TokenType = "lainnya"
	WHILE    TokenType = "selama"
	FOR      TokenType = "untuk"
	IN       TokenType = "dalam"
	BREAK    TokenType = "berhenti"
	CONTINUE TokenType = "lanjutkan"
	CLASS    TokenType = "kelas"
	SUPER    TokenType = "induk"
	CAMPUR   TokenType = "campur"
	NEW      TokenType = "baru"
	SELF     TokenType = "diri"
	TRY      TokenType = "coba"
	CATCH    TokenType = "tangkap"
	THROW    TokenType = "lempar"
	IMPORT   TokenType = "impor"
	TRUE     TokenType = "benar"
	FALSE    TokenType = "salah"
	NIL      TokenType = "kosong"
)

type Token struct {
	Type     TokenType
	Literal  string
	Raw      string
	Backtick bool
	Line     int
	Col      int
}

var keywords = map[string]TokenType{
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
	"campur":     CAMPUR,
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

func LookupIdent(ident string) TokenType {
	if keyword, ok := keywords[ident]; ok {
		return keyword
	}
	return IDENT
}

func Keywords() map[string]TokenType {
	result := make(map[string]TokenType, len(keywords))
	for word, keyword := range keywords {
		result[word] = keyword
	}
	return result
}
