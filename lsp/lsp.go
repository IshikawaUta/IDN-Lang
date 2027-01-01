package lsp

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"
	"unicode"

	"github.com/IshikawaUta/IDN-Lang/ast"
	"github.com/IshikawaUta/IDN-Lang/lexer"
	"github.com/IshikawaUta/IDN-Lang/parser"
	"github.com/IshikawaUta/IDN-Lang/version"
)

const maxMessageSize = 16 * 1024 * 1024

type rpcRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type position struct {
	Line      int `json:"line"`
	Character int `json:"character"`
}

type textRange struct {
	Start position `json:"start"`
	End   position `json:"end"`
}

type diagnostic struct {
	Range    textRange `json:"range"`
	Severity int       `json:"severity"`
	Source   string    `json:"source"`
	Message  string    `json:"message"`
}

type textDocumentIdentifier struct {
	URI string `json:"uri"`
}

type textDocumentItem struct {
	URI        string `json:"uri"`
	LanguageID string `json:"languageId"`
	Version    int    `json:"version"`
	Text       string `json:"text"`
}

type versionedTextDocumentIdentifier struct {
	URI     string `json:"uri"`
	Version int    `json:"version"`
}

type didOpenParams struct {
	TextDocument textDocumentItem `json:"textDocument"`
}

type contentChange struct {
	Range *textRange `json:"range,omitempty"`
	Text  string     `json:"text"`
}

type didChangeParams struct {
	TextDocument   versionedTextDocumentIdentifier `json:"textDocument"`
	ContentChanges []contentChange                 `json:"contentChanges"`
}

type didCloseParams struct {
	TextDocument textDocumentIdentifier `json:"textDocument"`
}

type didSaveParams struct {
	TextDocument textDocumentIdentifier `json:"textDocument"`
	Text         *string                `json:"text,omitempty"`
}

type hoverParams struct {
	TextDocument textDocumentIdentifier `json:"textDocument"`
	Position     position               `json:"position"`
}

type documentSymbolParams struct {
	TextDocument textDocumentIdentifier `json:"textDocument"`
}

type documentSymbol struct {
	Name           string           `json:"name"`
	Detail         string           `json:"detail,omitempty"`
	Kind           int              `json:"kind"`
	Range          textRange        `json:"range"`
	SelectionRange textRange        `json:"selectionRange"`
	Children       []documentSymbol `json:"children,omitempty"`
}

type completionItem struct {
	Label  string `json:"label"`
	Kind   int    `json:"kind"`
	Detail string `json:"detail,omitempty"`
}

// Server menyimpan dokumen yang dibuka klien dan melayani pesan JSON-RPC LSP.
type Server struct {
	documents map[string]string
	shutdown  bool
	exit      bool
}

func NewServer() *Server {
	return &Server{documents: make(map[string]string)}
}

// Serve menjalankan server LSP di atas aliran input dan output.
func Serve(r io.Reader, w io.Writer) error {
	return NewServer().Serve(r, w)
}

func (s *Server) Serve(r io.Reader, w io.Writer) error {
	reader := bufio.NewReader(r)
	for {
		payload, err := readMessage(reader)
		if err != nil {
			if errors.Is(err, io.EOF) {
				return nil
			}
			return err
		}
		var request rpcRequest
		if unmarshalErr := json.Unmarshal(payload, &request); unmarshalErr != nil {
			if writeErr := writeResponse(w, nil, nil, &rpcError{Code: -32700, Message: "JSON tidak valid"}); writeErr != nil {
				return writeErr
			}
			continue
		}
		if handleErr := s.handle(&request, w); handleErr != nil {
			return handleErr
		}
		if s.exit {
			return nil
		}
	}
}

