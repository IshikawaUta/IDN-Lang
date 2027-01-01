package parser

import (
	"strings"
	"testing"

	"github.com/IshikawaUta/IDN-Lang/ast"
)

func TestParseTypeAnnotations(t *testing.T) {
	program := mustParse(t, `var x: Angka = 1
tetap y: Teks = "a"
fungsi f(a: Angka, b: Teks = "x"): Angka { kembalikan a }
fungsi g() { }
`)
	varStmt := program.Statements[0].(*ast.VarStmt)
	if varStmt.TypeName != "Angka" {
		t.Fatalf("var type = %q", varStmt.TypeName)
	}
	constStmt := program.Statements[1].(*ast.ConstStmt)
	if constStmt.TypeName != "Teks" {
		t.Fatalf("const type = %q", constStmt.TypeName)
	}
	fn := program.Statements[2].(*ast.FuncStmt)
	if fn.ReturnType != "Angka" || fn.ParamSpecs[0].TypeName != "Angka" || fn.ParamSpecs[1].TypeName != "Teks" {
		t.Fatalf("unexpected function signature: %#v", fn)
	}
	if err := parseError(t, `var x: = 1`); !strings.Contains(err, "diharapkan nama tipe") {
		t.Fatalf("got %q", err)
	}
}

func TestParseInterfaceEnumAndModifiers(t *testing.T) {
	program := mustParse(t, `antarmuka BisaBicara {
	fungsi bicara(): Teks
	fungsi jumlah(a: Angka): Angka
}
enum Warna { MERAH, HIJAU, BIRU }
kelas Hitung {
	privat fungsi rahasia(): Angka { kembalikan 1 }
	privat nilai: Angka
	statis fungsi tambah(a: Angka, b: Angka): Angka { kembalikan a + b }
	statis versi: Teks
	fungsi init() { diri.nilai = 2 }
}
`)
	iface, ok := program.Statements[0].(*ast.InterfaceStmt)
	if !ok || len(iface.Methods) != 2 {
		t.Fatalf("unexpected interface: %#v", program.Statements[0])
	}
	enum, ok := program.Statements[1].(*ast.EnumStmt)
	if !ok || len(enum.Members) != 3 {
		t.Fatalf("unexpected enum: %#v", program.Statements[1])
	}
	class, ok := program.Statements[2].(*ast.ClassStmt)
	if !ok || len(class.Methods) != 3 || len(class.Fields) != 2 {
		t.Fatalf("unexpected class: %#v", program.Statements[2])
	}
	if !class.Methods[0].Private || class.Methods[0].Body == nil {
		t.Fatalf("private method: %#v", class.Methods[0])
	}
	if !class.Methods[1].Static || class.Methods[1].Body == nil || class.Methods[1].ReturnType != "Angka" {
		t.Fatalf("static method: %#v", class.Methods[1])
	}
	if !class.Fields[0].Private || !class.Fields[1].Static || class.Fields[1].TypeName != "Teks" {
		t.Fatalf("fields: %#v", class.Fields)
	}
	for _, src := range []string{
		`antarmuka A { fungsi f() { } }`,
		`enum W { A, A }`,
		`kelas K { privat nilai }`,
	} {
		if err := parseError(t, src); err == "" {
			t.Fatalf("expected error for %q", src)
		}
	}
}

func TestParseTypedCatchAndContextualNames(t *testing.T) {
	program := mustParse(t, `coba { lempar "x" }
tangkap (e: KesalahanNilai) { cetak(e) }
tangkap (e) { cetak(e) }
akhirnya { cetak("f") }
var enum = 1
var antarmuka = 2
var statis = 3
var privat = 4
`)
	tryStmt, ok := program.Statements[0].(*ast.TryStmt)
	if !ok || len(tryStmt.Catches) != 2 || tryStmt.Catches[0].TypeName != "KesalahanNilai" || tryStmt.Catches[1].TypeName != "" {
		t.Fatalf("unexpected try: %#v", program.Statements[0])
	}
	if tryStmt.Finally == nil {
		t.Fatal("missing finally")
	}
	for _, stmt := range program.Statements[1:] {
		varStmt, ok := stmt.(*ast.VarStmt)
		if !ok || varStmt.Value == nil {
			t.Fatalf("contextual identifier failed: %#v", stmt)
		}
	}
}

func TestParseTypeFeatureErrors(t *testing.T) {
	cases := map[string]string{
		"antarmuka { }":             "diharapkan akhir pernyataan",
		"antarmuka A { fungsi }":    "diharapkan nama fungsi",
		"antarmuka A { var x = 1 }": "diharapkan deklarasi metode",
		"enum { }":                  "diharapkan akhir pernyataan",
		"enum W { 1 }":              "diharapkan nama anggota enum",
		"enum W { A B }":            "diharapkan ',' atau '}'",
		"kelas K { nilai }":         "diharapkan ':'",
		"fungsi f(): { }":           "diharapkan nama tipe",
		"antarmuka A { fungsi f()":  "diharapkan",
		"kelas K { statis }":        "diharapkan definisi metode",
	}
	for src, want := range cases {
		if err := parseError(t, src); !strings.Contains(err, want) {
			t.Fatalf("input %q: got %q, want substring %q", src, err, want)
		}
	}
}
