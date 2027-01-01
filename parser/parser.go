package parser

import (
	"fmt"
	"strconv"

	"github.com/IshikawaUta/IDN-Lang/ast"
	"github.com/IshikawaUta/IDN-Lang/lexer"
	"github.com/IshikawaUta/IDN-Lang/token"
)

const (
	precedenceLowest = iota
	precedenceOr
	precedenceAnd
	precedenceEquals
	precedenceCompare
	precedenceSum
	precedenceProduct
	precedencePrefix
	precedenceCall
)

const MaxParseDepth = 1000

type SyntaxError struct {
	Filename string
	Line     int
	Col      int
	Message  string
}

func (e *SyntaxError) Error() string {
	filename := e.Filename
	if filename == "" {
		filename = "<input>"
	}
	return fmt.Sprintf("Kesalahan Sintaks pada %s baris %d, kolom %d:\n  %s",
		filename, e.Line, e.Col, e.Message)
}

type Parser struct {
	tokens   []token.Token
	pos      int
	errors   []*SyntaxError
	filename string

	depth      int
	parseDepth int
	inFunction int
	inLoop     int
	inFinally  int
}

func New(l *lexer.Lexer) *Parser {
	p := &Parser{}
	for {
		tok := l.NextToken()
		p.tokens = append(p.tokens, tok)
		if tok.Type == token.EOF {
			break
		}
	}
	return p
}

func (p *Parser) SetFilename(filename string) {
	p.filename = filename
}

func (p *Parser) Errors() []*SyntaxError {
	result := make([]*SyntaxError, len(p.errors))
	copy(result, p.errors)
	return result
}

func (p *Parser) hasErrors() bool {
	return len(p.errors) > 0
}

func (p *Parser) current() token.Token {
	if p.pos >= len(p.tokens) {
		return token.Token{Type: token.EOF}
	}
	return p.tokens[p.pos]
}

func (p *Parser) nextNonNewline() token.Token {
	i := p.pos
	for i < len(p.tokens) && p.tokens[i].Type == token.NEWLINE {
		i++
	}
	if i >= len(p.tokens) {
		return token.Token{Type: token.EOF}
	}
	return p.tokens[i]
}

func (p *Parser) advance() token.Token {
	tok := p.current()
	if p.pos < len(p.tokens)-1 {
		p.pos++
	}
	return tok
}

func (p *Parser) skipNewlines() {
	for p.current().Type == token.NEWLINE {
		p.advance()
	}
}

func (p *Parser) skipSeparators() {
	for {
		t := p.current().Type
		if t != token.NEWLINE && t != token.SEMI {
			return
		}
		p.advance()
	}
}

func (p *Parser) addError(tok token.Token, message string) {
	if p.hasErrors() {
		return
	}
	if tok.Type == token.ILLEGAL {
		message = tok.Literal
	}
	p.errors = append(p.errors, &SyntaxError{
		Filename: p.filename,
		Line:     tok.Line,
		Col:      tok.Col,
		Message:  message,
	})
}

func (p *Parser) failAt(tok token.Token, format string, args ...any) {
	p.addError(tok, fmt.Sprintf(format, args...))
}

func (p *Parser) failAtCurrent(format string, args ...any) {
	p.failAt(p.current(), format, args...)
}

func (p *Parser) expect(typ token.TokenType) (token.Token, bool) {
	tok := p.current()
	if tok.Type != typ {
		p.failAt(tok, "diharapkan %s tetapi menemukan %s", tokenLabel(typ), describeFound(tok))
		return tok, false
	}
	p.advance()
	return tok, true
}

func tokenLabel(typ token.TokenType) string {
	switch typ {
	case token.IDENT:
		return "identifier"
	case token.NUMBER:
		return "angka"
	case token.STRING:
		return "teks"
	case token.EOF:
		return "akhir berkas"
	case token.NEWLINE:
		return "baris baru"
	default:
		return fmt.Sprintf("'%s'", typ)
	}
}

