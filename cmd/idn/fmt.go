package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/IshikawaUta/IDN-Lang/format"
)

const fmtUsage = `Penggunaan: idn fmt [--check] [berkas...]
Tanpa berkas, membaca sumber dari stdin dan menulis hasil ke stdout.
Dengan --check, keluar dengan kode 1 bila ada berkas yang belum terformat.`

func fmtCommand(args []string, in io.Reader, out, errOut io.Writer, lookupEnv envLookup, tty ttyCheck) int {
	check := false
	var files []string
	for _, arg := range args {
		switch arg {
		case "--check", "-c":
			check = true
		case "--help", "-h":
			fmt.Fprintln(out, fmtUsage)
			return 0
		default:
			if strings.HasPrefix(arg, "-") {
				fmt.Fprintf(errOut, "opsi tidak dikenal: %s\n%s\n", arg, fmtUsage)
				return 1
			}
			files = append(files, arg)
		}
	}
	if len(files) == 0 {
		data, err := io.ReadAll(in)
		if err != nil {
			writeError(errOut, fmt.Sprintf("gagal membaca stdin: %v", err), lookupEnv, tty)
			return 1
		}
		formatted, err := format.Source(data)
		if err != nil {
			writeError(errOut, err.Error(), lookupEnv, tty)
			return 1
		}
		if check {
			if !bytes.Equal(data, formatted) {
				return 1
			}
			return 0
		}
		if _, err := out.Write(formatted); err != nil {
			writeError(errOut, fmt.Sprintf("gagal menulis hasil: %v", err), lookupEnv, tty)
			return 1
		}
		return 0
	}
	status := 0
	for _, path := range files {
		if check {
			ok, err := format.Check(path)
			if err != nil {
				writeError(errOut, fmt.Sprintf("%s: %v", path, err), lookupEnv, tty)
				status = 1
				continue
			}
			if !ok {
				fmt.Fprintln(out, path)
				status = 1
			}
			continue
		}
		data, err := os.ReadFile(path) //nolint:gosec // path diberikan pengguna CLI
		if err != nil {
			writeError(errOut, fmt.Sprintf("tidak dapat membaca '%s': %v", path, err), lookupEnv, tty)
			status = 1
			continue
		}
		formatted, err := format.Source(data)
		if err != nil {
			writeError(errOut, fmt.Sprintf("%s: %v", path, err), lookupEnv, tty)
			status = 1
			continue
		}
		mode := os.FileMode(0o644)
		if info, statErr := os.Stat(path); statErr == nil {
			mode = info.Mode().Perm()
		}
		if err := os.WriteFile(path, formatted, mode); err != nil { //nolint:gosec // path diberikan pengguna CLI
			writeError(errOut, fmt.Sprintf("tidak dapat menulis '%s': %v", path, err), lookupEnv, tty)
			status = 1
		}
	}
	return status
}
