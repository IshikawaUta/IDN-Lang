package ast

type InterfaceStmt struct {
	Base
	Name    *Identifier
	Methods []*FuncStmt
}

func (*InterfaceStmt) statementNode() {}

type EnumStmt struct {
	Base
	Name    *Identifier
	Members []*Identifier
}

func (*EnumStmt) statementNode() {}

type FieldDecl struct {
	Base
	Name     *Identifier
	TypeName string
	Static   bool
	Private  bool
}

type CatchClause struct {
	Var      *Identifier
	TypeName string
	Body     *BlockStmt
}
