package stdlib

import (
	"fmt"

	"github.com/IshikawaUta/IDN-Lang/object"
)

func newUjiModule() *object.Modul {
	formatValue := func(value object.Value) (string, error) {
		text, err := object.Format(value)
		if err != nil {
			return "", err
		}
		return text, nil
	}
	exports := map[string]object.Value{
		"sama": builtin("sama", func(args []object.Value) (object.Value, error) {
			if err := arity("sama", args, 2); err != nil {
				return nil, err
			}
			if object.Equals(args[0], args[1]) {
				return object.Kosong{}, nil
			}
			actual, err := formatValue(args[0])
			if err != nil {
				return nil, err
			}
			expected, err := formatValue(args[1])
			if err != nil {
				return nil, err
			}
			return nil, fmt.Errorf("asersi gagal: diharapkan %s, didapat %s", expected, actual)
		}),
		"tidak_sama": builtin("tidak_sama", func(args []object.Value) (object.Value, error) {
			if err := arity("tidak_sama", args, 2); err != nil {
				return nil, err
			}
			if !object.Equals(args[0], args[1]) {
				return object.Kosong{}, nil
			}
			actual, err := formatValue(args[0])
			if err != nil {
				return nil, err
			}
			return nil, fmt.Errorf("asersi gagal: nilai %s seharusnya berbeda", actual)
		}),
		"benar": builtin("benar", func(args []object.Value) (object.Value, error) {
			if err := arity("benar", args, 1); err != nil {
				return nil, err
			}
			if object.IsTruthy(args[0]) {
				return object.Kosong{}, nil
			}
			return nil, fmt.Errorf("asersi gagal: kondisi tidak bernilai benar")
		}),
		"salah": builtin("salah", func(args []object.Value) (object.Value, error) {
			if err := arity("salah", args, 1); err != nil {
				return nil, err
			}
			if !object.IsTruthy(args[0]) {
				return object.Kosong{}, nil
			}
			return nil, fmt.Errorf("asersi gagal: kondisi tidak bernilai salah")
		}),
		"gagal": builtin("gagal", func(args []object.Value) (object.Value, error) {
			if err := arity("gagal", args, 1); err != nil {
				return nil, err
			}
			message, err := teksArg("gagal", args, 0)
			if err != nil {
				return nil, err
			}
			return nil, fmt.Errorf("asersi gagal: %s", message)
		}),
	}
	return object.NewModul("uji", exports)
}
