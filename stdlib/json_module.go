package stdlib

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/IshikawaUta/IDN-Lang/object"
)

func newJSONModule() *object.Modul {
	exports := map[string]object.Value{
		"urai": builtin("urai", func(args []object.Value) (object.Value, error) {
			if err := arity("urai", args, 1); err != nil {
				return nil, err
			}
			text, err := teksArg("urai", args, 0)
			if err != nil {
				return nil, err
			}
			value, err := decodeJSON(text)
			if err != nil {
				return nil, fmt.Errorf("JSON tidak valid: %w", err)
			}
			return value, nil
		}),
		"susun": builtin("susun", func(args []object.Value) (object.Value, error) {
			if err := arity("susun", args, 1); err != nil {
				return nil, err
			}
			text, err := encodeJSONValue(args[0], make(map[object.Value]bool))
			if err != nil {
				return nil, err
			}
			return object.Teks(text), nil
		}),
	}
	return object.NewModul("json", exports)
}

func decodeJSON(text string) (object.Value, error) {
	decoder := json.NewDecoder(strings.NewReader(text))
	decoder.UseNumber()
	value, err := decodeJSONValue(decoder)
	if err != nil {
		return nil, err
	}
	if _, err := decoder.Token(); !errors.Is(err, io.EOF) {
		if err == nil {
			return nil, errors.New("data tambahan setelah nilai JSON")
		}
		return nil, err
	}
	return value, nil
}

func decodeJSONValue(decoder *json.Decoder) (object.Value, error) {
	tok, err := decoder.Token()
	if err != nil {
		return nil, err
	}
	switch value := tok.(type) {
	case json.Delim:
		switch value {
		case '{':
			peta := object.NewPeta()
			for decoder.More() {
				keyTok, err := decoder.Token()
				if err != nil {
					return nil, err
				}
				key, ok := keyTok.(string)
				if !ok {
					return nil, errors.New("kunci objek JSON harus teks")
				}
				item, err := decodeJSONValue(decoder)
				if err != nil {
					return nil, err
				}
				if err := peta.Set(object.Teks(key), item); err != nil {
					return nil, err
				}
			}
			end, err := decoder.Token()
			if err != nil {
				return nil, err
			}
			if delim, ok := end.(json.Delim); !ok || delim != '}' {
				return nil, errors.New("objek JSON tidak ditutup")
			}
			return peta, nil
		case '[':
			var elements []object.Value
			for decoder.More() {
				item, err := decodeJSONValue(decoder)
				if err != nil {
					return nil, err
				}
				elements = append(elements, item)
			}
			end, err := decoder.Token()
			if err != nil {
				return nil, err
			}
			if delim, ok := end.(json.Delim); !ok || delim != ']' {
				return nil, errors.New("array JSON tidak ditutup")
			}
			return object.NewDaftar(elements...), nil
		default:
			return nil, fmt.Errorf("delimiter JSON tidak dikenal '%c'", value)
		}
	case string:
		return object.Teks(value), nil
	case json.Number:
		raw := string(value)
		if !strings.ContainsAny(raw, ".eE") {
			if integer, err := strconv.ParseInt(raw, 10, 64); err == nil {
				return object.Bulat(integer), nil
			}
		}
		number, err := strconv.ParseFloat(raw, 64)
		if err != nil || number != number || number > 1.7976931348623157e308 || number < -1.7976931348623157e308 {
			return nil, fmt.Errorf("angka JSON tidak valid '%s'", value)
		}
		return object.Angka(number), nil
	case bool:
		return object.Boolean(value), nil
	case nil:
		return object.Kosong{}, nil
	default:
		return nil, fmt.Errorf("tipe JSON tidak dikenal %T", tok)
	}
}

func encodeJSONValue(value object.Value, visited map[object.Value]bool) (string, error) {
	if value == nil {
		return "null", nil
	}
	switch v := value.(type) {
	case object.Kosong:
		return "null", nil
	case object.Teks:
		data, err := json.Marshal(string(v))
		if err != nil {
			return "", fmt.Errorf("gagal menyusun teks JSON: %w", err)
		}
		return string(data), nil
	case object.Boolean:
		if v {
			return "true", nil
		}
		return "false", nil
	case object.Bulat:
		return strconv.FormatInt(int64(v), 10), nil
	case object.Angka:
		number := float64(v)
		if number != number || number > 1.7976931348623157e308 || number < -1.7976931348623157e308 {
			return "", errors.New("angka tidak dapat disusun ke JSON")
		}
		data, err := json.Marshal(number)
		if err != nil {
			return "", fmt.Errorf("gagal menyusun angka JSON: %w", err)
		}
		return string(data), nil
	case *object.Daftar:
		if visited[v] {
			return "", object.ErrCyclicValue
		}
		visited[v] = true
		defer delete(visited, v)
		parts := make([]string, len(v.Elements))
		for i, element := range v.Elements {
			text, err := encodeJSONValue(element, visited)
			if err != nil {
				return "", err
			}
			parts[i] = text
		}
		return "[" + strings.Join(parts, ",") + "]", nil
	case *object.Peta:
		if visited[v] {
			return "", object.ErrCyclicValue
		}
		visited[v] = true
		defer delete(visited, v)
		entries := v.Entries()
		parts := make([]string, len(entries))
		for i, entry := range entries {
			key, ok := entry.Key.(object.Teks)
			if !ok {
				return "", fmt.Errorf("kunci peta JSON harus bertipe Teks, bukan %s", typeLabel(entry.Key))
			}
			keyData, err := json.Marshal(string(key))
			if err != nil {
				return "", err
			}
			valueText, err := encodeJSONValue(entry.Value, visited)
			if err != nil {
				return "", err
			}
			parts[i] = string(keyData) + ":" + valueText
		}
		return "{" + strings.Join(parts, ",") + "}", nil
	default:
		return "", fmt.Errorf("nilai bertipe %s tidak dapat disusun ke JSON", typeLabel(value))
	}
}
