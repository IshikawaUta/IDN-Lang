package parser

import (
	"strconv"
	"strings"
	"testing"

	"github.com/IshikawaUta/IDN-Lang/ast"
	"github.com/IshikawaUta/IDN-Lang/lexer"
)

func mustParse(t *testing.T, src string) *ast.Program {
	t.Helper()
	p := New(lexer.New(src))
	p.SetFilename("main.idn")
	program := p.ParseProgram()
	if errs := p.Errors(); len(errs) > 0 {
		t.Fatalf("unexpected parse error for %q: %s", src, errs[0].Error())
	}
	return program
}

func parseError(t *testing.T, src string) string {
	t.Helper()
	p := New(lexer.New(src))
	p.SetFilename("main.idn")
	p.ParseProgram()
	errs := p.Errors()
	if len(errs) == 0 {
		t.Fatalf("expected parse error for %q, got none", src)
	}
	return errs[0].Error()
}

func exprString(e ast.Expression) string {
	switch n := e.(type) {
	case *ast.Identifier:
		return n.Value
	case *ast.NumberLit:
		return strconv.FormatFloat(n.Value, 'f', -1, 64)
	case *ast.StringLit:
		return strconv.Quote(n.Value)
	case *ast.BoolLit:
		if n.Value {
			return "benar"
		}
		return "salah"
	case *ast.NilLit:
		return "kosong"
	case *ast.ArrayLit:
		parts := make([]string, len(n.Elements))
		for i, e := range n.Elements {
			parts[i] = exprString(e)
		}
		return "[" + strings.Join(parts, ", ") + "]"
	case *ast.MapLit:
		parts := make([]string, len(n.Pairs))
		for i, pair := range n.Pairs {
			parts[i] = exprString(pair.Key) + ": " + exprString(pair.Value)
		}
		return "{" + strings.Join(parts, ", ") + "}"
	case *ast.PrefixExpr:
		return "(" + n.Operator + exprString(n.Right) + ")"
	case *ast.InfixExpr:
		return "(" + exprString(n.Left) + " " + n.Operator + " " + exprString(n.Right) + ")"
	case *ast.CallExpr:
		parts := make([]string, len(n.Args))
		for i, arg := range n.Args {
			parts[i] = exprString(arg)
		}
		return exprString(n.Function) + "(" + strings.Join(parts, ", ") + ")"
	case *ast.IndexExpr:
		return exprString(n.Left) + "[" + exprString(n.Index) + "]"
	case *ast.FieldExpr:
		return exprString(n.Object) + "." + n.Field
	case *ast.NewExpr:
		parts := make([]string, len(n.Args))
		for i, arg := range n.Args {
			parts[i] = exprString(arg)
		}
		return "baru " + exprString(n.Class) + "(" + strings.Join(parts, ", ") + ")"
	case *ast.FuncLit:
		parts := make([]string, len(n.Params))
		for i, param := range n.Params {
			parts[i] = param.Value
		}
		return "fungsi(" + strings.Join(parts, ", ") + ")"
	case *ast.SelfExpr:
		return "diri"
	case *ast.SuperExpr:
		return "induk"
	default:
		return "<unknown>"
	}
}

func TestParseVarAndConst(t *testing.T) {
	program := mustParse(t, "var x = 1\ntetap y = \"a\"")
	if len(program.Statements) != 2 {
		t.Fatalf("got %d statements, want 2", len(program.Statements))
	}
	varStmt, ok := program.Statements[0].(*ast.VarStmt)
	if !ok || varStmt.Name.Value != "x" || exprString(varStmt.Value) != "1" {
		t.Fatalf("unexpected var statement: %#v", program.Statements[0])
	}
	constStmt, ok := program.Statements[1].(*ast.ConstStmt)
	if !ok || constStmt.Name.Value != "y" || exprString(constStmt.Value) != `"a"` {
		t.Fatalf("unexpected const statement: %#v", program.Statements[1])
	}
}

func TestParseAssignmentTargets(t *testing.T) {
	sources := []string{"x = 1", "diri.a = 2", "d[0] = 3"}
	for _, src := range sources {
		t.Run(src, func(t *testing.T) {
			program := mustParse(t, src)
			if len(program.Statements) != 1 {
				t.Fatalf("got %d statements, want 1", len(program.Statements))
			}
			stmt, ok := program.Statements[0].(*ast.AssignStmt)
			if !ok {
				t.Fatalf("got %T, want *ast.AssignStmt", program.Statements[0])
			}
			if stmt.Value == nil {
				t.Fatal("assignment value nil")
			}
		})
	}
}

