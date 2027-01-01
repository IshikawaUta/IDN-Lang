package vm

import (
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"unicode"

	"github.com/IshikawaUta/IDN-Lang/ast"
	"github.com/IshikawaUta/IDN-Lang/evaluator"
	"github.com/IshikawaUta/IDN-Lang/lexer"
	"github.com/IshikawaUta/IDN-Lang/object"
	"github.com/IshikawaUta/IDN-Lang/parser"
	"github.com/IshikawaUta/IDN-Lang/token"
)

const DefaultMaxDepth = 10000

type opcode uint8

const (
	opConstant opcode = iota
	opNil
	opPop
	opGet
	opSet
	opDefine
	opDefineConst
	opArray
	opMapNew
	opMapSet
	opPrefix
	opInfix
	opAnd
	opOr
	opCall
	opResolveCallField
	opIndex
	opSetIndex
	opCheckSetIndexContainer
	opCheckSetIndexKey
	opGetField
	opCheckSetField
	opSetField
	opNew
	opCheckNewClass
	opSelf
	opSuper
	opFunc
	opClass
	opImport
	opIf
	opWhile
	opFor
	opTry
	opThrow
	opReturn
	opBreak
	opContinue
	opBlock
)

type position struct {
	line int
	col  int
}

type instruction struct {
	op    opcode
	a     int
	b     int
	value any
	pos   position
}

type chunk struct {
	code      []instruction
	constants []any
	names     []string
	positions []position
}

type functionData struct {
	name   string
	params []*ast.Identifier
	body   *ast.BlockStmt
	chunk  *chunk
}

type namedPosition struct {
	name string
	pos  position
}

type classData struct {
	name        string
	parent      string
	parentPos   position
	hasParent   bool
	mixins      []namedPosition
	methods     map[string]*functionData
	methodOrder []string
}

type ifData struct {
	consequence *chunk
	alternative *chunk
}

type whileData struct {
	condition *chunk
	body      *chunk
}

type forData struct {
	iterable    *chunk
	body        *chunk
	variable    string
	iterablePos position
}

type tryData struct {
	body     *chunk
	catch    *chunk
	variable string
}

type flow uint8

const (
	flowNormal flow = iota
	flowReturn
	flowBreak
	flowContinue
)

type result struct {
	value object.Value
	flow  flow
	err   *evaluator.RuntimeError
}

type frame struct {
	kind     string
	name     string
	file     string
	callFile string
	callLine int
}

type superProxy struct {
	parent *object.Kelas
	self   *object.Instans
}

func (*superProxy) Type() string { return "kelas" }

func (s *superProxy) Inspect() string { return "<kelas " + s.parent.Name + ">" }

type VM struct {
	filename       string
	frames         []frame
	callDepth      int
	maxCallDepth   int
	globalEnv      *object.Environment
	builtinModules map[string]*object.Modul
	packageModules map[string]string
	moduleCache    map[string]*object.Modul
	moduleStack    []string
	moduleNames    []string
	builtinPos     position
	maxSteps       int
	steps          int
}

func New() *VM {
	return &VM{
		filename:       "main.idn",
		frames:         []frame{{kind: "program", name: "program utama", file: "main.idn"}},
		maxCallDepth:   DefaultMaxDepth,
		builtinModules: make(map[string]*object.Modul),
		packageModules: make(map[string]string),
		moduleCache:    make(map[string]*object.Modul),
	}
}

func (v *VM) SetFilename(filename string) {
	v.filename = filename
	if len(v.frames) == 1 && v.frames[0].kind == "program" {
		v.frames[0].file = filename
	}
}

func (v *VM) SetGlobalEnvironment(env *object.Environment) { v.globalEnv = env }

func (v *VM) SetMaxDepth(depth int) {
	if depth > 0 {
		v.maxCallDepth = depth
	}
}

func (v *VM) SetMaxSteps(steps int) {
	if steps > 0 {
		v.maxSteps = steps
	}
}

func (v *VM) RegisterModule(name string, modul *object.Modul) {
	if v.builtinModules == nil {
		v.builtinModules = make(map[string]*object.Modul)
	}
	v.builtinModules[name] = modul
}

func (v *VM) RegisterModules(modules map[string]*object.Modul) {
	for name, modul := range modules {
		v.RegisterModule(name, modul)
	}
}

func (v *VM) RegisterPackageModule(name, path string) {
	if v.packageModules == nil {
		v.packageModules = make(map[string]string)
	}
	v.packageModules[name] = path
}

func (v *VM) Eval(node ast.Node, env *object.Environment) object.Value {
	program, ok := node.(*ast.Program)
	if !ok {
		return v.newError(position{line: 1, col: 1}, "node tidak dikenal %T", node)
	}
	compiled := compileProgram(program)
	result := v.runChunk(compiled, env)
	if result.err != nil {
		return result.err
	}
	if result.flow != flowNormal {
		return v.newError(position{line: 1, col: 1}, "alur kontrol tidak valid di tingkat atas program")
	}
	return result.value
}