func (s *Server) handle(request *rpcRequest, w io.Writer) error {
	if s.shutdown && request.Method != "exit" {
		if len(request.ID) > 0 {
			return writeResponse(w, request.ID, nil, &rpcError{Code: -32600, Message: "server sedang shutdown"})
		}
		return nil
	}
	switch request.Method {
	case "initialize":
		result := map[string]any{
			"capabilities": map[string]any{
				"textDocumentSync":       2,
				"hoverProvider":          true,
				"definitionProvider":     true,
				"renameProvider":         true,
				"completionProvider":     map[string]any{"triggerCharacters": []string{".", ":"}},
				"documentSymbolProvider": true,
			},
			"serverInfo": map[string]any{
				"name":    "idn-lsp",
				"version": version.Version,
			},
		}
		return writeResponse(w, request.ID, result, nil)
	case "initialized", "$/cancelRequest":
		return nil
	case "shutdown":
		s.shutdown = true
		return writeResponse(w, request.ID, nil, nil)
	case "exit":
		s.exit = true
		return nil
	case "textDocument/didOpen":
		var params didOpenParams
		if err := json.Unmarshal(request.Params, &params); err != nil {
			return nil
		}
		s.documents[params.TextDocument.URI] = params.TextDocument.Text
		return s.publishDiagnostics(w, params.TextDocument.URI)
	case "textDocument/didChange":
		var params didChangeParams
		if err := json.Unmarshal(request.Params, &params); err != nil {
			return nil
		}
		uri := params.TextDocument.URI
		text := s.documents[uri]
		for _, change := range params.ContentChanges {
			if change.Range == nil {
				text = change.Text
				continue
			}
			start := offsetAt(text, change.Range.Start)
			end := offsetAt(text, change.Range.End)
			if end < start {
				end = start
			}
			text = text[:start] + change.Text + text[end:]
		}
		s.documents[uri] = text
		return s.publishDiagnostics(w, uri)
	case "textDocument/didClose":
		var params didCloseParams
		if err := json.Unmarshal(request.Params, &params); err == nil {
			delete(s.documents, params.TextDocument.URI)
			return s.publishDiagnostics(w, params.TextDocument.URI)
		}
		return nil
	case "textDocument/didSave":
		var params didSaveParams
		if err := json.Unmarshal(request.Params, &params); err != nil {
			return nil
		}
		if params.Text != nil {
			s.documents[params.TextDocument.URI] = *params.Text
		}
		return s.publishDiagnostics(w, params.TextDocument.URI)
	case "textDocument/hover":
		return s.handleHover(request, w)
	case "textDocument/definition":
		return s.handleDefinition(request, w)
	case "textDocument/rename":
		return s.handleRename(request, w)
	case "textDocument/completion":
		return s.handleCompletion(request, w)
	case "textDocument/documentSymbol":
		var params documentSymbolParams
		if err := json.Unmarshal(request.Params, &params); err != nil {
			return writeResponse(w, request.ID, nil, nil)
		}
		return writeResponse(w, request.ID, documentSymbols(s.documents[params.TextDocument.URI]), nil)
	default:
		if len(request.ID) > 0 {
			return writeResponse(w, request.ID, nil, &rpcError{Code: -32601, Message: "metode tidak dikenal: " + request.Method})
		}
		return nil
	}
}

func (s *Server) publishDiagnostics(w io.Writer, uri string) error {
	text := s.documents[uri]
	diagnostics := diagnosticsFor(text)
	params := map[string]any{
		"uri":         uri,
		"diagnostics": diagnostics,
	}
	return writeNotification(w, "textDocument/publishDiagnostics", params)
}

func diagnosticsFor(text string) []diagnostic {
	p := parser.New(lexer.New(text))
	p.SetFilename("<lsp>")
	program := p.ParseProgram()
	errs := p.Errors()
	diagnostics := make([]diagnostic, 0, len(errs))
	for _, syntaxErr := range errs {
		line := syntaxErr.Line - 1
		if line < 0 {
			line = 0
		}
		col := syntaxErr.Col - 1
		if col < 0 {
			col = 0
		}
		diagnostics = append(diagnostics, diagnostic{
			Range: textRange{
				Start: position{Line: line, Character: col},
				End:   position{Line: line, Character: col + 1},
			},
			Severity: 1,
			Source:   "idn",
			Message:  syntaxErr.Message,
		})
	}
	if len(errs) == 0 {
		diagnostics = append(diagnostics, typeDiagnostics(text, program)...)
	}
	return diagnostics
}

