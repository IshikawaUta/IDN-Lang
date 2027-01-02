package evaluator

import (
	"bytes"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/IshikawaUta/IDN-Lang/object"
	"github.com/IshikawaUta/IDN-Lang/stdlib"
)

func evalPermissionSource(t *testing.T, source string, perms *stdlib.Permissions) object.Value {
	t.Helper()
	ev := New()
	ev.SetFilename("main.idn")
	cfg := stdlib.Config{Out: &bytes.Buffer{}, Call: ev.CallFromBuiltin, Spawn: ev.Spawn, Handler: ev.CallHandler, ExecLock: ev.Lock, ExecUnlock: ev.Unlock, Permissions: perms}
	builtins := stdlib.NewEnvironment(cfg)
	ev.RegisterModules(stdlib.NewModules(cfg))
	ev.SetGlobalEnvironment(builtins)
	return ev.Eval(parseForTest(t, "main.idn", source), object.NewEnclosedEnvironment(builtins))
}

func TestEvaluatorPermissionDenied(t *testing.T) {
	cases := []struct {
		name   string
		source string
		kind   string
	}{
		{"berkas", "impor \"berkas\"\nberkas.ada(\"tidak-ada\")", "berkas"},
		{"jaringan", "impor \"http\"\nhttp.get(\"http://127.0.0.1:1\")", "jaringan"},
		{"lingkungan", "impor \"sistem\"\nsistem.lingkungan(\"X\")", "lingkungan"},
		{"keluar", "impor \"sistem\"\nsistem.keluar(1)", "keluar"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			perms := &stdlib.Permissions{Berkas: true, Jaringan: true, Lingkungan: true, Keluar: true}
			switch tc.kind {
			case "berkas":
				perms.Berkas = false
			case "jaringan":
				perms.Jaringan = false
			case "lingkungan":
				perms.Lingkungan = false
			case "keluar":
				perms.Keluar = false
			}
			value := evalPermissionSource(t, tc.source, perms)
			runtimeErr := runtimeErrorOf(value)
			if runtimeErr == nil || !strings.Contains(runtimeErr.Message, "akses "+tc.kind+" tidak diizinkan") {
				t.Fatalf("got %#v, want error akses %s", value, tc.kind)
			}
		})
	}
}

func TestEvaluatorPermissionsInherited(t *testing.T) {
	denyAll := &stdlib.Permissions{}
	value := evalPermissionSource(t, `impor "berkas"
var t = tugas(fungsi() { berkas.ada("x") })
tunggu(t)`, denyAll)
	if runtimeErr := runtimeErrorOf(value); runtimeErr == nil || !strings.Contains(runtimeErr.Message, "akses berkas tidak diizinkan") {
		t.Fatalf("task: got %#v", value)
	}

	dir := t.TempDir()
	modulePath := filepath.Join(dir, "modul_paket.idn")
	if err := os.WriteFile(modulePath, []byte("impor \"berkas\"\nfungsi cek() { berkas.ada(\"x\") }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	ev := New()
	ev.SetFilename("main.idn")
	cfg := stdlib.Config{Out: &bytes.Buffer{}, Call: ev.CallFromBuiltin, Spawn: ev.Spawn, Handler: ev.CallHandler, ExecLock: ev.Lock, ExecUnlock: ev.Unlock, Permissions: denyAll}
	builtins := stdlib.NewEnvironment(cfg)
	ev.RegisterModules(stdlib.NewModules(cfg))
	ev.SetGlobalEnvironment(builtins)
	ev.RegisterPackageModule("p", modulePath)
	value = ev.Eval(parseForTest(t, "main.idn", "impor \"p\"\np.cek()"), object.NewEnclosedEnvironment(builtins))
	if runtimeErr := runtimeErrorOf(value); runtimeErr == nil || !strings.Contains(runtimeErr.Message, "akses berkas tidak diizinkan") {
		t.Fatalf("module: got %#v", value)
	}

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := listener.Addr().(*net.TCPAddr).Port
	_ = listener.Close()
	handlerPerms := &stdlib.Permissions{Berkas: true, Jaringan: true, Lingkungan: false, Keluar: true}
	ev = New()
	ev.SetFilename("main.idn")
	cfg = stdlib.Config{Out: &bytes.Buffer{}, Call: ev.CallFromBuiltin, Spawn: ev.Spawn, Handler: ev.CallHandler, ExecLock: ev.Lock, ExecUnlock: ev.Unlock, Permissions: handlerPerms}
	builtins = stdlib.NewEnvironment(cfg)
	ev.RegisterModules(stdlib.NewModules(cfg))
	ev.SetGlobalEnvironment(builtins)
	source := fmt.Sprintf(`impor "http"
impor "sistem"
var srv = tugas(fungsi() {
	http.server(%d, fungsi(req) {
		sistem.lingkungan("X")
		kembalikan "ok"
	})
})
`, port)
	value = ev.Eval(parseForTest(t, "main.idn", source), object.NewEnclosedEnvironment(builtins))
	if runtimeErr := runtimeErrorOf(value); runtimeErr != nil {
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
	response, err := http.Get(fmt.Sprintf("http://127.0.0.1:%d/", port))
	if err != nil {
		t.Fatal(err)
	}
	data, _ := io.ReadAll(response.Body)
	_ = response.Body.Close()
	if response.StatusCode != http.StatusInternalServerError || !strings.Contains(string(data), "akses lingkungan tidak diizinkan") {
		t.Fatalf("handler: status=%d body=%q", response.StatusCode, data)
	}
}
