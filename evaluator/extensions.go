package evaluator

import (
	"strings"

	"github.com/IshikawaUta/IDN-Lang/ast"
	"github.com/IshikawaUta/IDN-Lang/object"
	"github.com/IshikawaUta/IDN-Lang/token"
)

func (e *Evaluator) evalInterpString(node *ast.InterpString, env *object.Environment) object.Value {
	var b strings.Builder
	for _, part := range node.Parts {
		value := e.Eval(part, env)
		if isAbrupt(value) {
			return value
		}
		text, err := object.Format(value)
		if err != nil {
			return e.newError(part, "%s", err.Error())
		}
		b.WriteString(text)
	}
	return object.Teks(b.String())
}

func (e *Evaluator) evalCompoundAssignStmt(stmt *ast.CompoundAssignStmt, env *object.Environment) object.Value {
	operator := strings.TrimSuffix(stmt.Operator, "=")
	switch target := stmt.Target.(type) {
	case *ast.Identifier:
		oldValue, ok := env.Get(target.Value)
		if !ok {
			return e.newError(target, "identifier '%s' belum dideklarasikan", target.Value)
		}
		right := e.Eval(stmt.Value, env)
		if isAbrupt(right) {
			return right
		}
		value := e.evalCompoundValue(stmt, operator, oldValue, right)
		if isAbrupt(value) {
			return value
		}
		if env.HasTypes() {
			if typeName, ok := env.TypeOf(target.Value); ok && typeName != "" {
				if errValue := e.checkType(target, value, typeName, env); errValue != nil {
					return errValue
				}
			}
		}
		if err := env.Set(target.Value, value); err != nil {
			return e.newError(target, "%s", err.Error())
		}
		return nil
	case *ast.FieldExpr:
		container := e.Eval(target.Object, env)
		if isAbrupt(container) {
			return container
		}
		switch receiver := container.(type) {
		case *object.Instans:
			if owner := receiver.Kelas.PrivateFieldOwner(target.Field); owner != nil && e.currentOwnerClass() != owner {
				return e.newError(target, "field '%s' bersifat privat pada kelas %s", target.Field, owner.Name)
			}
			oldValue, ok := receiver.Fields[target.Field]
			if !ok {
				return e.newError(target, "field '%s' tidak ditemukan pada instans %s", target.Field, instanceClass(receiver))
			}
			right := e.Eval(stmt.Value, env)
			if isAbrupt(right) {
				return right
			}
			value := e.evalCompoundValue(stmt, operator, oldValue, right)
			if isAbrupt(value) {
				return value
			}
			if typeName, ok := receiver.Kelas.FieldType(target.Field); ok {
				if errValue := e.checkType(target, value, typeName, env); errValue != nil {
					return errValue
				}
			}
			receiver.Fields[target.Field] = value
			return nil
		case *object.Kelas:
			if _, exists := receiver.LookupStaticField(target.Field); !exists {
				return e.newError(target, "kelas '%s' tidak memiliki field '%s'", receiver.Name, target.Field)
			}
			if owner := receiver.StaticPrivateOwner(target.Field); owner != nil && e.currentOwnerClass() != owner {
				return e.newError(target, "field '%s' bersifat privat pada kelas %s", target.Field, owner.Name)
			}
			oldValue, _ := receiver.LookupStaticField(target.Field)
			right := e.Eval(stmt.Value, env)
			if isAbrupt(right) {
				return right
			}
			value := e.evalCompoundValue(stmt, operator, oldValue, right)
			if isAbrupt(value) {
				return value
			}
			if typeName, ok := receiver.StaticFieldType(target.Field); ok {
				if errValue := e.checkType(target, value, typeName, env); errValue != nil {
					return errValue
				}
			}
			setStaticField(receiver, target.Field, value)
			return nil
		default:
			return e.newError(target, "tidak dapat mengatur field '%s' pada nilai bertipe %s", target.Field, typeLabel(container))
		}
	case *ast.IndexExpr:
		container := e.Eval(target.Left, env)
		if isAbrupt(container) {
			return container
		}
		switch collection := container.(type) {
		case *object.Daftar:
			indexValue := e.Eval(target.Index, env)
			if isAbrupt(indexValue) {
				return indexValue
			}
			index, errValue := e.listIndex(collection, target.Index, indexValue)
			if errValue != nil {
				return errValue
			}
			right := e.Eval(stmt.Value, env)
			if isAbrupt(right) {
				return right
			}
			value := e.evalCompoundValue(stmt, operator, collection.Elements[index], right)
			if isAbrupt(value) {
				return value
			}
			collection.Elements[index] = value
			return nil
		case *object.Peta:
			key := e.Eval(target.Index, env)
			if isAbrupt(key) {
				return key
			}
			oldValue, ok, err := collection.Get(key)
			if err != nil {
				return e.newError(target.Index, "%s", err.Error())
			}
			if !ok {
				return e.newError(target, "kunci %s tidak ditemukan pada peta", object.Inspect(key))
			}
			right := e.Eval(stmt.Value, env)
			if isAbrupt(right) {
				return right
			}
			value := e.evalCompoundValue(stmt, operator, oldValue, right)
			if isAbrupt(value) {
				return value
			}
			if err := collection.Set(key, value); err != nil {
				return e.newError(target.Index, "%s", err.Error())
			}
			return nil
		default:
			return e.newError(target, "tidak dapat mengatur indeks pada nilai bertipe %s", typeLabel(container))
		}
	default:
		return e.newError(stmt.Target, "target assignment tidak valid")
	}
}