func describeFound(tok token.Token) string {
	switch tok.Type {
	case token.EOF:
		return "akhir berkas"
	case token.NEWLINE:
		return "baris baru"
	case token.ILLEGAL:
		return fmt.Sprintf("'%s'", tok.Literal)
	default:
		if tok.Literal != "" {
			return fmt.Sprintf("'%s'", tok.Literal)
		}
		return fmt.Sprintf("'%s'", tok.Type)
	}
}

func (p *Parser) ParseProgram() *ast.Program {
	program := &ast.Program{}
	for {
		p.skipSeparators()
		if p.current().Type == token.EOF {
			break
		}
		if p.current().Type == token.ILLEGAL {
			p.failAtCurrent("")
			break
		}
		stmt := p.parseStatement()
		if p.hasErrors() {
			break
		}
		if stmt != nil {
			program.Statements = append(program.Statements, stmt)
		}
		t := p.current().Type
		if t != token.EOF && t != token.NEWLINE && t != token.SEMI {
			p.failAtCurrent("diharapkan akhir pernyataan tetapi menemukan %s", describeFound(p.current()))
			break
		}
	}
	return program
}

func (p *Parser) enterParseDepth() bool {
	p.parseDepth++
	if p.parseDepth > MaxParseDepth {
		p.parseDepth--
		p.failAtCurrent("kedalaman parsing melebihi batas maksimum %d", MaxParseDepth)
		return false
	}
	return true
}

func (p *Parser) leaveParseDepth() {
	p.parseDepth--
}

func (p *Parser) parseStatement() ast.Statement {
	if !p.enterParseDepth() {
		return nil
	}
	defer p.leaveParseDepth()
	if p.current().Type == token.ILLEGAL {
		p.failAtCurrent("")
		return nil
	}
	switch p.current().Type {
	case token.VAR:
		return p.parseVarStmt()
	case token.CONST:
		return p.parseConstStmt()
	case token.FUNCTION:
		return p.parseFuncStmt()
	case token.RETURN:
		return p.parseReturnStmt()
	case token.IF:
		return p.parseIfStmt()
	case token.WHILE:
		return p.parseWhileStmt()
	case token.FOR:
		return p.parseForStmt()
	case token.BREAK:
		return p.parseBreakStmt()
	case token.CONTINUE:
		return p.parseContinueStmt()
	case token.CLASS:
		return p.parseClassStmt()
	case token.TRY:
		return p.parseTryStmt()
	case token.THROW:
		return p.parseThrowStmt()
	case token.IMPORT:
		return p.parseImportStmt()
	case token.LBRACE:
		return p.parseBlockStmt()
	default:
		if p.current().Type == token.IDENT && p.current().Literal == "pilih" && p.looksLikeSwitch() {
			return p.parseSwitchStmt()
		}
		return p.parseAssignOrExprStmt()
	}
}

func (p *Parser) parseVarStmt() ast.Statement {
	tok := p.current()
	p.advance()
	if p.current().Type == token.LBRACKET || p.current().Type == token.LBRACE {
		pattern := p.parseDestructurePattern()
		if pattern == nil {
			return nil
		}
		if _, ok := p.expect(token.ASSIGN); !ok {
			return nil
		}
		p.skipNewlines()
		value := p.parseExpression(precedenceLowest)
		if value == nil {
			return nil
		}
		return &ast.DestructureStmt{Base: ast.Base{Token: tok}, Pattern: pattern, Value: value}
	}
	if p.current().Type != token.IDENT {
		p.failAtCurrent("diharapkan nama variabel setelah 'var' tetapi menemukan %s", describeFound(p.current())) //nolint:misspell // istilah bahasa Indonesia
		return nil
	}
	nameTok := p.advance()
	if _, ok := p.expect(token.ASSIGN); !ok {
		return nil
	}
	p.skipNewlines()
	value := p.parseExpression(precedenceLowest)
	if value == nil {
		return nil
	}
	return &ast.VarStmt{
		Base:  ast.Base{Token: tok},
		Name:  &ast.Identifier{Base: ast.Base{Token: nameTok}, Value: nameTok.Literal},
		Value: value,
	}
}

