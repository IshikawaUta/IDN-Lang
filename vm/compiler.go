package vm

import (
	"github.com/IshikawaUta/IDN-Lang/ast"
	"github.com/IshikawaUta/IDN-Lang/object"
)

func compileProgram(program *ast.Program) *chunk {
	code := &chunk{}
	if program == nil {
		return code
	}
	compileStatements(code, program.Statements)
	return code
}

func compileFunction(name string, params []*ast.Identifier, specs []*ast.Param, body *ast.BlockStmt) *functionData {
	code := &chunk{}
	if body != nil {
		compileStatements(code, body.Statements)
	}
	data := &functionData{name: name, params: params, paramSpecs: specs, body: body, chunk: code}
	for _, spec := range specs {
		if spec.Default != nil {
			defaultChunk := &chunk{}
			compileExpression(defaultChunk, spec.Default)
			data.defaultChunks = append(data.defaultChunks, defaultChunk)
		} else {
			data.defaultChunks = append(data.defaultChunks, nil)
		}
	}
	return data
}

func compileStatements(code *chunk, statements []ast.Statement) {
	for _, statement := range statements {
		compileStatement(code, statement)
	}
}

func compileStatement(code *chunk, node ast.Statement) {
	if node == nil {
		return
	}
	pos := positionOf(node)
	switch stmt := node.(type) {
	case *ast.VarStmt:
		compileExpression(code, stmt.Value)
		code.emit(opDefine, positionOf(stmt.Name), code.addName(stmt.Name.Value), 0, typeValue(stmt.TypeName))
	case *ast.ConstStmt:
		compileExpression(code, stmt.Value)
		code.emit(opDefineConst, positionOf(stmt.Name), code.addName(stmt.Name.Value), 0, typeValue(stmt.TypeName))
	case *ast.AssignStmt:
		compileAssignment(code, stmt)
	case *ast.CompoundAssignStmt:
		compileCompoundAssign(code, stmt)
	case *ast.DestructureStmt:
		compileExpression(code, stmt.Value)
		mode := 0
		if stmt.Const {
			mode = 1
		}
		code.emit(opDestructure, pos, 0, 0, &destructureData{pattern: stmt.Pattern, mode: mode})
	case *ast.AssignDestructureStmt:
		compileExpression(code, stmt.Value)
		code.emit(opDestructure, pos, 0, 0, &destructureData{pattern: stmt.Pattern, mode: 2})
	case *ast.SwitchStmt:
		compileSwitch(code, stmt)
	case *ast.IfStmt:
		compileIf(code, stmt)
	case *ast.WhileStmt:
		compileWhile(code, stmt)
	case *ast.ForStmt:
		compileFor(code, stmt)
	case *ast.BreakStmt:
		code.emit(opBreak, pos, 0, 0, nil)
	case *ast.ContinueStmt:
		code.emit(opContinue, pos, 0, 0, nil)
	case *ast.ReturnStmt:
		if stmt.Value == nil {
			code.emit(opNil, pos, 0, 0, nil)
		} else {
			compileExpression(code, stmt.Value)
		}
		code.emit(opReturn, pos, 0, 0, nil)
	case *ast.FuncStmt:
		data := compileFunction(stmt.Name.Value, stmt.Params, stmt.ParamSpecs, stmt.Body)
		data.returnType = stmt.ReturnType
		data.static = stmt.Static
		data.private = stmt.Private
		code.emit(opFunc, pos, 0, 0, data)
		code.emit(opDefine, positionOf(stmt.Name), code.addName(stmt.Name.Value), 0, nil)
	case *ast.InterfaceStmt:
		data := &interfaceData{name: stmt.Name.Value}
		for _, method := range stmt.Methods {
			arity := len(method.Params)
			if len(method.ParamSpecs) > 0 {
				arity = len(method.ParamSpecs)
			}
			paramTypes := make([]string, arity)
			for i := 0; i < arity && i < len(method.ParamSpecs); i++ {
				paramTypes[i] = method.ParamSpecs[i].TypeName
			}
			data.methods = append(data.methods, object.InterfaceMethod{
				Name:       method.Name.Value,
				Arity:      arity,
				ParamTypes: paramTypes,
				ReturnType: method.ReturnType,
			})
		}
		code.emit(opInterface, pos, 0, 0, data)
	case *ast.EnumStmt:
		members := make([]string, len(stmt.Members))
		for i, member := range stmt.Members {
			members[i] = member.Value
		}
		code.emit(opEnum, pos, 0, 0, &enumData{name: stmt.Name.Value, members: members})
	case *ast.ClassStmt:
		code.emit(opClass, pos, 0, 0, compileClass(stmt))
		code.emit(opDefine, positionOf(stmt.Name), code.addName(stmt.Name.Value), 0, nil)
	case *ast.TryStmt:
		compileTry(code, stmt)
	case *ast.ThrowStmt:
		compileExpression(code, stmt.Value)
		code.emit(opThrow, pos, 0, 0, nil)
	case *ast.ImportStmt:
		code.emit(opImport, pos, 0, 0, stmt.Path)
	case *ast.ExprStmt:
		compileExpression(code, stmt.Expression)
	case *ast.BlockStmt:
		code.emit(opBlock, pos, 0, 0, compileStatementsChunk(stmt.Statements))
	default:
		code.emit(opcode(255), pos, 0, 0, nil)
	}
}

