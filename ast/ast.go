package ast

import "github.com/IshikawaUta/IDN-Lang/token"

type Node interface {
	TokenLiteral() string
	Pos() (line, col int)
}

type Statement interface {
	Node
	statementNode()
}

type Expression interface {
	Node
	expressionNode()
}

type Base struct {
	Token token.Token
}

func (b Base) TokenLiteral() string {
	return b.Token.Literal
}

func (b Base) Pos() (line, col int) {
	return b.Token.Line, b.Token.Col
}

type Program struct {
	Statements []Statement
}

func (p *Program) TokenLiteral() string {
	if len(p.Statements) == 0 {
		return ""
	}
	return p.Statements[0].TokenLiteral()
}

func (p *Program) Pos() (line, col int) {
	if len(p.Statements) == 0 {
		return 1, 1
	}
	return p.Statements[0].Pos()
}

type VarStmt struct {
	Base
	Name     *Identifier
	TypeName string
	Value    Expression
}

func (*VarStmt) statementNode() {}

type ConstStmt struct {
	Base
	Name     *Identifier
	TypeName string
	Value    Expression
}

func (*ConstStmt) statementNode() {}

type AssignStmt struct {
	Base
	Target Expression
	Value  Expression
}

func (*AssignStmt) statementNode() {}

type IfStmt struct {
	Base
	Condition   Expression
	Consequence *BlockStmt
	Alternative Statement
}

func (*IfStmt) statementNode() {}

type WhileStmt struct {
	Base
	Condition Expression
	Body      *BlockStmt
}

func (*WhileStmt) statementNode() {}

type ForStmt struct {
	Base
	Variable *Identifier
	Iterable Expression
	Body     *BlockStmt
}

func (*ForStmt) statementNode() {}

type BreakStmt struct {
	Base
}

func (*BreakStmt) statementNode() {}

type ContinueStmt struct {
	Base
}

func (*ContinueStmt) statementNode() {}

type ReturnStmt struct {
	Base
	Value Expression
}

func (*ReturnStmt) statementNode() {}

type FuncStmt struct {
	Base
	Name       *Identifier
	Params     []*Identifier
	ParamSpecs []*Param
	Body       *BlockStmt
	Static     bool
	Private    bool
	ReturnType string
}

func (*FuncStmt) statementNode() {}

type ClassStmt struct {
	Base
	Name    *Identifier
	Parent  *Identifier
	Mixins  []*Identifier
	Methods []*FuncStmt
	Fields  []*FieldDecl
}

func (*ClassStmt) statementNode() {}

type TryStmt struct {
	Base
	Body     *BlockStmt
	CatchVar *Identifier
	Catch    *BlockStmt
	Catches  []*CatchClause
	Finally  *BlockStmt
}

func (*TryStmt) statementNode() {}

type ThrowStmt struct {
	Base
	Value Expression
}

func (*ThrowStmt) statementNode() {}

type ImportStmt struct {
	Base
	Path string
}

func (*ImportStmt) statementNode() {}

type ExprStmt struct {
	Base
	Expression Expression
}

func (*ExprStmt) statementNode() {}

type BlockStmt struct {
	Base
	Statements []Statement
}

func (*BlockStmt) statementNode() {}

type Identifier struct {
	Base
	Value string
}

func (*Identifier) expressionNode() {}

type NumberLit struct {
	Base
	Value    float64
	IntValue int64
	IsInt    bool
}

func (*NumberLit) expressionNode() {}

type StringLit struct {
	Base
	Value string
}

func (*StringLit) expressionNode() {}

type BoolLit struct {
	Base
	Value bool
}

func (*BoolLit) expressionNode() {}

type NilLit struct {
	Base
}

func (*NilLit) expressionNode() {}

type ArrayLit struct {
	Base
	Elements []Expression
}

func (*ArrayLit) expressionNode() {}

type MapPair struct {
	Key   Expression
	Value Expression
}

type MapLit struct {
	Base
	Pairs []MapPair
}

func (*MapLit) expressionNode() {}

type PrefixExpr struct {
	Base
	Operator string
	Right    Expression
}

func (*PrefixExpr) expressionNode() {}

type InfixExpr struct {
	Base
	Left     Expression
	Operator string
	Right    Expression
}

func (*InfixExpr) expressionNode() {}

type CallExpr struct {
	Base
	Function Expression
	Args     []Expression
	ArgNames []string
}

func (*CallExpr) expressionNode() {}

type IndexExpr struct {
	Base
	Left  Expression
	Index Expression
}

func (*IndexExpr) expressionNode() {}

type FieldExpr struct {
	Base
	Object Expression
	Field  string
}

func (*FieldExpr) expressionNode() {}

type NewExpr struct {
	Base
	Class    Expression
	Args     []Expression
	ArgNames []string
}

func (*NewExpr) expressionNode() {}

type FuncLit struct {
	Base
	Params     []*Identifier
	ParamSpecs []*Param
	Body       *BlockStmt
	ReturnType string
}

func (*FuncLit) expressionNode() {}

type SelfExpr struct {
	Base
}

func (*SelfExpr) expressionNode() {}

type SuperExpr struct {
	Base
}

func (*SuperExpr) expressionNode() {}