func (p *Parser) parseConstStmt() ast.Statement {
	tok := p.current()
	p.advance()
	if p.current().Type == token.LBRACKET || p.current().Type == token.LBRACE {
		pattern := p.parseDestructurePattern()
		if pattern == nil {
			return nil
		}
		if _, ok := p.expect(token.ASSIGN); !ok {
			return nil
		}
		p.skipNewlines()
		value := p.parseExpression(precedenceLowest)
		if value == nil {
			return nil
		}
		return &ast.DestructureStmt{Base: ast.Base{Token: tok}, Const: true, Pattern: pattern, Value: value}
	}
	if p.current().Type != token.IDENT {
		p.failAtCurrent("diharapkan nama konstanta setelah 'tetap' tetapi menemukan %s", describeFound(p.current()))
		return nil
	}
	nameTok := p.advance()
	if _, ok := p.expect(token.ASSIGN); !ok {
		return nil
	}
	p.skipNewlines()
	value := p.parseExpression(precedenceLowest)
	if value == nil {
		return nil
	}
	return &ast.ConstStmt{
		Base:  ast.Base{Token: tok},
		Name:  &ast.Identifier{Base: ast.Base{Token: nameTok}, Value: nameTok.Literal},
		Value: value,
	}
}

func (p *Parser) parseAssignOrExprStmt() ast.Statement {
	tok := p.current()
	expr := p.parseExpression(precedenceLowest)
	if expr == nil {
		return nil
	}
	if isCompoundAssignToken(p.current().Type) {
		if !isAssignable(expr) {
			p.failAtCurrent("target assignment tidak valid")
			return nil
		}
		opTok := p.advance()
		p.skipNewlines()
		value := p.parseExpression(precedenceLowest)
		if value == nil {
			return nil
		}
		return &ast.CompoundAssignStmt{Base: ast.Base{Token: tok}, Target: expr, Operator: opTok.Literal, Value: value}
	}
	if p.current().Type == token.ASSIGN {
		var pattern ast.DestructurePattern
		if _, ok := expr.(*ast.ArrayLit); ok {
			pattern = patternFromExpression(expr)
		}
		if _, ok := expr.(*ast.MapLit); ok {
			pattern = patternFromExpression(expr)
		}
		if pattern != nil {
			p.advance()
			p.skipNewlines()
			value := p.parseExpression(precedenceLowest)
			if value == nil {
				return nil
			}
			return &ast.AssignDestructureStmt{Base: ast.Base{Token: tok}, Pattern: pattern, Value: value}
		}
		if !isAssignable(expr) {
			p.failAtCurrent("target assignment tidak valid")
			return nil
		}
		p.advance()
		p.skipNewlines()
		value := p.parseExpression(precedenceLowest)
		if value == nil {
			return nil
		}
		return &ast.AssignStmt{Base: ast.Base{Token: tok}, Target: expr, Value: value}
	}
	return &ast.ExprStmt{Base: ast.Base{Token: tok}, Expression: expr}
}

func isAssignable(expr ast.Expression) bool {
	switch expr.(type) {
	case *ast.Identifier, *ast.FieldExpr, *ast.IndexExpr:
		return true
	default:
		return false
	}
}

func (p *Parser) parseReturnStmt() ast.Statement {
	tok := p.current()
	if p.inFinally > 0 {
		p.failAt(tok, "kembalikan tidak boleh digunakan di dalam akhirnya")
		return nil
	}
	if p.inFunction == 0 {
		p.failAt(tok, "kembalikan hanya boleh digunakan di dalam fungsi")
		return nil
	}
	p.advance()
	t := p.current().Type
	if t == token.NEWLINE || t == token.SEMI || t == token.RBRACE || t == token.EOF {
		return &ast.ReturnStmt{Base: ast.Base{Token: tok}}
	}
	value := p.parseExpression(precedenceLowest)
	if value == nil {
		return nil
	}
	return &ast.ReturnStmt{Base: ast.Base{Token: tok}, Value: value}
}