func TestParseArraysAndMaps(t *testing.T) {
	program := mustParse(t, "var a = [1, 2, \"tiga\",]\nvar p = {\"a\": 1, 2: benar, salah: [3],}")
	if len(program.Statements) != 2 {
		t.Fatalf("got %d statements, want 2", len(program.Statements))
	}
	varStmt := program.Statements[0].(*ast.VarStmt)
	array, ok := varStmt.Value.(*ast.ArrayLit)
	if !ok || len(array.Elements) != 3 {
		t.Fatalf("unexpected array: %#v", varStmt.Value)
	}
	mapStmt := program.Statements[1].(*ast.VarStmt)
	m, ok := mapStmt.Value.(*ast.MapLit)
	if !ok || len(m.Pairs) != 3 {
		t.Fatalf("unexpected map: %#v", mapStmt.Value)
	}
	if exprString(m.Pairs[2].Value) != "[3]" {
		t.Fatalf("unexpected nested array: %s", exprString(m.Pairs[2].Value))
	}
}

func TestParseEmptyMap(t *testing.T) {
	program := mustParse(t, "var p = {}")
	m, ok := program.Statements[0].(*ast.VarStmt).Value.(*ast.MapLit)
	if !ok || len(m.Pairs) != 0 {
		t.Fatalf("unexpected map: %#v", program.Statements[0])
	}
}

func TestParseBlockAtStatementStart(t *testing.T) {
	program := mustParse(t, "{ var x = 1 }")
	if len(program.Statements) != 1 {
		t.Fatalf("got %d statements, want 1", len(program.Statements))
	}
	if _, ok := program.Statements[0].(*ast.BlockStmt); !ok {
		t.Fatalf("got %T, want *ast.BlockStmt", program.Statements[0])
	}
}

func TestParseIfElseIfElse(t *testing.T) {
	program := mustParse(t, "jika x > 0 { cetak(1) } lainnya jika x == 0 { cetak(0) } lainnya { cetak(-1) }")
	ifStmt, ok := program.Statements[0].(*ast.IfStmt)
	if !ok {
		t.Fatalf("got %T, want *ast.IfStmt", program.Statements[0])
	}
	altIf, ok := ifStmt.Alternative.(*ast.IfStmt)
	if !ok {
		t.Fatalf("alternative got %T, want *ast.IfStmt", ifStmt.Alternative)
	}
	if _, ok := altIf.Alternative.(*ast.BlockStmt); !ok {
		t.Fatalf("final alternative got %T, want *ast.BlockStmt", altIf.Alternative)
	}
}

func TestParseWhileAndLoopControl(t *testing.T) {
	program := mustParse(t, "selama x < 3 { x = x + 1; lanjutkan; berhenti }")
	whileStmt, ok := program.Statements[0].(*ast.WhileStmt)
	if !ok || len(whileStmt.Body.Statements) != 3 {
		t.Fatalf("unexpected while: %#v", program.Statements[0])
	}
	if _, ok := whileStmt.Body.Statements[1].(*ast.ContinueStmt); !ok {
		t.Fatalf("statement 1 got %T", whileStmt.Body.Statements[1])
	}
	if _, ok := whileStmt.Body.Statements[2].(*ast.BreakStmt); !ok {
		t.Fatalf("statement 2 got %T", whileStmt.Body.Statements[2])
	}
}

func TestParseFor(t *testing.T) {
	program := mustParse(t, "untuk item dalam koleksi { cetak(item) }")
	forStmt, ok := program.Statements[0].(*ast.ForStmt)
	if !ok || forStmt.Variable.Value != "item" || exprString(forStmt.Iterable) != "koleksi" {
		t.Fatalf("unexpected for: %#v", program.Statements[0])
	}
}

func TestParseFunctions(t *testing.T) {
	program := mustParse(t, "fungsi tambah(a, b) { kembalikan a + b }\nvar f = fungsi(x) { kembalikan x * 2 }")
	fn, ok := program.Statements[0].(*ast.FuncStmt)
	if !ok || fn.Name.Value != "tambah" || len(fn.Params) != 2 {
		t.Fatalf("unexpected function: %#v", program.Statements[0])
	}
	ret, ok := fn.Body.Statements[0].(*ast.ReturnStmt)
	if !ok || exprString(ret.Value) != "(a + b)" {
		t.Fatalf("unexpected return: %#v", fn.Body.Statements[0])
	}
	lit := program.Statements[1].(*ast.VarStmt).Value.(*ast.FuncLit)
	if len(lit.Params) != 1 || lit.Params[0].Value != "x" {
		t.Fatalf("unexpected function literal: %#v", lit)
	}
}

