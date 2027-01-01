package evaluator

import (
	"github.com/IshikawaUta/IDN-Lang/ast"
	"github.com/IshikawaUta/IDN-Lang/object"
)

func (e *Evaluator) currentOwnerClass() *object.Kelas {
	if len(e.stack) == 0 {
		return nil
	}
	return e.stack[len(e.stack)-1].owner
}

func (e *Evaluator) currentReturnType() string {
	if len(e.stack) == 0 {
		return ""
	}
	return e.stack[len(e.stack)-1].returnType
}

func builtinTypeMatches(typeName string, value object.Value) (matches, known bool) {
	if typeName == "Angka" {
		kind := object.TypeName(value)
		return kind == "angka" || kind == "bulat", true
	}
	expected, ok := map[string]string{
		"Bulat": "bulat", "Teks": "teks", "Boolean": "boolean", "Kosong": "kosong",
		"Daftar": "daftar", "Peta": "peta", "Fungsi": "fungsi", "Kelas": "kelas",
		"Instans": "instans", "Modul": "modul", "Rentang": "rentang",
		"Enum": "enum", "Antarmuka": "antarmuka",
	}[typeName]
	if !ok {
		return false, false
	}
	return object.TypeName(value) == expected, true
}

func (e *Evaluator) checkType(node ast.Node, value object.Value, typeName string, env *object.Environment) object.Value {
	if typeName == "" {
		return nil
	}
	if matched, ok := builtinTypeMatches(typeName, value); ok {
		if matched {
			return nil
		}
		return e.newError(node, "tipe %s tidak sesuai anotasi %s", typeLabel(value), typeName)
	}
	target, ok := env.Get(typeName)
	if !ok {
		if class := object.BuiltinErrorClass(typeName); class != nil {
			target = class
			ok = true
		}
	}
	if !ok {
		return e.newError(node, "tipe anotasi '%s' tidak dikenal", typeName)
	}
	switch expected := target.(type) {
	case *object.Kelas:
		if instance, isInstance := value.(*object.Instans); isInstance && object.IsSubclass(instance.Kelas, expected) {
			return nil
		}
	case *object.Interface:
		if instance, isInstance := value.(*object.Instans); isInstance && instance.Kelas.Implements(expected) {
			return nil
		}
	case *object.EnumType:
		if enumValue, isEnum := value.(*object.EnumValue); isEnum && enumValue.Enum == expected {
			return nil
		}
	default:
		return e.newError(node, "tipe anotasi '%s' tidak dikenal", typeName)
	}
	return e.newError(node, "tipe %s tidak sesuai anotasi %s", typeLabel(value), typeName)
}

func (e *Evaluator) matchCatch(node ast.Node, err *RuntimeError, typeName string, env *object.Environment) (bool, object.Value) {
	if typeName == "" {
		return true, nil
	}
	var target *object.Kelas
	if value, ok := env.Get(typeName); ok {
		if class, isClass := value.(*object.Kelas); isClass {
			target = class
		}
	}
	if target == nil {
		target = object.BuiltinErrorClass(typeName)
	}
	if target == nil {
		return false, e.newError(node, "tipe error '%s' tidak dikenal", typeName)
	}
	if err.IsThrow {
		if instance, isInstance := err.Thrown.(*object.Instans); isInstance {
			return object.IsSubclass(instance.Kelas, target), nil
		}
		return false, nil
	}
	return object.ErrorClassMatchesName(err.ErrorClass, target), nil
}

func (e *Evaluator) evalInterfaceStmt(stmt *ast.InterfaceStmt, env *object.Environment) object.Value {
	iface := object.NewInterface(stmt.Name.Value)
	for _, method := range stmt.Methods {
		arity := len(method.Params)
		if len(method.ParamSpecs) > 0 {
			arity = len(method.ParamSpecs)
		}
		paramTypes := make([]string, arity)
		for i := 0; i < arity && i < len(method.ParamSpecs); i++ {
			paramTypes[i] = method.ParamSpecs[i].TypeName
		}
		iface.AddMethod(object.InterfaceMethod{
			Name:       method.Name.Value,
			Arity:      arity,
			ParamTypes: paramTypes,
			ReturnType: method.ReturnType,
		})
	}
	if err := env.Define(stmt.Name.Value, iface); err != nil {
		return e.newError(stmt.Name, "%s", err.Error())
	}
	return nil
}