func (p *Parser) parseIfStmt() ast.Statement {
	tok := p.current()
	p.advance()
	p.skipNewlines()
	condition := p.parseExpression(precedenceLowest)
	if condition == nil {
		return nil
	}
	p.skipNewlines()
	consequence := p.parseBlockStmt()
	if consequence == nil {
		return nil
	}
	stmt := &ast.IfStmt{
		Base:        ast.Base{Token: tok},
		Condition:   condition,
		Consequence: consequence,
	}
	if p.nextNonNewline().Type != token.ELSE {
		return stmt
	}
	p.skipNewlines()
	p.advance()
	if p.current().Type == token.IF {
		alternative := p.parseIfStmt()
		if alternative == nil {
			return nil
		}
		stmt.Alternative = alternative
		return stmt
	}
	p.skipNewlines()
	alternative := p.parseBlockStmt()
	if alternative == nil {
		return nil
	}
	stmt.Alternative = alternative
	return stmt
}

func (p *Parser) parseWhileStmt() ast.Statement {
	tok := p.current()
	p.advance()
	p.skipNewlines()
	condition := p.parseExpression(precedenceLowest)
	if condition == nil {
		return nil
	}
	p.skipNewlines()
	p.inLoop++
	body := p.parseBlockStmt()
	p.inLoop--
	if body == nil {
		return nil
	}
	return &ast.WhileStmt{
		Base:      ast.Base{Token: tok},
		Condition: condition,
		Body:      body,
	}
}

func (p *Parser) parseForStmt() ast.Statement {
	tok := p.current()
	p.advance()
	if p.current().Type != token.IDENT {
		p.failAtCurrent("diharapkan nama variabel setelah 'untuk' tetapi menemukan %s", describeFound(p.current())) //nolint:misspell // istilah bahasa Indonesia
		return nil
	}
	varTok := p.advance()
	if _, ok := p.expect(token.IN); !ok {
		return nil
	}
	p.skipNewlines()
	iterable := p.parseExpression(precedenceLowest)
	if iterable == nil {
		return nil
	}
	p.skipNewlines()
	p.inLoop++
	body := p.parseBlockStmt()
	p.inLoop--
	if body == nil {
		return nil
	}
	return &ast.ForStmt{
		Base:     ast.Base{Token: tok},
		Variable: &ast.Identifier{Base: ast.Base{Token: varTok}, Value: varTok.Literal},
		Iterable: iterable,
		Body:     body,
	}
}

func (p *Parser) parseBreakStmt() ast.Statement {
	tok := p.current()
	if p.inFinally > 0 {
		p.failAt(tok, "berhenti tidak boleh digunakan di dalam akhirnya")
		return nil
	}
	if p.inLoop == 0 {
		p.failAt(tok, "berhenti hanya boleh digunakan di dalam perulangan")
		return nil
	}
	p.advance()
	return &ast.BreakStmt{Base: ast.Base{Token: tok}}
}

func (p *Parser) parseContinueStmt() ast.Statement {
	tok := p.current()
	if p.inFinally > 0 {
		p.failAt(tok, "lanjutkan tidak boleh digunakan di dalam akhirnya")
		return nil
	}
	if p.inLoop == 0 {
		p.failAt(tok, "lanjutkan hanya boleh digunakan di dalam perulangan")
		return nil
	}
	p.advance()
	return &ast.ContinueStmt{Base: ast.Base{Token: tok}}
}

func (p *Parser) parseFuncStmt() ast.Statement {
	tok := p.current()
	p.advance()
	if p.current().Type != token.IDENT {
		p.failAtCurrent("diharapkan nama fungsi setelah 'fungsi' tetapi menemukan %s", describeFound(p.current()))
		return nil
	}
	nameTok := p.advance()
	if _, ok := p.expect(token.LPAREN); !ok {
		return nil
	}
	params, specs := p.parseParamsSpec()
	if p.hasErrors() {
		return nil
	}
	if _, ok := p.expect(token.RPAREN); !ok {
		return nil
	}
	p.skipNewlines()
	body := p.parseFunctionBody()
	if body == nil {
		return nil
	}
	return &ast.FuncStmt{
		Base:       ast.Base{Token: tok},
		Name:       &ast.Identifier{Base: ast.Base{Token: nameTok}, Value: nameTok.Literal},
		Params:     params,
		ParamSpecs: specs,
		Body:       body,
	}
}

