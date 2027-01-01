package lsp

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestLSPDefinitionRenameCompletionDiagnostics(t *testing.T) {
	text := "fungsi tambah(a) { kembalikan a }\nvar nilai: Angka = 1\nvar salahTipe: TidakAda = 2\ntambah(nilai)\n"
	send := func(id int, method string, params map[string]any) map[string]any {
		var input bytes.Buffer
		input.Write(encodeFrame(t, map[string]any{"jsonrpc": "2.0", "id": id, "method": method, "params": params}))
		input.Write(encodeFrame(t, map[string]any{"jsonrpc": "2.0", "method": "exit"}))
		var output bytes.Buffer
		server := NewServer()
		server.documents["file:///main.idn"] = text
		if err := server.Serve(&input, &output); err != nil {
			t.Fatal(err)
		}
		messages := decodeFrames(t, output.Bytes())
		for _, message := range messages {
			if message["id"] == float64(id) {
				return message
			}
		}
		t.Fatalf("response %d tidak ada: %#v", id, messages)
		return nil
	}
	def := send(1, "textDocument/definition", map[string]any{
		"textDocument": map[string]any{"uri": "file:///main.idn"},
		"position":     map[string]any{"line": 3, "character": 1},
	})
	result, ok := def["result"].(map[string]any)
	if !ok || result["uri"] != "file:///main.idn" {
		t.Fatalf("definition: %#v", def)
	}
	ren := send(2, "textDocument/rename", map[string]any{
		"textDocument": map[string]any{"uri": "file:///main.idn"},
		"position":     map[string]any{"line": 3, "character": 1},
		"newName":      "hitung",
	})
	renResult, ok := ren["result"].(map[string]any)
	if !ok || renResult["changes"] == nil {
		t.Fatalf("rename: %#v", ren)
	}
	comp := send(3, "textDocument/completion", map[string]any{
		"textDocument": map[string]any{"uri": "file:///main.idn"},
		"position":     map[string]any{"line": 0, "character": 0},
	})
	if comp["result"] == nil {
		t.Fatalf("completion: %#v", comp)
	}
	// diagnostik tipe warning muncul pada didOpen.
	var input bytes.Buffer
	input.Write(encodeFrame(t, map[string]any{"jsonrpc": "2.0", "method": "textDocument/didOpen", "params": map[string]any{"textDocument": map[string]any{"uri": "file:///main.idn", "text": text}}}))
	input.Write(encodeFrame(t, map[string]any{"jsonrpc": "2.0", "method": "exit"}))
	var output bytes.Buffer
	server := NewServer()
	if err := server.Serve(&input, &output); err != nil {
		t.Fatal(err)
	}
	messages := decodeFrames(t, output.Bytes())
	if len(messages) == 0 || !strings.Contains(strings.Join([]string{formatAny(messages[0])}, ""), "TidakAda") {
		t.Fatalf("diagnostik: %#v", messages)
	}
}

func formatAny(v any) string {
	b, _ := jsonMarshal(v)
	return string(b)
}

func jsonMarshal(v any) ([]byte, error) {
	return json.Marshal(v)
}
