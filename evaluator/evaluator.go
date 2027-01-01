package evaluator

import (
	"errors"
	"fmt"
	"math"
	"strings"

	"github.com/IshikawaUta/IDN-Lang/ast"
	"github.com/IshikawaUta/IDN-Lang/object"
	"github.com/IshikawaUta/IDN-Lang/token"
)

const DefaultMaxDepth = 10000

// StepHook dipanggil sebelum setiap statement dievaluasi. Nilai kembali false
// menghentikan eksekusi dengan error debugger.
type StepHook func(node ast.Node, env *object.Environment) bool

type Evaluator struct {
	filename        string
	stack           []callFrame
	callDepth       int
	maxCallDepth    int
	globalEnv       *object.Environment
	builtinModules  map[string]*object.Modul
	packageModules  map[string]string
	moduleCache     map[string]*object.Modul
	moduleStack     []string
	moduleNames     []string
	builtinCallNode ast.Node
	stepHook        StepHook
	maxSteps        int
	steps           int
}

func New() *Evaluator {
	return &Evaluator{
		filename:       "main.idn",
		stack:          []callFrame{{kind: "program", name: "program utama", file: "main.idn"}},
		maxCallDepth:   DefaultMaxDepth,
		builtinModules: make(map[string]*object.Modul),
		packageModules: make(map[string]string),
		moduleCache:    make(map[string]*object.Modul),
	}
}

func Eval(node ast.Node, env *object.Environment) object.Value {
	return New().Eval(node, env)
}

func (e *Evaluator) SetFilename(filename string) {
	e.filename = filename
	if len(e.stack) == 1 && e.stack[0].kind == "program" {
		e.stack[0].file = filename
	}
}

func (e *Evaluator) SetGlobalEnvironment(env *object.Environment) {
	e.globalEnv = env
}

func (e *Evaluator) SetMaxDepth(depth int) {
	if depth > 0 {
		e.maxCallDepth = depth
	}
}

func (e *Evaluator) SetMaxSteps(steps int) {
	if steps > 0 {
		e.maxSteps = steps
	}
}

// SetStepHook memasang hook yang dipanggil sebelum setiap statement.
// Hook dapat menjeda eksekusi dan mengembalikan false untuk menghentikannya.
func (e *Evaluator) SetStepHook(hook StepHook) {
	e.stepHook = hook
}

// Frames mengembalikan salinan stack frame saat ini.
func (e *Evaluator) Frames() []StackFrame {
	return e.captureStack(e.currentFile(), 1)
}

// FramesAt mengembalikan stack frame dengan posisi error yang diberikan.
func (e *Evaluator) FramesAt(line int) []StackFrame {
	if line < 1 {
		line = 1
	}
	return e.captureStack(e.currentFile(), line)
}

func (e *Evaluator) RegisterModule(name string, modul *object.Modul) {
	if e.builtinModules == nil {
		e.builtinModules = make(map[string]*object.Modul)
	}
	e.builtinModules[name] = modul
}

func (e *Evaluator) RegisterModules(modules map[string]*object.Modul) {
	if e.builtinModules == nil {
		e.builtinModules = make(map[string]*object.Modul)
	}
	for name, modul := range modules {
		e.builtinModules[name] = modul
	}
}

// RegisterPackageModule mendaftarkan sumber modul lokal dari package manager.
// Path relatif diselesaikan terhadap berkas yang mengimpor.
func (e *Evaluator) RegisterPackageModule(name, path string) {
	if e.packageModules == nil {
		e.packageModules = make(map[string]string)
	}
	e.packageModules[name] = path
}

func (e *Evaluator) currentFile() string {
	if len(e.stack) > 0 {
		return e.stack[len(e.stack)-1].file
	}
	return e.filename
}

func (e *Evaluator) pushFrame(frame callFrame) {
	e.stack = append(e.stack, frame)
}

func (e *Evaluator) popFrame() {
	if len(e.stack) > 1 {
		e.stack = e.stack[:len(e.stack)-1]
	}
}

func (e *Evaluator) captureStack(errFile string, errLine int) []StackFrame {
	if len(e.stack) == 0 {
		return []StackFrame{{Kind: "program", Name: "program utama", File: errFile, Line: errLine}}
	}
	frames := make([]StackFrame, 0, len(e.stack))
	top := e.stack[len(e.stack)-1]
	frames = append(frames, StackFrame{Kind: top.kind, Name: top.name, File: errFile, Line: errLine})
	for i := len(e.stack) - 1; i >= 1; i-- {
		caller := e.stack[i-1]
		callee := e.stack[i]
		frames = append(frames, StackFrame{
			Kind: caller.kind,
			Name: caller.name,
			File: callee.callFile,
			Line: callee.callLine,
		})
	}
	return frames
}

