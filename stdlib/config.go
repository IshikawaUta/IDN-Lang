package stdlib

import (
	"fmt"
	"io"
	"math"
	"os"
	"strings"
	"time"

	"github.com/IshikawaUta/IDN-Lang/object"
)

type CallFunc func(callable object.Value, args []object.Value) (object.Value, error)

type Permissions struct {
	Berkas     bool
	Jaringan   bool
	Lingkungan bool
	Keluar     bool
}

type Config struct {
	In          io.Reader
	Out         io.Writer
	Call        CallFunc
	RandFloat   func() float64
	Now         func() time.Time
	Sleep       func(time.Duration)
	Args        []string
	LookupEnv   func(string) (string, bool)
	SetEnv      func(string, string) error
	Permissions *Permissions
	Spawn       func(callable object.Value, args []object.Value) object.Value
	Handler     CallFunc
	ExecLock    func()
	ExecUnlock  func() bool
}

func unlocked(cfg Config, fn func() error) error { //nolint:gocritic // nilai config kecil
	released := false
	if cfg.ExecUnlock != nil {
		released = cfg.ExecUnlock()
	}
	if released && cfg.ExecLock != nil {
		defer cfg.ExecLock()
	}
	return fn()
}

func normalizeConfig(cfg Config) Config { //nolint:gocritic // nilai config diteruskan untuk normalisasi
	if cfg.In == nil {
		cfg.In = os.Stdin
	}
	if cfg.Out == nil {
		cfg.Out = os.Stdout
	}
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	if cfg.Sleep == nil {
		cfg.Sleep = time.Sleep
	}
	if cfg.LookupEnv == nil {
		cfg.LookupEnv = os.LookupEnv
	}
	if cfg.SetEnv == nil {
		cfg.SetEnv = os.Setenv
	}
	return cfg
}

func (cfg Config) allowBerkas() bool { //nolint:gocritic // nilai config kecil untuk pemeriksaan izin
	return cfg.Permissions == nil || cfg.Permissions.Berkas
}

func (cfg Config) allowJaringan() bool { //nolint:gocritic // nilai config kecil untuk pemeriksaan izin
	return cfg.Permissions == nil || cfg.Permissions.Jaringan
}

func (cfg Config) allowLingkungan() bool { //nolint:gocritic // nilai config kecil untuk pemeriksaan izin
	return cfg.Permissions == nil || cfg.Permissions.Lingkungan
}

func (cfg Config) allowKeluar() bool { //nolint:gocritic // nilai config kecil untuk pemeriksaan izin
	return cfg.Permissions == nil || cfg.Permissions.Keluar
}

func deny(kind string) error {
	return fmt.Errorf("akses %s tidak diizinkan oleh kebijakan izin", kind)
}

func builtin(name string, fn object.BuiltinFunction) object.Value {
	return &object.Builtin{Name: name, Fn: fn}
}

func arity(name string, args []object.Value, want int) error {
	if len(args) != want {
		return fmt.Errorf("fungsi '%s' membutuhkan %d argumen, tetapi diberikan %d", name, want, len(args))
	}
	return nil
}

func typeLabel(v object.Value) string {
	name := object.TypeName(v)
	if name == "" {
		return name
	}
	return strings.ToUpper(name[:1]) + name[1:]
}

func teksArg(name string, args []object.Value, index int) (string, error) {
	value, ok := args[index].(object.Teks)
	if !ok {
		return "", fmt.Errorf("argumen ke-%d fungsi '%s' harus bertipe Teks, bukan %s", index+1, name, typeLabel(args[index]))
	}
	return string(value), nil
}

func angkaArg(name string, args []object.Value, index int) (float64, error) {
	switch value := args[index].(type) {
	case object.Angka:
		return float64(value), nil
	case object.Bulat:
		return float64(value), nil
	default:
		return 0, fmt.Errorf("argumen ke-%d fungsi '%s' harus bertipe Angka, bukan %s", index+1, name, typeLabel(args[index]))
	}
}

func daftarArg(name string, args []object.Value, index int) (*object.Daftar, error) {
	value, ok := args[index].(*object.Daftar)
	if !ok {
		return nil, fmt.Errorf("argumen ke-%d fungsi '%s' harus bertipe Daftar, bukan %s", index+1, name, typeLabel(args[index]))
	}
	return value, nil
}

func iterableArg(name string, args []object.Value, index int) (*object.Daftar, error) {
	if list, ok := args[index].(*object.Daftar); ok {
		return list, nil
	}
	if rentang, ok := args[index].(*object.Rentang); ok {
		return object.NewDaftar(rentang.Values()...), nil
	}
	if enum, ok := args[index].(*object.EnumType); ok {
		values := make([]object.Value, len(enum.Members))
		for i, member := range enum.Members {
			values[i] = member
		}
		return object.NewDaftar(values...), nil
	}
	return nil, fmt.Errorf("argumen ke-%d fungsi '%s' harus bertipe Daftar atau Rentang, bukan %s", index+1, name, typeLabel(args[index]))
}

func petaArg(name string, args []object.Value, index int) (*object.Peta, error) {
	value, ok := args[index].(*object.Peta)
	if !ok {
		return nil, fmt.Errorf("argumen ke-%d fungsi '%s' harus bertipe Peta, bukan %s", index+1, name, typeLabel(args[index]))
	}
	return value, nil
}

func integerArg(name string, args []object.Value, index int) (int, error) {
	switch value := args[index].(type) {
	case object.Bulat:
		if int64(int(value)) != int64(value) {
			return 0, fmt.Errorf("argumen ke-%d fungsi '%s' di luar jangkauan", index+1, name)
		}
		return int(value), nil
	case object.Angka:
		number := float64(value)
		if math.IsNaN(number) || math.IsInf(number, 0) || math.Trunc(number) != number {
			return 0, fmt.Errorf("argumen ke-%d fungsi '%s' harus berupa bilangan bulat", index+1, name)
		}
		if number > 9223372036854775807 || number < -9223372036854775808 {
			return 0, fmt.Errorf("argumen ke-%d fungsi '%s' di luar jangkauan", index+1, name)
		}
		return int(number), nil
	default:
		return 0, fmt.Errorf("argumen ke-%d fungsi '%s' harus bertipe Angka, bukan %s", index+1, name, typeLabel(args[index]))
	}
}

func callableArg(name string, args []object.Value, index int) (object.Value, error) {
	switch args[index].(type) {
	case *object.Fungsi, *object.Builtin:
		return args[index], nil
	default:
		return nil, fmt.Errorf("argumen ke-%d fungsi '%s' harus berupa fungsi, bukan %s", index+1, name, typeLabel(args[index]))
	}
}
