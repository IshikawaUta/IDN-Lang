package evaluator

import (
	"github.com/IshikawaUta/IDN-Lang/ast"
	"github.com/IshikawaUta/IDN-Lang/object"
	"github.com/IshikawaUta/IDN-Lang/token"
)

func (e *Evaluator) Spawn(callable object.Value, args []object.Value) object.Value {
	filename := e.filename
	globalEnv := e.globalEnv
	modules := make(map[string]*object.Modul, len(e.builtinModules))
	for name, modul := range e.builtinModules {
		modules[name] = modul
	}
	packages := make(map[string]string, len(e.packageModules))
	for name, path := range e.packageModules {
		packages[name] = path
	}
	if fn, ok := callable.(*object.Fungsi); ok && fn.Env != nil {
		fn.Env.EnableSync()
	}
	if globalEnv != nil {
		globalEnv.EnableSync()
	}
	lock := e.ensureExecLock()
	if !lock.IsHeld() {
		lock.Lock()
	}
	return object.NewTugas(func() (object.Value, error) {
		child := New()
		child.SetFilename(filename)
		child.SetExecLock(lock)
		if globalEnv != nil {
			child.SetGlobalEnvironment(globalEnv)
		}
		for name, modul := range modules {
			child.RegisterModule(name, modul)
		}
		for name, path := range packages {
			child.RegisterPackageModule(name, path)
		}
		node := &ast.Base{Token: token.Token{Line: 1, Col: 1}}
		lock.Lock()
		defer child.Unlock()
		result := child.callValueNamed(node, callable, args, nil)
		if runtimeErr := runtimeErrorOf(result); runtimeErr != nil {
			return nil, runtimeErr
		}
		if isControlFlow(result) {
			return nil, child.newError(node, "alur kontrol tidak valid di dalam tugas")
		}
		if result == nil {
			return object.Kosong{}, nil
		}
		return result, nil
	})
}

func (e *Evaluator) CallHandler(callable object.Value, args []object.Value) (object.Value, error) {
	filename := e.filename
	globalEnv := e.globalEnv
	modules := make(map[string]*object.Modul, len(e.builtinModules))
	for name, modul := range e.builtinModules {
		modules[name] = modul
	}
	packages := make(map[string]string, len(e.packageModules))
	for name, path := range e.packageModules {
		packages[name] = path
	}
	lock := e.ensureExecLock()
	child := New()
	child.SetFilename(filename)
	child.SetExecLock(lock)
	if globalEnv != nil {
		child.SetGlobalEnvironment(globalEnv)
	}
	for name, modul := range modules {
		child.RegisterModule(name, modul)
	}
	for name, path := range packages {
		child.RegisterPackageModule(name, path)
	}
	node := &ast.Base{Token: token.Token{Line: 1, Col: 1}}
	lock.Lock()
	defer child.Unlock()
	result := child.callValueNamed(node, callable, args, nil)
	if runtimeErr := runtimeErrorOf(result); runtimeErr != nil {
		return nil, runtimeErr
	}
	if isControlFlow(result) {
		return nil, child.newError(node, "alur kontrol tidak valid di dalam handler")
	}
	if result == nil {
		return object.Kosong{}, nil
	}
	return result, nil
}