func (e *Evaluator) evalCompoundValue(node ast.Node, operator string, left, right object.Value) object.Value {
	line, col := 1, 1
	if node != nil {
		line, col = node.Pos()
	}
	infix := &ast.InfixExpr{Base: ast.Base{Token: token.Token{Literal: operator, Line: line, Col: col}}, Operator: operator}
	switch operator {
	case "+":
		return e.evalPlus(infix, left, right)
	case "-", "*", "/", "%":
		return e.evalArithmetic(infix, left, right)
	default:
		return e.newError(node, "operator assignment tidak dikenal '%s='", operator)
	}
}

func (e *Evaluator) evalSwitchStmt(stmt *ast.SwitchStmt, env *object.Environment) object.Value {
	subject := e.Eval(stmt.Value, env)
	if isAbrupt(subject) {
		return subject
	}
	var defaultClause *ast.CaseClause
	for i := range stmt.Clauses {
		clause := &stmt.Clauses[i]
		if clause.Default {
			defaultClause = clause
			continue
		}
		for _, valueExpr := range clause.Values {
			value := e.Eval(valueExpr, env)
			if isAbrupt(value) {
				return value
			}
			if object.Equals(subject, value) {
				return e.evalBlockStmt(clause.Body, env)
			}
		}
	}
	if defaultClause != nil {
		return e.evalBlockStmt(defaultClause.Body, env)
	}
	return nil
}

func (e *Evaluator) evalDestructureStmt(stmt *ast.DestructureStmt, env *object.Environment) object.Value {
	value := e.Eval(stmt.Value, env)
	if isAbrupt(value) {
		return value
	}
	mode := 0
	if stmt.Const {
		mode = 1
	}
	return e.bindDestructure(stmt.Pattern, value, mode, env)
}

func (e *Evaluator) evalAssignDestructureStmt(stmt *ast.AssignDestructureStmt, env *object.Environment) object.Value {
	value := e.Eval(stmt.Value, env)
	if isAbrupt(value) {
		return value
	}
	return e.bindDestructure(stmt.Pattern, value, 2, env)
}

func (e *Evaluator) bindDestructure(pattern ast.DestructurePattern, value object.Value, mode int, env *object.Environment) object.Value {
	bind := func(name *ast.Identifier, val object.Value) object.Value {
		var err error
		switch mode {
		case 0:
			err = env.Define(name.Value, val)
		case 1:
			err = env.DefineConst(name.Value, val)
		default:
			err = env.Set(name.Value, val)
		}
		if err != nil {
			return e.newError(name, "%s", err.Error())
		}
		return nil
	}
	switch p := pattern.(type) {
	case *ast.ListPattern:
		list, ok := value.(*object.Daftar)
		if !ok {
			return e.newError(p, "destrukturisasi daftar membutuhkan Daftar, bukan %s", typeLabel(value))
		}
		if p.Rest == nil {
			if len(list.Elements) != len(p.Names) {
				return e.newError(p, "destrukturisasi daftar membutuhkan %d elemen, tetapi diberikan %d", len(p.Names), len(list.Elements))
			}
		} else if len(list.Elements) < len(p.Names) {
			return e.newError(p, "destrukturisasi daftar membutuhkan minimal %d elemen, tetapi diberikan %d", len(p.Names), len(list.Elements))
		}
		for i, name := range p.Names {
			if errValue := bind(name, list.Elements[i]); errValue != nil {
				return errValue
			}
		}
		if p.Rest != nil {
			rest := make([]object.Value, len(list.Elements)-len(p.Names))
			copy(rest, list.Elements[len(p.Names):])
			if errValue := bind(p.Rest, object.NewDaftar(rest...)); errValue != nil {
				return errValue
			}
		}
		return nil
	case *ast.MapPattern:
		peta, ok := value.(*object.Peta)
		if !ok {
			return e.newError(p, "destrukturisasi peta membutuhkan Peta, bukan %s", typeLabel(value))
		}
		for i, keyExpr := range p.Keys {
			keyLit, ok := keyExpr.(*ast.StringLit)
			if !ok {
				return e.newError(keyExpr, "kunci pola peta harus berupa teks")
			}
			keyValue := object.Teks(keyLit.Value)
			val, found, err := peta.Get(keyValue)
			if err != nil {
				return e.newError(keyExpr, "%s", err.Error())
			}
			if !found {
				return e.newError(keyExpr, "kunci %s tidak ditemukan pada peta", object.Inspect(keyValue))
			}
			if errValue := bind(p.Names[i], val); errValue != nil {
				return errValue
			}
		}
		return nil
	default:
		return e.newError(nil, "pola destrukturisasi tidak dikenal")
	}
}

func (e *Evaluator) evalForRentang(stmt *ast.ForStmt, rentang *object.Rentang, env *object.Environment) object.Value {
	length := rentang.Len()
	for i := int64(0); i < length; i++ {
		if e.maxSteps > 0 {
			e.steps++
			if e.steps > e.maxSteps {
				return e.newError(stmt, "batas langkah eksekusi terlampaui (maksimum %d)", e.maxSteps)
			}
		}
		iterationEnv := object.NewEnclosedEnvironment(env)
		if err := iterationEnv.Define(stmt.Variable.Value, object.Bulat(rentang.Start+i*rentang.Step)); err != nil {
			return e.newError(stmt.Variable, "%s", err.Error())
		}
		bodyEnv := object.NewEnclosedEnvironment(iterationEnv)
		result := e.evalStatements(stmt.Body.Statements, bodyEnv)
		if err := runtimeErrorOf(result); err != nil {
			return err
		}
		switch result.(type) {
		case *breakSignal:
			return nil
		case *continueSignal:
			continue
		case *returnSignal:
			return result
		}
	}
	return nil
}