func (e *Evaluator) evalEnumStmt(stmt *ast.EnumStmt, env *object.Environment) object.Value {
	names := make([]string, len(stmt.Members))
	for i, member := range stmt.Members {
		names[i] = member.Value
	}
	enum := object.NewEnumType(stmt.Name.Value, names)
	if err := env.Define(stmt.Name.Value, enum); err != nil {
		return e.newError(stmt.Name, "%s", err.Error())
	}
	return nil
}

func (e *Evaluator) evalClassStmt(stmt *ast.ClassStmt, env *object.Environment) object.Value {
	var parent *object.Kelas
	if stmt.Parent != nil {
		parentValue, ok := env.Get(stmt.Parent.Value)
		if !ok {
			if class := object.BuiltinErrorClass(stmt.Parent.Value); class != nil {
				parentValue = class
				ok = true
			}
		}
		if !ok {
			return e.newError(stmt.Parent, "kelas induk '%s' belum dideklarasikan", stmt.Parent.Value)
		}
		var isClass bool
		parent, isClass = parentValue.(*object.Kelas)
		if !isClass {
			return e.newError(stmt.Parent, "kelas induk '%s' bukan kelas, melainkan %s", stmt.Parent.Value, typeLabel(parentValue))
		}
	}
	methods := make(map[string]*object.Fungsi, len(stmt.Methods))
	var staticMethods map[string]*object.Fungsi
	for _, methodStmt := range stmt.Methods {
		fn := &object.Fungsi{
			Name:       methodStmt.Name.Value,
			Params:     methodStmt.Params,
			ParamSpecs: methodStmt.ParamSpecs,
			Body:       methodStmt.Body,
			Env:        env,
			File:       e.currentFile(),
			Static:     methodStmt.Static,
			Private:    methodStmt.Private,
			ReturnType: methodStmt.ReturnType,
		}
		if methodStmt.Static {
			if staticMethods == nil {
				staticMethods = make(map[string]*object.Fungsi)
			}
			staticMethods[methodStmt.Name.Value] = fn
		} else {
			methods[methodStmt.Name.Value] = fn
		}
	}
	mixins := make([]*object.Kelas, 0, len(stmt.Mixins))
	for _, mixinIdent := range stmt.Mixins {
		mixinValue, ok := env.Get(mixinIdent.Value)
		if !ok {
			return e.newError(mixinIdent, "mixin '%s' belum dideklarasikan", mixinIdent.Value)
		}
		mixin, isClass := mixinValue.(*object.Kelas)
		if !isClass {
			return e.newError(mixinIdent, "mixin '%s' bukan kelas, melainkan %s", mixinIdent.Value, typeLabel(mixinValue))
		}
		mixins = append(mixins, mixin)
	}
	kelas := object.NewKelasWithMixins(stmt.Name.Value, parent, mixins, methods)
	if len(staticMethods) > 0 {
		kelas.StaticMethods = staticMethods
		for _, method := range staticMethods {
			method.Owner = kelas
		}
	}
	for _, field := range stmt.Fields {
		name := field.Name.Value
		if field.Static {
			if kelas.StaticFields == nil {
				kelas.StaticFields = make(map[string]object.Value)
			}
			kelas.StaticFields[name] = object.Kosong{}
			if field.TypeName != "" {
				if kelas.StaticFieldTypes == nil {
					kelas.StaticFieldTypes = make(map[string]string)
				}
				kelas.StaticFieldTypes[name] = field.TypeName
			}
			if field.Private {
				if kelas.StaticPrivate == nil {
					kelas.StaticPrivate = make(map[string]bool)
				}
				kelas.StaticPrivate[name] = true
			}
			continue
		}
		kelas.InstanceFields = append(kelas.InstanceFields, name)
		if field.TypeName != "" {
			if kelas.FieldTypes == nil {
				kelas.FieldTypes = make(map[string]string)
			}
			kelas.FieldTypes[name] = field.TypeName
		}
		if field.Private {
			if kelas.PrivateFields == nil {
				kelas.PrivateFields = make(map[string]bool)
			}
			kelas.PrivateFields[name] = true
		}
	}
	if err := env.Define(stmt.Name.Value, kelas); err != nil {
		return e.newError(stmt.Name, "%s", err.Error())
	}
	return nil
}

