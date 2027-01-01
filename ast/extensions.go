package ast

type Param struct {
	Name     *Identifier
	TypeName string
	Default  Expression
	Variadic bool
}

type NamedArg struct {
	Name  *Identifier
	Value Expression
}

type CaseClause struct {
	Values  []Expression
	Body    *BlockStmt
	Default bool
}

type SwitchStmt struct {
	Base
	Value   Expression
	Clauses []CaseClause
}

func (*SwitchStmt) statementNode() {}

type DestructureStmt struct {
	Base
	Const   bool
	Pattern DestructurePattern
	Value   Expression
}

func (*DestructureStmt) statementNode() {}

type DestructurePattern interface {
	patternNode()
}

type ListPattern struct {
	Base
	Names []*Identifier
	Rest  *Identifier
}

func (*ListPattern) patternNode() {}

type MapPattern struct {
	Base
	Keys  []Expression
	Names []*Identifier
}

func (*MapPattern) patternNode() {}

type AssignDestructureStmt struct {
	Base
	Pattern DestructurePattern
	Value   Expression
}

func (*AssignDestructureStmt) statementNode() {}

type InterpString struct {
	Base
	Parts []Expression
}

func (*InterpString) expressionNode() {}

type CompoundAssignStmt struct {
	Base
	Target   Expression
	Operator string
	Value    Expression
}

func (*CompoundAssignStmt) statementNode() {}

type RangeLit struct {
	Base
	Start Expression
	End   Expression
	Step  Expression
}

func (*RangeLit) expressionNode() {}