func TestParseNestedFunction(t *testing.T) {
	program := mustParse(t, "fungsi luar() { fungsi batin() { kembalikan 1 }; kembalikan batin() }")
	if len(program.Statements) != 1 {
		t.Fatalf("got %d statements, want 1", len(program.Statements))
	}
}

func TestParseBareReturn(t *testing.T) {
	for _, src := range []string{"fungsi f() { kembalikan }", "fungsi f() { kembalikan; }"} {
		t.Run(src, func(t *testing.T) {
			program := mustParse(t, src)
			body := program.Statements[0].(*ast.FuncStmt).Body
			ret := body.Statements[0].(*ast.ReturnStmt)
			if ret.Value != nil {
				t.Fatalf("expected bare return, got %#v", ret.Value)
			}
		})
	}
}

func TestParseReturnValue(t *testing.T) {
	program := mustParse(t, "fungsi f() { kembalikan 42 }")
	ret := program.Statements[0].(*ast.FuncStmt).Body.Statements[0].(*ast.ReturnStmt)
	if exprString(ret.Value) != "42" {
		t.Fatalf("unexpected return value: %s", exprString(ret.Value))
	}
}

func TestParseClass(t *testing.T) {
	program := mustParse(t, "kelas Titik { fungsi init(x, y) { diri.x = x; diri.y = y } fungsi jarak() { kembalikan 0 } }")
	class := program.Statements[0].(*ast.ClassStmt)
	if class.Name.Value != "Titik" || class.Parent != nil || len(class.Methods) != 2 {
		t.Fatalf("unexpected class: %#v", class)
	}
	if class.Methods[0].Name.Value != "init" || class.Methods[1].Name.Value != "jarak" {
		t.Fatalf("unexpected methods: %s, %s", class.Methods[0].Name.Value, class.Methods[1].Name.Value)
	}
}

func TestParseInheritanceAndSuper(t *testing.T) {
	program := mustParse(t, "kelas Anak induk Induk { fungsi init() { induk.init() } }")
	class := program.Statements[0].(*ast.ClassStmt)
	if class.Parent == nil || class.Parent.Value != "Induk" {
		t.Fatalf("unexpected parent: %#v", class.Parent)
	}
	call, ok := class.Methods[0].Body.Statements[0].(*ast.ExprStmt).Expression.(*ast.CallExpr)
	if !ok {
		t.Fatalf("unexpected super call: %#v", class.Methods[0].Body.Statements[0])
	}
	if exprString(call) != "induk.init()" {
		t.Fatalf("unexpected super call string: %s", exprString(call))
	}
}

func TestParseClassMixins(t *testing.T) {
	program := mustParse(t, "kelas Orang campur Sapa, Penghitung { fungsi sapa() { kembalikan \"hai\" } }")
	class, ok := program.Statements[0].(*ast.ClassStmt)
	if !ok {
		t.Fatalf("got %T, want *ast.ClassStmt", program.Statements[0])
	}
	if len(class.Mixins) != 2 || class.Mixins[0].Value != "Sapa" || class.Mixins[1].Value != "Penghitung" {
		t.Fatalf("unexpected mixins: %#v", class.Mixins)
	}
}

func TestParseNewAndSelf(t *testing.T) {
	program := mustParse(t, "var t = baru Titik(1, 2)\nkelas A { fungsi f() { kembalikan diri } }")
	if got := exprString(program.Statements[0].(*ast.VarStmt).Value); got != "baru Titik(1, 2)" {
		t.Fatalf("unexpected new expr: %s", got)
	}
	ret := program.Statements[1].(*ast.ClassStmt).Methods[0].Body.Statements[0].(*ast.ReturnStmt)
	if exprString(ret.Value) != "diri" {
		t.Fatalf("unexpected self expr: %s", exprString(ret.Value))
	}
}

func TestParseTryCatchThrow(t *testing.T) {
	program := mustParse(t, "coba { lempar \"x\" } tangkap (e) { cetak(e) }")
	tryStmt, ok := program.Statements[0].(*ast.TryStmt)
	if !ok || tryStmt.CatchVar.Value != "e" {
		t.Fatalf("unexpected try: %#v", program.Statements[0])
	}
	throw := tryStmt.Body.Statements[0].(*ast.ThrowStmt)
	if exprString(throw.Value) != `"x"` {
		t.Fatalf("unexpected throw value: %s", exprString(throw.Value))
	}
}