func (e *Evaluator) newError(node ast.Node, format string, args ...any) *RuntimeError {
	line, col := 1, 1
	if node != nil {
		line, col = node.Pos()
	}
	file := e.currentFile()
	return &RuntimeError{
		Filename: file,
		Line:     line,
		Col:      col,
		Message:  fmt.Sprintf(format, args...),
		Stack:    e.captureStack(file, line),
	}
}

func (e *Evaluator) Eval(node ast.Node, env *object.Environment) object.Value {
	if node == nil {
		return nil
	}
	if e.maxSteps > 0 {
		e.steps++
		if e.steps > e.maxSteps {
			return e.newError(node, "batas langkah eksekusi terlampaui (maksimum %d)", e.maxSteps)
		}
	}
	switch n := node.(type) {
	case *ast.Program:
		return e.evalProgram(n, env)
	case *ast.BlockStmt:
		return e.evalBlockStmt(n, env)
	case *ast.VarStmt:
		return e.evalVarStmt(n, env)
	case *ast.ConstStmt:
		return e.evalConstStmt(n, env)
	case *ast.AssignStmt:
		return e.evalAssignStmt(n, env)
	case *ast.IfStmt:
		return e.evalIfStmt(n, env)
	case *ast.WhileStmt:
		return e.evalWhileStmt(n, env)
	case *ast.ForStmt:
		return e.evalForStmt(n, env)
	case *ast.BreakStmt:
		return breakValue
	case *ast.ContinueStmt:
		return continueValue
	case *ast.ReturnStmt:
		return e.evalReturnStmt(n, env)
	case *ast.FuncStmt:
		return e.evalFuncStmt(n, env)
	case *ast.ClassStmt:
		return e.evalClassStmt(n, env)
	case *ast.TryStmt:
		return e.evalTryStmt(n, env)
	case *ast.SwitchStmt:
		return e.evalSwitchStmt(n, env)
	case *ast.DestructureStmt:
		return e.evalDestructureStmt(n, env)
	case *ast.AssignDestructureStmt:
		return e.evalAssignDestructureStmt(n, env)
	case *ast.CompoundAssignStmt:
		return e.evalCompoundAssignStmt(n, env)
	case *ast.ThrowStmt:
		return e.evalThrowStmt(n, env)
	case *ast.ImportStmt:
		return e.evalImportStmt(n, env)
	case *ast.ExprStmt:
		return e.Eval(n.Expression, env)
	case *ast.Identifier:
		return e.evalIdentifier(n, env)
	case *ast.NumberLit:
		return object.Angka(n.Value)
	case *ast.StringLit:
		return object.Teks(n.Value)
	case *ast.InterpString:
		return e.evalInterpString(n, env)
	case *ast.BoolLit:
		return object.Boolean(n.Value)
	case *ast.NilLit:
		return object.Kosong{}
	case *ast.ArrayLit:
		return e.evalArrayLit(n, env)
	case *ast.MapLit:
		return e.evalMapLit(n, env)
	case *ast.PrefixExpr:
		return e.evalPrefixExpr(n, env)
	case *ast.InfixExpr:
		return e.evalInfixExpr(n, env)
	case *ast.CallExpr:
		return e.evalCallExpr(n, env)
	case *ast.IndexExpr:
		return e.evalIndexExpr(n, env)
	case *ast.FieldExpr:
		return e.evalFieldExpr(n, env)
	case *ast.NewExpr:
		return e.evalNewExpr(n, env)
	case *ast.FuncLit:
		return e.evalFuncLit(n, env)
	case *ast.SelfExpr:
		return e.evalSelfExpr(n, env)
	case *ast.SuperExpr:
		return e.evalSuperExpr(n, env)
	default:
		return e.newError(node, "node tidak dikenal %T", node)
	}
}

func (e *Evaluator) evalProgram(program *ast.Program, env *object.Environment) object.Value {
	var result object.Value
	for _, stmt := range program.Statements {
		if e.stepHook != nil && !e.stepHook(stmt, env) {
			return e.newError(stmt, "eksekusi dihentikan oleh debugger")
		}
		result = e.Eval(stmt, env)
		if isAbrupt(result) {
			return result
		}
	}
	return result
}

func (e *Evaluator) evalStatements(statements []ast.Statement, env *object.Environment) object.Value {
	var result object.Value
	for _, stmt := range statements {
		if e.stepHook != nil && !e.stepHook(stmt, env) {
			return e.newError(stmt, "eksekusi dihentikan oleh debugger")
		}
		result = e.Eval(stmt, env)
		if isAbrupt(result) {
			return result
		}
	}
	return result
}

