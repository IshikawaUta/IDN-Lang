package parser

import (
	"fmt"
	"strings"

	"github.com/IshikawaUta/IDN-Lang/ast"
	"github.com/IshikawaUta/IDN-Lang/lexer"
	"github.com/IshikawaUta/IDN-Lang/token"
)

func isCompoundAssignToken(typ token.TokenType) bool {
	switch typ {
	case token.PLUS_ASSIGN, token.MINUS_ASSIGN, token.MUL_ASSIGN, token.DIV_ASSIGN, token.MOD_ASSIGN:
		return true
	default:
		return false
	}
}

func (p *Parser) looksLikeSwitch() bool {
	if p.current().Type != token.IDENT || p.current().Literal != "pilih" {
		return false
	}
	next := p.peekToken(1)
	if next.Type == token.ASSIGN || next.Type == token.LPAREN || next.Type == token.DOT || next.Type == token.LBRACKET ||
		next.Type == token.PLUS_ASSIGN || next.Type == token.MINUS_ASSIGN || next.Type == token.MUL_ASSIGN ||
		next.Type == token.DIV_ASSIGN || next.Type == token.MOD_ASSIGN {
		return false
	}
	for i := p.pos + 1; i < len(p.tokens); i++ {
		t := p.tokens[i].Type
		if t == token.LBRACE {
			return true
		}
		if t == token.NEWLINE || t == token.SEMI || t == token.EOF {
			return false
		}
	}
	return false
}

func (p *Parser) looksLikeFinally() bool {
	i := p.nextNonNewlineIndex(p.pos)
	if i >= len(p.tokens) {
		return false
	}
	tok := p.tokens[i]
	if tok.Type != token.IDENT || tok.Literal != "akhirnya" {
		return false
	}
	j := p.nextNonNewlineIndex(i + 1)
	return j < len(p.tokens) && p.tokens[j].Type == token.LBRACE
}

func (p *Parser) nextNonNewlineIndex(start int) int {
	i := start
	for i < len(p.tokens) && p.tokens[i].Type == token.NEWLINE {
		i++
	}
	return i
}

func (p *Parser) peekToken(offset int) token.Token {
	index := p.pos + offset
	if index < 0 || index >= len(p.tokens) {
		return token.Token{Type: token.EOF}
	}
	return p.tokens[index]
}

func (p *Parser) parseSwitchStmt() ast.Statement {
	tok := p.current()
	p.advance()
	value := p.parseExpression(precedenceLowest)
	if value == nil {
		return nil
	}
	p.skipNewlines()
	if _, ok := p.expect(token.LBRACE); !ok {
		return nil
	}
	var clauses []ast.CaseClause
	seenDefault := false
	for {
		p.skipSeparators()
		if p.current().Type == token.RBRACE {
			p.advance()
			break
		}
		if p.current().Type == token.EOF {
			p.failAtCurrent("diharapkan '}' tetapi menemukan akhir berkas")
			return nil
		}
		if p.current().Type == token.IDENT && p.current().Literal == "kasus" {
			if seenDefault {
				p.failAtCurrent("'kasus' tidak boleh muncul setelah 'lainnya'")
				return nil
			}
			p.advance()
			var values []ast.Expression
			for {
				expr := p.parseExpression(precedenceLowest)
				if expr == nil {
					return nil
				}
				values = append(values, expr)
				p.skipNewlines()
				if p.current().Type != token.COMMA {
					break
				}
				p.advance()
				p.skipNewlines()
			}
			if _, ok := p.expect(token.LBRACE); !ok {
				return nil
			}
			body, ok := p.parseBlockBodyAfterBrace()
			if !ok {
				return nil
			}
			clauses = append(clauses, ast.CaseClause{Values: values, Body: body})
			continue
		}
		if p.current().Type == token.ELSE || (p.current().Type == token.IDENT && p.current().Literal == "lainnya") {
			if seenDefault {
				p.failAtCurrent("'lainnya' hanya boleh muncul sekali")
				return nil
			}
			seenDefault = true
			p.advance()
			p.skipNewlines()
			if _, ok := p.expect(token.LBRACE); !ok {
				return nil
			}
			body, ok := p.parseBlockBodyAfterBrace()
			if !ok {
				return nil
			}
			clauses = append(clauses, ast.CaseClause{Body: body, Default: true})
			continue
		}
		p.failAtCurrent("diharapkan 'kasus' atau 'lainnya' di dalam pilih tetapi menemukan %s", describeFound(p.current()))
		return nil
	}
	return &ast.SwitchStmt{Base: ast.Base{Token: tok}, Value: value, Clauses: clauses}
}

