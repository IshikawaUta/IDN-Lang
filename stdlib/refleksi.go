package stdlib

import (
	"errors"
	"sort"
	"strconv"

	"github.com/IshikawaUta/IDN-Lang/object"
)

func newRefleksiModule(cfg Config) *object.Modul { //nolint:gocritic // nilai Config digunakan modul
	exports := map[string]object.Value{
		"nama_kelas": builtin("nama_kelas", func(args []object.Value) (object.Value, error) {
			if err := arity("nama_kelas", args, 1); err != nil {
				return nil, err
			}
			instance, err := instansArg("nama_kelas", args, 0)
			if err != nil {
				return nil, err
			}
			return object.Teks(instanceClassName(instance)), nil
		}),
		"metode": builtin("metode", func(args []object.Value) (object.Value, error) {
			if err := arity("metode", args, 1); err != nil {
				return nil, err
			}
			instance, err := instansArg("metode", args, 0)
			if err != nil {
				return nil, err
			}
			names := instance.Kelas.MethodNames()
			values := make([]object.Value, 0, len(names))
			for _, name := range names {
				values = append(values, object.Teks(name))
			}
			return object.NewDaftar(values...), nil
		}),
		"punya_metode": builtin("punya_metode", func(args []object.Value) (object.Value, error) {
			if err := arity("punya_metode", args, 2); err != nil {
				return nil, err
			}
			instance, err := instansArg("punya_metode", args, 0)
			if err != nil {
				return nil, err
			}
			name, err := teksArg("punya_metode", args, 1)
			if err != nil {
				return nil, err
			}
			method, found := instance.Kelas.LookupMethod(name)
			return object.Boolean(found && !method.Private && !method.Static), nil
		}),
		"field": builtin("field", func(args []object.Value) (object.Value, error) {
			if err := arity("field", args, 1); err != nil {
				return nil, err
			}
			instance, err := instansArg("field", args, 0)
			if err != nil {
				return nil, err
			}
			names := make([]string, 0, len(instance.Fields))
			for name := range instance.Fields {
				if instance.Kelas.IsPrivateField(name) {
					continue
				}
				names = append(names, name)
			}
			sort.Strings(names)
			values := make([]object.Value, 0, len(names))
			for _, name := range names {
				values = append(values, object.Teks(name))
			}
			return object.NewDaftar(values...), nil
		}),
		"atur_field": builtin("atur_field", func(args []object.Value) (object.Value, error) {
			if err := arity("atur_field", args, 3); err != nil {
				return nil, err
			}
			instance, err := instansArg("atur_field", args, 0)
			if err != nil {
				return nil, err
			}
			name, err := teksArg("atur_field", args, 1)
			if err != nil {
				return nil, err
			}
			if name == "" {
				return nil, errors.New("nama field tidak boleh kosong")
			}
			if instance.Kelas.IsPrivateField(name) {
				return nil, errors.New("field '" + name + "' bersifat privat pada kelas " + instanceClassName(instance))
			}
			if instance.Fields == nil {
				instance.Fields = make(map[string]object.Value)
			}
			instance.Fields[name] = args[2]
			return object.Kosong{}, nil
		}),
		"panggil": builtin("panggil", func(args []object.Value) (object.Value, error) {
			if len(args) < 2 {
				return nil, errors.New("fungsi 'panggil' membutuhkan minimal 2 argumen")
			}
			instance, err := instansArg("panggil", args, 0)
			if err != nil {
				return nil, err
			}
			name, err := teksArg("panggil", args, 1)
			if err != nil {
				return nil, err
			}
			method, found := instance.LookupMethod(name)
			if !found {
				return nil, errors.New("metode '" + name + "' tidak ditemukan pada instans " + instanceClassName(instance))
			}
			if method.Private {
				return nil, errors.New("metode '" + name + "' bersifat privat pada kelas " + instanceClassName(instance))
			}
			if cfg.Call == nil {
				return nil, errors.New("callback pemanggilan fungsi belum tersedia")
			}
			return cfg.Call(method, args[2:])
		}),
	}
	return object.NewModul("refleksi", exports)
}

func instansArg(name string, args []object.Value, index int) (*object.Instans, error) {
	value, ok := args[index].(*object.Instans)
	if !ok {
		return nil, errors.New("argumen ke-" + strconv.Itoa(index+1) + " fungsi '" + name + "' harus bertipe Instans, bukan " + typeLabel(args[index]))
	}
	return value, nil
}

func instanceClassName(instance *object.Instans) string {
	if instance == nil || instance.Kelas == nil {
		return ""
	}
	return instance.Kelas.Name
}
