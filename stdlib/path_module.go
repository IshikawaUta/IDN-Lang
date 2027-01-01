package stdlib

import (
	"fmt"
	"path/filepath"

	"github.com/IshikawaUta/IDN-Lang/object"
)

func newPathModule() *object.Modul {
	exports := map[string]object.Value{
		"gabung": builtin("gabung", func(args []object.Value) (object.Value, error) {
			if len(args) == 0 {
				return nil, fmt.Errorf("fungsi 'gabung' membutuhkan minimal 1 argumen")
			}
			parts := make([]string, len(args))
			for i := range args {
				part, err := teksArg("gabung", args, i)
				if err != nil {
					return nil, err
				}
				parts[i] = part
			}
			return object.Teks(filepath.Join(parts...)), nil
		}),
		"nama": builtin("nama", func(args []object.Value) (object.Value, error) {
			if err := arity("nama", args, 1); err != nil {
				return nil, err
			}
			path, err := teksArg("nama", args, 0)
			if err != nil {
				return nil, err
			}
			return object.Teks(filepath.Base(path)), nil
		}),
		"direktori": builtin("direktori", func(args []object.Value) (object.Value, error) {
			if err := arity("direktori", args, 1); err != nil {
				return nil, err
			}
			path, err := teksArg("direktori", args, 0)
			if err != nil {
				return nil, err
			}
			return object.Teks(filepath.Dir(path)), nil
		}),
		"ekstensi": builtin("ekstensi", func(args []object.Value) (object.Value, error) {
			if err := arity("ekstensi", args, 1); err != nil {
				return nil, err
			}
			path, err := teksArg("ekstensi", args, 0)
			if err != nil {
				return nil, err
			}
			return object.Teks(filepath.Ext(path)), nil
		}),
		"absolut": builtin("absolut", func(args []object.Value) (object.Value, error) {
			if err := arity("absolut", args, 1); err != nil {
				return nil, err
			}
			path, err := teksArg("absolut", args, 0)
			if err != nil {
				return nil, err
			}
			absolute, absErr := filepath.Abs(path)
			if absErr != nil {
				return nil, fmt.Errorf("tidak dapat menentukan path absolut '%s': %w", path, absErr)
			}
			return object.Teks(absolute), nil
		}),
	}
	return object.NewModul("path", exports)
}