func compileAssignment(code *chunk, stmt *ast.AssignStmt) {
	switch target := stmt.Target.(type) {
	case *ast.Identifier:
		compileExpression(code, stmt.Value)
		code.emit(opSet, positionOf(target), code.addName(target.Value), 0, nil)
	case *ast.FieldExpr:
		compileExpression(code, target.Object)
		code.emit(opCheckSetField, positionOf(target), code.addName(target.Field), 0, nil)
		compileExpression(code, stmt.Value)
		code.emit(opSetField, positionOf(target), code.addName(target.Field), 0, nil)
	case *ast.IndexExpr:
		compileExpression(code, target.Left)
		code.emit(opCheckSetIndexContainer, positionOf(target), 0, 0, nil)
		compileExpression(code, target.Index)
		code.emit(opCheckSetIndexKey, positionOf(target.Index), 0, 0, nil)
		compileExpression(code, stmt.Value)
		code.emit(opSetIndex, positionOf(target.Index), 0, 0, nil)
	default:
		code.emit(opcode(255), positionOf(stmt.Target), 0, 0, nil)
	}
}

func compileIf(code *chunk, stmt *ast.IfStmt) {
	compileExpression(code, stmt.Condition)
	data := &ifData{}
	if stmt.Consequence != nil {
		data.consequence = compileStatementsChunk(stmt.Consequence.Statements)
	}
	if stmt.Alternative != nil {
		alternative := &chunk{}
		compileStatement(alternative, stmt.Alternative)
		data.alternative = alternative
	}
	code.emit(opIf, positionOf(stmt), 0, 0, data)
}

func compileWhile(code *chunk, stmt *ast.WhileStmt) {
	data := &whileData{condition: &chunk{}, body: &chunk{}}
	compileExpression(data.condition, stmt.Condition)
	if stmt.Body != nil {
		compileStatements(data.body, stmt.Body.Statements)
	}
	code.emit(opWhile, positionOf(stmt), 0, 0, data)
}

func compileFor(code *chunk, stmt *ast.ForStmt) {
	data := &forData{iterable: &chunk{}, body: &chunk{}, variable: stmt.Variable.Value, iterablePos: positionOf(stmt.Iterable)}
	compileExpression(data.iterable, stmt.Iterable)
	if stmt.Body != nil {
		compileStatements(data.body, stmt.Body.Statements)
	}
	code.emit(opFor, positionOf(stmt), 0, 0, data)
}

func compileTry(code *chunk, stmt *ast.TryStmt) {
	data := &tryData{body: &chunk{}, catch: &chunk{}}
	if stmt.CatchVar != nil {
		data.variable = stmt.CatchVar.Value
	}
	if stmt.Body != nil {
		compileStatements(data.body, stmt.Body.Statements)
	}
	if len(stmt.Catches) > 0 {
		for _, clause := range stmt.Catches {
			chunk := &chunk{}
			if clause.Body != nil {
				compileStatements(chunk, clause.Body.Statements)
			}
			variable := ""
			if clause.Var != nil {
				variable = clause.Var.Value
			}
			varPos := positionOf(clause.Var)
			data.catches = append(data.catches, tryCatchData{variable: variable, typeName: clause.TypeName, varPos: varPos, chunk: chunk})
		}
		data.hasCatch = true
	} else if stmt.Catch != nil {
		data.hasCatch = true
		compileStatements(data.catch, stmt.Catch.Statements)
	}
	if stmt.Finally != nil {
		data.finally = &chunk{}
		compileStatements(data.finally, stmt.Finally.Statements)
	}
	code.emit(opTry, positionOf(stmt), 0, 0, data)
}

