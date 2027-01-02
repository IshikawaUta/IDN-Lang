package evaluator

import (
	"bytes"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/IshikawaUta/IDN-Lang/object"
	"github.com/IshikawaUta/IDN-Lang/stdlib"
)

func evalConcurrencySource(t *testing.T, source string) object.Value {
	t.Helper()
	ev := New()
	ev.SetFilename("main.idn")
	cfg := stdlib.Config{Out: &bytes.Buffer{}, Call: ev.CallFromBuiltin, Spawn: ev.Spawn, Handler: ev.CallHandler, ExecLock: ev.Lock, ExecUnlock: ev.Unlock}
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

func evalConcurrencyWith(t *testing.T, source string) object.Value {
	t.Helper()
	ev := New()
	ev.SetFilename("main.idn")
	cfg := stdlib.Config{Out: &bytes.Buffer{}, Call: ev.CallFromBuiltin, Spawn: ev.Spawn, Handler: ev.CallHandler, ExecLock: ev.Lock, ExecUnlock: ev.Unlock}
	builtins := stdlib.NewEnvironment(cfg)
	ev.RegisterModules(stdlib.NewModules(cfg))
	ev.SetGlobalEnvironment(builtins)
	return ev.Eval(parseForTest(t, "main.idn", source), object.NewEnclosedEnvironment(builtins))
}

func TestEvaluatorConcurrencySharedList(t *testing.T) {
	value := evalConcurrencyWith(t, `var d = []
var ts = []
untuk i dalam rentang(0, 8) {
	tambah(ts, tugas(fungsi() {
		untuk j dalam rentang(0, 25) { tambah(d, j) }
	}))
}
untuk t dalam ts { tunggu(t) }
panjang(d)`)
	if err := runtimeErrorOf(value); err != nil {
		t.Fatal(err)
	}
	if got := object.Inspect(value); got != "200" {
		t.Fatalf("panjang = %s, want 200", got)
	}
}

func TestEvaluatorConcurrencySharedField(t *testing.T) {
	value := evalConcurrencyWith(t, `kelas K { fungsi init() { diri.n = 0 } }
var k = baru K()
var ts = []
untuk i dalam rentang(0, 8) {
	tambah(ts, tugas(fungsi() {
		untuk j dalam rentang(0, 25) { k.n = k.n + 1 }
	}))
}
untuk t dalam ts { tunggu(t) }
k.n`)
	if err := runtimeErrorOf(value); err != nil {
		t.Fatal(err)
	}
	if got := object.Inspect(value); got != "200" {
		t.Fatalf("k.n = %s, want 200", got)
	}
}

func TestEvaluatorConcurrencyNestedClosure(t *testing.T) {
	value := evalConcurrencyWith(t, `fungsi buat() {
	var a = 0
	{
		var b = 0
		kembalikan [fungsi() { a = a + 1; b = b + 1; kembalikan a + b },
			fungsi() { kembalikan [a, b] }]
	}
}
var fs = buat()
var f = fs[0]
var baca = fs[1]
var ts = []
untuk i dalam rentang(0, 8) {
	tambah(ts, tugas(fungsi() { untuk j dalam rentang(0, 25) { f() } }))
}
untuk t dalam ts { tunggu(t) }
baca()`)
	if err := runtimeErrorOf(value); err != nil {
		t.Fatal(err)
	}
	if got := object.Inspect(value); got != "[200, 200]" {
		t.Fatalf("closure = %s, want [200, 200]", got)
	}
}

func TestEvaluatorConcurrencyHTTPHandler(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := listener.Addr().(*net.TCPAddr).Port
	_ = listener.Close()
	ev := New()
	ev.SetFilename("main.idn")
	cfg := stdlib.Config{Out: &bytes.Buffer{}, Call: ev.CallFromBuiltin, Spawn: ev.Spawn, Handler: ev.CallHandler, ExecLock: ev.Lock, ExecUnlock: ev.Unlock}
	builtins := stdlib.NewEnvironment(cfg)
	ev.RegisterModules(stdlib.NewModules(cfg))
	ev.SetGlobalEnvironment(builtins)
	env := object.NewEnclosedEnvironment(builtins)
	source := fmt.Sprintf(`impor "http"
var hit = 0
fungsi naikkan_hit() { hit = hit + 1 }
var srv = tugas(fungsi() {
	http.server(%d, fungsi(req) {
		naikkan_hit()
		kembalikan "ok"
	})
})
`, port)
	value := ev.Eval(parseForTest(t, "main.idn", source), env)
	if err := runtimeErrorOf(value); err != nil {
		t.Fatal(err)
	}
	url := fmt.Sprintf("http://127.0.0.1:%d/", port)
	client := &http.Client{Timeout: 2 * time.Second}
	ready := false
	for i := 0; i < 200; i++ {
		conn, dialErr := net.DialTimeout("tcp", fmt.Sprintf("127.0.0.1:%d", port), 100*time.Millisecond)
		if dialErr == nil {
			_ = conn.Close()
			ready = true
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if !ready {
		t.Fatal("server tidak siap")
	}
	errCh := make(chan error, 100)
	for i := 0; i < 100; i++ {
		go func() {
			response, getErr := client.Get(url)
			if getErr == nil {
				_ = response.Body.Close()
			}
			errCh <- getErr
		}()
	}
	for i := 0; i < 100; i++ {
		if getErr := <-errCh; getErr != nil {
			t.Fatal(getErr)
		}
	}
	hit, ok := env.Get("hit")
	if !ok || hit.Inspect() != "100" {
		t.Fatalf("hit = %v, want 100", hit)
	}
}

func TestEvaluatorConcurrencyHTTPHandlerContext(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := listener.Addr().(*net.TCPAddr).Port
	_ = listener.Close()
	ev := New()
	ev.SetFilename("main.idn")
	cfg := stdlib.Config{Out: &bytes.Buffer{}, Call: ev.CallFromBuiltin, Spawn: ev.Spawn, Handler: ev.CallHandler, ExecLock: ev.Lock, ExecUnlock: ev.Unlock}
	builtins := stdlib.NewEnvironment(cfg)
	ev.RegisterModules(stdlib.NewModules(cfg))
	ev.SetGlobalEnvironment(builtins)
	source := fmt.Sprintf(`impor "http"
var srv = tugas(fungsi() {
	http.server(%d, fungsi(req) {
		jika req["path"] == "/galat" { var x = 1 / 0 }
		kembalikan "ok"
	})
})
`, port)
	value := ev.Eval(parseForTest(t, "main.idn", source), object.NewEnclosedEnvironment(builtins))
	if err := runtimeErrorOf(value); err != nil {
		t.Fatal(err)
	}
	base := fmt.Sprintf("http://127.0.0.1:%d", port)
	client := &http.Client{Timeout: 2 * time.Second}
	ready := false
	for i := 0; i < 200; i++ {
		conn, dialErr := net.DialTimeout("tcp", fmt.Sprintf("127.0.0.1:%d", port), 100*time.Millisecond)
		if dialErr == nil {
			_ = conn.Close()
			ready = true
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if !ready {
		t.Fatal("server tidak siap")
	}
	response, err := client.Get(base + "/galat")
	if err != nil {
		t.Fatal(err)
	}
	data, _ := io.ReadAll(response.Body)
	_ = response.Body.Close()
	if response.StatusCode != http.StatusInternalServerError {
		t.Fatalf("status = %d", response.StatusCode)
	}
	body := string(data)
	if !strings.Contains(body, "Kesalahan Runtime") || !strings.Contains(body, "Jejak pemanggilan") || !strings.Contains(body, "baris 4") {
		t.Fatalf("body error handler = %q", body)
	}
	response, err = client.Get(base + "/")
	if err != nil {
		t.Fatal(err)
	}
	data, _ = io.ReadAll(response.Body)
	_ = response.Body.Close()
	if response.StatusCode != http.StatusOK || string(data) != "ok" {
		t.Fatalf("server setelah error: status=%d body=%q", response.StatusCode, data)
	}
}