func (v *VM) CallFromBuiltin(callable object.Value, args []object.Value) (object.Value, error) {
	pos := v.builtinPos
	if pos.line == 0 {
		pos = position{line: 1, col: 1}
	}
	result := v.callValue(pos, callable, args)
	if result.err != nil {
		return nil, result.err
	}
	if result.flow != flowNormal {
		return nil, v.newError(pos, "alur kontrol tidak valid di dalam fungsi")
	}
	return result.value, nil
}

func (v *VM) currentFile() string {
	if len(v.frames) > 0 {
		return v.frames[len(v.frames)-1].file
	}
	return v.filename
}

func (v *VM) pushFrame(frame frame) { v.frames = append(v.frames, frame) }

func (v *VM) popFrame() {
	if len(v.frames) > 1 {
		v.frames = v.frames[:len(v.frames)-1]
	}
}

func (v *VM) captureStack(errFile string, errLine int) []evaluator.StackFrame {
	if len(v.frames) == 0 {
		return []evaluator.StackFrame{{Kind: "program", Name: "program utama", File: errFile, Line: errLine}}
	}
	frames := make([]evaluator.StackFrame, 0, len(v.frames))
	top := v.frames[len(v.frames)-1]
	frames = append(frames, evaluator.StackFrame{Kind: top.kind, Name: top.name, File: errFile, Line: errLine})
	for i := len(v.frames) - 1; i >= 1; i-- {
		caller := v.frames[i-1]
		callee := v.frames[i]
		frames = append(frames, evaluator.StackFrame{Kind: caller.kind, Name: caller.name, File: callee.callFile, Line: callee.callLine})
	}
	return frames
}

func (v *VM) newError(pos position, format string, args ...any) *evaluator.RuntimeError {
	file := v.currentFile()
	return &evaluator.RuntimeError{
		Filename: file,
		Line:     pos.line,
		Col:      pos.col,
		Message:  fmt.Sprintf(format, args...),
		Stack:    v.captureStack(file, pos.line),
	}
}

func (v *VM) errorResult(pos position, format string, args ...any) result {
	return result{err: v.newError(pos, format, args...)}
}

