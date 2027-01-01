package parser

import (
	"github.com/IshikawaUta/IDN-Lang/ast"
	"github.com/IshikawaUta/IDN-Lang/token"
)

func (p *Parser) parseTypeName() string {
	if p.current().Type != token.IDENT {
		p.failAtCurrent("diharapkan nama tipe tetapi menemukan %s", describeFound(p.current()))
		return ""
	}
	tok := p.advance()
	return tok.Literal
}

func (p *Parser) looksLikeTypeDeclaration(word string) bool {
	if p.current().Type != token.IDENT || p.current().Literal != word {
		return false
	}
	if p.peekToken(1).Type != token.IDENT {
		return false
	}
	for i := p.pos + 2; i < len(p.tokens); i++ {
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

func (p *Parser) parseFuncSignature() *ast.FuncStmt {
	tok := p.current()
	if tok.Type != token.FUNCTION {
		p.failAtCurrent("diharapkan 'fungsi' tetapi menemukan %s", describeFound(tok))
		return nil
	}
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
	returnType := ""
	if p.current().Type == token.COLON {
		p.advance()
		returnType = p.parseTypeName()
		if p.hasErrors() {
			return nil
		}
	}
	return &ast.FuncStmt{
		Base:       ast.Base{Token: tok},
		Name:       &ast.Identifier{Base: ast.Base{Token: nameTok}, Value: nameTok.Literal},
		Params:     params,
		ParamSpecs: specs,
		ReturnType: returnType,
	}
}

func (p *Parser) parseInterfaceStmt() ast.Statement {
	tok := p.current()
	p.advance()
	if p.current().Type != token.IDENT {
		p.failAtCurrent("diharapkan nama antarmuka setelah 'antarmuka' tetapi menemukan %s", describeFound(p.current()))
		return nil
	}
	nameTok := p.advance()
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
		if p.current().Type == token.COMMA {
			p.advance()
			continue
		}
		if p.current().Type != token.FUNCTION {
			p.failAtCurrent("diharapkan deklarasi metode 'fungsi' di dalam antarmuka tetapi menemukan %s", describeFound(p.current()))
			return nil
		}
		signature := p.parseFuncSignature()
		if signature == nil || p.hasErrors() {
			return nil
		}
		if p.current().Type == token.LBRACE {
			p.failAtCurrent("antarmuka tidak boleh memiliki badan metode")
			return nil
		}
		if p.current().Type != token.NEWLINE && p.current().Type != token.SEMI && p.current().Type != token.RBRACE && p.current().Type != token.COMMA {
			p.failAtCurrent("diharapkan akhir deklarasi metode tetapi menemukan %s", describeFound(p.current()))
			return nil
		}
		methods = append(methods, signature)
	}
	return &ast.InterfaceStmt{
		Base:    ast.Base{Token: tok},
		Name:    &ast.Identifier{Base: ast.Base{Token: nameTok}, Value: nameTok.Literal},
		Methods: methods,
	}
}

func (p *Parser) parseEnumStmt() ast.Statement {
	tok := p.current()
	p.advance()
	if p.current().Type != token.IDENT {
		p.failAtCurrent("diharapkan nama enum setelah 'enum' tetapi menemukan %s", describeFound(p.current()))
		return nil
	}
	nameTok := p.advance()
	p.skipNewlines()
	if _, ok := p.expect(token.LBRACE); !ok {
		return nil
	}
	var members []*ast.Identifier
	seen := make(map[string]bool)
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
		if p.current().Type != token.IDENT {
			p.failAtCurrent("diharapkan nama anggota enum tetapi menemukan %s", describeFound(p.current()))
			return nil
		}
		memberTok := p.advance()
		if seen[memberTok.Literal] {
			p.failAt(memberTok, "anggota enum '%s' duplikat", memberTok.Literal)
			return nil
		}
		seen[memberTok.Literal] = true
		members = append(members, &ast.Identifier{Base: ast.Base{Token: memberTok}, Value: memberTok.Literal})
		if p.current().Type == token.COMMA {
			p.advance()
			p.skipNewlines()
			continue
		}
		if p.current().Type != token.NEWLINE && p.current().Type != token.SEMI && p.current().Type != token.RBRACE {
			p.failAtCurrent("diharapkan ',' atau '}' setelah anggota enum tetapi menemukan %s", describeFound(p.current()))
			return nil
		}
	}
	return &ast.EnumStmt{
		Base:    ast.Base{Token: tok},
		Name:    &ast.Identifier{Base: ast.Base{Token: nameTok}, Value: nameTok.Literal},
		Members: members,
	}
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
	var fields []*ast.FieldDecl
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
		static, private := false, false
		for p.current().Type == token.IDENT && (p.current().Literal == "statis" || p.current().Literal == "privat") {
			if p.current().Literal == "statis" {
				static = true
			} else {
				private = true
			}
			p.advance()
			p.skipNewlines()
		}
		if p.current().Type == token.FUNCTION { //nolint:gocritic // percabangan dua jenis anggota kelas
			signature := p.parseFuncSignature()
			if signature == nil || p.hasErrors() {
				return nil
			}
			p.skipNewlines()
			body := p.parseFunctionBody()
			if body == nil {
				return nil
			}
			signature.Body = body
			signature.Static = static
			signature.Private = private
			methods = append(methods, signature)
		} else if p.current().Type == token.IDENT {
			fieldTok := p.advance()
			if p.current().Type != token.COLON {
				p.failAtCurrent("diharapkan ':' setelah nama field '%s' tetapi menemukan %s", fieldTok.Literal, describeFound(p.current()))
				return nil
			}
			p.advance()
			typeName := p.parseTypeName()
			if p.hasErrors() {
				return nil
			}
			fields = append(fields, &ast.FieldDecl{
				Base:     ast.Base{Token: fieldTok},
				Name:     &ast.Identifier{Base: ast.Base{Token: fieldTok}, Value: fieldTok.Literal},
				TypeName: typeName,
				Static:   static,
				Private:  private,
			})
		} else {
			p.failAtCurrent("diharapkan definisi metode 'fungsi' di dalam kelas tetapi menemukan %s", describeFound(p.current()))
			return nil
		}
		t := p.current().Type
		modifierNext := t == token.IDENT && (p.current().Literal == "statis" || p.current().Literal == "privat")
		if t != token.RBRACE && t != token.NEWLINE && t != token.SEMI && t != token.FUNCTION && !modifierNext {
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
		Fields:  fields,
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
	for {
		if next := p.nextNonNewline(); next.Type != token.CATCH {
			break
		}
		p.skipNewlines()
		p.advance()
		if _, ok := p.expect(token.LPAREN); !ok {
			return nil
		}
		if p.current().Type != token.IDENT {
			p.failAtCurrent("diharapkan nama variabel error tetapi menemukan %s", describeFound(p.current())) //nolint:misspell // istilah bahasa Indonesia
			return nil
		}
		varTok := p.advance()
		typeName := ""
		if p.current().Type == token.COLON {
			p.advance()
			typeName = p.parseTypeName()
			if p.hasErrors() {
				return nil
			}
		}
		if _, ok := p.expect(token.RPAREN); !ok {
			return nil
		}
		p.skipNewlines()
		catchBody := p.parseBlockStmt()
		if catchBody == nil {
			return nil
		}
		clause := &ast.CatchClause{
			Var:      &ast.Identifier{Base: ast.Base{Token: varTok}, Value: varTok.Literal},
			TypeName: typeName,
			Body:     catchBody,
		}
		stmt.Catches = append(stmt.Catches, clause)
		if stmt.Catch == nil {
			stmt.CatchVar = clause.Var
			stmt.Catch = catchBody
		}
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
	if len(stmt.Catches) == 0 && stmt.Finally == nil {
		p.skipNewlines()
		p.failAtCurrent("diharapkan 'tangkap' tetapi menemukan %s", describeFound(p.current()))
		return nil
	}
	return stmt
}
