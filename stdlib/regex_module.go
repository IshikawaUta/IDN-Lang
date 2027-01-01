package stdlib

import (
	"fmt"
	"regexp"

	"github.com/IshikawaUta/IDN-Lang/object"
)

func newRegexModule() *object.Modul {
	compile := func(name string, args []object.Value, index int) (*regexp.Regexp, error) {
		pattern, err := teksArg(name, args, index)
		if err != nil {
			return nil, err
		}
		compiled, err := regexp.Compile(pattern)
		if err != nil {
			return nil, fmt.Errorf("pola regex tidak valid: %w", err)
		}
		return compiled, nil
	}
	exports := map[string]object.Value{
		"cocok": builtin("cocok", func(args []object.Value) (object.Value, error) {
			if err := arity("cocok", args, 2); err != nil {
				return nil, err
			}
			re, err := compile("cocok", args, 0)
			if err != nil {
				return nil, err
			}
			text, err := teksArg("cocok", args, 1)
			if err != nil {
				return nil, err
			}
			return object.Boolean(re.MatchString(text)), nil
		}),
		"cari": builtin("cari", func(args []object.Value) (object.Value, error) {
			if err := arity("cari", args, 2); err != nil {
				return nil, err
			}
			re, err := compile("cari", args, 0)
			if err != nil {
				return nil, err
			}
			text, err := teksArg("cari", args, 1)
			if err != nil {
				return nil, err
			}
			match := re.FindString(text)
			if match == "" && !re.MatchString(text) {
				return object.Kosong{}, nil
			}
			return object.Teks(match), nil
		}),
		"ganti": builtin("ganti", func(args []object.Value) (object.Value, error) {
			if err := arity("ganti", args, 3); err != nil {
				return nil, err
			}
			re, err := compile("ganti", args, 0)
			if err != nil {
				return nil, err
			}
			text, err := teksArg("ganti", args, 1)
			if err != nil {
				return nil, err
			}
			replacement, err := teksArg("ganti", args, 2)
			if err != nil {
				return nil, err
			}
			return object.Teks(re.ReplaceAllString(text, replacement)), nil
		}),
		"pisah": builtin("pisah", func(args []object.Value) (object.Value, error) {
			if err := arity("pisah", args, 2); err != nil {
				return nil, err
			}
			re, err := compile("pisah", args, 0)
			if err != nil {
				return nil, err
			}
			text, err := teksArg("pisah", args, 1)
			if err != nil {
				return nil, err
			}
			parts := re.Split(text, -1)
			values := make([]object.Value, len(parts))
			for i, part := range parts {
				values[i] = object.Teks(part)
			}
			return object.NewDaftar(values...), nil
		}),
	}
	return object.NewModul("regex", exports)
}
