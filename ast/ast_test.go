package ast

import (
	"testing"

	"github.com/IshikawaUta/IDN-Lang/token"
)

func TestProgramEmptyPosAndLiteral(t *testing.T) {
	program := &Program{}
	if got := program.TokenLiteral(); got != "" {
		t.Fatalf("TokenLiteral() = %q, want empty", got)
	}
	line, col := program.Pos()
	if line != 1 || col != 1 {
		t.Fatalf("Pos() = (%d, %d), want (1, 1)", line, col)
	}
}

func TestProgramDelegatesToFirstStatement(t *testing.T) {
	lit := &NumberLit{
		Base:  Base{Token: token.Token{Type: token.NUMBER, Literal: "1", Line: 2, Col: 3}},
		Value: 1,
	}
	stmt := &ExprStmt{
		Base:       Base{Token: token.Token{Type: token.NUMBER, Literal: "1", Line: 2, Col: 3}},
		Expression: lit,
	}
	program := &Program{Statements: []Statement{stmt}}
	if got := program.TokenLiteral(); got != "1" {
		t.Fatalf("TokenLiteral() = %q, want 1", got)
	}
	line, col := program.Pos()
	if line != 2 || col != 3 {
		t.Fatalf("Pos() = (%d, %d), want (2, 3)", line, col)
	}
	if got := lit.TokenLiteral(); got != "1" {
		t.Fatalf("node TokenLiteral() = %q", got)
	}
	line, col = lit.Pos()
	if line != 2 || col != 3 {
		t.Fatalf("node Pos() = (%d, %d)", line, col)
	}
}