func compileClass(stmt *ast.ClassStmt) *classData {
	data := &classData{
		name:        stmt.Name.Value,
		mixins:      make([]namedPosition, 0, len(stmt.Mixins)),
		methods:     make(map[string]*functionData, len(stmt.Methods)),
		methodOrder: make([]string, 0, len(stmt.Methods)),
	}
	for _, field := range stmt.Fields {
		data.fields = append(data.fields, fieldData{
			name:     field.Name.Value,
			typeName: field.TypeName,
			static:   field.Static,
			private:  field.Private,
		})
	}
	if stmt.Parent != nil {
		data.parent = stmt.Parent.Value
		data.parentPos = positionOf(stmt.Parent)
		data.hasParent = true
	}
	for _, mixin := range stmt.Mixins {
		data.mixins = append(data.mixins, namedPosition{name: mixin.Value, pos: positionOf(mixin)})
	}
	for _, method := range stmt.Methods {
		name := method.Name.Value
		compiled := compileFunction(name, method.Params, method.ParamSpecs, method.Body)
		compiled.returnType = method.ReturnType
		compiled.static = method.Static
		compiled.private = method.Private
		if method.Static {
			if data.staticMethods == nil {
				data.staticMethods = make(map[string]*functionData)
			}
			data.staticMethods[name] = compiled
			data.staticMethodOrder = append(data.staticMethodOrder, name)
		} else {
			data.methods[name] = compiled
			data.methodOrder = append(data.methodOrder, name)
		}
	}
	return data
}

func compileStatementsChunk(statements []ast.Statement) *chunk {
	code := &chunk{}
	compileStatements(code, statements)
	return code
}

func compileExpression(code *chunk, node ast.Expression) {
	if node == nil {
		code.emit(opNil, position{line: 1, col: 1}, 0, 0, nil)
		return
	}
	pos := positionOf(node)
	if value, ok := foldConstantExpression(node); ok {
		code.emit(opConstant, pos, code.addConstant(value), 0, nil)
		return
	}
	switch expr := node.(type) {
	case *ast.Identifier:
		code.emit(opGet, pos, code.addName(expr.Value), 0, nil)
	case *ast.NumberLit:
		if expr.IsInt {
			code.emit(opConstant, pos, code.addConstant(object.Bulat(expr.IntValue)), 0, nil)
		} else {
			code.emit(opConstant, pos, code.addConstant(object.Angka(expr.Value)), 0, nil)
		}
	case *ast.StringLit:
		code.emit(opConstant, pos, code.addConstant(object.Teks(expr.Value)), 0, nil)
	case *ast.InterpString:
		for _, part := range expr.Parts {
			compileExpression(code, part)
		}
		code.emit(opInterp, pos, len(expr.Parts), 0, nil)
	case *ast.BoolLit:
		code.emit(opConstant, pos, code.addConstant(object.Boolean(expr.Value)), 0, nil)
	case *ast.NilLit:
		code.emit(opNil, pos, 0, 0, nil)
	case *ast.ArrayLit:
		for _, element := range expr.Elements {
			compileExpression(code, element)
		}
		code.emit(opArray, pos, len(expr.Elements), 0, nil)
	case *ast.MapLit:
		code.emit(opMapNew, pos, 0, 0, nil)
		for _, pair := range expr.Pairs {
			compileExpression(code, pair.Key)
			compileExpression(code, pair.Value)
			code.emit(opMapSet, positionOf(pair.Key), 0, 0, nil)
		}
	case *ast.PrefixExpr:
		compileExpression(code, expr.Right)
		code.emit(opPrefix, pos, 0, 0, expr.Operator)
	case *ast.InfixExpr:
		if expr.Operator == "&&" || expr.Operator == "||" {
			compileExpression(code, expr.Left)
			right := &chunk{}
			compileExpression(right, expr.Right)
			op := opAnd
			if expr.Operator == "||" {
				op = opOr
			}
			code.emit(op, pos, 0, 0, right)
			return
		}
		compileExpression(code, expr.Left)
		compileExpression(code, expr.Right)
		code.emit(opInfix, pos, 0, 0, expr.Operator)
	case *ast.CallExpr:
		if field, ok := expr.Function.(*ast.FieldExpr); ok {
			compileExpression(code, field.Object)
			code.emit(opResolveCallField, positionOf(field), code.addName(field.Field), 0, nil)
			for _, arg := range expr.Args {
				compileExpression(code, arg)
			}
			code.emit(opCall, pos, len(expr.Args), 0, argNamesValue(expr.ArgNames))
			return
		}
		compileExpression(code, expr.Function)
		for _, arg := range expr.Args {
			compileExpression(code, arg)
		}
		code.emit(opCall, pos, len(expr.Args), 0, argNamesValue(expr.ArgNames))
	case *ast.IndexExpr:
		compileExpression(code, expr.Left)
		compileExpression(code, expr.Index)
		code.emit(opIndex, pos, 0, 0, positionOf(expr.Index))
	case *ast.FieldExpr:
		compileExpression(code, expr.Object)
		code.emit(opGetField, pos, code.addName(expr.Field), 0, nil)
	case *ast.NewExpr:
		compileExpression(code, expr.Class)
		code.emit(opCheckNewClass, pos, 0, 0, nil)
		for _, arg := range expr.Args {
			compileExpression(code, arg)
		}
		code.emit(opNew, pos, len(expr.Args), 0, argNamesValue(expr.ArgNames))
	case *ast.FuncLit:
		data := compileFunction("", expr.Params, expr.ParamSpecs, expr.Body)
		data.returnType = expr.ReturnType
		code.emit(opFunc, pos, 0, 0, data)
	case *ast.SelfExpr:
		code.emit(opSelf, pos, 0, 0, nil)
	case *ast.SuperExpr:
		code.emit(opSuper, pos, 0, 0, nil)
	default:
		code.emit(opcode(255), pos, 0, 0, nil)
	}
}