func (s *Server) handleHover(request *rpcRequest, w io.Writer) error {
	var params hoverParams
	if err := json.Unmarshal(request.Params, &params); err != nil {
		return writeResponse(w, request.ID, nil, nil)
	}
	text := s.documents[params.TextDocument.URI]
	word := wordAt(text, params.Position)
	if word == "" {
		return writeResponse(w, request.ID, nil, nil)
	}
	info, ok := documentation(word)
	if !ok {
		return writeResponse(w, request.ID, nil, nil)
	}
	result := map[string]any{
		"contents": map[string]any{
			"kind":  "markdown",
			"value": info,
		},
	}
	return writeResponse(w, request.ID, result, nil)
}

func offsetAt(text string, pos position) int {
	if pos.Line < 0 {
		return 0
	}
	offset := 0
	for line := 0; line < pos.Line; line++ {
		next := strings.IndexByte(text[offset:], '\n')
		if next < 0 {
			return len(text)
		}
		offset += next + 1
	}
	lineEnd := len(text)
	if next := strings.IndexByte(text[offset:], '\n'); next >= 0 {
		lineEnd = offset + next
	}
	if lineEnd > offset && text[lineEnd-1] == '\r' {
		lineEnd--
	}
	if pos.Character <= 0 {
		return offset
	}
	units := 0
	for i, r := range text[offset:lineEnd] {
		if units >= pos.Character {
			return offset + i
		}
		width := 1
		if r > 0xFFFF {
			width = 2
		}
		if units+width > pos.Character {
			return offset + i
		}
		units += width
	}
	return lineEnd
}

func utf16Length(text string) int {
	length := 0
	for _, r := range text {
		if r > 0xFFFF {
			length += 2
			continue
		}
		length++
	}
	return length
}

func symbolRange(text string, lineIndex, colIndex int, name string) (rangeValue, selection textRange) {
	if lineIndex < 0 {
		lineIndex = 0
	}
	lines := strings.Split(text, "\n")
	lineText := ""
	if lineIndex < len(lines) {
		lineText = strings.TrimSuffix(lines[lineIndex], "\r")
	}
	lineLength := utf16Length(lineText)
	if colIndex < 0 {
		colIndex = 0
	}
	if colIndex > lineLength {
		colIndex = lineLength
	}
	start := position{Line: lineIndex, Character: colIndex}
	end := position{Line: lineIndex, Character: lineLength}
	selectionEnd := colIndex + utf16Length(name)
	if selectionEnd > lineLength {
		selectionEnd = lineLength
	}
	selection = textRange{
		Start: start,
		End:   position{Line: lineIndex, Character: selectionEnd},
	}
	if end.Character < selection.End.Character {
		end.Character = selection.End.Character
	}
	rangeValue = textRange{Start: start, End: end}
	return rangeValue, selection
}

