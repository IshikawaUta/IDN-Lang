package main

import (
	"fmt"
	"io"
	"os"

	"github.com/IshikawaUta/IDN-Lang/evaluator"
	"github.com/IshikawaUta/IDN-Lang/lexer"
	"github.com/IshikawaUta/IDN-Lang/lsp"
	"github.com/IshikawaUta/IDN-Lang/object"
	"github.com/IshikawaUta/IDN-Lang/parser"
	"github.com/IshikawaUta/IDN-Lang/stdlib"
	"github.com/IshikawaUta/IDN-Lang/version"
)

const Version = version.Version

type envLookup func(string) (string, bool)
type ttyCheck func(io.Writer) bool

func isTerminal(w io.Writer) bool {
	file, ok := w.(*os.File)
	if !ok {
		return false
	}
	info, err := file.Stat()
	if err != nil {
		return false
	}
	return info.Mode()&os.ModeCharDevice != 0
}

func runCLI(args []string, in io.Reader, out, errOut io.Writer, lookupEnv envLookup, tty ttyCheck) int {
	if len(args) == 0 {
		printUsage(errOut)
		return 1
	}
	switch args[0] {
	case "run":
		return runFileCommand(args[1:], in, out, errOut, lookupEnv, tty)
	case "eval":
		return evalCommand(args[1:], in, out, errOut, lookupEnv, tty)
	case "repl":
		return replCommand(in, out, errOut, lookupEnv, tty)
	case "vm":
		return vmCommand(args[1:], in, out, errOut, lookupEnv, tty)
	case "fmt":
		return fmtCommand(args[1:], in, out, errOut, lookupEnv, tty)
	case "debug":
		return debugCommand(args[1:], in, out, errOut, lookupEnv, tty)
	case "lsp":
		return lspCommand(in, out, errOut, lookupEnv, tty)
	case "paket":
		return paketCommand(args[1:], out, errOut, lookupEnv, tty)
	case "migrasi":
		return migrasiCommand(args[1:], out, errOut, lookupEnv, tty)
	case "test":
		return testCommand(args[1:], in, out, errOut, lookupEnv, tty)
	case "cek":
		return cekCommand(args[1:], in, out, errOut, lookupEnv, tty)
	case "build":
		return buildCommand(args[1:], out, errOut, lookupEnv, tty)
	case "doc":
		return docCommand(args[1:], in, out, errOut, lookupEnv, tty)
	case "dap":
		return dapCommand(in, out, errOut, lookupEnv, tty)
	case "version", "--version", "-v":
		fmt.Fprintf(out, "IDN v%s\n", Version)
		return 0
	case "help", "bantuan", "--help", "-h":
		printUsage(out)
		return 0
	default:
		fmt.Fprintf(errOut, "Perintah tidak dikenal: %s\n", args[0])
		printUsage(errOut)
		return 1
	}
}

func printUsage(w io.Writer) {
	fmt.Fprintln(w, "Penggunaan: idn <run|eval|repl|vm|fmt|debug|lsp|dap|paket|migrasi|test|cek|build|doc|version> [argumen]")
	fmt.Fprintln(w, "Jalankan 'idn help' untuk ringkasan perintah.")
}

func lspCommand(in io.Reader, out, errOut io.Writer, lookupEnv envLookup, tty ttyCheck) int {
	if err := lsp.Serve(in, out); err != nil {
		writeError(errOut, fmt.Sprintf("kesalahan server LSP: %v", err), lookupEnv, tty)
		return 1
	}
	return 0
}

func runFileCommand(args []string, in io.Reader, out, errOut io.Writer, lookupEnv envLookup, tty ttyCheck) int {
	useVM := true
	for len(args) > 0 {
		switch args[0] {
		case "--vm":
			useVM = true
			args = args[1:]
		case "--evaluator":
			useVM = false
			args = args[1:]
		default:
			goto parsed
		}
	}
parsed:
	if len(args) < 1 {
		fmt.Fprintln(errOut, "Penggunaan: idn run [--vm|--evaluator] <berkas.idn> [argumen...]")
		return 1
	}
	path := args[0]
	programArgs := args[1:]
	if useVM {
		return runVMFile(path, programArgs, in, out, errOut, lookupEnv, tty)
	}
	data, err := os.ReadFile(path) //nolint:gosec // path ditentukan pengguna CLI
	if err != nil {
		writeError(errOut, fmt.Sprintf("Kesalahan: tidak dapat membaca berkas '%s': %v", path, err), lookupEnv, tty)
		return 1
	}

	ev, env, setupErr := newRuntime(in, out, path, programArgs, lookupEnv)
	if setupErr != nil {
		writeError(errOut, setupErr.Error(), lookupEnv, tty)
		return 1
	}
	p := parser.New(lexer.New(string(data)))
	p.SetFilename(path)
	program := p.ParseProgram()
	if parseErrors := p.Errors(); len(parseErrors) > 0 {
		writeError(errOut, parseErrors[0].Error(), lookupEnv, tty)
		return 1
	}
	value := ev.Eval(program, env)
	if runtimeErr, ok := value.(*evaluator.RuntimeError); ok {
		if runtimeErr.IsExit {
			return runtimeErr.ExitCode
		}
		writeError(errOut, runtimeErr.Error(), lookupEnv, tty)
		return 1
	}
	return 0
}

