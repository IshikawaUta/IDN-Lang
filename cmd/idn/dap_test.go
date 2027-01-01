package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func dapFrame(t *testing.T, message map[string]any) []byte {
	t.Helper()
	payload, err := json.Marshal(message)
	if err != nil {
		t.Fatal(err)
	}
	return []byte("Content-Length: " + itoa(len(payload)) + "\r\n\r\n" + string(payload))
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b []byte
	for n > 0 {
		b = append([]byte{byte('0' + n%10)}, b...)
		n /= 10
	}
	return string(b)
}

func TestCLIDAPBasic(t *testing.T) {
	dir := t.TempDir()
	program := filepath.Join(dir, "main.idn")
	if err := os.WriteFile(program, []byte("var x = 1\ncetak(x)\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var input bytes.Buffer
	input.Write(dapFrame(t, map[string]any{"seq": 1, "type": "request", "command": "initialize"}))
	input.Write(dapFrame(t, map[string]any{"seq": 2, "type": "request", "command": "launch", "arguments": map[string]any{"program": program}}))
	input.Write(dapFrame(t, map[string]any{"seq": 3, "type": "request", "command": "setBreakpoints", "arguments": map[string]any{"breakpoints": []map[string]any{{"line": 1}}}}))
	input.Write(dapFrame(t, map[string]any{"seq": 4, "type": "request", "command": "configurationDone"}))
	input.Write(dapFrame(t, map[string]any{"seq": 5, "type": "request", "command": "threads"}))
	input.Write(dapFrame(t, map[string]any{"seq": 6, "type": "request", "command": "stackTrace"}))
	input.Write(dapFrame(t, map[string]any{"seq": 7, "type": "request", "command": "scopes"}))
	input.Write(dapFrame(t, map[string]any{"seq": 8, "type": "request", "command": "variables"}))
	input.Write(dapFrame(t, map[string]any{"seq": 9, "type": "request", "command": "continue"}))
	input.Write(dapFrame(t, map[string]any{"seq": 10, "type": "request", "command": "disconnect"}))
	var out, errOut bytes.Buffer
	if code := dapCommand(&input, &out, &errOut, nil, nil); code != 0 {
		t.Fatalf("dap code=%d err=%q", code, errOut.String())
	}
	text := out.String()
	for _, want := range []string{`"event":"stopped"`, `"command":"initialize"`, `"command":"threads"`, `"command":"stackTrace"`, `"event":"terminated"`} {
		if !strings.Contains(text, want) {
			t.Fatalf("missing %q in %q", want, text)
		}
	}
}

func TestCLIDAPMissingProgram(t *testing.T) {
	var input bytes.Buffer
	input.Write(dapFrame(t, map[string]any{"seq": 1, "type": "request", "command": "initialize"}))
	input.Write(dapFrame(t, map[string]any{"seq": 2, "type": "request", "command": "configurationDone"}))
	input.Write(dapFrame(t, map[string]any{"seq": 3, "type": "request", "command": "terminate"}))
	var out, errOut bytes.Buffer
	if code := dapCommand(&input, &out, &errOut, nil, nil); code != 0 {
		t.Fatalf("dap code=%d err=%q", code, errOut.String())
	}
	if !strings.Contains(out.String(), `"event":"terminated"`) {
		t.Fatalf("out=%q", out.String())
	}
}

func TestCLIDAPSteps(t *testing.T) {
	dir := t.TempDir()
	program := filepath.Join(dir, "langkah.idn")
	if err := os.WriteFile(program, []byte("var x = 1\nvar y = 2\ncetak(x + y)\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var input bytes.Buffer
	input.Write(dapFrame(t, map[string]any{"seq": 1, "type": "request", "command": "initialize"}))
	input.Write(dapFrame(t, map[string]any{"seq": 2, "type": "request", "command": "launch", "arguments": map[string]any{"program": program}}))
	input.Write(dapFrame(t, map[string]any{"seq": 3, "type": "request", "command": "setBreakpoints", "arguments": map[string]any{"breakpoints": []map[string]any{{"line": 1}}}}))
	input.Write(dapFrame(t, map[string]any{"seq": 4, "type": "request", "command": "configurationDone"}))
	input.Write(dapFrame(t, map[string]any{"seq": 5, "type": "request", "command": "next"}))
	input.Write(dapFrame(t, map[string]any{"seq": 6, "type": "request", "command": "stepIn"}))
	input.Write(dapFrame(t, map[string]any{"seq": 7, "type": "request", "command": "stepOut"}))
	var out, errOut bytes.Buffer
	if code := dapCommand(&input, &out, &errOut, nil, nil); code != 0 {
		t.Fatalf("dap steps code=%d err=%q", code, errOut.String())
	}
	if !strings.Contains(out.String(), `"event":"stopped"`) || !strings.Contains(out.String(), `"event":"terminated"`) {
		t.Fatalf("out=%q", out.String())
	}
}