func documentSymbols(text string) []documentSymbol {
	p := parser.New(lexer.New(text))
	p.SetFilename("<lsp>")
	program := p.ParseProgram()
	symbols := make([]documentSymbol, 0)
	add := func(nameNode *ast.Identifier, kind int, detail string) {
		if nameNode == nil {
			return
		}
		line, col := nameNode.Pos()
		symbolRangeValue, selectionRange := symbolRange(text, line-1, col-1, nameNode.Value)
		symbols = append(symbols, documentSymbol{
			Name:           nameNode.Value,
			Detail:         detail,
			Kind:           kind,
			Range:          symbolRangeValue,
			SelectionRange: selectionRange,
		})
	}
	for _, statement := range program.Statements {
		switch node := statement.(type) {
		case *ast.FuncStmt:
			add(node.Name, 12, "fungsi")
		case *ast.ClassStmt:
			line, col := node.Name.Pos()
			classRange, selectionRange := symbolRange(text, line-1, col-1, node.Name.Value)
			children := make([]documentSymbol, 0, len(node.Methods))
			for _, method := range node.Methods {
				if method.Name == nil {
					continue
				}
				methodLine, methodCol := method.Name.Pos()
				methodRange, methodSelection := symbolRange(text, methodLine-1, methodCol-1, method.Name.Value)
				children = append(children, documentSymbol{
					Name:           method.Name.Value,
					Detail:         "metode",
					Kind:           6,
					Range:          methodRange,
					SelectionRange: methodSelection,
				})
			}
			classSymbol := documentSymbol{
				Name:           node.Name.Value,
				Detail:         "kelas",
				Kind:           5,
				Range:          classRange,
				SelectionRange: selectionRange,
			}
			if len(children) > 0 {
				classSymbol.Children = children
			}
			symbols = append(symbols, classSymbol)
		case *ast.VarStmt:
			add(node.Name, 13, "variabel") //nolint:misspell // istilah bahasa Indonesia
		case *ast.ConstStmt:
			add(node.Name, 14, "konstanta")
		case *ast.InterfaceStmt:
			add(node.Name, 11, "antarmuka")
		case *ast.EnumStmt:
			add(node.Name, 10, "enum")
		case *ast.DestructureStmt:
			kind := 13
			detail := "variabel" //nolint:misspell // istilah bahasa Indonesia
			if node.Const {
				kind = 14
				detail = "konstanta"
			}
			addPatternSymbols(node.Pattern, kind, detail, add)
		}
	}
	return symbols
}

func addPatternSymbols(pattern ast.DestructurePattern, kind int, detail string, add func(*ast.Identifier, int, string)) {
	switch p := pattern.(type) {
	case *ast.ListPattern:
		for _, name := range p.Names {
			add(name, kind, detail)
		}
		if p.Rest != nil {
			add(p.Rest, kind, detail)
		}
	case *ast.MapPattern:
		for _, name := range p.Names {
			add(name, kind, detail)
		}
	}
}

func wordAt(text string, pos position) string {
	lines := strings.Split(text, "\n")
	if pos.Line < 0 || pos.Line >= len(lines) {
		return ""
	}
	runes := []rune(lines[pos.Line])
	if len(runes) == 0 {
		return ""
	}
	index := pos.Character
	if index < 0 {
		index = 0
	}
	if index >= len(runes) {
		index = len(runes) - 1
	}
	if !isWordRune(runes[index]) {
		if index > 0 && isWordRune(runes[index-1]) {
			index--
		} else {
			return ""
		}
	}
	start := index
	for start > 0 && isWordRune(runes[start-1]) {
		start--
	}
	end := index + 1
	for end < len(runes) && isWordRune(runes[end]) {
		end++
	}
	return string(runes[start:end])
}

func isWordRune(r rune) bool {
	return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.IsMark(r)
}

func completionResult() map[string]any {
	seen := make(map[string]bool)
	labels := make([]string, 0, 64)
	add := func(word string) {
		if !seen[word] {
			seen[word] = true
			labels = append(labels, word)
		}
	}
	for word := range keywordDocumentation {
		add(word)
	}
	for word := range builtinDocumentation {
		add(word)
	}
	for _, module := range []string{"matematika", "waktu", "berkas", "refleksi", "json", "sistem", "path", "regex", "http", "uji", "kripto"} {
		add(module)
	}
	sort.Strings(labels)
	items := make([]completionItem, 0, len(labels))
	for _, label := range labels {
		kind := 14
		detail := "kata kunci IDN"
		if desc, ok := builtinDocumentation[label]; ok {
			kind = 3
			detail = desc
		} else if _, ok := keywordDocumentation[label]; !ok {
			kind = 9
			detail = "modul bawaan"
		}
		items = append(items, completionItem{Label: label, Kind: kind, Detail: detail})
	}
	return map[string]any{
		"isIncomplete": false,
		"items":        items,
	}
}

