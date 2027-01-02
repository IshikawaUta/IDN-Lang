package main

import (
	"fmt"
	"io"
	"os"
	"strings"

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
		return replCommand(args[1:], in, out, errOut, lookupEnv, tty)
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

func allPermissions() *stdlib.Permissions {
	return &stdlib.Permissions{Berkas: true, Jaringan: true, Lingkungan: true, Keluar: true}
}

func applyDeny(perms *stdlib.Permissions, value string) (*stdlib.Permissions, error) {
	if value == "" {
		return nil, fmt.Errorf("daftar izin --tolak tidak boleh kosong")
	}
	if perms == nil {
		perms = allPermissions()
	}
	for _, part := range strings.Split(value, ",") {
		part = strings.TrimSpace(part)
		switch part {
		case "berkas":
			perms.Berkas = false
		case "jaringan":
			perms.Jaringan = false
		case "lingkungan":
			perms.Lingkungan = false
		case "keluar":
			perms.Keluar = false
		case "":
			return nil, fmt.Errorf("daftar izin --tolak memuat nama kosong")
		default:
			return nil, fmt.Errorf("izin --tolak tidak dikenal: '%s' (pilih: berkas, jaringan, lingkungan, keluar)", part)
		}
	}
	return perms, nil
}

func parseLeadingDeny(args []string) ([]string, *stdlib.Permissions, error) {
	var perms *stdlib.Permissions
	for len(args) > 0 {
		arg := args[0]
		if arg == "--tolak" {
			if len(args) < 2 {
				return nil, nil, fmt.Errorf("nilai --tolak tidak diberikan")
			}
			var err error
			perms, err = applyDeny(perms, args[1])
			if err != nil {
				return nil, nil, err
			}
			args = args[2:]
			continue
		}
		if strings.HasPrefix(arg, "--tolak=") {
			var err error
			perms, err = applyDeny(perms, strings.TrimPrefix(arg, "--tolak="))
			if err != nil {
				return nil, nil, err
			}
			args = args[1:]
			continue
		}
		break
	}
	return args, perms, nil
}

func denyError(errOut io.Writer, err error, lookupEnv envLookup, tty ttyCheck) int {
	writeError(errOut, fmt.Sprintf("Kesalahan: %v", err), lookupEnv, tty)
	return 1
}

func runFileCommand(args []string, in io.Reader, out, errOut io.Writer, lookupEnv envLookup, tty ttyCheck) int {
	useVM := true
	var perms *stdlib.Permissions
	for len(args) > 0 {
		switch {
		case args[0] == "--vm":
			useVM = true
			args = args[1:]
		case args[0] == "--evaluator":
			useVM = false
			args = args[1:]
		case args[0] == "--tolak" || strings.HasPrefix(args[0], "--tolak="):
			rest, applied, err := parseLeadingDeny(args)
			if err != nil {
				return denyError(errOut, err, lookupEnv, tty)
			}
			args = rest
			if applied != nil {
				perms = applied
			}
		default:
			goto parsed
		}
	}
parsed:
	if len(args) < 1 {
		fmt.Fprintln(errOut, "Penggunaan: idn run [--vm|--evaluator] [--tolak=berkas,jaringan,lingkungan,keluar] <berkas.idn> [argumen...]")
		return 1
	}
	path := args[0]
	programArgs := args[1:]
	if useVM {
		return runVMFileWithPermissions(path, programArgs, in, out, errOut, lookupEnv, tty, perms)
	}
	data, err := os.ReadFile(path) //nolint:gosec // path ditentukan pengguna CLI
	if err != nil {
		writeError(errOut, fmt.Sprintf("Kesalahan: tidak dapat membaca berkas '%s': %v", path, err), lookupEnv, tty)
		return 1
	}

	ev, env, setupErr := newRuntimeWithPermissions(in, out, path, programArgs, lookupEnv, perms)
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
	rest, perms, parseErr := parseLeadingDeny(args)
	if parseErr != nil {
		return denyError(errOut, parseErr, lookupEnv, tty)
	}
	args = rest
	if len(args) != 1 {
		fmt.Fprintln(errOut, "Penggunaan: idn eval [--tolak=berkas,jaringan,lingkungan,keluar] \"kode\"")
		return 1
	}
	ev, env, setupErr := newRuntimeWithPermissions(in, out, "eval.idn", nil, lookupEnv, perms)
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
	return newRuntimeWithPermissions(in, out, filename, programArgs, lookupEnv, nil)
}

func newRuntimeWithPermissions(in io.Reader, out io.Writer, filename string, programArgs []string, lookupEnv envLookup, perms *stdlib.Permissions) (*evaluator.Evaluator, *object.Environment, error) {
	ev := evaluator.New()
	ev.SetFilename(filename)
	cfg := stdlib.Config{
		In:          in,
		Out:         out,
		Call:        ev.CallFromBuiltin,
		Spawn:       ev.Spawn,
		Handler:     ev.CallHandler,
		ExecLock:    ev.Lock,
		ExecUnlock:  ev.Unlock,
		Args:        programArgs,
		Permissions: perms,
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
