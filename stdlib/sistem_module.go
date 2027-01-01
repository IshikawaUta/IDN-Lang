package stdlib

import (
	"errors"
	"fmt"

	"github.com/IshikawaUta/IDN-Lang/object"
)

func newSistemModule(cfg Config) *object.Modul { //nolint:gocritic // nilai Config digunakan modul
	exports := map[string]object.Value{
		"argumen": builtin("argumen", func(args []object.Value) (object.Value, error) {
			if err := arity("argumen", args, 0); err != nil {
				return nil, err
			}
			values := make([]object.Value, len(cfg.Args))
			for i, arg := range cfg.Args {
				values[i] = object.Teks(arg)
			}
			return object.NewDaftar(values...), nil
		}),
		"lingkungan": builtin("lingkungan", func(args []object.Value) (object.Value, error) {
			if err := arity("lingkungan", args, 1); err != nil {
				return nil, err
			}
			name, err := teksArg("lingkungan", args, 0)
			if err != nil {
				return nil, err
			}
			if !cfg.allowLingkungan() {
				return nil, deny("lingkungan")
			}
			value, ok := cfg.LookupEnv(name)
			if !ok {
				return object.Kosong{}, nil
			}
			return object.Teks(value), nil
		}),
		"atur_lingkungan": builtin("atur_lingkungan", func(args []object.Value) (object.Value, error) {
			if err := arity("atur_lingkungan", args, 2); err != nil {
				return nil, err
			}
			name, err := teksArg("atur_lingkungan", args, 0)
			if err != nil {
				return nil, err
			}
			value, err := teksArg("atur_lingkungan", args, 1)
			if err != nil {
				return nil, err
			}
			if !cfg.allowLingkungan() {
				return nil, deny("lingkungan")
			}
			if err := cfg.SetEnv(name, value); err != nil {
				return nil, fmt.Errorf("tidak dapat mengatur variabel lingkungan '%s': %w", name, err) //nolint:misspell // istilah bahasa Indonesia
			}
			return object.Kosong{}, nil
		}),
		"keluar": builtin("keluar", func(args []object.Value) (object.Value, error) {
			if err := arity("keluar", args, 1); err != nil {
				return nil, err
			}
			code, err := integerArg("keluar", args, 0)
			if err != nil {
				return nil, err
			}
			if code < 0 || code > 255 {
				return nil, errors.New("kode keluar harus berada di rentang 0..255")
			}
			if !cfg.allowKeluar() {
				return nil, deny("keluar")
			}
			return nil, &object.ExitError{Code: code}
		}),
	}
	return object.NewModul("sistem", exports)
}