func documentation(word string) (string, bool) {
	if desc, ok := keywordDocumentation[word]; ok {
		return "**kata kunci** `" + word + "` — " + desc, true
	}
	if desc, ok := builtinDocumentation[word]; ok {
		return "**bawaan** `" + word + "` — " + desc, true
	}
	return "", false
}

var keywordDocumentation = map[string]string{
	"var":        "deklarasi variabel", //nolint:misspell // istilah bahasa Indonesia
	"tetap":      "deklarasi konstanta",
	"fungsi":     "deklarasi fungsi atau metode",
	"kembalikan": "mengembalikan nilai dari fungsi",
	"jika":       "percabangan kondisi",
	"lainnya":    "cabang alternatif",
	"selama":     "perulangan kondisi",
	"untuk":      "perulangan koleksi",
	"dalam":      "memisahkan variabel dan koleksi pada untuk", //nolint:misspell // istilah bahasa Indonesia
	"berhenti":   "menghentikan perulangan",
	"lanjutkan":  "melanjutkan iterasi berikutnya",
	"kelas":      "deklarasi kelas",
	"induk":      "kelas induk atau pemanggilan metode induk",
	"campur":     "mencampurkan metode dari kelas mixin",
	"baru":       "membuat instans kelas",
	"diri":       "referensi instans saat ini",
	"coba":       "blok penanganan error",
	"tangkap":    "menangkap error",
	"akhirnya":   "blok yang selalu dijalankan setelah coba atau tangkap",
	"pilih":      "percabangan berdasarkan nilai",
	"kasus":      "cabang nilai pada pilih",
	"antarmuka":  "deklarasi antarmuka struktural",
	"enum":       "deklarasi tipe enum",
	"statis":     "modifier anggota statis kelas",
	"privat":     "modifier anggota privat kelas",
	"Angka":      "tipe angka",
	"Teks":       "tipe teks",
	"Boolean":    "tipe boolean",
	"Kosong":     "tipe kosong",
	"Daftar":     "tipe daftar",
	"Peta":       "tipe peta",
	"Fungsi":     "tipe fungsi",
	"Kelas":      "tipe kelas",
	"Instans":    "tipe instans",
	"Modul":      "tipe modul",
	"Rentang":    "tipe rentang",
	"Enum":       "tipe enum",
	"Antarmuka":  "tipe antarmuka",
	"lempar":     "melempar nilai error",
	"impor":      "mengimpor modul",
	"benar":      "literal boolean benar",
	"salah":      "literal boolean salah",
	"kosong":     "nilai kosong",
}

