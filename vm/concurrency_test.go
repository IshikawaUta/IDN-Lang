package vm

import (
	"bytes"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/IshikawaUta/IDN-Lang/evaluator"
	"github.com/IshikawaUta/IDN-Lang/lexer"
	"github.com/IshikawaUta/IDN-Lang/object"
	"github.com/IshikawaUta/IDN-Lang/parser"
	"github.com/IshikawaUta/IDN-Lang/stdlib"
)

func evalVMConcurrency(t *testing.T, source string) object.Value {
	t.Helper()
	machine := New()
	machine.SetFilename("main.idn")
	cfg := stdlib.Config{Out: &bytes.Buffer{}, Call: machine.CallFromBuiltin, Spawn: machine.Spawn, Handler: machine.CallHandler, ExecLock: machine.Lock, ExecUnlock: machine.Unlock}
	builtins := stdlib.NewEnvironment(cfg)
	machine.RegisterModules(stdlib.NewModules(cfg))
	machine.SetGlobalEnvironment(builtins)
	p := parser.New(lexer.New(source))
	p.SetFilename("main.idn")
	program := p.ParseProgram()
	if errs := p.Errors(); len(errs) > 0 {
		t.Fatalf("parse: %s", errs[0].Error())
	}
	return machine.Eval(program, object.NewEnclosedEnvironment(builtins))
}

func TestVMConcurrencySpawn(t *testing.T) {
	value := evalVMConcurrency(t, `var t = tugas(fungsi() { kembalikan 7 })
tunggu(t)`)
	if err, ok := value.(*evaluator.RuntimeError); ok {
		t.Fatal(err)
	}
	if object.Inspect(value) != "7" {
		t.Fatalf("got %s", object.Inspect(value))
	}
}

func evalVMConcurrencyWith(t *testing.T, source string) object.Value {
	t.Helper()
	machine := New()
	machine.SetFilename("main.idn")
	cfg := stdlib.Config{Out: &bytes.Buffer{}, Call: machine.CallFromBuiltin, Spawn: machine.Spawn, Handler: machine.CallHandler, ExecLock: machine.Lock, ExecUnlock: machine.Unlock}
	builtins := stdlib.NewEnvironment(cfg)
	machine.RegisterModules(stdlib.NewModules(cfg))
	machine.SetGlobalEnvironment(builtins)
	p := parser.New(lexer.New(source))
	p.SetFilename("main.idn")
	program := p.ParseProgram()
	if errs := p.Errors(); len(errs) > 0 {
		t.Fatalf("parse: %s", errs[0].Error())
	}
	return machine.Eval(program, object.NewEnclosedEnvironment(builtins))
}

func TestVMConcurrencySharedList(t *testing.T) {
	value := evalVMConcurrencyWith(t, `var d = []
var ts = []
untuk i dalam rentang(0, 8) {
	tambah(ts, tugas(fungsi() {
		untuk j dalam rentang(0, 25) { tambah(d, j) }
	}))
}
untuk t dalam ts { tunggu(t) }
panjang(d)`)
	if err, ok := value.(*evaluator.RuntimeError); ok {
		t.Fatal(err)
	}
	if object.Inspect(value) != "200" {
		t.Fatalf("got %s", object.Inspect(value))
	}
}

func TestVMConcurrencySharedField(t *testing.T) {
	value := evalVMConcurrencyWith(t, `kelas K { fungsi init() { diri.n = 0 } }
var k = baru K()
var ts = []
untuk i dalam rentang(0, 8) {
	tambah(ts, tugas(fungsi() {
		untuk j dalam rentang(0, 25) { k.n = k.n + 1 }
	}))
}
untuk t dalam ts { tunggu(t) }
k.n`)
	if err, ok := value.(*evaluator.RuntimeError); ok {
		t.Fatal(err)
	}
	if object.Inspect(value) != "200" {
		t.Fatalf("got %s", object.Inspect(value))
	}
}

func TestVMConcurrencyNestedClosure(t *testing.T) {
	value := evalVMConcurrencyWith(t, `fungsi buat() {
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
	if err, ok := value.(*evaluator.RuntimeError); ok {
		t.Fatal(err)
	}
	if object.Inspect(value) != "[200, 200]" {
		t.Fatalf("got %s", object.Inspect(value))
	}
}

func TestVMConcurrencyHTTPHandler(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := listener.Addr().(*net.TCPAddr).Port
	_ = listener.Close()
	machine := New()
	machine.SetFilename("main.idn")
	cfg := stdlib.Config{Out: &bytes.Buffer{}, Call: machine.CallFromBuiltin, Spawn: machine.Spawn, Handler: machine.CallHandler, ExecLock: machine.Lock, ExecUnlock: machine.Unlock}
	builtins := stdlib.NewEnvironment(cfg)
	machine.RegisterModules(stdlib.NewModules(cfg))
	machine.SetGlobalEnvironment(builtins)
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
	p := parser.New(lexer.New(source))
	p.SetFilename("main.idn")
	program := p.ParseProgram()
	if errs := p.Errors(); len(errs) > 0 {
		t.Fatalf("parse: %s", errs[0].Error())
	}
	value := machine.Eval(program, env)
	if err, ok := value.(*evaluator.RuntimeError); ok {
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

func TestVMConcurrencyHTTPHandlerContext(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := listener.Addr().(*net.TCPAddr).Port
	_ = listener.Close()
	machine := New()
	machine.SetFilename("main.idn")
	cfg := stdlib.Config{Out: &bytes.Buffer{}, Call: machine.CallFromBuiltin, Spawn: machine.Spawn, Handler: machine.CallHandler, ExecLock: machine.Lock, ExecUnlock: machine.Unlock}
	builtins := stdlib.NewEnvironment(cfg)
	machine.RegisterModules(stdlib.NewModules(cfg))
	machine.SetGlobalEnvironment(builtins)
	source := fmt.Sprintf(`impor "http"
var srv = tugas(fungsi() {
	http.server(%d, fungsi(req) {
		jika req["path"] == "/galat" { var x = 1 / 0 }
		kembalikan "ok"
	})
})
`, port)
	p := parser.New(lexer.New(source))
	p.SetFilename("main.idn")
	program := p.ParseProgram()
	if errs := p.Errors(); len(errs) > 0 {
		t.Fatalf("parse: %s", errs[0].Error())
	}
	value := machine.Eval(program, object.NewEnclosedEnvironment(builtins))
	if err, ok := value.(*evaluator.RuntimeError); ok {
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
