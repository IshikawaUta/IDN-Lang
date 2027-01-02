package main

import (
	"fmt"
	"io"
	"os"

	"github.com/IshikawaUta/IDN-Lang/evaluator"
	"github.com/IshikawaUta/IDN-Lang/lexer"
	"github.com/IshikawaUta/IDN-Lang/object"
	"github.com/IshikawaUta/IDN-Lang/parser"
	"github.com/IshikawaUta/IDN-Lang/stdlib"
	"github.com/IshikawaUta/IDN-Lang/vm"
)

func vmCommand(args []string, in io.Reader, out, errOut io.Writer, lookupEnv envLookup, tty ttyCheck) int {
	rest, perms, parseErr := parseLeadingDeny(args)
	if parseErr != nil {
		return denyError(errOut, parseErr, lookupEnv, tty)
	}
	args = rest
	if len(args) < 1 {
		fmt.Fprintln(errOut, "Penggunaan: idn vm [--tolak=berkas,jaringan,lingkungan,keluar] <berkas.idn> [argumen...]")
		return 1
	}
	return runVMFileWithPermissions(args[0], args[1:], in, out, errOut, lookupEnv, tty, perms)
}

func runVMFileWithPermissions(path string, programArgs []string, in io.Reader, out, errOut io.Writer, lookupEnv envLookup, tty ttyCheck, perms *stdlib.Permissions) int {
	data, err := os.ReadFile(path) //nolint:gosec // path ditentukan pengguna CLI
	if err != nil {
		writeError(errOut, fmt.Sprintf("Kesalahan: tidak dapat membaca berkas '%s': %v", path, err), lookupEnv, tty)
		return 1
	}
	return runVMSourceWithPermissions(string(data), path, programArgs, in, out, errOut, lookupEnv, tty, perms)
}

func runVMSourceWithPermissions(source, path string, programArgs []string, in io.Reader, out, errOut io.Writer, lookupEnv envLookup, tty ttyCheck, perms *stdlib.Permissions) int {
	machine := vm.New()
	machine.SetFilename(path)
	cfg := stdlib.Config{
		In:          in,
		Out:         out,
		Call:        machine.CallFromBuiltin,
		Spawn:       machine.Spawn,
		Handler:     machine.CallHandler,
		ExecLock:    machine.Lock,
		ExecUnlock:  machine.Unlock,
		Args:        programArgs,
		Permissions: perms,
	}
	if lookupEnv != nil {
		cfg.LookupEnv = lookupEnv
	}
	builtins := stdlib.NewEnvironment(cfg)
	machine.RegisterModules(stdlib.NewModules(cfg))
	machine.SetGlobalEnvironment(builtins)
	if err := registerProjectPackages(machine, path); err != nil {
		writeError(errOut, err.Error(), lookupEnv, tty)
		return 1
	}
	env := object.NewEnclosedEnvironment(builtins)
	p := parser.New(lexer.New(source))
	p.SetFilename(path)
	program := p.ParseProgram()
	if parseErrors := p.Errors(); len(parseErrors) > 0 {
		writeError(errOut, parseErrors[0].Error(), lookupEnv, tty)
		return 1
	}
	value := machine.Eval(program, env)
	if runtimeErr, ok := value.(*evaluator.RuntimeError); ok {
		if runtimeErr.IsExit {
			return runtimeErr.ExitCode
		}
		writeError(errOut, runtimeErr.Error(), lookupEnv, tty)
		return 1
	}
	return 0
}
