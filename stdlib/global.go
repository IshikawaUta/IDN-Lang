package stdlib

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/IshikawaUta/IDN-Lang/object"
)

func NewEnvironment(cfg Config) *object.Environment { //nolint:gocritic // API publik menerima nilai Config
	cfg = normalizeConfig(cfg)
	reader := bufio.NewReader(cfg.In)
	env := object.NewEnvironment()

	define := func(name string, fn object.BuiltinFunction) {
		_ = env.Define(name, builtin(name, fn))
	}

	define("cetak", func(args []object.Value) (object.Value, error) {
		parts := make([]string, len(args))
		for i, arg := range args {
			text, err := object.Format(arg)
			if err != nil {
				return nil, err
			}
			parts[i] = text
		}
		if _, err := fmt.Fprintln(cfg.Out, strings.Join(parts, " ")); err != nil {
			return nil, fmt.Errorf("gagal menulis output: %w", err)
		}
		return object.Kosong{}, nil
	})

	define("masukan", func(args []object.Value) (object.Value, error) {
		if len(args) > 1 {
			return nil, fmt.Errorf("fungsi 'masukan' menerima paling banyak 1 argumen, tetapi diberikan %d", len(args))
		}
		if len(args) == 1 {
			prompt, err := teksArg("masukan", args, 0)
			if err != nil {
				return nil, err
			}
			if _, err := io.WriteString(cfg.Out, prompt); err != nil {
				return nil, fmt.Errorf("gagal menulis prompt: %w", err)
			}
		}
		line, err := reader.ReadString('\n')
		if err != nil && !errors.Is(err, io.EOF) {
			return nil, fmt.Errorf("gagal membaca masukan: %w", err)
		}
		if errors.Is(err, io.EOF) && line == "" {
			return object.Kosong{}, nil
		}
		line = strings.TrimSuffix(line, "\n")
		line = strings.TrimSuffix(line, "\r")
		return object.Teks(line), nil
	})

	define("panjang", func(args []object.Value) (object.Value, error) {
		if err := arity("panjang", args, 1); err != nil {
			return nil, err
		}
		switch value := args[0].(type) {
		case object.Teks:
			return object.Angka(utf8.RuneCountInString(string(value))), nil
		case *object.Daftar:
			return object.Angka(len(value.Elements)), nil
		case *object.Peta:
			return object.Angka(value.Len()), nil
		case *object.Rentang:
			return object.Angka(float64(value.Len())), nil
		case *object.EnumType:
			return object.Angka(len(value.Members)), nil
		default:
			return nil, fmt.Errorf("fungsi 'panjang' tidak mendukung tipe %s", typeLabel(args[0]))
		}
	})

	define("rentang", func(args []object.Value) (object.Value, error) {
		if len(args) < 2 || len(args) > 3 {
			return nil, fmt.Errorf("fungsi 'rentang' membutuhkan 2 atau 3 argumen, tetapi diberikan %d", len(args))
		}
		start, err := integerArg("rentang", args, 0)
		if err != nil {
			return nil, err
		}
		end, err := integerArg("rentang", args, 1)
		if err != nil {
			return nil, err
		}
		step := 1
		if len(args) == 3 {
			step, err = integerArg("rentang", args, 2)
			if err != nil {
				return nil, err
			}
		}
		if step == 0 {
			return nil, errors.New("langkah rentang tidak boleh 0")
		}
		if start < end && step < 0 {
			return nil, errors.New("langkah rentang harus positif untuk rentang naik")
		}
		if start > end && step > 0 {
			return nil, errors.New("langkah rentang harus negatif untuk rentang turun")
		}
		return object.NewRentang(int64(start), int64(end), int64(step)), nil
	})

	define("tipe", func(args []object.Value) (object.Value, error) {
		if err := arity("tipe", args, 1); err != nil {
			return nil, err
		}
		return object.Teks(object.TypeName(args[0])), nil
	})

	define("ke_teks", func(args []object.Value) (object.Value, error) {
		if err := arity("ke_teks", args, 1); err != nil {
			return nil, err
		}
		text, err := object.Format(args[0])
		if err != nil {
			return nil, err
		}
		return object.Teks(text), nil
	})

	define("ke_angka", func(args []object.Value) (object.Value, error) {
		if err := arity("ke_angka", args, 1); err != nil {
			return nil, err
		}
		switch value := args[0].(type) {
		case object.Angka:
			return value, nil
		case object.Teks:
			text := strings.TrimSpace(string(value))
			number, err := strconv.ParseFloat(text, 64)
			if err != nil {
				return nil, fmt.Errorf("tidak dapat mengonversi teks '%s' menjadi Angka", string(value))
			}
			return object.Angka(number), nil
		case object.Boolean:
			if value {
				return object.Angka(1), nil
			}
			return object.Angka(0), nil
		default:
			return nil, fmt.Errorf("fungsi 'ke_angka' tidak mendukung tipe %s", typeLabel(args[0]))
		}
	})

	define("ke_boolean", func(args []object.Value) (object.Value, error) {
		if err := arity("ke_boolean", args, 1); err != nil {
			return nil, err
		}
		return object.Boolean(object.IsTruthy(args[0])), nil
	})

	define("tambah", func(args []object.Value) (object.Value, error) {
		if err := arity("tambah", args, 2); err != nil {
			return nil, err
		}
		list, err := daftarArg("tambah", args, 0)
		if err != nil {
			return nil, err
		}
		list.Elements = append(list.Elements, args[1])
		return list, nil
	})

	define("hapus", func(args []object.Value) (object.Value, error) {
		if err := arity("hapus", args, 2); err != nil {
			return nil, err
		}
		list, err := daftarArg("hapus", args, 0)
		if err != nil {
			return nil, err
		}
		index, err := integerArg("hapus", args, 1)
		if err != nil {
			return nil, err
		}
		if index < 0 || index >= len(list.Elements) {
			return nil, fmt.Errorf("indeks hapus %d di luar batas (panjang %d)", index, len(list.Elements))
		}
		removed := list.Elements[index]
		list.Elements = append(list.Elements[:index], list.Elements[index+1:]...)
		return removed, nil
	})

	define("sisip", func(args []object.Value) (object.Value, error) {
		if err := arity("sisip", args, 3); err != nil {
			return nil, err
		}
		list, err := daftarArg("sisip", args, 0)
		if err != nil {
			return nil, err
		}
		index, err := integerArg("sisip", args, 1)
		if err != nil {
			return nil, err
		}
		if index < 0 || index > len(list.Elements) {
			return nil, fmt.Errorf("indeks sisip %d di luar batas (panjang %d)", index, len(list.Elements))
		}
		list.Elements = append(list.Elements, nil)
		copy(list.Elements[index+1:], list.Elements[index:])
		list.Elements[index] = args[2]
		return list, nil
	})

	define("urutkan", func(args []object.Value) (object.Value, error) {
		if err := arity("urutkan", args, 1); err != nil {
			return nil, err
		}
		list, err := daftarArg("urutkan", args, 0)
		if err != nil {
			return nil, err
		}
		if len(list.Elements) == 0 {
			return list, nil
		}
		switch list.Elements[0].(type) {
		case object.Angka:
			for _, element := range list.Elements {
				if _, ok := element.(object.Angka); !ok {
					return nil, fmt.Errorf("fungsi 'urutkan' hanya mendukung daftar berisi semua Angka atau semua Teks")
				}
			}
			sort.SliceStable(list.Elements, func(i, j int) bool {
				return float64(list.Elements[i].(object.Angka)) < float64(list.Elements[j].(object.Angka))
			})
			return list, nil
		case object.Teks:
			for _, element := range list.Elements {
				if _, ok := element.(object.Teks); !ok {
					return nil, fmt.Errorf("fungsi 'urutkan' hanya mendukung daftar berisi semua Angka atau semua Teks")
				}
			}
			sort.SliceStable(list.Elements, func(i, j int) bool {
				return string(list.Elements[i].(object.Teks)) < string(list.Elements[j].(object.Teks))
			})
			return list, nil
		default:
			return nil, fmt.Errorf("fungsi 'urutkan' hanya mendukung daftar berisi semua Angka atau semua Teks")
		}
	})

	define("balik", func(args []object.Value) (object.Value, error) {
		if err := arity("balik", args, 1); err != nil {
			return nil, err
		}
		list, err := daftarArg("balik", args, 0)
		if err != nil {
			return nil, err
		}
		for left, right := 0, len(list.Elements)-1; left < right; left, right = left+1, right-1 {
			list.Elements[left], list.Elements[right] = list.Elements[right], list.Elements[left]
		}
		return list, nil
	})

	define("petakan", func(args []object.Value) (object.Value, error) {
		if err := arity("petakan", args, 2); err != nil {
			return nil, err
		}
		list, err := iterableArg("petakan", args, 0)
		if err != nil {
			return nil, err
		}
		callable, err := callableArg("petakan", args, 1)
		if err != nil {
			return nil, err
		}
		if cfg.Call == nil {
			return nil, errors.New("callback fungsi tidak tersedia")
		}
		source := make([]object.Value, len(list.Elements))
		copy(source, list.Elements)
		result := make([]object.Value, 0, len(source))
		for _, element := range source {
			mapped, callErr := cfg.Call(callable, []object.Value{element})
			if callErr != nil {
				return nil, callErr
			}
			result = append(result, mapped)
		}
		return object.NewDaftar(result...), nil
	})

	define("saring", func(args []object.Value) (object.Value, error) {
		if err := arity("saring", args, 2); err != nil {
			return nil, err
		}
		list, err := iterableArg("saring", args, 0)
		if err != nil {
			return nil, err
		}
		callable, err := callableArg("saring", args, 1)
		if err != nil {
			return nil, err
		}
		if cfg.Call == nil {
			return nil, errors.New("callback fungsi tidak tersedia")
		}
		source := make([]object.Value, len(list.Elements))
		copy(source, list.Elements)
		result := make([]object.Value, 0, len(source))
		for _, element := range source {
			keep, callErr := cfg.Call(callable, []object.Value{element})
			if callErr != nil {
				return nil, callErr
			}
			if object.IsTruthy(keep) {
				result = append(result, element)
			}
		}
		return object.NewDaftar(result...), nil
	})

	define("pisah", func(args []object.Value) (object.Value, error) {
		if err := arity("pisah", args, 2); err != nil {
			return nil, err
		}
		text, err := teksArg("pisah", args, 0)
		if err != nil {
			return nil, err
		}
		separator, err := teksArg("pisah", args, 1)
		if err != nil {
			return nil, err
		}
		parts := strings.Split(text, separator)
		values := make([]object.Value, len(parts))
		for i, part := range parts {
			values[i] = object.Teks(part)
		}
		return object.NewDaftar(values...), nil
	})

	define("gabung", func(args []object.Value) (object.Value, error) {
		if err := arity("gabung", args, 2); err != nil {
			return nil, err
		}
		list, err := daftarArg("gabung", args, 0)
		if err != nil {
			return nil, err
		}
		separator, err := teksArg("gabung", args, 1)
		if err != nil {
			return nil, err
		}
		parts := make([]string, len(list.Elements))
		for i, element := range list.Elements {
			text, ok := element.(object.Teks)
			if !ok {
				return nil, fmt.Errorf("fungsi 'gabung' hanya mendukung daftar berisi Teks, bukan %s", typeLabel(element))
			}
			parts[i] = string(text)
		}
		return object.Teks(strings.Join(parts, separator)), nil
	})

	define("potong", func(args []object.Value) (object.Value, error) {
		if err := arity("potong", args, 3); err != nil {
			return nil, err
		}
		text, err := teksArg("potong", args, 0)
		if err != nil {
			return nil, err
		}
		start, err := integerArg("potong", args, 1)
		if err != nil {
			return nil, err
		}
		end, err := integerArg("potong", args, 2)
		if err != nil {
			return nil, err
		}
		runes := []rune(text)
		if start < 0 || end < 0 || start > end || end > len(runes) {
			return nil, fmt.Errorf("rentang potong %d..%d di luar batas (panjang %d)", start, end, len(runes))
		}
		return object.Teks(string(runes[start:end])), nil
	})

	define("besar", func(args []object.Value) (object.Value, error) {
		if err := arity("besar", args, 1); err != nil {
			return nil, err
		}
		text, err := teksArg("besar", args, 0)
		if err != nil {
			return nil, err
		}
		return object.Teks(strings.ToUpper(text)), nil
	})

	define("kecil", func(args []object.Value) (object.Value, error) {
		if err := arity("kecil", args, 1); err != nil {
			return nil, err
		}
		text, err := teksArg("kecil", args, 0)
		if err != nil {
			return nil, err
		}
		return object.Teks(strings.ToLower(text)), nil
	})

	define("ganti", func(args []object.Value) (object.Value, error) {
		if err := arity("ganti", args, 3); err != nil {
			return nil, err
		}
		text, err := teksArg("ganti", args, 0)
		if err != nil {
			return nil, err
		}
		oldText, err := teksArg("ganti", args, 1)
		if err != nil {
			return nil, err
		}
		newText, err := teksArg("ganti", args, 2)
		if err != nil {
			return nil, err
		}
		return object.Teks(strings.ReplaceAll(text, oldText, newText)), nil
	})

	define("cari", func(args []object.Value) (object.Value, error) {
		if err := arity("cari", args, 2); err != nil {
			return nil, err
		}
		text, err := teksArg("cari", args, 0)
		if err != nil {
			return nil, err
		}
		sub, err := teksArg("cari", args, 1)
		if err != nil {
			return nil, err
		}
		byteIndex := strings.Index(text, sub)
		if byteIndex < 0 {
			return object.Angka(-1), nil
		}
		return object.Angka(utf8.RuneCountInString(text[:byteIndex])), nil
	})

	define("kunci", func(args []object.Value) (object.Value, error) {
		if err := arity("kunci", args, 1); err != nil {
			return nil, err
		}
		peta, err := petaArg("kunci", args, 0)
		if err != nil {
			return nil, err
		}
		return object.NewDaftar(peta.Keys()...), nil
	})

	define("nilai", func(args []object.Value) (object.Value, error) {
		if err := arity("nilai", args, 1); err != nil {
			return nil, err
		}
		peta, err := petaArg("nilai", args, 0)
		if err != nil {
			return nil, err
		}
		return object.NewDaftar(peta.Values()...), nil
	})

	define("punya", func(args []object.Value) (object.Value, error) {
		if err := arity("punya", args, 2); err != nil {
			return nil, err
		}
		peta, err := petaArg("punya", args, 0)
		if err != nil {
			return nil, err
		}
		ok, err := peta.Has(args[1])
		if err != nil {
			return nil, err
		}
		return object.Boolean(ok), nil
	})

	return env
}