func (e *Evaluator) evalTryStmt(stmt *ast.TryStmt, env *object.Environment) object.Value {
	result := e.evalBlockStmt(stmt.Body, env)
	if err := runtimeErrorOf(result); err != nil && err.IsExit {
		return result
	}
	if err := runtimeErrorOf(result); err != nil {
		catches := stmt.Catches
		if len(catches) == 0 && stmt.Catch != nil {
			catches = []*ast.CatchClause{{Var: stmt.CatchVar, Body: stmt.Catch}}
		}
		for _, clause := range catches {
			matched, matchErr := e.matchCatch(clause.Var, err, clause.TypeName, env)
			if matchErr != nil {
				return matchErr
			}
			if !matched {
				continue
			}
			caught := object.Value(object.Teks(err.Message))
			if err.IsThrow {
				caught = err.Thrown
			}
			if caught == nil {
				caught = object.Kosong{}
			}
			catchEnv := object.NewEnclosedEnvironment(env)
			if defineErr := catchEnv.Define(clause.Var.Value, caught); defineErr != nil {
				result = e.newError(clause.Var, "%s", defineErr.Error())
			} else {
				result = e.evalStatements(clause.Body.Statements, catchEnv)
			}
			break
		}
	}
	if err := runtimeErrorOf(result); err != nil && err.IsExit {
		return result
	}
	if stmt.Finally != nil {
		finallyResult := e.evalBlockStmt(stmt.Finally, env)
		if finallyErr := runtimeErrorOf(finallyResult); finallyErr != nil {
			return finallyResult
		}
		if isControlFlow(finallyResult) {
			return finallyResult
		}
	}
	return result
}

func (e *Evaluator) evalFieldExpr(node *ast.FieldExpr, env *object.Environment) object.Value {
	container := e.Eval(node.Object, env)
	if isAbrupt(container) {
		return container
	}
	switch receiver := container.(type) {
	case *object.Instans:
		if value, ok := receiver.Fields[node.Field]; ok {
			if owner := receiver.Kelas.PrivateFieldOwner(node.Field); owner != nil && e.currentOwnerClass() != owner {
				return e.newError(node, "field '%s' bersifat privat pada kelas %s", node.Field, owner.Name)
			}
			return value
		}
		if method, ok := receiver.LookupMethod(node.Field); ok {
			if method.Private && e.currentOwnerClass() != method.Owner {
				return e.newError(node, "metode '%s' bersifat privat pada kelas %s", node.Field, method.Owner.Name)
			}
			return method
		}
		return e.newError(node, "field atau metode '%s' tidak ditemukan pada instans %s", node.Field, instanceClass(receiver))
	case *object.Kelas:
		if value, ok := receiver.LookupStaticField(node.Field); ok {
			if owner := receiver.StaticPrivateOwner(node.Field); owner != nil && e.currentOwnerClass() != owner {
				return e.newError(node, "field '%s' bersifat privat pada kelas %s", node.Field, owner.Name)
			}
			return value
		}
		if method, ok := receiver.LookupStaticMethod(node.Field); ok {
			if method.Private && e.currentOwnerClass() != method.Owner {
				return e.newError(node, "metode '%s' bersifat privat pada kelas %s", node.Field, method.Owner.Name)
			}
			return method
		}
		return e.newError(node, "kelas '%s' tidak memiliki '%s'", receiver.Name, node.Field)
	case *object.EnumType:
		if value, ok := receiver.LookupMember(node.Field); ok {
			return value
		}
		return e.newError(node, "enum '%s' tidak memiliki anggota '%s'", receiver.Name, node.Field)
	case *object.Modul:
		if value, ok := receiver.Lookup(node.Field); ok {
			return value
		}
		return e.newError(node, "modul '%s' tidak memiliki '%s'", receiver.Name, node.Field)
	case *superProxy:
		method, ok := receiver.parent.LookupMethod(node.Field)
		if !ok {
			return e.newError(node, "metode '%s' tidak ditemukan pada kelas induk %s", node.Field, receiver.parent.Name)
		}
		return method.Bind(receiver.self)
	default:
		return e.newError(node, "tidak dapat mengakses field '%s' pada nilai bertipe %s", node.Field, typeLabel(container))
	}
}

