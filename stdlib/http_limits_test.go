package stdlib

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/IshikawaUta/IDN-Lang/evaluator"
	"github.com/IshikawaUta/IDN-Lang/lexer"
	"github.com/IshikawaUta/IDN-Lang/object"
	"github.com/IshikawaUta/IDN-Lang/parser"
)

func TestReadLimited(t *testing.T) {
	data, err := readLimited(strings.NewReader("abc"), 3)
	if err != nil || string(data) != "abc" {
		t.Fatalf("exact limit: %q, %v", data, err)
	}
	if _, err := readLimited(strings.NewReader("abcd"), 3); !errors.Is(err, errTooLarge) {
		t.Fatalf("above limit: %v", err)
	}
}

func runHTTPServerForLimit(t *testing.T, handlerBody string) int {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := listener.Addr().(*net.TCPAddr).Port
	_ = listener.Close()
	ev := evaluator.New()
	ev.SetFilename("main.idn")
	cfg := Config{Out: &bytes.Buffer{}, Call: ev.CallFromBuiltin, Spawn: ev.Spawn, Handler: ev.CallHandler, ExecLock: ev.Lock, ExecUnlock: ev.Unlock}
	builtins := NewEnvironment(cfg)
	ev.RegisterModules(NewModules(cfg))
	ev.SetGlobalEnvironment(builtins)
	source := fmt.Sprintf(`impor "http"
impor "waktu"
var srv = tugas(fungsi() {
	http.server(%d, fungsi(req) {
		%s
	})
})
`, port, handlerBody)
	p := parser.New(lexer.New(source))
	p.SetFilename("main.idn")
	program := p.ParseProgram()
	if errs := p.Errors(); len(errs) > 0 {
		t.Fatalf("parse: %s", errs[0].Error())
	}
	value := ev.Eval(program, object.NewEnclosedEnvironment(builtins))
	if runtimeErr, ok := value.(*evaluator.RuntimeError); ok {
		t.Fatal(runtimeErr)
	}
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
	return port
}

func postBody(t *testing.T, port int, body string) (int, string) {
	t.Helper()
	response, err := http.Post(fmt.Sprintf("http://127.0.0.1:%d/", port), "text/plain", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	data, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	return response.StatusCode, string(data)
}

func TestHTTPServerRequestLimit(t *testing.T) {
	port := runHTTPServerForLimit(t, `kembalikan "ok"`)
	exact := strings.Repeat("a", maxHTTPRequestSize)
	if status, body := postBody(t, port, exact); status != http.StatusOK || body != "ok" {
		t.Fatalf("exact limit: status=%d body=%q", status, body)
	}
	above := strings.Repeat("a", maxHTTPRequestSize+1)
	status, body := postBody(t, port, above)
	if status != http.StatusRequestEntityTooLarge || !strings.Contains(body, "terlalu besar") {
		t.Fatalf("above limit: status=%d body=%q", status, body)
	}
}

func TestHTTPResponseLimit(t *testing.T) {
	exact := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(bytes.Repeat([]byte("a"), maxHTTPResponseSize))
	}))
	defer exact.Close()
	value := evalProgram(t, `impor "http"
http.get("`+exact.URL+`")`, Config{})
	if runtimeErr, ok := value.(*evaluator.RuntimeError); ok {
		t.Fatal(runtimeErr)
	}
	if object.TypeName(value) != "peta" {
		t.Fatalf("exact limit should return peta, got %s", object.TypeName(value))
	}
	above := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(bytes.Repeat([]byte("a"), maxHTTPResponseSize+1))
	}))
	defer above.Close()
	value = evalProgram(t, `impor "http"
http.get("`+above.URL+`")`, Config{})
	runtimeErr, ok := value.(*evaluator.RuntimeError)
	if !ok || !strings.Contains(runtimeErr.Message, "respons HTTP terlalu besar") {
		t.Fatalf("got %#v", value)
	}
}

func startTestHTTPServer(t *testing.T, handler http.Handler, header, read, write, idle time.Duration) int {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := listener.Addr().(*net.TCPAddr).Port
	server := newHTTPServer(port, handler, header, read, write, idle)
	go func() {
		_ = server.Serve(listener)
	}()
	t.Cleanup(func() {
		_ = server.Close()
		_ = listener.Close()
	})
	return port
}

func TestHTTPServerTimeoutDefaults(t *testing.T) {
	server := newHTTPServer(0, http.NotFoundHandler(), defaultHTTPReadHeaderTimeout, defaultHTTPReadTimeout, defaultHTTPWriteTimeout, defaultHTTPIdleTimeout)
	if server.ReadHeaderTimeout != 5*time.Second || server.ReadTimeout != 15*time.Second || server.WriteTimeout != 30*time.Second || server.IdleTimeout != 60*time.Second {
		t.Fatalf("default timeout tidak sesuai: %+v", server)
	}
}

func TestHTTPServerReadTimeout(t *testing.T) {
	port := startTestHTTPServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, "ok")
	}), 100*time.Millisecond, 100*time.Millisecond, time.Second, time.Second)
	conn, err := net.Dial("tcp", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	buffer := make([]byte, 1)
	start := time.Now()
	_, readErr := conn.Read(buffer)
	if readErr == nil {
		t.Fatal("koneksi tanpa permintaan seharusnya ditutup timeout")
	}
	if elapsed := time.Since(start); elapsed < 80*time.Millisecond || elapsed > 1500*time.Millisecond {
		t.Fatalf("read timeout elapsed %s", elapsed)
	}
}

func TestHTTPServerIdleTimeout(t *testing.T) {
	port := startTestHTTPServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, "ok")
	}), 100*time.Millisecond, time.Second, time.Second, 100*time.Millisecond)
	conn, err := net.Dial("tcp", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	_, err = fmt.Fprintf(conn, "GET / HTTP/1.1\r\nHost: localhost\r\n\r\n")
	if err != nil {
		t.Fatal(err)
	}
	_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	response, err := http.ReadResponse(bufio.NewReader(conn), nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := io.ReadAll(response.Body); err != nil {
		t.Fatal(err)
	}
	_ = response.Body.Close()
	start := time.Now()
	_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	buffer := make([]byte, 1)
	if _, readErr := conn.Read(buffer); readErr == nil {
		t.Fatal("koneksi idle seharusnya ditutup")
	}
	if elapsed := time.Since(start); elapsed < 50*time.Millisecond || elapsed > 1500*time.Millisecond {
		t.Fatalf("idle timeout elapsed %s", elapsed)
	}
}

func TestHTTPServerWriteTimeout(t *testing.T) {
	port := startTestHTTPServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(250 * time.Millisecond)
		_, _ = io.WriteString(w, "lambat")
	}), 100*time.Millisecond, time.Second, 100*time.Millisecond, time.Second)
	client := &http.Client{Timeout: 2 * time.Second}
	response, err := client.Get(fmt.Sprintf("http://127.0.0.1:%d/", port))
	if err == nil {
		_ = response.Body.Close()
		t.Fatal("permintaan seharusnya gagal karena write timeout")
	}
}