func (p *Parser) parseFuncLit() ast.Expression {
	tok := p.current()
	p.advance()
	if _, ok := p.expect(token.LPAREN); !ok {
		return nil
	}
	params, specs := p.parseParamsSpec()
	if p.hasErrors() {
		return nil
	}
	if _, ok := p.expect(token.RPAREN); !ok {
		return nil
	}
	p.skipNewlines()
	body := p.parseFunctionBody()
	if body == nil {
		return nil
	}
	return &ast.FuncLit{Base: ast.Base{Token: tok}, Params: params, ParamSpecs: specs, Body: body}
}

func (p *Parser) parseFunctionBody() *ast.BlockStmt {
	oldLoop := p.inLoop
	oldFunction := p.inFunction
	oldFinally := p.inFinally
	p.inLoop = 0
	p.inFunction++
	p.inFinally = 0
	body := p.parseBlockStmt()
	p.inLoop = oldLoop
	p.inFunction = oldFunction
	p.inFinally = oldFinally
	return body
}

func (p *Parser) parseClassStmt() ast.Statement {
	tok := p.current()
	p.advance()
	if p.current().Type != token.IDENT {
		p.failAtCurrent("diharapkan nama kelas setelah 'kelas' tetapi menemukan %s", describeFound(p.current()))
		return nil
	}
	nameTok := p.advance()
	var parent *ast.Identifier
	if p.current().Type == token.SUPER {
		p.advance()
		if p.current().Type != token.IDENT {
			p.failAtCurrent("diharapkan nama kelas induk setelah 'induk' tetapi menemukan %s", describeFound(p.current()))
			return nil
		}
		parentTok := p.advance()
		parent = &ast.Identifier{Base: ast.Base{Token: parentTok}, Value: parentTok.Literal}
	}
	var mixins []*ast.Identifier
	if p.current().Type == token.CAMPUR {
		p.advance()
		for {
			if p.current().Type != token.IDENT {
				p.failAtCurrent("diharapkan nama mixin setelah 'campur' tetapi menemukan %s", describeFound(p.current()))
				return nil
			}
			mixinTok := p.advance()
			mixins = append(mixins, &ast.Identifier{Base: ast.Base{Token: mixinTok}, Value: mixinTok.Literal})
			if p.current().Type != token.COMMA {
				break
			}
			p.advance()
			p.skipNewlines()
		}
	}
	p.skipNewlines()
	if _, ok := p.expect(token.LBRACE); !ok {
		return nil
	}
	var methods []*ast.FuncStmt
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
		if p.current().Type != token.FUNCTION {
			p.failAtCurrent("diharapkan definisi metode 'fungsi' di dalam kelas tetapi menemukan %s", describeFound(p.current()))
			return nil
		}
		stmt := p.parseFuncStmt()
		if p.hasErrors() {
			return nil
		}
		method, ok := stmt.(*ast.FuncStmt)
		if !ok {
			return nil
		}
		methods = append(methods, method)
		t := p.current().Type
		if t != token.RBRACE && t != token.NEWLINE && t != token.SEMI && t != token.FUNCTION {
			p.failAtCurrent("diharapkan akhir pernyataan tetapi menemukan %s", describeFound(p.current()))
			return nil
		}
	}
	return &ast.ClassStmt{
		Base:    ast.Base{Token: tok},
		Name:    &ast.Identifier{Base: ast.Base{Token: nameTok}, Value: nameTok.Literal},
		Parent:  parent,
		Mixins:  mixins,
		Methods: methods,
	}
}

func (p *Parser) parseTryStmt() ast.Statement {
	tok := p.current()
	p.advance()
	p.skipNewlines()
	body := p.parseBlockStmt()
	if body == nil {
		return nil
	}
	stmt := &ast.TryStmt{Base: ast.Base{Token: tok}, Body: body}
	p.skipNewlines()
	if p.current().Type == token.CATCH {
		p.advance()
		if _, ok := p.expect(token.LPAREN); !ok {
			return nil
		}
		if p.current().Type != token.IDENT {
			p.failAtCurrent("diharapkan nama variabel error tetapi menemukan %s", describeFound(p.current())) //nolint:misspell // istilah bahasa Indonesia
			return nil
		}
		varTok := p.advance()
		if _, ok := p.expect(token.RPAREN); !ok {
			return nil
		}
		p.skipNewlines()
		catch := p.parseBlockStmt()
		if catch == nil {
			return nil
		}
		stmt.CatchVar = &ast.Identifier{Base: ast.Base{Token: varTok}, Value: varTok.Literal}
		stmt.Catch = catch
	}
	if p.looksLikeFinally() {
		p.skipNewlines()
		p.advance()
		p.skipNewlines()
		p.inFinally++
		finally := p.parseBlockStmt()
		p.inFinally--
		if finally == nil {
			return nil
		}
		stmt.Finally = finally
	}
	if stmt.Catch == nil && stmt.Finally == nil {
		p.failAtCurrent("diharapkan 'tangkap' tetapi menemukan %s", describeFound(p.current()))
		return nil
	}
	return stmt
}

