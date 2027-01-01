// Package format implements the canonical IDN source formatter.
package format

import (
	"bytes"
	"fmt"
	"os"
	"strings"
	"unicode"
)

type tokenKind uint8

const (
	tokenWord tokenKind = iota
	tokenNumber
	tokenString
	tokenOperator
	tokenComment
	tokenNewline
)

type sourceToken struct {
	kind tokenKind
	text string
	line int
	col  int
}

// Source formats IDN source using four-space indentation, no semicolons,
// one statement per line, and preserved comments/blank-line intent.
func Source(input []byte) ([]byte, error) {
	tokens, err := scan(string(input))
	if err != nil {
		return nil, err
	}
	return []byte(formatTokens(tokens)), nil
}

// File reads and formats one IDN file without writing it.
func File(path string) ([]byte, error) {
	data, err := os.ReadFile(path) //nolint:gosec // path diberikan pengguna CLI
	if err != nil {
		return nil, err
	}
	return Source(data)
}

// Check reports whether a file already has canonical formatting.
func Check(path string) (bool, error) {
	data, err := os.ReadFile(path) //nolint:gosec // path diberikan pengguna CLI
	if err != nil {
		return false, err
	}
	formatted, err := Source(data)
	if err != nil {
		return false, err
	}
	return bytes.Equal(data, formatted), nil
}

func scan(input string) ([]sourceToken, error) {
	runes := []rune(input)
	pos, line, col := 0, 1, 1
	var tokens []sourceToken
	advance := func() rune {
		if pos >= len(runes) {
			return 0
		}
		ch := runes[pos]
		pos++
		if ch == '\n' {
			line++
			col = 1
		} else {
			col++
		}
		return ch
	}
	peek := func(offset int) rune {
		if pos+offset >= len(runes) {
			return 0
		}
		return runes[pos+offset]
	}
	for pos < len(runes) {
		startLine, startCol := line, col
		ch := runes[pos]
		switch {
		case ch == '\n':
			advance()
			tokens = append(tokens, sourceToken{kind: tokenNewline, text: "\n", line: startLine, col: startCol})
		case ch == ' ' || ch == '\t' || ch == '\r':
			advance()
		case ch == '#' || (ch == '/' && peek(1) == '/'):
			start := pos
			for pos < len(runes) && runes[pos] != '\n' {
				advance()
			}
			tokens = append(tokens, sourceToken{kind: tokenComment, text: string(runes[start:pos]), line: startLine, col: startCol})
		case ch == '"' || ch == '\'':
			text, err := scanQuoted(runes, &pos, &line, &col, ch, false)
			if err != nil {
				return nil, err
			}
			tokens = append(tokens, sourceToken{kind: tokenString, text: text, line: startLine, col: startCol})
		case ch == '`':
			text, err := scanQuoted(runes, &pos, &line, &col, ch, true)
			if err != nil {
				return nil, err
			}
			tokens = append(tokens, sourceToken{kind: tokenString, text: text, line: startLine, col: startCol})
		case unicode.IsDigit(ch):
			start := pos
			for pos < len(runes) && unicode.IsDigit(runes[pos]) {
				advance()
			}
			if pos < len(runes) && runes[pos] == '.' && pos+1 < len(runes) && unicode.IsDigit(runes[pos+1]) {
				advance()
				for pos < len(runes) && unicode.IsDigit(runes[pos]) {
					advance()
				}
			}
			tokens = append(tokens, sourceToken{kind: tokenNumber, text: string(runes[start:pos]), line: startLine, col: startCol})
		case isIdentStart(ch):
			start := pos
			for pos < len(runes) && isIdentContinue(runes[pos]) {
				advance()
			}
			tokens = append(tokens, sourceToken{kind: tokenWord, text: string(runes[start:pos]), line: startLine, col: startCol})
		default:
			text := scanOperator(runes, &pos, &line, &col)
			if text == "" {
				return nil, fmt.Errorf("karakter tidak dikenal '%c' pada baris %d, kolom %d", ch, startLine, startCol)
			}
			tokens = append(tokens, sourceToken{kind: tokenOperator, text: text, line: startLine, col: startCol})
		}
	}
	return tokens, nil
}

func scanQuoted(runes []rune, pos, line, col *int, quote rune, raw bool) (string, error) {
	start := *pos
	startLine, startCol := *line, *col
	*pos++
	*col++
	for *pos < len(runes) {
		ch := runes[*pos]
		if ch == quote {
			*pos++
			*col++
			return string(runes[start:*pos]), nil
		}
		if !raw && ch == '\\' {
			*pos++
			*col++
			if *pos >= len(runes) {
				break
			}
			if runes[*pos] == '\n' {
				*line++
				*col = 1
			} else {
				*col++
			}
			*pos++
			continue
		}
		if ch == '\n' {
			if !raw {
				break
			}
			*line++
			*col = 1
			*pos++
			continue
		}
		*pos++
		*col++
	}
	return "", fmt.Errorf("teks tidak ditutup pada baris %d, kolom %d", startLine, startCol)
}