func (v *VM) runChunk(code *chunk, env *object.Environment) result {
	stack := make([]object.Value, 0, 8)
	for ip := 0; ip < len(code.code); ip++ {
		ins := code.code[ip]
		if v.maxSteps > 0 {
			v.steps++
			if v.steps > v.maxSteps {
				return v.errorResult(ins.pos, "batas langkah eksekusi terlampaui (maksimum %d)", v.maxSteps)
			}
		}
		switch ins.op {
		case opConstant:
			stack = append(stack, code.constants[ins.a].(object.Value))
		case opNil:
			stack = append(stack, object.Kosong{})
		case opPop:
			if len(stack) > 0 {
				stack = stack[:len(stack)-1]
			}
		case opGet:
			value, ok := env.Get(code.names[ins.a])
			if !ok {
				return v.errorResult(ins.pos, "identifier '%s' belum dideklarasikan", code.names[ins.a])
			}
			stack = append(stack, value)
		case opSet:
			value := popValue(&stack)
			if err := env.Set(code.names[ins.a], value); err != nil {
				return v.errorResult(ins.pos, "%s", err.Error())
			}
			stack = append(stack, nil)
		case opDefine:
			value := popValue(&stack)
			if err := env.Define(code.names[ins.a], value); err != nil {
				return v.errorResult(ins.pos, "%s", err.Error())
			}
			stack = append(stack, nil)
		case opDefineConst:
			value := popValue(&stack)
			if err := env.DefineConst(code.names[ins.a], value); err != nil {
				return v.errorResult(ins.pos, "%s", err.Error())
			}
			stack = append(stack, nil)
		case opArray:
			values := popValues(&stack, ins.a)
			elements := make([]object.Value, len(values))
			copy(elements, values)
			stack = append(stack, object.NewDaftar(elements...))
		case opMapNew:
			stack = append(stack, object.NewPeta())
		case opMapSet:
			value := popValue(&stack)
			key := popValue(&stack)
			peta, ok := peekValue(stack, 0).(*object.Peta)
			if !ok {
				return v.errorResult(ins.pos, "nilai peta tidak valid")
			}
			if err := peta.Set(key, value); err != nil {
				return v.errorResult(ins.pos, "%s", err.Error())
			}
		case opPrefix:
			right := popValue(&stack)
			value := v.evalPrefix(ins.pos, ins.value.(string), right)
			if err, ok := value.(*evaluator.RuntimeError); ok {
				return result{err: err}
			}
			stack = append(stack, value)
		case opInfix:
			right := popValue(&stack)
			left := popValue(&stack)
			value := v.evalInfix(ins.pos, ins.value.(string), left, right)
			if err, ok := value.(*evaluator.RuntimeError); ok {
				return result{err: err}
			}
			stack = append(stack, value)
		case opAnd, opOr:
			left := popValue(&stack)
			if ins.op == opAnd && !object.IsTruthy(left) {
				stack = append(stack, object.FALSE)
				continue
			}
			if ins.op == opOr && object.IsTruthy(left) {
				stack = append(stack, object.TRUE)
				continue
			}
			rightResult := v.runChunk(ins.value.(*chunk), env)
			if rightResult.err != nil || rightResult.flow != flowNormal {
				return rightResult
			}
			stack = append(stack, object.Boolean(object.IsTruthy(rightResult.value)))
		case opCall:
			args := popValues(&stack, ins.a)
			callable := popValue(&stack)
			callResult := v.callValue(ins.pos, callable, args)
			if callResult.err != nil || callResult.flow != flowNormal {
				return callResult
			}
			stack = append(stack, callResult.value)
		case opResolveCallField:
			receiver := popValue(&stack)
			callable, err := v.resolveFieldCall(ins.pos, receiver, code.names[ins.a])
			if err != nil {
				return result{err: err}
			}
			stack = append(stack, callable)
		case opIndex:
			index := popValue(&stack)
			container := popValue(&stack)
			indexPos := ins.pos
			if stored, ok := ins.value.(position); ok {
				indexPos = stored
			}
			value, err := v.evalIndex(ins.pos, indexPos, container, index)
			if err != nil {
				return result{err: err}
			}
			stack = append(stack, value)
		case opCheckSetIndexContainer:
			container := peekValue(stack, 0)
			switch container.(type) {
			case *object.Daftar, *object.Peta:
			default:
				return v.errorResult(ins.pos, "tidak dapat mengatur indeks pada nilai bertipe %s", typeLabel(container))
			}
		case opCheckSetIndexKey:
			index := peekValue(stack, 0)
			container := peekValue(stack, 1)
			if err := v.checkSetIndexKey(ins.pos, container, index); err != nil {
				return result{err: err}
			}
		case opSetIndex:
			value := popValue(&stack)
			index := popValue(&stack)
			container := popValue(&stack)
			if err := v.setIndex(ins.pos, container, index, value); err != nil {
				return result{err: err}
			}
			stack = append(stack, nil)
		case opGetField:
			receiver := popValue(&stack)
			value, err := v.getField(ins.pos, receiver, code.names[ins.a])
			if err != nil {
				return result{err: err}
			}
			stack = append(stack, value)
		case opCheckSetField:
			receiver := peekValue(stack, 0)
			if _, ok := receiver.(*object.Instans); !ok {
				return v.errorResult(ins.pos, "tidak dapat mengatur field '%s' pada nilai bertipe %s", code.names[ins.a], typeLabel(receiver))
			}
		case opSetField:
			value := popValue(&stack)
			receiver := popValue(&stack)
			instance, ok := receiver.(*object.Instans)
			if !ok {
				return v.errorResult(ins.pos, "tidak dapat mengatur field '%s' pada nilai bertipe %s", code.names[ins.a], typeLabel(receiver))
			}
			instance.Fields[code.names[ins.a]] = value
			stack = append(stack, nil)
		case opCheckNewClass:
			classValue := peekValue(stack, 0)
			if _, ok := classValue.(*object.Kelas); !ok {
				return v.errorResult(ins.pos, "baru hanya dapat digunakan dengan kelas, bukan %s", typeLabel(classValue))
			}
		case opNew:
			args := popValues(&stack, ins.a)
			classValue := popValue(&stack)
			value, err := v.newInstance(ins.pos, classValue, args)
			if err != nil {
				return result{err: err}
			}
			stack = append(stack, value)
		case opSelf:
			value, ok := env.Get("diri")
			if !ok {
				return v.errorResult(ins.pos, "diri hanya dapat digunakan di dalam metode")
			}
			instance, ok := value.(*object.Instans)
			if !ok {
				return v.errorResult(ins.pos, "nilai 'diri' bukan instans")
			}
			stack = append(stack, instance)
		case opSuper:
			value, ok := env.Get("induk")
			if !ok {
				return v.errorResult(ins.pos, "induk hanya dapat digunakan di dalam metode kelas yang memiliki induk")
			}
			proxy, ok := value.(*superProxy)
			if !ok {
				return v.errorResult(ins.pos, "nilai 'induk' tidak valid")
			}
			stack = append(stack, proxy)
		case opFunc:
			data := ins.value.(*functionData)
			stack = append(stack, &object.Fungsi{Name: data.name, Params: data.params, Body: data.body, Env: env, File: v.currentFile(), Chunk: data})
		case opClass:
			data := ins.value.(*classData)
			classValue, err := v.makeClass(ins.pos, data, env)
			if err != nil {
				return result{err: err}
			}
			stack = append(stack, classValue)
		case opImport:
			moduleResult := v.importModule(ins.pos, ins.value.(string), env)
			if moduleResult.err != nil || moduleResult.flow != flowNormal {
				return moduleResult
			}
			stack = append(stack, moduleResult.value)
		case opIf:
			condition := popValue(&stack)
			data := ins.value.(*ifData)
			var branch *chunk
			if object.IsTruthy(condition) {
				branch = data.consequence
			} else {
				branch = data.alternative
			}
			if branch == nil {
				stack = append(stack, nil)
				continue
			}
			branchResult := v.runChunk(branch, object.NewEnclosedEnvironment(env))
			if branchResult.err != nil || branchResult.flow != flowNormal {
				return branchResult
			}
			stack = append(stack, branchResult.value)
		case opWhile:
			data := ins.value.(*whileData)
		outerWhile:
			for {
				conditionResult := v.runChunk(data.condition, env)
				if conditionResult.err != nil || conditionResult.flow != flowNormal {
					return conditionResult
				}
				if !object.IsTruthy(conditionResult.value) {
					break
				}
				bodyResult := v.runChunk(data.body, object.NewEnclosedEnvironment(env))
				if bodyResult.err != nil {
					return bodyResult
				}
				switch bodyResult.flow {
				case flowNormal:
				case flowBreak:
					break outerWhile
				case flowContinue:
					continue outerWhile
				case flowReturn:
					return bodyResult
				}
			}
			stack = append(stack, nil)
		case opFor:
			data := ins.value.(*forData)
			iterableResult := v.runChunk(data.iterable, env)
			if iterableResult.err != nil || iterableResult.flow != flowNormal {
				return iterableResult
			}
			elements, err := v.iterableValues(data.iterablePos, iterableResult.value)
			if err != nil {
				return result{err: err}
			}
		outerFor:
			for _, element := range elements {
				if v.maxSteps > 0 {
					v.steps++
					if v.steps > v.maxSteps {
						return v.errorResult(ins.pos, "batas langkah eksekusi terlampaui (maksimum %d)", v.maxSteps)
					}
				}
				iterationEnv := object.NewEnclosedEnvironment(env)
				if defineErr := iterationEnv.Define(data.variable, element); defineErr != nil {
					return v.errorResult(ins.pos, "%s", defineErr.Error())
				}
				bodyResult := v.runChunk(data.body, object.NewEnclosedEnvironment(iterationEnv))
				if bodyResult.err != nil {
					return bodyResult
				}
				switch bodyResult.flow {
				case flowNormal:
				case flowBreak:
					break outerFor
				case flowContinue:
					continue outerFor
				case flowReturn:
					return bodyResult
				}
			}
			stack = append(stack, nil)
		case opTry:
			data := ins.value.(*tryData)
			bodyResult := v.runChunk(data.body, object.NewEnclosedEnvironment(env))
			if bodyResult.err == nil {
				if bodyResult.flow != flowNormal {
					return bodyResult
				}
				stack = append(stack, bodyResult.value)
				continue
			}
			caught := object.Value(object.Teks(bodyResult.err.Message))
			if bodyResult.err.IsThrow {
				caught = bodyResult.err.Thrown
			}
			if caught == nil {
				caught = object.Kosong{}
			}
			catchEnv := object.NewEnclosedEnvironment(env)
			if defineErr := catchEnv.Define(data.variable, caught); defineErr != nil {
				return v.errorResult(ins.pos, "%s", defineErr.Error())
			}
			catchResult := v.runChunk(data.catch, catchEnv)
			if catchResult.err != nil || catchResult.flow != flowNormal {
				return catchResult
			}
			stack = append(stack, catchResult.value)
		case opThrow:
			value := popValue(&stack)
			messageValue, formatErr := object.Format(value)
			if formatErr != nil {
				return v.errorResult(ins.pos, "%s", formatErr.Error())
			}
			runtimeErr := v.newError(ins.pos, "nilai dilempar: %s", messageValue)
			runtimeErr.Thrown = value
			runtimeErr.IsThrow = true
			return result{err: runtimeErr}
		case opReturn:
			return result{value: popValue(&stack), flow: flowReturn}
		case opBreak:
			return result{flow: flowBreak}
		case opContinue:
			return result{flow: flowContinue}
		case opBlock:
			blockResult := v.runChunk(ins.value.(*chunk), object.NewEnclosedEnvironment(env))
			if blockResult.err != nil || blockResult.flow != flowNormal {
				return blockResult
			}
			stack = append(stack, blockResult.value)
		default:
			return v.errorResult(ins.pos, "instruksi VM tidak dikenal")
		}
	}
	return result{value: lastValue(stack)}
}