func (p *Parser) parseThrowStmt() ast.Statement {
	tok := p.current()
	p.advance()
	t := p.current().Type
	if t == token.NEWLINE || t == token.SEMI || t == token.RBRACE || t == token.EOF {
		p.failAtCurrent("diharapkan ekspresi setelah 'lempar' tetapi menemukan %s", describeFound(p.current()))
		return nil
	}
	value := p.parseExpression(precedenceLowest)
	if value == nil {
		return nil
	}
	return &ast.ThrowStmt{Base: ast.Base{Token: tok}, Value: value}
}

func (p *Parser) parseImportStmt() ast.Statement {
	tok := p.current()
	if p.depth > 0 {
		p.failAt(tok, "impor hanya boleh dilakukan di tingkat atas")
		return nil
	}
	p.advance()
	if p.current().Type != token.STRING {
		p.failAtCurrent("diharapkan path modul berupa teks tetapi menemukan %s", describeFound(p.current()))
		return nil
	}
	path := p.current().Literal
	p.advance()
	if path == "" {
		p.failAt(tok, "path modul tidak boleh kosong")
		return nil
	}
	return &ast.ImportStmt{Base: ast.Base{Token: tok}, Path: path}
}

func (p *Parser) parseBlockStmt() *ast.BlockStmt {
	tok := p.current()
	if tok.Type != token.LBRACE {
		p.failAtCurrent("diharapkan '{' tetapi menemukan %s", describeFound(tok))
		return nil
	}
	p.advance()
	p.depth++
	defer func() { p.depth-- }()

	var statements []ast.Statement
	for {
		p.skipSeparators()
		if p.current().Type == token.RBRACE {
			p.advance()
			return &ast.BlockStmt{Base: ast.Base{Token: tok}, Statements: statements}
		}
		if p.current().Type == token.EOF {
			p.failAtCurrent("diharapkan '}' tetapi menemukan akhir berkas")
			return nil
		}
		if p.current().Type == token.ILLEGAL {
			p.failAtCurrent("")
			return nil
		}
		stmt := p.parseStatement()
		if p.hasErrors() {
			return nil
		}
		if stmt != nil {
			statements = append(statements, stmt)
		}
		t := p.current().Type
		if t != token.RBRACE && t != token.NEWLINE && t != token.SEMI {
			p.failAtCurrent("diharapkan akhir pernyataan tetapi menemukan %s", describeFound(p.current()))
			return nil
		}
	}
}

func (p *Parser) parseExpression(precedence int) ast.Expression {
	if !p.enterParseDepth() {
		return nil
	}
	defer p.leaveParseDepth()
	left := p.parsePrefix()
	if left == nil || p.hasErrors() {
		return nil
	}
	for !p.hasErrors() {
		if p.current().Type == token.NEWLINE {
			if !p.newlineContinuesExpression() {
				break
			}
			p.skipNewlines()
		}
		currentPrecedence := precedenceOf(p.current().Type)
		if currentPrecedence <= precedence {
			break
		}
		left = p.parseInfix(left, currentPrecedence)
		if left == nil || p.hasErrors() {
			return nil
		}
	}
	return left
}

func (p *Parser) newlineContinuesExpression() bool {
	tok := p.nextNonNewline()
	switch tok.Type {
	case token.OR, token.AND, token.EQ, token.NOT_EQ,
		token.LT, token.GT, token.LE, token.GE,
		token.PLUS, token.MINUS, token.ASTERISK, token.SLASH, token.PERCENT:
		return true
	default:
		return false
	}
}

