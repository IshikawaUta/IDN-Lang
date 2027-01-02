package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/IshikawaUta/IDN-Lang/evaluator"
	"github.com/IshikawaUta/IDN-Lang/lexer"
	"github.com/IshikawaUta/IDN-Lang/object"
	"github.com/IshikawaUta/IDN-Lang/parser"
)

const (
	replPrompt             = "idn> "
	replContinuationPrompt = "...> "
)

func replCommand(args []string, in io.Reader, out, errOut io.Writer, lookupEnv envLookup, tty ttyCheck) int {
	rest, perms, parseErr := parseLeadingDeny(args)
	if parseErr != nil {
		return denyError(errOut, parseErr, lookupEnv, tty)
	}
	if len(rest) != 0 {
		fmt.Fprintln(errOut, "Penggunaan: idn repl [--tolak=berkas,jaringan,lingkungan,keluar]")
		return 1
	}
	ev, env, setupErr := newRuntimeWithPermissions(in, out, "repl.idn", nil, lookupEnv, perms)
	if setupErr != nil {
		writeError(errOut, setupErr.Error(), lookupEnv, tty)
		return 1
	}
	reader := bufio.NewReader(in)
	var buffer strings.Builder
	var history []string
	continuation := false

	for {
		if continuation {
			fmt.Fprint(out, replContinuationPrompt)
		} else {
			fmt.Fprint(out, replPrompt)
		}

		line, readErr := reader.ReadString('\n')
		atEOF := errors.Is(readErr, io.EOF)
		if readErr != nil && !atEOF {
			writeError(errOut, fmt.Sprintf("Kesalahan membaca input: %v", readErr), lookupEnv, tty)
			return 1
		}
		line = strings.TrimSuffix(line, "\n")
		line = strings.TrimSuffix(line, "\r")

		if atEOF && line == "" && buffer.Len() == 0 {
			return 0
		}

		trimmed := strings.TrimSpace(line)
		if !continuation {
			switch {
			case trimmed == "keluar" || trimmed == "exit" || trimmed == "quit":
				return 0
			case trimmed == "riwayat":
				for i, entry := range history {
					fmt.Fprintf(out, "%d. %s\n", i+1, entry)
				}
				if atEOF {
					return 0
				}
				continue
			case trimmed == "bantuan" || trimmed == "help":
				printREPLHelp(out)
				if atEOF {
					return 0
				}
				continue
			case strings.HasPrefix(trimmed, "ulang "):
				replayHistory(trimmed, history, ev, env, out, errOut, lookupEnv, tty)
				if atEOF {
					return 0
				}
				continue
			case trimmed == "":
				if atEOF {
					return 0
				}
				continue
			}
		}

		buffer.WriteString(line)
		buffer.WriteString("\n")
		source := buffer.String()

		p := parser.New(lexer.New(source))
		p.SetFilename("repl.idn")
		program := p.ParseProgram()
		errs := p.Errors()
		if len(errs) > 0 {
			if isIncompleteParseError(errs[0]) {
				continuation = true
				if atEOF {
					writeError(errOut, errs[0].Error(), lookupEnv, tty)
					return 0
				}
				continue
			}
			writeError(errOut, errs[0].Error(), lookupEnv, tty)
			buffer.Reset()
			continuation = false
			if atEOF {
				return 0
			}
			continue
		}

		entry := strings.TrimSpace(source)
		if entry != "" {
			history = append(history, entry)
		}
		value := ev.Eval(program, env)
		if runtimeErr, ok := value.(*evaluator.RuntimeError); ok {
			if runtimeErr.IsExit {
				return runtimeErr.ExitCode
			}
			writeError(errOut, runtimeErr.Error(), lookupEnv, tty)
		} else {
			_ = writeEvaluationResult(out, errOut, value, lookupEnv, tty)
		}
		buffer.Reset()
		continuation = false
		if atEOF {
			return 0
		}
	}
}

func isIncompleteParseError(err *parser.SyntaxError) bool {
	return strings.Contains(err.Message, "akhir berkas")
}

func replayHistory(trimmed string, history []string, ev *evaluator.Evaluator, env *object.Environment,
	out, errOut io.Writer, lookupEnv envLookup, tty ttyCheck) {
	arg := strings.TrimSpace(strings.TrimPrefix(trimmed, "ulang "))
	index, err := strconv.Atoi(arg)
	if err != nil || index < 1 || index > len(history) {
		writeError(errOut, fmt.Sprintf("riwayat '%s' tidak ditemukan", arg), lookupEnv, tty)
		return
	}
	source := history[index-1]
	p := parser.New(lexer.New(source))
	p.SetFilename("repl.idn")
	program := p.ParseProgram()
	if errs := p.Errors(); len(errs) > 0 {
		writeError(errOut, errs[0].Error(), lookupEnv, tty)
		return
	}
	value := ev.Eval(program, env)
	if runtimeErr, ok := value.(*evaluator.RuntimeError); ok {
		writeError(errOut, runtimeErr.Error(), lookupEnv, tty)
		return
	}
	_ = writeEvaluationResult(out, errOut, value, lookupEnv, tty)
}

func printREPLHelp(w io.Writer) {
	fmt.Fprintln(w, "Perintah REPL:")
	fmt.Fprintln(w, "  keluar       keluar dari REPL (juga: exit, quit)")
	fmt.Fprintln(w, "  riwayat      tampilkan riwayat input")
	fmt.Fprintln(w, "  ulang N      jalankan ulang input riwayat nomor N")
	fmt.Fprintln(w, "  bantuan      tampilkan bantuan ini")
}