func lastValue(stack []object.Value) object.Value {
	if len(stack) == 0 {
		return nil
	}
	return stack[len(stack)-1]
}

func popValue(stack *[]object.Value) object.Value {
	values := *stack
	if len(values) == 0 {
		return nil
	}
	value := values[len(values)-1]
	*stack = values[:len(values)-1]
	return value
}

func popValues(stack *[]object.Value, count int) []object.Value {
	values := *stack
	if count <= 0 {
		return nil
	}
	if count > len(values) {
		count = len(values)
	}
	start := len(values) - count
	*stack = values[:start]
	return values[start:]
}

func peekValue(stack []object.Value, depth int) object.Value {
	index := len(stack) - 1 - depth
	if index < 0 {
		return nil
	}
	return stack[index]
}

func (v *VM) callValue(pos position, callable object.Value, args []object.Value) result {
	switch fn := callable.(type) {
	case *object.Fungsi:
		return v.callFunction(pos, fn, args)
	case *object.Builtin:
		if fn.Fn == nil {
			return v.errorResult(pos, "fungsi bawaan '%s' tidak valid", fn.Name)
		}
		previous := v.builtinPos
		v.builtinPos = pos
		value, err := fn.Fn(args)
		v.builtinPos = previous
		if err != nil {
			var runtimeErr *evaluator.RuntimeError
			if errors.As(err, &runtimeErr) {
				return result{err: runtimeErr}
			}
			return v.errorResult(pos, "%s", err.Error())
		}
		if value == nil {
			value = object.Kosong{}
		}
		return result{value: value}
	default:
		return v.errorResult(pos, "tidak dapat memanggil nilai bertipe %s", typeLabel(callable))
	}
}

