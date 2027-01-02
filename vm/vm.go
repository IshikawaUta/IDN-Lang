package vm

import (
	"errors"
	"fmt"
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
	opInterp
	opDestructure
	opInterface
	opEnum
	opSwitch
	opCompoundField
	opCompoundIndex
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
	name          string
	params        []*ast.Identifier
	paramSpecs    []*ast.Param
	body          *ast.BlockStmt
	chunk         *chunk
	defaultChunks []*chunk
	returnType    string
	static        bool
	private       bool
}

type namedPosition struct {
	name string
	pos  position
}

type fieldData struct {
	name     string
	typeName string
	static   bool
	private  bool
}

type classData struct {
	name              string
	parent            string
	parentPos         position
	hasParent         bool
	mixins            []namedPosition
	methods           map[string]*functionData
	methodOrder       []string
	staticMethods     map[string]*functionData
	staticMethodOrder []string
	fields            []fieldData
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

type interfaceData struct {
	name    string
	methods []object.InterfaceMethod
}

type enumData struct {
	name    string
	members []string
}

type tryCatchData struct {
	variable string
	typeName string
	varPos   position
	chunk    *chunk
}

type tryData struct {
	body     *chunk
	catch    *chunk
	variable string
	finally  *chunk
	hasCatch bool
	catches  []tryCatchData
}

type switchClause struct {
	values        []*chunk
	body          *chunk
	defaultClause bool
}

type switchData struct {
	clauses []switchClause
}

type destructureData struct {
	pattern ast.DestructurePattern
	mode    int
}

type compoundData struct {
	operator  string
	rhs       *chunk
	field     string
	targetPos position
	indexPos  position
	stmtPos   position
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
	kind       string
	name       string
	file       string
	callFile   string
	callLine   int
	owner      *object.Kelas
	returnType string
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
	execLock       *object.ExecLock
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

func (v *VM) Lock() {
	v.ensureExecLock().Lock()
}

func (v *VM) Unlock() bool {
	return v.ensureExecLock().Unlock()
}
func (v *VM) SetExecLock(lock *object.ExecLock) { v.execLock = lock }

func (v *VM) ensureExecLock() *object.ExecLock {
	if v.execLock == nil {
		v.execLock = object.NewExecLock()
	}
	return v.execLock
}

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
	if v.execLock != nil {
		v.execLock.Unlock()
	}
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

//nolint:gocritic // frame diteruskan sebagai nilai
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
	message := fmt.Sprintf(format, args...)
	return &evaluator.RuntimeError{
		Filename:   file,
		Line:       pos.line,
		Col:        pos.col,
		Message:    message,
		ErrorClass: object.ClassifyErrorMessage(message),
		Stack:      v.captureStack(file, pos.line),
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
			name := code.names[ins.a]
			if env.HasTypes() {
				if typeName, ok := env.TypeOf(name); ok && typeName != "" {
					if err := v.checkType(ins.pos, value, typeName, env); err != nil {
						return result{err: err}
					}
				}
			}
			if err := env.Set(name, value); err != nil {
				return v.errorResult(ins.pos, "%s", err.Error())
			}
			stack = append(stack, nil)
		case opDefine:
			value := popValue(&stack)
			typeName, _ := ins.value.(string)
			if typeName != "" {
				if err := v.checkType(ins.pos, value, typeName, env); err != nil {
					return result{err: err}
				}
			}
			if err := env.DefineTyped(code.names[ins.a], value, typeName); err != nil {
				return v.errorResult(ins.pos, "%s", err.Error())
			}
			stack = append(stack, nil)
		case opDefineConst:
			value := popValue(&stack)
			typeName, _ := ins.value.(string)
			if typeName != "" {
				if err := v.checkType(ins.pos, value, typeName, env); err != nil {
					return result{err: err}
				}
			}
			if err := env.DefineConstTyped(code.names[ins.a], value, typeName); err != nil {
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
			var names []string
			if stored, ok := ins.value.([]string); ok {
				names = stored
			}
			callResult := v.callValueNamed(ins.pos, callable, args, names)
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
			if err := v.checkSetFieldReceiver(ins.pos, receiver, code.names[ins.a]); err != nil {
				return result{err: err}
			}
		case opSetField:
			value := popValue(&stack)
			receiver := popValue(&stack)
			if err := v.setFieldValue(ins.pos, receiver, code.names[ins.a], value, env); err != nil {
				return result{err: err}
			}
			stack = append(stack, nil)
		case opCheckNewClass:
			classValue := peekValue(stack, 0)
			if _, ok := classValue.(*object.Kelas); !ok {
				return v.errorResult(ins.pos, "baru hanya dapat digunakan dengan kelas, bukan %s", typeLabel(classValue))
			}
		case opNew:
			args := popValues(&stack, ins.a)
			classValue := popValue(&stack)
			var names []string
			if stored, ok := ins.value.([]string); ok {
				names = stored
			}
			value, err := v.newInstanceNamed(ins.pos, classValue, args, names)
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
			stack = append(stack, &object.Fungsi{Name: data.name, Params: data.params, ParamSpecs: data.paramSpecs, Body: data.body, Env: env, File: v.currentFile(), Chunk: data, Static: data.static, Private: data.private, ReturnType: data.returnType})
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
			if rentang, ok := iterableResult.value.(*object.Rentang); ok {
				length := rentang.Len()
				for i := int64(0); i < length; i++ {
					if v.maxSteps > 0 {
						v.steps++
						if v.steps > v.maxSteps {
							return v.errorResult(ins.pos, "batas langkah eksekusi terlampaui (maksimum %d)", v.maxSteps)
						}
					}
					iterationEnv := object.NewEnclosedEnvironment(env)
					if defineErr := iterationEnv.Define(data.variable, object.Bulat(rentang.Start+i*rentang.Step)); defineErr != nil {
						return v.errorResult(ins.pos, "%s", defineErr.Error())
					}
					bodyResult := v.runChunk(data.body, object.NewEnclosedEnvironment(iterationEnv))
					if bodyResult.err != nil {
						return bodyResult
					}
					switch bodyResult.flow {
					case flowNormal:
					case flowBreak:
						i = length
					case flowContinue:
						continue
					case flowReturn:
						return bodyResult
					}
				}
				stack = append(stack, nil)
				continue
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
			if bodyResult.err != nil && bodyResult.err.IsExit {
				return bodyResult
			}
			resultValue := bodyResult
			if bodyResult.err != nil && data.hasCatch {
				err := bodyResult.err
				caught := object.Value(object.Teks(err.Message))
				if err.IsThrow {
					caught = err.Thrown
				}
				if caught == nil {
					caught = object.Kosong{}
				}
				if len(data.catches) > 0 {
					for _, clause := range data.catches {
						matched, matchErr := v.matchCatch(clause.varPos, err, clause.typeName, env)
						if matchErr != nil {
							return result{err: matchErr}
						}
						if !matched {
							continue
						}
						catchEnv := object.NewEnclosedEnvironment(env)
						if defineErr := catchEnv.Define(clause.variable, caught); defineErr != nil {
							return v.errorResult(ins.pos, "%s", defineErr.Error())
						}
						resultValue = v.runChunk(clause.chunk, catchEnv)
						break
					}
				} else {
					catchEnv := object.NewEnclosedEnvironment(env)
					if defineErr := catchEnv.Define(data.variable, caught); defineErr != nil {
						return v.errorResult(ins.pos, "%s", defineErr.Error())
					}
					resultValue = v.runChunk(data.catch, catchEnv)
				}
			}
			if resultValue.err != nil && resultValue.err.IsExit {
				return resultValue
			}
			if data.finally != nil && len(data.finally.code) > 0 {
				finallyResult := v.runChunk(data.finally, object.NewEnclosedEnvironment(env))
				if finallyResult.err != nil || finallyResult.flow != flowNormal {
					return finallyResult
				}
			}
			if resultValue.err != nil || resultValue.flow != flowNormal {
				return resultValue
			}
			stack = append(stack, resultValue.value)
		case opInterface:
			data := ins.value.(*interfaceData)
			iface := object.NewInterface(data.name)
			for _, method := range data.methods {
				iface.AddMethod(method)
			}
			if err := env.Define(data.name, iface); err != nil {
				return v.errorResult(ins.pos, "%s", err.Error())
			}
			stack = append(stack, nil)
		case opEnum:
			data := ins.value.(*enumData)
			enum := object.NewEnumType(data.name, data.members)
			if err := env.Define(data.name, enum); err != nil {
				return v.errorResult(ins.pos, "%s", err.Error())
			}
			stack = append(stack, nil)
		case opInterp:
			values := popValues(&stack, ins.a)
			var b strings.Builder
			for _, value := range values {
				text, formatErr := object.Format(value)
				if formatErr != nil {
					return v.errorResult(ins.pos, "%s", formatErr.Error())
				}
				b.WriteString(text)
			}
			stack = append(stack, object.Teks(b.String()))
		case opDestructure:
			value := popValue(&stack)
			data := ins.value.(*destructureData)
			if err := v.bindDestructure(data.pattern, data.mode, value, env); err != nil {
				return result{err: err}
			}
			stack = append(stack, nil)
		case opSwitch:
			subject := popValue(&stack)
			data := ins.value.(*switchData)
			var defaultClause *switchClause
			matched := false
			for i := range data.clauses {
				clause := &data.clauses[i]
				if clause.defaultClause {
					defaultClause = clause
					continue
				}
				for _, valueChunk := range clause.values {
					valueResult := v.runChunk(valueChunk, env)
					if valueResult.err != nil || valueResult.flow != flowNormal {
						return valueResult
					}
					if object.Equals(subject, valueResult.value) {
						bodyResult := v.runChunk(clause.body, object.NewEnclosedEnvironment(env))
						if bodyResult.err != nil || bodyResult.flow != flowNormal {
							return bodyResult
						}
						stack = append(stack, bodyResult.value)
						matched = true
						break
					}
				}
				if matched {
					break
				}
			}
			if !matched && defaultClause != nil {
				bodyResult := v.runChunk(defaultClause.body, object.NewEnclosedEnvironment(env))
				if bodyResult.err != nil || bodyResult.flow != flowNormal {
					return bodyResult
				}
				stack = append(stack, bodyResult.value)
			} else if !matched {
				stack = append(stack, nil)
			}
		case opCompoundField:
			data := ins.value.(*compoundData)
			receiver := peekValue(stack, 0)
			if err := v.checkSetFieldReceiver(data.targetPos, receiver, data.field); err != nil {
				return result{err: err}
			}
			var oldValue object.Value
			switch target := receiver.(type) {
			case *object.Instans:
				value, exists := target.Fields[data.field]
				if !exists {
					return v.errorResult(data.targetPos, "field '%s' tidak ditemukan pada instans %s", data.field, instanceClass(target))
				}
				oldValue = value
			case *object.Kelas:
				value, _ := target.LookupStaticField(data.field)
				oldValue = value
			}
			rhsResult := v.runChunk(data.rhs, env)
			if rhsResult.err != nil || rhsResult.flow != flowNormal {
				return rhsResult
			}
			value := v.evalInfix(data.stmtPos, data.operator, oldValue, rhsResult.value)
			if err, isErr := value.(*evaluator.RuntimeError); isErr {
				return result{err: err}
			}
			if err := v.setFieldValue(data.targetPos, receiver, data.field, value, env); err != nil {
				return result{err: err}
			}
			popValue(&stack)
			stack = append(stack, nil)
		case opCompoundIndex:
			data := ins.value.(*compoundData)
			index := popValue(&stack)
			container := popValue(&stack)
			var oldValue object.Value
			switch collection := container.(type) {
			case *object.Daftar:
				position, err := v.listIndex(data.indexPos, collection, index)
				if err != nil {
					return result{err: err}
				}
				oldValue = collection.Elements[position]
			case *object.Peta:
				value, ok, err := collection.Get(index)
				if err != nil {
					return v.errorResult(data.indexPos, "%s", err.Error())
				}
				if !ok {
					return v.errorResult(data.targetPos, "kunci %s tidak ditemukan pada peta", object.Inspect(index))
				}
				oldValue = value
			default:
				return v.errorResult(data.targetPos, "tidak dapat mengatur indeks pada nilai bertipe %s", typeLabel(container))
			}
			rhsResult := v.runChunk(data.rhs, env)
			if rhsResult.err != nil || rhsResult.flow != flowNormal {
				return rhsResult
			}
			value := v.evalInfix(data.stmtPos, data.operator, oldValue, rhsResult.value)
			if err, isErr := value.(*evaluator.RuntimeError); isErr {
				return result{err: err}
			}
			switch collection := container.(type) {
			case *object.Daftar:
				position, err := v.listIndex(data.indexPos, collection, index)
				if err != nil {
					return result{err: err}
				}
				collection.Elements[position] = value
			case *object.Peta:
				if err := collection.Set(index, value); err != nil {
					return v.errorResult(data.indexPos, "%s", err.Error())
				}
			}
			stack = append(stack, nil)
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
			value := popValue(&stack)
			if returnType := v.currentReturnType(); returnType != "" {
				if err := v.checkType(ins.pos, value, returnType, env); err != nil {
					return result{err: err}
				}
			}
			return result{value: value, flow: flowReturn}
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
	return v.callValueNamed(pos, callable, args, nil)
}

func (v *VM) callValueNamed(pos position, callable object.Value, args []object.Value, names []string) result {
	switch fn := callable.(type) {
	case *object.Fungsi:
		return v.callFunctionNamed(pos, fn, args, names)
	case *object.Builtin:
		for _, argName := range names {
			if argName != "" {
				return v.errorResult(pos, "fungsi bawaan tidak mendukung argumen bernama")
			}
		}
		if fn.Fn == nil {
			return v.errorResult(pos, "fungsi bawaan '%s' tidak valid", fn.Name)
		}
		previous := v.builtinPos
		v.builtinPos = pos
		value, err := fn.Fn(args)
		v.builtinPos = previous
		if err != nil {
			var exitErr *object.ExitError
			if errors.As(err, &exitErr) {
				runtimeErr := v.newError(pos, "keluar dengan kode %d", exitErr.Code)
				runtimeErr.IsExit = true
				runtimeErr.ExitCode = exitErr.Code
				return result{err: runtimeErr}
			}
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

func (v *VM) callFunctionNamed(pos position, fn *object.Fungsi, args []object.Value, names []string) result {
	if v.callDepth+1 > v.maxCallDepth {
		return v.errorResult(pos, "batas kedalaman rekursi terlampaui (maksimum %d)", v.maxCallDepth)
	}
	data, ok := fn.Chunk.(*functionData)
	if !ok {
		if fn.Body == nil {
			return v.errorResult(pos, "fungsi '%s' tidak memiliki badan", fn.Name)
		}
		data = compileFunction(fn.Name, fn.Params, fn.ParamSpecs, fn.Body)
		data.returnType = fn.ReturnType
		data.static = fn.Static
		data.private = fn.Private
	}
	callFile := v.currentFile()
	kind, name := functionName(fn)
	fnFile := fn.File
	if fnFile == "" {
		fnFile = callFile
	}
	v.callDepth++
	v.pushFrame(frame{kind: kind, name: name, file: fnFile, callFile: callFile, callLine: pos.line, owner: fn.Owner, returnType: fn.ReturnType})
	defer func() {
		v.popFrame()
		v.callDepth--
	}()

	callEnv := object.NewEnclosedEnvironmentWithCapacity(fn.Env, len(fn.Params)+2)
	if err := v.bindParams(pos, fn, data, args, names, callEnv); err != nil {
		return result{err: err}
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
	if fn.ReturnType != "" && fn.ReturnType != "Kosong" {
		if err := v.checkType(pos, object.Kosong{}, fn.ReturnType, callEnv); err != nil {
			return result{err: err}
		}
	}
	return result{value: object.Kosong{}}
}

func vmSimpleParams(fn *object.Fungsi) bool {
	if len(fn.ParamSpecs) == 0 {
		return true
	}
	if len(fn.ParamSpecs) != len(fn.Params) {
		return false
	}
	for _, spec := range fn.ParamSpecs {
		if spec.Default != nil || spec.Variadic || spec.TypeName != "" {
			return false
		}
	}
	return true
}

func (v *VM) bindParams(pos position, fn *object.Fungsi, data *functionData, args []object.Value, names []string, callEnv *object.Environment) *evaluator.RuntimeError {
	if len(names) == 0 && len(args) == len(fn.Params) && vmSimpleParams(fn) {
		for i, param := range fn.Params {
			if err := callEnv.Define(param.Value, args[i]); err != nil {
				return v.newError(positionOf(param), "%s", err.Error())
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
	if data == nil {
		data = &functionData{}
	}
	kind, name := functionName(fn)
	if len(specs) == 0 {
		if len(args) != 0 {
			return v.newError(pos, "%s '%s' membutuhkan 0 argumen, tetapi diberikan %d", kind, name, len(args))
		}
		return nil
	}
	named := make(map[string]object.Value, len(names))
	for i, argName := range names {
		if argName == "" {
			continue
		}
		if _, exists := named[argName]; exists {
			return v.newError(pos, "argumen bernama '%s' duplikat", argName)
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
			return v.newError(pos, "%s '%s' tidak memiliki parameter bernama '%s'", kind, name, argName)
		}
	}
	if variadicIndex < 0 && len(positional) > len(specs) {
		return v.newError(pos, "%s '%s' membutuhkan %d argumen, tetapi diberikan %d", kind, name, len(specs), len(args))
	}
	for i, spec := range specs {
		if spec.Variadic {
			rest := make([]object.Value, 0)
			if i < len(positional) {
				rest = append(rest, positional[i:]...)
			}
			if err := v.bindParamValue(pos, spec, object.NewDaftar(rest...), callEnv); err != nil {
				return err
			}
			continue
		}
		if value, ok := named[spec.Name.Value]; ok {
			if err := v.bindParamValue(pos, spec, value, callEnv); err != nil {
				return err
			}
			continue
		}
		if i < len(positional) {
			if err := v.bindParamValue(pos, spec, positional[i], callEnv); err != nil {
				return err
			}
			continue
		}
		if spec.Default != nil {
			var defaultChunk *chunk
			if i < len(data.defaultChunks) {
				defaultChunk = data.defaultChunks[i]
			}
			if defaultChunk == nil {
				defaultChunk = &chunk{}
				compileExpression(defaultChunk, spec.Default)
			}
			defaultResult := v.runChunk(defaultChunk, callEnv)
			if defaultResult.err != nil || defaultResult.flow != flowNormal {
				if defaultResult.err != nil {
					return defaultResult.err
				}
				return v.newError(pos, "alur kontrol tidak valid di dalam nilai default")
			}
			if err := v.bindParamValue(pos, spec, defaultResult.value, callEnv); err != nil {
				return err
			}
			continue
		}
		return v.newError(pos, "%s '%s' membutuhkan %d argumen, tetapi diberikan %d", kind, name, len(specs), len(args))
	}
	return nil
}

func (v *VM) bindDestructure(pattern ast.DestructurePattern, mode int, value object.Value, env *object.Environment) *evaluator.RuntimeError {
	bind := func(name *ast.Identifier, val object.Value) *evaluator.RuntimeError {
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
			return v.newError(positionOf(name), "%s", err.Error())
		}
		return nil
	}
	patternPos := func(node ast.Node) position {
		switch p := node.(type) {
		case *ast.ListPattern:
			return positionOf(p)
		case *ast.MapPattern:
			return positionOf(p)
		default:
			return position{line: 1, col: 1}
		}
	}
	switch p := pattern.(type) {
	case *ast.ListPattern:
		list, ok := value.(*object.Daftar)
		if !ok {
			return v.newError(patternPos(p), "destrukturisasi daftar membutuhkan Daftar, bukan %s", typeLabel(value))
		}
		if p.Rest == nil {
			if len(list.Elements) != len(p.Names) {
				return v.newError(patternPos(p), "destrukturisasi daftar membutuhkan %d elemen, tetapi diberikan %d", len(p.Names), len(list.Elements))
			}
		} else if len(list.Elements) < len(p.Names) {
			return v.newError(patternPos(p), "destrukturisasi daftar membutuhkan minimal %d elemen, tetapi diberikan %d", len(p.Names), len(list.Elements))
		}
		for i, name := range p.Names {
			if err := bind(name, list.Elements[i]); err != nil {
				return err
			}
		}
		if p.Rest != nil {
			rest := make([]object.Value, len(list.Elements)-len(p.Names))
			copy(rest, list.Elements[len(p.Names):])
			if err := bind(p.Rest, object.NewDaftar(rest...)); err != nil {
				return err
			}
		}
		return nil
	case *ast.MapPattern:
		peta, ok := value.(*object.Peta)
		if !ok {
			return v.newError(patternPos(p), "destrukturisasi peta membutuhkan Peta, bukan %s", typeLabel(value))
		}
		for i, keyExpr := range p.Keys {
			keyLit, ok := keyExpr.(*ast.StringLit)
			if !ok {
				return v.newError(positionOf(keyExpr), "kunci pola peta harus berupa teks")
			}
			keyValue := object.Teks(keyLit.Value)
			val, found, err := peta.Get(keyValue)
			if err != nil {
				return v.newError(positionOf(keyExpr), "%s", err.Error())
			}
			if !found {
				return v.newError(positionOf(keyExpr), "kunci %s tidak ditemukan pada peta", object.Inspect(keyValue))
			}
			if bindErr := bind(p.Names[i], val); bindErr != nil {
				return bindErr
			}
		}
		return nil
	default:
		return v.newError(position{line: 1, col: 1}, "pola destrukturisasi tidak dikenal")
	}
}

func (v *VM) newInstanceNamed(pos position, classValue object.Value, args []object.Value, names []string) (object.Value, *evaluator.RuntimeError) {
	kelas, ok := classValue.(*object.Kelas)
	if !ok {
		return nil, v.newError(pos, "baru hanya dapat digunakan dengan kelas, bukan %s", typeLabel(classValue))
	}
	instance := object.NewInstance(kelas)
	if initMethod, found := instance.LookupMethod("init"); found {
		result := v.callFunctionNamed(pos, initMethod, args, names)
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
			if class := object.BuiltinErrorClass(data.parent); class != nil {
				value = class
				ok = true
			}
		}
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
		methods[name] = &object.Fungsi{Name: name, Params: method.params, ParamSpecs: method.paramSpecs, Body: method.body, Env: env, File: v.currentFile(), Chunk: method, Static: method.static, Private: method.private, ReturnType: method.returnType}
	}
	var staticMethods map[string]*object.Fungsi
	if len(data.staticMethods) > 0 {
		staticMethods = make(map[string]*object.Fungsi, len(data.staticMethods))
	}
	for _, name := range data.staticMethodOrder {
		method := data.staticMethods[name]
		staticMethods[name] = &object.Fungsi{Name: name, Params: method.params, ParamSpecs: method.paramSpecs, Body: method.body, Env: env, File: v.currentFile(), Chunk: method, Static: method.static, Private: method.private, ReturnType: method.returnType}
	}
	kelas := object.NewKelasWithMixins(data.name, parent, mixins, methods)
	if len(staticMethods) > 0 {
		kelas.StaticMethods = staticMethods
		for _, method := range staticMethods {
			method.Owner = kelas
		}
	}
	for _, field := range data.fields {
		if field.static {
			if kelas.StaticFields == nil {
				kelas.StaticFields = make(map[string]object.Value)
			}
			kelas.StaticFields[field.name] = object.Kosong{}
			if field.typeName != "" {
				if kelas.StaticFieldTypes == nil {
					kelas.StaticFieldTypes = make(map[string]string)
				}
				kelas.StaticFieldTypes[field.name] = field.typeName
			}
			if field.private {
				if kelas.StaticPrivate == nil {
					kelas.StaticPrivate = make(map[string]bool)
				}
				kelas.StaticPrivate[field.name] = true
			}
			continue
		}
		kelas.InstanceFields = append(kelas.InstanceFields, field.name)
		if field.typeName != "" {
			if kelas.FieldTypes == nil {
				kelas.FieldTypes = make(map[string]string)
			}
			kelas.FieldTypes[field.name] = field.typeName
		}
		if field.private {
			if kelas.PrivateFields == nil {
				kelas.PrivateFields = make(map[string]bool)
			}
			kelas.PrivateFields[field.name] = true
		}
	}
	return kelas, nil
}

func (v *VM) resolveFieldCall(pos position, receiver object.Value, field string) (object.Value, *evaluator.RuntimeError) {
	switch value := receiver.(type) {
	case *object.Instans:
		if fieldValue, exists := value.Fields[field]; exists {
			if owner := value.Kelas.PrivateFieldOwner(field); owner != nil && v.currentOwnerClass() != owner {
				return nil, v.newError(pos, "field '%s' bersifat privat pada kelas %s", field, owner.Name)
			}
			return fieldValue, nil
		}
		if method, found := value.LookupMethod(field); found {
			if method.Private && v.currentOwnerClass() != method.Owner {
				return nil, v.newError(pos, "metode '%s' bersifat privat pada kelas %s", field, method.Owner.Name)
			}
			return method, nil
		}
		return nil, v.newError(pos, "metode '%s' tidak ditemukan pada instans %s", field, instanceClass(value))
	case *object.Kelas:
		if fieldValue, exists := value.LookupStaticField(field); exists {
			if owner := value.StaticPrivateOwner(field); owner != nil && v.currentOwnerClass() != owner {
				return nil, v.newError(pos, "field '%s' bersifat privat pada kelas %s", field, owner.Name)
			}
			return fieldValue, nil
		}
		if method, found := value.LookupStaticMethod(field); found {
			if method.Private && v.currentOwnerClass() != method.Owner {
				return nil, v.newError(pos, "metode '%s' bersifat privat pada kelas %s", field, method.Owner.Name)
			}
			return method, nil
		}
		return nil, v.newError(pos, "kelas '%s' tidak memiliki '%s'", value.Name, field)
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
			if owner := value.Kelas.PrivateFieldOwner(field); owner != nil && v.currentOwnerClass() != owner {
				return nil, v.newError(pos, "field '%s' bersifat privat pada kelas %s", field, owner.Name)
			}
			return fieldValue, nil
		}
		if method, ok := value.LookupMethod(field); ok {
			if method.Private && v.currentOwnerClass() != method.Owner {
				return nil, v.newError(pos, "metode '%s' bersifat privat pada kelas %s", field, method.Owner.Name)
			}
			return method, nil
		}
		return nil, v.newError(pos, "field atau metode '%s' tidak ditemukan pada instans %s", field, instanceClass(value))
	case *object.Kelas:
		if fieldValue, ok := value.LookupStaticField(field); ok {
			if owner := value.StaticPrivateOwner(field); owner != nil && v.currentOwnerClass() != owner {
				return nil, v.newError(pos, "field '%s' bersifat privat pada kelas %s", field, owner.Name)
			}
			return fieldValue, nil
		}
		if method, ok := value.LookupStaticMethod(field); ok {
			if method.Private && v.currentOwnerClass() != method.Owner {
				return nil, v.newError(pos, "metode '%s' bersifat privat pada kelas %s", field, method.Owner.Name)
			}
			return method, nil
		}
		return nil, v.newError(pos, "kelas '%s' tidak memiliki '%s'", value.Name, field)
	case *object.EnumType:
		if member, ok := value.LookupMember(field); ok {
			return member, nil
		}
		return nil, v.newError(pos, "enum '%s' tidak memiliki anggota '%s'", value.Name, field)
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
	case *object.Rentang:
		number, ok := index.(object.Bulat)
		if !ok {
			return nil, v.newError(indexPos, "indeks rentang harus berupa bilangan bulat")
		}
		value, ok := collection.At(int64(number))
		if !ok {
			return nil, v.newError(indexPos, "indeks rentang %s di luar batas", object.Inspect(index))
		}
		return object.Bulat(value), nil
	case *object.EnumType:
		number, ok := index.(object.Bulat)
		if !ok {
			return nil, v.newError(indexPos, "indeks enum harus berupa bilangan bulat")
		}
		if number < 0 || int64(number) >= int64(len(collection.Members)) {
			return nil, v.newError(indexPos, "indeks enum %s di luar batas", object.Inspect(index))
		}
		return collection.Members[int(number)], nil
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
	number, ok := indexValue.(object.Bulat)
	if !ok {
		return 0, v.newError(pos, "indeks daftar harus berupa bilangan bulat")
	}
	num := int64(number)
	if num < 0 || num >= int64(len(list.Elements)) {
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
	case *object.Rentang:
		return value.Values(), nil
	case *object.EnumType:
		values := make([]object.Value, len(value.Members))
		for i, member := range value.Members {
			values[i] = member
		}
		return values, nil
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
		switch number := right.(type) {
		case object.Bulat:
			negated, ok := object.NegInt64(int64(number))
			if !ok {
				return v.newError(pos, "nilai bulat di luar jangkauan")
			}
			return object.Bulat(negated)
		case object.Angka:
			return object.Angka(-float64(number))
		default:
			return v.newError(pos, "operator '-' hanya dapat digunakan untuk Angka, bukan %s", typeLabel(right))
		}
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
	case object.Bulat:
		switch r := right.(type) {
		case object.Bulat:
			sum, ok := object.AddInt64(int64(l), int64(r))
			if !ok {
				return v.newError(pos, "nilai bulat di luar jangkauan")
			}
			return object.Bulat(sum)
		case object.Angka:
			return object.Angka(float64(l) + float64(r))
		default:
			return v.newError(pos, "operator '+' tidak dapat digunakan untuk %s dan %s", typeLabel(left), typeLabel(right))
		}
	case object.Angka:
		switch r := right.(type) {
		case object.Angka:
			return object.Angka(float64(l) + float64(r))
		case object.Bulat:
			return object.Angka(float64(l) + float64(r))
		default:
			return v.newError(pos, "operator '+' tidak dapat digunakan untuk %s dan %s", typeLabel(left), typeLabel(right))
		}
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
	if !object.IsNumeric(left) {
		return v.newError(pos, "operator '%s' hanya dapat digunakan untuk Angka, bukan %s", operator, typeLabel(left))
	}
	if !object.IsNumeric(right) {
		return v.newError(pos, "operator '%s' hanya dapat digunakan untuk Angka, bukan %s", operator, typeLabel(right))
	}
	switch operator {
	case "-":
		if l, lok := left.(object.Bulat); lok {
			if r, rok := right.(object.Bulat); rok {
				difference, ok := object.SubInt64(int64(l), int64(r))
				if !ok {
					return v.newError(pos, "nilai bulat di luar jangkauan")
				}
				return object.Bulat(difference)
			}
		}
		lf, _ := object.NumericFloat(left)
		rf, _ := object.NumericFloat(right)
		return object.Angka(lf - rf)
	case "*":
		if l, lok := left.(object.Bulat); lok {
			if r, rok := right.(object.Bulat); rok {
				product, ok := object.MulInt64(int64(l), int64(r))
				if !ok {
					return v.newError(pos, "nilai bulat di luar jangkauan")
				}
				return object.Bulat(product)
			}
		}
		lf, _ := object.NumericFloat(left)
		rf, _ := object.NumericFloat(right)
		return object.Angka(lf * rf)
	case "/":
		lf, _ := object.NumericFloat(left)
		rf, _ := object.NumericFloat(right)
		if rf == 0 {
			return v.newError(pos, "pembagian dengan nol")
		}
		return object.Angka(lf / rf)
	case "%":
		l, lok := left.(object.Bulat)
		r, rok := right.(object.Bulat)
		if !lok || !rok {
			return v.newError(pos, "operator '%%' hanya dapat digunakan untuk Bulat, bukan %s dan %s", typeLabel(left), typeLabel(right))
		}
		if r == 0 {
			return v.newError(pos, "modulus dengan nol")
		}
		return object.Bulat(int64(l) % int64(r))
	default:
		return v.newError(pos, "operator aritmetika tidak dikenal '%s'", operator)
	}
}

func (v *VM) evalComparison(pos position, operator string, left, right object.Value) object.Value {
	if object.IsNumeric(left) && object.IsNumeric(right) {
		cmp, ok := object.CompareNumeric(left, right)
		if !ok {
			return object.FALSE
		}
		return object.Boolean(compareNumbers(operator, float64(cmp), 0))
	}
	switch l := left.(type) {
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