func (p *Parser) parseBlockBodyAfterBrace() (*ast.BlockStmt, bool) {
	tok := p.tokens[p.pos-1]
	p.depth++
	defer func() { p.depth-- }()
	var statements []ast.Statement
	for {
		p.skipSeparators()
		if p.current().Type == token.RBRACE {
			p.advance()
			return &ast.BlockStmt{Base: ast.Base{Token: tok}, Statements: statements}, true
		}
		if p.current().Type == token.EOF {
			p.failAtCurrent("diharapkan '}' tetapi menemukan akhir berkas")
			return nil, false
		}
		stmt := p.parseStatement()
		if p.hasErrors() {
			return nil, false
		}
		if stmt != nil {
			statements = append(statements, stmt)
		}
		t := p.current().Type
		if t != token.RBRACE && t != token.NEWLINE && t != token.SEMI {
			p.failAtCurrent("diharapkan akhir pernyataan tetapi menemukan %s", describeFound(p.current()))
			return nil, false
		}
	}
}

func (p *Parser) parseDestructurePattern() ast.DestructurePattern {
	tok := p.current()
	switch tok.Type {
	case token.LBRACKET:
		p.advance()
		pattern := &ast.ListPattern{Base: ast.Base{Token: tok}}
		p.skipNewlines()
		if p.current().Type == token.RBRACKET {
			p.advance()
			return pattern
		}
		for {
			if p.current().Type == token.DOT && p.peekToken(1).Type == token.DOT && p.peekToken(2).Type == token.DOT {
				p.advance()
				p.advance()
				p.advance()
				if p.current().Type != token.IDENT {
					p.failAtCurrent("diharapkan nama variabel setelah '...' tetapi menemukan %s", describeFound(p.current())) //nolint:misspell // istilah bahasa Indonesia
					return nil
				}
				rest := p.advance()
				pattern.Rest = &ast.Identifier{Base: ast.Base{Token: rest}, Value: rest.Literal}
				p.skipNewlines()
				if p.current().Type != token.RBRACKET {
					p.failAtCurrent("parameter sisa harus berada di akhir pola daftar")
					return nil
				}
				p.advance()
				return pattern
			}
			if p.current().Type != token.IDENT {
				p.failAtCurrent("diharapkan nama variabel di pola daftar tetapi menemukan %s", describeFound(p.current())) //nolint:misspell // istilah bahasa Indonesia
				return nil
			}
			name := p.advance()
			pattern.Names = append(pattern.Names, &ast.Identifier{Base: ast.Base{Token: name}, Value: name.Literal})
			p.skipNewlines()
			if p.current().Type == token.COMMA {
				p.advance()
				p.skipNewlines()
				if p.current().Type == token.RBRACKET {
					p.advance()
					return pattern
				}
				continue
			}
			if p.current().Type == token.RBRACKET {
				p.advance()
				return pattern
			}
			p.failAtCurrent("diharapkan ',' atau ']' di pola daftar tetapi menemukan %s", describeFound(p.current()))
			return nil
		}
	case token.LBRACE:
		p.advance()
		pattern := &ast.MapPattern{Base: ast.Base{Token: tok}}
		p.skipNewlines()
		if p.current().Type == token.RBRACE {
			p.advance()
			return pattern
		}
		for {
			if p.current().Type != token.STRING || p.current().Raw != "" {
				p.failAtCurrent("kunci pola peta harus berupa teks literal tetapi menemukan %s", describeFound(p.current()))
				return nil
			}
			keyTok := p.advance()
			pattern.Keys = append(pattern.Keys, &ast.StringLit{Base: ast.Base{Token: keyTok}, Value: keyTok.Literal})
			p.skipNewlines()
			if _, ok := p.expect(token.COLON); !ok {
				return nil
			}
			p.skipNewlines()
			if p.current().Type != token.IDENT {
				p.failAtCurrent("diharapkan nama variabel di pola peta tetapi menemukan %s", describeFound(p.current())) //nolint:misspell // istilah bahasa Indonesia
				return nil
			}
			name := p.advance()
			pattern.Names = append(pattern.Names, &ast.Identifier{Base: ast.Base{Token: name}, Value: name.Literal})
			p.skipNewlines()
			if p.current().Type == token.COMMA {
				p.advance()
				p.skipNewlines()
				if p.current().Type == token.RBRACE {
					p.advance()
					return pattern
				}
				continue
			}
			if p.current().Type == token.RBRACE {
				p.advance()
				return pattern
			}
			p.failAtCurrent("diharapkan ',' atau '}' di pola peta tetapi menemukan %s", describeFound(p.current()))
			return nil
		}
	default:
		p.failAtCurrent("diharapkan pola daftar atau peta tetapi menemukan %s", describeFound(tok))
		return nil
	}
}