var builtinDocumentation = map[string]string{
	"cetak":           "mencetak nilai ke output",
	"masukan":         "membaca satu baris input",
	"panjang":         "menghitung panjang teks, daftar, atau peta",
	"tipe":            "mengembalikan nama tipe nilai",
	"ke_teks":         "mengubah nilai menjadi teks",
	"ke_angka":        "mengubah nilai menjadi angka",
	"ke_boolean":      "mengubah nilai menjadi boolean",
	"tambah":          "menambahkan elemen ke daftar",
	"hapus":           "menghapus elemen daftar",
	"sisip":           "menyisipkan elemen ke daftar",
	"urutkan":         "mengurutkan daftar",
	"balik":           "membalik urutan daftar",
	"petakan":         "memetakan fungsi ke setiap elemen daftar",
	"saring":          "menyaring elemen daftar",
	"pisah":           "memecah teks dengan pemisah",
	"gabung":          "menggabungkan daftar teks",
	"potong":          "mengambil potongan teks",
	"besar":           "mengubah teks menjadi huruf besar",
	"kecil":           "mengubah teks menjadi huruf kecil",
	"ganti":           "mengganti semua kemunculan teks",
	"cari":            "mencari indeks karakter teks",
	"kunci":           "mengambil kunci peta",
	"nilai":           "mengambil nilai peta",
	"punya":           "memeriksa keberadaan kunci peta",
	"rentang":         "membuat nilai rentang angka lazy",
	"urai":            "mengurai teks JSON menjadi nilai IDN",
	"susun":           "menyusun nilai IDN menjadi teks JSON",
	"argumen":         "daftar argumen program",
	"lingkungan":      "membaca variabel lingkungan",  //nolint:misspell // istilah bahasa Indonesia
	"atur_lingkungan": "mengatur variabel lingkungan", //nolint:misspell // istilah bahasa Indonesia
	"keluar":          "menghentikan program dengan kode keluar",
	"nama":            "nama berkas terakhir pada path",
	"direktori":       "direktori induk path atau daftar entri direktori",
	"ekstensi":        "ekstensi berkas pada path",
	"absolut":         "path absolut",
	"baris":           "daftar baris berkas",
	"cocok":           "memeriksa kecocokan pola regex",
	"get":             "permintaan HTTP GET",
	"post":            "permintaan HTTP POST",
	"server":          "server HTTP sederhana",
	"sama":            "asersi kesamaan nilai",
	"tidak_sama":      "asersi ketidaksamaan nilai",
	"gagal":           "asersi yang selalu gagal",
	"sha256":          "hash SHA-256 dalam hex",
	"sha512":          "hash SHA-512 dalam hex",
	"acak":            "byte acak aman dalam hex",
	"acak_angka":      "angka acak aman dalam rentang",
}

func readMessage(r *bufio.Reader) ([]byte, error) {
	contentLength := -1
	sawHeader := false
	for {
		line, err := r.ReadString('\n')
		if err != nil {
			if errors.Is(err, io.EOF) && line == "" && !sawHeader {
				return nil, io.EOF
			}
			return nil, err
		}
		line = strings.TrimSuffix(line, "\n")
		line = strings.TrimSuffix(line, "\r")
		if line == "" {
			break
		}
		sawHeader = true
		key, value, ok := strings.Cut(line, ":")
		if !ok {
			return nil, fmt.Errorf("header LSP tidak valid: %q", line)
		}
		if strings.EqualFold(strings.TrimSpace(key), "Content-Length") {
			length, convErr := strconv.Atoi(strings.TrimSpace(value))
			if convErr != nil || length < 0 {
				return nil, fmt.Errorf("Content-Length tidak valid: %q", value)
			}
			contentLength = length
		}
	}
	if contentLength < 0 {
		return nil, errors.New("header Content-Length tidak ditemukan")
	}
	if contentLength > maxMessageSize {
		return nil, errors.New("pesan LSP terlalu besar")
	}
	payload := make([]byte, contentLength)
	if _, err := io.ReadFull(r, payload); err != nil {
		return nil, err
	}
	return payload, nil
}

func writeNotification(w io.Writer, method string, params any) error {
	payload, err := json.Marshal(map[string]any{
		"jsonrpc": "2.0",
		"method":  method,
		"params":  params,
	})
	if err != nil {
		return err
	}
	return writeRawMessage(w, payload)
}

func writeResponse(w io.Writer, id json.RawMessage, result any, responseErr *rpcError) error {
	var idValue any
	if len(id) > 0 {
		idValue = id
	}
	response := map[string]any{
		"jsonrpc": "2.0",
		"id":      idValue,
	}
	if responseErr != nil {
		response["error"] = responseErr
	} else {
		response["result"] = result
	}
	payload, err := json.Marshal(response)
	if err != nil {
		return err
	}
	return writeRawMessage(w, payload)
}

func writeRawMessage(w io.Writer, payload []byte) error {
	if _, err := fmt.Fprintf(w, "Content-Length: %d\r\n\r\n", len(payload)); err != nil {
		return err
	}
	_, err := w.Write(payload)
	return err
}
