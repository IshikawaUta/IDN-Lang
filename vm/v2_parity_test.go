package vm

import (
	"strings"
	"testing"

	"github.com/IshikawaUta/IDN-Lang/evaluator"
	"github.com/IshikawaUta/IDN-Lang/lexer"
	"github.com/IshikawaUta/IDN-Lang/object"
	"github.com/IshikawaUta/IDN-Lang/parser"
)

func evalTreeForParity(t *testing.T, source string) object.Value {
	t.Helper()
	p := parser.New(lexer.New(source))
	p.SetFilename("main.idn")
	program := p.ParseProgram()
	if errs := p.Errors(); len(errs) > 0 {
		t.Fatalf("parse error: %s", errs[0].Error())
	}
	ev := evaluator.New()
	ev.SetFilename("main.idn")
	return ev.Eval(program, object.NewEnvironment())
}

func TestV2VMParity(t *testing.T) {
	cases := []struct {
		name   string
		source string
		want   string
	}{
		{
			name: "pewarisan dan mixin",
			source: `kelas Induk { fungsi nilai() { kembalikan "induk" } }
kelas Mixin { fungsi nilai() { kembalikan "mixin" } }
kelas Anak induk Induk campur Mixin {
	fungsi init(n) { diri.n = n }
	fungsi deskripsi() { kembalikan diri.nilai() + ":" + diri.n }
}
(baru Anak("v2")).deskripsi()`,
			want: "mixin:v2",
		},
		{
			name: "closure iterasi",
			source: `var fs = []
untuk x dalam [1, 2, 3] {
	fs = fs + [fungsi() { kembalikan x }]
}
[fs[0](), fs[1](), fs[2]()]`,
			want: "[1, 2, 3]",
		},
		{
			name: "urutan peta",
			source: `var p = {"b": 2, "a": 1}
p["c"] = 3
p["a"] = 0
p`,
			want: `{"b": 2, "a": 0, "c": 3}`,
		},
		{
			name: "error tertangkap",
			source: `var hasil = ""
coba { var x = 1 / 0 } tangkap (e) { hasil = e }
hasil`,
			want: "pembagian dengan nol",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			treeValue := evalTreeForParity(t, tc.source)
			treeErr, treeIsErr := treeValue.(*evaluator.RuntimeError)
			if treeIsErr {
				t.Fatalf("evaluator error: %s", treeErr.Error())
			}
			if got := object.Inspect(treeValue); got != tc.want {
				t.Fatalf("evaluator got %q, want %q", got, tc.want)
			}

			vmValue := evalVM(t, "main.idn", tc.source)
			vmErr, vmIsErr := vmValue.(*evaluator.RuntimeError)
			if vmIsErr {
				t.Fatalf("vm error: %s", vmErr.Error())
			}
			if got := object.Inspect(vmValue); got != tc.want {
				t.Fatalf("vm got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestV2VMParityRuntimeError(t *testing.T) {
	source := `fungsi f() { kembalikan 1 / 0 }
f()`
	treeValue := evalTreeForParity(t, source)
	treeErr, ok := treeValue.(*evaluator.RuntimeError)
	if !ok {
		t.Fatalf("evaluator expected runtime error, got %#v", treeValue)
	}
	vmValue := evalVM(t, "main.idn", source)
	vmErr, ok := vmValue.(*evaluator.RuntimeError)
	if !ok {
		t.Fatalf("vm expected runtime error, got %#v", vmValue)
	}
	if treeErr.Message != vmErr.Message {
		t.Fatalf("message evaluator %q != vm %q", treeErr.Message, vmErr.Message)
	}
	if !strings.Contains(treeErr.Error(), "di fungsi f") || !strings.Contains(vmErr.Error(), "di fungsi f") {
		t.Fatalf("stack tidak konsisten: evaluator=%q vm=%q", treeErr.Error(), vmErr.Error())
	}
}