func scanOperator(runes []rune, pos, line, col *int) string {
	if *pos+2 < len(runes) && string(runes[*pos:*pos+3]) == "..." {
		*pos += 3
		*col += 3
		return "..."
	}
	if *pos+1 < len(runes) {
		pair := string(runes[*pos : *pos+2])
		switch pair {
		case "==", "!=", "<=", ">=", "&&", "||", "+=", "-=", "*=", "/=", "%=":
			*pos += 2
			*col += 2
			return pair
		}
	}
	ch := runes[*pos]
	switch ch {
	case '+', '-', '*', '/', '%', '!', '<', '>', '=', '&', '|', '(', ')', '{', '}', '[', ']', ',', ';', '.', ':':
		*pos++
		*col++
		return string(ch)
	default:
		return ""
	}
}

func isIdentStart(ch rune) bool { return ch == '_' || unicode.IsLetter(ch) }

func isIdentContinue(ch rune) bool {
	return ch == '_' || unicode.IsLetter(ch) || unicode.IsDigit(ch) || unicode.IsMark(ch)
}

func formatTokens(tokens []sourceToken) string {
	var b strings.Builder
	indent := 0
	lineHasContent := false
	pendingNewlines := 0
	forceNewline := false
	var previous *sourceToken

	writeIndent := func() {
		if !lineHasContent {
			b.WriteString(strings.Repeat("    ", indent))
		}
	}
	flushNewlines := func() {
		if pendingNewlines == 0 && !forceNewline {
			return
		}
		if lineHasContent || b.Len() > 0 {
			b.WriteByte('\n')
		}
		if pendingNewlines > 1 {
			b.WriteByte('\n')
		}
		pendingNewlines = 0
		forceNewline = false
		lineHasContent = false
	}
	writeToken := func(token sourceToken) {
		if token.text == "}" && indent > 0 {
			indent--
		}
		if !lineHasContent {
			writeIndent()
		} else if needsSpace(previous, token) {
			b.WriteByte(' ')
		}
		b.WriteString(token.text)
		lineHasContent = true
		if token.text == "{" {
			indent++
		}
		previous = &token
	}

	for index := 0; index < len(tokens); index++ {
		token := tokens[index]
		switch token.kind {
		case tokenWord, tokenNumber, tokenString, tokenOperator:
		case tokenNewline:
			pendingNewlines++
			continue
		case tokenComment:
			flushNewlines()
			if lineHasContent {
				b.WriteByte(' ')
				b.WriteString(token.text)
				lineHasContent = true
			} else {
				writeIndent()
				b.WriteString(token.text)
				lineHasContent = true
			}
			forceNewline = true
			previous = &token
			continue
		}
		if token.text == ";" {
			pendingNewlines = 0
			forceNewline = true
			continue
		}
		if token.text == "}" {
			forceNewline = true
		}
		flushNewlines()
		writeToken(token)
		if token.text == "{" && index+1 < len(tokens) && tokens[index+1].text != "}" {
			forceNewline = true
		}
		if token.text == "}" && index+1 < len(tokens) {
			next := tokens[index+1]
			if next.kind != tokenNewline && next.kind != tokenComment && next.kind != tokenOperator && !isClosingToken(next.text) {
				forceNewline = true
			}
		}
	}
	if lineHasContent || b.Len() > 0 {
		b.WriteByte('\n')
	}
	return b.String()
}

func isClosingToken(text string) bool {
	switch text {
	case ")", "]", "}", ",", ";", ".", ":":
		return true
	default:
		return false
	}
}

func needsSpace(previous *sourceToken, current sourceToken) bool {
	if previous == nil {
		return false
	}
	if current.kind == tokenComment {
		return true
	}
	if isClosingToken(current.text) || current.text == "." {
		return false
	}
	switch previous.text {
	case "(", "[", ".", "...", "!", "{":
		return false
	case ":", ",":
		return true
	}
	if current.text == "(" {
		switch previous.text {
		case "jika", "selama", "untuk", "tangkap", "lainnya":
			return true
		}
		if previous.kind == tokenOperator {
			switch previous.text {
			case "(", "[", ".", "!":
				return false
			default:
				return true
			}
		}
		return previous.kind == tokenWord && isKeyword(previous.text) && previous.text != "fungsi"
	}
	if current.text == "[" {
		if previous.text == ")" || previous.text == "]" {
			return false
		}
		switch previous.kind {
		case tokenWord:
			return isKeyword(previous.text) && previous.text != "fungsi"
		case tokenOperator:
			switch previous.text {
			case "(", "[", ".", "!":
				return false
			default:
				return true
			}
		default:
			return false
		}
	}
	if current.text == "{" {
		switch previous.text {
		case "(", "[", ".", "!", "{":
			return false
		default:
			return true
		}
	}
	if previous.kind == tokenOperator {
		return true
	}
	if previous.kind == tokenWord || previous.kind == tokenNumber || previous.kind == tokenString {
		return true
	}
	if previous.text == ")" || previous.text == "]" || previous.text == "}" {
		return true
	}
	return false
}

func isKeyword(text string) bool {
	switch text {
	case "var", "tetap", "fungsi", "kembalikan", "jika", "lainnya", "selama", "untuk", "dalam", "berhenti", "lanjutkan", "kelas", "induk", "campur", "baru", "diri", "coba", "tangkap", "lempar", "impor", "benar", "salah", "kosong", "pilih", "kasus", "akhirnya":
		return true
	default:
		return false
	}
}
