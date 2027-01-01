package vm

import (
	"github.com/IshikawaUta/IDN-Lang/ast"
)

func typeValue(typeName string) any {
	if typeName == "" {
		return nil
	}
	return typeName
}

func argNamesValue(names []string) any {
	for _, name := range names {
		if name != "" {
			return names
		}
	}
	return nil
}

func compileCompoundAssign(code *chunk, stmt *ast.CompoundAssignStmt) {
	operator := stmt.Operator[:len(stmt.Operator)-1]
	switch target := stmt.Target.(type) {
	case *ast.Identifier:
		compileExpression(code, target)
		compileExpression(code, stmt.Value)
		code.emit(opInfix, positionOf(stmt), 0, 0, operator)
		code.emit(opSet, positionOf(target), code.addName(target.Value), 0, nil)
	case *ast.FieldExpr:
		compileExpression(code, target.Object)
		rhs := &chunk{}
		compileExpression(rhs, stmt.Value)
		code.emit(opCompoundField, positionOf(target), code.addName(target.Field), 0, &compoundData{
			operator:  operator,
			rhs:       rhs,
			field:     target.Field,
			targetPos: positionOf(target),
			stmtPos:   positionOf(stmt),
		})
	case *ast.IndexExpr:
		compileExpression(code, target.Left)
		code.emit(opCheckSetIndexContainer, positionOf(target), 0, 0, nil)
		compileExpression(code, target.Index)
		rhs := &chunk{}
		compileExpression(rhs, stmt.Value)
		code.emit(opCompoundIndex, positionOf(target.Index), 0, 0, &compoundData{
			operator:  operator,
			rhs:       rhs,
			targetPos: positionOf(target),
			indexPos:  positionOf(target.Index),
			stmtPos:   positionOf(stmt),
		})
	default:
		code.emit(opcode(255), positionOf(stmt.Target), 0, 0, nil)
	}
}

func compileSwitch(code *chunk, stmt *ast.SwitchStmt) {
	compileExpression(code, stmt.Value)
	data := &switchData{}
	for _, clause := range stmt.Clauses {
		compiled := switchClause{defaultClause: clause.Default}
		for _, value := range clause.Values {
			valueChunk := &chunk{}
			compileExpression(valueChunk, value)
			compiled.values = append(compiled.values, valueChunk)
		}
		if clause.Body != nil {
			compiled.body = compileStatementsChunk(clause.Body.Statements)
		} else {
			compiled.body = &chunk{}
		}
		data.clauses = append(data.clauses, compiled)
	}
	code.emit(opSwitch, positionOf(stmt), 0, 0, data)
}
