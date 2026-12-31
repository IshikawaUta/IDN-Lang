package lsp

import (
	"bufio"
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/IshikawaUta/IDN-Lang/version"
)

func encodeFrame(t *testing.T, message any) []byte {
	t.Helper()
	payload, err := json.Marshal(message)
	if err != nil {
		t.Fatal(err)
	}
	var buffer bytes.Buffer
	if err := writeRawMessage(&buffer, payload); err != nil {
		t.Fatal(err)
	}
	return buffer.Bytes()
}

func decodeFrames(t *testing.T, data []byte) []map[string]any {
	t.Helper()
	reader := bufio.NewReader(bytes.NewReader(data))
	var messages []map[string]any
	for {
		payload, err := readMessage(reader)
		if err != nil {
			break
		}
		var message map[string]any
		if unmarshalErr := json.Unmarshal(payload, &message); unmarshalErr != nil {
			t.Fatalf("invalid response JSON: %v\n%s", unmarshalErr, payload)
		}
		messages = append(messages, message)
	}
	return messages
}

func TestServeInitializeShutdownExit(t *testing.T) {
	var input bytes.Buffer
	input.Write(encodeFrame(t, map[string]any{"jsonrpc": "2.0", "id": 1, "method": "initialize", "params": map[string]any{}}))
	input.Write(encodeFrame(t, map[string]any{"jsonrpc": "2.0", "method": "initialized", "params": map[string]any{}}))
	input.Write(encodeFrame(t, map[string]any{"jsonrpc": "2.0", "id": "dua", "method": "shutdown"}))
	input.Write(encodeFrame(t, map[string]any{"jsonrpc": "2.0", "method": "exit"}))
	var output bytes.Buffer
	if err := Serve(&input, &output); err != nil {
		t.Fatal(err)
	}
	messages := decodeFrames(t, output.Bytes())
	if len(messages) != 2 {
		t.Fatalf("got %d responses, want 2: %#v", len(messages), messages)
	}
	if messages[0]["id"] != float64(1) {
		t.Fatalf("unexpected initialize id: %#v", messages[0]["id"])
	}
	result, ok := messages[0]["result"].(map[string]any)
	if !ok || result["capabilities"] == nil {
		t.Fatalf("unexpected initialize result: %#v", messages[0])
	}
	serverInfo, ok := result["serverInfo"].(map[string]any)
	if !ok || serverInfo["name"] != "idn-lsp" || serverInfo["version"] != version.Version {
		t.Fatalf("unexpected serverInfo: %#v", result["serverInfo"])
	}
	if messages[1]["id"] != "dua" {
		t.Fatalf("unexpected shutdown id: %#v", messages[1]["id"])
	}
	if _, exists := messages[1]["result"]; !exists {
		t.Fatalf("shutdown response missing result: %#v", messages[1])
	}
	if messages[1]["result"] != nil {
		t.Fatalf("shutdown result should be null: %#v", messages[1]["result"])
	}
}

func TestServeDiagnostics(t *testing.T) {
	var input bytes.Buffer
	input.Write(encodeFrame(t, map[string]any{
		"jsonrpc": "2.0",
		"method":  "textDocument/didOpen",
		"params": map[string]any{
			"textDocument": map[string]any{
				"uri":        "file:///main.idn",
				"languageId": "idn",
				"version":    1,
				"text":       "var x = (1",
			},
		},
	}))
	input.Write(encodeFrame(t, map[string]any{
		"jsonrpc": "2.0",
		"method":  "textDocument/didChange",
		"params": map[string]any{
			"textDocument": map[string]any{"uri": "file:///main.idn", "version": 2},
			"contentChanges": []map[string]any{
				{"text": "var x = 1\n"},
			},
		},
	}))
	input.Write(encodeFrame(t, map[string]any{
		"jsonrpc": "2.0",
		"method":  "textDocument/didClose",
		"params": map[string]any{
			"textDocument": map[string]any{"uri": "file:///main.idn"},
		},
	}))
	var output bytes.Buffer
	if err := Serve(&input, &output); err != nil {
		t.Fatal(err)
	}
	messages := decodeFrames(t, output.Bytes())
	if len(messages) != 3 {
		t.Fatalf("got %d notifications, want 3: %#v", len(messages), messages)
	}
	for _, message := range messages {
		if message["method"] != "textDocument/publishDiagnostics" {
			t.Fatalf("unexpected method: %#v", message["method"])
		}
	}
	first := messages[0]["params"].(map[string]any)["diagnostics"].([]any)
	if len(first) != 1 {
		t.Fatalf("expected 1 diagnostic, got %#v", first)
	}
	firstDiagnostic := first[0].(map[string]any)
	if !strings.Contains(firstDiagnostic["message"].(string), "diharapkan ')'") {
		t.Fatalf("unexpected diagnostic: %#v", firstDiagnostic)
	}
	for _, index := range []int{1, 2} {
		diagnostics := messages[index]["params"].(map[string]any)["diagnostics"].([]any)
		if len(diagnostics) != 0 {
			t.Fatalf("diagnostics should clear at index %d: %#v", index, diagnostics)
		}
	}
}

