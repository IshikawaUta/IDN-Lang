package lsp

import (
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/IshikawaUta/IDN-Lang/ast"
	"github.com/IshikawaUta/IDN-Lang/lexer"
	"github.com/IshikawaUta/IDN-Lang/object"
	"github.com/IshikawaUta/IDN-Lang/parser"
	"github.com/IshikawaUta/IDN-Lang/token"
)

type location struct {
	URI   string    `json:"uri"`
	Range textRange `json:"range"`
}

type renameParams struct {
	TextDocument textDocumentIdentifier `json:"textDocument"`
	Position     position               `json:"position"`
	NewName      string                 `json:"newName"`
}

type completionParams struct {
	TextDocument textDocumentIdentifier `json:"textDocument"`
	Position     position               `json:"position"`
}

type symbol struct {
	name string
	uri  string
	line int
	col  int
}

func (s *Server) handleDefinition(request *rpcRequest, w io.Writer) error {
	var params hoverParams
	if err := json.Unmarshal(request.Params, &params); err != nil {
		return writeResponse(w, request.ID, nil, nil)
	}
	text := s.documents[params.TextDocument.URI]
	word := wordAt(text, params.Position)
	if word == "" {
		return writeResponse(w, request.ID, nil, nil)
	}
	symbols := collectSymbols(text, params.TextDocument.URI)
	if receiver := receiverBefore(text, params.Position, word); receiver != "" {
		for name, path := range moduleFiles(text, params.TextDocument.URI) {
			if name == receiver {
				if data, err := os.ReadFile(path); err == nil {
					for _, sym := range collectSymbols(string(data), uriFromPath(path)) {
						if sym.name == word {
							symbols = []symbol{sym}
							break
						}
					}
				}
			}
		}
	}
	for _, sym := range symbols {
		if sym.name == word {
			r, selection := symbolRange(symText(sym.uri, s, text), sym.line-1, sym.col-1, sym.name)
			_ = r
			return writeResponse(w, request.ID, location{URI: sym.uri, Range: selection}, nil)
		}
	}
	return writeResponse(w, request.ID, nil, nil)
}

func symText(uri string, s *Server, text string) string {
	if s.documents[uri] != "" {
		return s.documents[uri]
	}
	path := pathFromURI(uri)
	if path == "" {
		return text
	}
	if data, err := os.ReadFile(path); err == nil {
		return string(data)
	}
	return text
}

func collectSymbols(text, uri string) []symbol {
	var symbols []symbol
	p := parser.New(lexer.New(text))
	p.SetFilename("<lsp>")
	program := p.ParseProgram()
	addIdent := func(node *ast.Identifier) {
		if node != nil {
			line, col := node.Pos()
			symbols = append(symbols, symbol{name: node.Value, uri: uri, line: line, col: col})
		}
	}
	for _, statement := range program.Statements {
		switch node := statement.(type) {
		case *ast.FuncStmt:
			addIdent(node.Name)
		case *ast.ClassStmt:
			addIdent(node.Name)
			for _, method := range node.Methods {
				addIdent(method.Name)
			}
			for _, field := range node.Fields {
				addIdent(field.Name)
			}
		case *ast.VarStmt:
			addIdent(node.Name)
		case *ast.ConstStmt:
			addIdent(node.Name)
		case *ast.InterfaceStmt:
			addIdent(node.Name)
			for _, method := range node.Methods {
				addIdent(method.Name)
			}
		case *ast.EnumStmt:
			addIdent(node.Name)
		}
	}
	return symbols
}

func receiverBefore(text string, pos position, word string) string {
	lines := strings.Split(text, "\n")
	if pos.Line < 0 || pos.Line >= len(lines) {
		return ""
	}
	line := lines[pos.Line]
	idx := strings.LastIndex(line, word)
	if idx < 0 {
		return ""
	}
	prefix := strings.TrimSpace(line[:idx])
	if strings.HasSuffix(prefix, ".") {
		prefix = strings.TrimSpace(strings.TrimSuffix(prefix, "."))
		end := len(prefix) - 1
		start := end
		for start >= 0 && (isWordRune(rune(prefix[start])) || prefix[start] == '_') {
			start--
		}
		return prefix[start+1 : end+1]
	}
	return ""
}

func pathFromURI(uri string) string {
	if strings.HasPrefix(uri, "file://") {
		parsed, err := url.Parse(uri)
		if err == nil {
			return parsed.Path
		}
		return strings.TrimPrefix(uri, "file://")
	}
	return uri
}

func uriFromPath(path string) string {
	return "file://" + filepath.ToSlash(path)
}

func moduleFiles(text, uri string) map[string]string {
	files := map[string]string{}
	base := filepath.Dir(pathFromURI(uri))
	p := parser.New(lexer.New(text))
	p.SetFilename("<lsp>")
	program := p.ParseProgram()
	for _, statement := range program.Statements {
		importStmt, ok := statement.(*ast.ImportStmt)
		if !ok || (!strings.HasPrefix(importStmt.Path, "./") && !strings.HasPrefix(importStmt.Path, "../")) {
			continue
		}
		candidate := importStmt.Path
		if !strings.HasSuffix(candidate, ".idn") {
			candidate += ".idn"
		}
		file := filepath.Clean(filepath.Join(base, candidate))
		name := strings.TrimSuffix(filepath.Base(file), ".idn")
		files[name] = file
	}
	return files
}

