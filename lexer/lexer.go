package lexer

import (
	"fmt"
	"strings"
	"unicode"

	"github.com/IshikawaUta/IDN-Lang/token"
)

type Lexer struct {
	input []rune
	pos   int
	line  int
	col   int
}

func New(input string) *Lexer {
	return &Lexer{input: []rune(input), line: 1, col: 1}
}

func (l *Lexer) peek() rune {
	if l.pos >= len(l.input) {
		return 0
	}
	return l.input[l.pos]
}

func (l *Lexer) peekNext() rune {
	if l.pos+1 >= len(l.input) {
		return 0
	}
	return l.input[l.pos+1]
}

func (l *Lexer) advance() rune {
	if l.pos >= len(l.input) {
		return 0
	}
	ch := l.input[l.pos]
	l.pos++
	if ch == '\n' {
		l.line++
		l.col = 1
	} else {
		l.col++
	}
	return ch
}

func (l *Lexer) NextToken() token.Token {
	for {
		ch := l.peek()
		if ch == ' ' || ch == '\t' || ch == '\r' {
			l.advance()
			continue
		}
		if ch == '#' || (ch == '/' && l.peekNext() == '/') {
			for l.peek() != '\n' && l.peek() != 0 {
				l.advance()
			}
			continue
		}
		break
	}

	line, col := l.line, l.col
	ch := l.peek()

	if ch == 0 {
		return token.Token{Type: token.EOF, Line: line, Col: col}
	}

	switch ch {
	case '\n':
		l.advance()
		return token.Token{Type: token.NEWLINE, Literal: "\n", Line: line, Col: col}
	case '=':
		if l.peekNext() == '=' {
			l.advance()
			l.advance()
			return token.Token{Type: token.EQ, Literal: "==", Line: line, Col: col}
		}
		l.advance()
		return token.Token{Type: token.ASSIGN, Literal: "=", Line: line, Col: col}
	case '!':
		if l.peekNext() == '=' {
			l.advance()
			l.advance()
			return token.Token{Type: token.NOT_EQ, Literal: "!=", Line: line, Col: col}
		}
		l.advance()
		return token.Token{Type: token.BANG, Literal: "!", Line: line, Col: col}
	case '+':
		if l.peekNext() == '=' {
			l.advance()
			l.advance()
			return token.Token{Type: token.PLUS_ASSIGN, Literal: "+=", Line: line, Col: col}
		}
		l.advance()
		return token.Token{Type: token.PLUS, Literal: "+", Line: line, Col: col}
	case '-':
		if l.peekNext() == '=' {
			l.advance()
			l.advance()
			return token.Token{Type: token.MINUS_ASSIGN, Literal: "-=", Line: line, Col: col}
		}
		l.advance()
		return token.Token{Type: token.MINUS, Literal: "-", Line: line, Col: col}
	case '*':
		if l.peekNext() == '=' {
			l.advance()
			l.advance()
			return token.Token{Type: token.MUL_ASSIGN, Literal: "*=", Line: line, Col: col}
		}
		l.advance()
		return token.Token{Type: token.ASTERISK, Literal: "*", Line: line, Col: col}
	case '/':
		if l.peekNext() == '=' {
			l.advance()
			l.advance()
			return token.Token{Type: token.DIV_ASSIGN, Literal: "/=", Line: line, Col: col}
		}
		l.advance()
		return token.Token{Type: token.SLASH, Literal: "/", Line: line, Col: col}
	case '%':
		if l.peekNext() == '=' {
			l.advance()
			l.advance()
			return token.Token{Type: token.MOD_ASSIGN, Literal: "%=", Line: line, Col: col}
		}
		l.advance()
		return token.Token{Type: token.PERCENT, Literal: "%", Line: line, Col: col}
	case '<':
		if l.peekNext() == '=' {
			l.advance()
			l.advance()
			return token.Token{Type: token.LE, Literal: "<=", Line: line, Col: col}
		}
		l.advance()
		return token.Token{Type: token.LT, Literal: "<", Line: line, Col: col}
	case '>':
		if l.peekNext() == '=' {
			l.advance()
			l.advance()
			return token.Token{Type: token.GE, Literal: ">=", Line: line, Col: col}
		}
		l.advance()
		return token.Token{Type: token.GT, Literal: ">", Line: line, Col: col}
	case '&':
		if l.peekNext() == '&' {
			l.advance()
			l.advance()
			return token.Token{Type: token.AND, Literal: "&&", Line: line, Col: col}
		}
		l.advance()
		return token.Token{Type: token.ILLEGAL, Literal: "operator tidak dikenal '&'", Line: line, Col: col}
	case '|':
		if l.peekNext() == '|' {
			l.advance()
			l.advance()
			return token.Token{Type: token.OR, Literal: "||", Line: line, Col: col}
		}
		l.advance()
		return token.Token{Type: token.ILLEGAL, Literal: "operator tidak dikenal '|'", Line: line, Col: col}
	case '(':
		l.advance()
		return token.Token{Type: token.LPAREN, Literal: "(", Line: line, Col: col}
	case ')':
		l.advance()
		return token.Token{Type: token.RPAREN, Literal: ")", Line: line, Col: col}
	case '{':
		l.advance()
		return token.Token{Type: token.LBRACE, Literal: "{", Line: line, Col: col}
	case '}':
		l.advance()
		return token.Token{Type: token.RBRACE, Literal: "}", Line: line, Col: col}
	case '[':
		l.advance()
		return token.Token{Type: token.LBRACKET, Literal: "[", Line: line, Col: col}
	case ']':
		l.advance()
		return token.Token{Type: token.RBRACKET, Literal: "]", Line: line, Col: col}
	case ',':
		l.advance()
		return token.Token{Type: token.COMMA, Literal: ",", Line: line, Col: col}
	case ';':
		l.advance()
		return token.Token{Type: token.SEMI, Literal: ";", Line: line, Col: col}
	case '.':
		l.advance()
		return token.Token{Type: token.DOT, Literal: ".", Line: line, Col: col}
	case ':':
		l.advance()
		return token.Token{Type: token.COLON, Literal: ":", Line: line, Col: col}
	case '"', '\'':
		return l.readString(line, col)
	case '`':
		return l.readRawString(line, col)
	}

	if unicode.IsDigit(ch) {
		return l.readNumber(line, col)
	}
	if isIdentStart(ch) {
		return l.readIdentifier(line, col)
	}

	l.advance()
	return token.Token{
		Type:    token.ILLEGAL,
		Literal: fmt.Sprintf("karakter tidak dikenal '%c'", ch),
		Line:    line,
		Col:     col,
	}
}