func TestParseImports(t *testing.T) {
	program := mustParse(t, "impor \"matematika\"\nimpor \"./bantu\"")
	if len(program.Statements) != 2 {
		t.Fatalf("got %d statements, want 2", len(program.Statements))
	}
	for i, want := range []string{"matematika", "./bantu"} {
		imp, ok := program.Statements[i].(*ast.ImportStmt)
		if !ok || imp.Path != want {
			t.Fatalf("import %d: got %#v, want path %q", i, program.Statements[i], want)
		}
	}
}

func TestOperatorPrecedence(t *testing.T) {
	cases := map[string]string{
		"1 + 2 * 3":               "(1 + (2 * 3))",
		"1 * 2 + 3":               "((1 * 2) + 3)",
		"1 - 2 - 3":               "((1 - 2) - 3)",
		"1 < 2 == benar":          "((1 < 2) == benar)",
		"benar || salah && salah": "(benar || (salah && salah))",
		"!benar == salah":         "((!benar) == salah)",
		"-1 + 2":                  "((-1) + 2)",
		"a.b[0].c(1, 2)":          "a.b[0].c(1, 2)",
		"a(b)(c)":                 "a(b)(c)",
		"5.5 % 2 <= 3 && benar":   "(((5.5 % 2) <= 3) && benar)",
		"[\"x\", 2][0] == \"x\"":  "([\"x\", 2][0] == \"x\")",
		"{\"a\": 1}[\"a\"] + 2":   "({\"a\": 1}[\"a\"] + 2)",
	}
	for src, want := range cases {
		t.Run(src, func(t *testing.T) {
			program := mustParse(t, "var x = "+src)
			got := exprString(program.Statements[0].(*ast.VarStmt).Value)
			if got != want {
				t.Fatalf("got %s, want %s", got, want)
			}
		})
	}
}

func TestNewlineContinuation(t *testing.T) {
	program := mustParse(t, "var x = 1\n+ 2")
	if got := exprString(program.Statements[0].(*ast.VarStmt).Value); got != "(1 + 2)" {
		t.Fatalf("got %s, want (1 + 2)", got)
	}
}

func TestNewlineCallAndIndexDoNotContinue(t *testing.T) {
	for _, src := range []string{"a\n(1)", "a\n[1]"} {
		t.Run(src, func(t *testing.T) {
			program := mustParse(t, src)
			if len(program.Statements) != 2 {
				t.Fatalf("got %d statements, want 2: %#v", len(program.Statements), program.Statements)
			}
		})
	}
}

func TestSemicolonAndComments(t *testing.T) {
	program := mustParse(t, "# komentar\nvar x = 1; var y = 2; // akhir\ncetak(x, y)")
	if len(program.Statements) != 3 {
		t.Fatalf("got %d statements, want 3", len(program.Statements))
	}
}

func TestParseMapLiteralInExpression(t *testing.T) {
	program := mustParse(t, "var p = {\"a\": {\"b\": 1}}")
	if got := exprString(program.Statements[0].(*ast.VarStmt).Value); got != `{"a": {"b": 1}}` {
		t.Fatalf("unexpected map: %s", got)
	}
}

func TestSyntaxErrorFormat(t *testing.T) {
	err := parseError(t, "fungsi f(a { }")
	want := "Kesalahan Sintaks pada main.idn baris 1, kolom 12:\n  diharapkan ')' tetapi menemukan '{'"
	if err != want {
		t.Fatalf("got:\n%s\nwant:\n%s", err, want)
	}
}

func TestParseDepthLimit(t *testing.T) {
	src := strings.Repeat("(", MaxParseDepth+10) + "1" + strings.Repeat(")", MaxParseDepth+10)
	err := parseError(t, src)
	if !strings.Contains(err, "kedalaman parsing melebihi batas") {
		t.Fatalf("got:\n%s", err)
	}
}

