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

type Config struct {
	In        io.Reader
	Out       io.Writer
	Call      CallFunc
	RandFloat func() float64
	Now       func() time.Time
	Sleep     func(time.Duration)
}

func normalizeConfig(cfg Config) Config {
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
	return cfg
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
	value, ok := args[index].(object.Angka)
	if !ok {
		return 0, fmt.Errorf("argumen ke-%d fungsi '%s' harus bertipe Angka, bukan %s", index+1, name, typeLabel(args[index]))
	}
	return float64(value), nil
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
	number, err := angkaArg(name, args, index)
	if err != nil {
		return 0, err
	}
	if math.IsNaN(number) || math.IsInf(number, 0) || math.Trunc(number) != number {
		return 0, fmt.Errorf("argumen ke-%d fungsi '%s' harus berupa bilangan bulat", index+1, name)
	}
	return int(number), nil
}

func callableArg(name string, args []object.Value, index int) (object.Value, error) {
	switch args[index].(type) {
	case *object.Fungsi, *object.Builtin:
		return args[index], nil
	default:
		return nil, fmt.Errorf("argumen ke-%d fungsi '%s' harus berupa fungsi, bukan %s", index+1, name, typeLabel(args[index]))
	}
}
