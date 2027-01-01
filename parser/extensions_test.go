package parser

import (
	"strings"
	"testing"

	"github.com/IshikawaUta/IDN-Lang/ast"
)

func TestParseCompoundAssign(t *testing.T) {
	program := mustParse(t, "x += 1\nd[0] *= 2\ndiri.x /= 2")
	for i, want := range []string{"+=", "*=", "/="} {
		stmt, ok := program.Statements[i].(*ast.CompoundAssignStmt)
		if !ok || stmt.Operator != want {
			t.Fatalf("statement %d: got %#v, want operator %s", i, program.Statements[i], want)
		}
	}
}

func TestParseParamsAndNamedArgs(t *testing.T) {
	program := mustParse(t, `fungsi f(a, b = 1, ...sisa) { }
f(1, b = 2)`)
	fn, ok := program.Statements[0].(*ast.FuncStmt)
	if !ok || len(fn.ParamSpecs) != 3 {
		t.Fatalf("unexpected function: %#v", program.Statements[0])
	}
	if fn.ParamSpecs[1].Default == nil || !fn.ParamSpecs[2].Variadic {
		t.Fatalf("unexpected parameter specs: %#v", fn.ParamSpecs)
	}
	call, ok := program.Statements[1].(*ast.ExprStmt).Expression.(*ast.CallExpr)
	if !ok || len(call.Args) != 2 || len(call.ArgNames) != 2 || call.ArgNames[1] != "b" {
		t.Fatalf("unexpected call: %#v", program.Statements[1])
	}

	cases := map[string]string{
		"fungsi f(a = 1, b) { }":           "parameter wajib",
		"fungsi f(...a, b) { }":            "setelah parameter variadik",
		"fungsi f(...a = 1) { }":           "variadik tidak boleh",
		"fungsi f(a) { }\nf(a = 1, 2)":     "argumen posisi",
		"fungsi f(a) { }\nf(a = 1, a = 2)": "duplikat",
	}
	for src, want := range cases {
		if err := parseError(t, src); !strings.Contains(err, want) {
			t.Fatalf("input %q: got %q, want substring %q", src, err, want)
		}
	}
}

func TestParseInterpolation(t *testing.T) {
	program := mustParse(t, `var a = "Halo ${nama}!"
var b = `+"`harga ${1 + 2}`"+`
var c = "literal \${x}"
var d = `+"`literal ${}`"+``)
	interp, ok := program.Statements[0].(*ast.VarStmt).Value.(*ast.InterpString)
	if !ok || len(interp.Parts) != 3 {
		t.Fatalf("unexpected interpolation: %#v", program.Statements[0])
	}
	if _, ok := program.Statements[1].(*ast.VarStmt).Value.(*ast.InterpString); !ok {
		t.Fatalf("expected backtick interpolation: %#v", program.Statements[1])
	}
	literal, ok := program.Statements[2].(*ast.VarStmt).Value.(*ast.StringLit)
	if !ok || literal.Value != "literal ${x}" {
		t.Fatalf("unexpected escaped interpolation: %#v", program.Statements[2])
	}
	backtickLiteral, ok := program.Statements[3].(*ast.VarStmt).Value.(*ast.StringLit)
	if !ok || backtickLiteral.Value != "literal ${}" {
		t.Fatalf("unexpected backtick literal: %#v", program.Statements[3])
	}
	if err := parseError(t, `var a = "Halo ${nama"`); !strings.Contains(err, "interpolasi") {
		t.Fatalf("got %q", err)
	}
}

func TestParseSwitchAndFinally(t *testing.T) {
	program := mustParse(t, `pilih x {
kasus 1, 2 { cetak(1) }
lainnya { cetak(2) }
}
coba { cetak(1) } tangkap (e) { cetak(e) } akhirnya { cetak(2) }`)
	sw, ok := program.Statements[0].(*ast.SwitchStmt)
	if !ok || len(sw.Clauses) != 2 || !sw.Clauses[1].Default {
		t.Fatalf("unexpected switch: %#v", program.Statements[0])
	}
	try, ok := program.Statements[1].(*ast.TryStmt)
	if !ok || try.Finally == nil {
		t.Fatalf("unexpected try: %#v", program.Statements[1])
	}
	for _, src := range []string{
		"fungsi f() { coba { } akhirnya { kembalikan 1 } }",
		"selama benar { coba { } akhirnya { berhenti } }",
		"selama benar { coba { } akhirnya { lanjutkan } }",
	} {
		if err := parseError(t, src); !strings.Contains(err, "akhirnya") {
			t.Fatalf("input %q: got %q", src, err)
		}
	}
}

func TestParseDestructureAndContextualIdentifiers(t *testing.T) {
	program := mustParse(t, `var [a, b, ...sisa] = [1, 2, 3]
tetap {"a": x} = p
[a, b] = [3, 4]
var pilih = 1
pilih = 2
fungsi kasus() { }`)
	if _, ok := program.Statements[0].(*ast.DestructureStmt); !ok {
		t.Fatalf("unexpected list destructure: %#v", program.Statements[0])
	}
	if _, ok := program.Statements[1].(*ast.DestructureStmt); !ok {
		t.Fatalf("unexpected map destructure: %#v", program.Statements[1])
	}
	if _, ok := program.Statements[2].(*ast.AssignDestructureStmt); !ok {
		t.Fatalf("unexpected assign destructure: %#v", program.Statements[2])
	}
	if err := parseError(t, `var [...a, b] = [1]`); !strings.Contains(err, "akhir pola daftar") {
		t.Fatalf("got %q", err)
	}
}
