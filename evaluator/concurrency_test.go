package evaluator

import (
	"bytes"
	"strings"
	"testing"

	"github.com/IshikawaUta/IDN-Lang/object"
	"github.com/IshikawaUta/IDN-Lang/stdlib"
)

func evalConcurrencySource(t *testing.T, source string) object.Value {
	t.Helper()
	ev := New()
	ev.SetFilename("main.idn")
	cfg := stdlib.Config{Out: &bytes.Buffer{}, Call: ev.CallFromBuiltin, Spawn: ev.Spawn}
	builtins := stdlib.NewEnvironment(cfg)
	ev.RegisterModules(stdlib.NewModules(cfg))
	ev.SetGlobalEnvironment(builtins)
	return ev.Eval(parseForTest(t, "main.idn", source), object.NewEnclosedEnvironment(builtins))
}

func TestEvaluatorConcurrencyAndMarkers(t *testing.T) {
	value := evalConcurrencySource(t, `var t = tugas(fungsi() { kembalikan 1 + 2 })
var k = kanal(1)
kirim(k, "x")
[tunggu(t), terima(k)]`)
	if err := runtimeErrorOf(value); err != nil {
		t.Fatal(err)
	}
	if got := object.Inspect(value); got != `[3, "x"]` {
		t.Fatalf("got %s", got)
	}
	errValue := evalConcurrencySource(t, `fungsi f() { kembalikan 1 / 0 }
f()`)
	if err := runtimeErrorOf(errValue); err == nil || err.Type() != "error" || err.Inspect() == "" {
		t.Fatalf("runtime error marker: %#v", errValue)
	}
	for _, value := range []object.Value{&returnSignal{}, &breakSignal{}, &continueSignal{}, &superProxy{parent: object.NewKelas("K", nil, nil)}} {
		if value.Type() == "" || value.Inspect() == "" {
			t.Fatalf("marker kosong: %#v", value)
		}
	}
	if got := (&RuntimeError{Message: "x"}).Inspect(); !strings.Contains(got, "x") {
		t.Fatalf("inspect = %q", got)
	}
}