func precedenceOf(typ token.TokenType) int {
	switch typ {
	case token.OR:
		return precedenceOr
	case token.AND:
		return precedenceAnd
	case token.EQ, token.NOT_EQ:
		return precedenceEquals
	case token.LT, token.GT, token.LE, token.GE:
		return precedenceCompare
	case token.PLUS, token.MINUS:
		return precedenceSum
	case token.ASTERISK, token.SLASH, token.PERCENT:
		return precedenceProduct
	case token.LPAREN, token.LBRACKET, token.DOT:
		return precedenceCall
	default:
		return precedenceLowest
	}
}

func (p *Parser) parsePrefix() ast.Expression {
	tok := p.current()
	if tok.Type == token.ILLEGAL {
		p.failAt(tok, "")
		return nil
	}
	switch tok.Type {
	case token.IDENT:
		p.advance()
		return &ast.Identifier{Base: ast.Base{Token: tok}, Value: tok.Literal}
	case token.NUMBER:
		value, err := strconv.ParseFloat(tok.Literal, 64)
		if err != nil {
			p.failAt(tok, "angka tidak valid '%s'", tok.Literal)
			return nil
		}
		p.advance()
		return &ast.NumberLit{Base: ast.Base{Token: tok}, Value: value}
	case token.STRING:
		p.advance()
		return p.parseStringExpression(tok)
	case token.TRUE:
		p.advance()
		return &ast.BoolLit{Base: ast.Base{Token: tok}, Value: true}
	case token.FALSE:
		p.advance()
		return &ast.BoolLit{Base: ast.Base{Token: tok}, Value: false}
	case token.NIL:
		p.advance()
		return &ast.NilLit{Base: ast.Base{Token: tok}}
	case token.LPAREN:
		p.advance()
		p.skipNewlines()
		expr := p.parseExpression(precedenceLowest)
		if expr == nil {
			return nil
		}
		p.skipNewlines()
		if _, ok := p.expect(token.RPAREN); !ok {
			return nil
		}
		return expr
	case token.LBRACKET:
		return p.parseArrayLit()
	case token.LBRACE:
		return p.parseMapLit()
	case token.FUNCTION:
		return p.parseFuncLit()
	case token.BANG, token.MINUS:
		p.advance()
		p.skipNewlines()
		right := p.parseExpression(precedencePrefix)
		if right == nil {
			return nil
		}
		return &ast.PrefixExpr{
			Base:     ast.Base{Token: tok},
			Operator: tok.Literal,
			Right:    right,
		}
	case token.NEW:
		return p.parseNewExpr()
	case token.SELF:
		p.advance()
		return &ast.SelfExpr{Base: ast.Base{Token: tok}}
	case token.SUPER:
		p.advance()
		return &ast.SuperExpr{Base: ast.Base{Token: tok}}
	default:
		p.failAt(tok, "diharapkan ekspresi tetapi menemukan %s", describeFound(tok))
		return nil
	}
}

func (p *Parser) parseInfix(left ast.Expression, precedence int) ast.Expression {
	tok := p.current()
	switch tok.Type {
	case token.LPAREN:
		p.advance()
		args, names := p.parseCallArgsNamed()
		if p.hasErrors() {
			return nil
		}
		if _, ok := p.expect(token.RPAREN); !ok {
			return nil
		}
		return &ast.CallExpr{Base: ast.Base{Token: tok}, Function: left, Args: args, ArgNames: names}
	case token.LBRACKET:
		p.advance()
		p.skipNewlines()
		index := p.parseExpression(precedenceLowest)
		if index == nil {
			return nil
		}
		p.skipNewlines()
		if _, ok := p.expect(token.RBRACKET); !ok {
			return nil
		}
		return &ast.IndexExpr{Base: ast.Base{Token: tok}, Left: left, Index: index}
	case token.DOT:
		p.advance()
		if p.current().Type != token.IDENT && !isKeywordToken(p.current().Type) {
			p.failAtCurrent("diharapkan nama field setelah '.' tetapi menemukan %s", describeFound(p.current()))
			return nil
		}
		fieldTok := p.advance()
		return &ast.FieldExpr{Base: ast.Base{Token: tok}, Object: left, Field: fieldTok.Literal}
	default:
		p.advance()
		p.skipNewlines()
		right := p.parseExpression(precedence)
		if right == nil {
			return nil
		}
		return &ast.InfixExpr{
			Base:     ast.Base{Token: tok},
			Left:     left,
			Operator: tok.Literal,
			Right:    right,
		}
	}
}