func positionOf(node ast.Node) position {
	if node == nil {
		return position{line: 1, col: 1}
	}
	line, col := node.Pos()
	if line < 1 {
		line = 1
	}
	if col < 1 {
		col = 1
	}
	return position{line: line, col: col}
}

func (c *chunk) emit(op opcode, pos position, a, b int, value any) {
	c.code = append(c.code, instruction{op: op, a: a, b: b, value: value, pos: pos})
	c.positions = append(c.positions, pos)
}

func (c *chunk) addConstant(value any) int {
	c.constants = append(c.constants, value)
	return len(c.constants) - 1
}

func (c *chunk) addName(name string) int {
	for i, existing := range c.names {
		if existing == name {
			return i
		}
	}
	c.names = append(c.names, name)
	return len(c.names) - 1
}

func foldConstantExpression(expr ast.Expression) (object.Value, bool) {
	switch node := expr.(type) {
	case *ast.NumberLit:
		if node.IsInt {
			return object.Bulat(node.IntValue), true
		}
		return object.Angka(node.Value), true
	case *ast.StringLit:
		return object.Teks(node.Value), true
	case *ast.BoolLit:
		return object.Boolean(node.Value), true
	case *ast.PrefixExpr:
		if node.Operator != "-" {
			return nil, false
		}
		value, ok := foldConstantExpression(node.Right)
		if !ok {
			return nil, false
		}
		switch number := value.(type) {
		case object.Bulat:
			negated, valid := object.NegInt64(int64(number))
			if !valid {
				return nil, false
			}
			return object.Bulat(negated), true
		case object.Angka:
			return object.Angka(-float64(number)), true
		default:
			return nil, false
		}
	case *ast.InfixExpr:
		if node.Operator == "&&" || node.Operator == "||" || node.Operator == "/" || node.Operator == "%" || node.Operator == "==" || node.Operator == "!=" || node.Operator == "<" || node.Operator == ">" || node.Operator == "<=" || node.Operator == ">=" {
			return nil, false
		}
		left, lok := foldConstantExpression(node.Left)
		right, rok := foldConstantExpression(node.Right)
		if !lok || !rok {
			return nil, false
		}
		switch node.Operator {
		case "+":
			switch l := left.(type) {
			case object.Bulat:
				switch r := right.(type) {
				case object.Bulat:
					sum, ok := object.AddInt64(int64(l), int64(r))
					if !ok {
						return nil, false
					}
					return object.Bulat(sum), true
				case object.Angka:
					return object.Angka(float64(l) + float64(r)), true
				}
			case object.Angka:
				if r, ok := right.(object.Angka); ok {
					return object.Angka(float64(l) + float64(r)), true
				}
				if r, ok := right.(object.Bulat); ok {
					return object.Angka(float64(l) + float64(r)), true
				}
			case object.Teks:
				if r, ok := right.(object.Teks); ok {
					return object.Teks(string(l) + string(r)), true
				}
			}
		case "-", "*":
			lf, lok := object.NumericFloat(left)
			rf, rok := object.NumericFloat(right)
			if !lok || !rok {
				return nil, false
			}
			if l, lok := left.(object.Bulat); lok {
				if r, rok := right.(object.Bulat); rok {
					if node.Operator == "-" {
						if diff, ok := object.SubInt64(int64(l), int64(r)); ok {
							return object.Bulat(diff), true
						}
					} else if product, ok := object.MulInt64(int64(l), int64(r)); ok {
						return object.Bulat(product), true
					}
					return nil, false
				}
			}
			if node.Operator == "-" {
				return object.Angka(lf - rf), true
			}
			return object.Angka(lf * rf), true
		}
	}
	return nil, false
}