func (s *Server) handleRename(request *rpcRequest, w io.Writer) error {
	var params renameParams
	if err := json.Unmarshal(request.Params, &params); err != nil {
		return writeResponse(w, request.ID, nil, &rpcError{Code: -32602, Message: "parameter rename tidak valid"})
	}
	text := s.documents[params.TextDocument.URI]
	word := wordAt(text, params.Position)
	if word == "" || token.LookupIdent(word) != token.IDENT || token.LookupIdent(params.NewName) != token.IDENT {
		return writeResponse(w, request.ID, nil, &rpcError{Code: -32602, Message: "rename hanya untuk identifier valid"})
	}
	var edits []map[string]any
	l := lexer.New(text)
	for {
		tok := l.NextToken()
		if tok.Type == token.EOF {
			break
		}
		if tok.Type != token.IDENT || tok.Literal != word {
			continue
		}
		startLine := tok.Line - 1
		startChar := tok.Col - 1
		edits = append(edits, map[string]any{
			"range": map[string]any{
				"start": map[string]any{"line": startLine, "character": startChar},
				"end":   map[string]any{"line": startLine, "character": startChar + utf16Length(word)},
			},
			"newText": params.NewName,
		})
	}
	if len(edits) == 0 {
		return writeResponse(w, request.ID, nil, &rpcError{Code: -32602, Message: "simbol tidak ditemukan"})
	}
	return writeResponse(w, request.ID, map[string]any{
		"changes": map[string]any{params.TextDocument.URI: edits},
	}, nil)
}

var moduleMembers = map[string][]string{
	"matematika": {"akar", "pangkat", "bulat", "acak", "pi"},
	"waktu":      {"sekarang", "tidur", "format"},
	"berkas":     {"baca", "tulis", "ada", "tambah", "hapus", "baris", "direktori"},
	"refleksi":   {"nama_kelas", "metode", "punya_metode", "field", "atur_field", "panggil"},
	"json":       {"urai", "susun"},
	"sistem":     {"argumen", "lingkungan", "atur_lingkungan", "keluar"},
	"path":       {"gabung", "nama", "direktori", "ekstensi", "absolut"},
	"regex":      {"cocok", "cari", "ganti", "pisah"},
	"http":       {"get", "post", "server"},
	"uji":        {"sama", "tidak_sama", "benar", "salah", "gagal"},
	"kripto":     {"sha256", "sha512", "acak", "acak_angka"},
}

func (s *Server) handleCompletion(request *rpcRequest, w io.Writer) error {
	var params completionParams
	if err := json.Unmarshal(request.Params, &params); err != nil {
		return writeResponse(w, request.ID, completionResult(), nil)
	}
	text := s.documents[params.TextDocument.URI]
	lines := strings.Split(text, "\n")
	if params.Position.Line < 0 || params.Position.Line >= len(lines) {
		return writeResponse(w, request.ID, completionResult(), nil)
	}
	line := lines[params.Position.Line]
	idx := params.Position.Character
	if idx > len([]rune(line)) {
		idx = len([]rune(line))
	}
	prefix := strings.TrimSpace(string([]rune(line)[:idx]))
	if !strings.HasSuffix(prefix, ".") {
		return writeResponse(w, request.ID, completionResult(), nil)
	}
	receiver := strings.TrimSpace(strings.TrimSuffix(prefix, "."))
	start := len(receiver) - 1
	for start >= 0 && (isWordRune(rune(receiver[start])) || receiver[start] == '_') {
		start--
	}
	receiver = receiver[start+1:]
	members := append([]string{}, moduleMembers[receiver]...)
	if len(members) == 0 {
		p := parser.New(lexer.New(text))
		p.SetFilename("<lsp>")
		program := p.ParseProgram()
		for _, statement := range program.Statements {
			switch node := statement.(type) {
			case *ast.ClassStmt:
				if node.Name.Value == receiver {
					for _, method := range node.Methods {
						members = append(members, method.Name.Value)
					}
					for _, field := range node.Fields {
						members = append(members, field.Name.Value)
					}
				}
			case *ast.EnumStmt:
				if node.Name.Value == receiver {
					for _, member := range node.Members {
						members = append(members, member.Value)
					}
				}
			}
		}
	}
	sort.Strings(members)
	items := make([]completionItem, 0, len(members))
	for _, member := range members {
		items = append(items, completionItem{Label: member, Kind: 5, Detail: "anggota"})
	}
	return writeResponse(w, request.ID, map[string]any{"isIncomplete": false, "items": items}, nil)
}