func (e *Evaluator) evalCallExpr(node *ast.CallExpr, env *object.Environment) object.Value {
	fieldNode, isFieldCall := node.Function.(*ast.FieldExpr)
	if isFieldCall {
		objectValue := e.Eval(fieldNode.Object, env)
		if isAbrupt(objectValue) {
			return objectValue
		}
		switch receiver := objectValue.(type) {
		case *object.Instans:
			var callable object.Value
			if fieldValue, exists := receiver.Fields[fieldNode.Field]; exists {
				if owner := receiver.Kelas.PrivateFieldOwner(fieldNode.Field); owner != nil && e.currentOwnerClass() != owner {
					return e.newError(fieldNode, "field '%s' bersifat privat pada kelas %s", fieldNode.Field, owner.Name)
				}
				callable = fieldValue
			} else if method, found := receiver.LookupMethod(fieldNode.Field); found {
				if method.Private && e.currentOwnerClass() != method.Owner {
					return e.newError(fieldNode, "metode '%s' bersifat privat pada kelas %s", fieldNode.Field, method.Owner.Name)
				}
				callable = method
			} else {
				return e.newError(fieldNode, "metode '%s' tidak ditemukan pada instans %s", fieldNode.Field, instanceClass(receiver))
			}
			return e.callWithArgsNamed(node, callable, node.Args, node.ArgNames, env)
		case *object.Kelas:
			var callable object.Value
			if fieldValue, exists := receiver.LookupStaticField(fieldNode.Field); exists {
				if owner := receiver.StaticPrivateOwner(fieldNode.Field); owner != nil && e.currentOwnerClass() != owner {
					return e.newError(fieldNode, "field '%s' bersifat privat pada kelas %s", fieldNode.Field, owner.Name)
				}
				callable = fieldValue
			} else if method, found := receiver.LookupStaticMethod(fieldNode.Field); found {
				if method.Private && e.currentOwnerClass() != method.Owner {
					return e.newError(fieldNode, "metode '%s' bersifat privat pada kelas %s", fieldNode.Field, method.Owner.Name)
				}
				callable = method
			} else {
				return e.newError(fieldNode, "kelas '%s' tidak memiliki '%s'", receiver.Name, fieldNode.Field)
			}
			return e.callWithArgsNamed(node, callable, node.Args, node.ArgNames, env)
		case *object.Modul:
			export, found := receiver.Lookup(fieldNode.Field)
			if !found {
				return e.newError(fieldNode, "modul '%s' tidak memiliki '%s'", receiver.Name, fieldNode.Field)
			}
			return e.callWithArgsNamed(node, export, node.Args, node.ArgNames, env)
		case *superProxy:
			method, found := receiver.parent.LookupMethod(fieldNode.Field)
			if !found {
				return e.newError(fieldNode, "metode '%s' tidak ditemukan pada kelas induk %s", fieldNode.Field, receiver.parent.Name)
			}
			return e.callWithArgsNamed(node, method.Bind(receiver.self), node.Args, node.ArgNames, env)
		default:
			return e.newError(fieldNode, "tidak dapat memanggil metode '%s' pada nilai bertipe %s", fieldNode.Field, typeLabel(objectValue))
		}
	}
	callable := e.Eval(node.Function, env)
	if isAbrupt(callable) {
		return callable
	}
	return e.callWithArgsNamed(node, callable, node.Args, node.ArgNames, env)
}

func setStaticField(kelas *object.Kelas, name string, value object.Value) {
	for current := kelas; current != nil; current = current.Parent {
		if _, ok := current.StaticFields[name]; ok {
			current.StaticFields[name] = value
			return
		}
	}
	kelas.StaticFields[name] = value
}

func (e *Evaluator) bindParamValue(spec *ast.Param, value object.Value, env *object.Environment) object.Value {
	if spec.TypeName != "" {
		if errValue := e.checkType(spec.Name, value, spec.TypeName, env); errValue != nil {
			return errValue
		}
	}
	if err := env.DefineTyped(spec.Name.Value, value, spec.TypeName); err != nil {
		return e.newError(spec.Name, "%s", err.Error())
	}
	return nil
}