func (e *Evaluator) evalBlockStmt(block *ast.BlockStmt, env *object.Environment) object.Value {
	blockEnv := object.NewEnclosedEnvironment(env)
	return e.evalStatements(block.Statements, blockEnv)
}

func (e *Evaluator) evalVarStmt(stmt *ast.VarStmt, env *object.Environment) object.Value {
	value := e.Eval(stmt.Value, env)
	if isAbrupt(value) {
		return value
	}
	if err := env.Define(stmt.Name.Value, value); err != nil {
		return e.newError(stmt.Name, "%s", err.Error())
	}
	return nil
}

func (e *Evaluator) evalConstStmt(stmt *ast.ConstStmt, env *object.Environment) object.Value {
	value := e.Eval(stmt.Value, env)
	if isAbrupt(value) {
		return value
	}
	if err := env.DefineConst(stmt.Name.Value, value); err != nil {
		return e.newError(stmt.Name, "%s", err.Error())
	}
	return nil
}

func (e *Evaluator) evalAssignStmt(stmt *ast.AssignStmt, env *object.Environment) object.Value {
	switch target := stmt.Target.(type) {
	case *ast.Identifier:
		value := e.Eval(stmt.Value, env)
		if isAbrupt(value) {
			return value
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
		instans, ok := container.(*object.Instans)
		if !ok {
			return e.newError(target, "tidak dapat mengatur field '%s' pada nilai bertipe %s", target.Field, typeLabel(container))
		}
		value := e.Eval(stmt.Value, env)
		if isAbrupt(value) {
			return value
		}
		instans.Fields[target.Field] = value
		return nil
	case *ast.IndexExpr:
		return e.evalIndexAssign(target, stmt.Value, env)
	default:
		return e.newError(stmt.Target, "target assignment tidak valid")
	}
}

func (e *Evaluator) evalIndexAssign(target *ast.IndexExpr, valueNode ast.Expression, env *object.Environment) object.Value {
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
		value := e.Eval(valueNode, env)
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
		if _, _, err := collection.Get(key); err != nil {
			return e.newError(target.Index, "%s", err.Error())
		}
		value := e.Eval(valueNode, env)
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
}

func (e *Evaluator) evalIfStmt(stmt *ast.IfStmt, env *object.Environment) object.Value {
	condition := e.Eval(stmt.Condition, env)
	if isAbrupt(condition) {
		return condition
	}
	if object.IsTruthy(condition) {
		return e.evalBlockStmt(stmt.Consequence, env)
	}
	if stmt.Alternative == nil {
		return nil
	}
	switch alt := stmt.Alternative.(type) {
	case *ast.BlockStmt:
		return e.evalBlockStmt(alt, env)
	case *ast.IfStmt:
		return e.evalIfStmt(alt, env)
	default:
		return e.Eval(alt, env)
	}
}

func (e *Evaluator) evalWhileStmt(stmt *ast.WhileStmt, env *object.Environment) object.Value {
	for {
		condition := e.Eval(stmt.Condition, env)
		if isAbrupt(condition) {
			return condition
		}
		if !object.IsTruthy(condition) {
			return nil
		}
		result := e.evalBlockStmt(stmt.Body, env)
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
}

func (e *Evaluator) evalForStmt(stmt *ast.ForStmt, env *object.Environment) object.Value {
	iterable := e.Eval(stmt.Iterable, env)
	if isAbrupt(iterable) {
		return iterable
	}
	var elements []object.Value
	switch iter := iterable.(type) {
	case *object.Daftar:
		elements = make([]object.Value, len(iter.Elements))
		copy(elements, iter.Elements)
	case *object.Peta:
		elements = iter.Keys()
	case object.Teks:
		for _, r := range string(iter) {
			elements = append(elements, object.Teks(string(r)))
		}
	case *object.Rentang:
		return e.evalForRentang(stmt, iter, env)
	default:
		return e.newError(stmt.Iterable, "tidak dapat mengiterasi nilai bertipe %s", typeLabel(iterable))
	}
	for _, element := range elements {
		if e.maxSteps > 0 {
			e.steps++
			if e.steps > e.maxSteps {
				return e.newError(stmt, "batas langkah eksekusi terlampaui (maksimum %d)", e.maxSteps)
			}
		}
		iterationEnv := object.NewEnclosedEnvironment(env)
		if err := iterationEnv.Define(stmt.Variable.Value, element); err != nil {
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

func (e *Evaluator) evalReturnStmt(stmt *ast.ReturnStmt, env *object.Environment) object.Value {
	if stmt.Value == nil {
		return &returnSignal{Value: object.Kosong{}}
	}
	value := e.Eval(stmt.Value, env)
	if isAbrupt(value) {
		return value
	}
	return &returnSignal{Value: value}
}

func (e *Evaluator) evalFuncStmt(stmt *ast.FuncStmt, env *object.Environment) object.Value {
	fn := &object.Fungsi{
		Name:       stmt.Name.Value,
		Params:     stmt.Params,
		ParamSpecs: stmt.ParamSpecs,
		Body:       stmt.Body,
		Env:        env,
		File:       e.currentFile(),
	}
	if err := env.Define(stmt.Name.Value, fn); err != nil {
		return e.newError(stmt.Name, "%s", err.Error())
	}
	return nil
}

func (e *Evaluator) evalFuncLit(node *ast.FuncLit, env *object.Environment) object.Value {
	return &object.Fungsi{
		Params:     node.Params,
		ParamSpecs: node.ParamSpecs,
		Body:       node.Body,
		Env:        env,
		File:       e.currentFile(),
	}
}

func (e *Evaluator) evalClassStmt(stmt *ast.ClassStmt, env *object.Environment) object.Value {
	var parent *object.Kelas
	if stmt.Parent != nil {
		parentValue, ok := env.Get(stmt.Parent.Value)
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
	for _, methodStmt := range stmt.Methods {
		methods[methodStmt.Name.Value] = &object.Fungsi{
			Name:       methodStmt.Name.Value,
			Params:     methodStmt.Params,
			ParamSpecs: methodStmt.ParamSpecs,
			Body:       methodStmt.Body,
			Env:        env,
			File:       e.currentFile(),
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
	if err := runtimeErrorOf(result); err != nil && stmt.Catch != nil {
		var caught object.Value
		if err.IsThrow {
			caught = err.Thrown
		} else {
			caught = object.Teks(err.Message)
		}
		if caught == nil {
			caught = object.Kosong{}
		}
		catchEnv := object.NewEnclosedEnvironment(env)
		if defineErr := catchEnv.Define(stmt.CatchVar.Value, caught); defineErr != nil {
			result = e.newError(stmt.CatchVar, "%s", defineErr.Error())
		} else {
			result = e.evalStatements(stmt.Catch.Statements, catchEnv)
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

func (e *Evaluator) evalThrowStmt(stmt *ast.ThrowStmt, env *object.Environment) object.Value {
	value := e.Eval(stmt.Value, env)
	if isAbrupt(value) {
		return value
	}
	messageValue, err := object.Format(value)
	if err != nil {
		return e.newError(stmt, "%s", err.Error())
	}
	runtimeErr := e.newError(stmt, "nilai dilempar: %s", messageValue)
	runtimeErr.Thrown = value
	runtimeErr.IsThrow = true
	return runtimeErr
}

func (e *Evaluator) evalIdentifier(node *ast.Identifier, env *object.Environment) object.Value {
	value, ok := env.Get(node.Value)
	if !ok {
		return e.newError(node, "identifier '%s' belum dideklarasikan", node.Value)
	}
	return value
}

func (e *Evaluator) evalArrayLit(node *ast.ArrayLit, env *object.Environment) object.Value {
	elements := make([]object.Value, 0, len(node.Elements))
	for _, elementNode := range node.Elements {
		element := e.Eval(elementNode, env)
		if isAbrupt(element) {
			return element
		}
		elements = append(elements, element)
	}
	return object.NewDaftar(elements...)
}

func (e *Evaluator) evalMapLit(node *ast.MapLit, env *object.Environment) object.Value {
	peta := object.NewPeta()
	for _, pair := range node.Pairs {
		key := e.Eval(pair.Key, env)
		if isAbrupt(key) {
			return key
		}
		value := e.Eval(pair.Value, env)
		if isAbrupt(value) {
			return value
		}
		if err := peta.Set(key, value); err != nil {
			return e.newError(pair.Key, "%s", err.Error())
		}
	}
	return peta
}

func (e *Evaluator) evalPrefixExpr(node *ast.PrefixExpr, env *object.Environment) object.Value {
	right := e.Eval(node.Right, env)
	if isAbrupt(right) {
		return right
	}
	switch node.Operator {
	case "!":
		return object.Boolean(!object.IsTruthy(right))
	case "-":
		number, ok := right.(object.Angka)
		if !ok {
			return e.newError(node, "operator '-' hanya dapat digunakan untuk Angka, bukan %s", typeLabel(right))
		}
		return object.Angka(-float64(number))
	default:
		return e.newError(node, "operator prefix tidak dikenal '%s'", node.Operator)
	}
}

func (e *Evaluator) evalInfixExpr(node *ast.InfixExpr, env *object.Environment) object.Value {
	if node.Operator == "&&" || node.Operator == "||" {
		return e.evalLogicalExpr(node, env)
	}
	left := e.Eval(node.Left, env)
	if isAbrupt(left) {
		return left
	}
	right := e.Eval(node.Right, env)
	if isAbrupt(right) {
		return right
	}
	switch node.Operator {
	case "==":
		return object.Boolean(object.Equals(left, right))
	case "!=":
		return object.Boolean(!object.Equals(left, right))
	case "+":
		return e.evalPlus(node, left, right)
	case "-", "*", "/", "%":
		return e.evalArithmetic(node, left, right)
	case "<", ">", "<=", ">=":
		return e.evalComparison(node, left, right)
	default:
		return e.newError(node, "operator tidak dikenal '%s'", node.Operator)
	}
}

func (e *Evaluator) evalLogicalExpr(node *ast.InfixExpr, env *object.Environment) object.Value {
	left := e.Eval(node.Left, env)
	if isAbrupt(left) {
		return left
	}
	if node.Operator == "&&" {
		if !object.IsTruthy(left) {
			return object.FALSE
		}
		right := e.Eval(node.Right, env)
		if isAbrupt(right) {
			return right
		}
		return object.Boolean(object.IsTruthy(right))
	}
	if object.IsTruthy(left) {
		return object.TRUE
	}
	right := e.Eval(node.Right, env)
	if isAbrupt(right) {
		return right
	}
	return object.Boolean(object.IsTruthy(right))
}

func (e *Evaluator) evalPlus(node ast.Node, left, right object.Value) object.Value {
	switch l := left.(type) {
	case object.Angka:
		r, ok := right.(object.Angka)
		if !ok {
			return e.newError(node, "operator '+' tidak dapat digunakan untuk %s dan %s", typeLabel(left), typeLabel(right))
		}
		return object.Angka(float64(l) + float64(r))
	case object.Teks:
		r, ok := right.(object.Teks)
		if !ok {
			return e.newError(node, "operator '+' tidak dapat digunakan untuk %s dan %s", typeLabel(left), typeLabel(right))
		}
		return object.Teks(string(l) + string(r))
	case *object.Daftar:
		r, ok := right.(*object.Daftar)
		if !ok {
			return e.newError(node, "operator '+' tidak dapat digunakan untuk %s dan %s", typeLabel(left), typeLabel(right))
		}
		elements := make([]object.Value, 0, len(l.Elements)+len(r.Elements))
		elements = append(elements, l.Elements...)
		elements = append(elements, r.Elements...)
		return object.NewDaftar(elements...)
	default:
		return e.newError(node, "operator '+' tidak dapat digunakan untuk %s dan %s", typeLabel(left), typeLabel(right))
	}
}

func (e *Evaluator) evalArithmetic(node ast.Node, left, right object.Value) object.Value {
	operator := node.TokenLiteral()
	l, ok := left.(object.Angka)
	if !ok {
		return e.newError(node, "operator '%s' hanya dapat digunakan untuk Angka, bukan %s", operator, typeLabel(left))
	}
	r, ok := right.(object.Angka)
	if !ok {
		return e.newError(node, "operator '%s' hanya dapat digunakan untuk Angka, bukan %s", operator, typeLabel(right))
	}
	switch operator {
	case "-":
		return object.Angka(float64(l) - float64(r))
	case "*":
		return object.Angka(float64(l) * float64(r))
	case "/":
		if float64(r) == 0 {
			return e.newError(node, "pembagian dengan nol")
		}
		return object.Angka(float64(l) / float64(r))
	case "%":
		if float64(r) == 0 {
			return e.newError(node, "modulus dengan nol")
		}
		return object.Angka(math.Mod(float64(l), float64(r)))
	default:
		return e.newError(node, "operator aritmetika tidak dikenal '%s'", operator)
	}
}

func (e *Evaluator) evalComparison(node ast.Node, left, right object.Value) object.Value {
	operator := node.TokenLiteral()
	switch l := left.(type) {
	case object.Angka:
		r, ok := right.(object.Angka)
		if !ok {
			return e.newError(node, "operator '%s' hanya dapat membandingkan sesama Angka atau sesama Teks", operator)
		}
		return object.Boolean(compareNumbers(operator, float64(l), float64(r)))
	case object.Teks:
		r, ok := right.(object.Teks)
		if !ok {
			return e.newError(node, "operator '%s' hanya dapat membandingkan sesama Angka atau sesama Teks", operator)
		}
		return object.Boolean(compareStrings(operator, string(l), string(r)))
	default:
		return e.newError(node, "operator '%s' hanya dapat membandingkan sesama Angka atau sesama Teks", operator)
	}
}

func compareNumbers(operator string, left, right float64) bool {
	switch operator {
	case "<":
		return left < right
	case ">":
		return left > right
	case "<=":
		return left <= right
	case ">=":
		return left >= right
	default:
		return false
	}
}

func compareStrings(operator, left, right string) bool {
	switch operator {
	case "<":
		return left < right
	case ">":
		return left > right
	case "<=":
		return left <= right
	case ">=":
		return left >= right
	default:
		return false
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
				callable = fieldValue
			} else if method, found := receiver.LookupMethod(fieldNode.Field); found {
				callable = method
			} else {
				return e.newError(fieldNode, "metode '%s' tidak ditemukan pada instans %s", fieldNode.Field, instanceClass(receiver))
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

func (e *Evaluator) callWithArgsNamed(node ast.Node, callable object.Value, argNodes []ast.Expression, names []string, env *object.Environment) object.Value {
	args := make([]object.Value, 0, len(argNodes))
	for _, argNode := range argNodes {
		arg := e.Eval(argNode, env)
		if isAbrupt(arg) {
			return arg
		}
		args = append(args, arg)
	}
	return e.callValueNamed(node, callable, args, names)
}

func (e *Evaluator) callValue(node ast.Node, callable object.Value, args []object.Value) object.Value {
	return e.callValueNamed(node, callable, args, nil)
}

func (e *Evaluator) callValueNamed(node ast.Node, callable object.Value, args []object.Value, names []string) object.Value {
	switch fn := callable.(type) {
	case *object.Fungsi:
		return e.callFunctionNamed(node, fn, args, names)
	case *object.Builtin:
		for _, argName := range names {
			if argName != "" {
				return e.newError(node, "fungsi bawaan tidak mendukung argumen bernama")
			}
		}
		if fn.Fn == nil {
			return e.newError(node, "fungsi bawaan '%s' tidak valid", fn.Name)
		}
		previousNode := e.builtinCallNode
		e.builtinCallNode = node
		defer func() { e.builtinCallNode = previousNode }()
		result, err := fn.Fn(args)
		if err != nil {
			var exitErr *object.ExitError
			if errors.As(err, &exitErr) {
				runtimeErr := e.newError(node, "keluar dengan kode %d", exitErr.Code)
				runtimeErr.IsExit = true
				runtimeErr.ExitCode = exitErr.Code
				return runtimeErr
			}
			var runtimeErr *RuntimeError
			if errors.As(err, &runtimeErr) {
				return runtimeErr
			}
			return e.newError(node, "%s", err.Error())
		}
		if result == nil {
			return object.Kosong{}
		}
		return result
	default:
		return e.newError(node, "tidak dapat memanggil nilai bertipe %s", typeLabel(callable))
	}
}

func (e *Evaluator) callFunctionNamed(node ast.Node, fn *object.Fungsi, args []object.Value, names []string) object.Value {
	if e.callDepth+1 > e.maxCallDepth {
		return e.newError(node, "batas kedalaman rekursi terlampaui (maksimum %d)", e.maxCallDepth)
	}
	callFile := e.currentFile()
	callLine, _ := node.Pos()
	kind, name := functionName(fn)
	fnFile := fn.File
	if fnFile == "" {
		fnFile = callFile
	}
	e.callDepth++
	e.pushFrame(callFrame{
		kind:     kind,
		name:     name,
		file:     fnFile,
		callFile: callFile,
		callLine: callLine,
	})
	defer func() {
		e.popFrame()
		e.callDepth--
	}()

	callEnv := object.NewEnclosedEnvironmentWithCapacity(fn.Env, len(fn.Params)+2)
	if errValue := e.bindParams(node, fn, args, names, callEnv); errValue != nil {
		return errValue
	}
	if fn.Self != nil {
		if err := callEnv.Define("diri", fn.Self); err != nil {
			return e.newError(node, "%s", err.Error())
		}
		if fn.Owner != nil && fn.Owner.Parent != nil {
			if err := callEnv.Define("induk", &superProxy{parent: fn.Owner.Parent, self: fn.Self}); err != nil {
				return e.newError(node, "%s", err.Error())
			}
		}
	}
	result := e.evalStatements(fn.Body.Statements, callEnv)
	if returnValue, ok := result.(*returnSignal); ok {
		return returnValue.Value
	}
	if err := runtimeErrorOf(result); err != nil {
		return err
	}
	if isControlFlow(result) {
		return e.newError(node, "alur kontrol tidak valid di dalam fungsi")
	}
	return object.Kosong{}
}

func simpleParams(fn *object.Fungsi) bool {
	if len(fn.ParamSpecs) == 0 {
		return true
	}
	if len(fn.ParamSpecs) != len(fn.Params) {
		return false
	}
	for _, spec := range fn.ParamSpecs {
		if spec.Default != nil || spec.Variadic {
			return false
		}
	}
	return true
}

func (e *Evaluator) bindParams(node ast.Node, fn *object.Fungsi, args []object.Value, names []string, callEnv *object.Environment) object.Value {
	if len(names) == 0 && len(args) == len(fn.Params) && simpleParams(fn) {
		for i, param := range fn.Params {
			if err := callEnv.Define(param.Value, args[i]); err != nil {
				return e.newError(param, "%s", err.Error())
			}
		}
		return nil
	}
	specs := fn.ParamSpecs
	if len(specs) == 0 {
		for _, param := range fn.Params {
			specs = append(specs, &ast.Param{Name: param})
		}
	}
	kind, name := functionName(fn)
	if len(specs) == 0 {
		if len(args) != 0 {
			return e.newError(node, "%s '%s' membutuhkan 0 argumen, tetapi diberikan %d", kind, name, len(args))
		}
		return nil
	}
	named := make(map[string]object.Value, len(names))
	for i, argName := range names {
		if argName == "" {
			continue
		}
		if _, exists := named[argName]; exists {
			return e.newError(node, "argumen bernama '%s' duplikat", argName)
		}
		named[argName] = args[i]
	}
	positional := args
	if len(names) > 0 {
		positionalCount := len(args)
		for i, argName := range names {
			if argName != "" {
				positionalCount = i
				break
			}
		}
		positional = args[:positionalCount]
	}
	known := make(map[string]bool, len(specs))
	variadicIndex := -1
	for i, spec := range specs {
		known[spec.Name.Value] = true
		if spec.Variadic {
			variadicIndex = i
		}
	}
	for argName := range named {
		if !known[argName] {
			return e.newError(node, "%s '%s' tidak memiliki parameter bernama '%s'", kind, name, argName)
		}
	}
	if variadicIndex < 0 && len(positional) > len(specs) {
		return e.newError(node, "%s '%s' membutuhkan %d argumen, tetapi diberikan %d", kind, name, len(specs), len(args))
	}
	for i, spec := range specs {
		if spec.Variadic {
			rest := make([]object.Value, 0)
			if i < len(positional) {
				rest = append(rest, positional[i:]...)
			}
			if err := callEnv.Define(spec.Name.Value, object.NewDaftar(rest...)); err != nil {
				return e.newError(spec.Name, "%s", err.Error())
			}
			continue
		}
		if value, ok := named[spec.Name.Value]; ok {
			if err := callEnv.Define(spec.Name.Value, value); err != nil {
				return e.newError(spec.Name, "%s", err.Error())
			}
			continue
		}
		if i < len(positional) {
			if err := callEnv.Define(spec.Name.Value, positional[i]); err != nil {
				return e.newError(spec.Name, "%s", err.Error())
			}
			continue
		}
		if spec.Default != nil {
			value := e.Eval(spec.Default, callEnv)
			if isAbrupt(value) {
				return value
			}
			if err := callEnv.Define(spec.Name.Value, value); err != nil {
				return e.newError(spec.Name, "%s", err.Error())
			}
			continue
		}
		return e.newError(node, "%s '%s' membutuhkan %d argumen, tetapi diberikan %d", kind, name, len(specs), len(args))
	}
	return nil
}
func (e *Evaluator) CallFromBuiltin(callable object.Value, args []object.Value) (object.Value, error) {
	node := e.builtinCallNode
	if node == nil {
		node = &ast.Base{Token: token.Token{Line: 1, Col: 1}}
	}
	result := e.callValue(node, callable, args)
	if runtimeErr := runtimeErrorOf(result); runtimeErr != nil {
		return nil, runtimeErr
	}
	if isControlFlow(result) {
		return nil, e.newError(node, "alur kontrol tidak valid di dalam fungsi")
	}
	return result, nil
}

func functionName(fn *object.Fungsi) (kind, name string) {
	if fn.Owner != nil {
		return "metode", fn.Owner.Name + "." + fn.Name
	}
	if fn.Name == "" {
		return "fungsi", "anonim"
	}
	return "fungsi", fn.Name
}

func instanceClass(instance *object.Instans) string {
	if instance.Kelas == nil {
		return ""
	}
	return instance.Kelas.Name
}

func (e *Evaluator) evalIndexExpr(node *ast.IndexExpr, env *object.Environment) object.Value {
	container := e.Eval(node.Left, env)
	if isAbrupt(container) {
		return container
	}
	indexValue := e.Eval(node.Index, env)
	if isAbrupt(indexValue) {
		return indexValue
	}
	switch collection := container.(type) {
	case *object.Daftar:
		index, errValue := e.listIndex(collection, node.Index, indexValue)
		if errValue != nil {
			return errValue
		}
		return collection.Elements[index]
	case *object.Peta:
		value, ok, err := collection.Get(indexValue)
		if err != nil {
			return e.newError(node.Index, "%s", err.Error())
		}
		if !ok {
			return e.newError(node, "kunci %s tidak ditemukan pada peta", object.Inspect(indexValue))
		}
		return value
	case *object.Rentang:
		number, ok := indexValue.(object.Angka)
		if !ok {
			return e.newError(node.Index, "indeks rentang harus berupa Angka, bukan %s", typeLabel(indexValue))
		}
		num := float64(number)
		if math.IsNaN(num) || math.IsInf(num, 0) || math.Trunc(num) != num {
			return e.newError(node.Index, "indeks rentang harus berupa bilangan bulat")
		}
		value, ok := collection.At(int64(num))
		if !ok {
			return e.newError(node.Index, "indeks rentang %s di luar batas", object.Inspect(indexValue))
		}
		return object.Angka(value)
	default:
		return e.newError(node, "tidak dapat mengindeks nilai bertipe %s", typeLabel(container))
	}
}

func (e *Evaluator) listIndex(list *object.Daftar, indexNode ast.Node, indexValue object.Value) (int, object.Value) {
	number, ok := indexValue.(object.Angka)
	if !ok {
		return 0, e.newError(indexNode, "indeks daftar harus berupa Angka, bukan %s", typeLabel(indexValue))
	}
	num := float64(number)
	if math.IsNaN(num) || math.IsInf(num, 0) || math.Trunc(num) != num {
		return 0, e.newError(indexNode, "indeks daftar harus berupa bilangan bulat")
	}
	if num < 0 || num >= float64(len(list.Elements)) {
		return 0, e.newError(indexNode, "indeks daftar %s di luar batas", object.Inspect(indexValue))
	}
	return int(num), nil
}

func (e *Evaluator) evalFieldExpr(node *ast.FieldExpr, env *object.Environment) object.Value {
	container := e.Eval(node.Object, env)
	if isAbrupt(container) {
		return container
	}
	switch receiver := container.(type) {
	case *object.Instans:
		if value, ok := receiver.Fields[node.Field]; ok {
			return value
		}
		if method, ok := receiver.LookupMethod(node.Field); ok {
			return method
		}
		return e.newError(node, "field atau metode '%s' tidak ditemukan pada instans %s", node.Field, instanceClass(receiver))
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

func (e *Evaluator) evalNewExpr(node *ast.NewExpr, env *object.Environment) object.Value {
	classValue := e.Eval(node.Class, env)
	if isAbrupt(classValue) {
		return classValue
	}
	kelas, ok := classValue.(*object.Kelas)
	if !ok {
		return e.newError(node, "baru hanya dapat digunakan dengan kelas, bukan %s", typeLabel(classValue))
	}
	args := make([]object.Value, 0, len(node.Args))
	for _, argNode := range node.Args {
		arg := e.Eval(argNode, env)
		if isAbrupt(arg) {
			return arg
		}
		args = append(args, arg)
	}
	instance := object.NewInstance(kelas)
	if initMethod, found := instance.LookupMethod("init"); found {
		result := e.callFunctionNamed(node, initMethod, args, node.ArgNames)
		if err := runtimeErrorOf(result); err != nil {
			return err
		}
		if isControlFlow(result) {
			return e.newError(node, "alur kontrol tidak valid di dalam konstruktor")
		}
		return instance
	}
	if len(args) != 0 {
		return e.newError(node, "kelas '%s' tidak memiliki konstruktor 'init' tetapi menerima %d argumen", kelas.Name, len(args))
	}
	return instance
}

func (e *Evaluator) evalSelfExpr(node *ast.SelfExpr, env *object.Environment) object.Value {
	value, ok := env.Get("diri")
	if !ok {
		return e.newError(node, "diri hanya dapat digunakan di dalam metode")
	}
	instance, ok := value.(*object.Instans)
	if !ok {
		return e.newError(node, "nilai 'diri' bukan instans")
	}
	return instance
}

func (e *Evaluator) evalSuperExpr(node *ast.SuperExpr, env *object.Environment) object.Value {
	value, ok := env.Get("induk")
	if !ok {
		return e.newError(node, "induk hanya dapat digunakan di dalam metode kelas yang memiliki induk")
	}
	proxy, ok := value.(*superProxy)
	if !ok {
		return e.newError(node, "nilai 'induk' tidak valid")
	}
	return proxy
}

func typeLabel(v object.Value) string {
	name := object.TypeName(v)
	if name == "" {
		return name
	}
	return strings.ToUpper(name[:1]) + name[1:]
}