func (p *Parser) parseArrayLit() ast.Expression {
	tok := p.current()
	p.advance()
	p.skipNewlines()
	if p.current().Type == token.RBRACKET {
		p.advance()
		return &ast.ArrayLit{Base: ast.Base{Token: tok}}
	}
	var elements []ast.Expression
	for {
		elem := p.parseExpression(precedenceLowest)
		if elem == nil {
			return nil
		}
		elements = append(elements, elem)
		p.skipNewlines()
		switch p.current().Type {
		case token.COMMA:
			p.advance()
			p.skipNewlines()
			if p.current().Type == token.RBRACKET {
				p.advance()
				return &ast.ArrayLit{Base: ast.Base{Token: tok}, Elements: elements}
			}
		case token.RBRACKET:
			p.advance()
			return &ast.ArrayLit{Base: ast.Base{Token: tok}, Elements: elements}
		default:
			p.failAtCurrent("diharapkan ',' atau ']' tetapi menemukan %s", describeFound(p.current()))
			return nil
		}
	}
}

func (p *Parser) parseMapLit() ast.Expression {
	tok := p.current()
	p.advance()
	p.skipNewlines()
	if p.current().Type == token.RBRACE {
		p.advance()
		return &ast.MapLit{Base: ast.Base{Token: tok}}
	}
	var pairs []ast.MapPair
	for {
		key := p.parseExpression(precedenceLowest)
		if key == nil {
			return nil
		}
		p.skipNewlines()
		if _, ok := p.expect(token.COLON); !ok {
			return nil
		}
		p.skipNewlines()
		value := p.parseExpression(precedenceLowest)
		if value == nil {
			return nil
		}
		pairs = append(pairs, ast.MapPair{Key: key, Value: value})
		p.skipNewlines()
		switch p.current().Type {
		case token.COMMA:
			p.advance()
			p.skipNewlines()
			if p.current().Type == token.RBRACE {
				p.advance()
				return &ast.MapLit{Base: ast.Base{Token: tok}, Pairs: pairs}
			}
		case token.RBRACE:
			p.advance()
			return &ast.MapLit{Base: ast.Base{Token: tok}, Pairs: pairs}
		default:
			p.failAtCurrent("diharapkan ',' atau '}' tetapi menemukan %s", describeFound(p.current()))
			return nil
		}
	}
}

func (p *Parser) parseNewExpr() ast.Expression {
	tok := p.current()
	p.advance()
	if p.current().Type != token.IDENT {
		p.failAtCurrent("diharapkan nama kelas setelah 'baru' tetapi menemukan %s", describeFound(p.current()))
		return nil
	}
	classTok := p.advance()
	var classExpr ast.Expression = &ast.Identifier{Base: ast.Base{Token: classTok}, Value: classTok.Literal}
	for p.current().Type == token.DOT {
		dot := p.advance()
		if p.current().Type != token.IDENT && !isKeywordToken(p.current().Type) {
			p.failAtCurrent("diharapkan nama field setelah '.' tetapi menemukan %s", describeFound(p.current()))
			return nil
		}
		fieldTok := p.advance()
		classExpr = &ast.FieldExpr{Base: ast.Base{Token: dot}, Object: classExpr, Field: fieldTok.Literal}
	}
	if _, ok := p.expect(token.LPAREN); !ok {
		return nil
	}
	args, names := p.parseCallArgsNamed()
	if p.hasErrors() {
		return nil
	}
	if _, ok := p.expect(token.RPAREN); !ok {
		return nil
	}
	return &ast.NewExpr{Base: ast.Base{Token: tok}, Class: classExpr, Args: args, ArgNames: names}
}