func TestServeHoverCompletionAndUnknown(t *testing.T) {
	var input bytes.Buffer
	input.Write(encodeFrame(t, map[string]any{
		"jsonrpc": "2.0",
		"method":  "textDocument/didOpen",
		"params": map[string]any{
			"textDocument": map[string]any{
				"uri":  "file:///main.idn",
				"text": "cetak(\"halo\")\n",
			},
		},
	}))
	input.Write(encodeFrame(t, map[string]any{
		"jsonrpc": "2.0",
		"id":      5,
		"method":  "textDocument/hover",
		"params": map[string]any{
			"textDocument": map[string]any{"uri": "file:///main.idn"},
			"position":     map[string]any{"line": 0, "character": 1},
		},
	}))
	input.Write(encodeFrame(t, map[string]any{
		"jsonrpc": "2.0",
		"id":      6,
		"method":  "textDocument/hover",
		"params": map[string]any{
			"textDocument": map[string]any{"uri": "file:///main.idn"},
			"position":     map[string]any{"line": 0, "character": 8},
		},
	}))
	input.Write(encodeFrame(t, map[string]any{
		"jsonrpc": "2.0",
		"id":      7,
		"method":  "textDocument/completion",
		"params":  map[string]any{},
	}))
	input.Write(encodeFrame(t, map[string]any{
		"jsonrpc": "2.0",
		"id":      8,
		"method":  "metode/tidak_ada",
	}))
	var output bytes.Buffer
	if err := Serve(&input, &output); err != nil {
		t.Fatal(err)
	}
	messages := decodeFrames(t, output.Bytes())
	if len(messages) != 5 {
		t.Fatalf("got %d messages, want 5: %#v", len(messages), messages)
	}
	// index 0 adalah notifikasi publishDiagnostics
	hover := messages[1]["result"].(map[string]any)
	contents := hover["contents"].(map[string]any)
	if !strings.Contains(contents["value"].(string), "cetak") {
		t.Fatalf("unexpected hover: %#v", hover)
	}
	if messages[2]["result"] != nil {
		t.Fatalf("unknown word hover should be null: %#v", messages[2])
	}
	completion := messages[3]["result"].(map[string]any)
	items := completion["items"].([]any)
	foundCetak := false
	foundCampur := false
	for _, item := range items {
		label := item.(map[string]any)["label"].(string)
		if label == "cetak" {
			foundCetak = true
		}
		if label == "campur" {
			foundCampur = true
		}
	}
	if !foundCetak || !foundCampur {
		t.Fatalf("completion missing entries: %#v", items)
	}
	rpcErr := messages[4]["error"].(map[string]any)
	if rpcErr["code"] != float64(-32601) {
		t.Fatalf("unexpected error response: %#v", messages[4])
	}
}

func TestInvalidJSONAndInvalidLength(t *testing.T) {
	var input bytes.Buffer
	if _, err := input.WriteString("Content-Length: 3\r\n\r\n{x}"); err != nil {
		t.Fatal(err)
	}
	var output bytes.Buffer
	if err := Serve(&input, &output); err != nil {
		t.Fatal(err)
	}
	messages := decodeFrames(t, output.Bytes())
	if len(messages) != 1 {
		t.Fatalf("got %d messages, want 1: %#v", len(messages), messages)
	}
	rpcErr := messages[0]["error"].(map[string]any)
	if rpcErr["code"] != float64(-32700) {
		t.Fatalf("unexpected parse error: %#v", messages[0])
	}
	if _, err := readMessage(bufio.NewReader(strings.NewReader("Content-Length: x\r\n\r\n"))); err == nil {
		t.Fatal("expected invalid length error")
	}
	if _, err := readMessage(bufio.NewReader(strings.NewReader("X-Test: 1\r\n\r\n"))); err == nil {
		t.Fatal("expected missing content length error")
	}
	if _, err := readMessage(bufio.NewReader(strings.NewReader(""))); err == nil {
		t.Fatal("expected EOF")
	}
}

func TestHoverParamsErrorAndWordAt(t *testing.T) {
	var input bytes.Buffer
	input.Write(encodeFrame(t, map[string]any{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  "textDocument/hover",
		"params":  "bukan objek",
	}))
	var output bytes.Buffer
	if err := Serve(&input, &output); err != nil {
		t.Fatal(err)
	}
	messages := decodeFrames(t, output.Bytes())
	if len(messages) != 1 || messages[0]["result"] != nil {
		t.Fatalf("unexpected malformed hover response: %#v", messages)
	}
	if got := wordAt("", position{Line: 0, Character: 0}); got != "" {
		t.Fatalf("empty text word = %q", got)
	}
	if got := wordAt("abc", position{Line: 5, Character: 0}); got != "" {
		t.Fatalf("out of range line word = %q", got)
	}
	if got := wordAt("cetak(x)", position{Line: 0, Character: 5}); got != "cetak" {
		t.Fatalf("punctuation fallback word = %q", got)
	}
}