func isIdentStart(ch rune) bool {
	return ch == '_' || unicode.IsLetter(ch)
}

func isIdentContinue(ch rune) bool {
	return ch == '_' || unicode.IsLetter(ch) || unicode.IsDigit(ch) || unicode.IsMark(ch)
}

func (l *Lexer) readIdentifier(line, col int) token.Token {
	start := l.pos
	for isIdentContinue(l.peek()) {
		l.advance()
	}
	literal := string(l.input[start:l.pos])
	return token.Token{
		Type:    token.LookupIdent(literal),
		Literal: literal,
		Line:    line,
		Col:     col,
	}
}

func (l *Lexer) readNumber(line, col int) token.Token {
	start := l.pos
	for unicode.IsDigit(l.peek()) {
		l.advance()
	}
	if l.peek() == '.' && unicode.IsDigit(l.peekNext()) {
		l.advance()
		for unicode.IsDigit(l.peek()) {
			l.advance()
		}
	}
	return token.Token{
		Type:    token.NUMBER,
		Literal: string(l.input[start:l.pos]),
		Line:    line,
		Col:     col,
	}
}

func (l *Lexer) readString(line, col int) token.Token {
	quote := l.advance()
	var b strings.Builder
	var raw strings.Builder
	for {
		ch := l.peek()
		if ch == 0 || ch == '\n' {
			return token.Token{
				Type:    token.ILLEGAL,
				Literal: "teks tidak ditutup",
				Line:    line,
				Col:     col,
			}
		}
		if ch == quote {
			l.advance()
			rawText := raw.String()
			if strings.Contains(rawText, "${") {
				return token.Token{Type: token.STRING, Literal: rawText, Raw: rawText, Line: line, Col: col}
			}
			return token.Token{Type: token.STRING, Literal: b.String(), Line: line, Col: col}
		}
		if ch == '\\' {
			l.advance()
			esc := l.peek()
			if esc == 0 {
				return token.Token{
					Type:    token.ILLEGAL,
					Literal: "teks tidak ditutup",
					Line:    line,
					Col:     col,
				}
			}
			l.advance()
			raw.WriteRune('\\')
			raw.WriteRune(esc)
			if esc == '$' {
				b.WriteRune('$')
				continue
			}
			switch esc {
			case 'n':
				b.WriteRune('\n')
			case 't':
				b.WriteRune('\t')
			case 'r':
				b.WriteRune('\r')
			case '\\':
				b.WriteRune('\\')
			case '"':
				b.WriteRune('"')
			case '\'':
				b.WriteRune('\'')
			default:
				return token.Token{
					Type:    token.ILLEGAL,
					Literal: fmt.Sprintf("escape tidak dikenal '\\%c'", esc),
					Line:    line,
					Col:     col,
				}
			}
			continue
		}
		ch = l.advance()
		raw.WriteRune(ch)
		b.WriteRune(ch)
	}
}

func (l *Lexer) readRawString(line, col int) token.Token {
	l.advance()
	start := l.pos
	for {
		ch := l.peek()
		if ch == 0 {
			return token.Token{
				Type:    token.ILLEGAL,
				Literal: "teks tidak ditutup",
				Line:    line,
				Col:     col,
			}
		}
		if ch == '`' {
			literal := string(l.input[start:l.pos])
			l.advance()
			if strings.Contains(literal, "${") {
				return token.Token{Type: token.STRING, Literal: literal, Raw: literal, Backtick: true, Line: line, Col: col}
			}
			return token.Token{Type: token.STRING, Literal: literal, Backtick: true, Line: line, Col: col}
		}
		l.advance()
	}
}
