package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

const idnPayloadMarker = "\n<<IDN_PAYLOAD_V1>>"

func buildCommand(args []string, out, errOut io.Writer, lookupEnv envLookup, tty ttyCheck) int {
	output := ""
	var input string
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "-o", "--output":
			if i+1 >= len(args) {
				fmt.Fprintln(errOut, "Penggunaan: idn build [-o keluaran] <berkas.idn>")
				return 1
			}
			output = args[i+1]
			i++
		case "--help", "-h":
			fmt.Fprintln(out, "Penggunaan: idn build [-o keluaran] <berkas.idn>")
			return 0
		default:
			if strings.HasPrefix(args[i], "-") || input != "" {
				fmt.Fprintln(errOut, "Penggunaan: idn build [-o keluaran] <berkas.idn>")
				return 1
			}
			input = args[i]
		}
	}
	if input == "" {
		fmt.Fprintln(errOut, "Penggunaan: idn build [-o keluaran] <berkas.idn>")
		return 1
	}
	source, err := os.ReadFile(input) //nolint:gosec // path ditentukan pengguna CLI
	if err != nil {
		writeError(errOut, fmt.Sprintf("Kesalahan: tidak dapat membaca berkas '%s': %v", input, err), lookupEnv, tty)
		return 1
	}
	executable, err := os.Executable()
	if err != nil {
		writeError(errOut, fmt.Sprintf("Kesalahan: tidak dapat menemukan binary idn: %v", err), lookupEnv, tty)
		return 1
	}
	binary, err := os.ReadFile(executable) //nolint:gosec // binary saat ini
	if err != nil {
		writeError(errOut, fmt.Sprintf("Kesalahan: tidak dapat membaca binary idn: %v", err), lookupEnv, tty)
		return 1
	}
	if output == "" {
		base := filepath.Base(input)
		output = strings.TrimSuffix(base, filepath.Ext(base))
		if output == "" {
			output = "program"
		}
		if runtime.GOOS == "windows" {
			output += ".exe"
		}
	}
	if absInput, err := filepath.Abs(input); err == nil {
		if absOutput, err := filepath.Abs(output); err == nil && absInput == absOutput {
			writeError(errOut, "Kesalahan: keluaran tidak boleh menimpa berkas sumber", lookupEnv, tty)
			return 1
		}
	}
	sum := sha256.Sum256(source)
	payload := fmt.Sprintf("%d:%s:", len(source), hex.EncodeToString(sum[:]))
	combined := make([]byte, 0, len(binary)+len(idnPayloadMarker)+len(payload)+len(source))
	combined = append(combined, binary...)
	combined = append(combined, []byte(idnPayloadMarker)...)
	combined = append(combined, []byte(payload)...)
	combined = append(combined, source...)
	if err := os.WriteFile(output, combined, 0o755); err != nil {
		writeError(errOut, fmt.Sprintf("Kesalahan: tidak dapat menulis '%s': %v", output, err), lookupEnv, tty)
		return 1
	}
	return 0
}

func readEmbeddedProgram() (string, bool) {
	executable, err := os.Executable()
	if err != nil {
		return "", false
	}
	data, err := os.ReadFile(executable) //nolint:gosec // binary sendiri
	if err != nil {
		return "", false
	}
	index := bytes.LastIndex(data, []byte(idnPayloadMarker))
	if index < 0 {
		return "", false
	}
	rest := data[index+len(idnPayloadMarker):]
	parts := bytes.SplitN(rest, []byte(":"), 3)
	if len(parts) != 3 {
		return "", false
	}
	length, err := strconv.Atoi(string(parts[0]))
	if err != nil || length < 0 || length != len(parts[2]) {
		return "", false
	}
	sum := sha256.Sum256(parts[2])
	if hex.EncodeToString(sum[:]) != string(parts[1]) {
		return "", false
	}
	return string(parts[2]), true
}

func runEmbeddedProgram(source string, args []string, in io.Reader, out, errOut io.Writer, lookupEnv envLookup, tty ttyCheck) int {
	return runVMSource(source, "<embedded>", args, in, out, errOut, lookupEnv, tty)
}
