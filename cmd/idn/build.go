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

	"github.com/IshikawaUta/IDN-Lang/stdlib"
)

const (
	idnPayloadMarker   = "\n<<IDN_PAYLOAD_V1>>"
	idnPayloadMarkerV2 = "\n<<IDN_PAYLOAD_V2>>"
)

func encodeDenied(perms *stdlib.Permissions) string {
	if perms == nil {
		return ""
	}
	var denied []string
	if !perms.Berkas {
		denied = append(denied, "berkas")
	}
	if !perms.Jaringan {
		denied = append(denied, "jaringan")
	}
	if !perms.Lingkungan {
		denied = append(denied, "lingkungan")
	}
	if !perms.Keluar {
		denied = append(denied, "keluar")
	}
	return strings.Join(denied, ",")
}

func decodeDenied(value string) (*stdlib.Permissions, error) {
	if value == "" {
		return allPermissions(), nil
	}
	return applyDeny(nil, value)
}

func buildCommand(args []string, out, errOut io.Writer, lookupEnv envLookup, tty ttyCheck) int {
	output := ""
	var input string
	var perms *stdlib.Permissions
	for i := 0; i < len(args); i++ {
		switch {
		case args[i] == "-o" || args[i] == "--output":
			if i+1 >= len(args) {
				fmt.Fprintln(errOut, "Penggunaan: idn build [-o keluaran] [--tolak=berkas,jaringan,lingkungan,keluar] <berkas.idn>")
				return 1
			}
			output = args[i+1]
			i++
		case args[i] == "--tolak":
			if i+1 >= len(args) {
				fmt.Fprintln(errOut, "Penggunaan: idn build [-o keluaran] [--tolak=berkas,jaringan,lingkungan,keluar] <berkas.idn>")
				return 1
			}
			applied, err := applyDeny(perms, args[i+1])
			if err != nil {
				return denyError(errOut, err, lookupEnv, tty)
			}
			perms = applied
			i++
		case strings.HasPrefix(args[i], "--tolak="):
			applied, err := applyDeny(perms, strings.TrimPrefix(args[i], "--tolak="))
			if err != nil {
				return denyError(errOut, err, lookupEnv, tty)
			}
			perms = applied
		case args[i] == "--help" || args[i] == "-h":
			fmt.Fprintln(out, "Penggunaan: idn build [-o keluaran] [--tolak=berkas,jaringan,lingkungan,keluar] <berkas.idn>")
			return 0
		default:
			if strings.HasPrefix(args[i], "-") || input != "" {
				fmt.Fprintln(errOut, "Penggunaan: idn build [-o keluaran] [--tolak=berkas,jaringan,lingkungan,keluar] <berkas.idn>")
				return 1
			}
			input = args[i]
		}
	}
	if input == "" {
		fmt.Fprintln(errOut, "Penggunaan: idn build [-o keluaran] [--tolak=berkas,jaringan,lingkungan,keluar] <berkas.idn>")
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
	marker := idnPayloadMarker
	payload := fmt.Sprintf("%d:%s:", len(source), hex.EncodeToString(sum[:]))
	if perms != nil {
		marker = idnPayloadMarkerV2
		payload = fmt.Sprintf("%d:%s:%s:", len(source), hex.EncodeToString(sum[:]), encodeDenied(perms))
	}
	combined := make([]byte, 0, len(binary)+len(marker)+len(payload)+len(source))
	combined = append(combined, binary...)
	combined = append(combined, []byte(marker)...)
	combined = append(combined, []byte(payload)...)
	combined = append(combined, source...)
	if err := os.WriteFile(output, combined, 0o755); err != nil {
		writeError(errOut, fmt.Sprintf("Kesalahan: tidak dapat menulis '%s': %v", output, err), lookupEnv, tty)
		return 1
	}
	return 0
}

func readEmbeddedProgram() (string, *stdlib.Permissions, bool) {
	executable, err := os.Executable()
	if err != nil {
		return "", nil, false
	}
	data, err := os.ReadFile(executable) //nolint:gosec // binary sendiri
	if err != nil {
		return "", nil, false
	}
	v2Index := bytes.LastIndex(data, []byte(idnPayloadMarkerV2))
	v1Index := bytes.LastIndex(data, []byte(idnPayloadMarker))
	if v2Index < 0 && v1Index < 0 {
		return "", nil, false
	}
	if v2Index > v1Index {
		rest := data[v2Index+len(idnPayloadMarkerV2):]
		parts := bytes.SplitN(rest, []byte(":"), 4)
		if len(parts) != 4 {
			return "", nil, false
		}
		length, err := strconv.Atoi(string(parts[0]))
		if err != nil || length < 0 || length != len(parts[3]) {
			return "", nil, false
		}
		sum := sha256.Sum256(parts[3])
		if hex.EncodeToString(sum[:]) != string(parts[1]) {
			return "", nil, false
		}
		perms, err := decodeDenied(string(parts[2]))
		if err != nil {
			return "", nil, false
		}
		return string(parts[3]), perms, true
	}
	rest := data[v1Index+len(idnPayloadMarker):]
	parts := bytes.SplitN(rest, []byte(":"), 3)
	if len(parts) != 3 {
		return "", nil, false
	}
	length, err := strconv.Atoi(string(parts[0]))
	if err != nil || length < 0 || length != len(parts[2]) {
		return "", nil, false
	}
	sum := sha256.Sum256(parts[2])
	if hex.EncodeToString(sum[:]) != string(parts[1]) {
		return "", nil, false
	}
	return string(parts[2]), nil, true
}

func runEmbeddedProgram(source string, perms *stdlib.Permissions, args []string, in io.Reader, out, errOut io.Writer, lookupEnv envLookup, tty ttyCheck) int {
	return runVMSourceWithPermissions(source, "<embedded>", args, in, out, errOut, lookupEnv, tty, perms)
}
