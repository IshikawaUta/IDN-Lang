package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/IshikawaUta/IDN-Lang/evaluator"
	"github.com/IshikawaUta/IDN-Lang/lexer"
	"github.com/IshikawaUta/IDN-Lang/object"
	"github.com/IshikawaUta/IDN-Lang/parser"
	"github.com/IshikawaUta/IDN-Lang/stdlib"
)

func testCommand(args []string, in io.Reader, out, errOut io.Writer, lookupEnv envLookup, tty ttyCheck) int {
	rest, perms, parseErr := parseLeadingDeny(args)
	if parseErr != nil {
		return denyError(errOut, parseErr, lookupEnv, tty)
	}
	args = rest
	paths := args
	if len(paths) == 0 {
		paths = []string{"."}
	}
	var files []string
	for _, path := range paths {
		info, err := os.Stat(path)
		if err != nil {
			writeError(errOut, fmt.Sprintf("tidak dapat membaca path uji '%s': %v", path, err), lookupEnv, tty)
			return 1
		}
		if !info.IsDir() {
			if strings.HasSuffix(path, ".idn") {
				files = append(files, path)
			}
			continue
		}
		walkErr := filepath.WalkDir(path, func(current string, entry os.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if entry.IsDir() {
				name := entry.Name()
				if current != path && (name == ".git" || name == ".idn" || name == "vendor") {
					return filepath.SkipDir
				}
				return nil
			}
			if strings.HasSuffix(entry.Name(), "_uji.idn") {
				files = append(files, current)
			}
			return nil
		})
		if walkErr != nil {
			writeError(errOut, fmt.Sprintf("tidak dapat memindai direktori '%s': %v", path, walkErr), lookupEnv, tty)
			return 1
		}
	}
	sort.Strings(files)
	if len(files) == 0 {
		fmt.Fprintln(errOut, "tidak ada berkas uji *_uji.idn ditemukan")
		return 1
	}
	passed := 0
	failed := 0
	for _, file := range files {
		data, err := os.ReadFile(file) //nolint:gosec // path ditentukan pengguna CLI
		if err != nil {
			fmt.Fprintf(out, "gagal: %s: %v\n", file, err)
			failed++
			continue
		}
		ev := evaluator.New()
		ev.SetFilename(file)
		cfg := stdlib.Config{In: in, Out: out, Call: ev.CallFromBuiltin, Spawn: ev.Spawn, Handler: ev.CallHandler, ExecLock: ev.Lock, ExecUnlock: ev.Unlock, Permissions: perms}
		if lookupEnv != nil {
			cfg.LookupEnv = lookupEnv
		}
		builtins := stdlib.NewEnvironment(cfg)
		ev.RegisterModules(stdlib.NewModules(cfg))
		ev.SetGlobalEnvironment(builtins)
		if err := registerProjectPackages(ev, file); err != nil {
			fmt.Fprintf(out, "gagal: %s: %v\n", file, err)
			failed++
			continue
		}
		env := object.NewEnclosedEnvironment(builtins)
		p := parser.New(lexer.New(string(data)))
		p.SetFilename(file)
		program := p.ParseProgram()
		if errs := p.Errors(); len(errs) > 0 {
			fmt.Fprintf(out, "gagal: %s: %s\n", file, errs[0].Error())
			failed++
			continue
		}
		value := ev.Eval(program, env)
		if runtimeErr, ok := value.(*evaluator.RuntimeError); ok {
			if runtimeErr.IsExit {
				return runtimeErr.ExitCode
			}
			fmt.Fprintf(out, "gagal: %s: %s\n", file, runtimeErr.Error())
			failed++
			continue
		}
		testNames := make([]string, 0)
		for _, name := range env.Names() {
			if strings.HasPrefix(name, "uji_") {
				testNames = append(testNames, name)
			}
		}
		for _, name := range testNames {
			value, ok := env.Get(name)
			if !ok {
				continue
			}
			result, callErr := ev.CallFromBuiltin(value, nil)
			if callErr != nil {
				var runtimeErr *evaluator.RuntimeError
				if errors.As(callErr, &runtimeErr) && runtimeErr.IsExit {
					return runtimeErr.ExitCode
				}
				fmt.Fprintf(out, "gagal: %s::%s: %v\n", file, name, callErr)
				failed++
				continue
			}
			if runtimeErr, isRuntime := result.(*evaluator.RuntimeError); isRuntime {
				if runtimeErr.IsExit {
					return runtimeErr.ExitCode
				}
				fmt.Fprintf(out, "gagal: %s::%s: %s\n", file, name, runtimeErr.Error())
				failed++
				continue
			}
			fmt.Fprintf(out, "lulus: %s::%s\n", file, name)
			passed++
		}
	}
	fmt.Fprintf(out, "Lulus: %d, Gagal: %d\n", passed, failed)
	if failed > 0 {
		return 1
	}
	return 0
}
