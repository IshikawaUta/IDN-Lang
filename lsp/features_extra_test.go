package lsp

import (
	"bytes"
	"os"
	"testing"
)

func TestLSPMemberCompletionAndTypeDiagnostics(t *testing.T) {
	s := NewServer()
	s.documents["file:///main.idn"] = "var m = matematika."
	var input bytes.Buffer
	input.Write(encodeFrame(t, map[string]any{
		"jsonrpc": "2.0", "id": 1, "method": "textDocument/completion",
		"params": map[string]any{
			"textDocument": map[string]any{"uri": "file:///main.idn"},
			"position":     map[string]any{"line": 0, "character": 20},
		},
	}))
	input.Write(encodeFrame(t, map[string]any{"jsonrpc": "2.0", "method": "exit"}))
	var output bytes.Buffer
	if err := s.Serve(&input, &output); err != nil {
		t.Fatal(err)
	}
	messages := decodeFrames(t, output.Bytes())
	if len(messages) == 0 || messages[0]["result"] == nil {
		t.Fatalf("completion: %#v", messages)
	}
	diags := diagnosticsFor("var x: SalahTipe = 1\nvar y: Bulat = 2\n")
	if len(diags) == 0 || diags[0].Severity != 2 {
		t.Fatalf("diagnostics: %#v", diags)
	}
}

func TestLSPModuleDefinitionAndRenameError(t *testing.T) {
	dir := t.TempDir()
	mod := dir + "/bantu.idn"
	main := dir + "/main.idn"
	write := func(path, text string) {
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(mod, "fungsi sapa() { kembalikan \"hai\" }\n")
	write(main, "impor \"./bantu\"\nbantu.sapa()\n")
	s := NewServer()
	s.documents["file://"+main] = "impor \"./bantu\"\nbantu.sapa()\n"
	s.documents["file://"+mod] = "fungsi sapa() { kembalikan \"hai\" }\n"
	var input bytes.Buffer
	input.Write(encodeFrame(t, map[string]any{
		"jsonrpc": "2.0", "id": 1, "method": "textDocument/definition",
		"params": map[string]any{
			"textDocument": map[string]any{"uri": "file://" + main},
			"position":     map[string]any{"line": 1, "character": 8},
		},
	}))
	input.Write(encodeFrame(t, map[string]any{
		"jsonrpc": "2.0", "id": 2, "method": "textDocument/rename",
		"params": map[string]any{
			"textDocument": map[string]any{"uri": "file://" + main},
			"position":     map[string]any{"line": 0, "character": 0},
			"newName":      "ganti",
		},
	}))
	input.Write(encodeFrame(t, map[string]any{"jsonrpc": "2.0", "method": "exit"}))
	var output bytes.Buffer
	if err := s.Serve(&input, &output); err != nil {
		t.Fatal(err)
	}
	messages := decodeFrames(t, output.Bytes())
	if len(messages) < 2 || messages[0]["result"] == nil || messages[1]["error"] == nil {
		t.Fatalf("responses: %#v", messages)
	}
}

func TestLSPTypeDiagnosticsShapes(t *testing.T) {
	source := `antarmuka A { fungsi f(a: SalahA): SalahB }
fungsi g(a: SalahC): SalahD {
    var x: SalahE = 1
    tetap y: SalahF = 2
    jika x > 0 { x = 1 } lainnya { x = 2 }
    selama x < 2 { x = x + 1 }
    untuk i dalam [1, 2] { x = i }
    coba { lempar "x" } tangkap (e: SalahG) { cetak(e) } akhirnya { x = 3 }
    pilih x { kasus 1 { x = 1 } lainnya { x = 2 } }
    var fn = fungsi(a: SalahH): SalahI { kembalikan a }
    var d = [x, 1]
    var p = {"a": x}
    cetak(fn(d[0]), p["a"], -x, "a" + "b", baru SalahJ())
    kembalikan x
}
kelas K { field: SalahK
    fungsi m(a: SalahL): SalahM { kembalikan a }
}
`
	diags := diagnosticsFor(source)
	if len(diags) < 10 {
		t.Fatalf("diagnostik terlalu sedikit: %d %#v", len(diags), diags)
	}
}