func typeDiagnostics(text string, program *ast.Program) []diagnostic {
	known := map[string]bool{
		"Angka": true, "Bulat": true, "Teks": true, "Boolean": true, "Kosong": true,
		"Daftar": true, "Peta": true, "Fungsi": true, "Kelas": true, "Instans": true,
		"Modul": true, "Rentang": true, "Enum": true, "Antarmuka": true,
	}
	for _, name := range object.BuiltinErrorClassNames() {
		known[name] = true
	}
	for _, statement := range program.Statements {
		switch node := statement.(type) {
		case *ast.ClassStmt:
			known[node.Name.Value] = true
		case *ast.InterfaceStmt:
			known[node.Name.Value] = true
		case *ast.EnumStmt:
			known[node.Name.Value] = true
		}
	}
	var warnings []diagnostic
	check := func(node ast.Node, typeName string) {
		if typeName == "" || known[typeName] {
			return
		}
		line, col := node.Pos()
		line--
		col--
		if line < 0 {
			line = 0
		}
		if col < 0 {
			col = 0
		}
		warnings = append(warnings, diagnostic{
			Range:    textRange{Start: position{Line: line, Character: col}, End: position{Line: line, Character: col + utf16Length(typeName)}},
			Severity: 2,
			Source:   "idn",
			Message:  fmt.Sprintf("tipe anotasi '%s' tidak dikenal", typeName),
		})
	}
	var walkStmt func(ast.Statement)
	var walkExpr func(ast.Expression)
	walkStmt = func(statement ast.Statement) {
		if statement == nil {
			return
		}
		switch node := statement.(type) {
		case *ast.VarStmt:
			check(node.Name, node.TypeName)
			walkExpr(node.Value)
		case *ast.ConstStmt:
			check(node.Name, node.TypeName)
			walkExpr(node.Value)
		case *ast.FuncStmt:
			for _, param := range node.ParamSpecs {
				check(param.Name, param.TypeName)
			}
			check(node.Name, node.ReturnType)
			walkStmt(node.Body)
		case *ast.ClassStmt:
			for _, field := range node.Fields {
				check(field.Name, field.TypeName)
			}
			for _, method := range node.Methods {
				for _, param := range method.ParamSpecs {
					check(param.Name, param.TypeName)
				}
				check(method.Name, method.ReturnType)
				walkStmt(method.Body)
			}
		case *ast.InterfaceStmt:
			for _, method := range node.Methods {
				for _, param := range method.ParamSpecs {
					check(param.Name, param.TypeName)
				}
				check(method.Name, method.ReturnType)
			}
		case *ast.BlockStmt:
			for _, child := range node.Statements {
				walkStmt(child)
			}
		case *ast.IfStmt:
			walkExpr(node.Condition)
			walkStmt(node.Consequence)
			walkStmt(node.Alternative)
		case *ast.WhileStmt:
			walkExpr(node.Condition)
			walkStmt(node.Body)
		case *ast.ForStmt:
			walkExpr(node.Iterable)
			walkStmt(node.Body)
		case *ast.ReturnStmt:
			walkExpr(node.Value)
		case *ast.TryStmt:
			walkStmt(node.Body)
			for _, clause := range node.Catches {
				if clause.TypeName != "" {
					check(clause.Var, clause.TypeName)
				}
				walkStmt(clause.Body)
			}
			walkStmt(node.Finally)
		case *ast.SwitchStmt:
			walkExpr(node.Value)
			for i := range node.Clauses {
				for _, value := range node.Clauses[i].Values {
					walkExpr(value)
				}
				walkStmt(node.Clauses[i].Body)
			}
		case *ast.ThrowStmt:
			walkExpr(node.Value)
		case *ast.ExprStmt:
			walkExpr(node.Expression)
		}
	}
	walkExpr = func(expression ast.Expression) {
		if expression == nil {
			return
		}
		switch node := expression.(type) {
		case *ast.CallExpr:
			walkExpr(node.Function)
			for _, arg := range node.Args {
				walkExpr(arg)
			}
		case *ast.InfixExpr:
			walkExpr(node.Left)
			walkExpr(node.Right)
		case *ast.PrefixExpr:
			walkExpr(node.Right)
		case *ast.ArrayLit:
			for _, element := range node.Elements {
				walkExpr(element)
			}
		case *ast.MapLit:
			for _, pair := range node.Pairs {
				walkExpr(pair.Key)
				walkExpr(pair.Value)
			}
		case *ast.IndexExpr:
			walkExpr(node.Left)
			walkExpr(node.Index)
		case *ast.FieldExpr:
			walkExpr(node.Object)
		case *ast.NewExpr:
			walkExpr(node.Class)
			for _, arg := range node.Args {
				walkExpr(arg)
			}
		case *ast.FuncLit:
			for _, param := range node.ParamSpecs {
				check(param.Name, param.TypeName)
			}
			check(node, node.ReturnType)
			walkStmt(node.Body)
		case *ast.InterpString:
			for _, part := range node.Parts {
				walkExpr(part)
			}
		}
	}
	for _, statement := range program.Statements {
		walkStmt(statement)
	}
	return warnings
}