func patternFromExpression(expr ast.Expression) ast.DestructurePattern {
	switch node := expr.(type) {
	case *ast.ArrayLit:
		pattern := &ast.ListPattern{Base: ast.Base{Token: token.Token{Line: 1, Col: 1}}}
		for _, element := range node.Elements {
			ident, ok := element.(*ast.Identifier)
			if !ok {
				return nil
			}
			pattern.Names = append(pattern.Names, ident)
		}
		return pattern
	case *ast.MapLit:
		pattern := &ast.MapPattern{Base: ast.Base{Token: token.Token{Line: 1, Col: 1}}}
		for _, pair := range node.Pairs {
			key, ok := pair.Key.(*ast.StringLit)
			if !ok || key.Token.Raw != "" {
				return nil
			}
			ident, ok := pair.Value.(*ast.Identifier)
			if !ok {
				return nil
			}
			pattern.Keys = append(pattern.Keys, key)
			pattern.Names = append(pattern.Names, ident)
		}
		return pattern
	default:
		return nil
	}
}

func (p *Parser) parseParamsSpec() ([]*ast.Identifier, []*ast.Param) {
	p.skipNewlines()
	if p.current().Type == token.RPAREN {
		return nil, nil
	}
	var params []*ast.Identifier
	var specs []*ast.Param
	seenDefault := false
	seenVariadic := false
	for {
		variadic := false
		if p.current().Type == token.DOT && p.peekToken(1).Type == token.DOT && p.peekToken(2).Type == token.DOT {
			if seenVariadic {
				p.failAtCurrent("hanya satu parameter variadik yang diperbolehkan")
				return nil, nil
			}
			variadic = true
			p.advance()
			p.advance()
			p.advance()
		}
		if p.current().Type != token.IDENT {
			p.failAtCurrent("diharapkan nama parameter tetapi menemukan %s", describeFound(p.current()))
			return nil, nil
		}
		tok := p.advance()
		ident := &ast.Identifier{Base: ast.Base{Token: tok}, Value: tok.Literal}
		param := &ast.Param{Name: ident, Variadic: variadic}
		if p.current().Type == token.COLON {
			p.advance()
			param.TypeName = p.parseTypeName()
			if p.hasErrors() {
				return nil, nil
			}
		}
		p.skipNewlines()
		switch {
		case variadic:
			if p.current().Type == token.ASSIGN {
				p.failAtCurrent("parameter variadik tidak boleh memiliki nilai default")
				return nil, nil
			}
			seenVariadic = true
		case p.current().Type == token.ASSIGN:
			if seenVariadic {
				p.failAtCurrent("parameter tidak boleh muncul setelah parameter variadik")
				return nil, nil
			}
			p.advance()
			p.skipNewlines()
			defaultExpr := p.parseExpression(precedenceLowest)
			if defaultExpr == nil {
				return nil, nil
			}
			param.Default = defaultExpr
			seenDefault = true
		case seenDefault:
			p.failAtCurrent("parameter wajib tidak boleh berada setelah parameter default")
			return nil, nil
		}
		params = append(params, ident)
		specs = append(specs, param)
		p.skipNewlines()
		if p.current().Type != token.COMMA {
			break
		}
		p.advance()
		p.skipNewlines()
		if p.current().Type == token.RPAREN {
			p.failAtCurrent("diharapkan nama parameter setelah ',' tetapi menemukan ')'")
			return nil, nil
		}
		if seenVariadic {
			p.failAtCurrent("parameter tidak boleh muncul setelah parameter variadik")
			return nil, nil
		}
	}
	return params, specs
}