func TestSyntaxErrors(t *testing.T) {
	cases := []struct {
		name string
		src  string
		want string
	}{
		{"missing var name", "var = 1", "diharapkan nama variabel"}, //nolint:misspell // istilah bahasa Indonesia
		{"missing const name", "tetap = 1", "diharapkan nama konstanta"},
		{"missing initializer", "var x", "diharapkan '=' tetapi menemukan akhir berkas"},
		{"missing value", "x =", "diharapkan ekspresi"},
		{"missing rparen", "(1 + 2", "diharapkan ')' tetapi menemukan akhir berkas"},
		{"missing rbracket", "var a = [1, 2", "diharapkan ',' atau ']' tetapi menemukan akhir berkas"},
		{"missing colon", "var p = {\"a\" 1}", "diharapkan ':' tetapi menemukan '1'"},
		{"missing map brace", "var p = {\"a\": 1", "diharapkan ',' atau '}' tetapi menemukan akhir berkas"},
		{"missing block brace", "jika x {", "diharapkan '}' tetapi menemukan akhir berkas"},
		{"break outside loop", "berhenti", "berhenti hanya boleh digunakan di dalam perulangan"},
		{"continue outside loop", "lanjutkan", "lanjutkan hanya boleh digunakan di dalam perulangan"},
		{"return outside function", "kembalikan 1", "kembalikan hanya boleh digunakan di dalam fungsi"},
		{"break inside function in loop", "selama benar { fungsi f() { berhenti } }", "berhenti hanya boleh digunakan di dalam perulangan"},
		{"invalid class body", "kelas A { var x = 1 }", "diharapkan definisi metode 'fungsi' di dalam kelas"},
		{"import in block", "fungsi f() { impor \"x\" }", "impor hanya boleh dilakukan di tingkat atas"},
		{"missing catch", "coba { }", "diharapkan 'tangkap' tetapi menemukan akhir berkas"},
		{"missing throw value", "lempar", "diharapkan ekspresi setelah 'lempar' tetapi menemukan akhir berkas"},
		{"throw newline", "lempar\n1", "diharapkan ekspresi setelah 'lempar' tetapi menemukan baris baru"},
		{"invalid assign number", "1 = 2", "target assignment tidak valid"},
		{"invalid assign infix", "x + 1 = 2", "target assignment tidak valid"},
		{"trailing comma call", "f(a,)", "diharapkan argumen setelah ',' tetapi menemukan ')'"},
		{"trailing comma params", "fungsi f(a,) {}", "diharapkan nama parameter setelah ',' tetapi menemukan ')'"},
		{"unterminated string", "var x = \"abc", "teks tidak ditutup"},
		{"illegal char", "var x = @", "karakter tidak dikenal '@'"},
		{"missing function name", "fungsi () {}", "diharapkan nama fungsi setelah 'fungsi'"},
		{"missing parent", "kelas A induk {}", "diharapkan nama kelas induk setelah 'induk'"},
		{"missing for variable", "untuk dalam xs {}", "diharapkan nama variabel setelah 'untuk'"}, //nolint:misspell // istilah bahasa Indonesia
		{"missing in", "untuk x xs {}", "diharapkan 'dalam' tetapi menemukan 'xs'"},
		{"missing new class", "baru ()", "diharapkan nama kelas setelah 'baru'"},
		{"missing new paren", "baru A", "diharapkan '(' tetapi menemukan akhir berkas"},
		{"missing field", "x.", "diharapkan nama field setelah '.'"},
		{"missing index bracket", "x[1", "diharapkan ']' tetapi menemukan akhir berkas"},
		{"missing else block", "jika x { } lainnya", "diharapkan '{' tetapi menemukan akhir berkas"},
		{"missing comma array", "var x = [1 2]", "diharapkan ',' atau ']' tetapi menemukan '2'"},
		{"missing comma map", "var x = {\"a\": 1 \"b\": 2}", "diharapkan ',' atau '}' tetapi menemukan 'b'"},
		{"missing separator", "x = 1 y = 2", "diharapkan akhir pernyataan tetapi menemukan 'y'"},
		{"bad import type", "impor 123", "diharapkan path modul berupa teks tetapi menemukan '123'"},
		{"empty import", "impor \"\"", "path modul tidak boleh kosong"},
		{"bad parameter", "fungsi f(1) {}", "diharapkan nama parameter tetapi menemukan '1'"},
		{"bad var name", "var 1 = 2", "diharapkan nama variabel setelah 'var' tetapi menemukan '1'"}, //nolint:misspell // istilah bahasa Indonesia
		{"missing rhs", "1 +", "diharapkan ekspresi tetapi menemukan akhir berkas"},
		{"bad escape", "var x = \"a\\q\"", "escape tidak dikenal '\\q'"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := parseError(t, tc.src)
			if !strings.Contains(got, tc.want) {
				t.Fatalf("got:\n%s\nwant substring: %s", got, tc.want)
			}
		})
	}
}
