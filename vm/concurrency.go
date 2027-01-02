package vm

import "github.com/IshikawaUta/IDN-Lang/object"

func (v *VM) Spawn(callable object.Value, args []object.Value) object.Value {
	filename := v.filename
	globalEnv := v.globalEnv
	modules := make(map[string]*object.Modul, len(v.builtinModules))
	for name, modul := range v.builtinModules {
		modules[name] = modul
	}
	packages := make(map[string]string, len(v.packageModules))
	for name, path := range v.packageModules {
		packages[name] = path
	}
	if fn, ok := callable.(*object.Fungsi); ok && fn.Env != nil {
		fn.Env.EnableSync()
	}
	if globalEnv != nil {
		globalEnv.EnableSync()
	}
	lock := v.ensureExecLock()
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
		lock.Lock()
		defer child.Unlock()
		result := child.callValueNamed(position{line: 1, col: 1}, callable, args, nil)
		if result.err != nil {
			return nil, result.err
		}
		if result.flow != flowNormal {
			return nil, child.newError(position{line: 1, col: 1}, "alur kontrol tidak valid di dalam tugas")
		}
		if result.value == nil {
			return object.Kosong{}, nil
		}
		return result.value, nil
	})
}

func (v *VM) CallHandler(callable object.Value, args []object.Value) (object.Value, error) {
	filename := v.filename
	globalEnv := v.globalEnv
	modules := make(map[string]*object.Modul, len(v.builtinModules))
	for name, modul := range v.builtinModules {
		modules[name] = modul
	}
	packages := make(map[string]string, len(v.packageModules))
	for name, path := range v.packageModules {
		packages[name] = path
	}
	lock := v.ensureExecLock()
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
	lock.Lock()
	defer child.Unlock()
	result := child.callValueNamed(position{line: 1, col: 1}, callable, args, nil)
	if result.err != nil {
		return nil, result.err
	}
	if result.flow != flowNormal {
		return nil, child.newError(position{line: 1, col: 1}, "alur kontrol tidak valid di dalam handler")
	}
	if result.value == nil {
		return object.Kosong{}, nil
	}
	return result.value, nil
}