func (p *Parser) parseStringExpression(tok token.Token) ast.Expression {
	if tok.Raw == "" {
		return &ast.StringLit{Base: ast.Base{Token: tok}, Value: tok.Literal}
	}
	raw := tok.Raw
	var parts []ast.Expression
	var text strings.Builder
	flushText := func() {
		if text.Len() == 0 {
			return
		}
		parts = append(parts, &ast.StringLit{Base: ast.Base{Token: tok}, Value: text.String()})
		text.Reset()
	}
	i := 0
	runes := []rune(raw)
	for i < len(runes) {
		ch := runes[i]
		if ch == '\\' && !tok.Backtick {
			if i+1 >= len(runes) {
				break
			}
			next := runes[i+1]
			if next == '$' {
				text.WriteRune('$')
				i += 2
				continue
			}
			switch next {
			case 'n':
				text.WriteRune('\n')
			case 't':
				text.WriteRune('\t')
			case 'r':
				text.WriteRune('\r')
			case '\\':
				text.WriteRune('\\')
			case '"':
				text.WriteRune('"')
			case '\'':
				text.WriteRune('\'')
			default:
				text.WriteRune('\\')
				text.WriteRune(next)
			}
			i += 2
			continue
		}
		if ch == '$' && i+1 < len(runes) && runes[i+1] == '{' {
			end := matchingBrace(runes, i+2)
			if end < 0 {
				if tok.Backtick {
					text.WriteRune('$')
					i++
					continue
				}
				p.failAt(tok, "interpolasi teks tidak ditutup")
				return nil
			}
			exprSource := strings.TrimSpace(string(runes[i+2 : end]))
			if exprSource == "" {
				if tok.Backtick {
					text.WriteString("${")
					text.WriteRune('}')
					i = end + 1
					continue
				}
				p.failAt(tok, "ekspresi interpolasi tidak boleh kosong")
				return nil
			}
			expr, err := p.parseInterpExpression(exprSource, tok)
			if err != nil {
				if tok.Backtick {
					text.WriteString("${")
					text.WriteString(string(runes[i+2 : end]))
					text.WriteRune('}')
					i = end + 1
					continue
				}
				p.addError(tok, fmt.Sprintf("interpolasi teks tidak valid: %s", err.Error()))
				return nil
			}
			flushText()
			parts = append(parts, expr)
			i = end + 1
			continue
		}
		text.WriteRune(ch)
		i++
	}
	flushText()
	if len(parts) == 1 {
		if lit, ok := parts[0].(*ast.StringLit); ok {
			return lit
		}
	}
	return &ast.InterpString{Base: ast.Base{Token: tok}, Parts: parts}
}

func matchingBrace(runes []rune, start int) int {
	depth := 1
	var quote rune
	escaped := false
	for i := start; i < len(runes); i++ {
		ch := runes[i]
		if quote != 0 {
			if escaped {
				escaped = false
				continue
			}
			if ch == '\\' && quote != '`' {
				escaped = true
				continue
			}
			if ch == quote {
				quote = 0
			}
			continue
		}
		switch ch {
		case '"', '\'', '`':
			quote = ch
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return i
			}
		}
	}
	return -1
}

func (p *Parser) parseInterpExpression(source string, tok token.Token) (ast.Expression, error) {
	sub := New(lexer.New(source))
	sub.SetFilename(p.filename)
	program := sub.ParseProgram()
	if errs := sub.Errors(); len(errs) > 0 {
		return nil, fmt.Errorf("%s", errs[0].Message)
	}
	if len(program.Statements) != 1 {
		return nil, fmt.Errorf("harus berisi satu ekspresi")
	}
	exprStmt, ok := program.Statements[0].(*ast.ExprStmt)
	if !ok {
		return nil, fmt.Errorf("harus berupa ekspresi")
	}
	_ = tok
	return exprStmt.Expression, nil
}

func isKeywordToken(typ token.TokenType) bool {
	switch typ {
	case token.VAR, token.CONST, token.FUNCTION, token.RETURN, token.IF, token.ELSE, token.WHILE, token.FOR, token.IN,
		token.BREAK, token.CONTINUE, token.CLASS, token.SUPER, token.CAMPUR, token.NEW, token.SELF, token.TRY, token.CATCH,
		token.THROW, token.IMPORT, token.TRUE, token.FALSE, token.NIL:
		return true
	default:
		return false
	}
}

func (p *Parser) parseCallArgsNamed() (args []ast.Expression, names []string) {
	p.skipNewlines()
	if p.current().Type == token.RPAREN {
		return nil, nil
	}
	seenNamed := false
	seenNames := make(map[string]bool)
	for {
		argName := ""
		if p.current().Type == token.IDENT && p.peekToken(1).Type == token.ASSIGN {
			argName = p.current().Literal
			if seenNames[argName] {
				p.failAtCurrent("argumen bernama '%s' duplikat", argName)
				return nil, nil
			}
			seenNames[argName] = true
			p.advance()
			p.advance()
			p.skipNewlines()
			seenNamed = true
		} else if seenNamed {
			p.failAtCurrent("argumen posisi tidak boleh muncul setelah argumen bernama")
			return nil, nil
		}
		arg := p.parseExpression(precedenceLowest)
		if arg == nil || p.hasErrors() {
			return nil, nil
		}
		args = append(args, arg)
		names = append(names, argName)
		p.skipNewlines()
		if p.current().Type != token.COMMA {
			break
		}
		p.advance()
		p.skipNewlines()
		if p.current().Type == token.RPAREN {
			p.failAtCurrent("diharapkan argumen setelah ',' tetapi menemukan ')'")
			return nil, nil
		}
	}
	if !seenNamed {
		return args, nil
	}
	return args, names
}