func evalCommand(args []string, in io.Reader, out, errOut io.Writer, lookupEnv envLookup, tty ttyCheck) int {
	if len(args) != 1 {
		fmt.Fprintln(errOut, "Penggunaan: idn eval \"kode\"")
		return 1
	}
	ev, env, setupErr := newRuntime(in, out, "eval.idn", nil, lookupEnv)
	if setupErr != nil {
		writeError(errOut, setupErr.Error(), lookupEnv, tty)
		return 1
	}
	p := parser.New(lexer.New(args[0]))
	p.SetFilename("eval.idn")
	program := p.ParseProgram()
	if parseErrors := p.Errors(); len(parseErrors) > 0 {
		writeError(errOut, parseErrors[0].Error(), lookupEnv, tty)
		return 1
	}
	value := ev.Eval(program, env)
	if runtimeErr, ok := value.(*evaluator.RuntimeError); ok {
		if runtimeErr.IsExit {
			return runtimeErr.ExitCode
		}
		writeError(errOut, runtimeErr.Error(), lookupEnv, tty)
		return 1
	}
	if writeEvaluationResult(out, errOut, value, lookupEnv, tty) != 0 {
		return 1
	}
	return 0
}

func newRuntime(in io.Reader, out io.Writer, filename string, programArgs []string, lookupEnv envLookup) (*evaluator.Evaluator, *object.Environment, error) {
	ev := evaluator.New()
	ev.SetFilename(filename)
	cfg := stdlib.Config{
		In:         in,
		Out:        out,
		Call:       ev.CallFromBuiltin,
		Spawn:      ev.Spawn,
		Handler:    ev.CallHandler,
		ExecLock:   ev.Lock,
		ExecUnlock: ev.Unlock,
		Args:       programArgs,
	}
	if lookupEnv != nil {
		cfg.LookupEnv = lookupEnv
	}
	builtins := stdlib.NewEnvironment(cfg)
	ev.RegisterModules(stdlib.NewModules(cfg))
	ev.SetGlobalEnvironment(builtins)
	if err := registerProjectPackages(ev, filename); err != nil {
		return nil, nil, err
	}
	programEnv := object.NewEnclosedEnvironment(builtins)
	return ev, programEnv, nil
}

func writeEvaluationResult(out, errOut io.Writer, value object.Value, lookupEnv envLookup, tty ttyCheck) int {
	if value == nil {
		return 0
	}
	if _, ok := value.(object.Kosong); ok {
		return 0
	}
	text, err := object.Format(value)
	if err != nil {
		writeError(errOut, err.Error(), lookupEnv, tty)
		return 1
	}
	writeResult(out, text, lookupEnv, tty)
	return 0
}

func writeResult(w io.Writer, text string, lookupEnv envLookup, tty ttyCheck) {
	if colorEnabled(w, lookupEnv, tty) {
		fmt.Fprintf(w, "\x1b[32m%s\x1b[0m\n", text)
		return
	}
	fmt.Fprintln(w, text)
}

func writeError(w io.Writer, text string, lookupEnv envLookup, tty ttyCheck) {
	if colorEnabled(w, lookupEnv, tty) {
		fmt.Fprintf(w, "\x1b[31m%s\x1b[0m\n", text)
		return
	}
	fmt.Fprintln(w, text)
}

func colorEnabled(w io.Writer, lookupEnv envLookup, tty ttyCheck) bool {
	if tty == nil || !tty(w) {
		return false
	}
	if lookupEnv != nil {
		if _, exists := lookupEnv("NO_COLOR"); exists {
			return false
		}
	}
	return true
}