func (v *VM) callFunction(pos position, fn *object.Fungsi, args []object.Value) result {
	if len(args) != len(fn.Params) {
		kind, name := functionName(fn)
		return v.errorResult(pos, "%s '%s' membutuhkan %d argumen, tetapi diberikan %d", kind, name, len(fn.Params), len(args))
	}
	if v.callDepth+1 > v.maxCallDepth {
		return v.errorResult(pos, "batas kedalaman rekursi terlampaui (maksimum %d)", v.maxCallDepth)
	}
	data, ok := fn.Chunk.(*functionData)
	if !ok {
		if fn.Body == nil {
			return v.errorResult(pos, "fungsi '%s' tidak memiliki badan", fn.Name)
		}
		data = compileFunction(fn.Name, fn.Params, fn.Body)
	}
	callFile := v.currentFile()
	kind, name := functionName(fn)
	fnFile := fn.File
	if fnFile == "" {
		fnFile = callFile
	}
	v.callDepth++
	v.pushFrame(frame{kind: kind, name: name, file: fnFile, callFile: callFile, callLine: pos.line})
	defer func() {
		v.popFrame()
		v.callDepth--
	}()

	callEnv := object.NewEnclosedEnvironmentWithCapacity(fn.Env, len(fn.Params)+2)
	for i, param := range fn.Params {
		if err := callEnv.Define(param.Value, args[i]); err != nil {
			return v.errorResult(pos, "%s", err.Error())
		}
	}
	if fn.Self != nil {
		if err := callEnv.Define("diri", fn.Self); err != nil {
			return v.errorResult(pos, "%s", err.Error())
		}
		if fn.Owner != nil && fn.Owner.Parent != nil {
			if err := callEnv.Define("induk", &superProxy{parent: fn.Owner.Parent, self: fn.Self}); err != nil {
				return v.errorResult(pos, "%s", err.Error())
			}
		}
	}
	callResult := v.runChunk(data.chunk, callEnv)
	if callResult.err != nil {
		return callResult
	}
	if callResult.flow == flowReturn {
		return result{value: callResult.value}
	}
	if callResult.flow != flowNormal {
		return v.errorResult(pos, "alur kontrol tidak valid di dalam fungsi")
	}
	return result{value: object.Kosong{}}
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

func (v *VM) makeClass(pos position, data *classData, env *object.Environment) (object.Value, *evaluator.RuntimeError) {
	var parent *object.Kelas
	if data.hasParent {
		parentPos := data.parentPos
		if parentPos.line == 0 {
			parentPos = pos
		}
		value, ok := env.Get(data.parent)
		if !ok {
			return nil, v.newError(parentPos, "kelas induk '%s' belum dideklarasikan", data.parent)
		}
		var isClass bool
		parent, isClass = value.(*object.Kelas)
		if !isClass {
			return nil, v.newError(parentPos, "kelas induk '%s' bukan kelas, melainkan %s", data.parent, typeLabel(value))
		}
	}
	mixins := make([]*object.Kelas, 0, len(data.mixins))
	for _, entry := range data.mixins {
		mixinPos := entry.pos
		if mixinPos.line == 0 {
			mixinPos = pos
		}
		value, ok := env.Get(entry.name)
		if !ok {
			return nil, v.newError(mixinPos, "mixin '%s' belum dideklarasikan", entry.name)
		}
		mixin, isClass := value.(*object.Kelas)
		if !isClass {
			return nil, v.newError(mixinPos, "mixin '%s' bukan kelas, melainkan %s", entry.name, typeLabel(value))
		}
		mixins = append(mixins, mixin)
	}
	methods := make(map[string]*object.Fungsi, len(data.methods))
	for _, name := range data.methodOrder {
		method := data.methods[name]
		methods[name] = &object.Fungsi{Name: name, Params: method.params, Body: method.body, Env: env, File: v.currentFile(), Chunk: method}
	}
	return object.NewKelasWithMixins(data.name, parent, mixins, methods), nil
}

func (v *VM) newInstance(pos position, classValue object.Value, args []object.Value) (object.Value, *evaluator.RuntimeError) {
	kelas, ok := classValue.(*object.Kelas)
	if !ok {
		return nil, v.newError(pos, "baru hanya dapat digunakan dengan kelas, bukan %s", typeLabel(classValue))
	}
	instance := object.NewInstance(kelas)
	if initMethod, found := instance.LookupMethod("init"); found {
		result := v.callFunction(pos, initMethod, args)
		if result.err != nil {
			return nil, result.err
		}
		if result.flow != flowNormal {
			return nil, v.newError(pos, "alur kontrol tidak valid di dalam konstruktor")
		}
		return instance, nil
	}
	if len(args) != 0 {
		return nil, v.newError(pos, "kelas '%s' tidak memiliki konstruktor 'init' tetapi menerima %d argumen", kelas.Name, len(args))
	}
	return instance, nil
}

func (v *VM) resolveFieldCall(pos position, receiver object.Value, field string) (object.Value, *evaluator.RuntimeError) {
	switch value := receiver.(type) {
	case *object.Instans:
		if fieldValue, exists := value.Fields[field]; exists {
			return fieldValue, nil
		}
		if method, found := value.LookupMethod(field); found {
			return method, nil
		}
		return nil, v.newError(pos, "metode '%s' tidak ditemukan pada instans %s", field, instanceClass(value))
	case *object.Modul:
		export, found := value.Lookup(field)
		if !found {
			return nil, v.newError(pos, "modul '%s' tidak memiliki '%s'", value.Name, field)
		}
		return export, nil
	case *superProxy:
		method, found := value.parent.LookupMethod(field)
		if !found {
			return nil, v.newError(pos, "metode '%s' tidak ditemukan pada kelas induk %s", field, value.parent.Name)
		}
		return method.Bind(value.self), nil
	default:
		return nil, v.newError(pos, "tidak dapat memanggil metode '%s' pada nilai bertipe %s", field, typeLabel(receiver))
	}
}

func (v *VM) getField(pos position, receiver object.Value, field string) (object.Value, *evaluator.RuntimeError) {
	switch value := receiver.(type) {
	case *object.Instans:
		if fieldValue, ok := value.Fields[field]; ok {
			return fieldValue, nil
		}
		if method, ok := value.LookupMethod(field); ok {
			return method, nil
		}
		return nil, v.newError(pos, "field atau metode '%s' tidak ditemukan pada instans %s", field, instanceClass(value))
	case *object.Modul:
		if fieldValue, ok := value.Lookup(field); ok {
			return fieldValue, nil
		}
		return nil, v.newError(pos, "modul '%s' tidak memiliki '%s'", value.Name, field)
	case *superProxy:
		method, ok := value.parent.LookupMethod(field)
		if !ok {
			return nil, v.newError(pos, "metode '%s' tidak ditemukan pada kelas induk %s", field, value.parent.Name)
		}
		return method.Bind(value.self), nil
	default:
		return nil, v.newError(pos, "tidak dapat mengakses field '%s' pada nilai bertipe %s", field, typeLabel(receiver))
	}
}

func (v *VM) evalIndex(pos, indexPos position, container, index object.Value) (object.Value, *evaluator.RuntimeError) {
	switch collection := container.(type) {
	case *object.Daftar:
		position, err := v.listIndex(indexPos, collection, index)
		if err != nil {
			return nil, err
		}
		return collection.Elements[position], nil
	case *object.Peta:
		value, ok, err := collection.Get(index)
		if err != nil {
			return nil, v.newError(indexPos, "%s", err.Error())
		}
		if !ok {
			return nil, v.newError(pos, "kunci %s tidak ditemukan pada peta", object.Inspect(index))
		}
		return value, nil
	default:
		return nil, v.newError(pos, "tidak dapat mengindeks nilai bertipe %s", typeLabel(container))
	}
}

func (v *VM) checkSetIndexKey(pos position, container, index object.Value) *evaluator.RuntimeError {
	switch collection := container.(type) {
	case *object.Daftar:
		_, err := v.listIndex(pos, collection, index)
		return err
	case *object.Peta:
		if _, _, err := collection.Get(index); err != nil {
			return v.newError(pos, "%s", err.Error())
		}
		return nil
	default:
		return v.newError(pos, "tidak dapat mengatur indeks pada nilai bertipe %s", typeLabel(container))
	}
}

func (v *VM) setIndex(pos position, container, index, value object.Value) *evaluator.RuntimeError {
	switch collection := container.(type) {
	case *object.Daftar:
		position, err := v.listIndex(pos, collection, index)
		if err != nil {
			return err
		}
		collection.Elements[position] = value
		return nil
	case *object.Peta:
		if _, _, err := collection.Get(index); err != nil {
			return v.newError(pos, "%s", err.Error())
		}
		if err := collection.Set(index, value); err != nil {
			return v.newError(pos, "%s", err.Error())
		}
		return nil
	default:
		return v.newError(pos, "tidak dapat mengatur indeks pada nilai bertipe %s", typeLabel(container))
	}
}

func (v *VM) listIndex(pos position, list *object.Daftar, indexValue object.Value) (int, *evaluator.RuntimeError) {
	number, ok := indexValue.(object.Angka)
	if !ok {
		return 0, v.newError(pos, "indeks daftar harus berupa Angka, bukan %s", typeLabel(indexValue))
	}
	num := float64(number)
	if math.IsNaN(num) || math.IsInf(num, 0) || math.Trunc(num) != num {
		return 0, v.newError(pos, "indeks daftar harus berupa bilangan bulat")
	}
	if num < 0 || num >= float64(len(list.Elements)) {
		return 0, v.newError(pos, "indeks daftar %s di luar batas", object.Inspect(indexValue))
	}
	return int(num), nil
}

func (v *VM) iterableValues(pos position, iterable object.Value) ([]object.Value, *evaluator.RuntimeError) {
	switch value := iterable.(type) {
	case *object.Daftar:
		elements := make([]object.Value, len(value.Elements))
		copy(elements, value.Elements)
		return elements, nil
	case *object.Peta:
		return value.Keys(), nil
	case object.Teks:
		elements := make([]object.Value, 0, len([]rune(string(value))))
		for _, r := range string(value) {
			elements = append(elements, object.Teks(string(r)))
		}
		return elements, nil
	default:
		return nil, v.newError(pos, "tidak dapat mengiterasi nilai bertipe %s", typeLabel(iterable))
	}
}

func (v *VM) evalPrefix(pos position, operator string, right object.Value) object.Value {
	switch operator {
	case "!":
		return object.Boolean(!object.IsTruthy(right))
	case "-":
		number, ok := right.(object.Angka)
		if !ok {
			return v.newError(pos, "operator '-' hanya dapat digunakan untuk Angka, bukan %s", typeLabel(right))
		}
		return object.Angka(-float64(number))
	default:
		return v.newError(pos, "operator prefix tidak dikenal '%s'", operator)
	}
}

func (v *VM) evalInfix(pos position, operator string, left, right object.Value) object.Value {
	switch operator {
	case "==":
		return object.Boolean(object.Equals(left, right))
	case "!=":
		return object.Boolean(!object.Equals(left, right))
	case "+":
		return v.evalPlus(pos, left, right)
	case "-", "*", "/", "%":
		return v.evalArithmetic(pos, operator, left, right)
	case "<", ">", "<=", ">=":
		return v.evalComparison(pos, operator, left, right)
	default:
		return v.newError(pos, "operator tidak dikenal '%s'", operator)
	}
}

func (v *VM) evalPlus(pos position, left, right object.Value) object.Value {
	switch l := left.(type) {
	case object.Angka:
		r, ok := right.(object.Angka)
		if !ok {
			return v.newError(pos, "operator '+' tidak dapat digunakan untuk %s dan %s", typeLabel(left), typeLabel(right))
		}
		return object.Angka(float64(l) + float64(r))
	case object.Teks:
		r, ok := right.(object.Teks)
		if !ok {
			return v.newError(pos, "operator '+' tidak dapat digunakan untuk %s dan %s", typeLabel(left), typeLabel(right))
		}
		return object.Teks(string(l) + string(r))
	case *object.Daftar:
		r, ok := right.(*object.Daftar)
		if !ok {
			return v.newError(pos, "operator '+' tidak dapat digunakan untuk %s dan %s", typeLabel(left), typeLabel(right))
		}
		elements := make([]object.Value, 0, len(l.Elements)+len(r.Elements))
		elements = append(elements, l.Elements...)
		elements = append(elements, r.Elements...)
		return object.NewDaftar(elements...)
	default:
		return v.newError(pos, "operator '+' tidak dapat digunakan untuk %s dan %s", typeLabel(left), typeLabel(right))
	}
}

func (v *VM) evalArithmetic(pos position, operator string, left, right object.Value) object.Value {
	l, ok := left.(object.Angka)
	if !ok {
		return v.newError(pos, "operator '%s' hanya dapat digunakan untuk Angka, bukan %s", operator, typeLabel(left))
	}
	r, ok := right.(object.Angka)
	if !ok {
		return v.newError(pos, "operator '%s' hanya dapat digunakan untuk Angka, bukan %s", operator, typeLabel(right))
	}
	switch operator {
	case "-":
		return object.Angka(float64(l) - float64(r))
	case "*":
		return object.Angka(float64(l) * float64(r))
	case "/":
		if float64(r) == 0 {
			return v.newError(pos, "pembagian dengan nol")
		}
		return object.Angka(float64(l) / float64(r))
	case "%":
		if float64(r) == 0 {
			return v.newError(pos, "modulus dengan nol")
		}
		return object.Angka(math.Mod(float64(l), float64(r)))
	default:
		return v.newError(pos, "operator aritmetika tidak dikenal '%s'", operator)
	}
}

func (v *VM) evalComparison(pos position, operator string, left, right object.Value) object.Value {
	switch l := left.(type) {
	case object.Angka:
		r, ok := right.(object.Angka)
		if !ok {
			return v.newError(pos, "operator '%s' hanya dapat membandingkan sesama Angka atau sesama Teks", operator)
		}
		return object.Boolean(compareNumbers(operator, float64(l), float64(r)))
	case object.Teks:
		r, ok := right.(object.Teks)
		if !ok {
			return v.newError(pos, "operator '%s' hanya dapat membandingkan sesama Angka atau sesama Teks", operator)
		}
		return object.Boolean(compareStrings(operator, string(l), string(r)))
	default:
		return v.newError(pos, "operator '%s' hanya dapat membandingkan sesama Angka atau sesama Teks", operator)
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

func typeLabel(value object.Value) string {
	name := object.TypeName(value)
	if name == "" {
		return name
	}
	return strings.ToUpper(name[:1]) + name[1:]
}

func instanceClass(instance *object.Instans) string {
	if instance.Kelas == nil {
		return ""
	}
	return instance.Kelas.Name
}

func (v *VM) importModule(pos position, path string, env *object.Environment) result {
	if isLocalImportPath(path) {
		return v.loadLocalModule(pos, path, env)
	}
	if packagePath, ok := v.packageModules[path]; ok {
		resolved := packagePath
		if !filepath.IsAbs(resolved) {
			resolved = filepath.Clean(filepath.Join(filepath.Dir(v.currentFile()), resolved))
		}
		return v.loadModule(pos, path, path, resolved, env)
	}
	modul, ok := v.builtinModules[path]
	if !ok {
		return v.errorResult(pos, "modul '%s' tidak ditemukan", path)
	}
	if err := env.Define(path, modul); err != nil {
		return v.errorResult(pos, "%s", err.Error())
	}
	return result{value: nil}
}

func isLocalImportPath(path string) bool {
	return strings.HasPrefix(path, "./") || strings.HasPrefix(path, "../")
}

func (v *VM) loadLocalModule(pos position, path string, env *object.Environment) result {
	moduleName, err := localModuleName(path)
	if err != nil {
		return v.errorResult(pos, "%s", err.Error())
	}
	importerFile := v.currentFile()
	candidate := path
	if !strings.HasSuffix(candidate, ".idn") {
		candidate += ".idn"
	}
	resolved := filepath.Clean(filepath.Join(filepath.Dir(importerFile), candidate))
	return v.loadModule(pos, path, moduleName, resolved, env)
}

func (v *VM) loadModule(pos position, path, moduleName, resolved string, env *object.Environment) result {
	importerFile := v.currentFile()
	absolute, err := filepath.Abs(resolved)
	if err != nil {
		return v.errorResult(pos, "tidak dapat menyelesaikan path modul '%s': %v", path, err)
	}
	if cycleIndex := v.moduleStackIndex(absolute); cycleIndex >= 0 {
		chain := append([]string{}, v.moduleNames[cycleIndex:]...)
		chain = append(chain, moduleName)
		return v.errorResult(pos, "impor melingkar terdeteksi: %s", strings.Join(chain, " -> "))
	}
	if cached, ok := v.moduleCache[absolute]; ok {
		if defineErr := env.Define(moduleName, cached); defineErr != nil {
			return v.errorResult(pos, "%s", defineErr.Error())
		}
		return result{value: nil}
	}
	data, readErr := os.ReadFile(resolved) //nolint:gosec // path modul ditentukan oleh program IDN
	if readErr != nil {
		return v.errorResult(pos, "tidak dapat membaca modul '%s': %v", path, readErr)
	}
	p := parser.New(lexer.New(string(data)))
	p.SetFilename(resolved)
	program := p.ParseProgram()
	if parseErrors := p.Errors(); len(parseErrors) > 0 {
		first := parseErrors[0]
		return v.errorResult(pos, "kesalahan sintaks pada modul '%s' baris %d, kolom %d: %s", path, first.Line, first.Col, first.Message)
	}
	v.moduleStack = append(v.moduleStack, absolute)
	v.moduleNames = append(v.moduleNames, moduleName)
	defer func() {
		v.moduleStack = v.moduleStack[:len(v.moduleStack)-1]
		v.moduleNames = v.moduleNames[:len(v.moduleNames)-1]
	}()
	v.pushFrame(frame{kind: "modul", name: moduleName, file: resolved, callFile: importerFile, callLine: pos.line})
	defer v.popFrame()
	moduleEnv := object.NewEnvironment()
	if v.globalEnv != nil {
		moduleEnv = object.NewEnclosedEnvironment(v.globalEnv)
	}
	moduleResult := v.runChunk(compileProgram(program), moduleEnv)
	if moduleResult.err != nil {
		return moduleResult
	}
	if moduleResult.flow != flowNormal {
		return v.errorResult(pos, "alur kontrol tidak valid di tingkat atas modul '%s'", moduleName)
	}
	exports := make(map[string]object.Value, len(moduleEnv.Names()))
	for _, name := range moduleEnv.Names() {
		if value, ok := moduleEnv.Get(name); ok {
			exports[name] = value
		}
	}
	modul := object.NewModul(moduleName, exports)
	v.moduleCache[absolute] = modul
	if defineErr := env.Define(moduleName, modul); defineErr != nil {
		return v.errorResult(pos, "%s", defineErr.Error())
	}
	return result{value: nil}
}

func (v *VM) moduleStackIndex(absolute string) int {
	for i, path := range v.moduleStack {
		if path == absolute {
			return i
		}
	}
	return -1
}

func localModuleName(path string) (string, error) {
	base := filepath.Base(path)
	base = strings.TrimSuffix(base, ".idn")
	if !isValidModuleIdentifier(base) {
		return "", &moduleNameError{name: base}
	}
	return base, nil
}

type moduleNameError struct{ name string }

func (e *moduleNameError) Error() string {
	return "nama modul lokal '" + e.name + "' bukan identifier yang valid"
}

func isValidModuleIdentifier(name string) bool {
	if name == "" {
		return false
	}
	for i, r := range name {
		if i == 0 {
			if r != '_' && !unicode.IsLetter(r) {
				return false
			}
			continue
		}
		if r != '_' && !unicode.IsLetter(r) && !unicode.IsDigit(r) && !unicode.IsMark(r) {
			return false
		}
	}
	return token.LookupIdent(name) == token.IDENT
}
